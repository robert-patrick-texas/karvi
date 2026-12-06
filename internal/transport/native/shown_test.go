package native

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// TestOfferedIsTheSessionsOffer: ssh methods reads native's offer from the
// session's own rule (offer): the same lists for the same input, the
// aes128-cbc rule and the libssh alias's included, and its error.
func TestOfferedIsTheSessionsOffer(t *testing.T) {
	// A MAC list of a name no x/crypto has, every MAC native has prohibited.
	noMAC := sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"macs": []any{"made-up-mac@example.com"}})
	for _, c := range []struct {
		lists    sshalgorithms.Lists
		prohibit []string
	}{
		{sshalgorithms.Ranked(), nil},
		{sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"ciphers-append": []any{"aes128-cbc"}}), nil},
		{sshalgorithms.Ranked(), []string{"curve25519-sha256@libssh.org", "ssh-rsa"}},
		{noMAC, Methods().Implemented[sshalgorithms.MACs]},
	} {
		want, _, wantErr := offer(c.lists, c.prohibit)
		got, err := Offered(c.lists, c.prohibit)
		if !reflect.DeepEqual(got, want) || (err == nil) != (wantErr == nil) {
			t.Errorf("%v %v: %v %v, want %v %v", c.lists, c.prohibit, got, err, want, wantErr)
		}
	}
	if _, err := Offered(noMAC, Methods().Implemented[sshalgorithms.MACs]); err == nil {
		t.Error("no MAC left, yet an offer")
	}
}

// TestLibraryNamesXCrypto: the library and the version the build recorded.
func TestLibraryNamesXCrypto(t *testing.T) {
	if got := Library(); !regexp.MustCompile(`^golang\.org/x/crypto v\d+\.\d+\.\d+$`).MatchString(got) {
		t.Fatalf("Library() = %q", got)
	}
}

// TestKeyPassedAsSigners: native takes a key ssh.ParsePrivateKey reads,
// and passes over one it does not (an OpenSSH key of a type no x/crypto
// knows), one under a passphrase, and an absent file, in the words a
// session uses (signers).
func TestKeyPassedAsSigners(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ed, _ := sshkeytest.Ed25519(t, "")
	rsa, _ := sshkeytest.RSA(t)
	locked, _ := sshkeytest.Ed25519(t, "sentinel-passphrase")
	unknown, _ := sshkeytest.OpenSSH(t, "ssh-unknown@example.com", false)
	for path, want := range map[string]string{
		write("ed", ed):              "",
		write("rsa", rsa):            "",
		write("unknown", unknown):    "x/crypto can't read it",
		write("locked", locked):      "protected by a passphrase",
		filepath.Join(dir, "absent"): "absent",
	} {
		if got := KeyPassed(path); got != want {
			t.Errorf("%s: %q, want %q", filepath.Base(path), got, want)
		}
	}
}
