package operatorkeys

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/credfile"
)

// TestJudge: the listed files in order, ~/ the home: an absent file passed
// over; a key at 0600 or 0400 kept, with its fingerprint where the file
// shows it, whatever its type, even one x/crypto does not read; a file that
// breaks a file rule, a DSA key, a key under a passphrase, a hardware-backed
// key, and a file too large for a key skipped with the reason and never the
// contents.
func TestJudge(t *testing.T) {
	home := t.TempDir()
	ssh := filepath.Join(home, ".ssh")
	if err := os.Mkdir(ssh, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(ssh, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	good, goodFP := sshkeytest.Ed25519(t, "")
	readOnly, readOnlyFP := sshkeytest.Ed25519(t, "")
	locked, _ := sshkeytest.Ed25519(t, "lab passphrase")
	write("id_ed25519", good, 0o600)
	write("id_ro", readOnly, 0o400)
	write("id_locked", locked, 0o600)
	write("id_open", good, 0o644)
	write("id_ed25519_sk", sshkeytest.SK(t), 0o600)
	write("id_dsa", sshkeytest.DSA(t)["openssh"], 0o600)
	write("id_junk", []byte("not a key\n"), 0o600)
	write("id_mldsa", sshkeytest.MLDSA(t), 0o600)
	lab, labFP := sshkeytest.OpenSSH(t, "lab-key@example.com", false)
	labLocked, _ := sshkeytest.OpenSSH(t, "lab-key@example.com", true)
	write("id_lab", lab, 0o600)
	write("id_lab_locked", labLocked, 0o600)
	write("id_pkcs8_locked", sshkeytest.DSA(t)["pkcs8-locked"], 0o600)
	write("id_big", append(bytes.Clone(good), make([]byte, maxKeyBytes)...), 0o600)
	if err := os.Symlink(filepath.Join(ssh, "id_ed25519"), filepath.Join(ssh, "id_link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(ssh, "id_dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	rules := credfile.Rules{Home: home, UID: os.Getuid()}
	got := Judge(rules, []string{"~/.ssh/id_missing", "~/.ssh/id_locked", "~/.ssh/id_ed25519", "~/.ssh/id_open", "~/.ssh/id_ro", "~/.ssh/id_ed25519_sk", "~/.ssh/id_dsa", "~/.ssh/id_link", "~/.ssh/id_dir", "~/.ssh/id_junk", "~/.ssh/id_mldsa", "~/.ssh/id_lab", "~/.ssh/id_lab_locked", "~/.ssh/id_pkcs8_locked", "~/.ssh/id_big"})
	wantKeys := []credentials.KeyRef{
		{Path: filepath.Join(ssh, "id_ed25519"), Fingerprint: goodFP},
		{Path: filepath.Join(ssh, "id_ro"), Fingerprint: readOnlyFP},
		{Path: filepath.Join(ssh, "id_junk")},
		{Path: filepath.Join(ssh, "id_mldsa")},
		{Path: filepath.Join(ssh, "id_lab"), Fingerprint: labFP},
	}
	if !reflect.DeepEqual(got.Keys, wantKeys) {
		t.Fatalf("keys: %+v\nwant %+v", got.Keys, wantKeys)
	}
	want := map[string]string{
		"id_locked":       sshkey.ReasonPassphrase,
		"id_open":         "mode 0644, not 0600 or 0400",
		"id_ed25519_sk":   sshkey.ReasonHardware,
		"id_dsa":          sshkey.ReasonDSA,
		"id_link":         "a symbolic link, and security.allow-credential-symlinks is false",
		"id_dir":          "not a regular file",
		"id_lab_locked":   sshkey.ReasonPassphrase,
		"id_pkcs8_locked": sshkey.ReasonPassphrase,
		"id_big":          "over 64 KiB",
	}
	if len(got.Skipped) != len(want) {
		t.Fatalf("skipped: %+v", got.Skipped)
	}
	for _, s := range got.Skipped {
		if want[filepath.Base(s.Path)] != s.Reason {
			t.Errorf("%s: %q, want %q", s.Path, s.Reason, want[filepath.Base(s.Path)])
		}
	}
	if len(got.Examined) != 15 || got.Examined[0] != filepath.Join(ssh, "id_missing")+" (absent)" || got.Examined[2] != filepath.Join(ssh, "id_ed25519") {
		t.Fatalf("examined: %q", got.Examined)
	}
	for _, line := range got.Examined {
		if strings.Contains(line, "PRIVATE") {
			t.Fatalf("contents in %q", line)
		}
	}
	// A symbolic link is followed where the credential file rule allows it.
	rules.AllowSymlink = true
	if got := Judge(rules, []string{"~/.ssh/id_link"}); len(got.Keys) != 1 || got.Keys[0].Path != filepath.Join(ssh, "id_link") || got.Keys[0].Fingerprint != goodFP {
		t.Fatalf("allowed symlink: %+v", got)
	}
	// A file another account owns is not the operator's.
	rules.UID = os.Getuid() + 1
	if got := Judge(rules, []string{"~/.ssh/id_ed25519"}); len(got.Skipped) != 1 || got.Skipped[0].Reason != "not owned by the operator" {
		t.Fatalf("owner: %+v", got)
	}
}
