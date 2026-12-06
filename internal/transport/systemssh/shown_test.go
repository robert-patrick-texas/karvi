package systemssh

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// shownConfig is a configuration read from nothing but the sets: no file
// or variable of the host's reaches it.
func shownConfig(t *testing.T, sets ...string) configload.Snapshot {
	t.Helper()
	cfg, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: append([]string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`}, sets...)})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// TestOfferedIsTheSessionsOffer: ssh methods reads system's offer as a
// session makes it (methods, then offeredAlgorithms): the same lists, a
// list the binary did not answer passed as written; what it implements is
// ssh -Q's answers alone; a failed ssh -G is named.
func TestOfferedIsTheSessionsOffer(t *testing.T) {
	cfg := shownConfig(t, `ssh-algorithms.prohibit=["ecdh-sha2-nistp256"]`)
	lists := sshalgorithms.Apply(cfg.SSHAlgorithms(), map[string]any{"ciphers-append": []any{"aes128-cbc"}})
	for _, defaults := range []bool{true, false} {
		bin := fakeQueryBinary(t, defaults)
		home := t.TempDir()
		f := Factory{Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), Algorithms: lists}
		m, _ := methods(cfg, bin, nil)
		want, wantErr := f.offeredAlgorithms(m)
		implemented, offered, failed, err := Offered(cfg, bin, lists)
		if !reflect.DeepEqual(offered, want) || (err == nil) != (wantErr == nil) {
			t.Fatalf("defaults=%t: offered %v %v, want %v %v", defaults, offered, err, want, wantErr)
		}
		if len(implemented) != 2 || !reflect.DeepEqual(implemented[sshalgorithms.Ciphers], []string{"aes128-ctr", "aes256-ctr", "aes128-cbc", "aes256-gcm@openssh.com"}) {
			t.Fatalf("defaults=%t: implemented %v", defaults, implemented)
		}
		if defaults != (len(failed) == 0) || (!defaults && !strings.Contains(failed[0].Error(), " -G -F none -- example.invalid failed")) {
			t.Fatalf("defaults=%t: failed %v", defaults, failed)
		}
	}
}

// TestVersionIsSSHV: the release is ssh -V's first word, a trailing comma
// dropped; a binary that fails, or names nothing, gives "".
func TestVersionIsSSHV(t *testing.T) {
	cfg := shownConfig(t)
	dir := t.TempDir()
	for name, c := range map[string]struct{ script, want string }{
		"ubuntu":   {`echo "OpenSSH_10.2p1 Ubuntu-2ubuntu3.8, OpenSSL 3.5.5 27 Jan 2026" >&2`, "OpenSSH_10.2p1"},
		"upstream": {`echo "OpenSSH_9.6p1, OpenSSL 3.0.13 30 Jan 2024" >&2`, "OpenSSH_9.6p1"},
		"fails":    {`echo "OpenSSH_10.2p1" >&2; exit 1`, ""},
		"silent":   {`:`, ""},
	} {
		bin := filepath.Join(dir, name)
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n[ \"$*\" = -V ] || exit 9\n"+c.script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if got := Version(cfg, bin); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// TestLoadsKeyAsksSSHKeygen: OpenSSH loads a key when the ssh-keygen
// beside the binary prints its public key under the empty passphrase,
// run in a session of its own (no terminal to ask on), with /dev/null on
// standard input, under the transport's environment; it refuses one when
// ssh-keygen exits non-zero. Without an ssh-keygen there, or one that
// does not end in time, OpenSSH is not asked.
func TestLoadsKeyAsksSSHKeygen(t *testing.T) {
	cfg := shownConfig(t)
	t.Setenv("KARVI_SHOWN_SENTINEL", "set")
	// The test's own standard input a pipe, not go test's /dev/null, so
	// ssh-keygen's /dev/null is LoadsKey's.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = stdin; r.Close(); w.Close() })
	dir := t.TempDir()
	bin := filepath.Join(dir, "ssh")
	keygen := `#!/bin/sh
[ "$1" = -y ] && [ "$2" = -P ] && [ -z "$3" ] && [ "$4" = -f ] && [ $# = 5 ] || exit 9
set -- "$5" $(cat /proc/$$/stat)
[ "$7" = "$2" ] || exit 8      # a session of its own
[ "$8" = 0 ] || exit 7         # no controlling terminal
[ "$(readlink /proc/$$/fd/0)" = /dev/null ] || exit 6
[ -z "${KARVI_SHOWN_SENTINEL:-}" ] || exit 5
case "$1" in
  *good) echo "ssh-ed25519 AAAA" ;;
  *slow) exec sleep 30 ;;
  *) echo "Load key \"$1\": invalid format" >&2; exit 255 ;;
esac
`
	for name, script := range map[string]string{"ssh": "#!/bin/sh\nexit 0\n", "ssh-keygen": keygen} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		path         string
		loads, asked bool
		why          string
	}{
		{"/keys/good", true, true, ""},
		{"/keys/mldsa", false, true, "OpenSSH can't load it"},
		{"/keys/slow", false, false, "ssh-keygen timed out"},
	} {
		loads, asked, why := LoadsKey(cfg, bin, c.path)
		if loads != c.loads || asked != c.asked || why != c.why {
			t.Errorf("%s: %t %t %q, want %t %t %q", c.path, loads, asked, why, c.loads, c.asked, c.why)
		}
	}
	alone := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(alone, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if loads, asked, why := LoadsKey(cfg, alone, "/keys/good"); loads || asked || why != "no ssh-keygen beside ssh" {
		t.Errorf("no ssh-keygen: %t %t %q", loads, asked, why)
	}
}
