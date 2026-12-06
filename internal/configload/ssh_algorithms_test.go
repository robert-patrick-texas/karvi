package configload

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// TestSSHAlgorithmsValidation: each rule of the global lists, the site's
// prohibitions, the profiles, and the map that needs no transport, refused
// at load with its code, key, and message, and the valid forms accepted.
// Whether a transport implements a name is transportselect's check
// (TestSSHAlgorithmNamesChecked), so the load takes a name only OpenSSH
// implements.
func TestSSHAlgorithmsValidation(t *testing.T) {
	load := func(t *testing.T, body string) (Snapshot, error) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "karvi.toml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return Load(Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, ExplicitRoots: []string{path}})
	}
	const profile = "[ssh-algorithms-profile.old]\nciphers-append = [\"aes128-cbc\"]\n"
	const site = `"%s" is prohibited by ssh-algorithms.prohibit`
	for _, tc := range []struct {
		name, body, code, key, message string
	}{
		{name: "3des globally", body: "[ssh-algorithms]\nciphers = [\"aes256-ctr\", \"3des-cbc\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms.ciphers", message: `"3des-cbc" is prohibited`},
		{name: "ssh-dss", body: "[ssh-algorithms]\nhost-key = [\"ssh-dss\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms.host-key"},
		{name: "a certificate host key", body: "[ssh-algorithms]\nhost-key = [\"ssh-ed25519\", \"ssh-ed25519-cert-v01@openssh.com\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms.host-key"},
		{name: "empty list", body: "[ssh-algorithms]\nmacs = []\n", code: "config_ssh_algorithm_list_empty", key: "ssh-algorithms.macs"},
		{name: "duplicate", body: "[ssh-algorithms]\nmacs = [\"hmac-sha1\", \"hmac-sha1\"]\n", code: "config_ssh_algorithm_duplicate", key: "ssh-algorithms.macs"},
		{name: "a name the site prohibits", body: "[ssh-algorithms]\nprohibit = [\"hmac-sha1\"]\nmacs = [\"hmac-sha2-256\", \"hmac-sha1\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms.macs", message: fmt.Sprintf(site, "hmac-sha1")},
		{name: "a profile appends a name the site prohibits", body: "[ssh-algorithms]\nprohibit = [\"aes128-cbc\"]\n" + profile, code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms-profile.old.ciphers-append", message: fmt.Sprintf(site, "aes128-cbc")},
		{name: "a profile replaces with a name the site prohibits", body: "[ssh-algorithms]\nprohibit = [\"ssh-rsa\"]\n[ssh-algorithms-profile.old]\nhost-key = [\"ssh-ed25519\", \"ssh-rsa\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms-profile.old.host-key", message: fmt.Sprintf(site, "ssh-rsa")},
		{name: "a profile's prohibit, unknown", body: "[ssh-algorithms-profile.old]\nprohibit = [\"ssh-rsa\"]\nciphers-append = [\"aes128-cbc\"]\n", code: "config_unknown_key", key: "ssh-algorithms-profile.old.prohibit"},
		{name: "prohibit names one twice", body: "[ssh-algorithms]\nprohibit = [\"ssh-rsa\", \"hmac-sha1\", \"ssh-rsa\"]\n", code: "config_ssh_algorithm_duplicate", key: "ssh-algorithms.prohibit"},
		{name: "append already global", body: "[ssh-algorithms-profile.old]\nciphers-append = [\"aes128-ctr\"]\n", code: "config_ssh_algorithm_duplicate", key: "ssh-algorithms-profile.old.ciphers-append"},
		{name: "profile forbidden", body: "[ssh-algorithms-profile.old]\nciphers-append = [\"3des-cbc\"]\n", code: "config_ssh_algorithm_forbidden", key: "ssh-algorithms-profile.old.ciphers-append"},
		{name: "both forms", body: "[ssh-algorithms-profile.old]\nkex = [\"curve25519-sha256\"]\nkex-append = [\"diffie-hellman-group1-sha1\"]\n", code: "config_ssh_algorithms_profile_list_conflict", key: "ssh-algorithms-profile.old.kex"},
		{name: "profile not a list", body: "[ssh-algorithms-profile.old]\nkex = \"curve25519-sha256\"\n", code: "config_type_error", key: "ssh-algorithms-profile.old.kex"},
		{name: "map without profile", body: profile + "[[ssh-algorithms-map]]\nsite = \"lab\"\n", code: "config_ssh_algorithms_map_profile_missing", key: "ssh-algorithms-map.0.profile"},
		{name: "map unknown profile", body: profile + "[[ssh-algorithms-map]]\nprofile = \"new\"\nsite = \"lab\"\n", code: "config_ssh_algorithms_map_profile_unknown", key: "ssh-algorithms-map.0.profile"},
		{name: "map catch-all", body: profile + "[[ssh-algorithms-map]]\nprofile = \"old\"\nname = \"*\"\n", code: "config_ssh_algorithms_map_catch_all", key: "ssh-algorithms-map.0.name"},
		{name: "map no match key", body: profile + "[[ssh-algorithms-map]]\nprofile = \"old\"\n", code: "config_match_rule_empty", key: "ssh-algorithms-map.0"},
		{name: "map bad cidr", body: profile + "[[ssh-algorithms-map]]\nprofile = \"old\"\naddress-cidr = \"10.0.0.0/33\"\n", code: "config_match_rule_cidr_invalid", key: "ssh-algorithms-map.0"},
		{name: "the global source, now unknown", body: "[ssh-algorithms]\nsource = \"transport\"\n", code: "config_unknown_key", key: "ssh-algorithms.source"},
		{name: "a profile's source, now unknown", body: "[ssh-algorithms-profile.old]\nsource = \"karvi\"\nciphers-append = [\"aes128-cbc\"]\n", code: "config_unknown_key", key: "ssh-algorithms-profile.old.source"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := load(t, tc.body)
			var ce *Error
			if !errors.As(err, &ce) || ce.Code != tc.code || ce.Key != tc.key || (tc.message != "" && ce.Message != tc.message) {
				t.Fatalf("err=%v, want %s at %q %s", err, tc.code, tc.key, tc.message)
			}
		})
	}
	snap, err := load(t, "[ssh-algorithms]\nciphers = [\"aes256-gcm@openssh.com\", \"aes128-ctr\"]\nkex = [\"sntrup761x25519-sha512\", \"curve25519-sha256\"]\nhost-key = [\"ssh-mldsa-87\", \"ssh-ed25519\"]\n"+profile+
		"[ssh-algorithms-profile.ancient]\nkex-append = [\"diffie-hellman-group1-sha1\", \"diffie-hellman-group-exchange-sha1\"]\nciphers = [\"aes128-cbc\"]\nmacs-append = [\"umac-128@openssh.com\"]\n"+
		"[[ssh-algorithms-map]]\nprofile = \"old\"\ndevice-group = \"legacy\"\n[[ssh-algorithms-map]]\nprofile = \"ancient\"\naddress-cidr = \"192.0.2.0/24\"\n")
	if err != nil {
		t.Fatalf("valid configuration refused: %v", err)
	}
	want := sshalgorithms.Ranked()
	want[sshalgorithms.Ciphers] = []string{"aes256-gcm@openssh.com", "aes128-ctr"}
	want[sshalgorithms.Kex] = []string{"sntrup761x25519-sha512", "curve25519-sha256"}
	want[sshalgorithms.HostKey] = []string{"ssh-mldsa-87", "ssh-ed25519"}
	if got := snap.SSHAlgorithms(); !reflect.DeepEqual(got, want) {
		t.Fatalf("global %v", got)
	}
	defaults, err := load(t, "")
	if err != nil || !reflect.DeepEqual(defaults.SSHAlgorithms(), sshalgorithms.Ranked()) || len(defaults.SSHAlgorithmsProhibit()) != 0 {
		t.Fatalf("defaults %v %v %v", defaults.SSHAlgorithms(), defaults.SSHAlgorithmsProhibit(), err)
	}
	// A site may prohibit a name of karvi's own lists, which load as they
	// are, and a name karvi prohibits already.
	if _, err := load(t, "[ssh-algorithms]\nprohibit = [\"ssh-rsa\", \"diffie-hellman-group14-sha1\", \"3des-cbc\"]\n"); err != nil {
		t.Fatalf("prohibit of default names refused: %v", err)
	}
}

// TestSSHAlgorithmsProhibitSet: ssh-algorithms.prohibit is set as any
// other key is: from a file, the environment, and --set alike.
func TestSSHAlgorithmsProhibitSet(t *testing.T) {
	want := []string{"ssh-rsa", "hmac-sha1"}
	path := filepath.Join(t.TempDir(), "karvi.toml")
	if err := os.WriteFile(path, []byte("[ssh-algorithms]\nprohibit = [\"ssh-rsa\", \"hmac-sha1\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, opts := range map[string]Options{
		"file":        {ExplicitRoots: []string{path}, Environment: []string{}},
		"environment": {Environment: []string{`KARVI__SSH_ALGORITHMS__PROHIBIT=["ssh-rsa", "hmac-sha1"]`}},
		"--set":       {Environment: []string{}, Sets: []string{`ssh-algorithms.prohibit=["ssh-rsa", "hmac-sha1"]`}},
	} {
		opts.HomeDir, opts.SkipAuto = t.TempDir(), true
		snap, err := Load(opts)
		if err != nil || !reflect.DeepEqual(snap.SSHAlgorithmsProhibit(), want) {
			t.Errorf("%s: %v %v", name, snap.SSHAlgorithmsProhibit(), err)
		}
	}
}

// TestLoadRunsNoSSH: the load asks no transport about a name, so tab
// completion, karvi-audit, and every other reader of the configuration run
// no ssh. A name only OpenSSH implements loads, and the OpenSSH that
// ssh.transports.system names never runs.
func TestLoadRunsNoSSH(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >>\"$(dirname \"$0\")/calls\"\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := Load(Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: []string{
		fmt.Sprintf("ssh.transports.system=%q", bin), `ssh-algorithms.kex=["sntrup761x25519-sha512"]`,
		`ssh-algorithms.prohibit=["umac-128@openssh.com"]`, `ssh-algorithms-profile.old.macs-append=["umac-128-etm@openssh.com"]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "calls")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ssh ran at load: %v", err)
	}
}

// TestAliasStoredAsItsValue: an alias is stored as the value it stands for,
// from a file, the environment, and --set alike, so config show and the
// digest carry one word for one meaning.
func TestAliasStoredAsItsValue(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	load := func(t *testing.T, body string, env, sets []string) Snapshot {
		t.Helper()
		path := filepath.Join(dir, "karvi.toml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		snap, err := Load(Options{HomeDir: home, SkipAuto: true, Environment: env, Sets: sets, ExplicitRoots: []string{path}})
		if err != nil {
			t.Fatal(err)
		}
		return snap
	}
	for _, tc := range []struct{ key, alias, value, table, variable string }{
		{"dispatch.order", "name", "sorted", "dispatch", "KARVI__DISPATCH__ORDER"},
	} {
		field := tc.key[len(tc.table)+1:]
		want := load(t, fmt.Sprintf("[%s]\n%s = %q\n", tc.table, field, tc.value), nil, nil)
		for name, got := range map[string]Snapshot{
			"file":        load(t, fmt.Sprintf("[%s]\n%s = %q\n", tc.table, field, tc.alias), nil, nil),
			"environment": load(t, "", []string{tc.variable + "=" + tc.alias}, nil),
			"--set":       load(t, "", nil, []string{fmt.Sprintf("%s=%q", tc.key, tc.alias)}),
		} {
			if got.String(tc.key) != tc.value || got.Digest != want.Digest {
				t.Errorf("%s %s=%s: stored %q digest %s, want %q digest %s", name, tc.key, tc.alias, got.String(tc.key), got.Digest, tc.value, want.Digest)
			}
		}
	}
}
