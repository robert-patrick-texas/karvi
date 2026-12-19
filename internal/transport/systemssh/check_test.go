package systemssh

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"golang.org/x/crypto/ssh"
)

// realSSH is this host's OpenSSH client; a host without one skips.
func realSSH(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	return bin
}

// loginOffer is LoginOffer with bin's answers asked first (Ask), as its
// caller asks them.
func loginOffer(ctx context.Context, cfg configload.Snapshot, bin, address string, port int, user string, prohibit []string, timeout time.Duration) (Login, error) {
	m, failed := Ask(cfg, bin)
	return LoginOffer(ctx, cfg, bin, m, failed, address, port, user, prohibit, timeout)
}

// checkDevice starts a fake device, closed at the test's end.
func checkDevice(t *testing.T, opts fakedevice.Options) *fakedevice.Server {
	t.Helper()
	srv, err := fakedevice.Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv
}

// TestLoginOfferReadsTheNoneAnswer: OpenSSH sends the "none" request alone
// and reads the device's answer: the methods it allows, in its order, and
// its server-sig-algs, the key types the fake takes (PublicKeyAlgorithms).
// The device records that one request, as the user given, and no other:
// no key, no password, no keyboard-interactive, no session.
func TestLoginOfferReadsTheNoneAnswer(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	for _, tc := range []struct {
		name string
		opts fakedevice.Options
		want Login
	}{
		{"every method", fakedevice.Options{PublicKeyAlgorithms: []string{"ssh-ed25519", "rsa-sha2-512"}},
			Login{Methods: []string{"password", "publickey", "keyboard-interactive"}, SigAlgs: []string{"ssh-ed25519", "rsa-sha2-512"}}},
		{"no keyboard-interactive", fakedevice.Options{NoKeyboardInteractive: true, PublicKeyAlgorithms: []string{"rsa-sha2-256", "ecdsa-sha2-nistp256", "ssh-ed25519"}},
			Login{Methods: []string{"password", "publickey"}, SigAlgs: []string{"rsa-sha2-256", "ecdsa-sha2-nistp256", "ssh-ed25519"}}},
		{"publickey alone", fakedevice.Options{NoPassword: true, NoKeyboardInteractive: true, PublicKeyAlgorithms: []string{"ssh-rsa"}},
			Login{Methods: []string{"publickey"}, SigAlgs: []string{"ssh-rsa"}}},
		{"no publickey", fakedevice.Options{NoPublicKey: true, PublicKeyAlgorithms: []string{"ssh-ed25519"}},
			Login{Methods: []string{"password", "keyboard-interactive"}, SigAlgs: []string{"ssh-ed25519"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := checkDevice(t, tc.opts)
			got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", srv.Port(), "jsmith", nil, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.Methods, tc.want.Methods) || !slices.Equal(got.SigAlgs, tc.want.SigAlgs) {
				t.Errorf("login %+v, want %+v", got, tc.want)
			}
			if logins := srv.Logins(); !slices.Equal(logins, []fakedevice.Login{{Method: "none", User: "jsmith", Result: "refused"}}) {
				t.Errorf("the device saw %+v, want the none request alone", logins)
			}
			if srv.Sessions() != 0 || srv.Connections() != 1 {
				t.Errorf("connections %d, sessions %d", srv.Connections(), srv.Sessions())
			}
		})
	}
	// x/crypto's own list when the fake sets none.
	srv := checkDevice(t, fakedevice.Options{})
	got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", srv.Port(), "jsmith", nil, 20*time.Second)
	if err != nil || len(got.SigAlgs) == 0 || !slices.Contains(got.SigAlgs, "ssh-ed25519") {
		t.Errorf("default server-sig-algs: %+v %v", got, err)
	}
}

// TestLoginOfferNoStoreNoSecretNoPrompt: the run names no configuration
// file, so neither the operator's nor the system's adds a key, an agent, a
// jump host, or a store; reads and writes no store (both known-hosts files
// /dev/null); offers no key file, no agent, no login method (so OpenSSH
// stops after "none"); runs nothing on the device (-N); never asks
// (BatchMode); and runs in a session of its own with no terminal, /dev/null
// on standard input, and the transport's environment alone.
func TestLoginOfferNoStoreNoSecretNoPrompt(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	t.Setenv("KARVI_CHECK_SENTINEL", "set")
	// The test's own standard input a pipe, not go test's /dev/null, so
	// ssh's /dev/null is LoginOffer's.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = stdin; r.Close(); w.Close() })
	dir := t.TempDir()
	record := filepath.Join(dir, "record")
	wrapper := filepath.Join(dir, "ssh")
	// stat's fields: 1 the pid, 6 the session, 7 the terminal.
	script := `#!/bin/sh
[ "$1" = -v ] || exec ` + bin + ` "$@"
stat() { [ "$6" = "$1" ] && echo "own session"; echo "terminal $7"; }
{
  printf 'arg %s\n' "$@"
  stat $(cat /proc/$$/stat)
  echo "stdin $(readlink /proc/$$/fd/0)"
  echo "sentinel ${KARVI_CHECK_SENTINEL:-none}"
} >` + record + `
exec ` + bin + ` "$@"
`
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	srv := checkDevice(t, fakedevice.Options{})
	if _, err := loginOffer(context.Background(), cfg, wrapper, "127.0.0.1", srv.Port(), "jsmith", nil, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	var args []string
	facts := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if arg, ok := strings.CutPrefix(line, "arg "); ok {
			args = append(args, arg)
		} else {
			facts[line] = true
		}
	}
	for _, want := range []string{"own session", "terminal 0", "stdin /dev/null", "sentinel none"} {
		if !facts[want] {
			t.Errorf("ssh ran without %q: %q", want, data)
		}
	}
	joined := " " + strings.Join(args, " ") + " "
	for _, want := range []string{
		" -E /dev/stdout ", " -F none ", " -N ", " -o BatchMode=yes ",
		" -o UserKnownHostsFile=/dev/null ", " -o GlobalKnownHostsFile=/dev/null ", " -o StrictHostKeyChecking=no ", " -o UpdateHostKeys=no ",
		" -o IdentityFile=none ", " -o IdentityAgent=none ",
		" -o PubkeyAuthentication=no ", " -o PasswordAuthentication=no ", " -o KbdInteractiveAuthentication=no ",
		" -o HostbasedAuthentication=no ", " -o GSSAPIAuthentication=no ",
		" -l jsmith ", " -- 127.0.0.1 ",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("ssh's arguments lack%q: %q", want, args)
		}
	}
	if !strings.HasSuffix(joined, " -- 127.0.0.1 ") {
		t.Errorf("the address is not last: %q", args)
	}
}

// TestLoginOfferOffersEveryMethodNotProhibited: the run offers every
// method OpenSSH implements, less karvi's prohibited names and prohibit. A
// device offering only a cipher OpenSSH implements beyond its defaults
// (aes128-cbc) is read; one offering only a name karvi prohibits
// (3des-cbc), or one prohibit names, is not: the error is OpenSSH's.
func TestLoginOfferOffersEveryMethodNotProhibited(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	read := checkDevice(t, fakedevice.Options{Ciphers: []string{"aes128-cbc"}, KeyExchanges: []string{"diffie-hellman-group14-sha1"}, MACs: []string{"hmac-sha1"}})
	if got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", read.Port(), "jsmith", nil, 20*time.Second); err != nil || len(got.Methods) == 0 {
		t.Errorf("a device of weak methods alone: %+v %v", got, err)
	}
	for _, tc := range []struct {
		opts     fakedevice.Options
		prohibit []string
		want     string
	}{
		{fakedevice.Options{Ciphers: []string{"3des-cbc"}}, nil, "no matching cipher found"},
		{fakedevice.Options{Ciphers: []string{"aes128-ctr"}}, []string{"aes128-ctr"}, "no matching cipher found"},
		{fakedevice.Options{KeyExchanges: []string{"curve25519-sha256"}}, []string{"curve25519-sha256", "curve25519-sha256@libssh.org"}, "no matching key exchange method found"},
	} {
		srv := checkDevice(t, tc.opts)
		got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", srv.Port(), "jsmith", tc.prohibit, 20*time.Second)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%+v, prohibit %q: %+v %v, want %q", tc.opts, tc.prohibit, got, err, tc.want)
		}
	}
}

// TestLoginOfferOffersTheWeakNames: the run offers OpenSSH's own defaults,
// then every other name it implements, the weak ones included though its
// defaults hold none (as OpenSSH 10.2's), less karvi's prohibited names.
func TestLoginOfferOffersTheWeakNames(t *testing.T) {
	cfg := shownConfig(t)
	dir := t.TempDir()
	standIn := testopenssh.Write(t, dir, testopenssh.Options{Methods: sshalgorithms.Methods{
		Implemented: sshalgorithms.Lists{
			sshalgorithms.Kex:     {"diffie-hellman-group14-sha1", "curve25519-sha256", "diffie-hellman-group1-sha1"},
			sshalgorithms.HostKey: {"ssh-rsa", "ssh-dss", "ssh-ed25519"},
			sshalgorithms.Ciphers: {"aes256-cbc", "3des-cbc", "aes256-ctr"},
			sshalgorithms.MACs:    {"hmac-sha1", "hmac-sha2-256"},
		},
		Defaults: sshalgorithms.Lists{
			sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519"},
			sshalgorithms.Ciphers: {"aes256-ctr"}, sshalgorithms.MACs: {"hmac-sha2-256"},
		},
	}})
	// The run's arguments, one to a line, before the stand-in refuses it.
	args := filepath.Join(dir, "args")
	recorder := filepath.Join(dir, "recorder")
	if err := os.WriteFile(recorder, []byte("#!/bin/sh\n[ \"$1\" = -v ] && printf '%s\\n' \"$@\" >'"+args+"'\nexec '"+standIn+"' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := loginOffer(context.Background(), cfg, recorder, "127.0.0.1", 22, "jsmith", nil, 5*time.Second); err == nil {
		t.Fatal("the stand-in let a run in")
	}
	data, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Split(string(data), "\n") {
		for _, option := range []string{"HostKeyAlgorithms=", "KexAlgorithms=", "Ciphers=", "MACs="} {
			if strings.HasPrefix(line, option) {
				got = append(got, line)
			}
		}
	}
	want := []string{
		"HostKeyAlgorithms=ssh-ed25519,ssh-rsa",
		"KexAlgorithms=curve25519-sha256,diffie-hellman-group14-sha1,diffie-hellman-group1-sha1",
		"Ciphers=aes256-ctr,aes256-cbc",
		"MACs=hmac-sha2-256,hmac-sha1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("offered\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestLoginOfferNothingLeftNamesEachOnce: when prohibit leaves a list
// empty, the error names each of OpenSSH's names once, though its defaults
// are among the names it implements.
func TestLoginOfferNothingLeftNamesEachOnce(t *testing.T) {
	lists := sshalgorithms.Lists{
		sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519", "ssh-rsa"},
		sshalgorithms.Ciphers: {"aes256-ctr"}, sshalgorithms.MACs: {"hmac-sha2-256"},
	}
	standIn := testopenssh.Write(t, t.TempDir(), testopenssh.Options{Methods: sshalgorithms.Methods{Implemented: lists, Defaults: lists}})
	_, err := loginOffer(context.Background(), shownConfig(t), standIn, "127.0.0.1", 22, "jsmith", []string{"ssh-ed25519", "ssh-rsa"}, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "system has no host key algorithm left to offer: each name of the list (ssh-ed25519,ssh-rsa) and") {
		t.Errorf("%v", err)
	}
}

// TestLoginOfferUnreached: a device that refuses the connection gives
// OpenSSH's line; one that never answers ends at the timeout, as
// context.DeadlineExceeded, within the bound. The error names the timeout
// only when it was the bound: a caller's shorter deadline is not it.
func TestLoginOfferUnreached(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := l.Addr().(*net.TCPAddr).Port
	l.Close()
	if got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", closed, "jsmith", nil, 20*time.Second); err == nil || !strings.Contains(err.Error(), "Connection refused") {
		t.Errorf("refused: %+v %v", got, err)
	}

	// The kernel completes the connection; nothing accepts it or answers.
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { silent.Close() })
	started := time.Now()
	got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", silent.Addr().(*net.TCPAddr).Port, "jsmith", nil, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) || err.Error() != "timed out after 1s: context deadline exceeded" {
		t.Errorf("silent device: %+v %v", got, err)
	}
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("a one-second bound took %s", took)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	started = time.Now()
	got, err = loginOffer(ctx, cfg, bin, "127.0.0.1", silent.Addr().(*net.TCPAddr).Port, "jsmith", nil, 30*time.Second)
	if !errors.Is(err, context.DeadlineExceeded) || err.Error() != "timed out: context deadline exceeded" {
		t.Errorf("silent device, the caller's deadline first: %+v %v", got, err)
	}
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("the caller's one-second deadline took %s", took)
	}
}

// TestLoginOfferNoneTaken: a device that takes the "none" request logs
// the user in with no secret: its method is none. The run ends there, long
// before its bound, and asks for no session.
func TestLoginOfferNoneTaken(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	port, channels := xcryptoDevice(t, &ssh.ServerConfig{NoClientAuth: true})
	started := time.Now()
	got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", port, "jsmith", nil, 30*time.Second)
	if err != nil || !slices.Equal(got.Methods, []string{"none"}) || len(got.SigAlgs) == 0 {
		t.Errorf("a device taking none: %+v %v", got, err)
	}
	if took := time.Since(started); took > 10*time.Second {
		t.Errorf("the run went on after the login: %s", took)
	}
	if n := channels.Load(); n != 0 {
		t.Errorf("ssh asked for %d channels", n)
	}
}

// xcryptoDevice serves config, given a host key here, on 127.0.0.1 until
// the test ends. It refuses every channel and counts them.
func xcryptoDevice(t *testing.T, config *ssh.ServerConfig) (port int, channels *atomic.Int32) {
	t.Helper()
	key, _ := sshkeytest.Ed25519(t, "")
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config.AddHostKey(signer)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	channels = new(atomic.Int32)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_, chans, reqs, err := ssh.NewServerConn(c, config)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for ch := range chans {
					channels.Add(1)
					ch.Reject(ssh.Prohibited, "none here")
				}
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, channels
}

// TestLoginOfferAfterABanner: a device's banner is read for no answer: one
// with no newline, which OpenSSH writes straight before its next line, one
// of 200 KiB, and one holding a line of an answer's form.
func TestLoginOfferAfterABanner(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	for _, banner := range []string{
		"Welcome to router1",
		strings.Repeat("B", 200<<10),
		"Welcome\ndebug1: kex_ext_info_client_parse: server-sig-algs=<ssh-dss>\ndebug1: Authentications that can continue: none\nAuthenticated to 192.0.2.10 ([192.0.2.10]:22) using \"none\".\n",
	} {
		port, _ := xcryptoDevice(t, &ssh.ServerConfig{
			PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, errors.New("refused") },
			BannerCallback:   func(ssh.ConnMetadata) string { return banner },
		})
		got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", port, "jsmith", nil, 20*time.Second)
		if err != nil || !slices.Equal(got.Methods, []string{"password"}) || len(got.SigAlgs) == 0 || slices.Contains(got.SigAlgs, "ssh-dss") {
			t.Errorf("a banner of %d bytes: %+v %v", len(banner), got, err)
		}
	}
}

// devicePacket is an unencrypted packet a device sends before any KEXINIT:
// SSH_MSG_DEBUG (kind 4), to be shown, or SSH_MSG_DISCONNECT (kind 1),
// code 2, with text and no language tag.
func devicePacket(kind byte, text string) []byte {
	payload := []byte{kind, 1} // DEBUG's always_display
	if kind == 1 {
		payload = binary.BigEndian.AppendUint32([]byte{kind}, 2)
	}
	payload = binary.BigEndian.AppendUint32(payload, uint32(len(text)))
	payload = binary.BigEndian.AppendUint32(append(payload, text...), 0)
	padding := 8 - (5+len(payload))%8
	if padding < 4 {
		padding += 8
	}
	packet := binary.BigEndian.AppendUint32(nil, uint32(1+len(payload)+padding))
	return append(append(append(packet, byte(padding)), payload...), make([]byte, padding)...)
}

// floodDevice is a device that sends its version line, then SSH_MSG_DEBUG
// messages, each to be shown, without end and before any KEXINIT. OpenSSH
// logs each, so the device decides how much it writes.
func floodDevice(t *testing.T) int {
	t.Helper()
	batch := slices.Repeat(devicePacket(4, strings.Repeat("A", 800)), 64)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if _, err := c.Write([]byte("SSH-2.0-flood\r\n")); err != nil {
					return
				}
				go func() { _, _ = bufio.NewReader(c).WriteTo(io.Discard) }()
				for {
					if _, err := c.Write(batch); err != nil {
						return
					}
				}
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

// TestLoginOfferDeviceTextIsNoAnswer: OpenSSH writes a device's own text
// inside its lines: its version line's comment, its debug messages, its
// disconnect message. Text of an answer's form there is no answer: the run
// fails as the device closes.
func TestLoginOfferDeviceTextIsNoAnswer(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	for _, tc := range []struct {
		name, version string
		packets       [][]byte
	}{
		{"debug messages", "SSH-2.0-router1", [][]byte{devicePacket(4, "debug1: x: server-sig-algs=<ssh-dss>"), devicePacket(4, "debug1: Authentications that can continue: none")}},
		{"bare debug messages", "SSH-2.0-router1", [][]byte{devicePacket(4, "server-sig-algs=<ssh-dss>"), devicePacket(4, "Authenticated to 192.0.2.10 ([192.0.2.10]:22) using \"none\".")}},
		{"version comment", "SSH-2.0-x debug1: Authentications that can continue: none", nil},
		{"disconnect message", "SSH-2.0-router1", [][]byte{devicePacket(1, "debug1: Authentications that can continue: none")}},
	} {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		go func() {
			c, err := l.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			if _, err := c.Write([]byte(tc.version + "\r\n")); err != nil {
				return
			}
			if _, err := bufio.NewReader(c).ReadString('\n'); err != nil {
				return
			}
			for _, p := range tc.packets {
				if _, err := c.Write(p); err != nil {
					return
				}
			}
		}()
		got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", l.Addr().(*net.TCPAddr).Port, "jsmith", nil, 20*time.Second)
		if err == nil || got.Methods != nil || got.SigAlgs != nil {
			t.Errorf("%s: %+v %v", tc.name, got, err)
		}
	}
}

// TestLoginOfferFloodBounded: a device flooding debug messages makes OpenSSH
// write hundreds of megabytes on standard error. LoginOffer keeps only the
// answer lines and a bounded tail, so its heap stays small; the run ends at
// its bound.
func TestLoginOfferFloodBounded(t *testing.T) {
	bin := realSSH(t)
	cfg := shownConfig(t)
	port := floodDevice(t)
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	var peak atomic.Uint64
	done, sampled := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(sampled)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.HeapInuse > peak.Load() {
				peak.Store(m.HeapInuse)
			}
			select {
			case <-done:
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	got, err := loginOffer(context.Background(), cfg, bin, "127.0.0.1", port, "jsmith", nil, 2*time.Second)
	close(done)
	<-sampled
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a flooding device: %+v %v", got, err)
	}
	grew := int64(peak.Load()) - int64(before.HeapInuse)
	t.Logf("the heap in use grew at most %d MiB", grew>>20)
	if grew > 64<<20 {
		t.Errorf("the heap in use grew %d MiB", grew>>20)
	}
}

// heldBytes is what l holds of OpenSSH's standard error. Each part is
// within its own bound: an answer line within lineSize, the line not ended
// within twice that, and the tail within twice tailSize.
func heldBytes(t *testing.T, l *loginLines) int {
	t.Helper()
	n := len(l.tail) + len(l.partial)
	for _, line := range l.answers {
		if len(line) > lineSize {
			t.Fatalf("an answer line of %d bytes", len(line))
		}
		n += len(line)
	}
	if len(l.partial) > 2*lineSize || len(l.tail) > 2*tailSize {
		t.Fatalf("the line not ended holds %d bytes, the tail %d", len(l.partial), len(l.tail))
	}
	return n
}

// TestLoginLinesBounded: loginLines keeps the first line of each answer
// form and a bounded tail of the rest, however much OpenSSH writes and
// however its writes cut lines. The first server-sig-algs line wins over a
// flood of later ones; the answer is read after the flood and after a
// line of 1 MiB, written in pieces; the failure is read from the tail.
func TestLoginLinesBounded(t *testing.T) {
	l := &loginLines{loggedIn: func() { t.Error("no none line was written") }}
	most := 0
	write := func(text string, size int) {
		for len(text) > 0 {
			n := min(size, len(text))
			if got, err := l.Write([]byte(text[:n])); got != n || err != nil {
				t.Fatalf("Write took %d of %d: %v", got, n, err)
			}
			text = text[n:]
			most = max(most, heldBytes(t, l))
		}
	}
	write("debug1: OpenSSH_10.2p1\r\ndebug1: kex_ext_info_client_parse: server-sig-algs=<ssh-ed25519,rsa-sha2-512>\r\n", 7)
	flood := strings.Repeat("debug1: Remote: "+strings.Repeat("A", 800)+"\r\n"+
		"debug1: kex_ext_info_client_parse: server-sig-algs=<"+strings.Repeat("x", 800)+">\r\n", 512)
	for range 64 { // 52 MiB
		write(flood, 32<<10)
	}
	write("debug1: Remote: "+strings.Repeat("B", 1<<20)+"\r\ndebug1: Authentications that can continue: publickey,password\r\n", 32<<10)
	write("debug1: No more authentication methods to try.\r\njsmith@192.0.2.10: Permission denied (publickey,password).\r\n", 5)
	t.Logf("loginLines held at most %d KiB", most>>10)
	if most > 512<<10 {
		t.Errorf("loginLines held %d KiB", most>>10)
	}
	got, answered := readLogin(l.answer())
	if !answered || !slices.Equal(got.Methods, []string{"publickey", "password"}) || !slices.Equal(got.SigAlgs, []string{"ssh-ed25519", "rsa-sha2-512"}) {
		t.Errorf("the answer: %+v %t", got, answered)
	}
	if err := loginFailure(l.rest(), nil, nil); err == nil || err.Error() != "jsmith@192.0.2.10: Permission denied (publickey,password)." {
		t.Errorf("the failure: %v", err)
	}
}

// TestLoginLinesNoneSplit: the "none" line ends the run however OpenSSH's
// writes cut it.
func TestLoginLinesNoneSplit(t *testing.T) {
	line := "Authenticated to 192.0.2.10 ([192.0.2.10]:22) using \"none\".\r\n"
	for cut := 1; cut < len(line); cut++ {
		calls := 0
		l := &loginLines{loggedIn: func() { calls++ }}
		l.Write([]byte("debug1: SSH2_MSG_SERVICE_ACCEPT received\r\n" + line[:cut]))
		l.Write([]byte(line[cut:]))
		got, _ := readLogin(l.answer())
		if calls == 0 || !slices.Equal(got.Methods, []string{"none"}) {
			t.Errorf("cut at %d: %d calls, %+v", cut, calls, got)
		}
	}
}

// TestLoginOfferWithoutOpenSSH: with no OpenSSH at binary, the error names
// the query that failed, and nothing else runs. With a stand-in that
// answers -Q and -G but not a session, the error says how ssh ended, and
// so it does for one that ends well, silent. One that fails before its log
// opens gives its line on standard error.
func TestLoginOfferWithoutOpenSSH(t *testing.T) {
	cfg := shownConfig(t)
	missing := filepath.Join(t.TempDir(), "ssh")
	if got, err := loginOffer(context.Background(), cfg, missing, "127.0.0.1", 22, "jsmith", nil, 5*time.Second); err == nil || !strings.Contains(err.Error(), missing+" -Q") {
		t.Errorf("no OpenSSH: %+v %v", got, err)
	}
	lists := sshalgorithms.Ranked()
	standIn := testopenssh.Write(t, t.TempDir(), testopenssh.Options{Methods: sshalgorithms.Methods{Implemented: lists, Defaults: lists}})
	if got, err := loginOffer(context.Background(), cfg, standIn, "127.0.0.1", 22, "jsmith", nil, 5*time.Second); err == nil || err.Error() != "ssh: exit status 255" {
		t.Errorf("a stand-in: %+v %v", got, err)
	}
	silent := filepath.Join(filepath.Dir(standIn), "silent")
	if err := os.WriteFile(silent, []byte("#!/bin/sh\n[ \"$1\" = -v ] && exit 0\nexec "+standIn+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := loginOffer(context.Background(), cfg, silent, "127.0.0.1", 22, "jsmith", nil, 5*time.Second); err == nil || err.Error() != "ssh: exit status 0" {
		t.Errorf("a silent stand-in: %+v %v", got, err)
	}
	early := filepath.Join(filepath.Dir(standIn), "early")
	if err := os.WriteFile(early, []byte("#!/bin/sh\n[ \"$1\" = -v ] && { echo \"Couldn't open logfile /dev/stdout\" >&2; exit 1; }\nexec "+standIn+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := loginOffer(context.Background(), cfg, early, "127.0.0.1", 22, "jsmith", nil, 5*time.Second); err == nil || err.Error() != "Couldn't open logfile /dev/stdout" {
		t.Errorf("a stand-in failing before its log: %+v %v", got, err)
	}
}

// TestReadLogin: the device's answer from OpenSSH's -v lines: the first
// server-sig-algs line, under any function's name, and the first
// "Authentications that can continue" line. No server-sig-algs line leaves
// SigAlgs nil; an empty one, empty. A login by "none" is the method none.
// Lines with neither are no answer.
func TestReadLogin(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       Login
		answered   bool
	}{
		{"openssh 10.2", "debug1: SSH2_MSG_EXT_INFO received\r\ndebug1: kex_ext_info_client_parse: server-sig-algs=<ssh-ed25519,rsa-sha2-512>\r\ndebug1: Authentications that can continue: publickey,password\r\ndebug1: Authentications that can continue: password\r\n",
			Login{Methods: []string{"publickey", "password"}, SigAlgs: []string{"ssh-ed25519", "rsa-sha2-512"}}, true},
		{"older name", "debug1: kex_input_ext_info: server-sig-algs=<ssh-rsa>\ndebug1: Authentications that can continue: keyboard-interactive\n",
			Login{Methods: []string{"keyboard-interactive"}, SigAlgs: []string{"ssh-rsa"}}, true},
		{"no server-sig-algs", "debug1: Authentications that can continue: publickey\n", Login{Methods: []string{"publickey"}}, true},
		{"empty server-sig-algs", "debug1: kex_ext_info_client_parse: server-sig-algs=<>\ndebug1: Authentications that can continue: publickey\n", Login{Methods: []string{"publickey"}, SigAlgs: []string{}}, true},
		{"none taken", "debug1: kex_ext_info_client_parse: server-sig-algs=<ssh-ed25519>\nAuthenticated to 192.0.2.10 ([192.0.2.10]:22) using \"none\".\n", Login{Methods: []string{"none"}, SigAlgs: []string{"ssh-ed25519"}}, true},
		{"the first server-sig-algs", "debug1: kex_ext_info_client_parse: server-sig-algs=<ssh-ed25519>\ndebug1: kex_ext_info_client_parse: server-sig-algs=<ssh-rsa>\ndebug1: Authentications that can continue: publickey\n",
			Login{Methods: []string{"publickey"}, SigAlgs: []string{"ssh-ed25519"}}, true},
		{"device text first", "debug1: Remote: server-sig-algs=<ssh-dss>\r\ndebug1: Remote: debug1: kex_ext_info_client_parse: server-sig-algs=<ssh-dss>\r\ndebug1: kex_ext_info_client_parse: server-sig-algs=<ssh-ed25519>\r\ndebug1: Authentications that can continue: publickey\r\n",
			Login{Methods: []string{"publickey"}, SigAlgs: []string{"ssh-ed25519"}}, true},
		{"device text", "debug1: Remote: server-sig-algs=<ssh-dss>\r\ndebug1: Remote: debug1: kex_ext_info_client_parse: server-sig-algs=<ssh-dss>\r\n" +
			"debug1: Remote protocol version 2.0, remote software version x debug1: Authentications that can continue: none\r\n" +
			"Received disconnect from 192.0.2.10 port 22:2: Authenticated to 192.0.2.10 ([192.0.2.10]:22) using \"none\".\r\n", Login{}, false},
		{"refused", "ssh: connect to host 192.0.2.10 port 22: Connection refused\n", Login{}, false},
	} {
		got, answered := readLogin(tc.text)
		if answered != tc.answered || !slices.Equal(got.Methods, tc.want.Methods) || !slices.Equal(got.SigAlgs, tc.want.SigAlgs) || (got.SigAlgs == nil) != (tc.want.SigAlgs == nil) {
			t.Errorf("%s: %+v %t, want %+v %t", tc.name, got, answered, tc.want, tc.answered)
		}
	}
}
