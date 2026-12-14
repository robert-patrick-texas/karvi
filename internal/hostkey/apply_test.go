package hostkey

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// sshKey is a key of keyType a device presents: fakeKey's bytes for seed.
func sshKey(keyType string, seed byte) Presented {
	wire, _ := base64.StdEncoding.DecodeString(fakeKey(seed))
	return Presented{Type: keyType, Wire: wire}
}

func blobOf(key Presented) string { return base64.StdEncoding.EncodeToString(key.Wire) }

// keyText is key as a store line gives it: "TYPE BASE64".
func keyText(key Presented) string { return key.Type + " " + blobOf(key) }

// line is a store line for key under hosts, without its newline.
func line(hosts string, key Presented) string { return hosts + " " + keyText(key) }

// added is the line Apply adds for key under identity.
func added(identity string, key Presented) string {
	return line(identity, key) + " karvi-ssh-check\n"
}

// changesOf are keys as an Outcome lists them.
func changesOf(t *testing.T, keys ...Presented) []Change {
	t.Helper()
	var out []Change
	for _, key := range keys {
		out = append(out, Change{Type: key.Type, Fingerprint: fingerprintOf(t, blobOf(key))})
	}
	return out
}

// applyOne runs Apply on one update and fails on a store error.
func applyOne(t *testing.T, file string, u Update) Outcome {
	t.Helper()
	outcomes, err := Apply(Policy{Mode: AcceptNew, KnownHostsFile: file}, []Update{u})
	if err != nil || len(outcomes) != 1 {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	return outcomes[0]
}

// codeOf is the code of err's hostkey.Error, read from the error itself:
// C registers host_key_line_pattern, and errorcodes.Of names only registered
// codes.
func codeOf(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func sameOutcome(t *testing.T, got, want Outcome) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("outcome:\n%+v\nwant:\n%+v", got, want)
	}
}

func inodeOf(t *testing.T, file string) uint64 {
	t.Helper()
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	return info.Sys().(*syscall.Stat_t).Ino
}

func assertContent(t *testing.T, file, want string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("%s:\n%q\nwant:\n%q", filepath.Base(file), data, want)
	}
}

// assertFiles fails unless dir holds names and nothing else: no temporary
// file is left.
func assertFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	slices.Sort(names)
	if !slices.Equal(got, names) {
		t.Fatalf("folder holds %q, want %q", got, names)
	}
}

// assertUntouched fails unless the store still holds want in the same
// file (inode), with nothing beside it: no .old, no temporary file.
func assertUntouched(t *testing.T, file, want string, inode uint64) {
	t.Helper()
	assertContent(t, file, want)
	if got := inodeOf(t, file); got != inode {
		t.Fatalf("store rewritten: inode %d, was %d", got, inode)
	}
	assertFiles(t, filepath.Dir(file), filepath.Base(file))
}

// wrote applies u to a store of before, and fails unless the outcome is
// want, the store holds after, and .old holds before.
func wrote(t *testing.T, before string, u Update, want Outcome, after string) {
	t.Helper()
	file := store(t, before)
	sameOutcome(t, applyOne(t, file, u), want)
	assertContent(t, file, after)
	assertContent(t, file+".old", before)
}

// unchanged applies u to a store of before, fails unless the store is
// untouched, and gives u's outcome.
func unchanged(t *testing.T, before string, u Update) Outcome {
	t.Helper()
	file := store(t, before)
	inode := inodeOf(t, file)
	got := applyOne(t, file, u)
	assertUntouched(t, file, before, inode)
	return got
}

// refused fails unless u, applied to a store of before, is refused with
// code, its message holding text, and leaves the store untouched.
func refused(t *testing.T, before string, u Update, code, text string) {
	t.Helper()
	got := unchanged(t, before, u)
	if codeOf(got.Err) != code || !strings.Contains(got.Err.Error(), text) || got.Added != nil || got.Removed != nil {
		t.Fatalf("outcome %+v, want %s %q", got, code, text)
	}
}

// TestApplyEnrollAddsNewTypesAndKeepsStored: --enroll leaves a stored key
// the device presents and adds each other one once, in the order
// presented, at the end; the rest of the store stays.
func TestApplyEnrollAddsNewTypesAndKeepsStored(t *testing.T) {
	ed, rsa, p256, other := sshKey("ssh-ed25519", 1), sshKey("ssh-rsa", 2), sshKey("ecdsa-sha2-nistp256", 3), sshKey("ssh-ed25519", 9)
	before := "# routers\n" + line("router2", other) + "\n" + line("router1", ed) + "\n"
	wrote(t, before, Update{Host: "router1", Port: 22, Presented: []Presented{ed, rsa, p256, rsa}},
		Outcome{Added: changesOf(t, rsa, p256)}, before+added("router1", rsa)+added("router1", p256))
}

// TestApplyEnrollRefusesAChangedKey: a stored plain key of a presented
// key's type with another blob stops the device with host_key_changed,
// naming the type once and --replace; the store is not written.
func TestApplyEnrollRefusesAChangedKey(t *testing.T) {
	before := line("router1", sshKey("ssh-ed25519", 1)) + "\n" + line("router1", sshKey("ssh-rsa", 4)) + "\n"
	refused(t, before, Update{Host: "router1", Presented: []Presented{sshKey("ssh-ed25519", 2), sshKey("ssh-rsa", 4), sshKey("ecdsa-sha2-nistp256", 3)}},
		"host_key_changed", "ssh-ed25519 changed; use --replace")
	refused(t, before, Update{Host: "router1", Presented: []Presented{sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)}},
		"host_key_changed", ": ssh-ed25519 changed; use --replace")
}

// TestApplyReplaceRemovesAndAdds: --replace puts a presented key in place of
// the old key of its type, removes each line of a type the device did not
// present (each key once, in file order), keeps the lines of keys it
// presented, and adds a presented key of a type no line holds.
func TestApplyReplaceRemovesAndAdds(t *testing.T) {
	oldEd, newEd, p256, rsa, other, p384 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ecdsa-sha2-nistp256", 3), sshKey("ssh-rsa", 4), sshKey("ssh-ed25519", 5), sshKey("ecdsa-sha2-nistp384", 6)
	before := line("router1", oldEd) + "\n" + line("router1", p256) + "\n" + line("router2", other) + "\n" + line("router1", rsa) + "\n" + line("ROUTER1", p256) + "\n"
	wrote(t, before, Update{Host: "router1", Presented: []Presented{newEd, rsa, p384}, Replace: true},
		Outcome{Added: changesOf(t, newEd, p384), Removed: changesOf(t, oldEd, p256)},
		line("router1", newEd)+"\n"+line("router2", other)+"\n"+line("router1", rsa)+"\n"+added("router1", p384))
}

// TestApplyReplaceOnAnotherPort: a device on port 2222 is
// [router1]:2222; the lines of router1 on port 22 are another device's.
func TestApplyReplaceOnAnotherPort(t *testing.T) {
	a, b, c := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)
	wrote(t, line("router1", a)+"\n"+line("[router1]:2222", b)+"\n", Update{Host: "router1", Port: 2222, Presented: []Presented{c}, Replace: true},
		Outcome{Added: changesOf(t, c), Removed: changesOf(t, b)}, line("router1", a)+"\n"+line("[router1]:2222", c)+"\n")
}

// TestApplyNothingToChangeWritesNothing: a device whose presented keys are
// all stored, and nothing else is, leaves the store as it is under both
// options: no rewrite, no .old.
func TestApplyNothingToChangeWritesNothing(t *testing.T) {
	ed, rsa := sshKey("ssh-ed25519", 1), sshKey("ssh-rsa", 2)
	before := "# keep\n" + line("router1", ed) + "\n" + line("router1,192.0.2.10", rsa) + "\n"
	for _, replace := range []bool{false, true} {
		sameOutcome(t, unchanged(t, before, Update{Host: "router1", Presented: []Presented{ed, rsa}, Replace: replace}), Outcome{})
	}
}

// TestApplyReplaceRemovesUnreadTypes: --replace removes every plain line of
// the device whose key it did not present, a type native cannot read
// (ML-DSA) included.
func TestApplyReplaceRemovesUnreadTypes(t *testing.T) {
	mldsa, oldEd, newEd := sshKey("ssh-mldsa-65", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)
	wrote(t, line("router1", mldsa)+"\n"+line("router1", oldEd)+"\n", Update{Host: "router1", Presented: []Presented{newEd}, Replace: true},
		Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, mldsa, oldEd)}, line("router1", newEd)+"\n")
}

// TestApplyReplaceEditsInPlace: --replace edits every plain line whose host
// field matches the device: one for it alone, one that lists it beside
// other names (its aliases), and a hashed one. The old key of a presented
// type becomes the presented key in place: only the base64 changes, the
// host field, the type, the comment and the spacing stay byte for byte. A
// line of a type the device no longer presents goes, aliases and all. An
// in-place change is one key removed and one added.
func TestApplyReplaceEditsInPlace(t *testing.T) {
	oldEd, newEd, rsa, p256 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-rsa", 3), sshKey("ecdsa-sha2-nistp256", 4)
	replace := Update{Host: "router1", Presented: []Presented{newEd}, Replace: true}
	aliases := "router1,router1.example.net,192.0.2.10"
	wrote(t, "# routers\n"+line(aliases, oldEd)+" comment\n", replace,
		Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, "# routers\n"+line(aliases, newEd)+" comment\n")
	hashedLine := func(key Presented) string {
		return hashed("router1") + "\t ssh-ed25519\t" + blobOf(key) + "  # by ssh-keygen -H\r\n"
	}
	wrote(t, hashedLine(oldEd), replace, Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, hashedLine(newEd))
	for _, hosts := range []string{"router1,192.0.2.10", "192.0.2.10,ROUTER1"} {
		t.Run(hosts, func(t *testing.T) {
			wrote(t, "# x\n"+line(hosts, oldEd)+"\n", replace,
				Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, "# x\n"+line(hosts, newEd)+"\n")
		})
	}

	// A type no longer presented goes from an alias line; two lines of one
	// type are both replaced.
	before := line(aliases, rsa) + "\n" + line("router1", oldEd) + "\n" + line("router2", p256) + "\n" + line("router1.example.net,router1", oldEd) + " second\n"
	wrote(t, before, replace, Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, rsa, oldEd)},
		line("router1", newEd)+"\n"+line("router2", p256)+"\n"+line("router1.example.net,router1", newEd)+" second\n")

	// Each line takes the presented key of its own type, whatever the
	// order presented.
	before = line("router1", oldEd) + "\n"
	wrote(t, before, Update{Host: "router1", Presented: []Presented{rsa, newEd}, Replace: true},
		Outcome{Added: changesOf(t, rsa, newEd), Removed: changesOf(t, oldEd)}, line("router1", newEd)+"\n"+added("router1", rsa))

	// The presented key stored on one line already: the other line of its
	// type is replaced, a key removed and none added.
	before = line(aliases, newEd) + "\n" + line("router1", oldEd) + "\n"
	wrote(t, before, replace, Outcome{Removed: changesOf(t, oldEd)}, line(aliases, newEd)+"\n"+line("router1", newEd)+"\n")

	// --enroll never edits a line: a presented key of a new type is added.
	before = line(aliases, newEd) + "\n"
	for _, replace := range []bool{false, true} {
		wrote(t, before, Update{Host: "router1", Presented: []Presented{newEd, rsa}, Replace: replace}, Outcome{Added: changesOf(t, rsa)}, before+added("router1", rsa))
	}
}

// TestApplyReplaceRefusesAPatternLine: a line --replace would change whose
// host field holds a pattern (* or ?) or a negation (!) refuses the device
// with host_key_line_pattern, naming each such line, and the store stays.
// A pattern line that holds the presented key changes nothing and refuses
// nothing; a hashed token is no pattern.
func TestApplyReplaceRefusesAPatternLine(t *testing.T) {
	oldEd, newEd, rsa, p256 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-rsa", 3), sshKey("ecdsa-sha2-nistp256", 4)
	replace := Update{Host: "router1", Presented: []Presented{newEd}, Replace: true}
	for _, hosts := range []string{"router*", "router?", "*.example.com,router1", "router1,*.example.net", "router1,!router2", "router1,192.0.2.1?"} {
		t.Run(hosts, func(t *testing.T) {
			refused(t, "# pattern\n"+line(hosts, oldEd)+"\n", replace, "host_key_line_pattern", "line 2 holds a pattern")
			refused(t, "# pattern\n"+line(hosts, rsa)+"\n", replace, "host_key_line_pattern", "line 2 holds a pattern")
		})
	}
	refused(t, line("router1", oldEd)+"\n# x\n"+line("router1,!router2", rsa)+"\n"+line("r*", p256)+"\n", replace,
		"host_key_line_pattern", "lines 3, 4 hold a pattern")

	// OpenSSH's port form wraps a plain name in brackets.
	for _, aliases := range []string{"[router1]:2222,[192.0.2.10]:2222", "[router1]:2222,[router1.example.net]:2222"} {
		wrote(t, line(aliases, oldEd)+"\n", Update{Host: "router1", Port: 2222, Presented: []Presented{newEd}, Replace: true},
			Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, line(aliases, newEd)+"\n")
	}
	wrote(t, line("router1,[router1]:2222", oldEd)+"\n", replace,
		Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, line("router1,[router1]:2222", newEd)+"\n")

	before := line("router*", newEd) + "\n" + line("router1", oldEd) + "\n"
	wrote(t, before, replace, Outcome{Removed: changesOf(t, oldEd)}, line("router*", newEd)+"\n"+line("router1", newEd)+"\n")
	sameOutcome(t, unchanged(t, line("router*,!router2", newEd)+"\n", replace), Outcome{})
}

// TestHoldsPattern: a host field holds a pattern when a token holds * or
// ?, and a negation when one begins with !; [, ] and \ are a name's own.
func TestHoldsPattern(t *testing.T) {
	for hosts, want := range map[string]bool{"rtr[1]": false, `rtr\4`: false, "router1,[router1]:2222": false,
		"rtr*": true, "r?r1": true, "!rtr1": true, "router1,!router2": true} {
		if got := holdsPattern(hosts); got != want {
			t.Errorf("holdsPattern(%q) = %t", hosts, got)
		}
	}
}

// TestStoreReadsHostFieldsAsOpenSSH: a line rtr[1] names the host rtr[1]
// alone, as OpenSSH reads it, so rtr1 has no key there: secure refuses
// rtr1 as not enrolled, and --replace for rtr1 adds rtr1's own line and
// leaves that one as it was. The same for \, a class, and rtr1's hash in a
// comma list (plain text there). A line that also names the device itself
// is the device's own: --replace edits it.
func TestStoreReadsHostFieldsAsOpenSSH(t *testing.T) {
	oldEd, newEd := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	for _, hosts := range []string{"rtr[1]", `rtr\1`, "rtr[0-9]", "rtr2," + hashed("rtr1"), hashed("rtr1") + ",rtr2"} {
		t.Run(hosts, func(t *testing.T) {
			before := line(hosts, oldEd) + "\n"
			secure := Policy{Mode: Secure, KnownHostsFile: store(t, before)}
			if _, err := Verify(secure, "rtr1", 22, oldEd.Type, oldEd.Wire); codeOf(err) != "host_key_not_enrolled" {
				t.Fatalf("secure rtr1: %v", err)
			}
			wrote(t, before, Update{Host: "rtr1", Presented: []Presented{newEd}, Replace: true},
				Outcome{Added: changesOf(t, newEd)}, before+added("rtr1", newEd))
		})
	}
	before := line("[router1]:2222", oldEd) + "\n"
	wrote(t, before, Update{Host: "r:2222", Presented: []Presented{newEd}, Replace: true},
		Outcome{Added: changesOf(t, newEd)}, before+added("r:2222", newEd))

	replace := Update{Host: "router1", Presented: []Presented{newEd}, Replace: true}
	for _, hosts := range []string{"router1,rtr[1]", `router1,rtr\1`, "router1,[rtr[1]]:2222", `router1,[rtr\1]:2222`, "router1,[router1]", "router1,rtr[1", "router1,rtr]1"} {
		wrote(t, line(hosts, oldEd)+"\n", replace, Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, line(hosts, newEd)+"\n")
	}

	// ssh lowers a name before it looks up its hash: rtr1's hashed line is
	// RTR1's, and accept-new learns no second key.
	file := store(t, line(hashed("rtr1"), oldEd)+"\n")
	if v, err := Verify(Policy{Mode: AcceptNew, KnownHostsFile: file}, "RTR1", 22, oldEd.Type, oldEd.Wire); err != nil || v.Stored {
		t.Fatalf("RTR1: %+v %v", v, err)
	}
}

// TestStoreLineFieldsAsOpenSSH: OpenSSH splits a store line on space and
// tab alone, up to its newline, and its base64 decoder skips \r, \v and \f
// in a key. A no-break space, a vertical tab or a form feed after the name
// joins it to the type: no key for rtr1. A CRLF line, or a form feed in the
// key, gives rtr1's key. --replace keeps a \r, \f or \v after the key. A
// line whose key is \r, \v or \f alone, or whose type is no SSH name, is
// no key line: OpenSSH skips it.
func TestStoreLineFieldsAsOpenSSH(t *testing.T) {
	ed, newEd := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	blob := blobOf(ed)
	for text, want := range map[string]bool{
		"rtr1\xc2\xa0ssh-ed25519 " + blob + "\n":                  false,
		"rtr1\vssh-ed25519 " + blob + "\n":                        false,
		"rtr1\fssh-ed25519 " + blob + "\n":                        false,
		"rtr1 ssh-ed25519 " + blob + "\r\n":                       true,
		"rtr1 ssh-ed25519 " + blob + "\f\n":                       true,
		"rtr1 ssh-ed25519 " + blob[:10] + "\f" + blob[10:] + "\n": true,
		" \t rtr1 \t ssh-ed25519\t" + blob + " comment\r\n":       true,
	} {
		enrolled, _, err := storeKeys(store(t, text), []string{"rtr1"})
		if got := err == nil && slices.Equal(enrolled, []keyRecord{{Type: ed.Type, Blob: blob}}); got != want {
			t.Errorf("%q: %v %v, want %t", text, enrolled, err, want)
		}
	}
	for _, end := range []string{"\r\n", "\f\n", "\v\n"} {
		wrote(t, line("rtr1", ed)+end, Update{Host: "rtr1", Presented: []Presented{newEd}, Replace: true},
			Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, ed)}, line("rtr1", newEd)+end)
	}
	for _, text := range []string{"rtr1 ssh-ed25519 \r\n", "rtr1 ssh-ed25519 \f\n", "rtr1 ssh-ed25519 \v\n", "rtr1 ssh-ed25519\r " + blob + "\n", "rtr1 ssh-ed25519\r !!!\n"} {
		file := store(t, text)
		if enrolled, _, err := storeKeys(file, []string{"rtr1"}); err != nil || len(enrolled) != 0 {
			t.Errorf("%q: %v %v, want no key", text, enrolled, err)
		}
		if _, err := Verify(Policy{Mode: Secure, KnownHostsFile: file}, "rtr1", 22, ed.Type, ed.Wire); codeOf(err) != "host_key_not_enrolled" {
			t.Errorf("%q secure: %v", text, err)
		}
	}
}

// TestApplyRevoked: a presented key a matching @revoked line marks stops
// the device with host_key_revoked under both options, and nothing is
// written. A @revoked line stays byte for byte under --replace.
func TestApplyRevoked(t *testing.T) {
	ed, rsa, oldEd, newEd := sshKey("ssh-ed25519", 1), sshKey("ssh-rsa", 2), sshKey("ssh-ed25519", 3), sshKey("ssh-ed25519", 4)
	before := "@revoked " + line("*", ed) + "\n" + line("router1", rsa) + "\n"
	for _, replace := range []bool{false, true} {
		refused(t, before, Update{Host: "router1", Presented: []Presented{rsa, ed}, Replace: replace}, "host_key_revoked", "")
	}

	revoked := "@revoked  router1\tssh-ed25519 " + blobOf(oldEd) + "  retired key\n"
	wrote(t, revoked+line("router1", oldEd)+"\n", Update{Host: "router1", Presented: []Presented{newEd}, Replace: true},
		Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, revoked+line("router1", newEd)+"\n")
}

// TestApplyKeepsOtherLinesByteForByte: comments, blank lines, CRLF ends,
// @cert-authority lines (the device's own too), other hosts' lines and
// another port's lines stay as they were, in their order.
func TestApplyKeepsOtherLinesByteForByte(t *testing.T) {
	ca, oldEd, newEd, x, y := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3), sshKey("ssh-ed25519", 4), sshKey("ssh-rsa", 5)
	head := "# karvi test store\r\n" +
		"\n" +
		"   \t\n" +
		"@cert-authority *.example.com " + keyText(ca) + " ca@example.com\n" +
		"router10\tssh-ed25519  " + blobOf(x) + "   trailing \n" +
		"@cert-authority router1 " + keyText(ca) + "\n"
	tail := "[router1]:2222 " + keyText(x) + "\n" +
		"192.0.2.10 " + keyText(y) + "\n"
	wrote(t, head+line("router1", oldEd)+" old comment\r\n"+tail, Update{Host: "router1", Presented: []Presented{newEd}, Replace: true},
		Outcome{Added: changesOf(t, newEd), Removed: changesOf(t, oldEd)}, head+line("router1", newEd)+" old comment\r\n"+tail)
}

// TestApplyMakesAMissingStore: a missing store and its folder are made as
// accept-new makes them, whatever the policy.
func TestApplyMakesAMissingStore(t *testing.T) {
	ed := sshKey("ssh-ed25519", 1)
	dir := filepath.Join(t.TempDir(), "karvi")
	file := filepath.Join(dir, "known_hosts")
	outcomes, err := Apply(Policy{Mode: Secure, KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{ed}}})
	if err != nil || len(outcomes) != 1 {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	sameOutcome(t, outcomes[0], Outcome{Added: changesOf(t, ed)})
	assertContent(t, file, added("router1", ed))
	for path, mode := range map[string]os.FileMode{dir: 0o700, file: 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
			t.Fatalf("%s: %v %v", path, info.Mode(), err)
		}
	}
}

// TestApplyNoUpdates: nothing to apply touches nothing, a missing store
// included.
func TestApplyNoUpdates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "karvi")
	outcomes, err := Apply(Policy{KnownHostsFile: filepath.Join(dir, "known_hosts")}, nil)
	if err != nil || outcomes != nil {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("folder made: %v", err)
	}
}

// TestApplyRefusesAStoreARunRefuses: the store's checks are accept-new's;
// a store of mode 0644 is refused and nothing is written.
func TestApplyRefusesAStoreARunRefuses(t *testing.T) {
	file := store(t, "")
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	outcomes, err := Apply(Policy{Mode: Insecure, KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{sshKey("ssh-ed25519", 1)}}})
	if codeOf(err) != "host_key_trust_store_permission" || outcomes != nil {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	assertUntouched(t, file, "", inodeOf(t, file))
}

// TestApplyKeepsTheOldFile: the previous store becomes known_hosts.old, a
// hard link to it, over an older .old; where the folder takes no hard
// link, a copy of its bytes.
func TestApplyKeepsTheOldFile(t *testing.T) {
	ed, other := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	before := line("router2", other) + "\n"
	u := Update{Host: "router1", Presented: []Presented{ed}}
	file := store(t, before)
	inode := inodeOf(t, file)
	if err := os.WriteFile(file+".old", []byte("stale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	applyOne(t, file, u)
	assertContent(t, file+".old", before)
	if got := inodeOf(t, file+".old"); got != inode {
		t.Fatalf(".old is inode %d, the previous store %d", got, inode)
	}
	assertFiles(t, filepath.Dir(file), "known_hosts", "known_hosts.old")

	link := linkFile
	t.Cleanup(func() { linkFile = link })
	linkFile = func(oldname, newname string) error {
		return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: syscall.EPERM}
	}
	file = store(t, before)
	inode = inodeOf(t, file)
	applyOne(t, file, u)
	assertContent(t, file, before+added("router1", ed))
	assertContent(t, file+".old", before)
	if info, err := os.Stat(file + ".old"); err != nil || info.Mode().Perm() != 0o600 || info.Sys().(*syscall.Stat_t).Ino == inode {
		t.Fatalf(".old copy: %v %v", info.Mode(), err)
	}
	assertFiles(t, filepath.Dir(file), "known_hosts", "known_hosts.old")
}

// TestApplyAfterALastLineWithoutNewline: a last line that lacks its
// newline gets one before the first added line.
func TestApplyAfterALastLineWithoutNewline(t *testing.T) {
	ed, oldEd, other := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)
	router2 := line("router2", other)
	wrote(t, router2, Update{Host: "router1", Presented: []Presented{ed}},
		Outcome{Added: changesOf(t, ed)}, router2+"\n"+added("router1", ed))
	wrote(t, router2+"\n"+line("router1", oldEd), Update{Host: "router1", Presented: []Presented{ed}, Replace: true},
		Outcome{Added: changesOf(t, ed), Removed: changesOf(t, oldEd)}, router2+"\n"+line("router1", ed))
	wrote(t, line("router1", sshKey("ssh-rsa", 4))+"\n"+router2, Update{Host: "router1", Presented: []Presented{oldEd}, Replace: true},
		Outcome{Added: changesOf(t, oldEd), Removed: changesOf(t, sshKey("ssh-rsa", 4))}, router2+"\n"+added("router1", oldEd))
}

// TestApplyTwoUpdatesShareALine: an update of one call may not change a
// line an earlier update changed or added: a later device whose own lines
// include it, and that would change it again, is refused with
// host_key_line_conflict, its lines as they were, so that each Outcome is
// what the store holds. A later device presenting the key the earlier one
// put there changes nothing and is not refused.
func TestApplyTwoUpdatesShareALine(t *testing.T) {
	oldEd, k1, k2, p256, p256b := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3), sshKey("ecdsa-sha2-nistp256", 4), sshKey("ecdsa-sha2-nistp256", 5)
	apply := func(before string, updates ...Update) ([]Outcome, string) {
		t.Helper()
		file := store(t, before)
		outcomes, err := Apply(Policy{KnownHostsFile: file}, updates)
		if err != nil || len(outcomes) != len(updates) {
			t.Fatalf("Apply: %v %+v", err, outcomes)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return outcomes, string(data)
	}
	conflict := func(got Outcome, text string) {
		t.Helper()
		if codeOf(got.Err) != "host_key_line_conflict" || !strings.Contains(got.Err.Error(), text) || got.Added != nil || got.Removed != nil {
			t.Fatalf("outcome %+v, want host_key_line_conflict %q", got, text)
		}
	}
	aliases := "router1,router1.example.net"
	outcomes, after := apply(line(aliases, oldEd)+"\n",
		Update{Host: "router1", Presented: []Presented{k1}, Replace: true},
		Update{Host: "router1.example.net", Presented: []Presented{k2}, Replace: true})
	sameOutcome(t, outcomes[0], Outcome{Added: changesOf(t, k1), Removed: changesOf(t, oldEd)})
	conflict(outcomes[1], "line 1 was changed for another device in this command")
	if after != line(aliases, k1)+"\n" {
		t.Fatalf("store %q", after)
	}

	outcomes, after = apply(line(aliases, oldEd)+"\n",
		Update{Host: "router1", Presented: []Presented{k1}, Replace: true},
		Update{Host: "router1.example.net", Presented: []Presented{k1}, Replace: true})
	sameOutcome(t, outcomes[1], Outcome{})
	if after != line(aliases, k1)+"\n" {
		t.Fatalf("same key: store %q", after)
	}

	outcomes, after = apply("# x\n"+line(aliases, oldEd)+"\n"+line(aliases, p256)+"\n",
		Update{Host: "router1", Presented: []Presented{k1, p256b}, Replace: true},
		Update{Host: "router1.example.net", Presented: []Presented{k2}, Replace: true})
	conflict(outcomes[1], "lines 2, 3 were changed for another device in this command")
	if after != "# x\n"+line(aliases, k1)+"\n"+line(aliases, p256b)+"\n" {
		t.Fatalf("two lines: store %q", after)
	}

	// A line an earlier update added is changed for it too: it is numbered
	// after the store's last line.
	outcomes, after = apply("# x\n",
		Update{Host: "router1", Presented: []Presented{k1}},
		Update{Host: "ROUTER1", Presented: []Presented{k2}, Replace: true})
	conflict(outcomes[1], "line 2 was changed for another device in this command")
	if after != "# x\n"+added("router1", k1) {
		t.Fatalf("added line: store %q", after)
	}
}

// TestApplyTwoUpdatesOneRefused: one rewrite makes every update in order,
// each on the store as the ones before it left it; a refused one changes
// nothing and the others go ahead.
func TestApplyTwoUpdatesOneRefused(t *testing.T) {
	stored, changed, ed2 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)
	before := line("router1", stored) + "\n"
	file := store(t, before)
	outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{
		{Host: "router1", Presented: []Presented{changed}},
		{Host: "router2", Presented: []Presented{ed2}},
		{Host: "ROUTER2", Presented: []Presented{ed2}},
	})
	if err != nil || len(outcomes) != 3 {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	if codeOf(outcomes[0].Err) != "host_key_changed" || outcomes[0].Added != nil {
		t.Fatalf("router1: %+v", outcomes[0])
	}
	sameOutcome(t, outcomes[1], Outcome{Added: changesOf(t, ed2)})
	sameOutcome(t, outcomes[2], Outcome{})
	assertContent(t, file, before+added("router2", ed2))
	assertContent(t, file+".old", before)
}

// TestApplyNoPresentedKeys: a device that presents no key native reads
// (only types it cannot read, or prohibited ones) is an update with none.
// --enroll then changes nothing. --replace removes every plain line of the
// device, under the shared-line rule.
func TestApplyNoPresentedKeys(t *testing.T) {
	mldsa, ed, other := sshKey("ssh-mldsa-65", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-ed25519", 3)
	before := line("router1", mldsa) + "\n" + line("router2", other) + "\n" + line("router1", ed) + "\n"
	sameOutcome(t, unchanged(t, before, Update{Host: "router1"}), Outcome{})
	wrote(t, before, Update{Host: "router1", Replace: true},
		Outcome{Removed: changesOf(t, mldsa, ed)}, line("router2", other)+"\n")
	sameOutcome(t, unchanged(t, line("router2", other)+"\n", Update{Host: "router1", Replace: true}), Outcome{})
	wrote(t, line("router1,router2", ed)+"\n", Update{Host: "router1", Replace: true}, Outcome{Removed: changesOf(t, ed)}, "")
	refused(t, line("router*", ed)+"\n", Update{Host: "router1", Replace: true}, "host_key_line_pattern", "line 1 holds a pattern")
}

// TestApplyRefusalsThenAWrite: a device refused for a pattern line, a
// revoked key, a prohibited type or a misread name keeps its lines as they
// were when a later update in the same call writes the store.
func TestApplyRefusalsThenAWrite(t *testing.T) {
	ed, newEd, rsa, revokedKey, ed2 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2), sshKey("ssh-rsa", 3), sshKey("ssh-ed25519", 4), sshKey("ssh-ed25519", 5)
	before := line("router1", ed) + "\n" + line("router1,*.example.net", rsa) + "\n" +
		"@revoked " + line("router3", revokedKey) + "\n" + line("router3", ed) + "\n" +
		line("router4", ed) + "\n" + line("core*", ed) + "\n"
	file := store(t, before)
	outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{
		{Host: "router1", Presented: []Presented{newEd}, Replace: true},
		{Host: "router3", Presented: []Presented{revokedKey}, Replace: true},
		{Host: "router4", Presented: []Presented{sshKey("ssh-dss", 6)}, Replace: true},
		{Host: "core*", Replace: true},
		{Host: "router2", Presented: []Presented{ed2}},
	})
	if err != nil || len(outcomes) != 5 {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	for i, code := range []string{"host_key_line_pattern", "host_key_revoked", "host_key_type_prohibited", "host_key_identity_invalid"} {
		if got := outcomes[i]; codeOf(got.Err) != code || got.Added != nil || got.Removed != nil {
			t.Fatalf("update %d: %+v, want %s", i, got, code)
		}
	}
	sameOutcome(t, outcomes[4], Outcome{Added: changesOf(t, ed2)})
	assertContent(t, file, before+added("router2", ed2))
	assertContent(t, file+".old", before)
}

// TestApplyRefusesAMisreadName: a device name a known_hosts host field
// would misread (misreadNames) refuses that device alone, before any of
// its lines is read; the [name]:port form stays valid.
func TestApplyRefusesAMisreadName(t *testing.T) {
	ed, ed2 := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	for _, c := range misreadDevices() {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q port %d replace=%t", c.name, c.port, replace), func(t *testing.T) {
				refused(t, "# store\n", Update{Host: c.name, Port: c.port, Presented: []Presented{ed}, Replace: replace}, "host_key_identity_invalid", "")
			})
		}
	}
	wrote(t, "", Update{Host: "#router1", Port: 2222, Presented: []Presented{ed}}, Outcome{Added: changesOf(t, ed)}, added("[#router1]:2222", ed))
	wrote(t, "", Update{Host: "router1", Port: 2222, Presented: []Presented{ed}}, Outcome{Added: changesOf(t, ed)}, added("[router1]:2222", ed))
	before := line("router1", ed) + "\n"
	file := store(t, before)
	outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{
		{Host: "router1,*", Presented: []Presented{ed2}, Replace: true},
		{Host: "router2", Presented: []Presented{ed2}},
	})
	if err != nil || len(outcomes) != 2 || codeOf(outcomes[0].Err) != "host_key_identity_invalid" {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	sameOutcome(t, outcomes[1], Outcome{Added: changesOf(t, ed2)})
	assertContent(t, file, before+added("router2", ed2))
}

// TestApplyRefusesInvalidPresentedKeys: the device's own text goes into the
// store only as a key type SSH can name (printable, no space or comma, 64
// bytes at most) and a wire encoding of 1 byte to 16 KiB; a prohibited
// type is never added. Any of them stops the device whole.
func TestApplyRefusesInvalidPresentedKeys(t *testing.T) {
	ed, rsa := sshKey("ssh-ed25519", 1), sshKey("ssh-rsa", 2)
	before := line("router1", ed) + "\n"
	for _, c := range []struct {
		name string
		key  Presented
		code string
	}{
		{"space", Presented{Type: "ssh-rsa x", Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"newline", Presented{Type: "ssh-rsa\nrouter2", Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"comma", Presented{Type: "ssh-rsa,ssh-dss", Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"empty type", Presented{Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"long type", Presented{Type: strings.Repeat("a", 65), Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"not ASCII", Presented{Type: "ssh-rsa\u00e9", Wire: rsa.Wire}, "host_key_scan_key_invalid"},
		{"no wire", Presented{Type: "ssh-rsa"}, "host_key_scan_key_invalid"},
		{"long wire", Presented{Type: "ssh-rsa", Wire: make([]byte, 16<<10+1)}, "host_key_scan_key_invalid"},
		{"prohibited", sshKey("ssh-dss", 3), "host_key_type_prohibited"},
	} {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s replace=%t", c.name, replace), func(t *testing.T) {
				refused(t, before, Update{Host: "router1", Presented: []Presented{rsa, c.key}, Replace: replace}, c.code, "")
			})
		}
	}

	edge := Presented{Type: strings.Repeat("a", 64), Wire: make([]byte, 16<<10)}
	wrote(t, before, Update{Host: "router1", Presented: []Presented{edge}}, Outcome{Added: changesOf(t, edge)}, before+added("router1", edge))
}

// TestApplyFailedWriteLeavesTheStore: a write that fails at any step
// returns its coded error, no outcomes, and the store as it was, with no
// temporary file left.
func TestApplyFailedWriteLeavesTheStore(t *testing.T) {
	before := line("router1", sshKey("ssh-ed25519", 1)) + "\n"
	updates := []Update{{Host: "router1", Presented: []Presented{sshKey("ssh-ed25519", 2)}, Replace: true}}
	run := func(file, code string) {
		t.Helper()
		outcomes, err := Apply(Policy{KnownHostsFile: file}, updates)
		if codeOf(err) != code || outcomes != nil {
			t.Fatalf("Apply: %v %+v", err, outcomes)
		}
	}

	if os.Geteuid() != 0 {
		file := store(t, before)
		inode := inodeOf(t, file)
		dir := filepath.Dir(file)
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(dir, 0o700) })
		run(file, "host_key_enrollment_write_failed")
		assertUntouched(t, file, before, inode)
	}

	// .old cannot be replaced (a folder holding a file): keepOld fails.
	file := store(t, before)
	inode := inodeOf(t, file)
	if err := os.MkdirAll(filepath.Join(file+".old", "kept"), 0o700); err != nil {
		t.Fatal(err)
	}
	run(file, "host_key_enrollment_write_failed")
	assertContent(t, file, before)
	if got := inodeOf(t, file); got != inode {
		t.Fatalf("store replaced: inode %d, was %d", got, inode)
	}
	assertFiles(t, filepath.Dir(file), "known_hosts", "known_hosts.old")

	rename, sync := renameFile, syncDir
	t.Cleanup(func() { renameFile, syncDir = rename, sync })
	file = store(t, before)
	inode = inodeOf(t, file)
	renameFile = func(oldpath, newpath string) error {
		if newpath == file {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EIO}
		}
		return os.Rename(oldpath, newpath)
	}
	run(file, "host_key_enrollment_write_failed")
	assertContent(t, file, before)
	if got := inodeOf(t, file); got != inode {
		t.Fatalf("store replaced: inode %d, was %d", got, inode)
	}
	assertFiles(t, filepath.Dir(file), "known_hosts", "known_hosts.old")

	// The folder not synced: the rename may not last, so the previous file
	// is put back.
	renameFile = rename
	syncDir = func(string) error { return syscall.EIO }
	file = store(t, before)
	inode = inodeOf(t, file)
	run(file, "host_key_enrollment_sync_failed")
	assertUntouched(t, file, before, inode)

	// Nor can the previous file be put back: both errors, on one line.
	renameFile = func(oldpath, newpath string) error {
		if strings.HasSuffix(oldpath, ".old") {
			return syscall.EROFS
		}
		return os.Rename(oldpath, newpath)
	}
	file = store(t, before)
	_, err := Apply(Policy{KnownHostsFile: file}, updates)
	if codeOf(err) != "host_key_enrollment_sync_failed" || !strings.HasSuffix(err.Error(), ": "+syscall.EIO.Error()+"; "+syscall.EROFS.Error()) || !errors.Is(err, syscall.EIO) || !errors.Is(err, syscall.EROFS) {
		t.Fatalf("a failed undo: %q", err)
	}
}

// TestApplyOpensAgainAfterARename: Apply that waits on the lock while
// another writer renames a new store over the path takes up the new
// store, not the file it opened first.
func TestApplyOpensAgainAfterARename(t *testing.T) {
	ed, other := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	file := store(t, "# first\n")
	holder, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	type result struct {
		outcomes []Outcome
		err      error
	}
	done := make(chan result, 1)
	go func() {
		outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{ed}}})
		done <- result{outcomes, err}
	}()
	waitBlocked(t, inodeOf(t, file), func() bool { return len(done) > 0 })
	second := line("router2", other) + "\n"
	next := file + ".next"
	if err := os.WriteFile(next, []byte(second), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, file); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if r := <-done; r.err != nil || len(r.outcomes) != 1 || r.outcomes[0].Err != nil {
		t.Fatalf("Apply: %+v", r)
	}
	assertContent(t, file, second+added("router1", ed))
	assertContent(t, file+".old", second)
}

// TestEnrollWaitsThroughApply: an Enroll blocked on the lock while Apply
// renames its new store into place stores its key in the new store, not in
// the file Apply replaced.
func TestEnrollWaitsThroughApply(t *testing.T) {
	ed, other := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	file := store(t, "# first\n")
	inode := inodeOf(t, file)
	enrolled := make(chan error, 1)
	rename := renameFile
	t.Cleanup(func() { renameFile = rename })
	renameFile = func(oldpath, newpath string) error {
		if newpath == file {
			go func() {
				_, err := Enroll(Policy{KnownHostsFile: file}, "router2", 22, []keyRecord{{Type: other.Type, Blob: blobOf(other)}})
				enrolled <- err
			}()
			waitBlocked(t, inode, func() bool { return len(enrolled) > 0 })
		}
		return os.Rename(oldpath, newpath)
	}
	applyOne(t, file, Update{Host: "router1", Presented: []Presented{ed}})
	if err := <-enrolled; err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	assertContent(t, file, "# first\n"+added("router1", ed)+line("router2", other)+" karvi-auto-enrolled\n")
	assertContent(t, file+".old", "# first\n")
}

// TestApplyOpensTheStoreForWriting: Apply holds the store open for reading
// and writing while it rewrites it: on NFS, Linux emulates flock with
// fcntl locks, which need a file open for writing.
func TestApplyOpensTheStoreForWriting(t *testing.T) {
	file := store(t, "")
	var flags []string
	rename := renameFile
	t.Cleanup(func() { renameFile = rename })
	renameFile = func(oldpath, newpath string) error {
		if newpath == file {
			flags = openFlags(t, file)
		}
		return os.Rename(oldpath, newpath)
	}
	applyOne(t, file, Update{Host: "router1", Presented: []Presented{sshKey("ssh-ed25519", 1)}})
	if len(flags) != 1 || flags[0] != "2" {
		t.Fatalf("store open with access modes %q, want one 2 (O_RDWR)", flags)
	}
}

// openFlags are the access modes (0 read, 1 write, 2 both) of this
// process's open files whose path is file, from /proc/self/fdinfo.
func openFlags(t *testing.T, file string) []string {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("no /proc/self/fd: %v", err)
	}
	var out []string
	for _, entry := range entries {
		if target, err := os.Readlink("/proc/self/fd/" + entry.Name()); err != nil || target != file {
			continue
		}
		info, err := os.ReadFile("/proc/self/fdinfo/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range strings.Split(string(info), "\n") {
			if octal, ok := strings.CutPrefix(row, "flags:"); ok {
				octal = strings.TrimSpace(octal)
				out = append(out, octal[len(octal)-1:])
			}
		}
	}
	return out
}

// TestEnrollWaitsThroughAnUndo: Apply holds the new store's lock from
// before its rename until after the folder sync and any undo. An Enroll
// that opens the new store in that window waits, and after the undo
// stores its key in the store put back, not in the file taken away.
func TestEnrollWaitsThroughAnUndo(t *testing.T) {
	ed, other := sshKey("ssh-ed25519", 1), sshKey("ssh-ed25519", 2)
	file := store(t, "# first\n")
	enrolled := make(chan error, 1)
	sync := syncDir
	t.Cleanup(func() { syncDir = sync })
	syncDir = func(string) error {
		go func() {
			_, err := Enroll(Policy{KnownHostsFile: file}, "router2", 22, []keyRecord{{Type: other.Type, Blob: blobOf(other)}})
			enrolled <- err
		}()
		waitBlocked(t, inodeOf(t, file), func() bool { return len(enrolled) > 0 })
		return syscall.EIO
	}
	outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{ed}}})
	if codeOf(err) != "host_key_enrollment_sync_failed" || outcomes != nil {
		t.Fatalf("Apply: %v %+v", err, outcomes)
	}
	if err := <-enrolled; err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	assertContent(t, file, "# first\n"+line("router2", other)+" karvi-auto-enrolled\n")
	assertFiles(t, filepath.Dir(file), "known_hosts")
}

// TestApplyReadsAgainAfterAnUnlockedWrite: OpenSSH appends to the store
// without karvi's lock. A store that moved (its size or its modification
// time) between Apply's read and its rename is read again and the updates
// made again, so the appended line stays; after three more tries, Apply
// gives up with host_key_enrollment_write_failed and writes nothing.
func TestApplyReadsAgainAfterAnUnlockedWrite(t *testing.T) {
	ed, router9 := sshKey("ssh-ed25519", 1), line("router9", sshKey("ssh-ed25519", 9))+"\n"
	before := line("router2", sshKey("ssh-ed25519", 2)) + "\n"
	link := linkFile
	t.Cleanup(func() { linkFile = link })
	// moves makes the store move before the first n links of .old: an
	// unlocked append, with its modification time put back when keepTime
	// (the size alone moved), or with no append a new modification time
	// alone.
	moves := func(file string, n int, appended, keepTime bool) *int {
		calls := 0
		linkFile = func(oldname, newname string) error {
			calls++
			info, err := os.Stat(file)
			if err != nil {
				t.Fatal(err)
			}
			when := info.ModTime().Add(time.Hour)
			if calls <= n && appended {
				f, err := os.OpenFile(file, os.O_WRONLY|os.O_APPEND, 0)
				if err != nil {
					t.Fatal(err)
				}
				f.WriteString(router9)
				f.Close()
				when = info.ModTime()
			}
			if calls <= n && (!appended || keepTime) {
				if err := os.Chtimes(file, when, when); err != nil {
					t.Fatal(err)
				}
			}
			return os.Link(oldname, newname)
		}
		return &calls
	}

	for _, keepTime := range []bool{false, true} {
		file := store(t, before)
		calls := moves(file, 1, true, keepTime)
		sameOutcome(t, applyOne(t, file, Update{Host: "router1", Presented: []Presented{ed}}), Outcome{Added: changesOf(t, ed)})
		assertContent(t, file, before+router9+added("router1", ed))
		assertContent(t, file+".old", before+router9)
		if *calls != 2 {
			t.Fatalf("time kept %t: %d tries, want 2", keepTime, *calls)
		}
	}

	file := store(t, before)
	calls := moves(file, 1, false, false)
	applyOne(t, file, Update{Host: "router1", Presented: []Presented{ed}})
	assertContent(t, file, before+added("router1", ed))
	if *calls != 2 {
		t.Fatalf("modification time: %d tries, want 2", *calls)
	}

	file = store(t, before)
	inode := inodeOf(t, file)
	calls = moves(file, 100, true, false)
	outcomes, err := Apply(Policy{KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{ed}}})
	if codeOf(err) != "host_key_enrollment_write_failed" || outcomes != nil || *calls != 4 {
		t.Fatalf("Apply: %v %+v after %d tries", err, outcomes, *calls)
	}
	assertContent(t, file, before+strings.Repeat(router9, 4))
	if got := inodeOf(t, file); got != inode {
		t.Fatalf("store replaced: inode %d, was %d", got, inode)
	}
	assertFiles(t, filepath.Dir(file), "known_hosts", "known_hosts.old")
}
