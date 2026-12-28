// Package sshcheck is karvi ssh check: what a device offers, read off the
// wire before any key exchange (offer.go), each transport's choice, and the
// report.
package sshcheck

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Offer is what a device says first: its version and its KEXINIT lists.
type Offer struct {
	// Version is the software version of the device's version line, the word
	// after "SSH-2.0-": "OpenSSH_10.2p1", "Cisco-1.25" (comments left out).
	Version string
	// Lists are the device's KEXINIT name-lists in its order: kex (less the
	// ext-info-* and kex-strict-* markers), host key, and the client-to-server
	// cipher and MAC lists.
	Lists sshalgorithms.Lists
}

// versionLine is the version line native's sessions send, x/crypto's own,
// so the device answers the check as it answers native.
const versionLine = "SSH-2.0-Go"

// The limits: a version line of 255 bytes with its CR LF (RFC 4253 4.2),
// at most 1024 lines before it (as x/crypto), a packet of 35000 bytes with
// its length field (RFC 4253 6.1), at most 64 IGNORE and DEBUG messages
// before the KEXINIT. A name's own limits are sshalgorithms.ValidName's.
const (
	maxLine        = 255
	maxLinesBefore = 1024
	maxPacket      = 35000
	maxSkipped     = 64
)

// The message numbers read (RFC 4253 12).
const (
	msgIgnore  = 2
	msgDebug   = 4
	msgKexInit = 20
)

// ReadOffer opens one TCP connection to address:port, sends karvi's version
// line, reads the device's (skipping lines before it, RFC 4253 4.2), sends
// karvi's KEXINIT, reads one unencrypted packet, the device's KEXINIT, and
// closes. A device may send its own only after the client's, as Cisco IOS
// 15.2 does. timeout bounds the whole read.
// A packet over 35000 bytes, or not a KEXINIT, is an error. IGNORE and
// DEBUG messages before the KEXINIT are skipped (RFC 4253 11.2, 11.3), as
// x/crypto and OpenSSH skip them.
func ReadOffer(ctx context.Context, address string, port int, timeout time.Duration) (Offer, error) {
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(bounded, "tcp", net.JoinHostPort(address, strconv.Itoa(port)))
	if err != nil {
		return Offer{}, failed(ctx, bounded, "connect", err)
	}
	defer conn.Close()
	// The timeout and a cancel end a read at once.
	stop := context.AfterFunc(bounded, func() { _ = conn.Close() })
	defer stop()

	if _, err := io.WriteString(conn, versionLine+"\r\n"); err != nil {
		return Offer{}, failed(ctx, bounded, "version line", err)
	}
	r := bufio.NewReader(conn)
	version, err := readVersion(r)
	if err != nil {
		return Offer{}, failed(ctx, bounded, "version line", err)
	}
	// A device that has closed its end can still have its KEXINIT to read, so
	// the read below says what went wrong, not this write.
	_, _ = conn.Write(kexInitPacket())
	payload, err := readKexInit(r)
	if err != nil {
		return Offer{}, failed(ctx, bounded, "KEXINIT", err)
	}
	lists, err := parseKexInit(payload)
	if err != nil {
		return Offer{}, err
	}
	return Offer{Version: version, Lists: lists}, nil
}

// kexInitPacket is the KEXINIT the check sends, one unencrypted packet: the
// names of karvi's own lists, no compression, no language, a random cookie.
// Nothing is negotiated from it, since the check closes the connection once
// it has the device's.
func kexInitPacket() []byte {
	payload := make([]byte, 17, 1024)
	payload[0] = msgKexInit
	_, _ = rand.Read(payload[1:]) // never fails (crypto/rand)
	own := sshalgorithms.Ranked()
	ciphers, macs := own[sshalgorithms.Ciphers], own[sshalgorithms.MACs]
	none := []string{"none"}
	for _, names := range [][]string{own[sshalgorithms.Kex], own[sshalgorithms.HostKey], ciphers, ciphers, macs, macs, none, none, nil, nil} {
		list := strings.Join(names, ",")
		payload = binary.BigEndian.AppendUint32(payload, uint32(len(list)))
		payload = append(payload, list...)
	}
	payload = append(payload, 0, 0, 0, 0, 0) // no guessed packet follows; reserved
	// At least four bytes of padding, the packet a multiple of eight (RFC 4253 6).
	padding := 11 - len(payload)%8
	packet := binary.BigEndian.AppendUint32(nil, uint32(1+len(payload)+padding))
	packet = append(packet, byte(padding))
	packet = append(packet, payload...)
	return append(packet, make([]byte, padding)...)
}

// stepError is a step's failure in few words; Unwrap gives the cause.
type stepError struct {
	step, words string
	err         error
}

func (e *stepError) Error() string { return e.step + ": " + e.words }
func (e *stepError) Unwrap() error { return e.err }

// failed is err at step: the caller's cancel as it is; else in few words:
// timed out (bounded's end), closed by the device, the kernel's words
// without the addresses, or the device's fault as read.
func failed(ctx, bounded context.Context, step string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var sys *os.SyscallError
	switch {
	case bounded.Err() != nil:
		return &stepError{step, "timed out", os.ErrDeadlineExceeded}
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), step != "connect" && errors.Is(err, syscall.ECONNRESET):
		// A device that closes before it reads the check's KEXINIT resets the
		// connection: it is the same close.
		return &stepError{step, "closed by the device", err}
	case errors.As(err, &sys):
		return &stepError{step, sys.Err.Error(), err}
	}
	return &stepError{step, err.Error(), err}
}

// readVersion reads lines up to the one that starts "SSH-" and returns its
// software version: the word after "SSH-2.0-" (or "SSH-1.99-", a server
// that also speaks SSH 2, RFC 4253 5.1), up to the first space.
func readVersion(r *bufio.Reader) (string, error) {
	for range maxLinesBefore + 1 {
		line, err := readLine(r)
		if err != nil {
			return "", err
		}
		if !strings.HasPrefix(line, "SSH-") {
			continue
		}
		rest, ok := strings.CutPrefix(line, "SSH-2.0-")
		if !ok {
			rest, ok = strings.CutPrefix(line, "SSH-1.99-")
		}
		if !ok {
			return "", errors.New("not SSH 2")
		}
		software, _, _ := strings.Cut(rest, " ")
		switch {
		case software == "":
			return "", errors.New("no software version")
		case !printable(software):
			return "", errors.New("software version not printable")
		}
		return software, nil
	}
	return "", fmt.Errorf("over %d lines before it", maxLinesBefore)
}

// readLine reads one line, its CR LF or LF taken off, of at most maxLine
// bytes with them.
func readLine(r *bufio.Reader) (string, error) {
	var line []byte
	for len(line) < maxLine {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if b == '\n' {
			return strings.TrimSuffix(string(line), "\r"), nil
		}
		line = append(line, b)
	}
	return "", fmt.Errorf("a line over %d bytes", maxLine)
}

// readKexInit reads packets up to the first that is not an IGNORE or a
// DEBUG message and returns its payload; more than maxSkipped of them
// before it is an error, so a device cannot keep the read going.
func readKexInit(r *bufio.Reader) ([]byte, error) {
	for range maxSkipped + 1 {
		payload, err := readPacket(r)
		if err != nil || len(payload) == 0 || (payload[0] != msgIgnore && payload[0] != msgDebug) {
			return payload, err
		}
	}
	return nil, fmt.Errorf("over %d IGNORE and DEBUG messages before it", maxSkipped)
}

// readPacket reads one unencrypted binary packet (RFC 4253 6) and returns
// its payload.
func readPacket(r *bufio.Reader) ([]byte, error) {
	var head [4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return nil, err
	}
	length := int64(binary.BigEndian.Uint32(head[:]))
	if size := 4 + length; size > maxPacket {
		return nil, fmt.Errorf("packet of %d bytes, over %d", size, maxPacket)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	if length == 0 || int(body[0]) >= len(body) {
		return nil, errors.New("packet padding past its end")
	}
	return body[1 : len(body)-int(body[0])], nil
}

// parseKexInit reads a KEXINIT payload: the message number, the cookie,
// and the name-lists. Each name must be spelt as SSH spells one
// (sshalgorithms.ValidName, RFC 4251 6), since a report prints it.
func parseKexInit(payload []byte) (sshalgorithms.Lists, error) {
	if len(payload) == 0 || payload[0] != msgKexInit {
		number := "no message"
		if len(payload) > 0 {
			number = "message " + strconv.Itoa(int(payload[0]))
		}
		return nil, fmt.Errorf("first packet: %s, not KEXINIT", number)
	}
	truncated := errors.New("KEXINIT: truncated")
	rest := payload[1:]
	if len(rest) < 16 {
		return nil, truncated
	}
	rest = rest[16:] // the cookie
	// kex, host key, then the client-to-server cipher, the server-to-client
	// cipher, and the client-to-server MAC: the five read.
	names := make([][]string, 5)
	for i := range names {
		if len(rest) < 4 {
			return nil, truncated
		}
		n := binary.BigEndian.Uint32(rest)
		if uint64(len(rest)-4) < uint64(n) {
			return nil, truncated
		}
		list := string(rest[4 : 4+n])
		rest = rest[4+n:]
		if list == "" {
			continue
		}
		names[i] = strings.Split(list, ",")
		for _, name := range names[i] {
			if !sshalgorithms.ValidName(name) {
				return nil, errors.New("KEXINIT: a name not as SSH spells one")
			}
		}
	}
	return sshalgorithms.Lists{
		sshalgorithms.Kex:     sshalgorithms.CleanOffer(names[0]),
		sshalgorithms.HostKey: names[1],
		sshalgorithms.Ciphers: names[2],
		sshalgorithms.MACs:    names[4],
	}, nil
}

// printable says whether s, a version line's software version, is one or
// more bytes of printable US-ASCII without a space.
func printable(s string) bool {
	for i := range len(s) {
		if s[i] <= ' ' || s[i] > '~' {
			return false
		}
	}
	return s != ""
}
