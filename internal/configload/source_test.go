package configload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// TestSourceKeepsTheSitesLocks: a creds.source other than policy is refused
// from every layer below the global file where that file locks what the
// source would replace, or the key itself; a lock on a platform's fallback,
// on a helper the site has off, or on another key refuses none, and the
// global file's own value stands.
func TestSourceKeepsTheSitesLocks(t *testing.T) {
	saved := globalRoots
	t.Cleanup(func() { globalRoots = saved })
	home := t.TempDir()
	global, user := filepath.Join(home, "global.toml"), filepath.Join(home, ".config", "karvi", "config.toml")
	globalRoots = []string{global}
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	site := "\n[credential-backend.site]\ntype = \"cloginrc\"\n[credential-policy.lab]\nbackend-sequence = [\"site\"]\n[[credential-policy-map]]\nname = \"*\"\npolicy = \"lab\"\n[platform.cisco_ios]\nfallback = []\n"
	layers := map[string]struct {
		opts Options
		user string
	}{
		"--credenv":            {opts: Options{FlagValues: map[string]FlagValue{"creds.source": {Value: "env", Option: "--credenv"}}}},
		"--credcsv":            {opts: Options{FlagValues: map[string]FlagValue{"creds.source": {Value: "/srv/once.csv", Option: "--credcsv"}}}},
		"--set[1]":             {opts: Options{Sets: []string{"creds.source=env"}}},
		"KARVI__CREDS__SOURCE": {opts: Options{Environment: []string{"KARVI__CREDS__SOURCE=env"}}},
		user:                   {user: "[creds]\nsource = \"env\"\n"},
	}
	for _, c := range []struct {
		lock    string
		refused bool
		also    string // more of the global file
	}{
		{lock: "creds.source", refused: true},
		{lock: "creds.*", refused: true},
		{lock: "creds.backend-sequence", refused: true},
		{lock: "credential-policy.*", refused: true},
		{lock: "credential-policy.lab.backend-sequence", refused: true},
		{lock: "*.lab.backend-sequence", refused: true},
		{lock: "credential-policy-map.*", refused: true},
		{lock: "credential-backend.*", refused: true},
		{lock: "credential-backend.site.type", refused: true},
		{lock: "creds.helper-enabled", refused: true},
		{lock: "creds.helper-enabled", also: "[creds]\nhelper-enabled = false\n"},
		{lock: "platform.cisco_ios.fallback"},
		{lock: "creds.helper"},
		{lock: "ssh.host-key-policy"},
	} {
		write(global, "[config-lock]\n\""+c.lock+"\" = true\n"+c.also+site)
		for source, layer := range layers {
			write(user, layer.user)
			opts := layer.opts
			opts.HomeDir = home
			if opts.Environment == nil {
				opts.Environment = []string{}
			}
			snap, err := Load(opts)
			if !c.refused {
				if err != nil || snap.String("creds.source") == "policy" {
					t.Errorf("lock %s, %s: %v, source %q", c.lock, source, err, snap.String("creds.source"))
				}
				continue
			}
			want := "write blocked by lock \"" + c.lock + "\" declared at " + global + ":2 for creds.source at " + source
			if errorcodes.Of(err) != "config_lock_violation" || !strings.Contains(err.Error(), want) {
				t.Errorf("lock %s: %v\nwant %s", c.lock, err, want)
			}
		}
	}
	write(user, "")
	write(global, "[config-lock]\n\"credential-policy.*\" = true\n[creds]\nsource = \"env\"\n"+site)
	if snap, err := Load(Options{HomeDir: home, Environment: []string{}}); err != nil || snap.String("creds.source") != "env" {
		t.Errorf("the global file's own: %v", err)
	}
	if _, err := Load(Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"creds.source="}}); errorcodes.Of(err) != "config_type_error" {
		t.Errorf("an empty value: %v", err)
	}
}
