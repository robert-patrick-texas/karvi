package sshmethods

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
)

// fakeOpenSSH writes the stand-in OpenSSH (testopenssh) of the testdata
// lists into dir, its ssh -Q kex failing when failKex.
func fakeOpenSSH(t *testing.T, dir string, failKex bool) string {
	t.Helper()
	_, system := fixture(t)
	return testopenssh.Write(t, dir, testopenssh.Options{Methods: system, FailKex: failKex})
}

// gatherConfig is a configuration of sets alone, the operator's home and
// keys under the test's folder, and the operator whose keys they are.
func gatherConfig(t *testing.T, system string, sets ...string) (configload.Snapshot, credentials.Operator, string) {
	t.Helper()
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	ed, _ := sshkeytest.Ed25519(t, "")
	locked, _ := sshkeytest.Ed25519(t, "sentinel-passphrase")
	unknown, _ := sshkeytest.OpenSSH(t, "ssh-unknown@example.com", false)
	for name, data := range map[string][]byte{"id_ed25519": ed, "id_" + testopenssh.Refused: unknown, "id_locked": locked} {
		if err := os.WriteFile(filepath.Join(home, ".ssh", name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sets = append([]string{
		fmt.Sprintf("ssh.transports.system=%q", system),
		`ssh.identities=["~/.ssh/id_absent", "~/.ssh/id_ed25519", "~/.ssh/id_` + testopenssh.Refused + `", "~/.ssh/id_locked"]`,
	}, sets...)
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	return cfg, credentials.Operator{Username: "operator", UID: os.Getuid(), Home: home}, home
}

// TestGatherReadsEachTransport: the report holds the global lists and
// ssh-algorithms.prohibit; native's column is native's own (Methods,
// Offered, KeyPassed); system's is the configured OpenSSH's, asked as a
// session asks it (systemssh.Offered, Version, LoadsKey); the keys are
// ssh.identities in order as planning judges them: an absent file left
// out, one under a passphrase skipped with planning's reason.
func TestGatherReadsEachTransport(t *testing.T) {
	bin := fakeOpenSSH(t, t.TempDir(), false)
	cfg, op, home := gatherConfig(t, bin, `ssh-algorithms.prohibit=["umac-128@openssh.com"]`)
	r := Gather(cfg, op)
	if !reflect.DeepEqual(r.Lists, cfg.SSHAlgorithms()) || !reflect.DeepEqual(r.Prohibit, []string{"umac-128@openssh.com"}) || len(r.Transports) != 2 {
		t.Fatalf("%+v", r)
	}
	n, s := r.Transports[0], r.Transports[1]
	if n.Name != "native" || n.Version != native.Library() || n.Problem != "" || !reflect.DeepEqual(n.Implemented, native.Methods().Implemented) {
		t.Fatalf("native %+v", n)
	}
	want, err := native.Offered(r.Lists, r.Prohibit)
	if !reflect.DeepEqual(n.Offered, want) || err != nil {
		t.Fatalf("native offer %v, want %v %v", n.Offered, want, err)
	}
	_, system := fixture(t)
	if s.Name != "system" || s.Version != "OpenSSH_10.2p1" || s.Problem != "" || !reflect.DeepEqual(s.Implemented, system.Implemented) {
		t.Fatalf("system %+v", s)
	}
	_, want, _, err = systemssh.Offered(cfg, bin, r.Lists)
	if !reflect.DeepEqual(s.Offered, want) || err != nil {
		t.Fatalf("system offer %v, want %v %v", s.Offered, want, err)
	}
	ssh := filepath.Join(home, ".ssh")
	if want := []Key{
		{Shown: "~/.ssh/id_ed25519", Path: filepath.Join(ssh, "id_ed25519")},
		{Shown: "~/.ssh/id_" + testopenssh.Refused, Path: filepath.Join(ssh, "id_"+testopenssh.Refused)},
		{Shown: "~/.ssh/id_locked", Path: filepath.Join(ssh, "id_locked"), Skipped: "protected by a passphrase"},
	}; !reflect.DeepEqual(r.Keys, want) {
		t.Fatalf("keys %+v", r.Keys)
	}
	if len(n.Keys) != 2 || len(s.Keys) != 2 {
		t.Fatalf("a key skipped at planning was asked about: %v %v", n.Keys, s.Keys)
	}
	for _, c := range []struct {
		key            string
		native, system [2]string
	}{
		{"id_ed25519", [2]string{"yes", ""}, [2]string{"yes", ""}},
		{"id_" + testopenssh.Refused, [2]string{"no", "x/crypto can't read it"}, [2]string{"no", "OpenSSH can't load it"}},
	} {
		path := filepath.Join(ssh, c.key)
		if a := n.Keys[path]; string(a.Answer) != c.native[0] || a.Why != c.native[1] {
			t.Errorf("native %s: %+v", c.key, a)
		}
		if a := s.Keys[path]; string(a.Answer) != c.system[0] || a.Why != c.system[1] {
			t.Errorf("system %s: %+v", c.key, a)
		}
	}
}

// TestGatherWithoutOpenSSH: an OpenSSH that cannot be found is a column
// with no offer and no key asked about, its line saying so; one whose
// query fails names the query.
func TestGatherWithoutOpenSSH(t *testing.T) {
	cfg, op, _ := gatherConfig(t, filepath.Join(t.TempDir(), "ssh"))
	s := Gather(cfg, op).Transports[1]
	if s.Problem != "not found" || s.Version != "" || s.Offered != nil || s.Keys != nil || len(s.Implemented) != 0 {
		t.Fatalf("missing: %+v", s)
	}
	cfg, op, _ = gatherConfig(t, t.TempDir())
	if s := Gather(cfg, op).Transports[1]; s.Problem != "not a regular file" || s.Offered != nil {
		t.Fatalf("a folder: %+v", s)
	}
	dir := t.TempDir()
	plain := filepath.Join(dir, "ssh")
	if err := os.WriteFile(plain, []byte("#!/bin/sh\nexit 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, op, _ = gatherConfig(t, plain)
	if s := Gather(cfg, op).Transports[1]; s.Problem != "not executable" {
		t.Fatalf("not executable: %+v", s)
	}
	// One that answers nothing at all says nothing of its version.
	if err := os.Chmod(plain, 0o700); err != nil {
		t.Fatal(err)
	}
	if s := Gather(cfg, op).Transports[1]; s.Version != "version unknown" || s.Problem != "" {
		t.Fatalf("silent: %+v", s)
	}
	bin := fakeOpenSSH(t, t.TempDir(), true)
	cfg, op, _ = gatherConfig(t, bin)
	s = Gather(cfg, op).Transports[1]
	if s.Problem != bin+" -Q kex failed" || s.Version != "OpenSSH_10.2p1" || len(s.Offered[sshalgorithms.Kex]) == 0 {
		t.Fatalf("failed query: %+v", s)
	}
	if _, ok := s.Implemented[sshalgorithms.Kex]; ok {
		t.Fatalf("kex implemented %v", s.Implemented[sshalgorithms.Kex])
	}
}

// TestGatherOfferFails: a transport whose offer leaves a list empty offers
// nothing, and its line says which list, in the offer's first words; the
// other transport offers as ever. The MAC list names one the stand-in has
// and native lacks, and the site prohibits every MAC native has.
func TestGatherOfferFails(t *testing.T) {
	_, system := fixture(t)
	nativeMACs := native.Methods().Implemented[sshalgorithms.MACs]
	mac := ""
	for _, name := range system.Implemented[sshalgorithms.MACs] {
		if !slices.Contains(nativeMACs, name) && !sshalgorithms.Prohibited(sshalgorithms.MACs, name) {
			mac = name
			break
		}
	}
	if mac == "" {
		t.Skip("native has every MAC the stand-in has")
	}
	quoted := make([]string, len(nativeMACs))
	for i, name := range nativeMACs {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	bin := fakeOpenSSH(t, t.TempDir(), false)
	cfg, op, _ := gatherConfig(t, bin, fmt.Sprintf("ssh-algorithms.macs=[%q]", mac), "ssh-algorithms.prohibit=["+strings.Join(quoted, ", ")+"]")
	r := Gather(cfg, op)
	if n := r.Transports[0]; n.Problem != "has no MAC algorithm left to offer" || n.Offered != nil {
		t.Fatalf("native %+v", n)
	}
	if s := r.Transports[1]; s.Problem != "" || len(s.Offered[sshalgorithms.MACs]) == 0 || s.Offered[sshalgorithms.MACs][0] != mac {
		t.Fatalf("system %+v", s)
	}
}
