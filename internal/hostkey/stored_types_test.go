package hostkey

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// Two transports' host-key algorithms, as their own lists give them:
// OpenSSH 10.2's (no ML-DSA, ssh-rsa left out here so that RSA is read
// through rsa-sha2-* alone) and x/crypto's (ML-DSA, no security keys;
// nistp384 left out here to stand for a type it cannot read that nothing
// prohibits, which no real store holds today).
var (
	opensshLike = []string{"ssh-ed25519", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "rsa-sha2-512", "rsa-sha2-256", "sk-ssh-ed25519@openssh.com"}
	xcryptoLike = []string{"ssh-mldsa-87", "ssh-mldsa-65", "ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"}
	rsaNames    = []string{"ssh-rsa", "rsa-sha2-256", "rsa-sha2-512"}
)

func implementing(names []string) func(string) bool {
	return func(name string) bool { return slices.Contains(names, name) }
}

// TestProhibits: a stored type no key can match is one whose every
// algorithm karvi or ssh-algorithms.prohibit prohibits, whatever a
// transport parses.
func TestProhibits(t *testing.T) {
	for _, c := range []struct {
		keyType  string
		prohibit []string
		want     bool
	}{
		{"ssh-dss", nil, true},
		{"sk-ssh-ed25519@openssh.com", nil, true},
		{"sk-ecdsa-sha2-nistp256@openssh.com", nil, true},
		{"webauthn-sk-ecdsa-sha2-nistp256@openssh.com", nil, true},
		{"ssh-ed25519-cert-v01@openssh.com", nil, true},
		{"ssh-rsa", nil, false},
		{"ssh-rsa", rsaNames, true},
		{"ssh-rsa", []string{"ssh-rsa", "rsa-sha2-256"}, false},
		{"ssh-mldsa-65", []string{"ssh-ed25519"}, false},
		{"ssh-ed25519", []string{"ssh-ed25519"}, true},
	} {
		if got := (Policy{Prohibit: c.prohibit}).Prohibits(c.keyType); got != c.want {
			t.Errorf("%s, prohibit %q: %t, want %t", c.keyType, c.prohibit, got, c.want)
		}
	}
}

// TestStoredTypesSplitByTransport: the stored key types a transport reads
// are those an algorithm it implements verifies, an RSA key's through
// rsa-sha2-512 or rsa-sha2-256 as well as ssh-rsa, less the prohibited
// ones; the others it cannot read are unread. With no read type, a
// prohibited one is host_key_type_prohibited, naming each. Types in file
// order without repeats. Marker lines hold no key; a missing store holds
// none; with no Implements every type not prohibited is read.
func TestStoredTypesSplitByTransport(t *testing.T) {
	content := "router1 ssh-mldsa-65 " + fakeKey(1) + "\n" +
		"router1 ssh-rsa " + fakeKey(2) + "\n" +
		"router1 sk-ssh-ed25519@openssh.com " + fakeKey(3) + "\n" +
		"router1 ssh-mldsa-65 " + fakeKey(4) + "\n" +
		"@cert-authority router1 ssh-ed25519 " + fakeKey(5) + "\n" +
		"@revoked router1 ecdsa-sha2-nistp256 " + fakeKey(6) + "\n" +
		"router2 ssh-ed25519 " + fakeKey(7) + "\n"
	file := store(t, content)
	for _, c := range []struct {
		name         string
		implements   []string
		prohibit     []string
		read, unread []string
		err          string
	}{
		{"openssh", opensshLike, nil, []string{"ssh-rsa"}, []string{"ssh-mldsa-65"}, ""},
		{"x/crypto", xcryptoLike, nil, []string{"ssh-mldsa-65", "ssh-rsa"}, nil, ""},
		{"RSA by ssh-rsa alone", []string{"ssh-rsa"}, nil, []string{"ssh-rsa"}, []string{"ssh-mldsa-65"}, ""},
		{"no read type", []string{"ssh-ed25519"}, nil, nil, []string{"ssh-mldsa-65", "ssh-rsa"}, "stored key type sk-ssh-ed25519@openssh.com prohibited; use karvi ssh check --replace"},
		{"RSA prohibited", opensshLike, rsaNames, nil, []string{"ssh-mldsa-65"}, "stored key types ssh-rsa, sk-ssh-ed25519@openssh.com prohibited"},
	} {
		read, unread, err := Policy{KnownHostsFile: file, Implements: implementing(c.implements), Prohibit: c.prohibit}.StoredTypes("router1")
		if !reflect.DeepEqual(read, c.read) || !reflect.DeepEqual(unread, c.unread) {
			t.Errorf("%s: read %q unread %q", c.name, read, unread)
		}
		if c.err == "" && err != nil || c.err != "" && (errorcodes.Of(err) != "host_key_type_prohibited" || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	read, unread, err := Policy{KnownHostsFile: file}.StoredTypes("router1")
	if err != nil || !reflect.DeepEqual(read, []string{"ssh-mldsa-65", "ssh-rsa"}) || unread != nil {
		t.Errorf("no Implements: read %q unread %q %v", read, unread, err)
	}
	read, unread, err = Policy{KnownHostsFile: filepath.Join(t.TempDir(), "absent"), Implements: implementing(opensshLike)}.StoredTypes("router1")
	if err != nil || read != nil || unread != nil {
		t.Errorf("missing store: %q %q %v", read, unread, err)
	}
	if _, _, err := (Policy{KnownHostsFile: store(t, "router1 ssh-ed25519 !!!\n")}).StoredTypes("router1"); errorcodes.Of(err) != "host_key_trust_store_entry_invalid" {
		t.Errorf("an invalid line: %v", err)
	}
}

// TestHostKeyAlgorithmsPerTransport: the host-key list a transport offers
// a device is filtered to the stored types it reads; with none read and
// none prohibited, the device is new to it and the whole list is offered.
// With none read and one prohibited, host_key_type_prohibited before any
// connection, on both transports. With no algorithm in the list for a
// read type, ssh_algorithms_unavailable: no key was seen, so none changed.
func TestHostKeyAlgorithmsPerTransport(t *testing.T) {
	native := []string{"ssh-mldsa-65", "ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"}
	system := []string{"ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256"}
	mldsa := "router1 ssh-mldsa-65 " + fakeKey(1) + "\n"
	ed25519 := "router1 ssh-ed25519 " + fakeKey(2) + "\n"
	rsa := "router1 ssh-rsa " + fakeKey(3) + "\n"
	sk := "router1 sk-ssh-ed25519@openssh.com " + fakeKey(4) + "\n"
	dss := "router1 ssh-dss " + fakeKey(5) + "\n"
	for _, c := range []struct {
		name       string
		mode       Mode
		implements []string
		prohibit   []string
		content    string
		list       []string
		want       []string
		code, text string
	}{
		{"ML-DSA alone, new to system", AcceptNew, opensshLike, nil, mldsa, system, system, "", ""},
		{"ML-DSA alone, secure, new to system", Secure, opensshLike, nil, mldsa, system, system, "", ""},
		{"ML-DSA alone, read by native", AcceptNew, xcryptoLike, nil, mldsa, native, []string{"ssh-mldsa-65"}, "", ""},
		{"ML-DSA and Ed25519, system", AcceptNew, opensshLike, nil, mldsa + ed25519, system, []string{"ssh-ed25519"}, "", ""},
		{"ML-DSA and Ed25519, native", AcceptNew, xcryptoLike, nil, mldsa + ed25519, native, []string{"ssh-mldsa-65", "ssh-ed25519"}, "", ""},
		{"a type native cannot read, new to native", AcceptNew, xcryptoLike, nil, "router1 ecdsa-sha2-nistp384 " + fakeKey(6) + "\n", native, native, "", ""},
		{"a security key alone, system", AcceptNew, opensshLike, nil, sk, system, nil, "host_key_type_prohibited", "stored key type sk-ssh-ed25519@openssh.com prohibited"},
		{"a security key alone, native", AcceptNew, xcryptoLike, nil, sk, native, nil, "host_key_type_prohibited", "stored key type sk-ssh-ed25519@openssh.com prohibited"},
		{"DSA alone, system", Secure, opensshLike, nil, dss, system, nil, "host_key_type_prohibited", "stored key type ssh-dss prohibited"},
		{"DSA alone, native", AcceptNew, xcryptoLike, nil, dss, native, nil, "host_key_type_prohibited", "stored key type ssh-dss prohibited"},
		{"RSA prohibited by the site", AcceptNew, opensshLike, rsaNames, rsa, []string{"ssh-ed25519"}, nil, "host_key_type_prohibited", "stored key type ssh-rsa prohibited; use karvi ssh check --replace"},
		{"RSA prohibited, ML-DSA unread", Secure, opensshLike, rsaNames, mldsa + rsa, []string{"ssh-ed25519"}, nil, "host_key_type_prohibited", "stored key type ssh-rsa prohibited"},
		{"RSA read, left out of the list", AcceptNew, opensshLike, []string{"rsa-sha2-256", "rsa-sha2-512"}, rsa, []string{"ssh-ed25519"}, nil, "ssh_algorithms_unavailable", ": no host-key algorithm to offer for stored key type ssh-rsa; use karvi ssh check --enroll"},
		{"RSA and Ed25519 read, left out of the list", Secure, opensshLike, []string{"rsa-sha2-256", "rsa-sha2-512"}, rsa + ed25519, []string{"ecdsa-sha2-nistp256"}, nil, "ssh_algorithms_unavailable", ": no host-key algorithm to offer for stored key types ssh-rsa, ssh-ed25519; use karvi ssh check --enroll"},
		{"RSA and Ed25519 read, RSA left out of the list", AcceptNew, opensshLike, []string{"rsa-sha2-256", "rsa-sha2-512"}, rsa + ed25519, []string{"ssh-ed25519"}, []string{"ssh-ed25519"}, "", ""},
		{"RSA and Ed25519, RSA prohibited", AcceptNew, opensshLike, rsaNames, rsa + ed25519, []string{"ssh-ed25519"}, []string{"ssh-ed25519"}, "", ""},
		{"insecure", Insecure, opensshLike, rsaNames, rsa, []string{"ssh-ed25519"}, []string{"ssh-ed25519"}, "", ""},
	} {
		p := Policy{Mode: c.mode, KnownHostsFile: store(t, c.content), Implements: implementing(c.implements), Prohibit: c.prohibit}
		got, err := p.HostKeyAlgorithms(c.list, "router1")
		if c.code != "" {
			if errorcodes.Of(err) != c.code || !strings.Contains(err.Error(), c.text) || got != nil {
				t.Errorf("%s: %q %v", c.name, got, err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q %v, want %q", c.name, got, err, c.want)
		}
	}
}

// TestVerifyNewToTransport: a device whose stored keys the transport
// cannot read is new to it. accept-new learns the presented key beside
// them, says which it could not read, and matches it after; a changed key
// of the learned type is then host_key_changed. secure refuses it as
// host_key_not_enrolled, naming the unread types. insecure compares with
// every stored key, as before. A stored key the transport reads decides:
// another key presented is host_key_changed, nothing learned. A store of
// prohibited types is host_key_type_prohibited on either transport,
// nothing learned.
func TestVerifyNewToTransport(t *testing.T) {
	mldsa := "router1 ssh-mldsa-65 " + fakeKey(1) + "\n"
	system := implementing(opensshLike)

	file := store(t, mldsa)
	p := Policy{Mode: AcceptNew, KnownHostsFile: file, Implements: system}
	v, err := Verify(p, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2)))
	if err != nil || !v.Stored || !reflect.DeepEqual(v.Unread, []string{"ssh-mldsa-65"}) || v.Mismatch != nil {
		t.Fatalf("accept-new: %+v %v", v, err)
	}
	if after, _ := os.ReadFile(file); string(after) != mldsa+"router1 ssh-ed25519 "+fakeKey(2)+" karvi-auto-enrolled\n" {
		t.Fatalf("store after learning:\n%s", after)
	}
	if v, err := Verify(p, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2))); err != nil || v.Stored || v.Unread != nil {
		t.Fatalf("the learned key: %+v %v", v, err)
	}
	if _, err := Verify(p, "router1", 22, "ssh-ed25519", wire(t, fakeKey(3))); errorcodes.Of(err) != "host_key_changed" {
		t.Fatalf("a changed key after learning: %v", err)
	}
	// native reads the ML-DSA key: the presented Ed25519 key is a change.
	native := Policy{Mode: AcceptNew, KnownHostsFile: store(t, mldsa), Implements: implementing(xcryptoLike)}
	if _, err := Verify(native, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2))); errorcodes.Of(err) != "host_key_changed" {
		t.Fatalf("native, a read key: %v", err)
	}

	two := mldsa + "router1 ssh-mldsa-87 " + fakeKey(7) + "\n"
	secure := store(t, two)
	_, err = Verify(Policy{Mode: Secure, KnownHostsFile: secure, Implements: system}, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2)))
	if errorcodes.Of(err) != "host_key_not_enrolled" || !strings.Contains(err.Error(), "cannot read stored key types ssh-mldsa-65, ssh-mldsa-87") {
		t.Fatalf("secure: %v", err)
	}
	if after, _ := os.ReadFile(secure); string(after) != two {
		t.Fatalf("secure wrote the store:\n%s", after)
	}

	insecure := store(t, mldsa)
	v, err = Verify(Policy{Mode: Insecure, KnownHostsFile: insecure, Implements: system}, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2)))
	if err != nil || v.Stored || v.Mismatch == nil || !strings.HasPrefix(v.Mismatch.Enrolled[0], "ssh-mldsa-65 SHA256:") {
		t.Fatalf("insecure: %+v %v", v, err)
	}
	if after, _ := os.ReadFile(insecure); string(after) != mldsa {
		t.Fatalf("insecure wrote the store:\n%s", after)
	}

	for _, content := range []string{"router1 sk-ssh-ed25519@openssh.com " + fakeKey(4) + "\n", "router1 ssh-dss " + fakeKey(5) + "\n"} {
		for _, implements := range [][]string{opensshLike, xcryptoLike} {
			file := store(t, content)
			v, err := Verify(Policy{Mode: AcceptNew, KnownHostsFile: file, Implements: implementing(implements)}, "router1", 22, "ssh-ed25519", wire(t, fakeKey(2)))
			if errorcodes.Of(err) != "host_key_type_prohibited" || v.Stored {
				t.Errorf("%q: %+v %v", content, v, err)
			}
			if after, _ := os.ReadFile(file); string(after) != content {
				t.Errorf("%q: the store changed:\n%s", content, after)
			}
		}
	}
}

// TestEnrollReadsAsTheTransport: under the lock, a store whose keys the
// transport cannot read takes the new key; one where a key it reads was
// stored meanwhile, a different one, is host_key_changed_during_enrollment;
// one of prohibited types alone is host_key_type_prohibited.
func TestEnrollReadsAsTheTransport(t *testing.T) {
	mldsa := "router1 ssh-mldsa-65 " + fakeKey(1) + "\n"
	presented := []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(2)}}
	file := store(t, mldsa)
	if wrote, err := Enroll(Policy{KnownHostsFile: file, Implements: implementing(opensshLike)}, "router1", 22, presented); err != nil || !wrote {
		t.Fatalf("unread only: wrote=%t %v", wrote, err)
	}
	for _, c := range []struct{ content, code string }{
		{mldsa, "host_key_changed_during_enrollment"},
		{"router1 sk-ssh-ed25519@openssh.com " + fakeKey(4) + "\n", "host_key_type_prohibited"},
	} {
		file = store(t, c.content)
		if wrote, err := Enroll(Policy{KnownHostsFile: file, Implements: implementing(xcryptoLike)}, "router1", 22, presented); wrote || errorcodes.Of(err) != c.code {
			t.Fatalf("%q: wrote=%t %v", c.content, wrote, err)
		}
		if after, _ := os.ReadFile(file); string(after) != c.content {
			t.Fatalf("%q: store changed:\n%s", c.content, after)
		}
	}
}

// TestEnrollHoldsTheLock: Enroll reads and writes the store under its
// exclusive lock. While another holder keeps the lock, Enroll waits (the
// kernel lists it as a blocked waiter) and writes nothing; once released,
// it writes the key.
func TestEnrollHoldsTheLock(t *testing.T) {
	file := store(t, "")
	holder, err := os.OpenFile(file, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	type result struct {
		wrote bool
		err   error
	}
	done := make(chan result, 1)
	go func() {
		wrote, err := Enroll(Policy{KnownHostsFile: file}, "router1", 22, []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(2)}})
		done <- result{wrote, err}
	}()
	waitBlocked(t, inodeOf(t, file), func() bool { return len(done) > 0 })
	if after, _ := os.ReadFile(file); len(after) != 0 {
		t.Fatalf("written under another's lock: %q", after)
	}
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if r := <-done; r.err != nil || !r.wrote {
		t.Fatalf("after the release: %+v", r)
	}
	if after, _ := os.ReadFile(file); string(after) != "router1 ssh-ed25519 "+fakeKey(2)+" karvi-auto-enrolled\n" {
		t.Fatalf("store %q", after)
	}
}

// waitBlocked waits until a flock waiter is blocked on the file of inode;
// ended says the waiter returned early.
func waitBlocked(t *testing.T, inode uint64, ended func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !blockedOn(t, inode) {
		if ended() {
			t.Fatal("ended while the lock was held")
		}
		if time.Now().After(deadline) {
			t.Fatal("never waited on the lock")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// blockedOn says whether /proc/locks lists a blocked flock waiter on the
// file of inode: a line "N: -> FLOCK ADVISORY WRITE PID MAJ:MIN:INODE ...".
func blockedOn(t *testing.T, inode uint64) bool {
	t.Helper()
	f, err := os.Open("/proc/locks")
	if err != nil {
		t.Skipf("no /proc/locks: %v", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 7 && fields[1] == "->" && fields[2] == "FLOCK" && strings.HasSuffix(fields[6], fmt.Sprintf(":%d", inode)) {
			return true
		}
	}
	return false
}

// TestTypesNotOfferedNamesTheReadKeys: the failure of a device that offers
// none of the stored types the transport reads names those keys alone. A
// stored type the transport cannot read does not count as offered: the
// key changed.
func TestTypesNotOfferedNamesTheReadKeys(t *testing.T) {
	p := Policy{Mode: AcceptNew, KnownHostsFile: store(t, "router1 ssh-mldsa-65 "+fakeKey(1)+"\nrouter1 ssh-rsa "+fakeKey(2)+"\n"), Implements: implementing(opensshLike)}
	err := TypesNotOffered(p, "router1", []string{"rsa-sha2-512"}, []string{"ssh-ed25519", "ssh-mldsa-65"})
	if errorcodes.Of(err) != "host_key_changed" || !strings.Contains(err.Error(), "enrolled=ssh-rsa SHA256:") || strings.Contains(err.Error(), "ssh-mldsa-65 SHA256:") || !strings.Contains(err.Error(), "(offered: ssh-ed25519,ssh-mldsa-65)") {
		t.Fatalf("%v", err)
	}
}

// TestEnrolledPhraseNamesTheUnreadKeys: the notice of a key learned beside
// stored keys the transport cannot read names them.
func TestEnrolledPhraseNamesTheUnreadKeys(t *testing.T) {
	if got := EnrolledPhrase("ED25519", []string{"SSH-MLDSA-65"}).Text("router1"); got != "ssh accepted new host-key router1 (ED25519); cannot read stored SSH-MLDSA-65" {
		t.Fatalf("one: %q", got)
	}
	if got := EnrolledPhrase("ED25519", []string{"SSH-MLDSA-65", "ED25519-SK"}).Text("router1"); got != "ssh accepted new host-key router1 (ED25519); cannot read stored SSH-MLDSA-65, ED25519-SK" {
		t.Fatalf("two: %q", got)
	}
	if got := TypeLabels([]string{"ssh-mldsa-65", "sk-ssh-ed25519@openssh.com"}); !reflect.DeepEqual(got, []string{"SSH-MLDSA-65", "ED25519-SK"}) {
		t.Fatalf("labels %q", got)
	}
}
