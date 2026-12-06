package native

import (
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Unread is a host-key type the device offers that native did not read, and why
// in few words: "prohibited", "x/crypto can't read it", or the handshake's failure.
type Unread struct{ Type, Why string }

// The reasons a type is unread with no failure: karvi or the site prohibits
// each of its names, or x/crypto cannot read it. Any other reason is a
// failure to read it.
const (
	UnreadProhibited = "prohibited"
	UnreadCantRead   = cantRead
)

// ScanHostKeys reads each host key the device offers (deviceHostKey: its KEXINIT
// host-key list): one key exchange per key type, each on its own connection,
// offering that type's algorithms alone (an RSA key's rsa-sha2-512, rsa-sha2-256,
// ssh-rsa), with every kex, cipher and MAC native implements less karvi's
// prohibited names and prohibit. Each handshake stops at the host key: no
// authentication. keys are in the device's order, one per key type; unread names
// each type not read.
//
// A type's offer is the device's names for it that native offers
// (checkLists). With none, no connection is made: the type is unread as
// prohibited when karvi or prohibit prohibits each of the device's names
// for it, else as one x/crypto cannot read. timeout bounds each connection.
func ScanHostKeys(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) (keys []hostkey.Presented, unread []Unread) {
	var types []string
	names := map[string][]string{}
	for _, name := range deviceHostKey {
		keyType := hostkey.KeyType(name)
		if _, seen := names[keyType]; !seen {
			types = append(types, keyType)
		}
		names[keyType] = append(names[keyType], name)
	}
	lists, err := checkLists(prohibit)
	target := net.JoinHostPort(address, strconv.Itoa(port))
	for _, keyType := range types {
		if err != nil {
			unread = append(unread, Unread{keyType, err.Error()})
			continue
		}
		offered := slices.DeleteFunc(slices.Clone(lists[sshalgorithms.HostKey]), func(algorithm string) bool {
			return !slices.Contains(names[keyType], algorithm)
		})
		if len(offered) == 0 {
			why := UnreadCantRead
			if !slices.ContainsFunc(names[keyType], func(name string) bool {
				return !sshalgorithms.ProhibitedWith(sshalgorithms.HostKey, name, prohibit)
			}) {
				why = UnreadProhibited
			}
			unread = append(unread, Unread{keyType, why})
			continue
		}
		key, why := scanKey(ctx, target, lists, offered, timeout)
		if key == nil {
			unread = append(unread, Unread{keyType, why})
			continue
		}
		keys = append(keys, hostkey.Presented{Type: key.Type(), Wire: key.Marshal()})
	}
	return keys, unread
}

// errHostKeyRead ends a scan's handshake once the device's host key is in.
var errHostKeyRead = errors.New("host key read")

// scanKey runs one key exchange offering hostKeys alone and returns the
// device's host key; with none, why in few words.
func scanKey(ctx context.Context, target string, lists sshalgorithms.Lists, hostKeys []string, timeout time.Duration) (ssh.PublicKey, string) {
	var key ssh.PublicKey
	config := &ssh.ClientConfig{
		Config:            sshConfig(lists),
		HostKeyAlgorithms: hostKeys,
		HostKeyCallback: func(_ string, _ net.Addr, presented ssh.PublicKey) error {
			key = presented
			return errHostKeyRead
		},
	}
	why, _ := handshake(ctx, target, timeout, config)
	return key, why
}

// KeyAnswer is the device's answer for one operator key.
type KeyAnswer struct {
	Path string
	// Answer is "takes", "refused", or "skipped"; Why says why it was
	// skipped (x/crypto can't read it, a passphrase, no algorithm in common)
	// or why the query failed. A query that failed is "failed".
	Answer, Why string
	// Algorithm is the signature algorithm the query named, for a key taken.
	Algorithm string
}

// KeysTaken asks the device, as user, whether it takes each key file in paths
// (read as a session reads it): the public-key query alone, so a key it takes is
// never signed with and nothing logs in. Each key on its own connection, with
// every method native implements less the prohibited names. Answers in paths' order.
//
// A key file native passes over is skipped in a session's words
// (KeyPassed), and so is a key whose every signature algorithm karvi or
// prohibit prohibits. timeout bounds each connection.
func KeysTaken(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []KeyAnswer {
	lists, err := checkLists(prohibit)
	target := net.JoinHostPort(address, strconv.Itoa(port))
	answers := make([]KeyAnswer, 0, len(paths))
	for _, path := range paths {
		answer := KeyAnswer{Path: path}
		signer, readErr := readSigner(path)
		var algorithms []string
		if readErr == nil {
			algorithms = slices.DeleteFunc(slices.Clone(signer.Algorithms()), func(algorithm string) bool {
				return sshalgorithms.ProhibitedWith(sshalgorithms.HostKey, algorithm, prohibit)
			})
		}
		switch {
		case readErr != nil:
			answer.Answer, answer.Why = "skipped", passedWhy(readErr)
		case len(algorithms) == 0:
			answer.Answer, answer.Why = "skipped", "prohibited"
		case err != nil:
			answer.Answer, answer.Why = "failed", err.Error()
		default:
			answer.Answer, answer.Why, answer.Algorithm = askKey(ctx, target, user, &querySigner{key: signer.PublicKey(), algorithms: algorithms}, lists, timeout)
		}
		answers = append(answers, answer)
	}
	return answers
}

// askKey sends query's public-key query on one connection: the device's
// answer, why, and the algorithm the query named for a key taken.
func askKey(ctx context.Context, target, user string, query *querySigner, lists sshalgorithms.Lists, timeout time.Duration) (answer, why, algorithm string) {
	config := &ssh.ClientConfig{
		Config: sshConfig(lists),
		User:   user,
		Auth:   []ssh.AuthMethod{ssh.PublicKeys(query)},
		// The query sends no secret and trusts no key: it judges none.
		HostKeyAlgorithms: lists[sshalgorithms.HostKey],
		HostKeyCallback:   ssh.InsecureIgnoreHostKey(),
	}
	why, err := handshake(ctx, target, timeout, config)
	switch {
	case query.taken != "":
		return "takes", "", query.taken
	case err == nil: // the "none" request let it in
		return "skipped", "device needs no login", ""
	case strings.Contains(err.Error(), "ssh: no common public key signature algorithm"):
		// x/crypto found none of the key's algorithms in the device's
		// server-sig-algs, nor the key's own type to fall back on: it
		// sent no query.
		return "skipped", "no algorithm in common", ""
	case authFailed(err):
		return "refused", "", ""
	}
	return "failed", why, ""
}

// errQueried ends the public-key method once the device has answered the
// query: nothing is signed.
var errQueried = errors.New("key queried, not signed")

// querySigner is a key that asks and never signs: it holds the public key
// alone. x/crypto calls SignWithAlgorithm only once the device has answered
// the query with SSH_MSG_USERAUTH_PK_OK (RFC 4252 7), so the call records
// the device's yes and the algorithm the query named, and its error ends
// the attempt unsigned. x/crypto calls it on the handshake's own goroutine.
type querySigner struct {
	key        ssh.PublicKey
	algorithms []string
	taken      string
}

func (q *querySigner) PublicKey() ssh.PublicKey { return q.key }

// Algorithms are the key's algorithms not prohibited, in a session's order
// (algorithmSigner): the query names the first the device lists.
func (q *querySigner) Algorithms() []string { return q.algorithms }

func (q *querySigner) Sign(io.Reader, []byte) (*ssh.Signature, error) { return nil, errQueried }

func (q *querySigner) SignWithAlgorithm(_ io.Reader, _ []byte, algorithm string) (*ssh.Signature, error) {
	q.taken = algorithm
	return nil, errQueried
}

// checkLists are what the check offers: every name native implements,
// karvi's ranked names first, less karvi's prohibited names and prohibit,
// by a session's own rule (offer), the libssh alias's included.
func checkLists(prohibit []string) (sshalgorithms.Lists, error) {
	every := sshalgorithms.Ranked()
	for kind, names := range Methods().Implemented {
		every[kind] = append(every[kind], names...)
	}
	// Not aes128-cbc: x/crypto cannot use it beside the encrypt-then-MAC MACs.
	lists, _, err := offer(every, append(slices.Clone(prohibit), "aes128-cbc"))
	return lists, err
}

// sshConfig is lists' kex, cipher, and MAC lists as x/crypto takes them.
func sshConfig(lists sshalgorithms.Lists) ssh.Config {
	return ssh.Config{KeyExchanges: lists[sshalgorithms.Kex], Ciphers: lists[sshalgorithms.Ciphers], MACs: lists[sshalgorithms.MACs]}
}

// handshake runs x/crypto's handshake with config on one connection to
// target, bounded by timeout and ctx, and closes the connection; a callback
// of config may end it early with its error. On a failure it returns why in
// few words beside x/crypto's error: ctx's error; timed out; connect: and
// the kernel's words; no ALGORITHM in common; else the connection's end
// (endText).
func handshake(ctx context.Context, target string, timeout time.Duration, config *ssh.ClientConfig) (string, error) {
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := (&net.Dialer{}).DialContext(bounded, "tcp", target)
	if err == nil {
		defer raw.Close()
		// The timeout and a cancel end the handshake at once.
		stop := context.AfterFunc(bounded, func() { _ = raw.Close() })
		defer stop()
		var conn ssh.Conn
		if conn, _, _, err = ssh.NewClientConn(raw, target, config); err == nil {
			_ = conn.Close()
			return "", nil
		}
	}
	var negotiation *ssh.AlgorithmNegotiationError
	switch {
	case ctx.Err() != nil:
		return ctx.Err().Error(), err
	case bounded.Err() != nil:
		return "timed out", err
	case raw == nil:
		return "connect: " + endText(err), err
	case errors.As(err, &negotiation):
		if kind, named := negotiatedKinds[negotiation.What]; named {
			return "no " + kind.Label() + " in common", err
		}
	}
	return endText(err), err
}
