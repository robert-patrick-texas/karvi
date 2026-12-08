package jobexec

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
)

// TestExerciseHostKeyAsTheTransportReads: the dry run judges the stored
// keys by the rule the transport's session follows. Under secure, a device
// whose stored key OpenSSH cannot read (ML-DSA) is not enrolled for system
// and is for native. A store of a type karvi prohibits (a security key) is
// host_key_type_prohibited on both, as the run would fail. A device named
// router1] reads none of router1's keys.
func TestExerciseHostKeyAsTheTransportReads(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	dir := filepath.Join(t.TempDir(), "trust")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(dir, "known_hosts")
	mldsa := "router1 ssh-mldsa-65 AAAADHNzaC1tbGRzYS02NQAAAAQBAgME\n"
	ed := "router1 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n"
	sk := "router1 sk-ssh-ed25519@openssh.com AAAAGnNrLXNzaC1lZDI1NTE5QG9wZW5zc2guY29tAAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gAAAABHNzaDo=\n"
	for _, c := range []struct {
		name, content, policy, transport string
		code, enrolled                   string
		device                           string
	}{
		{"ML-DSA, secure, system", mldsa, "secure", "system", "host_key_not_enrolled", "false", "router1"},
		{"ML-DSA, secure, native", mldsa, "secure", "native", "host_key_enrollment", "true", "router1"},
		{"ML-DSA, accept-new, system", mldsa, "accept-new", "system", "host_key_enrollment", "false", "router1"},
		{"a security key, system", sk, "accept-new", "system", "host_key_type_prohibited", "false", "router1"},
		{"a security key, native", sk, "secure", "native", "host_key_type_prohibited", "false", "router1"},
		{"router1], secure, native", ed, "secure", "native", "host_key_not_enrolled", "false", "router1]"},
	} {
		if err := os.WriteFile(store, []byte(c.content), 0o600); err != nil {
			t.Fatal(err)
		}
		home := t.TempDir()
		cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{
			"ssh.host-key-policy=" + c.policy, `ssh.known-hosts-file="` + store + `"`, `ssh.transports.system="` + ssh + `"`,
			`basedir="` + home + `"`, `sharedroot="none"`, `spooldir="` + filepath.Join(home, "spool") + `"`}})
		if err != nil {
			t.Fatal(err)
		}
		target := executionplan.ExecutionTarget{TargetID: "t1", Device: executionplan.DeviceProjection{CanonicalName: c.device, Transport: c.transport, TransportSelector: c.transport}}
		tr := exerciseTarget(Request{Config: cfg, Grants: credentialpackage.CredentialPackage{}}, target, exerciseHostKey(cfg, home, home), "/bin/true", nil, nil)
		found := false
		for _, f := range tr.Findings {
			if f.Stage == "host_key" {
				found = true
				if f.Code != c.code || f.Details["enrolled"] != c.enrolled {
					t.Errorf("%s: %s enrolled=%s: %s", c.name, f.Code, f.Details["enrolled"], f.Message)
				}
			}
		}
		if !found {
			t.Errorf("%s: no host-key finding in %+v", c.name, tr.Findings)
		}
	}
}
