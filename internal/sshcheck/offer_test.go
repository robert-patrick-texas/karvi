package sshcheck

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// device is a listener on 127.0.0.1 whose connections serve answers: a
// device that speaks raw bytes, for the cases the fake device cannot make.
// It records the first line each client sent.
type device struct {
	listener net.Listener
	wg       sync.WaitGroup
	mu       sync.Mutex
	sent     []string
	accepted chan struct{}
}

// newDevice serves each connection with serve, then closes it; the test's
// end closes the listener and waits for every connection's end.
func newDevice(t *testing.T, serve func(d *device, conn net.Conn, r *bufio.Reader)) *device {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := &device{listener: listener, accepted: make(chan struct{}, 16)}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			d.accepted <- struct{}{}
			d.wg.Add(1)
			go func() {
				defer d.wg.Done()
				defer conn.Close()
				serve(d, conn, bufio.NewReader(conn))
			}()
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		d.wg.Wait()
	})
	return d
}

func (d *device) port() int { return d.listener.Addr().(*net.TCPAddr).Port }

// readLine records the client's first line.
func (d *device) readLine(r *bufio.Reader) {
	line, _ := r.ReadString('\n')
	d.mu.Lock()
	d.sent = append(d.sent, line)
	d.mu.Unlock()
}

// lines are the first lines the clients sent.
func (d *device) lines() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.sent...)
}

// says is a device that reads the client's version line, writes out, and ends
// its side. It reads on until the client leaves: a close with the client's
// KEXINIT unread resets the connection, and out can be lost with it.
func says(t *testing.T, out ...[]byte) *device {
	t.Helper()
	return newDevice(t, func(d *device, conn net.Conn, r *bufio.Reader) {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		d.readLine(r)
		for _, b := range out {
			if _, err := conn.Write(b); err != nil {
				return
			}
		}
		_ = conn.(*net.TCPConn).CloseWrite()
		_, _ = io.Copy(io.Discard, r)
	})
}

// silent is a device that accepts and says nothing until the client leaves.
func silent(t *testing.T) *device {
	t.Helper()
	return newDevice(t, func(_ *device, _ net.Conn, r *bufio.Reader) { _, _ = io.Copy(io.Discard, r) })
}

// packet is an SSH binary packet of payload, with padding bytes of padding.
func packet(payload []byte, padding int) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(1+len(payload)+padding))
	out = append(out, byte(padding))
	out = append(out, payload...)
	return append(out, make([]byte, padding)...)
}

// kexinit is a KEXINIT payload of the ten name-lists, the comma-joined
// lists given and empty ones after them.
func kexinit(lists ...string) []byte {
	out := append([]byte{20}, make([]byte, 16)...)
	for i := range 10 {
		list := ""
		if i < len(lists) {
			list = lists[i]
		}
		out = binary.BigEndian.AppendUint32(out, uint32(len(list)))
		out = append(out, list...)
	}
	return append(out, 0, 0, 0, 0, 0) // first_kex_packet_follows, reserved
}

// version is a version line as a device sends it.
func version(line string) []byte { return []byte(line + "\r\n") }

// lists is the four lists a KEXINIT of kex, host key, and the
// client-to-server cipher and MAC lists gives.
func lists(kex, hostKey, ciphers, macs []string) sshalgorithms.Lists {
	return sshalgorithms.Lists{sshalgorithms.Kex: kex, sshalgorithms.HostKey: hostKey, sshalgorithms.Ciphers: ciphers, sshalgorithms.MACs: macs}
}

func read(t *testing.T, port int) (Offer, error) {
	t.Helper()
	return ReadOffer(context.Background(), "127.0.0.1", port, 5*time.Second)
}

// TestReadOfferReadsTheFakeDevice: the fake device's version and KEXINIT,
// as x/crypto's server sends them: the word after SSH-2.0- without the
// comment, and the lists in its order, its strict-kex marker left out.
func TestReadOfferReadsTheFakeDevice(t *testing.T) {
	srv, err := fakedevice.Start(fakedevice.Options{
		ServerVersion: "SSH-2.0-OpenSSH_10.2p1 Ubuntu-1",
		ExtraHostKeys: []string{"ecdsa256", "rsa", "mldsa65"},
		KeyExchanges:  []string{"curve25519-sha256", "diffie-hellman-group14-sha256"},
		Ciphers:       []string{"aes256-ctr", "aes128-gcm@openssh.com"},
		MACs:          []string{"hmac-sha2-512", "hmac-sha1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	got, err := read(t, srv.Port())
	if err != nil {
		t.Fatal(err)
	}
	want := Offer{Version: "OpenSSH_10.2p1", Lists: lists(
		[]string{"curve25519-sha256", "curve25519-sha256@libssh.org", "diffie-hellman-group14-sha256"},
		[]string{"ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-256", "rsa-sha2-512", "ssh-rsa", "ssh-mldsa-65"},
		[]string{"aes256-ctr", "aes128-gcm@openssh.com"},
		[]string{"hmac-sha2-512", "hmac-sha1"},
	)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadOffer:\n got %+v\nwant %+v", got, want)
	}
}

// TestReadOfferSendsNativesVersionLine: the device sees the version line
// native's sessions send, so the offer read is the one native meets.
func TestReadOfferSendsNativesVersionLine(t *testing.T) {
	d := says(t, version("SSH-2.0-Cisco-1.25"), packet(kexinit("curve25519-sha256", "ssh-ed25519", "aes256-ctr", "aes256-ctr", "hmac-sha1", "hmac-sha1"), 4))
	if _, err := read(t, d.port()); err != nil {
		t.Fatal(err)
	}
	if got, want := d.lines(), []string{"SSH-2.0-Go\r\n"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the device read %q, want %q", got, want)
	}
}

// TestReadOfferFromADeviceThatWaits: Cisco IOS 15.2 sends its KEXINIT only
// after the client's. The check sends one, so it reads that device too: a
// whole packet (RFC 4253 6) with karvi's own names, none empty.
func TestReadOfferFromADeviceThatWaits(t *testing.T) {
	var sent []byte
	d := newDevice(t, func(d *device, conn net.Conn, r *bufio.Reader) {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, _ = conn.Write(version("SSH-2.0-Cisco-1.25"))
		d.readLine(r)
		payload, err := readPacket(r)
		if err != nil {
			return
		}
		d.mu.Lock()
		sent = payload
		d.mu.Unlock()
		_, _ = conn.Write(packet(kexinit("diffie-hellman-group14-sha1", "rsa-sha2-512,ssh-rsa", "aes256-ctr", "aes256-ctr", "hmac-sha2-256", "hmac-sha2-256"), 4))
		_, _ = io.Copy(io.Discard, r)
	})
	got, err := read(t, d.port())
	if err != nil {
		t.Fatal(err)
	}
	want := Offer{Version: "Cisco-1.25", Lists: lists([]string{"diffie-hellman-group14-sha1"}, []string{"rsa-sha2-512", "ssh-rsa"}, []string{"aes256-ctr"}, []string{"hmac-sha2-256"})}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadOffer:\n got %+v\nwant %+v", got, want)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	offered, err := parseKexInit(sent)
	if err != nil || !reflect.DeepEqual(offered, sshalgorithms.Ranked()) {
		t.Errorf("the check offered %+v, %v; want karvi's own lists", offered, err)
	}
	if size := len(kexInitPacket()); size%8 != 0 {
		t.Errorf("the packet is %d bytes, not a multiple of 8", size)
	}
}

// TestReadOfferVersionLine: lines before the version line are skipped (RFC
// 4253 4.2); the version is the word after SSH-2.0- or SSH-1.99-, whatever
// the line's end and comments. A device that is not SSH 2, a version word
// that is not printable, a line over 255 bytes, and a device that closes
// before its version line are errors.
func TestReadOfferVersionLine(t *testing.T) {
	init := packet(kexinit("curve25519-sha256", "ssh-ed25519", "aes256-ctr", "aes256-ctr", "hmac-sha1", "hmac-sha1"), 4)
	for _, c := range []struct {
		name, said, want string
	}{
		{"comment", "SSH-2.0-OpenSSH_10.2p1 Debian-5 extra words\r\n", "OpenSSH_10.2p1"},
		{"lines before", "Welcome to router1\r\nAuthorized use only\n\r\nSSH-2.0-Cisco-1.25\r\n", "Cisco-1.25"},
		{"line feed alone", "SSH-2.0-Cisco-1.25\n", "Cisco-1.25"},
		{"1.99", "SSH-1.99-Cisco-1.25\r\n", "Cisco-1.25"},
		// 255 bytes, its CR LF counted (RFC 4253 4.2).
		{"255 bytes", "SSH-2.0-" + strings.Repeat("x", 245) + "\r\n", strings.Repeat("x", 245)},
		{"1024 lines before", strings.Repeat("Welcome\r\n", 1024) + "SSH-2.0-Cisco-1.25\r\n", "Cisco-1.25"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := read(t, says(t, []byte(c.said), init).port())
			if err != nil || got.Version != c.want {
				t.Errorf("version %q, %v; want %q", got.Version, err, c.want)
			}
		})
	}
	for _, c := range []struct {
		name, said, want string
	}{
		{"SSH 1", "SSH-1.5-old\r\n", "SSH 2"},
		{"no software version", "SSH-2.0-\r\n", "version"},
		{"escape in the version", "SSH-2.0-Cisco\x1b[31m\r\n", "version"},
		{"256 bytes", "SSH-2.0-" + strings.Repeat("x", 246) + "\r\n", "version line: a line over 255 bytes"},
		{"1025 lines before", strings.Repeat("Welcome\r\n", 1025) + "SSH-2.0-Cisco-1.25\r\n", "version line: over 1024 lines before it"},
		{"long line before", strings.Repeat("x", 300) + "\r\nSSH-2.0-Cisco-1.25\r\n", "version line"},
		{"closed", "Welcome\r\n", "closed by the device"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := read(t, says(t, []byte(c.said)).port())
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%+v, %v; want an error naming %q", got, err, c.want)
			}
		})
	}
}

// TestReadOfferLists: the kex list loses the ext-info and strict-kex
// markers; the cipher and MAC lists are the client-to-server ones; an empty
// list is empty.
func TestReadOfferLists(t *testing.T) {
	d := says(t, version("SSH-2.0-Cisco-1.25"), packet(kexinit(
		"ext-info-s,curve25519-sha256,kex-strict-s-v00@openssh.com",
		"rsa-sha2-512,ssh-rsa",
		"aes256-ctr,aes128-ctr", "aes256-gcm@openssh.com",
		"", "hmac-sha2-256",
	), 7))
	got, err := read(t, d.port())
	if err != nil {
		t.Fatal(err)
	}
	want := Offer{Version: "Cisco-1.25", Lists: lists([]string{"curve25519-sha256"}, []string{"rsa-sha2-512", "ssh-rsa"}, []string{"aes256-ctr", "aes128-ctr"}, nil)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadOffer:\n got %+v\nwant %+v", got, want)
	}
}

// TestReadOfferPacket: the first packet must be a KEXINIT of 35000 bytes
// or fewer, whole, and of names as SSH spells them (sshalgorithms.ValidName).
func TestReadOfferPacket(t *testing.T) {
	init := kexinit("curve25519-sha256", "ssh-ed25519", "aes256-ctr", "aes256-ctr", "hmac-sha1", "hmac-sha1")
	// The packet's padding brings it to size bytes, its length field included.
	sized := func(size int) []byte { return packet(init, size-4-1-len(init)) }
	if got := len(sized(35000)); got != 35000 {
		t.Fatalf("sized(35000) is %d bytes", got)
	}
	if _, err := read(t, says(t, version("SSH-2.0-Cisco-1.25"), sized(35000)).port()); err != nil {
		t.Errorf("a packet of 35000 bytes: %v", err)
	}
	long := strings.Repeat("a", 64) // RFC 4251 6: a name of 64 bytes at most
	if got, err := read(t, says(t, version("SSH-2.0-Cisco-1.25"), packet(kexinit("curve25519-sha256", long), 4)).port()); err != nil || !slices.Equal(got.Lists[sshalgorithms.HostKey], []string{long}) {
		t.Errorf("a name of 64 bytes: %q, %v", got.Lists[sshalgorithms.HostKey], err)
	}
	truncated := slices.Clone(init)
	binary.BigEndian.PutUint32(truncated[17:], 1000) // the kex list's length
	for _, c := range []struct {
		name string
		said []byte
		want string
	}{
		{"35001 bytes", sized(35001), "35000"},
		{"largest length", []byte{0xff, 0xff, 0xff, 0xff, 4}, "35000"},
		{"not KEXINIT", packet(append([]byte{21}, "newkeys"...), 4), "message 21, not KEXINIT"},
		{"no payload", packet(nil, 4), "not KEXINIT"},
		{"padding past the packet", []byte{0, 0, 0, 8, 9, 20, 0, 0, 0, 0, 0, 0, 0}, "padding"},
		{"padding the whole packet", []byte{0, 0, 0, 8, 8, 20, 0, 0, 0, 0, 0, 0}, "padding"},
		{"truncated list", packet(truncated, 4), "KEXINIT"},
		{"short", packet(init[:30], 4), "KEXINIT"},
		{"escape in a name", packet(kexinit("curve25519-sha256\x1b[2J", "ssh-ed25519"), 4), "KEXINIT: a name not as SSH spells one"},
		{"space in a name", packet(kexinit("curve25519-sha256", "ssh-ed25519 x"), 4), "KEXINIT: a name not as SSH spells one"},
		{"empty name", packet(kexinit("curve25519-sha256,,x", "ssh-ed25519"), 4), "KEXINIT: a name not as SSH spells one"},
		{"name over 64 bytes", packet(kexinit("curve25519-sha256", strings.Repeat("a", 65)), 4), "KEXINIT: a name not as SSH spells one"},
		{"closed in the packet", sized(35000)[:100], "closed by the device"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := read(t, says(t, version("SSH-2.0-Cisco-1.25"), c.said).port())
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%+v, %v; want an error naming %q", got, err, c.want)
			}
		})
	}
}

// TestReadOfferSkipsIgnoreAndDebug: SSH_MSG_IGNORE and SSH_MSG_DEBUG before
// the KEXINIT are skipped (RFC 4253 11.2, 11.3), as x/crypto and OpenSSH
// skip them, up to 64 of them; more, or a device that sends them without
// end, is refused.
func TestReadOfferSkipsIgnoreAndDebug(t *testing.T) {
	init := packet(kexinit("curve25519-sha256", "ssh-ed25519", "aes256-ctr", "aes256-ctr", "hmac-sha1", "hmac-sha1"), 4)
	ignore := packet([]byte{2, 0, 0, 0, 3, 'a', 'b', 'c'}, 4)
	// always_display, the message, and its language tag.
	debug := packet([]byte{4, 1, 0, 0, 0, 2, 'h', 'i', 0, 0, 0, 0}, 4)
	skipped := func(n int) [][]byte {
		out := [][]byte{version("SSH-2.0-Cisco-1.25")}
		for i := range n {
			out = append(out, [][]byte{ignore, debug}[i%2])
		}
		return out
	}
	for _, said := range [][][]byte{
		{version("SSH-2.0-Cisco-1.25"), ignore, init},
		{version("SSH-2.0-Cisco-1.25"), debug, init},
		append(skipped(64), init),
	} {
		got, err := read(t, says(t, said...).port())
		if err != nil || got.Version != "Cisco-1.25" || !slices.Equal(got.Lists[sshalgorithms.Kex], []string{"curve25519-sha256"}) {
			t.Errorf("%d packets: %+v, %v", len(said)-1, got, err)
		}
	}
	const refused = "KEXINIT: over 64 IGNORE and DEBUG messages before it"
	if _, err := read(t, says(t, append(skipped(65), init)...).port()); err == nil || err.Error() != refused {
		t.Errorf("65 before the KEXINIT: %v, want %s", err, refused)
	}
	endless := newDevice(t, func(_ *device, conn net.Conn, r *bufio.Reader) {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := r.ReadString('\n'); err != nil {
			return
		}
		if _, err := conn.Write(version("SSH-2.0-Cisco-1.25")); err != nil {
			return
		}
		for {
			if _, err := conn.Write(ignore); err != nil {
				return // the client has gone
			}
		}
	})
	if _, err := read(t, endless.port()); err == nil || err.Error() != refused {
		t.Errorf("IGNORE without end: %v, want %s", err, refused)
	}
}

// TestReadOfferTimeout: a device that accepts and says nothing ends the read
// at timeout, an error of a deadline in few words.
func TestReadOfferTimeout(t *testing.T) {
	d := silent(t)
	_, err := ReadOffer(context.Background(), "127.0.0.1", d.port(), 200*time.Millisecond)
	if !errors.Is(err, os.ErrDeadlineExceeded) || err.Error() != "version line: timed out" {
		t.Errorf("err %v, want version line: timed out", err)
	}
}

// TestReadOfferCancel: a cancel ends the read at once with the context's
// error.
func TestReadOfferCancel(t *testing.T) {
	d := silent(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := ReadOffer(ctx, "127.0.0.1", d.port(), time.Minute)
		done <- err
	}()
	select {
	case <-d.accepted:
	case err := <-done:
		t.Fatalf("returned before the device accepted: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err %v, want context.Canceled", err)
		}
	case <-time.After(10 * time.Second): // the read's own timeout is a minute
		t.Fatal("the cancel did not end the read")
	}
}

// TestReadOfferRefused: a port where nothing listens is a connect error in
// the kernel's words, without the addresses.
func TestReadOfferRefused(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	_, err = read(t, port)
	if !errors.Is(err, syscall.ECONNREFUSED) || err.Error() != "connect: connection refused" {
		t.Errorf("err %v, want connect: connection refused", err)
	}
}

// TestReadOfferLeavesNoGoroutine: once ReadOffer returns, read, timed out,
// refused, or cancelled, none of its goroutines is left.
func TestReadOfferLeavesNoGoroutine(t *testing.T) {
	before := runtime.NumGoroutine()
	func() {
		t.Run("read", TestReadOfferLists)
		t.Run("timeout", TestReadOfferTimeout)
		t.Run("cancel", TestReadOfferCancel)
		t.Run("refused", TestReadOfferRefused)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Fatalf("%d goroutines, %d before:\n%s", runtime.NumGoroutine(), before, buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(10 * time.Millisecond) // a poll of the condition
	}
}
