package native

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/devsession"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/platform"
	"golang.org/x/crypto/ssh"
)

func startFake(t *testing.T, opts fakedevice.Options) *fakedevice.Server {
	t.Helper()
	srv, err := fakedevice.Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv
}

func trustStore(t *testing.T, content string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "karvi")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "known_hosts")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// entry is a known_hosts line for the fake under its host-key identity.
func entry(srv *fakedevice.Server, authorizedKey string) string {
	return fmt.Sprintf("[fake-iosxe]:%d %s\n", srv.Port(), authorizedKey)
}

func dialRequest(srv *fakedevice.Server, mode hostkey.Mode, file string) DialRequest {
	return DialRequest{
		Host: "fake-iosxe", Address: "127.0.0.1", Port: srv.Port(), Username: "netops",
		Password:       func(f func([]byte) error) error { return f([]byte("pw")) },
		Policy:         hostkey.Policy{Mode: mode, KnownHostsFile: file},
		ConnectTimeout: 5 * time.Second, HandshakeTimeout: 5 * time.Second,
		Term: "xterm",
	}
}

func openSession(t *testing.T, s devsession.Stream, name string) *devsession.Session {
	t.Helper()
	def, _ := platform.Builtin(name)
	session, err := devsession.Open(context.Background(), s, devsession.Options{
		Definition:   def,
		EnableSecret: func(f func([]byte) error) error { return f([]byte("en")) },
		LoginTimeout: 5 * time.Second, PromptTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("session open: %v", err)
	}
	if err := session.Prepare(context.Background()); err != nil {
		t.Fatalf("session prepare: %v", err)
	}
	return session
}

func TestDialSessionOneConnectionOneShell(t *testing.T) {
	srv := startFake(t, fakedevice.Options{Enable: "en"})
	s, err := Dial(context.Background(), dialRequest(srv, hostkey.Insecure, filepath.Join(t.TempDir(), "absent")))
	if err != nil {
		t.Fatal(err)
	}
	session := openSession(t, s, "cisco_ios")
	clock := session.Execute(context.Background(), platform.Command{Text: "show clock", Timeout: 5 * time.Second})
	if clock.Err != nil || string(clock.Output) != "*10:00:00.000 UTC Tue Sep 15 2026\n" || clock.Prompt != "Router#" {
		t.Fatalf("show clock: %+v", clock)
	}
	bogus := session.Execute(context.Background(), platform.Command{Text: "show bogus", Timeout: 5 * time.Second})
	if bogus.ErrorCode != "device_command_error" || !session.Usable() {
		t.Fatalf("show bogus: %+v", bogus)
	}
	started := time.Now()
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("close after exit took %s", elapsed)
	}
	time.Sleep(100 * time.Millisecond)
	want := []string{"enable", "<secret>", "terminal length 0", "terminal width 512", "show clock", "show bogus", "exit"}
	if got := srv.Lines(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("lines %q, want %q", got, want)
	}
	if srv.Connections() != 1 || srv.Sessions() != 1 {
		t.Fatalf("connections=%d sessions=%d", srv.Connections(), srv.Sessions())
	}
	if ptys := srv.PTYRequests(); len(ptys) != 1 || ptys[0] != (fakedevice.PTYRequest{Term: "xterm", ModeBytes: 1}) {
		t.Fatalf("pty requests %+v", ptys)
	}
}

func TestDialAbortAfterTimeoutReturnsAtOnce(t *testing.T) {
	srv := startFake(t, fakedevice.Options{Delay: map[string]time.Duration{"show slow": 10 * time.Second}})
	s, err := Dial(context.Background(), dialRequest(srv, hostkey.Insecure, filepath.Join(t.TempDir(), "absent")))
	if err != nil {
		t.Fatal(err)
	}
	session := openSession(t, s, "cisco_ios")
	started := time.Now()
	r := session.Execute(context.Background(), platform.Command{Text: "show slow", Timeout: 300 * time.Millisecond})
	if r.ErrorCode != "command_timeout" || session.Usable() {
		t.Fatalf("show slow: %+v usable=%t", r, session.Usable())
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("timeout and close took %s", elapsed)
	}
}

// TestCloseEndsAtTheJobsEnd: a close waiting for a shell the device does
// not end (exit in configuration mode only leaves it) shuts the connection
// at once when the job ends, during the close or before it: the stopped
// daemon's floor of 2 s for a job's accounting is not reached.
func TestCloseEndsAtTheJobsEnd(t *testing.T) {
	for _, during := range []bool{true, false} {
		t.Run(map[bool]string{true: "during", false: "before"}[during], func(t *testing.T) {
			srv := startFake(t, fakedevice.Options{Enable: "en"})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			s, err := Dial(ctx, dialRequest(srv, hostkey.Insecure, filepath.Join(t.TempDir(), "absent")))
			if err != nil {
				t.Fatal(err)
			}
			session := openSession(t, s, "cisco_ios")
			if r := session.Execute(context.Background(), platform.Command{Text: "configure terminal", Timeout: 5 * time.Second}); r.Err != nil {
				t.Fatalf("configure terminal: %+v", r)
			}
			if !during {
				cancel()
			}
			closed := make(chan struct{})
			go func() { _ = session.Close(); close(closed) }()
			if during {
				// The control: the close holds for the shell's end.
				select {
				case <-closed:
					t.Fatal("the close ended before the cancel: nothing held it")
				case <-time.After(300 * time.Millisecond):
				}
				cancel()
			}
			cancelled := time.Now()
			select {
			case <-closed:
			case <-time.After(10 * time.Second):
				t.Fatal("the close did not end")
			}
			if elapsed := time.Since(cancelled); elapsed > time.Second {
				t.Fatalf("the close ended %s after the cancel", elapsed)
			}
		})
	}
}

// TestKeepalives: requests on the
// interval that the device answers keep a slow command's session; a device
// gone silent ends the read under session_keepalive_timeout after the count
// of unanswered ones, well before the command timeout; interval 0 sends none.
func TestKeepalives(t *testing.T) {
	dial := func(t *testing.T, srv *fakedevice.Server, interval time.Duration) *devsession.Session {
		t.Helper()
		req := dialRequest(srv, hostkey.Insecure, filepath.Join(t.TempDir(), "absent"))
		req.KeepaliveInterval, req.KeepaliveCountMax = interval, 2
		s, err := Dial(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		session := openSession(t, s, "cisco_ios")
		t.Cleanup(func() { session.Close() })
		return session
	}
	t.Run("answered", func(t *testing.T) {
		srv := startFake(t, fakedevice.Options{Enable: "en", Delay: map[string]time.Duration{"show slow": 1500 * time.Millisecond}})
		session := dial(t, srv, 200*time.Millisecond)
		r := session.Execute(context.Background(), platform.Command{Text: "show slow", Timeout: 5 * time.Second})
		if r.Err != nil || !session.Usable() {
			t.Fatalf("show slow: %+v", r)
		}
		if n := srv.Keepalives(); n < 4 {
			t.Fatalf("the device received %d keepalives in 1.5s at 200ms", n)
		}
	})
	t.Run("unanswered", func(t *testing.T) {
		srv := startFake(t, fakedevice.Options{Enable: "en"})
		session := dial(t, srv, 200*time.Millisecond)
		started := time.Now()
		r := session.Execute(context.Background(), platform.Command{Text: "show mute", Timeout: 10 * time.Second})
		if r.ErrorCode != "session_keepalive_timeout" || r.ErrorCategory != "connection" || !r.Retryable || session.Usable() {
			t.Fatalf("show mute: %+v usable=%t", r, session.Usable())
		}
		if !strings.Contains(r.Err.Error(), "none of 2 keepalives sent every 200ms") {
			t.Fatalf("message: %v", r.Err)
		}
		// (count + 1) intervals from the last output, as OpenSSH counts.
		if elapsed := time.Since(started); elapsed < 550*time.Millisecond || elapsed > 1500*time.Millisecond {
			t.Fatalf("the silent device held the command %s, want about 600ms", elapsed)
		}
	})
	t.Run("off", func(t *testing.T) {
		srv := startFake(t, fakedevice.Options{Enable: "en", Delay: map[string]time.Duration{"show slow": 500 * time.Millisecond}})
		session := dial(t, srv, 0)
		if r := session.Execute(context.Background(), platform.Command{Text: "show slow", Timeout: 5 * time.Second}); r.Err != nil {
			t.Fatalf("show slow: %+v", r)
		}
		if n := srv.Keepalives(); n != 0 {
			t.Fatalf("the device received %d keepalives with the interval 0", n)
		}
	})
}

func TestDialHostKeyPolicies(t *testing.T) {
	first := startFake(t, fakedevice.Options{})
	file := trustStore(t, "")

	// accept-new: enrolled on the first open, matched on the next; the
	// enrollment is said through HostKeyNotice, once, with OpenSSH's label.
	var notices []platform.HostKeyNotice
	req := dialRequest(first, hostkey.AcceptNew, file)
	req.HostKeyNotice = func(n platform.HostKeyNotice) { notices = append(notices, n) }
	s, err := Dial(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	s.(*connection).Abort()
	content, _ := os.ReadFile(file)
	if got := string(content); got != strings.TrimSuffix(entry(first, first.HostKeys()[0]), "\n")+" karvi-auto-enrolled\n" {
		t.Fatalf("store after the first open: %q", got)
	}
	if len(notices) != 1 || notices[0].Code != platform.HostKeyEnrolled || notices[0].Label != "ED25519" {
		t.Fatalf("notices %+v", notices)
	}
	s, err = Dial(context.Background(), req)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	if len(notices) != 1 {
		t.Fatalf("the known key said enrolled again: %+v", notices)
	}
	s.(*connection).Abort()
	if first.Connections() != 2 {
		t.Fatalf("connections=%d, want one per open", first.Connections())
	}

	// Another key under the same identity.
	changed := startFake(t, fakedevice.Options{})
	store := trustStore(t, entry(changed, first.HostKeys()[0]))
	for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
		_, err := Dial(context.Background(), dialRequest(changed, mode, store))
		if errorcodes.Of(err) != "host_key_changed" || !strings.Contains(err.Error(), "enrolled=ssh-ed25519 SHA256:") || !strings.Contains(err.Error(), "presented=ssh-ed25519 SHA256:") {
			t.Fatalf("%s, changed key: %v", mode, err)
		}
	}
	if changed.Sessions() != 0 {
		t.Fatalf("a shell started after a changed key")
	}
	// insecure: accepted, nothing stored; the difference is a
	// host_key_mismatch_accepted notice with both fingerprints.
	notices = nil
	insecure := dialRequest(changed, hostkey.Insecure, store)
	insecure.HostKeyNotice = func(n platform.HostKeyNotice) { notices = append(notices, n) }
	s, err = Dial(context.Background(), insecure)
	if err != nil {
		t.Fatalf("insecure, changed key: %v", err)
	}
	s.(*connection).Abort()
	if len(notices) != 1 || notices[0].Code != platform.HostKeyMismatchAccepted ||
		len(notices[0].Enrolled) != 1 || len(notices[0].Presented) != 1 || notices[0].Enrolled[0] == notices[0].Presented[0] {
		t.Fatalf("insecure notices %+v", notices)
	}
	if after, _ := os.ReadFile(store); string(after) != entry(changed, first.HostKeys()[0]) {
		t.Fatalf("store changed: %q", after)
	}

	_, err = Dial(context.Background(), dialRequest(changed, hostkey.Secure, trustStore(t, "")))
	if errorcodes.Of(err) != "host_key_not_enrolled" {
		t.Fatalf("secure, unknown host: %v", err)
	}
}

// TestDialRefusesARevokedHostKey: a key the store marks @revoked for the
// device is host_key_revoked under accept-new, secure, and insecure, the
// connection closed before a shell and the store unchanged, with or without
// a plain line for the same key.
func TestDialRefusesARevokedHostKey(t *testing.T) {
	srv := startFake(t, fakedevice.Options{})
	key := srv.HostKeys()[0]
	for _, content := range []string{"@revoked " + entry(srv, key), entry(srv, key) + "@revoked * " + key + "\n"} {
		for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure, hostkey.Insecure} {
			store := trustStore(t, content)
			var notices []platform.HostKeyNotice
			req := dialRequest(srv, mode, store)
			req.HostKeyNotice = func(n platform.HostKeyNotice) { notices = append(notices, n) }
			s, err := Dial(context.Background(), req)
			if err == nil {
				s.(*connection).Abort()
			}
			if errorcodes.Of(err) != "host_key_revoked" || len(notices) != 0 {
				t.Errorf("%s, %q: %v %+v", mode, content, err, notices)
			}
			if after, _ := os.ReadFile(store); string(after) != content {
				t.Errorf("%s: store changed: %q", mode, after)
			}
		}
	}
	if srv.Sessions() != 0 {
		t.Fatalf("a shell started after a revoked key")
	}
}

func TestDialHostKeyAlgorithmChoice(t *testing.T) {
	srv := startFake(t, fakedevice.Options{ExtraHostKeys: []string{"ecdsa256", "rsa"}})
	keys := srv.HostKeys() // ed25519, ecdsa256, rsa

	// No entry: the strongest key is negotiated and enrolled.
	file := trustStore(t, "")
	s, err := Dial(context.Background(), dialRequest(srv, hostkey.AcceptNew, file))
	if err != nil {
		t.Fatal(err)
	}
	s.(*connection).Abort()
	if content, _ := os.ReadFile(file); !strings.Contains(string(content), " ssh-ed25519 ") {
		t.Fatalf("enrolled %q", content)
	}
	// An entry of another type: offering only that type matches it.
	for _, key := range keys[1:] {
		s, err := Dial(context.Background(), dialRequest(srv, hostkey.Secure, trustStore(t, entry(srv, key))))
		if err != nil {
			t.Fatalf("secure with %s enrolled: %v", strings.Fields(key)[0], err)
		}
		s.(*connection).Abort()
	}

	// A legacy device signing only with ssh-rsa is reachable and enrolled.
	legacy := startFake(t, fakedevice.Options{RSASHA1Only: true})
	file = trustStore(t, "")
	s, err = Dial(context.Background(), dialRequest(legacy, hostkey.AcceptNew, file))
	if err != nil {
		t.Fatalf("legacy device: %v", err)
	}
	session := openSession(t, s, "cisco_ios")
	if r := session.Execute(context.Background(), platform.Command{Text: "show clock", Timeout: 5 * time.Second}); r.Err != nil {
		t.Fatalf("legacy show clock: %+v", r)
	}
	session.Close()
	if content, _ := os.ReadFile(file); !strings.Contains(string(content), " ssh-rsa ") {
		t.Fatalf("legacy enrolled %q", content)
	}

	// The store holds a key type the device no longer offers.
	onlyEd25519 := startFake(t, fakedevice.Options{})
	_, err = Dial(context.Background(), dialRequest(onlyEd25519, hostkey.AcceptNew, trustStore(t, entry(onlyEd25519, keys[2]))))
	if errorcodes.Of(err) != "host_key_changed" || !strings.Contains(err.Error(), "enrolled=ssh-rsa SHA256:") || !strings.Contains(err.Error(), "offered: ssh-ed25519") {
		t.Fatalf("enrolled type not offered: %v", err)
	}
}

// TestDialEnrolledTypeLeftOutOfTheList: an RSA key enrolled, a device that
// signs only with ssh-rsa, a list without ssh-rsa: the negotiation failed,
// naming both offers; the key may not have changed. With ssh-rsa in the
// list the key matches. An Ed25519 key enrolled: the device offers no
// algorithm of the enrolled type, so the key changed.
func TestDialEnrolledTypeLeftOutOfTheList(t *testing.T) {
	legacy := startFake(t, fakedevice.Options{RSASHA1Only: true})
	rsa := entry(legacy, legacy.HostKeys()[0])
	ed25519 := entry(legacy, startFake(t, fakedevice.Options{}).HostKeys()[0])
	hostKeys := func(names ...any) sshalgorithms.Lists {
		return sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"host-key": names})
	}
	for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
		for _, c := range []struct {
			name, store  string
			lists        sshalgorithms.Lists
			code, detail string
		}{
			{"RSA enrolled, no ssh-rsa in the list", rsa, hostKeys("rsa-sha2-512", "rsa-sha2-256"), "ssh_algorithm_negotiation_failed", "no host key algorithm in common: karvi offered rsa-sha2-512,rsa-sha2-256; the device offered ssh-rsa"},
			{"RSA enrolled, ssh-rsa in the list", rsa, hostKeys("rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"), "", ""},
			{"Ed25519 enrolled", ed25519, nil, "host_key_changed", "the device offers no key of the enrolled types (offered: ssh-rsa)"},
		} {
			req := dialRequest(legacy, mode, trustStore(t, c.store))
			req.Algorithms = c.lists
			s, err := Dial(context.Background(), req)
			if err == nil {
				s.(*connection).Abort()
			}
			if errorcodes.Of(err) != c.code || (err != nil && !strings.Contains(err.Error(), c.detail)) {
				t.Errorf("%s, %s: %v", mode, c.name, err)
			}
		}
	}
}

func TestDialOpenFailures(t *testing.T) {
	srv := startFake(t, fakedevice.Options{Password: "other"})
	absent := filepath.Join(t.TempDir(), "absent")

	s, err := Dial(context.Background(), dialRequest(srv, hostkey.Insecure, absent))
	if errorcodes.Of(err) != "authentication_failed" || strings.Contains(err.Error(), "pw") {
		t.Fatalf("wrong password: %v", err)
	}
	if s != nil {
		t.Fatalf("a failed dial returned a stream: %#v", s)
	}
	alone := dialRequest(srv, hostkey.Insecure, absent)
	alone.NoKeyboardInteractive = true
	if _, err := Dial(context.Background(), alone); errorcodes.Message(err) != refusal(srv, "device refused password") {
		t.Fatalf("wrong password, the password method alone: %v", err)
	}

	refused := dialRequest(srv, hostkey.Insecure, absent)
	refused.Address = "127.0.0.2"
	_, err = Dial(context.Background(), refused)
	if errorcodes.Of(err) != "native_session_open_failed" || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("refused: %v", err)
	}

	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	go func() {
		for {
			conn, err := silent.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { conn.Close() })
		}
	}()
	hung := dialRequest(srv, hostkey.Insecure, absent)
	hung.Port = silent.Addr().(*net.TCPAddr).Port
	hung.HandshakeTimeout = 500 * time.Millisecond
	started := time.Now()
	_, err = Dial(context.Background(), hung)
	if errorcodes.Of(err) != "native_session_open_failed" || !strings.Contains(err.Error(), "did not complete within 500ms") || time.Since(started) > 2*time.Second {
		t.Fatalf("silent server: %v after %s", err, time.Since(started))
	}

	hung.HandshakeTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	started = time.Now()
	_, err = Dial(ctx, hung)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(started) > 2*time.Second {
		t.Fatalf("cancelled handshake: %v after %s", err, time.Since(started))
	}
}

// TestTheTrustStoresWaitIsNotTheHandshakes: a new device whose key waits on
// the store's lock, held by another process past the handshake timeout, stores
// its key and opens.
func TestTheTrustStoresWaitIsNotTheHandshakes(t *testing.T) {
	const timeout, held = 500 * time.Millisecond, 600 * time.Millisecond
	srv := startFake(t, fakedevice.Options{})
	req := dialRequest(srv, hostkey.AcceptNew, trustStore(t, ""))
	req.HandshakeTimeout = timeout
	stored := false
	req.HostKeyNotice = func(n platform.HostKeyNotice) { stored = n.Code == platform.HostKeyEnrolled }
	holder, err := os.Open(req.Policy.KnownHostsFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	time.AfterFunc(held, func() { holder.Close() }) // which ends the lock
	s, err := Dial(context.Background(), req)
	if err != nil {
		t.Fatalf("after %s, key stored %t: %v", time.Since(started), stored, err)
	}
	s.(*connection).Abort()
	if !stored || time.Since(started) < held {
		t.Fatalf("opened after %s, key stored %t: nothing waited on the lock", time.Since(started), stored)
	}
}

// TestADeviceSilentAfterItsKey: once the host key is judged the handshake is
// bounded as before it: by what its timeout has left, and by a cancel at once.
func TestADeviceSilentAfterItsKey(t *testing.T) {
	for _, tc := range []struct {
		cancelled      bool
		timeout, delay time.Duration
	}{
		{false, 700 * time.Millisecond, 100 * time.Millisecond},
		{true, time.Minute, 0},
	} {
		srv := startFake(t, fakedevice.Options{})
		port, freeze := freezingRelay(t, srv.Port(), tc.delay)
		req := dialRequest(srv, hostkey.AcceptNew, trustStore(t, ""))
		req.Port, req.HandshakeTimeout = port, tc.timeout
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var judged time.Time
		req.HostKeyNotice = func(platform.HostKeyNotice) {
			freeze()
			judged = time.Now()
			if tc.cancelled {
				cancel()
			}
		}
		ended := make(chan error, 1)
		go func() {
			_, err := Dial(ctx, req)
			ended <- err
		}()
		select {
		case err := <-ended:
			if tc.cancelled && !errors.Is(err, context.Canceled) || !tc.cancelled && !strings.Contains(fmt.Sprint(err), "did not complete within 700ms") {
				t.Errorf("cancelled %t: %v", tc.cancelled, err)
			}
			// The delay came at least twice before the key.
			if after := time.Since(judged); after > tc.timeout-2*tc.delay {
				t.Errorf("cancelled %t: ended %s after the key, with a timeout of %s for the whole handshake", tc.cancelled, after, tc.timeout)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("cancelled %t: the handshake did not end", tc.cancelled)
		}
	}
}

// TestALaterHostKeySetsNoDeadline: a device that shows another host key at a
// key exchange in an open session has it judged, and the session outlives the
// handshake timeout.
func TestALaterHostKeySetsNoDeadline(t *testing.T) {
	const timeout = 500 * time.Millisecond
	signer := func() ssh.Signer {
		file, _ := sshkeytest.Ed25519(t, "")
		key, err := ssh.ParsePrivateKey(file)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	first, second := signer(), signer()
	config := &ssh.ServerConfig{NoClientAuth: true, Config: ssh.Config{RekeyThreshold: 4 << 10}}
	config.AddHostKey(first)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	open := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		server, _, requests, err := ssh.NewServerConn(conn, config)
		if err != nil {
			return
		}
		go ssh.DiscardRequests(requests)
		<-open
		config.AddHostKey(second) // in the first one's place
		for range 2 {             // past the threshold, then the packet that finds it passed
			_, _, _ = server.SendRequest("fill", false, make([]byte, 8<<10))
		}
		_ = server.Wait()
	}()
	judged := make(chan struct{})
	c, err := connect(context.Background(), DialRequest{
		Host: "router1", Address: "127.0.0.1", Port: port, Username: "netops", HandshakeTimeout: timeout, exec: true,
		Policy:        hostkey.Policy{Mode: hostkey.Insecure, KnownHostsFile: trustStore(t, fmt.Sprintf("[router1]:%d %s", port, ssh.MarshalAuthorizedKey(first.PublicKey())))},
		HostKeyNotice: func(platform.HostKeyNotice) { close(judged) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.shut()
	close(open)
	select {
	case <-judged:
	case <-time.After(5 * time.Second):
		t.Fatal("the second host key was never judged")
	}
	select {
	case <-c.left:
		t.Fatalf("the open session ended: %v", c.cause)
	case <-time.After(timeout + 100*time.Millisecond):
	}
}

func TestFakeRefusesExec(t *testing.T) {
	srv := startFake(t, fakedevice.Options{})
	s, err := Dial(context.Background(), dialRequest(srv, hostkey.Insecure, filepath.Join(t.TempDir(), "absent")))
	if err != nil {
		t.Fatal(err)
	}
	defer s.(*connection).Abort()
	client := s.(*connection).client
	session, err := client.NewSession()
	if err != nil {
		t.Skipf("second channel refused before exec: %v", err)
	}
	defer session.Close()
	if err := session.Start("show version"); err == nil {
		t.Fatal("the fake accepted an exec request")
	}
	if lines := srv.Lines(); len(lines) != 1 || lines[0] != "exec: show version" {
		t.Fatalf("lines %q", lines)
	}
}

// TestNativeOffer: native offers karvi's ranked names x/crypto implements,
// then x/crypto's other defaults, less the prohibited names: the
// methods mock-up's native "on" rows. aes128-cbc, implemented and in no
// default list, is offered only when configured, and then the
// encrypt-then-MAC MACs are left out.
func TestNativeOffer(t *testing.T) {
	offered, dropped, err := offer(nil, nil)
	want := sshalgorithms.Lists{
		sshalgorithms.Kex: {"mlkem768x25519-sha256", "curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256",
			"diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256", "diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
		sshalgorithms.HostKey: {"ssh-mldsa-87", "ssh-mldsa-65", "ssh-mldsa44-ed25519", "ssh-mldsa-44", "ssh-ed25519",
			"ecdsa-sha2-nistp521", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
		sshalgorithms.Ciphers: {"aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes256-ctr", "aes192-ctr", "aes128-gcm@openssh.com", "aes128-ctr"},
		sshalgorithms.MACs:    {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512", "hmac-sha2-256", "hmac-sha1"},
	}
	if err != nil || dropped || !reflect.DeepEqual(offered, want) {
		t.Fatalf("defaults offered %v dropped=%t %v", offered, dropped, err)
	}
	offered, dropped, err = offer(sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"ciphers-append": []any{"aes128-cbc"}}), nil)
	if err != nil || !dropped || strings.Join(offered[sshalgorithms.Ciphers], ",") != "aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr,aes192-ctr,aes128-gcm@openssh.com,aes128-ctr,aes128-cbc" || strings.Join(offered[sshalgorithms.MACs], ",") != "hmac-sha2-512,hmac-sha2-256,hmac-sha1" {
		t.Fatalf("aes128-cbc offered %v dropped=%t %v", offered, dropped, err)
	}
	// A list of names native lacks gives way to x/crypto's own.
	offered, _, err = offer(sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"ciphers": []any{"aes256-cbc"}}), nil)
	if err != nil || strings.Join(offered[sshalgorithms.Ciphers], ",") != "aes128-gcm@openssh.com,aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes128-ctr,aes192-ctr,aes256-ctr" {
		t.Fatalf("aes256-cbc only: %v %v", offered[sshalgorithms.Ciphers], err)
	}
}

// TestNativeOfferProhibit: a name ssh-algorithms.prohibit names leaves
// native's offer, x/crypto's own defaults included. x/crypto sends
// curve25519-sha256@libssh.org beside curve25519-sha256 whenever its list
// lacks it, so prohibiting the alias takes curve25519-sha256 out too.
func TestNativeOfferProhibit(t *testing.T) {
	offered, _, err := offer(nil, []string{"ssh-rsa", "hmac-sha1", "diffie-hellman-group14-sha1"})
	if err != nil || slices.Contains(offered[sshalgorithms.HostKey], "ssh-rsa") || slices.Contains(offered[sshalgorithms.MACs], "hmac-sha1") ||
		slices.Contains(offered[sshalgorithms.Kex], "diffie-hellman-group14-sha1") || !slices.Contains(offered[sshalgorithms.Kex], "curve25519-sha256") {
		t.Fatalf("offered %v %v", offered, err)
	}
	offered, _, err = offer(nil, []string{"curve25519-sha256@libssh.org"})
	if err != nil || slices.Contains(offered[sshalgorithms.Kex], "curve25519-sha256") || slices.Contains(offered[sshalgorithms.Kex], "curve25519-sha256@libssh.org") || offered[sshalgorithms.Kex][0] != "mlkem768x25519-sha256" {
		t.Fatalf("alias prohibited: %v %v", offered[sshalgorithms.Kex], err)
	}
}

// TestNativeOfferWeakOnlyFromTheList: a list that leaves out a weak name
// turns it off; x/crypto's own defaults do not bring it back. The offer is
// karvi's ranked lists' (TestNativeOffer, which holds the weak names
// native implements) less that name. native has no aes256-cbc.
func TestNativeOfferWeakOnlyFromTheList(t *testing.T) {
	ranked, _, err := offer(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind sshalgorithms.Kind
		name string
	}{
		{sshalgorithms.Kex, "diffie-hellman-group14-sha1"},
		{sshalgorithms.HostKey, "ssh-rsa"},
		{sshalgorithms.Ciphers, "aes256-cbc"},
	} {
		without := func(names []string) []string {
			return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return name == c.name })
		}
		lists := sshalgorithms.Ranked()
		lists[c.kind] = without(lists[c.kind])
		want := ranked.Clone()
		want[c.kind] = without(want[c.kind])
		if offered, _, err := offer(lists, nil); err != nil || !reflect.DeepEqual(offered, want) {
			t.Errorf("%s left out: offered %v %v\nwant %v", c.name, offered, err, want)
		}
	}
}

func TestDialAlgorithmLists(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent")
	profile := func(p map[string]any) sshalgorithms.Lists { return sshalgorithms.Apply(sshalgorithms.Ranked(), p) }
	legacy := fakedevice.Options{RSASHA1Only: true, KeyExchanges: []string{"diffie-hellman-group14-sha1"}, Ciphers: []string{"aes128-ctr"}, MACs: []string{"hmac-sha1"}}
	cases := []struct {
		name   string
		device fakedevice.Options
		lists  sshalgorithms.Lists
		code   string
		detail string
	}{
		{"legacy device, defaults", legacy, nil, "", ""},
		{"aes128-cbc device, defaults", fakedevice.Options{Ciphers: []string{"aes128-cbc"}}, nil, "ssh_algorithm_negotiation_failed", "no cipher algorithm in common: karvi offered aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr,aes192-ctr,aes128-gcm@openssh.com,aes128-ctr; the device offered aes128-cbc"},
		{"group1-only device, defaults", fakedevice.Options{KeyExchanges: []string{"diffie-hellman-group1-sha1"}}, nil, "ssh_algorithm_negotiation_failed", "no key exchange algorithm in common"},
		{"group1-only device, a profile appending group1", fakedevice.Options{KeyExchanges: []string{"diffie-hellman-group1-sha1"}}, profile(map[string]any{"kex-append": []any{"diffie-hellman-group1-sha1"}}), "", ""},
		{"aes128-cbc device with ETM MACs, a profile appending aes128-cbc", fakedevice.Options{Ciphers: []string{"aes128-cbc"}, MACs: []string{"hmac-sha2-512-etm@openssh.com", "hmac-sha2-512"}}, profile(map[string]any{"ciphers-append": []any{"aes128-cbc"}}), "", ""},
		{"a MAC the device lacks", fakedevice.Options{MACs: []string{"hmac-sha1-96"}, Ciphers: []string{"aes128-ctr"}}, nil, "ssh_algorithm_negotiation_failed", "no MAC algorithm in common"},
		{"a replaced list leads, x/crypto's own follow", legacy, profile(map[string]any{"ciphers": []any{"aes256-gcm@openssh.com"}}), "", ""},
		{"group14-sha1 device, a kex list without it", fakedevice.Options{KeyExchanges: []string{"diffie-hellman-group14-sha1"}}, profile(map[string]any{"kex": []any{"curve25519-sha256", "ecdh-sha2-nistp256"}}), "ssh_algorithm_negotiation_failed", "no key exchange algorithm in common"},
		{"ssh-rsa device, a host-key list without it", fakedevice.Options{RSASHA1Only: true}, profile(map[string]any{"host-key": []any{"ssh-ed25519", "rsa-sha2-512", "rsa-sha2-256"}}), "ssh_algorithm_negotiation_failed", "no host key algorithm in common"},
	}
	for _, c := range cases {
		srv := startFake(t, c.device)
		req := dialRequest(srv, hostkey.Insecure, absent)
		req.Algorithms = c.lists
		s, err := Dial(context.Background(), req)
		if c.code == "" {
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			session := openSession(t, s, "generic")
			if r := session.Execute(context.Background(), platform.Command{Text: "show clock", Timeout: 5 * time.Second}); r.Err != nil {
				t.Fatalf("%s: show clock %+v", c.name, r)
			}
			session.Close()
			continue
		}
		if errorcodes.Of(err) != c.code || !strings.Contains(err.Error(), c.detail) {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}

// TestDialNamesTheNegotiatedAlgorithms: the debug line after the handshake
// names the key exchange, host-key algorithm, cipher, and MAC both sides use
// (EXAMPLES chapter 94), an AEAD cipher's MAC as <implicit>; a handshake that
// fails names none.
func TestDialNamesTheNegotiatedAlgorithms(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent")
	for _, c := range []struct {
		name   string
		device fakedevice.Options
		want   string
	}{
		{"GCM", fakedevice.Options{KeyExchanges: []string{"ecdh-sha2-nistp256"}, Ciphers: []string{"aes256-gcm@openssh.com"}}, "kex=ecdh-sha2-nistp256 hostkey=ssh-ed25519 cipher=aes256-gcm@openssh.com mac=<implicit>"},
		{"CTR", fakedevice.Options{KeyExchanges: []string{"ecdh-sha2-nistp521"}, Ciphers: []string{"aes256-ctr"}, MACs: []string{"hmac-sha2-256"}}, "kex=ecdh-sha2-nistp521 hostkey=ssh-ed25519 cipher=aes256-ctr mac=hmac-sha2-256"},
		{"no cipher in common", fakedevice.Options{Ciphers: []string{"aes128-cbc"}}, ""},
	} {
		srv := startFake(t, c.device)
		req := dialRequest(srv, hostkey.Insecure, absent)
		var lines []string
		req.Debug = func(line string) { lines = append(lines, line) }
		s, err := Dial(context.Background(), req)
		if err == nil {
			s.(devsession.Aborter).Abort() // no logout grace: the line is all the test reads
		}
		var got []string
		for _, line := range lines {
			if strings.HasPrefix(line, "native SSH connection negotiated ") {
				got = append(got, line)
			}
		}
		if c.want == "" {
			if err == nil || len(got) != 0 {
				t.Errorf("%s: err %v, negotiated lines %q; want a failure and none", c.name, err, got)
			}
			continue
		}
		want := fmt.Sprintf("native SSH connection negotiated target=%q address=127.0.0.1:%d %s", "fake-iosxe", srv.Port(), c.want)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("%s: err %v, negotiated lines %q, want %q", c.name, err, got, want)
		}
	}
}

// TestNegotiatedDirections: a cipher or MAC whose directions differ is
// written to-device/from-device, and an empty MAC is <implicit>.
func TestNegotiatedDirections(t *testing.T) {
	got := negotiated(ssh.NegotiatedAlgorithms{
		KeyExchange: "curve25519-sha256", HostKey: "rsa-sha2-512",
		Write: ssh.DirectionAlgorithms{Cipher: "aes256-ctr", MAC: "hmac-sha2-256"},
		Read:  ssh.DirectionAlgorithms{Cipher: "aes256-gcm@openssh.com"},
	})
	if want := "kex=curve25519-sha256 hostkey=rsa-sha2-512 cipher=aes256-ctr/aes256-gcm@openssh.com mac=hmac-sha2-256/<implicit>"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
