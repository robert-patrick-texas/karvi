package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/audit"
	"github.com/robert-patrick-texas/karvi/internal/auditview"
	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/records"
)

// storeLine is a store line holding key under host.
func storeLine(host string, key ssh.PublicKey) string {
	return host + " " + string(ssh.MarshalAuthorizedKey(key))
}

// addedLine is the line ssh check adds for key under host.
func addedLine(host string, key ssh.PublicKey) string {
	return host + " " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))) + " karvi-ssh-check\n"
}

// fleetDevice is what a fake device answers ssh check's reads.
type fleetDevice struct {
	offerErr error
	hostKeys []string // its KEXINIT host-key list; ssh-ed25519 when empty
	keys     []ssh.PublicKey
	unread   []native.Unread
}

// fleet stands in for ssh check's reads of the devices, by address: each
// offers kex curve25519-sha256, aes256-gcm and hmac-sha2-512.
type fleet struct {
	mu      sync.Mutex
	devices map[string]fleetDevice
	read    []string
	// login is the user each device's login probe asked as, by address;
	// keysAsked the users --keys asked as.
	login     map[string]string
	keysAsked []string
	// onOffer, when set, runs as a device's offer is read.
	onOffer func(ctx context.Context, address string)
	// onScan, when set, runs as a device's host keys are read.
	onScan func(address string)
}

func (f *fleet) probes() sshcheck.Probes {
	device := func(address string) fleetDevice {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.devices[address]
	}
	return sshcheck.Probes{
		ReadOffer: func(ctx context.Context, address string, port int, timeout time.Duration) (sshcheck.Offer, error) {
			f.mu.Lock()
			f.read = append(f.read, address)
			hook := f.onOffer
			f.mu.Unlock()
			if hook != nil {
				hook(ctx, address)
			}
			d := device(address)
			hostKeys := d.hostKeys
			if hostKeys == nil {
				hostKeys = []string{"ssh-ed25519"}
			}
			return sshcheck.Offer{Version: "OpenSSH_10.2p1", Lists: sshalgorithms.Lists{
				sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: hostKeys,
				sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"}, sshalgorithms.MACs: {"hmac-sha2-512"},
			}}, d.offerErr
		},
		ScanHostKeys: func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread) {
			if f.onScan != nil {
				f.onScan(address)
			}
			d := device(address)
			var presented []hostkey.Presented
			for _, k := range d.keys {
				presented = append(presented, hostkey.Presented{Type: k.Type(), Wire: k.Marshal()})
			}
			return presented, d.unread
		},
		LoginOffer: func(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.login == nil {
				f.login = map[string]string{}
			}
			f.login[address] = user
			return systemssh.Login{Methods: []string{"publickey"}}, nil
		},
		KeysTaken: func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.keysAsked = append(f.keysAsked, user)
			return nil
		},
	}
}

// checkEnv is a check's place under a short folder of its own: the base,
// the spool, the store (in a folder of mode 0700), and the audit file,
// sharedroot none, no journald required, an OpenSSH that is not found (the
// system rows say so), and an inventory of router1 to router4 at austin,
// 192.0.2.11 to 192.0.2.14, linux. The operator, jsmith, has a key, so a
// run logs in to each as jsmith.
type checkEnv struct {
	dir, store, audit string
	common            CommonOptions
}

func newCheckEnv(t *testing.T, sets ...string) checkEnv {
	t.Helper()
	dir := testdir.Short(t)
	e := checkEnv{dir: dir, store: filepath.Join(dir, "kh", "known_hosts"), audit: filepath.Join(dir, "audit.jsonl")}
	if err := os.Mkdir(filepath.Dir(e.store), 0o700); err != nil {
		t.Fatal(err)
	}
	inv := filepath.Join(dir, "inv.csv")
	rows := "name,management_address,platform,site\n"
	for i := 1; i <= 4; i++ {
		rows += fmt.Sprintf("router%d,192.0.2.1%d,linux,austin\n", i, i)
	}
	if err := os.WriteFile(inv, []byte(rows), 0o600); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(dir, "home")
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: append([]string{
		fmt.Sprintf("basedir=%q", filepath.Join(dir, "base")), `sharedroot="none"`, fmt.Sprintf("spooldir=%q", filepath.Join(dir, "spool")),
		fmt.Sprintf("ssh.known-hosts-file=%q", e.store), fmt.Sprintf("ssh.transports.system=%q", filepath.Join(dir, "ssh")),
		"audit.journald-required=false", fmt.Sprintf("audit.file=%q", e.audit),
	}, sets...)})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	key, _ := sshkeytest.Ed25519(t, "")
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_ed25519"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	e.common = CommonOptions{Config: cfg, Operator: credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: home}, Inventory: []string{inv}}
	return e
}

// check runs ssh check over targets (a name each, or "site=GLOB").
func (e checkEnv) check(t *testing.T, f *fleet, opts SSHCheckOptions, targets ...string) (ActivityResult, string, string) {
	t.Helper()
	return e.checkCtx(context.Background(), t, f, opts, targets...)
}

func (e checkEnv) checkCtx(ctx context.Context, t *testing.T, f *fleet, opts SSHCheckOptions, targets ...string) (ActivityResult, string, string) {
	t.Helper()
	debug := opts.Debug
	opts.CommonOptions, opts.Probes = e.common, f.probes()
	opts.Debug = debug
	for _, target := range targets {
		if glob, ok := strings.CutPrefix(target, "site="); ok {
			opts.Targets = append(opts.Targets, records.TargetInput{Kind: "site", Value: glob})
			continue
		}
		opts.Targets = append(opts.Targets, records.TargetInput{Kind: "target", Value: target})
	}
	var stdout, stderr bytes.Buffer
	result := ExecuteSSHCheck(ctx, opts, IO{Stdout: &stdout, Stderr: &stderr})
	return result, stdout.String(), stderr.String()
}

func (e checkEnv) writeStore(t *testing.T, lines ...string) {
	t.Helper()
	if err := os.WriteFile(e.store, []byte(strings.Join(lines, "")), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (e checkEnv) readStore(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(e.store)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// auditLines are the audit file's events; none when it is absent.
func (e checkEnv) auditLines(t *testing.T) []records.AuditRecord {
	t.Helper()
	b, err := os.ReadFile(e.audit)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []records.AuditRecord
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if line == "" {
			continue
		}
		var r records.AuditRecord
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// TestSSHCheckAsksOpenSSHOnce: a check of several devices asks this host's
// OpenSSH each question once for the check, its login probe included,
// though every question fails.
func TestSSHCheckAsksOpenSSHOnce(t *testing.T) {
	e := newCheckEnv(t)
	bin := filepath.Join(e.dir, "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >>\"$0.log\"\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	f := &fleet{}
	probes := f.probes()
	probes.LoginOffer = sshcheck.Real().LoginOffer
	opts := SSHCheckOptions{CommonOptions: e.common, Probes: probes, Targets: []records.TargetInput{{Kind: "site", Value: "austin"}}}
	var stdout, stderr bytes.Buffer
	if result := ExecuteSSHCheck(context.Background(), opts, IO{Stdout: &stdout, Stderr: &stderr}); len(f.read) != 4 {
		t.Fatalf("read %q: exit %d %q\n%s", f.read, result.ExitCode, result.Error, stdout.String())
	}
	log, err := os.ReadFile(bin + ".log")
	if err != nil {
		t.Fatal(err)
	}
	if asked := strings.Count(string(log), "\n"); asked != 5 || strings.Count(string(log), "-Q mac\n") != 1 {
		t.Errorf("asked %d times, want each of 5 questions once for the check:\n%s", asked, log)
	}
}

// TestSSHCheckScopeLines: a scope of more than one device prints a line
// each, in the set's order, and the count line; each device is read once;
// the exit is a partial failure's when a line is red. Nothing is written:
// no store, no audit event.
func TestSSHCheckScopeLines(t *testing.T) {
	e := newCheckEnv(t)
	ed1, ed2 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519")
	e.writeStore(t, storeLine("router1", ed1))
	f := &fleet{devices: map[string]fleetDevice{
		"192.0.2.11": {keys: []ssh.PublicKey{ed1}},
		"192.0.2.12": {keys: []ssh.PublicKey{ed2}},
		"192.0.2.13": {offerErr: errors.New("connect: timed out")},
		"192.0.2.14": {keys: []ssh.PublicKey{ed1}},
	}}
	result, out, errText := e.check(t, f, SSHCheckOptions{}, "site=austin", "!router4")
	want := "router1  ok\nrouter2  new     no stored keys; offers ssh-ed25519\nrouter3  failed  connect: timed out\n3 devices: 1 ok, 1 new, 1 failed\n"
	if result.ExitCode != exitcode.ExitPartialFailure || out != want || errText != "" {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, errText, out)
	}
	slices.Sort(f.read)
	if !slices.Equal(f.read, []string{"192.0.2.11", "192.0.2.12", "192.0.2.13"}) {
		t.Fatalf("read %q", f.read)
	}
	if e.readStore(t) != storeLine("router1", ed1) || e.auditLines(t) != nil {
		t.Fatalf("wrote")
	}
	// No line red: exit 0.
	result, out, _ = e.check(t, f, SSHCheckOptions{}, "router1", "router2")
	if result.ExitCode != 0 || !strings.HasSuffix(out, "\n2 devices: 1 ok, 1 new\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
}

// TestSSHCheckRefusedBeforeReading: --keys with more than one device,
// --management-address with more than one device, and an authority for a
// device not in the set are refused before any device is read. (--enroll
// with --replace is the command line's refusal, before anything is read.)
func TestSSHCheckRefusedBeforeReading(t *testing.T) {
	e := newCheckEnv(t)
	f := &fleet{}
	for _, c := range []struct {
		opts    SSHCheckOptions
		targets []string
		exit    int
		text    string
	}{
		{SSHCheckOptions{Keys: true}, []string{"site=austin"}, 4, "ssh_check_keys_one_device: --keys checks one device; 4 match"},
		{SSHCheckOptions{Address: "192.0.2.99"}, []string{"router1", "router2"}, 4, "management_address_scope_error: "},
		{SSHCheckOptions{AddressAuthorities: []string{"router9=client"}}, []string{"router1"}, 4, "address_authority_target_unknown: "},
	} {
		result, out, _ := e.check(t, f, c.opts, c.targets...)
		if result.ExitCode != c.exit || out != "" || !strings.HasPrefix(result.Error, c.text) {
			t.Errorf("%+v: exit %d %q %q", c.opts, result.ExitCode, result.Error, out)
		}
	}
	if len(f.read) != 0 {
		t.Fatalf("read %q", f.read)
	}
}

// TestSSHCheckEnroll: --enroll adds each key a device presents that the
// store lacks and keeps the stored ones, in one rewrite, the previous
// file kept as known_hosts.old; a device whose stored key of a type
// differs keeps its lines and its line says use --replace, red; a device
// that needs no change shows as without the option. One audit event for
// the device whose lines changed.
func TestSSHCheckEnroll(t *testing.T) {
	e := newCheckEnv(t)
	ed1, ed2, p2, p2new, ed3 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "ed25519")
	rsa3 := sshkeytest.HostKey(t, "rsa")
	before := "# the site's own\n" + storeLine("router1", ed1) + storeLine("router2", ed2) + storeLine("router2", p2) + "@revoked " + storeLine("router9", ed3)
	e.writeStore(t, before)
	f := &fleet{devices: map[string]fleetDevice{
		"192.0.2.11": {keys: []ssh.PublicKey{ed1}},
		"192.0.2.12": {hostKeys: []string{"ssh-ed25519", "ecdsa-sha2-nistp256"}, keys: []ssh.PublicKey{ed2, p2new}},
		"192.0.2.13": {hostKeys: []string{"ssh-ed25519", "rsa-sha2-512"}, keys: []ssh.PublicKey{ed3, rsa3}},
	}}
	result, out, errText := e.check(t, f, SSHCheckOptions{Enroll: true}, "router1", "router2", "router3")
	want := "router1  ok\nrouter2  refused   ecdsa-sha2-nistp256 changed: use --replace\nrouter3  enrolled  added ssh-ed25519, ssh-rsa\n3 devices: 1 ok, 1 enrolled, 1 refused\n"
	if result.ExitCode != exitcode.ExitPartialFailure || out != want || errText != "" || result.Error != "" {
		t.Fatalf("exit %d %q %q\n%s", result.ExitCode, errText, result.Error, out)
	}
	after := e.readStore(t)
	if !strings.HasPrefix(after, before) || after[len(before):] != addedLine("router3", ed3)+addedLine("router3", rsa3) {
		t.Fatalf("store:\n%s", after)
	}
	if old, err := os.ReadFile(e.store + ".old"); err != nil || string(old) != before {
		t.Fatalf("known_hosts.old %q %v", old, err)
	}
	events := e.auditLines(t)
	if len(events) != 1 {
		t.Fatalf("%d events", len(events))
	}
	ev := events[0]
	wantDetails := map[string]any{"known_hosts": e.store, "added": []any{
		map[string]any{"type": "ssh-ed25519", "fingerprint": ssh.FingerprintSHA256(ed3)},
		map[string]any{"type": "ssh-rsa", "fingerprint": ssh.FingerprintSHA256(rsa3)},
	}, "removed": []any{}}
	if ev.EventName != "ssh.enroll" || ev.Outcome != "success" || ev.Severity != "info" || ev.Device == nil || *ev.Device != (records.AuditDevice{ID: ev.Device.ID, CanonicalName: "router3", Platform: "linux"}) || ev.Device.ID == "" ||
		fmt.Sprint(ev.Action) != fmt.Sprint(map[string]any{"mode": "ssh", "operation": "enroll"}) || fmt.Sprint(ev.Policy) != fmt.Sprint(map[string]any{"ssh_host_key_policy": "accept-new"}) ||
		fmt.Sprint(ev.Details) != fmt.Sprint(wantDetails) || ev.JobID != "" || ev.LoginID != "" || ev.Operator.Username != "jsmith" {
		t.Fatalf("%+v", ev)
	}
	data, err := os.ReadFile(e.audit)
	if err != nil {
		t.Fatal(err)
	}
	canarytest.SchemaParityLines(t, "../../schema/audit.schema.json", data)
	// karvi-audit shows the event's row: mode ssh, the event, the device.
	entry, _ := json.Marshal(map[string]string{audit.FieldJSON: strings.TrimSpace(string(data))})
	row, ok := auditview.Decode(entry)
	if !ok || row.Mode != "ssh" || row.Event != "enroll" || row.Device != "router3" || row.Outcome != "success" || row.Operator != "jsmith" {
		t.Fatalf("%v %+v", ok, row)
	}
	if line := (auditview.Table{}).Line(row); !strings.Contains(line, " ssh   enroll  success ") || !strings.Contains(line, "router3") {
		t.Fatalf("%q", line)
	}

	// Again: nothing to add, nothing written, no event.
	result, out, _ = e.check(t, f, SSHCheckOptions{Enroll: true}, "router1", "router3")
	if result.ExitCode != 0 || out != "router1  ok\nrouter3  ok\n2 devices: 2 ok\n" || e.readStore(t) != after || len(e.auditLines(t)) != 1 {
		t.Fatalf("again: exit %d\n%s", result.ExitCode, out)
	}
	if old, _ := os.ReadFile(e.store + ".old"); string(old) != before {
		t.Fatalf("rewrote known_hosts.old")
	}
}

// TestSSHCheckReplaceOneDevice: --replace removes the stored lines of the
// device's keys it did not present and adds those it presents. One device
// prints its full report, judged again against the store as written: the
// host keys ok, each transport's host-key row as a run would now meet it,
// the exit 0 where a run would have failed host_key_changed before; then
// the store part. The audit event is a warning: it removed a key.
func TestSSHCheckReplaceOneDevice(t *testing.T) {
	e := newCheckEnv(t)
	ed, p256, other := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "ed25519")
	e.writeStore(t, storeLine("router1", p256), storeLine("router2", other))
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{ed}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{}, "router1")
	if result.ExitCode != 109 || !strings.Contains(out, "\n  native   host_key_changed\n") {
		t.Fatalf("before: exit %d\n%s", result.ExitCode, out)
	}
	result, out, errText := e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode != 0 || errText != "" {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, errText, out)
	}
	wantTail := fmt.Sprintf("\nhost keys\n  ssh-ed25519  %s  ok\nlogin\n  user     jsmith\n  methods  OpenSSH not found\n  keys     not read\nstore\n  added    ssh-ed25519          %s\n  removed  ecdsa-sha2-nistp256  %s\n", ssh.FingerprintSHA256(ed), ssh.FingerprintSHA256(ed), ssh.FingerprintSHA256(p256))
	if !strings.HasPrefix(out, "router1  192.0.2.11:22  OpenSSH_10.2p1\n") || !strings.Contains(out, "\nhost key\n  device   ssh-ed25519\n  native   ssh-ed25519\n") || !strings.HasSuffix(out, wantTail) {
		t.Fatalf("\n%s", out)
	}
	if got := e.readStore(t); got != storeLine("router2", other)+addedLine("router1", ed) {
		t.Fatalf("store:\n%s", got)
	}
	events := e.auditLines(t)
	if len(events) != 1 || events[0].EventName != "ssh.replace" || events[0].Severity != "warning" || fmt.Sprint(events[0].Action["operation"]) != "replace" || len(events[0].Details["removed"].([]any)) != 1 {
		t.Fatalf("%+v", events)
	}
	data, _ := os.ReadFile(e.audit)
	canarytest.SchemaParityLines(t, "../../schema/audit.schema.json", data)
	// Again: no change.
	result, out, _ = e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode != 0 || !strings.HasSuffix(out, "\nstore\n  no change\n") || len(e.auditLines(t)) != 1 {
		t.Fatalf("again: exit %d\n%s", result.ExitCode, out)
	}
}

// TestSSHCheckOptionLeavesLinesUnchanged: a device not read, and a type
// not read for a failure, leave the device's lines as they were and ask
// no change of the store: the store part says why, red; one device exits
// as the first red says (110 for both).
func TestSSHCheckOptionLeavesLinesUnchanged(t *testing.T) {
	e := newCheckEnv(t)
	ed := sshkeytest.HostKey(t, "ed25519")
	f := &fleet{devices: map[string]fleetDevice{
		"192.0.2.11": {offerErr: errors.New("connect: connection refused")},
		"192.0.2.12": {hostKeys: []string{"ssh-ed25519", "rsa-sha2-512"}, keys: []ssh.PublicKey{ed}, unread: []native.Unread{{Type: "ssh-rsa", Why: "handshake failed"}}},
	}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode != 110 || out != "router1  192.0.2.11:22  failed  connect: connection refused\nstore\n  unchanged  device not read\n" {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	result, out, _ = e.check(t, f, SSHCheckOptions{Enroll: true}, "router2")
	if result.ExitCode != 110 || !strings.HasSuffix(out, "\nstore\n  unchanged  host_key_not_read: ssh-rsa not read\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	if _, err := os.Stat(e.store); !os.IsNotExist(err) || e.auditLines(t) != nil {
		t.Fatalf("store made: %v", err)
	}
}

// TestSSHCheckStoreError: a store Apply cannot write (insecure passes a
// store of mode 0644 that the write refuses) leaves every device as it
// was: each line says failed, the code, store unchanged; the error prints
// once, and the store and its bytes stay.
func TestSSHCheckStoreError(t *testing.T) {
	e := newCheckEnv(t, `ssh.host-key-policy="insecure"`)
	e.writeStore(t, "# kept\n")
	if err := os.Chmod(e.store, 0o644); err != nil {
		t.Fatal(err)
	}
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}, "192.0.2.12": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Enroll: true}, "router1", "router2")
	want := "router1  failed  host_key_trust_store_permission; store unchanged\nrouter2  failed  host_key_trust_store_permission; store unchanged\n2 devices: 2 failed\n"
	if result.ExitCode != exitcode.ExitPartialFailure || out != want || !strings.HasPrefix(result.Error, "host_key_trust_store_permission: ") || strings.Count(result.Error, "\n") != 0 {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, result.Error, out)
	}
	result, out, _ = e.check(t, f, SSHCheckOptions{Enroll: true}, "router1")
	if result.ExitCode != 109 || !strings.HasSuffix(out, "\nstore\n  unchanged  host_key_trust_store_permission\n") || !strings.HasPrefix(result.Error, "host_key_trust_store_permission: ") {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, result.Error, out)
	}
	if e.readStore(t) != "# kept\n" || e.auditLines(t) != nil {
		t.Fatalf("changed")
	}
}

// TestSSHCheckAudit: a required audit sink that cannot open stops the
// check before any device is read, the store not made; a write that fails
// after the change prints its error and sets the exit to its code, and the
// change stays.
func TestSSHCheckAudit(t *testing.T) {
	blocked := testdir.Short(t)
	if err := os.WriteFile(filepath.Join(blocked, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e := newCheckEnv(t, "audit.file-required=true", fmt.Sprintf("audit.file=%q", filepath.Join(blocked, "file", "audit.jsonl")))
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Enroll: true}, "router1")
	if result.ExitCode == 0 || out != "" || !strings.HasPrefix(result.Error, "audit_directory_create_failed: ") || len(f.read) != 0 {
		t.Fatalf("exit %d %q read %q\n%s", result.ExitCode, result.Error, f.read, out)
	}
	if _, err := os.Stat(e.store); !os.IsNotExist(err) {
		t.Fatalf("store made: %v", err)
	}

	full := filepath.Join(testdir.Short(t), "audit.jsonl")
	if err := os.Symlink("/dev/full", full); err != nil {
		t.Fatal(err)
	}
	e = newCheckEnv(t, "audit.file-required=true", fmt.Sprintf("audit.file=%q", full))
	result, out, _ = e.check(t, f, SSHCheckOptions{Enroll: true}, "router1")
	if result.ExitCode != exitcode.ExitOutputFailure || !strings.HasPrefix(result.Error, "audit_write_failed: ") || !strings.HasSuffix(out, "\nstore\n  added  ssh-ed25519  "+ssh.FingerprintSHA256(f.devices["192.0.2.11"].keys[0])+"\n") {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, result.Error, out)
	}
	if !strings.HasPrefix(e.readStore(t), "router1 ssh-ed25519 ") {
		t.Fatalf("store %q", e.readStore(t))
	}
}

// TestSSHCheckEnrollMakesTheStore: under secure a missing store and its
// folder are made, as accept-new makes them, when --enroll writes.
func TestSSHCheckEnrollMakesTheStore(t *testing.T) {
	missing := filepath.Join(testdir.Short(t), "new", "known_hosts")
	e := newCheckEnv(t, `ssh.host-key-policy="secure"`, fmt.Sprintf("ssh.known-hosts-file=%q", missing))
	e.store = missing
	ed := sshkeytest.HostKey(t, "ed25519")
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{ed}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Enroll: true}, "router1")
	if result.ExitCode != 0 || !strings.Contains(out, "\n  native   ssh-ed25519\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	info, err := os.Stat(filepath.Dir(missing))
	if err != nil || info.Mode().Perm() != 0o700 || !strings.HasPrefix(e.readStore(t), "router1 ssh-ed25519 ") {
		t.Fatalf("%v %v", info, err)
	}
	if info, err := os.Stat(missing); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", info, err)
	}
}

// TestSSHCheckCancelledWritesNothing: a check cut short while devices are
// read prints no line and writes nothing: no store change, no
// known_hosts.old, no audit event.
func TestSSHCheckCancelledWritesNothing(t *testing.T) {
	e := newCheckEnv(t)
	e.writeStore(t, "# kept\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}, "192.0.2.12": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}}}
	f.onOffer = func(context.Context, string) { cancel() }
	result, out, _ := e.checkCtx(ctx, t, f, SSHCheckOptions{Replace: true}, "router1", "router2")
	if result.ExitCode != exitcode.ExitCancelled || out != "" || !strings.HasPrefix(result.Error, "cancelled: ") {
		t.Fatalf("%+v %q", result, out)
	}
	if _, err := os.Stat(e.store + ".old"); !os.IsNotExist(err) || e.readStore(t) != "# kept\n" || e.auditLines(t) != nil {
		t.Fatalf("wrote: %v", err)
	}
}

// TestSSHCheckWorkers: the devices are read dispatch.parallel-workers at a
// time: two at once (the first two wait for each other), never three.
func TestSSHCheckWorkers(t *testing.T) {
	e := newCheckEnv(t, "dispatch.parallel-workers=2")
	var mu sync.Mutex
	active, most := 0, 0
	both := make(chan struct{})
	f := &fleet{devices: map[string]fleetDevice{}}
	f.onOffer = func(ctx context.Context, address string) {
		mu.Lock()
		active++
		most = max(most, active)
		if active == 2 && most == 2 {
			select {
			case <-both:
			default:
				close(both)
			}
		}
		mu.Unlock()
		select {
		case <-both:
		case <-time.After(30 * time.Second):
			t.Errorf("%s: no second device read beside it", address)
		}
		mu.Lock()
		active--
		mu.Unlock()
	}
	result, out, _ := e.check(t, f, SSHCheckOptions{}, "site=austin")
	if most != 2 || !strings.HasSuffix(out, "\n4 devices: 4 new\n") || result.ExitCode != 0 {
		t.Fatalf("at most %d at once; exit %d\n%s", most, result.ExitCode, out)
	}
}

// TestSSHCheckDebugNamesEachDevice: --debug's lines name the device each
// is about, and the pool's size.
func TestSSHCheckDebugNamesEachDevice(t *testing.T) {
	e := newCheckEnv(t, "dispatch.parallel-workers=3")
	f := &fleet{devices: map[string]fleetDevice{}}
	result, _, errText := e.check(t, f, SSHCheckOptions{CommonOptions: CommonOptions{Debug: true}}, "router1", "router2")
	for _, want := range []string{`ssh check devices=2 workers=3`, `ssh check device target="router1" platform="linux"`, `ssh check target="router2" offer version=`} {
		if result.ExitCode != 0 || !strings.Contains(errText, want) {
			t.Errorf("no %q in\n%s", want, errText)
		}
	}
}

// fakeLookup answers each name it holds with its IPv4 address and any
// other with NXDOMAIN, and records the names asked.
type fakeLookup struct {
	mu      sync.Mutex
	answers map[string]string
	asked   []string
}

func (f *fakeLookup) lookup(_ context.Context, network, host string) ([]netip.Addr, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !slices.Contains(f.asked, host) {
		f.asked = append(f.asked, host)
	}
	addr, ok := f.answers[host]
	if !ok {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	if network != "ip4" {
		return nil, nil
	}
	return []netip.Addr{netip.MustParseAddr(addr)}, nil
}

// TestSSHCheckAddressAuthority: each device is resolved as a run's draft
// resolves it. A name with no inventory address is looked up by the client
// (the default), or, for a daemon-authority device, in this process as run
// --no-daemon prepares it; an inventory literal stays the address under
// either. The device is read at the address found and named by its own
// name. Daemon authority without name.allow-daemon-resolution, and a name
// that does not resolve, refuse the whole check with the draft's code
// before any device is read.
func TestSSHCheckAddressAuthority(t *testing.T) {
	e := newCheckEnv(t, "name.allow-daemon-resolution=true")
	dns := &fakeLookup{answers: map[string]string{"router8": "192.0.2.81", "router9": "192.0.2.91"}}
	f := &fleet{devices: map[string]fleetDevice{}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Lookup: dns.lookup, AddressAuthorities: []string{"router9=daemon", "router1=daemon"}}, "router8", "router9", "router1")
	if result.ExitCode != 0 || out != "router8  new  no stored keys\nrouter9  new  no stored keys\nrouter1  new  no stored keys\n3 devices: 3 new\n" {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, result.Error, out)
	}
	slices.Sort(f.read)
	slices.Sort(dns.asked)
	if !slices.Equal(f.read, []string{"192.0.2.11", "192.0.2.81", "192.0.2.91"}) || !slices.Equal(dns.asked, []string{"router8", "router9"}) {
		t.Fatalf("read %q, looked up %q", f.read, dns.asked)
	}
	for _, c := range []struct {
		sets    []string
		opts    SSHCheckOptions
		targets []string
		code    string
		exit    int
	}{
		{nil, SSHCheckOptions{AddressAuthorities: []string{"router1=daemon"}}, []string{"router1"}, "daemon_resolution_not_allowed", 0},
		{[]string{"name.allow-daemon-resolution=true"}, SSHCheckOptions{}, []string{"router7", "router1"}, "dns_nxdomain", exitcode.ExitNameResolutionError},
		{[]string{"name.allow-daemon-resolution=true"}, SSHCheckOptions{AddressAuthorities: []string{"router7=daemon"}}, []string{"router1", "router7"}, "dns_nxdomain", exitcode.ExitNameResolutionError},
	} {
		e := newCheckEnv(t, c.sets...)
		f := &fleet{devices: map[string]fleetDevice{}}
		c.opts.Lookup = (&fakeLookup{}).lookup
		result, out, _ := e.check(t, f, c.opts, c.targets...)
		if !strings.HasPrefix(result.Error, c.code+": ") || out != "" || len(f.read) != 0 || result.ExitCode == 0 || (c.exit != 0 && result.ExitCode != c.exit) {
			t.Errorf("%s: exit %d %q read %q\n%s", c.code, result.ExitCode, result.Error, f.read, out)
		}
	}
}

// TestSSHCheckReplacePatternLine: --replace refuses a device when a line
// it would change holds a pattern: the store part names the code and the
// line, red, exit 109, and the first line says refused; the line of more
// than one device is refused, the reason first; a device whose key the
// pattern line holds needs no change; the store is as it was.
func TestSSHCheckReplacePatternLine(t *testing.T) {
	e := newCheckEnv(t)
	old, ed := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519")
	before := "router* " + string(ssh.MarshalAuthorizedKey(old))
	e.writeStore(t, before)
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{ed}}, "192.0.2.12": {keys: []ssh.PublicKey{old}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode != 109 || !strings.HasPrefix(out, "router1  192.0.2.11:22  OpenSSH_10.2p1  refused\n") || !strings.HasSuffix(out, "\nstore\n  unchanged  host_key_line_pattern: line 1 holds a pattern\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	result, out, _ = e.check(t, f, SSHCheckOptions{Replace: true}, "router1", "router2")
	if result.ExitCode != exitcode.ExitPartialFailure || out != "router1  refused  line 1 holds a pattern; ssh-ed25519 changed\nrouter2  ok\n2 devices: 1 ok, 1 refused\n" {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	if e.readStore(t) != before || e.auditLines(t) != nil {
		t.Fatalf("store changed")
	}
}

// TestSSHCheckEnrollRefusesAMisreadName: a device whose name a store line
// would misread (choice 13: here a pattern character) is refused when its
// line would be written: its store part says why, and it exits as an
// inventory fault (5); nothing is written.
func TestSSHCheckEnrollRefusesAMisreadName(t *testing.T) {
	e := newCheckEnv(t)
	inv := filepath.Join(e.dir, "odd.csv")
	if err := os.WriteFile(inv, []byte("name,management_address,platform,site\nrtr?9,192.0.2.19,linux,lab\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.common.Inventory = []string{inv}
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.19": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Enroll: true}, "site=lab")
	if result.ExitCode != exitcode.ExitInventoryError || !strings.HasPrefix(out, "rtr?9  192.0.2.19:22  OpenSSH_10.2p1  refused\n") || !strings.HasSuffix(out, "\nstore\n  unchanged  host_key_identity_invalid: device name \"rtr?9\" would be misread by\n             OpenSSH\n") {
		t.Fatalf("exit %d %q\n%s", result.ExitCode, result.Error, out)
	}
	if _, err := os.Stat(e.store); err == nil {
		if b, _ := os.ReadFile(e.store); len(b) != 0 {
			t.Fatalf("store %q", b)
		}
	}
	if e.auditLines(t) != nil {
		t.Fatalf("audited")
	}
}

// TestSSHCheckReadsNoOtherDevicesKey: the store holds rtr1's key, and each
// inventory device presents it. A device named rtr1 with a bracket at an
// end, or with a space a name transform left at each end, reads no stored
// key: its line names it as the inventory does and says new. --enroll
// refuses each (host_key_identity_invalid) and writes nothing.
func TestSSHCheckReadsNoOtherDevicesKey(t *testing.T) {
	e := newCheckEnv(t, `name-transform.dash.operations=[{op="replace-chars", pairs=[{from="-", to=" "}]}]`)
	ed := sshkeytest.HostKey(t, "ed25519")
	e.writeStore(t, storeLine("rtr1", ed))
	inv := filepath.Join(e.dir, "odd.csv")
	rows := "name,management_address,platform,site,name_transform\nrtr1],192.0.2.21,linux,lab,\n[rtr1,192.0.2.22,linux,lab,\n[rtr1],192.0.2.23,linux,lab,\n-rtr1-,192.0.2.24,linux,lab,dash\n"
	if err := os.WriteFile(inv, []byte(rows), 0o600); err != nil {
		t.Fatal(err)
	}
	e.common.Inventory = []string{inv}
	f := &fleet{devices: map[string]fleetDevice{}}
	for _, address := range []string{"192.0.2.21", "192.0.2.22", "192.0.2.23", "192.0.2.24"} {
		f.devices[address] = fleetDevice{keys: []ssh.PublicKey{ed}}
	}
	names := []string{"rtr1] ", "[rtr1 ", "[rtr1]", " rtr1 "} // as listed, padded to one width
	lines := func(verdict string) string {
		var want strings.Builder
		for _, name := range names {
			want.WriteString(name + "  " + verdict + "no stored keys; offers ssh-ed25519\n")
		}
		return want.String()
	}
	if result, out, _ := e.check(t, f, SSHCheckOptions{}, "site=lab"); result.ExitCode != 0 || out != lines("new  ")+"4 devices: 4 new\n" {
		t.Errorf("exit %d\n%s", result.ExitCode, out)
	}
	if result, out, _ := e.check(t, f, SSHCheckOptions{Enroll: true}, "site=lab"); result.ExitCode != exitcode.ExitPartialFailure || out != lines("refused  host_key_identity_invalid; ")+"4 devices: 4 refused\n" {
		t.Errorf("--enroll: exit %d\n%s", result.ExitCode, out)
	}
	if e.readStore(t) != storeLine("rtr1", ed) || e.auditLines(t) != nil {
		t.Fatalf("wrote")
	}
}

// TestSSHCheckAuditFailureSetsItsExit: an audit write that fails after the
// change with any code, not only audit_write_failed, prints its error and
// sets the exit to its code's (here audit_sensitive_property_rejected's,
// 1); the change stays.
func TestSSHCheckAuditFailureSetsItsExit(t *testing.T) {
	saved := writeAuditRecord
	t.Cleanup(func() { writeAuditRecord = saved })
	writeAuditRecord = func(*audit.Sink, records.AuditRecord) error {
		return errorcodes.Errorf("audit_sensitive_property_rejected", "audit schema rejected sensitive property details.x")
	}
	e := newCheckEnv(t)
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}, "192.0.2.12": {keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}}}}
	for _, targets := range [][]string{{"router1"}, {"router1", "router2"}} {
		result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, targets...)
		if result.ExitCode != exitcode.ExitGenericError || !strings.HasPrefix(result.Error, "audit_sensitive_property_rejected: ") || out == "" {
			t.Errorf("%q: exit %d %q\n%s", targets, result.ExitCode, result.Error, out)
		}
	}
	if store := e.readStore(t); strings.Count(store, " karvi-ssh-check\n") != 2 {
		t.Fatalf("store %q", store)
	}
}

// TestSSHCheckNoReadAfterCancel: once the check is cancelled no device
// read starts. Two workers start the first two devices (each offer waits
// for the other); the first host-key read cancels the check, with a third
// device left to hand out; no third device is read.
func TestSSHCheckNoReadAfterCancel(t *testing.T) {
	e := newCheckEnv(t, "dispatch.parallel-workers=2")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	arrived, both := 0, make(chan struct{})
	f := &fleet{devices: map[string]fleetDevice{}}
	f.onOffer = func(_ context.Context, address string) {
		mu.Lock()
		arrived++
		if arrived == 2 {
			close(both)
		}
		mu.Unlock()
		select {
		case <-both:
		case <-time.After(30 * time.Second):
			t.Errorf("%s: no second device read beside it", address)
		}
	}
	f.onScan = func(string) { cancel() }
	result, out, _ := e.checkCtx(ctx, t, f, SSHCheckOptions{}, "site=austin")
	if result.ExitCode != exitcode.ExitCancelled || out != "" || len(f.read) != 2 {
		t.Fatalf("exit %d, read %q", result.ExitCode, f.read)
	}
}

// TestSSHCheckRefusedButNoRowChanged: Reviewer 1's case, never ok in red.
// The site prohibits ssh-rsa; the store holds an RSA key for each device;
// each offers ssh-rsa (the prohibited name: not read) and ssh-ed25519 and
// presents an ed25519 key. native's store narrows its host keys to RSA's
// other names, which the device does not offer. It offers RSA by ssh-rsa,
// so a run fails the negotiation, not on a changed key. Each line is
// incompatible, red, its reason first; one device's first line says
// incompatible; the exits are a partial failure's and a failed
// negotiation's.
func TestSSHCheckRefusedButNoRowChanged(t *testing.T) {
	e := newCheckEnv(t, `ssh-algorithms.prohibit=["ssh-rsa"]`)
	e.writeStore(t, storeLine("router1", sshkeytest.HostKey(t, "rsa")), storeLine("router2", sshkeytest.HostKey(t, "rsa")))
	device := fleetDevice{hostKeys: []string{"ssh-rsa", "ssh-ed25519"}, keys: []ssh.PublicKey{sshkeytest.HostKey(t, "ed25519")}, unread: []native.Unread{{Type: "ssh-rsa", Why: native.UnreadProhibited}}}
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": device, "192.0.2.12": device}}
	result, out, _ := e.check(t, f, SSHCheckOptions{}, "router1", "router2")
	if result.ExitCode != exitcode.ExitPartialFailure || out != "router1  incompatible  host key: ssh_algorithm_negotiation_failed; ssh-ed25519 new; ssh-rsa not read\nrouter2  incompatible  host key: ssh_algorithm_negotiation_failed; ssh-ed25519 new; ssh-rsa not read\n2 devices: 2 incompatible\n" {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	result, out, _ = e.check(t, f, SSHCheckOptions{}, "router1")
	if result.ExitCode != 110 || !strings.HasPrefix(out, "router1  192.0.2.11:22  OpenSSH_10.2p1  incompatible\n") || !strings.Contains(out, "\n  native   ssh_algorithm_negotiation_failed\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
}

// TestSSHCheckPortForEveryDevice: --port is every device's port (M16):
// each is read there and named by it.
func TestSSHCheckPortForEveryDevice(t *testing.T) {
	e := newCheckEnv(t)
	var mu sync.Mutex
	var ports []int
	f := &fleet{devices: map[string]fleetDevice{}}
	probes := f.probes()
	readOffer := probes.ReadOffer
	opts := SSHCheckOptions{Port: 2200}
	opts.CommonOptions, opts.Targets = e.common, []records.TargetInput{{Kind: "target", Value: "router1"}, {Kind: "target", Value: "router2"}}
	opts.Probes = probes
	opts.Probes.ReadOffer = func(ctx context.Context, address string, port int, timeout time.Duration) (sshcheck.Offer, error) {
		mu.Lock()
		ports = append(ports, port)
		mu.Unlock()
		return readOffer(ctx, address, port, timeout)
	}
	var stdout, stderr bytes.Buffer
	result := ExecuteSSHCheck(context.Background(), opts, IO{Stdout: &stdout, Stderr: &stderr})
	if result.ExitCode != 0 || !slices.Equal(ports, []int{2200, 2200}) || stdout.String() != "[router1]:2200  new  no stored keys\n[router2]:2200  new  no stored keys\n2 devices: 2 new\n" {
		t.Fatalf("exit %d ports %v\n%s", result.ExitCode, ports, stdout.String())
	}
}

// TestSSHCheckReplaceNoKeyRead: a device that offers no host key (an
// empty host-key list) asks no change: its lines stay, and its store part
// says so (Reviewer 1, finding 2).
func TestSSHCheckReplaceNoKeyRead(t *testing.T) {
	e := newCheckEnv(t)
	before := storeLine("router1", sshkeytest.HostKey(t, "ed25519"))
	e.writeStore(t, before)
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {hostKeys: []string{}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode == 0 || !strings.HasSuffix(out, "\nstore\n  unchanged  offers no host key\n") || e.readStore(t) != before || e.auditLines(t) != nil {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
}

// TestSSHCheckReplaceRemovesUnreadTypes: --replace removes every stored
// line of the device it did not present, a type x/crypto cannot read
// included (choice 6, revised).
func TestSSHCheckReplaceRemovesUnreadTypes(t *testing.T) {
	e := newCheckEnv(t)
	ed := sshkeytest.HostKey(t, "ed25519")
	mldsa := "router1 ssh-mldsa-44 AAAAC3NzaC1tbGRzYS00NA== \n"
	e.writeStore(t, mldsa)
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {hostKeys: []string{"ssh-mldsa-44", "ssh-ed25519"}, keys: []ssh.PublicKey{ed}, unread: []native.Unread{{Type: "ssh-mldsa-44", Why: native.UnreadCantRead}}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1")
	if result.ExitCode != 0 || !strings.Contains(out, "\n  removed  ssh-mldsa-44 ") || strings.Contains(e.readStore(t), "ssh-mldsa-44") {
		t.Fatalf("exit %d\n%s\nstore %q", result.ExitCode, out, e.readStore(t))
	}
}

// TestSSHCheckReplaceEditsInPlace: --replace edits a line that names the
// device beside another name (its long name) in place, as sed s/old/new/
// would: the key's base64 changes, the names, the type and the comment
// stay; the line says replaced, the old key removed and the new added;
// one audit event.
func TestSSHCheckReplaceEditsInPlace(t *testing.T) {
	e := newCheckEnv(t)
	old, ed := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519")
	base64 := func(k ssh.PublicKey) string { return strings.Fields(string(ssh.MarshalAuthorizedKey(k)))[1] }
	e.writeStore(t, "router1,router1.example.net ssh-ed25519 "+base64(old)+" site key\n")
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{ed}}, "192.0.2.12": {keys: []ssh.PublicKey{ed}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1", "router2")
	if result.ExitCode != 0 || !strings.HasPrefix(out, "router1  replaced  added ssh-ed25519; removed ssh-ed25519\n") {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	if got := e.readStore(t); got != "router1,router1.example.net ssh-ed25519 "+base64(ed)+" site key\n"+addedLine("router2", ed) {
		t.Fatalf("store %q", got)
	}
	if events := e.auditLines(t); len(events) != 2 || events[0].Details["removed"] == nil {
		t.Fatalf("%+v", events)
	}
}

// TestSSHCheckReplaceConflictingLine: two devices of one command that
// would change the same store line, router1 and its long name on one
// line: the first is replaced, the line edited in place with its key; the
// later is refused, the reason first; one audit event.
func TestSSHCheckReplaceConflictingLine(t *testing.T) {
	e := newCheckEnv(t)
	inv := filepath.Join(e.dir, "alias.csv")
	if err := os.WriteFile(inv, []byte("name,management_address,platform\nrouter1,192.0.2.11,linux\nrouter1.example.net,192.0.2.21,linux\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.common.Inventory = []string{inv}
	old, ed1, ed2 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519")
	base64 := func(k ssh.PublicKey) string { return strings.Fields(string(ssh.MarshalAuthorizedKey(k)))[1] }
	e.writeStore(t, "router1,router1.example.net ssh-ed25519 "+base64(old)+"\n")
	f := &fleet{devices: map[string]fleetDevice{"192.0.2.11": {keys: []ssh.PublicKey{ed1}}, "192.0.2.21": {keys: []ssh.PublicKey{ed2}}}}
	result, out, _ := e.check(t, f, SSHCheckOptions{Replace: true}, "router1", "router1.example.net")
	want := "router1              replaced  added ssh-ed25519; removed ssh-ed25519\nrouter1.example.net  refused   line 1 was changed for another device in this command; ssh-ed25519 changed\n2 devices: 1 replaced, 1 refused\n"
	if result.ExitCode != exitcode.ExitPartialFailure || out != want {
		t.Fatalf("exit %d\n%s", result.ExitCode, out)
	}
	if got := e.readStore(t); got != "router1,router1.example.net ssh-ed25519 "+base64(ed1)+"\n" {
		t.Fatalf("store %q", got)
	}
	if events := e.auditLines(t); len(events) != 1 || events[0].Device.CanonicalName != "router1" {
		t.Fatalf("%+v", events)
	}
}
