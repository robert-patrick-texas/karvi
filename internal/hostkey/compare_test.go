package hostkey

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// fingerprintOf is OpenSSH's SHA256 fingerprint of a base64 key blob.
func fingerprintOf(t *testing.T, blob string) string {
	t.Helper()
	sum := sha256.Sum256(wire(t, blob))
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// hashed is the host field OpenSSH's HashKnownHosts writes for name.
func hashed(name string) string { return hashedWith([]byte("karvi compare salt 1"), name) }

// hashedWith is the hashed host field for name under salt.
func hashedWith(salt []byte, name string) string {
	mac := hmac.New(sha1.New, salt)
	mac.Write([]byte(name))
	return "|1|" + base64.StdEncoding.EncodeToString(salt) + "|" + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// TestCompare: a row for each presented key in the order given, then one
// for each stored key of a type none presented (gone), in file order. ok
// is the stored key of its type, new a type the store holds none of,
// changed a type it holds another key of, revoked a key it marks @revoked
// (even beside a plain line of it). Every type is compared alike, whatever
// the transport reads or prohibits. A revoked line, a marker line, and
// another device's or port's line are no stored key of the device. The
// store is read, never written.
func TestCompare(t *testing.T) {
	ed, ecdsa, rsaOld, rsaNew, p384, mldsa, sk := fakeKey(1), fakeKey(2), fakeKey(3), fakeKey(4), fakeKey(5), fakeKey(6), fakeKey(7)
	content := "router1 ssh-ed25519 " + ed + "\n" +
		"router1 ssh-rsa " + rsaOld + "\n" +
		"router2 ecdsa-sha2-nistp256 " + fakeKey(20) + "\n" +
		"[router1]:2222 ecdsa-sha2-nistp256 " + fakeKey(21) + "\n" +
		"router1 ecdsa-sha2-nistp384 " + p384 + "\n" +
		"@revoked router1 ssh-mldsa-65 " + mldsa + "\n" +
		"router1 ssh-mldsa-65 " + mldsa + "\n" +
		"@revoked router1 ecdsa-sha2-nistp521 " + fakeKey(22) + "\n" +
		"@cert-authority router1 ssh-mldsa-87 " + fakeKey(23) + "\n" +
		"router1 sk-ssh-ed25519@openssh.com " + sk + "\n" +
		"router1 ecdsa-sha2-nistp384 " + p384 + "\n"
	file := store(t, content)
	p := Policy{Mode: Secure, KnownHostsFile: file, Implements: implementing(opensshLike), Prohibit: []string{"ssh-ed25519"}}
	presented := []Presented{
		{Type: "ssh-ed25519", Wire: wire(t, ed)},
		{Type: "ecdsa-sha2-nistp256", Wire: wire(t, ecdsa)},
		{Type: "ssh-rsa", Wire: wire(t, rsaNew)},
		{Type: "ssh-mldsa-65", Wire: wire(t, mldsa)},
	}
	rows, err := Compare(p, "router1", 22, presented)
	want := []KeyRow{
		{Type: "ssh-ed25519", Fingerprint: fingerprintOf(t, ed), State: KeyOK},
		{Type: "ecdsa-sha2-nistp256", Fingerprint: fingerprintOf(t, ecdsa), State: KeyNew},
		{Type: "ssh-rsa", Fingerprint: fingerprintOf(t, rsaNew), State: KeyChanged},
		{Type: "ssh-mldsa-65", Fingerprint: fingerprintOf(t, mldsa), State: KeyRevoked},
		{Type: "ecdsa-sha2-nistp384", Fingerprint: fingerprintOf(t, p384), State: KeyGone},
		{Type: "sk-ssh-ed25519@openssh.com", Fingerprint: fingerprintOf(t, sk), State: KeyGone},
	}
	if err != nil || !slices.Equal(rows, want) {
		t.Errorf("rows %v\n%+v\nwant\n%+v", err, rows, want)
	}
	if after, _ := os.ReadFile(file); string(after) != content {
		t.Errorf("the store changed:\n%s", after)
	}
}

// TestCompareTwoKeysOfOneType: a device may hold two stored keys of one
// type; either is ok, a third is changed, and neither is gone while a key
// of the type is presented. With none presented, both are gone.
func TestCompareTwoKeysOfOneType(t *testing.T) {
	a, b, c := fakeKey(1), fakeKey(2), fakeKey(3)
	p := Policy{Mode: AcceptNew, KnownHostsFile: store(t, "router1 ssh-ed25519 "+a+"\nrouter1 ssh-ed25519 "+b+"\n")}
	for _, tc := range []struct {
		presented []Presented
		want      []KeyRow
	}{
		{[]Presented{{Type: "ssh-ed25519", Wire: wire(t, b)}}, []KeyRow{{Type: "ssh-ed25519", Fingerprint: fingerprintOf(t, b), State: KeyOK}}},
		{[]Presented{{Type: "ssh-ed25519", Wire: wire(t, c)}}, []KeyRow{{Type: "ssh-ed25519", Fingerprint: fingerprintOf(t, c), State: KeyChanged}}},
		{nil, []KeyRow{{Type: "ssh-ed25519", Fingerprint: fingerprintOf(t, a), State: KeyGone}, {Type: "ssh-ed25519", Fingerprint: fingerprintOf(t, b), State: KeyGone}}},
	} {
		if rows, err := Compare(p, "router1", 22, tc.presented); err != nil || !slices.Equal(rows, tc.want) {
			t.Errorf("presented %d: %v\n%+v\nwant\n%+v", len(tc.presented), err, rows, tc.want)
		}
	}
}

// TestCompareIdentity: the store's lines are matched under the device's
// identity, a hashed host field too: router1 on port 22 (and port 0),
// [router1]:2222 on port 2222, each blind to the other's keys.
func TestCompareIdentity(t *testing.T) {
	onPort22, on2222 := fakeKey(1), fakeKey(2)
	ed := func(blob string) []Presented { return []Presented{{Type: "ssh-ed25519", Wire: wire(t, blob)}} }
	for _, content := range []string{
		"router1 ssh-ed25519 " + onPort22 + "\n[router1]:2222 ssh-ed25519 " + on2222 + "\n",
		hashed("router1") + " ssh-ed25519 " + onPort22 + "\n" + hashed("[router1]:2222") + " ssh-ed25519 " + on2222 + "\n",
	} {
		p := Policy{Mode: AcceptNew, KnownHostsFile: store(t, content)}
		for _, tc := range []struct {
			port  int
			blob  string
			state KeyState
		}{
			{22, onPort22, KeyOK},
			{0, onPort22, KeyOK},
			{2222, on2222, KeyOK},
			{22, on2222, KeyChanged},
			{2222, onPort22, KeyChanged},
		} {
			rows, err := Compare(p, "router1", tc.port, ed(tc.blob))
			if err != nil || len(rows) != 1 || rows[0].State != tc.state {
				t.Errorf("%q, port %d: %+v %v, want %s", content, tc.port, rows, err, tc.state)
			}
		}
		if rows, err := Compare(p, "router1", 2200, ed(on2222)); err != nil || len(rows) != 1 || rows[0].State != KeyNew {
			t.Errorf("%q, port 2200: %+v %v, want new", content, rows, err)
		}
	}
}

// TestCompareStoreUnread: a missing store holds none, so every presented
// key is new. A store that cannot be read is
// host_key_trust_store_unavailable, and one whose matching line holds no
// key keeps its own code; no rows either way.
func TestCompareStoreUnread(t *testing.T) {
	ed := []Presented{{Type: "ssh-ed25519", Wire: wire(t, fakeKey(1))}}
	missing := Policy{Mode: AcceptNew, KnownHostsFile: filepath.Join(t.TempDir(), "known_hosts")}
	if rows, err := Compare(missing, "router1", 22, ed); err != nil || len(rows) != 1 || rows[0].State != KeyNew {
		t.Errorf("a missing store: %+v %v", rows, err)
	}
	if _, err := os.Stat(missing.KnownHostsFile); !os.IsNotExist(err) {
		t.Errorf("a missing store was made: %v", err)
	}
	unreadable := []string{t.TempDir()} // a folder: it opens, its read fails
	if os.Getuid() != 0 {
		closed := store(t, "router1 ssh-ed25519 "+fakeKey(1)+"\n")
		if err := os.Chmod(closed, 0); err != nil {
			t.Fatal(err)
		}
		unreadable = append(unreadable, closed)
	}
	for _, file := range unreadable {
		rows, err := Compare(Policy{Mode: AcceptNew, KnownHostsFile: file}, "router1", 22, ed)
		if errorcodes.Of(err) != "host_key_trust_store_unavailable" || rows != nil {
			t.Errorf("%s: %+v %v", file, rows, err)
		}
	}
	rows, err := Compare(Policy{Mode: AcceptNew, KnownHostsFile: store(t, "router1 ssh-ed25519 not-base64!\n")}, "router1", 22, ed)
	if errorcodes.Of(err) != "host_key_trust_store_entry_invalid" || rows != nil {
		t.Errorf("an invalid line: %+v %v", rows, err)
	}
}
