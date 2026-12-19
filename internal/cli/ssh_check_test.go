package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
)

// TestSSHCheckParses: ssh check takes devices, as run's DEVICE and target
// inputs, and the options that choose the devices and the store; ss ch and
// ssh c reach it; its help is the ssh word's. No device, an option that is
// not its own, and a bad --address-authority are refused.
func TestSSHCheckParses(t *testing.T) {
	for _, args := range [][]string{{"ssh", "check", "router1"}, {"ss", "ch", "router1", "--keys"}, {"ssh", "c", "--port", "2222", "router1"}, {"ssh", "check", "--", "router1"}} {
		inv := mustParse(t, args...)
		if inv.Path != "ssh check" || inv.Help || len(inv.Targets) != 1 || inv.Targets[0].Kind != "target" || inv.Targets[0].Value != "router1" {
			t.Errorf("%q: %+v", args, inv)
		}
	}
	if inv := mustParse(t, "ssh", "check", "router1", "--keys", "--management-address", "192.0.2.10", "--platform", "linux", "--ssh-host-key-policy", "secure", "--ssh-known-hosts-file", "/srv/kh", "--inventory=inv.csv", "--debug"); !inv.Flag(optKeys) || inv.String(optAddress) != "192.0.2.10" || inv.String(optPlatform) != "linux" {
		t.Errorf("options %+v", inv)
	}
	inv := mustParse(t, "ssh", "check", "router1", "router2", "--site", "austin", "--tl", "router3,router4", "--exclude", "router4", "--all", "--select-platform", "linux", "--device-group", "core", "--order", "sorted", "--workers", "3", "--address-authority", "router1=daemon", "-4", "--replace")
	var kinds []string
	for _, in := range inv.Targets {
		kinds = append(kinds, in.Kind+"="+in.Value)
	}
	if want := []string{"target=router1", "target=router2", "site=austin", "target=router3", "target=router4", "all=true", "platform=linux", "device-group=core"}; !slices.Equal(kinds, want) {
		t.Errorf("targets %q, want %q", kinds, want)
	}
	if !inv.Flag(optReplace) || inv.Flag(optEnroll) || !slices.Equal(inv.Strings(optExclude), []string{"router4"}) || !slices.Equal(inv.Strings(optAddrAuthorityRun), []string{"router1=daemon"}) || inv.Int(optWorkers) != 3 {
		t.Errorf("options %+v", inv)
	}
	if f := inv.flags(); f["dispatch.parallel-workers"].Value != int64(3) || f["dispatch.order"].Value != "sorted" || f["name.address-family-preference"].Value != "ipv4" {
		t.Errorf("flags %+v", f)
	}
	for _, args := range [][]string{{"ssh", "check", "--help"}, {"ss", "ch", "-h"}} {
		if inv := mustParse(t, args...); !inv.Help || inv.helpText() != sshHelp {
			t.Errorf("%q: help %t", args, inv.Help)
		}
	}
	for args, code := range map[string]string{
		"ssh check":                            "cli_device_missing",
		"ssh check --exclude router1":          "cli_device_missing",
		"ssh check router1 --transport native": "cli_option_unknown",
		"ssh check router1 --cmd x":            "cli_option_unknown",
		"ssh check router1 --dispatch serial":  "cli_option_unknown",
		"ssh check router1 --no-daemon":        "cli_option_unknown",
	} {
		if got, _ := parseCode(t, strings.Fields(args)...); got != code {
			t.Errorf("%q: %s, want %s", args, got, code)
		}
	}
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	for args, want := range map[string]string{
		"ssh check router1 --address-authority router1=\"daemon\"": "cli_option_value_invalid: --address-authority \"router1=\\\"daemon\\\"\" must be TARGET=client|daemon\n",
		"ssh check router1 --enroll --replace":                     "ssh_check_options_conflict: --enroll and --replace are mutually exclusive\n",
		// The conflict comes first, before a target file is read.
		"ssh check --tf /nonexistent/targets --enroll --replace": "ssh_check_options_conflict: --enroll and --replace are mutually exclusive\n",
	} {
		if code, out, errText := runMain(append(append([]string{}, sets...), strings.Fields(args)...)...); code != 4 || out != "" || errText != want {
			t.Errorf("%s: exit %d %q %q", args, code, out, errText)
		}
	}
}

// probeCalls stands in for ssh check's reads of the device
// (sshCheckProbes): it records what each was asked and answers with an
// offer every transport matches, unless told to fail.
type probeCalls struct {
	offerErr error
	mu       sync.Mutex
	asked    map[string][]any
	offers   []string
}

func fakeProbes(t *testing.T) *probeCalls {
	t.Helper()
	c := &probeCalls{asked: map[string][]any{}}
	saved := sshCheckProbes
	t.Cleanup(func() { sshCheckProbes = saved })
	sshCheckProbes = sshcheck.Probes{
		ReadOffer: func(ctx context.Context, address string, port int, timeout time.Duration) (sshcheck.Offer, error) {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.asked["offer"], c.offers = []any{address, port, timeout}, append(c.offers, address)
			return sshcheck.Offer{Version: "OpenSSH_10.2p1", Lists: sshalgorithms.Lists{
				sshalgorithms.Kex:     {"mlkem768x25519-sha256", "curve25519-sha256"},
				sshalgorithms.HostKey: {"ssh-ed25519"},
				sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"},
				sshalgorithms.MACs:    {"hmac-sha2-512"},
			}}, c.offerErr
		},
		ScanHostKeys: func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread) {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.asked["scan"] = []any{address, port}
			return []hostkey.Presented{{Type: "ssh-ed25519", Wire: []byte("w")}}, nil
		},
		LoginOffer: func(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error) {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.asked["login"] = []any{binary, address, port, user}
			return systemssh.Login{Methods: []string{"publickey"}, SigAlgs: []string{"ssh-ed25519"}}, nil
		},
		KeysTaken: func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.asked["keys"] = []any{address, port, user, paths}
			out := make([]native.KeyAnswer, len(paths))
			for i, p := range paths {
				out[i] = native.KeyAnswer{Path: p, Answer: "refused"}
			}
			return out
		},
	}
	return c
}

// sshCheckSets are ssh methods' sets (every place karvi might write named
// under a folder that does not exist) with an inventory of two linux
// devices: router1 on port 2222, and router2 on the platform's port; and a
// profile their addresses select.
func sshCheckSets(t *testing.T, system string, extra ...string) (sets []string, keys, unmade string) {
	t.Helper()
	sets, keys, unmade = sshMethodsSets(t, system)
	inv := filepath.Join(testdir.Short(t), "inv.csv")
	if err := os.WriteFile(inv, []byte("name,management_address,platform,port\nrouter1,192.0.2.10,linux,2222\nrouter2,192.0.2.20,linux,\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// sshMethodsSets' configuration file is empty: it takes the inventory.
	if err := os.WriteFile(sets[1], []byte(fmt.Sprintf("[[inventory-source]]\nname = \"lab\"\ntype = \"csv\"\npath = %q\nrequired = true\n", inv)), 0o600); err != nil {
		t.Fatal(err)
	}
	sets = append(sets, "--set", `ssh-algorithms-profile.lab.kex=["curve25519-sha256"]`,
		"--set", `ssh-algorithms-map.0.profile="lab"`, "--set", `ssh-algorithms-map.0.address-cidr="192.0.2.0/24"`)
	return append(sets, extra...), keys, unmade
}

func runMain(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := Main(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// TestSSHCheckFindsTheDevice: karvi ssh check finds the device as command
// does: the inventory's address, port, and platform, the profile its
// address selects (native's choice follows the profile's kex), and the
// policy and store as configured (--debug names them). The login probe
// asks as the user a run logs in as: on linux the operator's own name, by
// the keys, though NETUSER is set. The report's device is the store's name
// for it. It makes nothing: no base, no spool, no trust store.
func TestSSHCheckFindsTheDevice(t *testing.T) {
	system := sshStandIn(t)
	sets, _, unmade := sshCheckSets(t, system)
	c := fakeProbes(t)
	op, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("NETUSER", "jsmith")
	code, out, errText := runMain(append(sets, "ssh", "check", "router1")...)
	if code != 0 || errText != "" {
		t.Fatalf("exit %d stderr %q\n%s", code, errText, out)
	}
	if !strings.HasPrefix(out, "[router1]:2222  192.0.2.10:2222  OpenSSH_10.2p1\nkex\n  device   mlkem768x25519-sha256 curve25519-sha256\n  native   curve25519-sha256\n") || !strings.Contains(out, "\nlogin\n  user     "+op.Username+"\n  methods  publickey\n") {
		t.Fatalf("output:\n%s", out)
	}
	for name, want := range map[string][]any{
		"offer": {"192.0.2.10", 2222, 10 * time.Second},
		"login": {system, "192.0.2.10", 2222, op.Username},
	} {
		if fmt.Sprint(c.asked[name]) != fmt.Sprint(want) {
			t.Errorf("%s: %v, want %v", name, c.asked[name], want)
		}
	}
	if _, asked := c.asked["keys"]; asked {
		t.Errorf("keys asked without --keys")
	}
	if _, err := os.Stat(unmade); !os.IsNotExist(err) {
		t.Fatalf("made %s: %v", unmade, err)
	}

	// Under secure, with no stored key of the device, a run over either
	// transport fails host_key_not_enrolled: each host-key row says so,
	// and the exit is a host-key failure's.
	code, out, errText = runMain(append(sets, "ssh", "check", "--management-address", "198.51.100.7", "--port", "22", "--ssh-host-key-policy", "secure", "--debug", "router1")...)
	if code != 109 || !strings.HasPrefix(out, "router1  198.51.100.7:22  ") || !strings.Contains(out, "\n  native   mlkem768x25519-sha256\n") || !strings.Contains(out, "\n  native   host_key_not_enrolled\n  system   host_key_not_enrolled\n") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if want := "host_key_policy=secure known_hosts=" + filepath.Join(unmade, "known_hosts") + "\n"; !strings.Contains(errText, want) {
		t.Errorf("no %q in\n%s", want, errText)
	}
	if fmt.Sprint(c.asked["login"]) != fmt.Sprint([]any{system, "198.51.100.7", 22, op.Username}) || !strings.Contains(out, "\n  user     "+op.Username+"\n") {
		t.Errorf("login %v\n%s", c.asked["login"], out)
	}
}

// TestSSHCheckPlatformPort: a device whose row names no port is reached
// on its platform's SSH port, each read bounded by ssh.connect-timeout.
func TestSSHCheckPlatformPort(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t), "--set", `ssh.connect-timeout="7s"`)
	c := fakeProbes(t)
	code, out, _ := runMain(append(sets, "ssh", "check", "router2")...)
	if code != 0 || !strings.HasPrefix(out, "router2  192.0.2.20:22  ") || fmt.Sprint(c.asked["offer"]) != fmt.Sprint([]any{"192.0.2.20", 22, 7 * time.Second}) {
		t.Fatalf("exit %d %v\n%s", code, c.asked["offer"], out)
	}
}

// TestSSHCheckScope: a DEVICE that names more than one device, a pattern
// or standard input, checks each: a line each and the count line, each
// device read. --keys with more than one is refused before any device is
// read, the message saying how many matched.
func TestSSHCheckScope(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	for _, tc := range []struct{ device, stdin string }{{"router*", ""}, {"router[1-2]", ""}, {"-", "router1\nrouter2\n"}} {
		c := fakeProbes(t)
		var stdout, stderr bytes.Buffer
		code := Main(append(append([]string{}, sets...), "ssh", "check", tc.device), strings.NewReader(tc.stdin), &stdout, &stderr)
		if code != 0 || stderr.Len() != 0 || stdout.String() != "[router1]:2222  new  no stored keys; offers ssh-ed25519\nrouter2         new  no stored keys; offers ssh-ed25519\n2 devices: 2 new\n" || len(c.offers) != 2 {
			t.Errorf("%s: exit %d %q %q %v", tc.device, code, stdout.String(), stderr.String(), c.offers)
		}
	}
	c := fakeProbes(t)
	code, out, errText := runMain(append(sets, "ssh", "check", "router*", "--keys")...)
	if code != 4 || out != "" || errText != "ssh_check_keys_one_device: --keys checks one device; 2 match\n" || len(c.asked) != 0 {
		t.Fatalf("exit %d %q %q %v", code, out, errText, c.asked)
	}
}

// TestSSHCheckAutoStore: under ssh.known-hosts-file auto the check reads
// the store under the private root's path, and makes neither.
func TestSSHCheckAutoStore(t *testing.T) {
	sets, _, unmade := sshCheckSets(t, sshStandIn(t), "--set", `ssh.known-hosts-file="auto"`)
	fakeProbes(t)
	code, _, errText := runMain(append(sets, "ssh", "check", "router1", "--debug")...)
	if want := "known_hosts=" + filepath.Join(unmade, "base", "known_hosts") + "\n"; code != 0 || !strings.Contains(errText, want) {
		t.Fatalf("exit %d, no %q in\n%s", code, want, errText)
	}
	if _, err := os.Stat(unmade); !os.IsNotExist(err) {
		t.Fatalf("made %s: %v", unmade, err)
	}
}

// TestSSHCheckKeys: --keys asks the device about the keys planning reads,
// as the device's user (on linux the operator), and shows each answer; a
// key planning skips shows its reason, and no warning line.
func TestSSHCheckKeys(t *testing.T) {
	sets, keys, _ := sshCheckSets(t, sshStandIn(t))
	c := fakeProbes(t)
	op, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	code, out, errText := runMain(append(sets, "ssh", "check", "router1", "--keys")...)
	if code != 0 || errText != "" {
		t.Fatalf("exit %d %q\n%s", code, errText, out)
	}
	ed, unknown, locked := filepath.Join(keys, "id_ed25519"), filepath.Join(keys, "id_"+testopenssh.Refused), filepath.Join(keys, "id_locked")
	asked := c.asked["keys"]
	if len(asked) != 4 || asked[2] != op.Username || !slices.Equal(asked[3].([]string), []string{ed, unknown}) {
		t.Fatalf("keys asked %v", asked)
	}
	want := "\nyour keys\n  " + ed + "  refused\n  " + unknown + "  refused\n  " + locked + "   skipped  protected by a passphrase\n"
	if !strings.HasSuffix(out, want) {
		t.Fatalf("output:\n%s", out)
	}
}

// TestSSHCheckFailed: a device whose offer cannot be read is its device
// line with failed and why, and the exit is a connection failure's, 110,
// with nothing on standard error.
func TestSSHCheckFailed(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	c := fakeProbes(t)
	c.offerErr = errors.New("connect: connection refused")
	code, out, errText := runMain(append(sets, "ssh", "check", "router1")...)
	if code != 110 || errText != "" || out != "[router1]:2222  192.0.2.10:2222  failed  connect: connection refused\n" {
		t.Fatalf("exit %d %q %q", code, errText, out)
	}
}

// TestSSHCheckWithoutOpenSSH: an OpenSSH that cannot be found leaves
// system's rows and the login part saying so; native's choices show, and
// the exit is 0.
func TestSSHCheckWithoutOpenSSH(t *testing.T) {
	sets, _, _ := sshCheckSets(t, filepath.Join(testdir.Short(t), "ssh"))
	c := fakeProbes(t)
	code, out, errText := runMain(append(sets, "ssh", "check", "router1")...)
	if code != 0 || errText != "" {
		t.Fatalf("exit %d %q\n%s", code, errText, out)
	}
	for _, want := range []string{"\n  native   curve25519-sha256\n  system   not found\n", "\n  methods  OpenSSH not found\n  keys     not read\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if _, asked := c.asked["login"]; asked {
		t.Errorf("login probe ran")
	}
}

// TestSSHCheckRefusals: a refusal before contact is printed as command's,
// with its code and exit, and reaches no device: an unknown --platform,
// a device the inventory lacks under --inventory, and a configuration
// that does not load.
func TestSSHCheckRefusals(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	c := fakeProbes(t)
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{[]string{"ssh", "check", "router1", "--platform", "nosuch"}, 4, "platform_option_unknown: "},
		{[]string{"ssh", "check", "router9", "--inventory"}, 5, "target_not_in_inventory: "},
		{[]string{"--set", `ssh-algorithms.prohibit=["x", "x"]`, "ssh", "check", "router1"}, 2, "config_ssh_algorithm_duplicate: "},
		{[]string{"ssh", "check", "router1", "--port", "0"}, 4, "port_out_of_range: "},
	} {
		code, out, errText := runMain(append(append([]string{}, sets...), tc.args...)...)
		if code != tc.code || out != "" || !strings.HasPrefix(errText, tc.text) {
			t.Errorf("%q: exit %d %q %q", tc.args, code, out, errText)
		}
	}
	if len(c.asked) != 0 {
		t.Fatalf("reached the device: %v", c.asked)
	}
}

// TestSSHCheckColour: display.color always colours a pipe; --nocolor
// turns it off.
func TestSSHCheckColour(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t), "--set", `display.color="always"`)
	fakeProbes(t)
	if code, out, _ := runMain(append(sets, "ssh", "check", "router1")...); code != 0 || !strings.Contains(out, "\x1b[") {
		t.Fatalf("always: exit %d %q", code, out)
	}
	if code, out, _ := runMain(append(append([]string{"--nocolor"}, sets...), "ssh", "check", "router1")...); code != 0 || strings.Contains(out, "\x1b") {
		t.Fatalf("--nocolor: exit %d %q", code, out)
	}
}

// TestSSHCheckDebug: --debug after the word gives the check's lines on
// standard error: the device's profile, the pool, the policy and store,
// and what each read found, each line naming its device.
func TestSSHCheckDebug(t *testing.T) {
	sets, _, unmade := sshCheckSets(t, sshStandIn(t))
	fakeProbes(t)
	code, _, errText := runMain(append(sets, "ssh", "check", "router1", "--debug")...)
	for _, want := range []string{
		"ssh check device target=\"router1\" platform=\"linux\" ssh algorithms profile=lab rule=ssh-algorithms-map.0 ",
		"host_key_policy=accept-new known_hosts=" + filepath.Join(unmade, "known_hosts") + "\n",
		"ssh check target=\"router1\" offer version=\"OpenSSH_10.2p1\" ",
		"ssh check devices=1 workers=",
	} {
		if code != 0 || !strings.Contains(errText, want) {
			t.Fatalf("exit %d, no %q in\n%s", code, want, errText)
		}
	}
}

// TestSSHCheckExclude: --exclude takes its devices out of the set (M23):
// router* less router2 is router1 alone, its full report, the other not
// read.
func TestSSHCheckExclude(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	c := fakeProbes(t)
	code, out, errText := runMain(append(sets, "ssh", "check", "router*", "--exclude", "router2")...)
	if code != 0 || errText != "" || !strings.HasPrefix(out, "[router1]:2222  192.0.2.10:2222  OpenSSH_10.2p1\n") || !slices.Equal(c.offers, []string{"192.0.2.10"}) {
		t.Fatalf("exit %d %q %v\n%s", code, errText, c.offers, out)
	}
}

// TestSSHCheckNoCredh: ssh check runs the credential helper once, as a run
// does, and a helper that fails leaves the user unknown with its code. Under
// --no-credh the helper does not run. The option is creds.helper-enabled =
// false in the lock-aware flag layer, sourced to --no-credh, as on run: the
// form a site's lock refuses (configload's TestNoCredhLock).
func TestSSHCheckNoCredh(t *testing.T) {
	sets, _, _ := sshCheckSets(t, sshStandIn(t))
	fakeProbes(t)
	op, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	runs, helper := filepath.Join(dir, "runs"), filepath.Join(dir, "credh")
	if err := os.WriteFile(helper, []byte(fmt.Sprintf("#!/bin/sh\necho x >>%s\nexit 4\n", runs)), 0o700); err != nil {
		t.Fatal(err)
	}
	count := func() int { b, _ := os.ReadFile(runs); return strings.Count(string(b), "x") }
	sets = append(sets, "--set", fmt.Sprintf("creds.helper=%q", helper))
	code, out, _ := runMain(append(sets, "ssh", "check", "router1")...)
	if code != 0 || count() != 1 || !strings.Contains(out, "\n  user     unknown  credential_helper_failed\n") {
		t.Fatalf("exit %d, helper ran %d\n%s", code, count(), out)
	}
	code, out, errText := runMain(append(sets, "ssh", "check", "router1", "--no-credh")...)
	if code != 0 || errText != "" || count() != 1 || !strings.Contains(out, "\n  user     "+op.Username+"\n") {
		t.Fatalf("--no-credh: exit %d %q, helper ran %d\n%s", code, errText, count(), out)
	}
	inv, err := Parse([]string{"ssh", "check", "router1", "--no-credh"})
	if err != nil {
		t.Fatal(err)
	}
	if f := inv.flags()["creds.helper-enabled"]; f.Value != false || f.Option != "--no-credh" {
		t.Errorf("--no-credh sets %+v", f)
	}
}
