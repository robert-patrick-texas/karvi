package native

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

const checkTimeout = 5 * time.Second

// presented are the fake's host keys as a scan presents them, in the
// order given by type.
func presented(t *testing.T, srv *fakedevice.Server, types ...string) []hostkey.Presented {
	t.Helper()
	byType := map[string][]byte{}
	for _, line := range srv.HostKeys() {
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			t.Fatal(err)
		}
		byType[key.Type()] = key.Marshal()
	}
	var out []hostkey.Presented
	for _, keyType := range types {
		wire, ok := byType[keyType]
		if !ok {
			t.Fatalf("the fake serves no %s key", keyType)
		}
		out = append(out, hostkey.Presented{Type: keyType, Wire: wire})
	}
	return out
}

// TestScanHostKeysReadsEachType: one key per type the device offers, in
// its order, an RSA key's three names one type, ML-DSA among them; one
// connection per type, and none authenticates.
func TestScanHostKeysReadsEachType(t *testing.T) {
	offer := []string{"ssh-mldsa-65", "rsa-sha2-256", "rsa-sha2-512", "ssh-rsa", "ecdsa-sha2-nistp256", "ssh-ed25519"}
	srv := startFake(t, fakedevice.Options{ExtraHostKeys: []string{"ecdsa256", "rsa", "mldsa65"}, HostKeyAlgorithms: offer})
	keys, unread := ScanHostKeys(context.Background(), "127.0.0.1", srv.Port(), offer, nil, checkTimeout)
	if want := presented(t, srv, "ssh-mldsa-65", "ssh-rsa", "ecdsa-sha2-nistp256", "ssh-ed25519"); !reflect.DeepEqual(keys, want) || len(unread) != 0 {
		t.Errorf("keys %v, unread %v; want %v", keyTypes(keys), unread, keyTypes(want))
	}
	if got := srv.Connections(); got != 4 {
		t.Errorf("%d connections, want 4", got)
	}
	if logins := srv.Logins(); len(logins) != 0 {
		t.Errorf("the scan authenticated: %+v", logins)
	}
}

func keyTypes(keys []hostkey.Presented) []string {
	var out []string
	for _, k := range keys {
		out = append(out, k.Type)
	}
	return out
}

// TestScanHostKeysUnread: a type each of whose names is prohibited, by
// karvi or by prohibit, is unread as prohibited, and one native does not
// implement as x/crypto can't read it, each with no connection; a type the
// device names but does not serve is unread with the handshake's failure.
func TestScanHostKeysUnread(t *testing.T) {
	srv := startFake(t, fakedevice.Options{ExtraHostKeys: []string{"rsa"}, HostKeyAlgorithms: []string{"ssh-ed25519", "ssh-rsa"}})
	offer := []string{"ssh-dss", "ssh-ed25519", "x509v3-ssh-rsa", "ssh-rsa", "ssh-ed25519-cert-v01@openssh.com", "ecdsa-sha2-nistp256", "sk-ssh-ed25519@openssh.com"}
	keys, unread := ScanHostKeys(context.Background(), "127.0.0.1", srv.Port(), offer, []string{"ssh-rsa"}, checkTimeout)
	if want := presented(t, srv, "ssh-ed25519"); !reflect.DeepEqual(keys, want) {
		t.Errorf("keys %v, want %v", keyTypes(keys), keyTypes(want))
	}
	want := []Unread{
		{"ssh-dss", "prohibited"},
		{"x509v3-ssh-rsa", "x/crypto can't read it"},
		{"ssh-rsa", "prohibited"},
		{"ssh-ed25519-cert-v01@openssh.com", "prohibited"},
		{"ecdsa-sha2-nistp256", "no host key in common"},
		{"sk-ssh-ed25519@openssh.com", "prohibited"},
	}
	if !reflect.DeepEqual(unread, want) {
		t.Errorf("unread\n %q\nwant\n %q", unread, want)
	}
	if got := srv.Connections(); got != 2 {
		t.Errorf("%d connections, want 2: ssh-ed25519's and ecdsa-sha2-nistp256's", got)
	}
}

// kexInit is a client's KEXINIT as x/crypto marshals one.
type kexInit struct {
	Cookie                                   [16]byte `sshtype:"20"`
	Kex, HostKey, CiphersOut, CiphersIn      []string
	MACsOut, MACsIn, CompressOut, CompressIn []string
	LanguagesOut, LanguagesIn                []string
	FirstFollows                             bool
	Reserved                                 uint32
}

// recorder is a device that reads each client's KEXINIT, records it, and
// closes: what a client offers, read off the wire.
type recorder struct {
	listener net.Listener
	wg       sync.WaitGroup
	mu       sync.Mutex
	offers   []kexInit
}

func newRecorder(t *testing.T) *recorder {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{listener: listener}
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			r.wg.Add(1)
			go func() {
				defer r.wg.Done()
				defer conn.Close()
				r.record(conn)
			}()
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		r.wg.Wait()
	})
	return r
}

func (r *recorder) record(conn net.Conn) {
	_ = conn.SetDeadline(time.Now().Add(checkTimeout))
	if _, err := io.WriteString(conn, "SSH-2.0-OpenSSH_10.2p1\r\n"); err != nil {
		return
	}
	in := bufio.NewReader(conn)
	if _, err := in.ReadString('\n'); err != nil {
		return
	}
	var head [4]byte
	if _, err := io.ReadFull(in, head[:]); err != nil {
		return
	}
	body := make([]byte, binary.BigEndian.Uint32(head[:]))
	if _, err := io.ReadFull(in, body); err != nil || len(body) == 0 {
		return
	}
	var init kexInit
	if err := ssh.Unmarshal(body[1:len(body)-int(body[0])], &init); err != nil {
		return
	}
	r.mu.Lock()
	r.offers = append(r.offers, init)
	r.mu.Unlock()
}

func (r *recorder) port() int { return r.listener.Addr().(*net.TCPAddr).Port }

func (r *recorder) recorded() []kexInit {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.offers)
}

// checkOffered fails on a name of the client's offer that karvi prohibits
// or prohibit names, on a name native implements and neither prohibits
// that it leaves out of kex, and on aes128-cbc offered or the
// encrypt-then-MAC MACs left out.
func checkOffered(t *testing.T, offer kexInit, prohibit []string) {
	t.Helper()
	for kind, names := range map[sshalgorithms.Kind][]string{
		sshalgorithms.Kex: offer.Kex, sshalgorithms.HostKey: offer.HostKey,
		sshalgorithms.Ciphers: slices.Concat(offer.CiphersOut, offer.CiphersIn),
		sshalgorithms.MACs:    slices.Concat(offer.MACsOut, offer.MACsIn),
	} {
		for _, name := range names {
			if sshalgorithms.Prohibited(kind, name) || slices.Contains(prohibit, name) {
				t.Errorf("%s: offered %s, a prohibited name", kind, name)
			}
		}
	}
	// Names x/crypto implements and offers by no default, nor karvi's
	// ranked lists.
	for _, name := range []string{"diffie-hellman-group1-sha1", "diffie-hellman-group-exchange-sha1"} {
		if !slices.Contains(offer.Kex, name) {
			t.Errorf("kex %q leaves out %s", offer.Kex, name)
		}
	}
	if slices.Contains(offer.CiphersOut, "aes128-cbc") || !slices.Contains(offer.MACsOut, "hmac-sha2-512-etm@openssh.com") {
		t.Errorf("ciphers %q, MACs %q: want no aes128-cbc and the ETM MACs", offer.CiphersOut, offer.MACsOut)
	}
}

// TestScanOffersOneTypeAndNoProhibitedName: each scan connection offers
// one key type's names alone, in native's order, and every kex, cipher, and
// MAC native implements but no name karvi prohibits or prohibit names
// (the libssh alias of curve25519-sha256 included). A device that closes
// leaves each type unread with why.
func TestScanOffersOneTypeAndNoProhibitedName(t *testing.T) {
	r := newRecorder(t)
	offer := []string{"ssh-ed25519", "rsa-sha2-256", "rsa-sha2-512", "ssh-rsa", "ecdsa-sha2-nistp256", "ssh-dss"}
	prohibit := []string{"ssh-rsa", "aes128-ctr", "hmac-sha1", "curve25519-sha256@libssh.org"}
	keys, unread := ScanHostKeys(context.Background(), "127.0.0.1", r.port(), offer, prohibit, checkTimeout)
	if len(keys) != 0 {
		t.Errorf("keys from a device that closes: %v", keyTypes(keys))
	}
	wantUnread := []Unread{
		{"ssh-ed25519", "closed by the device"}, {"ssh-rsa", "closed by the device"},
		{"ecdsa-sha2-nistp256", "closed by the device"}, {"ssh-dss", "prohibited"},
	}
	if !reflect.DeepEqual(unread, wantUnread) {
		t.Errorf("unread %q, want %q", unread, wantUnread)
	}
	offers := r.recorded()
	var hostKeys [][]string
	for _, o := range offers {
		hostKeys = append(hostKeys, o.HostKey)
		checkOffered(t, o, append(prohibit, "curve25519-sha256"))
	}
	if want := [][]string{{"ssh-ed25519"}, {"rsa-sha2-512", "rsa-sha2-256"}, {"ecdsa-sha2-nistp256"}}; !reflect.DeepEqual(hostKeys, want) {
		t.Errorf("host-key offers %q, want %q", hostKeys, want)
	}
}

// silentDevice accepts and says nothing until the client leaves; accepted
// receives once per connection.
func silentDevice(t *testing.T) (port int, accepted <-chan struct{}) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ch := make(chan struct{}, 16)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			ch <- struct{}{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer conn.Close()
				_, _ = io.Copy(io.Discard, conn)
			}()
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		wg.Wait()
	})
	return listener.Addr().(*net.TCPAddr).Port, ch
}

// refusedPort is a port where nothing listens.
func refusedPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	return port
}

// TestScanBounded: timeout bounds each connection, a cancel ends the scan,
// and a refused connection is the kernel's words.
func TestScanBounded(t *testing.T) {
	port, _ := silentDevice(t)
	_, unread := ScanHostKeys(context.Background(), "127.0.0.1", port, []string{"ssh-ed25519", "ecdsa-sha2-nistp256"}, nil, 200*time.Millisecond)
	if want := []Unread{{"ssh-ed25519", "timed out"}, {"ecdsa-sha2-nistp256", "timed out"}}; !reflect.DeepEqual(unread, want) {
		t.Errorf("silent device: %q, want %q", unread, want)
	}

	_, unread = ScanHostKeys(context.Background(), "127.0.0.1", refusedPort(t), []string{"ssh-ed25519"}, nil, checkTimeout)
	if want := []Unread{{"ssh-ed25519", "connect: connection refused"}}; !reflect.DeepEqual(unread, want) {
		t.Errorf("refused: %q, want %q", unread, want)
	}

	got := cancelled(t, func(ctx context.Context, port int) []Unread {
		_, unread := ScanHostKeys(ctx, "127.0.0.1", port, []string{"ssh-ed25519", "ecdsa-sha2-nistp256"}, nil, time.Minute)
		return unread
	})
	if want := []Unread{{"ssh-ed25519", "context canceled"}, {"ecdsa-sha2-nistp256", "context canceled"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("cancelled: %q, want %q", got, want)
	}
}

// cancelled is what call returns against a silent device when its context
// is cancelled once the device has accepted; call's own timeout is a minute.
func cancelled[T any](t *testing.T, call func(ctx context.Context, port int) T) T {
	t.Helper()
	port, accepted := silentDevice(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan T, 1)
	go func() { done <- call(ctx, port) }()
	select {
	case <-accepted:
	case got := <-done:
		t.Fatalf("returned before the device accepted: %+v", got)
	}
	cancel()
	select {
	case got := <-done:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("the cancel did not end the call")
	}
	panic("unreachable")
}

// keyFile writes a key file in dir.
func keyFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestKeysTakenNeverSigns: the device answers each key's public-key query:
// it takes an authorized key, with the algorithm the query named, and
// refuses another. No key is signed with, no connection authenticates, and
// no shell starts; a key native cannot read, one under a passphrase, an
// absent file, and a key whose every algorithm is prohibited are skipped
// without a connection.
func TestKeysTakenNeverSigns(t *testing.T) {
	dir := t.TempDir()
	taken, takenFP := sshkeytest.Ed25519(t, "")
	other, otherFP := sshkeytest.Ed25519(t, "")
	rsaKey, rsaFP := sshkeytest.RSA(t)
	locked, _ := sshkeytest.Ed25519(t, "sentinel-passphrase")
	unknown, _ := sshkeytest.OpenSSH(t, "ssh-unknown@example.com", false)
	srv := startFake(t, fakedevice.Options{AuthorizedKeys: slices.Concat(sshkeytest.Authorized(t, taken), sshkeytest.Authorized(t, rsaKey))})
	paths := []string{
		keyFile(t, dir, "taken", taken), keyFile(t, dir, "other", other), keyFile(t, dir, "rsa", rsaKey),
		filepath.Join(dir, "absent"), keyFile(t, dir, "locked", locked), keyFile(t, dir, "unknown", unknown),
	}
	got := KeysTaken(context.Background(), "127.0.0.1", srv.Port(), "netops", paths, nil, checkTimeout)
	want := []KeyAnswer{
		{Path: paths[0], Answer: "takes", Algorithm: "ssh-ed25519"},
		{Path: paths[1], Answer: "refused"},
		{Path: paths[2], Answer: "takes", Algorithm: "rsa-sha2-512"},
		{Path: paths[3], Answer: "skipped", Why: "absent"},
		{Path: paths[4], Answer: "skipped", Why: "protected by a passphrase"},
		{Path: paths[5], Answer: "skipped", Why: "x/crypto can't read it"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("answers\n %+v\nwant\n %+v", got, want)
	}
	var queried []string
	for _, login := range srv.Logins() {
		if login.Signature {
			t.Errorf("a key was signed with: %+v", login)
		}
		if login.Method == "publickey" {
			queried = append(queried, login.Fingerprint)
		}
	}
	if want := []string{takenFP, otherFP, rsaFP}; !reflect.DeepEqual(queried, want) {
		t.Errorf("queried %q, want %q", queried, want)
	}
	if srv.Connections() != 3 || len(srv.KeyLogins()) != 0 || len(srv.Channels()) != 0 || srv.Sessions() != 0 {
		t.Errorf("connections %d, key logins %q, channels %v, sessions %d; want 3 and none", srv.Connections(), srv.KeyLogins(), srv.Channels(), srv.Sessions())
	}
}

// TestKeysTakenNamesNoProhibitedAlgorithm: the query names the device's
// first signature algorithm (server-sig-algs) that the key has and nothing
// prohibits; a key with every algorithm prohibited is skipped.
func TestKeysTakenNamesNoProhibitedAlgorithm(t *testing.T) {
	dir := t.TempDir()
	rsaKey, _ := sshkeytest.RSA(t)
	path := keyFile(t, dir, "rsa", rsaKey)
	srv := startFake(t, fakedevice.Options{AuthorizedKeys: sshkeytest.Authorized(t, rsaKey)})
	for _, c := range []struct {
		prohibit []string
		want     KeyAnswer
	}{
		{[]string{"rsa-sha2-512"}, KeyAnswer{Path: path, Answer: "takes", Algorithm: "rsa-sha2-256"}},
		{[]string{"rsa-sha2-512", "rsa-sha2-256"}, KeyAnswer{Path: path, Answer: "takes", Algorithm: "ssh-rsa"}},
		{[]string{"rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"}, KeyAnswer{Path: path, Answer: "skipped", Why: "prohibited"}},
	} {
		got := KeysTaken(context.Background(), "127.0.0.1", srv.Port(), "netops", []string{path}, c.prohibit, checkTimeout)
		if !reflect.DeepEqual(got, []KeyAnswer{c.want}) {
			t.Errorf("prohibit %q: %+v, want %+v", c.prohibit, got, c.want)
		}
	}
	limited := startFake(t, fakedevice.Options{AuthorizedKeys: sshkeytest.Authorized(t, rsaKey), PublicKeyAlgorithms: []string{"rsa-sha2-256", "ssh-ed25519"}})
	got := KeysTaken(context.Background(), "127.0.0.1", limited.Port(), "netops", []string{path}, nil, checkTimeout)
	if want := []KeyAnswer{{Path: path, Answer: "takes", Algorithm: "rsa-sha2-256"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("server-sig-algs rsa-sha2-256: %+v, want %+v", got, want)
	}
	// A device whose server-sig-algs names no RSA algorithm, ssh-rsa
	// prohibited: x/crypto has none to name, and no query is sent.
	noRSA := startFake(t, fakedevice.Options{AuthorizedKeys: sshkeytest.Authorized(t, rsaKey), PublicKeyAlgorithms: []string{"ssh-ed25519"}})
	got = KeysTaken(context.Background(), "127.0.0.1", noRSA.Port(), "netops", []string{path}, []string{"ssh-rsa"}, checkTimeout)
	if want := []KeyAnswer{{Path: path, Answer: "skipped", Why: "no algorithm in common"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("server-sig-algs ssh-ed25519, ssh-rsa prohibited: %+v, want %+v", got, want)
	}
	for _, login := range noRSA.Logins() {
		if login.Method == "publickey" {
			t.Errorf("a query was sent: %+v", login)
		}
	}
	for _, s := range []*fakedevice.Server{srv, limited} {
		for _, login := range s.Logins() {
			if login.Signature {
				t.Errorf("a key was signed with: %+v", login)
			}
		}
	}
}

// TestCheckListsOfferEveryName: the check offers every name native
// implements, the weak ones included, karvi's ranked names first, less
// karvi's prohibited names and aes128-cbc: it reads what a device offers
// and trusts nothing.
func TestCheckListsOfferEveryName(t *testing.T) {
	lists, err := checkLists(nil)
	if err != nil {
		t.Fatal(err)
	}
	m := Methods()
	for _, k := range sshalgorithms.Kinds {
		var want []string
		for _, name := range slices.Concat(sshalgorithms.Ranked()[k], m.Implemented[k]) {
			if m.Implements(k, name) && !sshalgorithms.Prohibited(k, name) && name != "aes128-cbc" && !slices.Contains(want, name) {
				want = append(want, name)
			}
		}
		if !slices.Equal(lists[k], want) {
			t.Errorf("%s: %q\nwant %q", k, lists[k], want)
		}
	}
	if !slices.Contains(lists[sshalgorithms.Kex], "diffie-hellman-group14-sha1") || !slices.Contains(lists[sshalgorithms.HostKey], "ssh-rsa") {
		t.Errorf("a weak name left out: %v", lists)
	}
}

// TestKeysTakenOffersNoProhibitedName: the query's connection offers every
// method native implements, less the prohibited names.
func TestKeysTakenOffersNoProhibitedName(t *testing.T) {
	ed, _ := sshkeytest.Ed25519(t, "")
	path := keyFile(t, t.TempDir(), "ed", ed)
	r := newRecorder(t)
	prohibit := []string{"ssh-rsa", "aes128-ctr", "hmac-sha1"}
	got := KeysTaken(context.Background(), "127.0.0.1", r.port(), "netops", []string{path}, prohibit, checkTimeout)
	if want := []KeyAnswer{{Path: path, Answer: "failed", Why: "closed by the device"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
	offers := r.recorded()
	if len(offers) != 1 {
		t.Fatalf("%d offers, want 1", len(offers))
	}
	checkOffered(t, offers[0], prohibit)
	if !slices.Contains(offers[0].HostKey, "ssh-ed25519") || !slices.Contains(offers[0].HostKey, "rsa-sha2-512") {
		t.Errorf("host keys %q", offers[0].HostKey)
	}
}

// TestCheckReachesAnETMDevice: a device with aes256-ctr and only
// encrypt-then-MAC MACs is scanned and queried, as a default native run
// reaches it. A device whose only cipher is aes128-cbc, which the check
// leaves out, gives the handshake's failure.
func TestCheckReachesAnETMDevice(t *testing.T) {
	ed, _ := sshkeytest.Ed25519(t, "")
	path := keyFile(t, t.TempDir(), "ed", ed)
	etm := startFake(t, fakedevice.Options{Ciphers: []string{"aes256-ctr"}, MACs: []string{"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com"}, AuthorizedKeys: sshkeytest.Authorized(t, ed)})
	keys, unread := ScanHostKeys(context.Background(), "127.0.0.1", etm.Port(), []string{"ssh-ed25519"}, nil, checkTimeout)
	if want := presented(t, etm, "ssh-ed25519"); !reflect.DeepEqual(keys, want) || len(unread) != 0 {
		t.Errorf("ETM device: keys %v, unread %q; want %v", keyTypes(keys), unread, keyTypes(want))
	}
	if got, want := KeysTaken(context.Background(), "127.0.0.1", etm.Port(), "netops", []string{path}, nil, checkTimeout), []KeyAnswer{{Path: path, Answer: "takes", Algorithm: "ssh-ed25519"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("ETM device: %+v, want %+v", got, want)
	}

	cbc := startFake(t, fakedevice.Options{Ciphers: []string{"aes128-cbc"}, AuthorizedKeys: sshkeytest.Authorized(t, ed)})
	if _, unread := ScanHostKeys(context.Background(), "127.0.0.1", cbc.Port(), []string{"ssh-ed25519"}, nil, checkTimeout); !reflect.DeepEqual(unread, []Unread{{"ssh-ed25519", "no cipher in common"}}) {
		t.Errorf("aes128-cbc device: unread %q, want no cipher in common", unread)
	}
	if got, want := KeysTaken(context.Background(), "127.0.0.1", cbc.Port(), "netops", []string{path}, nil, checkTimeout), []KeyAnswer{{Path: path, Answer: "failed", Why: "no cipher in common"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("aes128-cbc device: %+v, want %+v", got, want)
	}
}

// TestKeysTakenFailures: a refused connection, a silent device, a cancel,
// and a device that takes no public key each answer every key.
func TestKeysTakenFailures(t *testing.T) {
	ed, _ := sshkeytest.Ed25519(t, "")
	path := keyFile(t, t.TempDir(), "ed", ed)
	one := []string{path}

	if got, want := KeysTaken(context.Background(), "127.0.0.1", refusedPort(t), "netops", one, nil, checkTimeout), []KeyAnswer{{Path: path, Answer: "failed", Why: "connect: connection refused"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("refused: %+v, want %+v", got, want)
	}
	port, _ := silentDevice(t)
	if got, want := KeysTaken(context.Background(), "127.0.0.1", port, "netops", one, nil, 200*time.Millisecond), []KeyAnswer{{Path: path, Answer: "failed", Why: "timed out"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("silent: %+v, want %+v", got, want)
	}
	got := cancelled(t, func(ctx context.Context, port int) []KeyAnswer {
		return KeysTaken(ctx, "127.0.0.1", port, "netops", one, nil, time.Minute)
	})
	if want := []KeyAnswer{{Path: path, Answer: "failed", Why: "context canceled"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("cancelled: %+v, want %+v", got, want)
	}

	noKeys := startFake(t, fakedevice.Options{NoPublicKey: true, AuthorizedKeys: sshkeytest.Authorized(t, ed)})
	if got, want := KeysTaken(context.Background(), "127.0.0.1", noKeys.Port(), "netops", one, nil, checkTimeout), []KeyAnswer{{Path: path, Answer: "refused"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("no publickey method: %+v, want %+v", got, want)
	}
}

// TestKeysTakenDeviceNeedsNoLogin: a device that lets the "none" request
// in is asked nothing: each key is skipped, and the connection closes at
// once.
func TestKeysTakenDeviceNeedsNoLogin(t *testing.T) {
	ed, _ := sshkeytest.Ed25519(t, "")
	path := keyFile(t, t.TempDir(), "ed", ed)
	hostKey, err := ssh.ParsePrivateKey(ed)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(hostKey)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	served := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			served <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(checkTimeout))
		server, _, requests, err := ssh.NewServerConn(conn, config)
		if err == nil {
			go ssh.DiscardRequests(requests)
			err = server.Wait()
		}
		served <- err
	}()
	got := KeysTaken(context.Background(), "127.0.0.1", listener.Addr().(*net.TCPAddr).Port, "netops", []string{path}, nil, checkTimeout)
	if want := []KeyAnswer{{Path: path, Answer: "skipped", Why: "device needs no login"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
	if err := <-served; !errors.Is(err, io.EOF) {
		t.Errorf("the device's connection ended with %v, want the client's close", err)
	}
}

// TestCheckLeavesNoGoroutine: once the scan and the queries return, read,
// refused, timed out, or cancelled, none of their goroutines is left.
func TestCheckLeavesNoGoroutine(t *testing.T) {
	before := runtime.NumGoroutine()
	for name, test := range map[string]func(*testing.T){
		"scan": TestScanHostKeysReadsEachType, "bounded": TestScanBounded,
		"keys": TestKeysTakenNeverSigns, "failures": TestKeysTakenFailures,
	} {
		t.Run(name, test)
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Fatalf("%d goroutines, %d before:\n%s", runtime.NumGoroutine(), before, buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(10 * time.Millisecond) // a poll of the condition
	}
}
