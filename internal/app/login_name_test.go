package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/records"
)

// suffixDefault makes the default name transform change the name: router1
// becomes router1.example.net.
const suffixDefault = `name-transform.default.operations=[{op="add-suffix", suffix=".example.net"}]`

// realLogin is what a login of router1 at 127.0.0.1, under suffixDefault,
// did: its result, standard output, standard error under --debug, the
// trust store after it, its audit events, and its scoreboard folder.
type realLogin struct {
	result         ActivityResult
	stdout, stderr string
	store          string
	audit          []records.AuditRecord
	boards         string
}

// loginRouter1 logs in to srv as router1 under policy, with stored in the
// trust store first (none when empty) and sets added to the configuration
// (loginCommon). The login runs this host's OpenSSH, the test binary its
// askpass helper (TestMain), and the device's shell ends at "exit". With
// srv nil, OpenSSH is a stand-in that exits 1: the login ends before any
// device, its login.start written. router1 is a direct target given
// --address 127.0.0.1, or, with inventory set, a row at 127.0.0.1 of an
// inventory source, which applies suffixDefault to the row's name as it
// loads. No name is looked up: the address is a literal.
func loginRouter1(t *testing.T, srv *fakedevice.Server, inventory bool, policy, stored string, sets ...string) realLogin {
	t.Helper()
	dir := testsocket.Dir(t)
	ssh, port := "", 0
	if srv == nil {
		ssh = fakeSSH(t, dir, "exit 1\n")
	} else {
		path, err := exec.LookPath("ssh")
		if err != nil {
			t.Skip("no OpenSSH client")
		}
		ssh, port = path, srv.Port()
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(dir, "karvi-askpass")
	if err := os.Symlink(exe, helper); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KARVI_ASKPASS_PATH", helper)
	var roots []string
	address := "127.0.0.1"
	if inventory {
		csv, config := filepath.Join(dir, "inv.csv"), filepath.Join(dir, "karvi.toml")
		if err := os.WriteFile(csv, []byte("name,management_address,platform\nrouter1,127.0.0.1,cisco_ios\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(config, []byte(fmt.Sprintf("[[inventory-source]]\nname = \"lab\"\ntype = \"csv\"\npath = %q\nrequired = true\n", csv)), 0o600); err != nil {
			t.Fatal(err)
		}
		roots, address = []string{config}, ""
	}
	common := loginCommon(t, dir, ssh, roots, append([]string{`ssh.host-key-policy="` + policy + `"`, "ssh.include-user-config=false", suffixDefault}, sets...)...)
	common.Debug = true
	store := filepath.Join(dir, "trust", "known_hosts")
	if stored != "" {
		if err := os.WriteFile(store, []byte(stored), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lookup := func(_ context.Context, _, host string) ([]netip.Addr, error) {
		t.Errorf("the login looked up %q", host)
		return nil, fmt.Errorf("no lookup")
	}
	var stdout, stderr bytes.Buffer
	streams := IO{Stdin: strings.NewReader("exit\n"), Stdout: &stdout, Stderr: &stderr}
	opts := LoginOptions{CommonOptions: common, Targets: []records.TargetInput{{Kind: "target", Value: "router1"}}, Address: address, Port: port, Platform: "cisco_ios", Transport: "system", Lookup: lookup}
	out := realLogin{result: ExecuteLogin(context.Background(), opts, streams), boards: filepath.Join(dir, "scoreboards")}
	out.stdout, out.stderr = stdout.String(), stderr.String()
	content, _ := os.ReadFile(store)
	out.store = string(content)
	data, err := os.ReadFile(filepath.Join(dir, "audit.jsonl"))
	if err != nil {
		t.Fatalf("no audit file: %v; stderr %q", err, out.stderr)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var r records.AuditRecord
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		out.audit = append(out.audit, r)
	}
	return out
}

// linuxDevice is a fake device whose shell sends its exit status at
// "exit", so a login to it ends with OpenSSH's success; username and
// password are what it takes.
func linuxDevice(t *testing.T, username, password string) *fakedevice.Server {
	t.Helper()
	srv, err := fakedevice.Start(fakedevice.Options{Persona: fakedevice.PersonaLinux, Username: username, Password: password})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv
}

// TestLoginKeysTheStoreUnderTheSetsName: under a name transform that
// changes the name, login enrols the device's key under the set's name, as
// a run does, so a key login learned is known to a run. The notice, the
// header, the audit events and the scoreboard name router1 too; the debug
// line shows the name after the transform as a field of its own.
func TestLoginKeysTheStoreUnderTheSetsName(t *testing.T) {
	t.Setenv("NETUSER", "netops")
	t.Setenv("NETPASS", "pw")
	srv := linuxDevice(t, "netops", "pw")
	got := loginRouter1(t, srv, false, "accept-new", "")
	if got.result.ExitCode != 0 {
		t.Fatalf("exit=%d error=%q; stderr %q", got.result.ExitCode, got.result.Error, got.stderr)
	}
	identity := fmt.Sprintf("[router1]:%d ", srv.Port())
	if !strings.HasPrefix(got.store, identity) || strings.Count(got.store, "\n") != 1 {
		t.Errorf("store %q, want one line for %q", got.store, identity)
	}
	if !strings.Contains(got.stderr, "! ssh accepted new host-key router1 (ED25519)") {
		t.Errorf("no new-key notice for router1; stderr %q", got.stderr)
	}
	if !strings.Contains(got.stdout, "! router1 [127.0.0.1]") {
		t.Errorf("no header for router1; stdout %q", got.stdout)
	}
	if want := `login resolved target="router1" transformed_name="router1.example.net" address=127.0.0.1`; !strings.Contains(got.stderr, want) {
		t.Errorf("no %q; stderr %q", want, got.stderr)
	}
	for _, r := range got.audit {
		if r.Device == nil || r.Device.CanonicalName != "router1" {
			t.Errorf("%s names %+v, want router1", r.EventName, r.Device)
		}
	}
	if snap := loginSnapshot(t, got.boards); len(snap.Targets) != 1 || snap.Targets[0].Name != "router1" || snap.Target["name"] != "router1" {
		t.Errorf("scoreboard target %v, targets %+v, want router1", snap.Target, snap.Targets)
	}
}

// TestLoginFindsTheKeyUnderTheSetsName: the reverse. A store that holds the
// device's key under the set's name, as a run enrols it, lets login pass
// under secure, with no host-key notice.
func TestLoginFindsTheKeyUnderTheSetsName(t *testing.T) {
	t.Setenv("NETUSER", "netops")
	t.Setenv("NETPASS", "pw")
	srv := linuxDevice(t, "netops", "pw")
	stored := fmt.Sprintf("[router1]:%d %s\n", srv.Port(), srv.HostKeys()[0])
	got := loginRouter1(t, srv, false, "secure", stored)
	if got.result.ExitCode != 0 || got.result.Error != "" {
		t.Errorf("exit=%d error=%q, want the stored key found; stderr %q", got.result.ExitCode, got.result.Error, got.stderr)
	}
	if strings.Contains(got.stderr, "! ssh ") {
		t.Errorf("a host-key notice; stderr %q", got.stderr)
	}
	if got.store != stored {
		t.Errorf("store %q, want it unchanged", got.store)
	}
}

// TestLoginLooksUpTheCredentialUnderTheSetsName: a credential source that
// matches by name sees the set's name, as a run's lookup does. A .cloginrc
// entry for router1 gives login its user; one only for
// router1.example.net does not, and the walk goes on to NETUSER. login.start
// names the user, so no device is reached.
func TestLoginLooksUpTheCredentialUnderTheSetsName(t *testing.T) {
	t.Setenv("NETUSER", "netops")
	t.Setenv("NETPASS", "pw")
	for _, c := range []struct {
		what, entry, user, backend string
	}{
		{"an entry for router1", "router1", "admin2", "rancid"},
		{"an entry for router1.example.net alone", "router1.example.net", "netops", "builtin-env-fallback"},
	} {
		rc := filepath.Join(t.TempDir(), "cloginrc")
		if err := os.WriteFile(rc, []byte(fmt.Sprintf("add user %[1]s {admin2}\nadd password %[1]s {pw2}\n", c.entry)), 0o600); err != nil {
			t.Fatal(err)
		}
		got := loginRouter1(t, nil, false, "accept-new", "", `credential-backend.rancid.type="cloginrc"`, fmt.Sprintf("credential-backend.rancid.path=%q", rc), `creds.backend-sequence=["rancid"]`)
		if len(got.audit) == 0 {
			t.Fatalf("%s: no audit event; stderr %q", c.what, got.stderr)
		}
		identity := got.audit[0].DeviceIdentity
		if got.audit[0].EventName != "login.start" || identity["device_username"] != c.user || identity["backend"] != c.backend {
			t.Errorf("%s: %s names %v, want user %s from %s", c.what, got.audit[0].EventName, identity, c.user, c.backend)
		}
	}
}

// TestLoginMatchesTheMethodsMapOnTheSetsName: an ssh-algorithms-map rule on
// the name router1 picks its profile at login, as a run's would.
func TestLoginMatchesTheMethodsMapOnTheSetsName(t *testing.T) {
	t.Setenv("NETUSER", "netops")
	t.Setenv("NETPASS", "pw")
	srv := linuxDevice(t, "netops", "pw")
	got := loginRouter1(t, srv, false, "accept-new", "",
		`ssh-algorithms-profile.lab.macs-append=["umac-128@openssh.com"]`,
		`ssh-algorithms-map.0.profile="lab"`, `ssh-algorithms-map.0.name="router1"`)
	if want := `login ssh algorithms target="router1" profile=lab rule=ssh-algorithms-map.0`; !strings.Contains(got.stderr, want) {
		t.Errorf("no %q; stderr %q", want, got.stderr)
	}
}

// TestLoginKeepsAnInventoryRowsTransformedName: an inventory source applies
// the name transform to a row's name as it loads, so the set's name of the
// row router1 is router1.example.net, for a run and login alike. Login keys
// the store, the notice, and its records under it, as it did before.
func TestLoginKeepsAnInventoryRowsTransformedName(t *testing.T) {
	t.Setenv("NETUSER", "netops")
	t.Setenv("NETPASS", "pw")
	srv := linuxDevice(t, "netops", "pw")
	got := loginRouter1(t, srv, true, "accept-new", "")
	if got.result.ExitCode != 0 {
		t.Fatalf("exit=%d error=%q; stderr %q", got.result.ExitCode, got.result.Error, got.stderr)
	}
	identity := fmt.Sprintf("[router1.example.net]:%d ", srv.Port())
	if !strings.HasPrefix(got.store, identity) || strings.Count(got.store, "\n") != 1 {
		t.Errorf("store %q, want one line for %q", got.store, identity)
	}
	if !strings.Contains(got.stderr, "! ssh accepted new host-key router1.example.net (ED25519)") {
		t.Errorf("no new-key notice for router1.example.net; stderr %q", got.stderr)
	}
	for _, r := range got.audit {
		if r.Device == nil || r.Device.CanonicalName != "router1.example.net" {
			t.Errorf("%s names %+v, want router1.example.net", r.EventName, r.Device)
		}
	}
	if snap := loginSnapshot(t, got.boards); len(snap.Targets) != 1 || snap.Targets[0].Name != "router1.example.net" {
		t.Errorf("scoreboard targets %+v, want router1.example.net", snap.Targets)
	}
}
