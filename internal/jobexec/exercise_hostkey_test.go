package jobexec

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/platform"
)

// TestExerciseHostKeyAsTheTransportReads: the exercise judges the stored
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
		cfg := hostKeyConfig(t, home, store, ssh, c.policy)
		if f := hostKeyFinding(t, c.name, cfg, exerciseHostKey(cfg, home, home), c.transport, c.device, 0); f.Code != c.code || f.Details["enrolled"] != c.enrolled {
			t.Errorf("%s: %s enrolled=%s: %s", c.name, f.Code, f.Details["enrolled"], f.Message)
		}
	}
}

// hostKeyConfig is a configuration with the trust store at store under
// policy, the OpenSSH at ssh, every folder under home, and more's settings.
func hostKeyConfig(t *testing.T, home, store, ssh, policy string, more ...string) configload.Snapshot {
	t.Helper()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: append([]string{
		"ssh.host-key-policy=" + policy, `ssh.known-hosts-file="` + store + `"`, `ssh.transports.system="` + ssh + `"`,
		`basedir="` + home + `"`, `sharedroot="none"`, `spooldir="` + filepath.Join(home, "spool") + `"`}, more...)})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// hostKeyFinding is the one host-key finding an exercise gives device.
func hostKeyFinding(t *testing.T, label string, cfg configload.Snapshot, hk hostKeyState, transport, device string, port uint16) executionplan.Finding {
	t.Helper()
	target := executionplan.ExecutionTarget{TargetID: "t1", Device: executionplan.DeviceProjection{CanonicalName: device, Port: port, Transport: transport, TransportSelector: transport}}
	tr := exerciseTarget(Request{Config: cfg, Grants: credentialpackage.CredentialPackage{}}, target, hk, askEachOnce(cfg, &[]executionplan.Finding{}), "/bin/true", nil, nil)
	found := slices.DeleteFunc(tr.Findings, func(f executionplan.Finding) bool { return f.Stage != "host_key" })
	if len(found) != 1 {
		t.Fatalf("%s: %d host-key findings: %+v", label, len(found), found)
	}
	return found[0]
}

// TestExerciseRefusesTheNamesARunRefuses: an exercise gives
// host_key_identity_invalid, in hostkey's words, exactly where a run over
// the same transport, policy and store gives it. option is a name OpenSSH's
// option parser misreads: system refuses it under every policy. line is a
// name a store line misreads: system refuses it under accept-new, and
// native where accept-new would store the device's key. A refusal for the
// store itself (a prohibited type) comes after the name on system and
// before it on native. The run's answer is system's Open, which runs no
// ssh-keyscan for a refused name, and for native hostkey.Verify, which its
// handshake calls (x/crypto puts "ssh: handshake failed: " before the words).
func TestExerciseRefusesTheNamesARunRefuses(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// An OpenSSH, and the ssh-keyscan Open runs to compare a stored key
	// under insecure, that answer nothing and mark that they ran.
	for _, name := range []string{"ssh", "ssh-keyscan"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n: >\"$0.ran\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	ssh, store := filepath.Join(dir, "ssh"), filepath.Join(dir, "known_hosts")
	wire := []byte("\x00\x00\x00\x0bssh-ed25519\x00\x00\x00\x20" + strings.Repeat("k", 32))
	stores := map[string]string{
		"empty":      "",
		"pattern":    "* ssh-ed25519 " + base64.StdEncoding.EncodeToString(wire) + "\n",
		"prohibited": "* sk-ssh-ed25519@openssh.com AAAAGnNrLXNzaC1lZDI1NTE5QG9wZW5zc2guY29tAAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gAAAABHNzaDo=\n",
	}
	for _, policy := range []string{"secure", "accept-new", "insecure"} {
		cfg := hostKeyConfig(t, dir, store, ssh, policy)
		for stored, lines := range stores {
			for _, c := range []struct {
				name         string
				port         uint16
				option, line bool
			}{
				{"rtr1", 22, false, false},
				{"rtr1", 2222, false, false},
				{"2001:db8::1", 22, false, false},
				{"2001:db8::1", 2222, false, false},
				{`"rtr1"`, 22, true, false},
				{"rtr1'", 22, true, false},
				{`rtr\1`, 22, true, true},
				{"rtr1 x", 22, true, true},
				{"router1,*", 22, false, true},
				{"router1,*", 2222, false, true},
				{"rtr?", 22, false, true},
				{"!rtr1", 22, false, true},
				{"#rtr1", 22, false, true},
				{"#rtr1", 2222, false, false},
				{"|rtr1", 22, false, true},
				{"|rtr1", 2222, false, false},
				{"rtr1]", 22, false, true},
				{"[rtr1]:2222", 22, false, true},
				{"[rtr1]:2222", 2222, false, true},
			} {
				for _, transport := range []string{"system", "native"} {
					label := fmt.Sprintf("%s, %s, %s store, %s port %d", transport, policy, stored, c.name, c.port)
					want := "host_key_enrollment"
					switch {
					case transport == "system" && (c.option || c.line && policy == "accept-new"):
						want = "host_key_identity_invalid"
					case policy == "insecure":
					case stored == "prohibited":
						want = "host_key_type_prohibited"
					case stored == "empty" && policy == "secure":
						want = "host_key_not_enrolled"
					case stored == "empty" && c.line:
						want = "host_key_identity_invalid"
					}
					if err := os.WriteFile(store, []byte(lines), 0o600); err != nil {
						t.Fatal(err)
					}
					hk := exerciseHostKey(cfg, dir, dir)
					got := hostKeyFinding(t, label, cfg, hk, transport, c.name, c.port)
					if got.Code != want || (got.Severity == executionplan.SeverityError) != (want != "host_key_enrollment") {
						t.Errorf("%s: exercise gives %s %s, want %s", label, got.Severity, got.Code, want)
					}

					var run error
					if transport == "system" {
						f := systemssh.Factory{Binary: ssh, Config: cfg, Home: dir, BaseDir: dir, ScratchDir: filepath.Join(dir, "scratch")}
						driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: c.port, Username: "jsmith", Metadata: map[string]string{"canonical_name": c.name}})
						if err == nil {
							driver.Close()
						}
						run = err
						scanned := os.Remove(filepath.Join(dir, "ssh-keyscan.ran")) == nil
						if scanned != (policy == "insecure" && stored != "empty" && run == nil) {
							t.Errorf("%s: Open gives %v, ran ssh-keyscan: %t", label, run, scanned)
						}
					} else {
						_, run = hostkey.Verify(native.HostKeyPolicy(hk.policy, nil), c.name, int(c.port), "ssh-ed25519", wire)
					}
					switch {
					case run == nil && (want == "host_key_enrollment" || transport == "system" && want == "host_key_not_enrolled"):
						// The run goes on; OpenSSH refuses a new device itself, after Open.
					case errorcodes.Of(run) != want:
						t.Errorf("%s: a run gives %v, want %s", label, run, want)
					case want == "host_key_identity_invalid" && got.Message != errorcodes.Text(run):
						t.Errorf("%s: exercise says %q, a run %q", label, got.Message, errorcodes.Text(run))
					}
				}
			}
		}
	}
}
