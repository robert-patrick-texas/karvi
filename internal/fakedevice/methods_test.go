package fakedevice

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// The tests here cover what `karvi ssh check` reads from a device: the
// offer, the host keys, server-sig-algs, the login methods, and the login
// log that shows which keys a client tried.

// start starts a server and closes it at the test's end.
func start(t *testing.T, opts Options) *Server {
	t.Helper()
	srv, err := Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv
}

// offer is a server's version line and its KEXINIT: the lists it offers,
// read off the wire before any key exchange, as `ssh check` reads a
// device's.
type offer struct {
	version                     string
	kex, hostKey, ciphers, macs []string
}

// readOffer sends a version line and reads the server's version line and
// KEXINIT, which go in the clear before the key exchange.
func readOffer(t *testing.T, srv *Server) offer {
	t.Helper()
	conn, err := net.DialTimeout("tcp", srv.Addr(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(conn, "SSH-2.0-offer_test\r\n"); err != nil {
		t.Fatal(err)
	}
	var o offer
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("no version line: %v", err)
		}
		if strings.HasPrefix(line, "SSH-") {
			o.version = strings.TrimRight(line, "\r\n")
			break
		}
	}
	var head [5]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		t.Fatal(err)
	}
	length, padding := binary.BigEndian.Uint32(head[:4]), int(head[4])
	body := make([]byte, length-1)
	if _, err := io.ReadFull(r, body); err != nil {
		t.Fatal(err)
	}
	payload := body[:len(body)-padding]
	if payload[0] != 20 { // SSH_MSG_KEXINIT
		t.Fatalf("message %d, want KEXINIT", payload[0])
	}
	rest := payload[17:] // the type and the 16-byte cookie
	next := func() []string {
		n := binary.BigEndian.Uint32(rest)
		list := string(rest[4 : 4+n])
		rest = rest[4+n:]
		if list == "" {
			return nil
		}
		return strings.Split(list, ",")
	}
	o.kex, o.hostKey = next(), next()
	o.ciphers, _ = next(), next()
	o.macs, _ = next(), next()
	return o
}

// keyTypes are the types of keys in authorized-keys form.
func keyTypes(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = strings.Fields(k)[0]
	}
	return out
}

// TestMethodListsSetTheOffer: the kex, cipher, and MAC lists are what the
// server offers, and so is the host-key list. Without one, the offer is
// today's: the ed25519 key's, then each extra key's. With one, the server
// serves only the keys it names, in its order, each signing with only the
// names given. A name no key signs with, an order the fake cannot offer, a
// host key type given twice, and a name x/crypto does not implement are
// refused. x/crypto adds the libssh name of curve25519-sha256 after it.
func TestMethodListsSetTheOffer(t *testing.T) {
	srv := start(t, Options{KeyExchanges: []string{"diffie-hellman-group14-sha256"}, Ciphers: []string{"aes256-ctr"}, MACs: []string{"hmac-sha2-512"}})
	got := readOffer(t, srv)
	// x/crypto adds its strict-kex marker to a server's kex list.
	if want := []string{"diffie-hellman-group14-sha256", "kex-strict-s-v00@openssh.com"}; !slices.Equal(got.kex, want) {
		t.Errorf("kex %q, want %q", got.kex, want)
	}
	if !slices.Equal(got.ciphers, []string{"aes256-ctr"}) || !slices.Equal(got.macs, []string{"hmac-sha2-512"}) {
		t.Errorf("ciphers %q, MACs %q", got.ciphers, got.macs)
	}
	for _, tc := range []struct{ list, want []string }{
		{[]string{"curve25519-sha256"}, []string{"curve25519-sha256", "curve25519-sha256@libssh.org", "kex-strict-s-v00@openssh.com"}},
		{[]string{"curve25519-sha256@libssh.org"}, []string{"curve25519-sha256@libssh.org", "kex-strict-s-v00@openssh.com"}},
	} {
		if got := readOffer(t, start(t, Options{KeyExchanges: tc.list})).kex; !slices.Equal(got, tc.want) {
			t.Errorf("kex %q offers %q, want %q", tc.list, got, tc.want)
		}
	}

	srv = start(t, Options{ExtraHostKeys: []string{"ecdsa256", "rsa"}})
	if got, want := readOffer(t, srv).hostKey, []string{"ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-256", "rsa-sha2-512", "ssh-rsa"}; !slices.Equal(got, want) {
		t.Errorf("the default host-key offer %q, want %q", got, want)
	}

	list := []string{"ssh-mldsa-65", "rsa-sha2-256", "rsa-sha2-512", "ecdsa-sha2-nistp256"}
	srv = start(t, Options{ExtraHostKeys: []string{"ecdsa256", "rsa", "mldsa65"}, HostKeyAlgorithms: list})
	if got := readOffer(t, srv).hostKey; !slices.Equal(got, list) {
		t.Errorf("host-key offer %q, want %q", got, list)
	}
	if got, want := keyTypes(srv.HostKeys()), []string{"ssh-mldsa-65", "ssh-rsa", "ecdsa-sha2-nistp256"}; !slices.Equal(got, want) {
		t.Errorf("served keys %q, want %q", got, want)
	}
	// The RSA key signs with only the names given: a client asking for
	// ssh-rsa finds nothing in common.
	_, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: []ssh.AuthMethod{ssh.Password("pw")}, HostKeyAlgorithms: []string{ssh.KeyAlgoRSA}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "no common algorithm for host key") {
		t.Errorf("a client asking for ssh-rsa: %v", err)
	}

	for _, tc := range []struct {
		name string
		opts Options
		want string
	}{
		{"a name no served key signs with", Options{HostKeyAlgorithms: []string{"ssh-ed25519", "ecdsa-sha2-nistp256"}}, `"ecdsa-sha2-nistp256"`},
		{"a certificate", Options{HostKeyAlgorithms: []string{"ssh-ed25519-cert-v01@openssh.com"}}, `"ssh-ed25519-cert-v01@openssh.com"`},
		{"the RSA names out of x/crypto's order", Options{ExtraHostKeys: []string{"rsa"}, HostKeyAlgorithms: []string{"rsa-sha2-512", "rsa-sha2-256"}}, "rsa-sha2-256,rsa-sha2-512"},
		{"a key's names apart", Options{ExtraHostKeys: []string{"rsa"}, HostKeyAlgorithms: []string{"rsa-sha2-256", "ssh-ed25519", "rsa-sha2-512"}}, "rsa-sha2-256,rsa-sha2-512,ssh-ed25519"},
		{"with RSASHA1Only", Options{RSASHA1Only: true, HostKeyAlgorithms: []string{"ssh-rsa"}}, "RSASHA1Only"},
		{"a host key type given twice", Options{ExtraHostKeys: []string{"rsa", "ecdsa256", "rsa"}}, `"rsa" is given twice`},
		{"a key exchange x/crypto lacks", Options{KeyExchanges: []string{"sntrup761x25519-sha512", "curve25519-sha256"}}, `"sntrup761x25519-sha512"`},
		{"a cipher x/crypto lacks", Options{Ciphers: []string{"aes256-ctr", "aes192-cbc"}}, `"aes192-cbc"`},
		{"a MAC x/crypto lacks", Options{MACs: []string{"umac-128-etm@openssh.com"}}, `"umac-128-etm@openssh.com"`},
		{"a login key type x/crypto lacks", Options{PublicKeyAlgorithms: []string{"ssh-ed25519", "ssh-dss"}}, `"ssh-dss"`},
	} {
		if srv, err := Start(tc.opts); err == nil {
			srv.Close()
			t.Errorf("%s: started", tc.name)
		} else if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want it to name %s", tc.name, err, tc.want)
		}
	}
}

// everyKind is each extra host key kind and its key type.
var everyKind = []struct{ kind, keyType string }{
	{"ecdsa256", "ecdsa-sha2-nistp256"},
	{"ecdsa384", "ecdsa-sha2-nistp384"},
	{"ecdsa521", "ecdsa-sha2-nistp521"},
	{"rsa", "ssh-rsa"},
	{"mldsa44", "ssh-mldsa-44"},
	{"mldsa65", "ssh-mldsa-65"},
	{"mldsa87", "ssh-mldsa-87"},
	{"mldsa44-ed25519", "ssh-mldsa44-ed25519"},
}

// TestHostKeysOfEveryType: the server serves a key of every type x/crypto
// signs with, all at once. A client that asks for one type gets that key,
// signed, as ssh-keyscan asks for one type per key exchange. Every key
// comes from the seed: a restart with the same seed serves the same keys,
// and another seed changes every key.
func TestHostKeysOfEveryType(t *testing.T) {
	var kinds, types []string
	for _, k := range everyKind {
		kinds = append(kinds, k.kind)
		types = append(types, k.keyType)
	}
	seed := bytes.Repeat([]byte{7}, 32)
	srv := start(t, Options{HostKeySeed: seed, ExtraHostKeys: kinds})
	keys := srv.HostKeys()
	if got, want := keyTypes(keys), append([]string{"ssh-ed25519"}, types...); !slices.Equal(got, want) {
		t.Fatalf("served %q, want %q", got, want)
	}
	for i, keyType := range keyTypes(keys) {
		algo := keyType
		if keyType == ssh.KeyAlgoRSA {
			algo = ssh.KeyAlgoRSASHA512
		}
		var got ssh.PublicKey
		conn, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: []ssh.AuthMethod{ssh.Password("pw")}, HostKeyAlgorithms: []string{algo}, HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			got = key
			return nil
		}, Timeout: 5 * time.Second})
		if err != nil {
			t.Errorf("%s: %v", algo, err)
			continue
		}
		conn.Close()
		if line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(got))); line != keys[i] {
			t.Errorf("%s: the key exchange presented %s, want %s", algo, line, keys[i])
		}
	}

	again := start(t, Options{HostKeySeed: seed, ExtraHostKeys: kinds})
	if got := again.HostKeys(); !slices.Equal(got, keys) {
		t.Errorf("the same seed served other keys:\n%q\nwant\n%q", got, keys)
	}
	other := start(t, Options{HostKeySeed: bytes.Repeat([]byte{8}, 32), ExtraHostKeys: kinds})
	for i, key := range other.HostKeys() {
		if key == keys[i] {
			t.Errorf("another seed kept the %s key", keyTypes(keys)[i])
		}
	}
}

// TestServerVersion: the server sends the version line it is given, as a
// device names its software there; without one it sends x/crypto's. A
// comment, SSH-1.99-, and a line of 253 bytes, the most RFC 4253 section
// 4.2 allows before its CR LF, are sent as given.
func TestServerVersion(t *testing.T) {
	if got := readOffer(t, start(t, Options{})).version; got != "SSH-2.0-Go" {
		t.Errorf("the default version line %q, want x/crypto's SSH-2.0-Go", got)
	}
	for _, v := range []string{"SSH-2.0-Cisco-1.25", "SSH-2.0-Cisco-1.25 comment", "SSH-1.99-Cisco-1.25", longVersion} {
		if got := readOffer(t, start(t, Options{ServerVersion: v})).version; got != v {
			t.Errorf("version line %q, want %q", got, v)
		}
	}
}

// longVersion is a version line of 253 bytes.
var longVersion = "SSH-2.0-" + strings.Repeat("x", 253-len("SSH-2.0-"))

// TestServerVersionRefused: Start refuses a version line no client could
// read: one not starting "SSH-", one holding a control byte (below 32, or
// 127), and one over 253 bytes.
func TestServerVersionRefused(t *testing.T) {
	for _, v := range []string{"Cisco-1.25", "ssh-2.0-Cisco", "SSH-2.0-Cisco\r", "SSH-2.0-Cisco\n", "SSH-2.0-Cisco\x00", "SSH-2.0-Cisco\x1f", "SSH-2.0-Cisco\x7f", longVersion + "x"} {
		if srv, err := Start(Options{ServerVersion: v}); err == nil {
			srv.Close()
			t.Errorf("%q: started", v)
		} else if !strings.Contains(err.Error(), "server version") {
			t.Errorf("%q: %v", v, err)
		}
	}
}

// TestRekeyHostKeys: each kind RekeyHostKeys names gets another key from
// the same seed, and every other kind keeps its key, so a test can change
// one key of a device. A restart with the same list serves the same keys. A
// kind the server does not serve, and a kind given twice, are refused.
func TestRekeyHostKeys(t *testing.T) {
	opts := Options{HostKeySeed: bytes.Repeat([]byte{7}, 32), ExtraHostKeys: []string{"ecdsa256", "rsa", "mldsa65"}}
	before := start(t, opts).HostKeys()
	opts.RekeyHostKeys = []string{"ed25519", "rsa"}
	srv := start(t, opts)
	after := srv.HostKeys()
	if got, want := keyTypes(after), keyTypes(before); !slices.Equal(got, want) {
		t.Fatalf("rekeyed, the server serves %q, want %q", got, want)
	}
	changed := map[string]bool{"ssh-ed25519": true, "ssh-rsa": true}
	for i, keyType := range keyTypes(before) {
		if (after[i] != before[i]) != changed[keyType] {
			t.Errorf("%s: changed %v, want %v", keyType, after[i] != before[i], changed[keyType])
		}
	}
	// The ed25519 key is the seed itself: check the handshake presents the
	// new one.
	var got ssh.PublicKey
	conn, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: []ssh.AuthMethod{ssh.Password("pw")}, HostKeyAlgorithms: []string{ssh.KeyAlgoED25519}, HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
		got = key
		return nil
	}, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(got))); line != after[0] {
		t.Errorf("the key exchange presented %s, want %s", line, after[0])
	}
	if again := start(t, opts).HostKeys(); !slices.Equal(again, after) {
		t.Errorf("a restart served other keys:\n%q\nwant\n%q", again, after)
	}

	for _, tc := range []struct {
		name string
		opts Options
		want string
	}{
		{"a kind not served", Options{ExtraHostKeys: []string{"ecdsa256"}, RekeyHostKeys: []string{"ecdsa384"}}, `"ecdsa384"`},
		{"a kind HostKeyAlgorithms leaves out", Options{ExtraHostKeys: []string{"rsa"}, HostKeyAlgorithms: []string{"rsa-sha2-256"}, RekeyHostKeys: []string{"ed25519"}}, `"ed25519"`},
		{"ed25519 with RSASHA1Only", Options{RSASHA1Only: true, RekeyHostKeys: []string{"ed25519"}}, `"ed25519"`},
		{"an unknown kind", Options{RekeyHostKeys: []string{"dsa"}}, `"dsa"`},
		{"a kind given twice", Options{ExtraHostKeys: []string{"rsa"}, RekeyHostKeys: []string{"rsa", "rsa"}}, `"rsa" is given twice`},
	} {
		if srv, err := Start(tc.opts); err == nil {
			srv.Close()
			t.Errorf("%s: started", tc.name)
		} else if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want it to name %s", tc.name, err, tc.want)
		}
	}
}

// clientKeys are the keys the login tests log in with.
var clientKeys struct {
	once            sync.Once
	taken, refused  ssh.Signer
	rsa512, rsaSHA1 ssh.Signer // one RSA key, signing with rsa-sha2-512 or ssh-rsa alone
}

func keys(t *testing.T) (taken, refused, rsa512, rsaSHA1 ssh.Signer) {
	t.Helper()
	clientKeys.once.Do(func() {
		mustSigner := func(key any) ssh.Signer {
			s, err := ssh.NewSignerFromKey(key)
			if err != nil {
				panic(err)
			}
			return s
		}
		clientKeys.taken = mustSigner(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, 32)))
		clientKeys.refused = mustSigner(ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32)))
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		rsaSigner := mustSigner(key).(ssh.AlgorithmSigner)
		only := func(algo string) ssh.Signer {
			s, err := ssh.NewSignerWithAlgorithms(rsaSigner, []string{algo})
			if err != nil {
				panic(err)
			}
			return s
		}
		clientKeys.rsa512, clientKeys.rsaSHA1 = only(ssh.KeyAlgoRSASHA512), only(ssh.KeyAlgoRSA)
	})
	return clientKeys.taken, clientKeys.refused, clientKeys.rsa512, clientKeys.rsaSHA1
}

// authorized is signers' public keys in authorized_keys form.
func authorized(signers ...ssh.Signer) []byte {
	var b []byte
	for _, s := range signers {
		b = append(b, ssh.MarshalAuthorizedKey(s.PublicKey())...)
	}
	return b
}

// login logs in with auth and returns the error, nil when it logged in.
func login(srv *Server, auth ...ssh.AuthMethod) error {
	conn, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: auth, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err == nil {
		conn.Close()
	}
	return err
}

// methods is each login's method, in order.
func methods(logins []Login) []string {
	var out []string
	for _, l := range logins {
		out = append(out, l.Method)
	}
	return out
}

// allowedMethods is the list of login methods the server sends after a
// client's "none" request. first, when set, is the method the client then
// tries, whether listed or not; then it stops.
func allowedMethods(t *testing.T, srv *Server, first ssh.AuthMethod) []string {
	t.Helper()
	var got []string
	stop := errors.New("stop")
	_, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", AuthCallback: func(ctx *ssh.ClientAuthContext) (ssh.AuthMethod, error) {
		if got == nil {
			got = ctx.AllowedMethods
			if first != nil {
				return first, nil
			}
		}
		return nil, stop
	}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if !errors.Is(err, stop) {
		t.Fatalf("the login ended %v, want the test's stop", err)
	}
	return got
}

// TestLoginMethodsAllowed: the server allows the login methods not turned
// off and lists only those. A method it does not allow is refused when a
// client tries it anyway. With no method left, the server does not start.
func TestLoginMethodsAllowed(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts Options
		want []string
	}{
		{"default", Options{}, []string{"password", "publickey", "keyboard-interactive"}},
		{"no password", Options{NoPassword: true}, []string{"publickey", "keyboard-interactive"}},
		{"no publickey", Options{NoPublicKey: true}, []string{"password", "keyboard-interactive"}},
		{"publickey alone", Options{NoPassword: true, NoKeyboardInteractive: true}, []string{"publickey"}},
	} {
		srv := start(t, tc.opts)
		if got := allowedMethods(t, srv, nil); !slices.Equal(got, tc.want) {
			t.Errorf("%s: the server lists %q, want %q", tc.name, got, tc.want)
		}
	}
	srv := start(t, Options{NoPassword: true})
	allowedMethods(t, srv, ssh.Password("pw"))
	want := []Login{{Method: "none", User: "netops", Result: "refused"}, {Method: "password", User: "netops", Result: "refused"}}
	if got := srv.Logins(); !slices.Equal(got, want) {
		t.Errorf("the right password where the method is off: %+v", got)
	}
	if srv, err := Start(Options{NoPassword: true, NoPublicKey: true, NoKeyboardInteractive: true}); err == nil {
		srv.Close()
		t.Error("started with no login method")
	} else if !strings.Contains(err.Error(), "login method") {
		t.Errorf("no login method: %v", err)
	}
}

// TestLoginLog: every login request is recorded: the "none" request as its
// own kind, each password and keyboard-interactive request, and for
// publickey each key the server checks, with its type, its fingerprint, and
// the answer, then each signature that verifies, with the algorithm the
// client signed with. A password login records no key; a key whose
// algorithm the server does not take is recorded with x/crypto's reason.
func TestLoginLog(t *testing.T) {
	taken, refused, _, rsaSHA1 := keys(t)
	fp := func(s ssh.Signer) string { return ssh.FingerprintSHA256(s.PublicKey()) }
	srv := start(t, Options{AuthorizedKeys: authorized(taken), PublicKeyAlgorithms: []string{ssh.KeyAlgoED25519, ssh.KeyAlgoRSASHA256}})

	if err := login(srv, ssh.PublicKeys(refused, taken)); err != nil {
		t.Fatal(err)
	}
	want := []Login{
		{Method: "none", User: "netops", Result: "refused"},
		{Method: "publickey", User: "netops", Key: "ssh-ed25519", Fingerprint: fp(refused), Result: "refused"},
		{Method: "publickey", User: "netops", Key: "ssh-ed25519", Fingerprint: fp(taken), Result: "accepted"},
		{Method: "publickey", User: "netops", Key: "ssh-ed25519", Fingerprint: fp(taken), Signature: true, Algorithm: "ssh-ed25519", Result: "accepted"},
	}
	if got := srv.Logins(); !slices.Equal(got, want) {
		t.Fatalf("a key login:\n%+v\nwant\n%+v", got, want)
	}

	if err := login(srv, ssh.Password("pw")); err != nil {
		t.Fatal(err)
	}
	if err := login(srv, ssh.KeyboardInteractive(func(_, _ string, q []string, _ []bool) ([]string, error) { return []string{"pw"}, nil })); err != nil {
		t.Fatal(err)
	}
	// x/crypto's client falls back to ssh-rsa when server-sig-algs lists
	// no name its key signs with; the server refuses the name before it
	// sees the key.
	if err := login(srv, ssh.PublicKeys(rsaSHA1)); err == nil {
		t.Fatal("logged in with ssh-rsa, which the server does not take")
	}
	want = append(want,
		Login{Method: "none", User: "netops", Result: "refused"},
		Login{Method: "password", User: "netops", Result: "accepted"},
		Login{Method: "none", User: "netops", Result: "refused"},
		Login{Method: "keyboard-interactive", User: "netops", Result: "accepted"},
		Login{Method: "none", User: "netops", Result: "refused"},
		Login{Method: "publickey", User: "netops", Result: "refused", Reason: `ssh: algorithm "ssh-rsa" not accepted`},
	)
	if got := srv.Logins(); !slices.Equal(got, want) {
		t.Fatalf("after password, keyboard-interactive, and ssh-rsa logins:\n%+v\nwant\n%+v", got, want)
	}
	if got := srv.KeyLogins(); !slices.Equal(got, []string{fp(taken)}) {
		t.Errorf("key logins %q", got)
	}

	// One JSON object for each, as the command writes it.
	line, err := json.Marshal(want[3])
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(line), `{"method":"publickey","user":"netops","key":"ssh-ed25519","fingerprint":"`+fp(taken)+`","signature":true,"algorithm":"ssh-ed25519","result":"accepted"}`; got != want {
		t.Errorf("JSON %s, want %s", got, want)
	}
	if line, _ := json.Marshal(want[0]); string(line) != `{"method":"none","user":"netops","signature":false,"result":"refused"}` {
		t.Errorf("JSON %s", line)
	}
}

// TestPublicKeyAlgorithmsAreServerSigAlgs: the key types the server takes
// are the list it sends in server-sig-algs. x/crypto's client reads it: an
// RSA key that signs with rsa-sha2-512 alone is not tried when the list
// lacks that name, and logs in when the list holds it. The signature record
// names the algorithm the client signed with, so the log tells an RSA key
// signing with rsa-sha2-512 from the same key signing with ssh-rsa.
func TestPublicKeyAlgorithmsAreServerSigAlgs(t *testing.T) {
	_, _, rsa512, rsaSHA1 := keys(t)
	lacking := start(t, Options{AuthorizedKeys: authorized(rsa512), PublicKeyAlgorithms: []string{ssh.KeyAlgoED25519, ssh.KeyAlgoRSASHA256}})
	if err := login(lacking, ssh.PublicKeys(rsa512), ssh.Password("pw")); err != nil {
		t.Fatal(err)
	}
	if got := methods(lacking.Logins()); !slices.Equal(got, []string{"none", "password"}) {
		t.Errorf("the client tried %q: it sent a key server-sig-algs did not list", got)
	}
	holding := start(t, Options{AuthorizedKeys: authorized(rsa512), PublicKeyAlgorithms: []string{ssh.KeyAlgoRSASHA512}})
	if err := login(holding, ssh.PublicKeys(rsa512)); err != nil {
		t.Fatal(err)
	}
	if got := holding.Logins(); len(got) != 3 || got[2].Key != ssh.KeyAlgoRSA || !got[2].Signature || got[2].Algorithm != ssh.KeyAlgoRSASHA512 {
		t.Errorf("the key login: %+v", got)
	}
	legacy := start(t, Options{AuthorizedKeys: authorized(rsaSHA1), PublicKeyAlgorithms: []string{ssh.KeyAlgoRSA}})
	if err := login(legacy, ssh.PublicKeys(rsaSHA1)); err != nil {
		t.Fatal(err)
	}
	if got := legacy.Logins(); len(got) != 3 || got[2].Key != ssh.KeyAlgoRSA || !got[2].Signature || got[2].Algorithm != ssh.KeyAlgoRSA {
		t.Errorf("the ssh-rsa login: %+v", got)
	}
}
