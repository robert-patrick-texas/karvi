package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
)

// userEnv is a check's place (newCheckEnv) where the login probe runs, an
// OpenSSH stand-in at the configured path, and the policy's sequence is a
// .cloginrc in the operator's home that gives router1 the user admin2 and a
// password. Its inventory: router1 (cisco_ios), srv1 (linux) and router2
// (cisco_ios), at 192.0.2.21 to 192.0.2.23, and router3 (cisco_ios), with
// no address. No prompt is ever on.
func userEnv(t *testing.T, sets ...string) checkEnv {
	t.Helper()
	e := newCheckEnv(t, append([]string{`credential-backend.rancid.type="cloginrc"`, `creds.backend-sequence=["rancid"]`, "creds.interactive-prompt=false"}, sets...)...)
	testopenssh.Write(t, e.dir, testopenssh.Options{Methods: sshalgorithms.Methods{
		Implemented: sshalgorithms.Lists{sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519"}, sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"}, sshalgorithms.MACs: {"hmac-sha2-512"}},
		Defaults:    sshalgorithms.Lists{sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519"}, sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"}, sshalgorithms.MACs: {"hmac-sha2-512"}},
	}})
	if err := os.WriteFile(filepath.Join(e.common.Operator.Home, ".cloginrc"), []byte("add user router1 {admin2}\nadd password router1 {pw-S3cret} {en-S3cret}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inv := filepath.Join(e.dir, "users.csv")
	if err := os.WriteFile(inv, []byte("name,management_address,platform\nrouter1,192.0.2.21,cisco_ios\nsrv1,192.0.2.22,linux\nrouter2,192.0.2.23,cisco_ios\nrouter3,,cisco_ios\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.common.Inventory = []string{inv}
	return e
}

// unsetNETUSER leaves NETUSER and NETPASS unset for the test.
func unsetNETUSER(t *testing.T) {
	t.Helper()
	for _, name := range []string{"NETUSER", "NETPASS"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

// TestSSHCheckAsksAsTheRunsUser: each device's login probe asks as the
// user a run logs in as, found by a run's own credential lookup: router1
// as the .cloginrc's admin2, srv1 (linux) as the operator by the keys
// fallback though NETUSER is set, router2 as NETUSER, with no NETPASS and
// no prompt. router3's policy is chosen by the address a run reaches, found
// by DNS. The one-line form names no user. --debug names each user's
// source, and no secret reaches any output.
func TestSSHCheckAsksAsTheRunsUser(t *testing.T) {
	e := userEnv(t, `credential-policy.lab.backend-sequence=[]`, `credential-policy-map.0.policy="lab"`, `credential-policy-map.0.address-cidr="192.0.2.24/32"`, `credential-policy-map.1.policy="default"`, `credential-policy-map.1.name="*"`)
	unsetNETUSER(t)
	t.Setenv("NETUSER", "svc-net")
	f := &fleet{}
	dns := &fakeLookup{answers: map[string]string{"router3": "192.0.2.24"}}
	result, out, errText := e.check(t, f, SSHCheckOptions{CommonOptions: CommonOptions{Debug: true}, Lookup: dns.lookup}, "router1", "srv1", "router2", "router3")
	if result.ExitCode != 0 || out != "router1  new  no stored keys\nsrv1     new  no stored keys\nrouter2  new  no stored keys\nrouter3  new  no stored keys\n4 devices: 4 new\n" {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	if want := map[string]string{"192.0.2.21": "admin2", "192.0.2.22": "jsmith", "192.0.2.23": "svc-net", "192.0.2.24": "svc-net"}; fmt.Sprint(f.login) != fmt.Sprint(want) {
		t.Errorf("asked as %v, want %v", f.login, want)
	}
	for _, want := range []string{
		`ssh check credential target="router1" device_user="admin2" backend="rancid" policy="default"` + "\n",
		`ssh check credential target="srv1" device_user="jsmith" backend="builtin-operator-keys" policy="default"` + "\n",
		`ssh check credential target="router2" device_user="svc-net" backend="builtin-env-fallback" policy="default"` + "\n",
		`ssh check credential target="router3" device_user="svc-net" backend="builtin-env-fallback" policy="lab"` + "\n",
	} {
		if !strings.Contains(errText, want) {
			t.Errorf("no %q in\n%s", want, errText)
		}
	}
	if strings.Contains(out+errText, "S3cret") {
		t.Errorf("a secret shown:\n%s\n%s", out, errText)
	}
}

// TestSSHCheckUserUnknown: a device no source names a user for shows
// unknown and the code, the login methods still read, asked as the
// operator; --keys asks nothing and shows each key skipped. The exit is the
// known user's.
func TestSSHCheckUserUnknown(t *testing.T) {
	e := userEnv(t)
	unsetNETUSER(t)
	f := &fleet{}
	result, out, errText := e.check(t, f, SSHCheckOptions{Keys: true, CommonOptions: CommonOptions{Debug: true}}, "router2")
	for _, want := range []string{
		"\nlogin\n  user     unknown  credential_username_missing\n  methods  publickey\n",
		"\nyour keys\n  ~/.ssh/id_ed25519  skipped  user unknown\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if f.login["192.0.2.23"] != "jsmith" || len(f.keysAsked) != 0 {
		t.Errorf("asked as %v, keys as %v", f.login, f.keysAsked)
	}
	if want := `ssh check credential target="router2" device_user=unknown error="credential_username_missing: no backend answered`; !strings.Contains(errText, want) {
		t.Errorf("no %q in\n%s", want, errText)
	}
	t.Setenv("NETUSER", "svc-net")
	known, out, _ := e.check(t, &fleet{}, SSHCheckOptions{Keys: true}, "router2")
	if !strings.Contains(out, "\n  user     svc-net\n") || result.ExitCode != known.ExitCode || result.ExitCode != 0 {
		t.Errorf("exit %d, the known user's %d\n%s", result.ExitCode, known.ExitCode, out)
	}
}

// TestSSHCheckCredentialHelperFails: a credential helper that fails, run
// once for the invocation, leaves every device's user unknown with its
// code; the check goes on, each probe asked as the operator, and exits as
// it would with the users known.
func TestSSHCheckCredentialHelperFails(t *testing.T) {
	dir := t.TempDir()
	runs, helper := filepath.Join(dir, "runs"), filepath.Join(dir, "credh")
	if err := os.WriteFile(helper, []byte(fmt.Sprintf("#!/bin/sh\necho x >>%s\nexit 4\n", runs)), 0o700); err != nil {
		t.Fatal(err)
	}
	e := userEnv(t, fmt.Sprintf("creds.helper=%q", helper))
	unsetNETUSER(t)
	t.Setenv("NETUSER", "svc-net")
	f := &fleet{}
	result, out, _ := e.check(t, f, SSHCheckOptions{}, "router1", "srv1")
	if b, _ := os.ReadFile(runs); result.ExitCode != 0 || string(b) != "x\n" || f.login["192.0.2.21"] != "jsmith" || f.login["192.0.2.22"] != "jsmith" {
		t.Fatalf("exit %d, helper ran %q, asked as %v\n%s", result.ExitCode, b, f.login, out)
	}
	result, out, _ = e.check(t, &fleet{}, SSHCheckOptions{}, "router1")
	if result.ExitCode != 0 || !strings.Contains(out, "\n  user     unknown  credential_helper_failed\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
}
