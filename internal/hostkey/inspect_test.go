package hostkey

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

func fakeKey(seed byte) string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = seed + byte(i)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

// enrolledHost says whether the store holds a key of the device on port
// that a transport reading every type must match.
func enrolledHost(file, host string, port int) bool {
	read, _, err := Policy{KnownHostsFile: file}.StoredTypes(Identity(host, port))
	return err == nil && len(read) > 0
}

func fakeScanner(t *testing.T, blob string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ssh-keyscan")
	script := "#!/bin/sh\nprintf '%s\\n' \"device ssh-ed25519 " + blob + "\"\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestInspectMatchMismatchAndUnknown(t *testing.T) {
	home := t.TempDir()
	known := filepath.Join(home, "known_hosts")
	enrolled := fakeKey(1)
	if err := os.WriteFile(known, []byte("router1,192.0.2.10 ssh-ed25519 "+enrolled+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	got, err := inspectRemoteWithBinary(ctx, fakeScanner(t, enrolled), known, "router1", "192.0.2.10", 22, time.Second)
	if err != nil || got.Comparison != Match {
		t.Fatalf("match=%+v err=%v", got, err)
	}
	got, err = inspectRemoteWithBinary(ctx, fakeScanner(t, fakeKey(9)), known, "router1", "192.0.2.10", 22, time.Second)
	if err != nil || got.Comparison != Mismatch {
		t.Fatalf("mismatch=%+v err=%v", got, err)
	}
	got, err = inspectRemoteWithBinary(ctx, fakeScanner(t, fakeKey(9)), known, "router2", "192.0.2.11", 22, time.Second)
	if err != nil || got.Comparison != Unknown {
		t.Fatalf("unknown=%+v err=%v", got, err)
	}
}

func TestEnrollAppendsAndRejectsChange(t *testing.T) {
	home := t.TempDir()
	known := filepath.Join(home, "known_hosts")
	if err := os.WriteFile(known, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	first := []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(1)}}
	if wrote, err := Enroll(Policy{KnownHostsFile: known}, "router1", 22, first); err != nil || !wrote {
		t.Fatalf("first enroll: wrote=%t %v", wrote, err)
	}
	data, err := os.ReadFile(known)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "router1 ssh-ed25519") || strings.Contains(string(data), "192.0.2.10") {
		t.Fatalf("enrollment=%q", data)
	}
	// The same key stored meanwhile by another process: nothing written,
	// and wrote false, so that only the process that stored it says so.
	if wrote, err := Enroll(Policy{KnownHostsFile: known}, "router1", 22, first); err != nil || wrote {
		t.Fatalf("idempotent enroll: wrote=%t %v", wrote, err)
	}
	changed := []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(8)}}
	if _, err := Enroll(Policy{KnownHostsFile: known}, "router1", 22, changed); err == nil || !strings.Contains(err.Error(), "host_key_changed") {
		t.Fatalf("expected change rejection, got %v", err)
	}
}

// TestEnrollAfterALastLineWithoutNewline: a store whose last line lacks
// its newline gets one before the enrolled line, so that both lines stay
// whole and both devices are found.
func TestEnrollAfterALastLineWithoutNewline(t *testing.T) {
	known := filepath.Join(t.TempDir(), "known_hosts")
	first := "router1 ssh-ed25519 " + fakeKey(1)
	if err := os.WriteFile(known, []byte(first), 0o600); err != nil {
		t.Fatal(err)
	}
	if wrote, err := Enroll(Policy{KnownHostsFile: known}, "router2", 22, []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(2)}}); err != nil || !wrote {
		t.Fatalf("enroll: wrote=%t %v", wrote, err)
	}
	data, err := os.ReadFile(known)
	if err != nil {
		t.Fatal(err)
	}
	if want := first + "\nrouter2 ssh-ed25519 " + fakeKey(2) + " karvi-auto-enrolled\n"; string(data) != want {
		t.Fatalf("store:\n%q\nwant:\n%q", data, want)
	}
	if !enrolledHost(known, "router1", 22) || !enrolledHost(known, "router2", 22) {
		t.Fatalf("a device not found in:\n%s", data)
	}
}

// TestEnrollRefusesARevokedKey: a key the store marks @revoked for the
// device, read under the lock, is host_key_revoked and nothing is written.
func TestEnrollRefusesARevokedKey(t *testing.T) {
	known := filepath.Join(t.TempDir(), "known_hosts")
	content := "@revoked * ssh-ed25519 " + fakeKey(1) + "\n"
	if err := os.WriteFile(known, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	wrote, err := Enroll(Policy{KnownHostsFile: known}, "router1", 22, []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(1)}})
	if wrote || errorcodes.Of(err) != "host_key_revoked" {
		t.Fatalf("wrote=%t %v", wrote, err)
	}
	if data, _ := os.ReadFile(known); string(data) != content {
		t.Fatalf("store changed:\n%s", data)
	}
}

// TestScannedRevokedKeyIsRefused: a key ssh-keyscan reads from the device
// that the store marks @revoked for it is host_key_revoked, with or without
// a plain line for the device.
func TestScannedRevokedKeyIsRefused(t *testing.T) {
	revoked := fakeKey(8)
	for _, content := range []string{
		"@revoked router1 ssh-ed25519 " + revoked + "\n",
		"router1 ssh-ed25519 " + revoked + "\n@revoked * ssh-ed25519 " + revoked + "\n",
	} {
		known := filepath.Join(t.TempDir(), "known_hosts")
		if err := os.WriteFile(known, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := inspectRemoteWithBinary(context.Background(), fakeScanner(t, revoked), known, "router1", "192.0.2.10", 22, time.Second)
		if errorcodes.Of(err) != "host_key_revoked" {
			t.Errorf("%q: %+v %v", content, got, err)
		}
	}
}

// TestIdentityPerPort: the canonical name on port 22, [canonical]:PORT elsewhere, and no address in either.
// The name keeps every character: rtr1], [rtr1 and [rtr1] are not rtr1, and
// a space at either end stays. A name in the [name]:PORT form takes that
// form on port 22 too, so it is not that port's identity.
func TestIdentityPerPort(t *testing.T) {
	for _, tc := range []struct {
		host string
		port int
		want string
	}{{"router1", 22, "router1"}, {"router1", 0, "router1"}, {"router1", 2222, "[router1]:2222"},
		{"rtr1]", 22, "rtr1]"}, {"rtr1]", 2222, "[rtr1]]:2222"},
		{"[rtr1", 22, "[rtr1"}, {"[rtr1", 2222, "[[rtr1]:2222"},
		{"[rtr1]", 22, "[rtr1]"}, {"[rtr1]", 2222, "[[rtr1]]:2222"},
		{" rtr1", 22, " rtr1"}, {"rtr1 ", 2222, "[rtr1 ]:2222"},
		{"[rtr1]:2222", 22, "[[rtr1]:2222]:22"}, {"[rtr1]:2222", 0, "[[rtr1]:2222]:22"},
		{"192.0.2.10", 22, "192.0.2.10"}, {"192.0.2.10", 2222, "[192.0.2.10]:2222"},
		{"2001:db8::10", 22, "2001:db8::10"}, {"2001:db8::10", 2222, "[2001:db8::10]:2222"}} {
		if got := Identity(tc.host, tc.port); got != tc.want {
			t.Errorf("Identity(%q, %d) = %q, want %q", tc.host, tc.port, got, tc.want)
		}
	}
	known := filepath.Join(t.TempDir(), "known_hosts")
	store := "[router1]:2222 ssh-ed25519 " + fakeKey(1) + "\nrouter2 ssh-ed25519 " + fakeKey(2) + "\n[192.0.2.30]:2222 ssh-ed25519 " + fakeKey(3) + "\n"
	if err := os.WriteFile(known, []byte(store), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		host string
		port int
		want bool
	}{{"router1", 2222, true}, {"router1", 22, false}, {"router1", 2223, false}, {"router2", 22, true}, {"router2", 2222, false}, {"router3", 2222, false}} {
		if got := enrolledHost(known, tc.host, tc.port); got != tc.want {
			t.Fatalf("enrolledHost(%q, %d) = %t", tc.host, tc.port, got)
		}
	}
}

// TestANameReadsNoOtherDevicesKey: the store holds rtr1's key on ports 22
// and 2222. A device named rtr1 with a bracket or a space at an end, or
// named [rtr1]:2222, on port 22 reads no stored key: secure refuses it as
// not enrolled, and accept-new refuses its name (host_key_identity_invalid)
// and leaves the store as it was.
func TestANameReadsNoOtherDevicesKey(t *testing.T) {
	key := fakeKey(1)
	content := "rtr1 ssh-ed25519 " + key + "\n[rtr1]:2222 ssh-ed25519 " + key + "\n"
	file := store(t, content)
	if _, err := Verify(Policy{Mode: Secure, KnownHostsFile: file}, "rtr1", 22, "ssh-ed25519", wire(t, key)); err != nil {
		t.Fatalf("rtr1: %v", err)
	}
	for _, name := range []string{"rtr1]", "[rtr1", "[rtr1]", " rtr1", "rtr1 ", "[rtr1]:2222"} {
		if _, err := Verify(Policy{Mode: Secure, KnownHostsFile: file}, name, 22, "ssh-ed25519", wire(t, key)); codeOf(err) != "host_key_not_enrolled" {
			t.Errorf("%q secure: %v", name, err)
		}
		if v, err := Verify(Policy{Mode: AcceptNew, KnownHostsFile: file}, name, 22, "ssh-ed25519", wire(t, key)); v.Stored || codeOf(err) != "host_key_identity_invalid" {
			t.Errorf("%q accept-new: %+v %v", name, v, err)
		}
		for _, port := range []int{22, 2222} {
			if err := CheckIdentity(Identity(name, port)); codeOf(err) != "host_key_identity_invalid" {
				t.Errorf("CheckIdentity(Identity(%q, %d)): %v", name, port, err)
			}
		}
	}
	if after, _ := os.ReadFile(file); string(after) != content {
		t.Fatalf("store %q", after)
	}
}

// TestHostFieldMatchesAsOpenSSH: a host field matches a name as OpenSSH
// reads it; each verdict is ssh-keygen -F's (OpenSSH 10.2). * matches any
// run of bytes, none too; ? one byte; every other byte itself, ASCII case
// aside. ! before a token refuses the names it matches. A field that
// begins with | is one hashed name, compared whole as OpenSSH writes it
// (|1|, a 20-byte salt, base64 as written); in a comma list, |1| is plain
// text. A hashed name is the hash of the name in lower case: ssh lowers
// the name before it looks it up (ssh-keygen -F does not).
func TestHostFieldMatchesAsOpenSSH(t *testing.T) {
	kelvin, longS := "\xe2\x84\xaa", "\xc5\xbf" // U+212A and U+017F, which Unicode folds to k and s
	// slop is field with the base64 character before its last = moved
	// by one: a bit past the hash's last byte is set.
	slop := func(field string) string {
		const b64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
		i := strings.LastIndex(field, "=") - 1
		return field[:i] + string(b64[strings.IndexByte(b64, field[i])+1]) + field[i+1:]
	}
	for _, c := range []struct {
		field, name string
		want        bool
	}{
		{"rtr[1]", "rtr1", false},
		{"rtr[1]", "rtr[1]", true},
		{`rtr\4`, `rtr\4`, true},
		{`rtr\4`, "rtr4", false},
		{"r?r3", "rtr3", true},
		{"r?", "r", false},
		{"*.example.net", "rtr1.example.net", true},
		{"RTR2", "rtr2", true},
		{"R*", "rtr1", true},
		{"r*", "r", true},
		{"[router1]:2222", "[router1]:2222", true},
		{"[router1]:2222", "r:2222", false},
		{"[a-z]*", "rtr1", false},
		{"!rtr1,rtr*", "rtr1", false},
		{"!rtr1,rtr*", "rtr2", true},
		{"*.example.net", "a/b.example.net", true},
		{"r??", "rö", true},
		{"RÖ*", "rö1", false},
		{"ROUTÉR", "routér", false},
		{"ROUTÉR", "routÉr", true},
		{"rtr" + kelvin, "rtrk", false},
		{"rtr" + kelvin, "rtrK", false},
		{longS + "tr1", "str1", false},
		{hashed("rtr1"), "rtr1", true},
		{hashed("rtr1"), "rtr2", false},
		{hashed("rtr1") + ",rtr2", "rtr2", false},
		{hashed("rtr1") + ",rtr2", "rtr1", false},
		{"rtr2," + hashed("rtr1"), "rtr1", false},
		{"rtr2," + hashed("rtr1"), "rtr2", true},
		{"!" + hashed("rtr1") + ",rtr*", "rtr1", true},
		{"|rtr1", "|rtr1", false},
		{"rtr1,|rtr2", "|rtr2", true},
		{"rtr*1", "rtr1", true},
		{"rtr[1]", "rtr{1}", false},
		{hashed("rtr1"), "RTR1", true},
		{hashed("[rtr1]:2222"), "[RTR1]:2222", true},
		{hashed("routÉr"), "ROUTÉR", true},
		{hashed("routér"), "ROUTÉR", false},
		{"|2|" + strings.TrimPrefix(hashed("rtr1"), "|1|"), "rtr1", false},
		{hashedWith(make([]byte, 16), "rtr1"), "rtr1", false},
		{slop(hashed("rtr1")), "rtr1", false},
	} {
		if got := hostFieldMatches(c.field, []string{c.name}); got != c.want {
			t.Errorf("%q against %q: %t, want %t", c.field, c.name, got, c.want)
		}
	}
}

func installKeyscanOnPath(t *testing.T, blob string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "ssh-keyscan")
	script := "#!/bin/sh\nprintf '%s\\n' \"device ssh-ed25519 " + blob + "\"\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestCompareInsecureComparesTheIdentity covers the system transport's
// insecure comparison: the enrolled key is looked up under the device's
// identity on its port, a differing key is a KeyMismatch with both
// fingerprints, a device the store does not hold is not compared, a
// failed ssh-keyscan is the reason, another policy compares nothing, and a
// presented key the store marks @revoked for the device, with no plain line
// for it, is host_key_revoked.
func TestCompareInsecureComparesTheIdentity(t *testing.T) {
	known := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(known, []byte("[router1]:2222 ssh-ed25519 "+fakeKey(1)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	installKeyscanOnPath(t, fakeKey(8))
	policy := Policy{Mode: Insecure, KnownHostsFile: known}
	for _, tc := range []struct {
		port     int
		mismatch bool
	}{{2222, true}, {22, false}, {2223, false}} {
		m, nc, err := CompareInsecure(context.Background(), policy, "router1", "192.0.2.10", tc.port)
		if (m != nil) != tc.mismatch || nc != nil || err != nil {
			t.Fatalf("port %d: %+v %+v %v", tc.port, m, nc, err)
		}
		if m != nil && (len(m.Enrolled) != 1 || len(m.Presented) == 0 || !strings.HasPrefix(m.Enrolled[0], "ssh-ed25519 SHA256:")) {
			t.Fatalf("port %d: fingerprints %+v", tc.port, m)
		}
	}
	if m, nc, err := CompareInsecure(context.Background(), Policy{Mode: AcceptNew, KnownHostsFile: known}, "router1", "192.0.2.10", 2222); m != nil || nc != nil || err != nil {
		t.Fatalf("accept-new compared: %+v %+v %v", m, nc, err)
	}
	revoked := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(revoked, []byte("@revoked [router1]:2222 ssh-ed25519 "+fakeKey(8)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m, nc, err := CompareInsecure(context.Background(), Policy{Mode: Insecure, KnownHostsFile: revoked}, "router1", "192.0.2.10", 2222); m != nil || nc != nil || errorcodes.Of(err) != "host_key_revoked" {
		t.Fatalf("revoked: %+v %+v %v", m, nc, err)
	}
	t.Setenv("PATH", t.TempDir())
	if m, nc, err := CompareInsecure(context.Background(), policy, "router1", "192.0.2.10", 2222); m != nil || nc == nil || err != nil || nc.Cause != NotComparedNoScanner || !strings.Contains(nc.Reason, "dependency_ssh_keyscan_unavailable") {
		t.Fatalf("no ssh-keyscan: %+v %+v %v", m, nc, err)
	}
}

// TestNotComparedCauses: an ssh-keyscan that ends without a key is "timed
// out" at or past its bound and "failed" before it, as ssh-keyscan reports
// both alike; one that prints nothing usable is "no usable key".
func TestNotComparedCauses(t *testing.T) {
	known := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(known, []byte("router1 ssh-ed25519 "+fakeKey(1)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ script, cause string }{
		{"sleep 1.2; exit 1", NotComparedTimedOut},
		{"exit 1", NotComparedScanFailed},
		{"exit 0", NotComparedNoKey},
	} {
		scanner := filepath.Join(t.TempDir(), "ssh-keyscan")
		if err := os.WriteFile(scanner, []byte("#!/bin/sh\n"+tc.script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		_, err := inspectRemoteWithBinary(context.Background(), scanner, known, "router1", "192.0.2.10", 22, time.Second)
		if err == nil || notComparedCause(err) != tc.cause {
			t.Errorf("%q: %v, cause %q, want %q", tc.script, err, notComparedCause(err), tc.cause)
		}
	}
}

// TestStoreKeysKeepsTheKeysBeforeALongLine: a line over 4 MiB ends the
// read with an error, and the keys read before it come back with the
// error. TypesNotOffered reads past the error and names them.
func TestStoreKeysKeepsTheKeysBeforeALongLine(t *testing.T) {
	ed, revokedKey := fakeKey(1), fakeKey(2)
	file := store(t, "router1 ssh-ed25519 "+ed+"\n@revoked router1 ssh-rsa "+revokedKey+"\n# "+strings.Repeat("x", 4<<20)+"\nrouter1 ssh-rsa "+fakeKey(3)+"\n")
	enrolled, revoked, err := storeKeys(file, []string{"router1"})
	if !errors.Is(err, bufio.ErrTooLong) || len(enrolled) != 1 || enrolled[0].Blob != ed || len(revoked) != 1 || revoked[0].Blob != revokedKey {
		t.Fatalf("enrolled=%v revoked=%v err=%v", enrolled, revoked, err)
	}
	if err := TypesNotOffered(Policy{KnownHostsFile: file}, "router1", []string{"ssh-ed25519"}, []string{"ssh-rsa"}); !strings.Contains(err.Error(), "enrolled=ssh-ed25519 "+fingerprintOf(t, ed)+";") {
		t.Fatalf("%v", err)
	}
	// A matching line whose key is not base64 gives the error alone.
	file = store(t, "router1 ssh-ed25519 "+ed+"\nrouter1 ssh-rsa not-base64\n")
	if enrolled, revoked, err := storeKeys(file, []string{"router1"}); errorcodes.Of(err) != "host_key_trust_store_entry_invalid" || enrolled != nil || revoked != nil {
		t.Fatalf("enrolled=%v revoked=%v err=%v", enrolled, revoked, err)
	}
}

// TestEnrollRefusesAMisreadName: a device name a known_hosts host field
// would read as more than one name, or as a pattern, a marker, a comment
// or a hashed name, or whose name holds [ or ] (they would blur the
// [name]:port form) or \ (OpenSSH's option parser, which reads
// HostKeyAlias, reads \\ as \), is host_key_identity_invalid, and nothing
// is written. The [name]:port form stays valid, whatever the name begins
// with.
func TestEnrollRefusesAMisreadName(t *testing.T) {
	key := []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(1)}}
	for _, c := range misreadDevices() {
		file := store(t, "# store\n")
		if wrote, err := Enroll(Policy{KnownHostsFile: file}, c.name, c.port, key); wrote || codeOf(err) != "host_key_identity_invalid" {
			t.Fatalf("%q port %d: wrote=%t %v", c.name, c.port, wrote, err)
		}
		if after, _ := os.ReadFile(file); string(after) != "# store\n" {
			t.Fatalf("%q port %d: store %q", c.name, c.port, after)
		}
	}
	for identity, valid := range map[string]bool{"[router1]:2222": true, "[rtr[1]]:2222": false, "[rtr\\1]:2222": false, "[rtr]1]:2222": false, "[]:2222": false,
		"rtr[1]": false, "rtr]": false, "[rtr1": false, `rtr\4`: false, `rtr\\4`: false} {
		if err := CheckIdentity(identity); (err == nil) != valid {
			t.Fatalf("%q: %v", identity, err)
		}
	}
	file := store(t, "")
	for _, name := range []string{"#router1", "@router1", "|router1", "router1"} {
		if wrote, err := Enroll(Policy{KnownHostsFile: file}, name, 2222, key); !wrote || err != nil {
			t.Fatalf("%q port 2222: wrote=%t %v", name, wrote, err)
		}
	}
	if after, _ := os.ReadFile(file); string(after) != "[#router1]:2222 ssh-ed25519 "+fakeKey(1)+" karvi-auto-enrolled\n[@router1]:2222 ssh-ed25519 "+fakeKey(1)+" karvi-auto-enrolled\n[|router1]:2222 ssh-ed25519 "+fakeKey(1)+" karvi-auto-enrolled\n[router1]:2222 ssh-ed25519 "+fakeKey(1)+" karvi-auto-enrolled\n" {
		t.Fatalf("store %q", after)
	}
}

// misreadNames are device names a known_hosts host field misreads on port
// 22.
var misreadNames = []string{"", "router1 x", "router1\tx", "router1\nx", "router1\u00a0x", "router1,router2", "router*", "router?", "!router1", "rout!er1", "@revoked", "#router1", "|1|abc", "rtr[1]", "rtr\\1", "rtr]1", "rtr[1", "rtr1]", "[rtr1", "[rtr1]", " rtr1", "rtr1 ", "[rtr1]:2222"}

// misreadDevice is a device name and port whose identity a known_hosts
// host field misreads.
type misreadDevice struct {
	name string
	port int
}

// misreadDevices are misreadNames on port 22, and the names misread on
// port 2222 too, inside [name]:2222.
func misreadDevices() []misreadDevice {
	var out []misreadDevice
	for _, name := range misreadNames {
		out = append(out, misreadDevice{name, 22})
	}
	for _, name := range []string{"", "rtr[1]", "rtr\\1", "rtr]1", "rtr]:1", "router1,*", "rtr1]", "[rtr1", "[rtr1]"} {
		out = append(out, misreadDevice{name, 2222})
	}
	return out
}
