package planner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/executionplan/plantest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/output"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/platform"
)

var operator = credentials.Operator{Username: "netops", UID: 1000, PrimaryGID: 1000, Groups: []string{"netops"}, Home: fixtureHome()}

// k03Set is the smoke inventory as the loader assembles it: explicit system
// transport, default order, the source's provenance.
func k03Set(t *testing.T) TargetSet {
	t.Helper()
	devices := k03(t)
	for i := range devices {
		devices[i].TransportExplicit = true
	}
	return TargetSet{Devices: devices, Order: executionplan.OrderDefault, Provenance: inventory.Provenance{Sources: []inventory.SourceRef{{Name: "smoke", Path: "/tmp/inv.csv", Digest: strings.Repeat("ab", 32)}}}}
}

func draftOptions(commands []string) DraftOptions {
	return DraftOptions{ActivityType: "run", Commands: commands, Follow: true, Address: AddressOptions{Capabilities: &dual}, PlanID: plantest.PlanID, CPUs: 4}
}

// goldenK03Draft pins the draft built from the k03 set with fixed
// identifiers, time, and CPU count. Re-pinned when the five ping and
// display keys entered the builtin layer, which moved every configuration digest and so
// plan.Sources.ConfigDigest; the draft's own fields did not change. Re-pinned
// at plan 3, which adds blind_returns and blind_wait_ns, and again when
// blind and expectations entered without a bump. Re-pinned when the three
// platform-resolution keys entered the builtin layer (registry 11, no bump), which moved every configuration
// digest again; the draft's own fields did not change. Re-pinned when
// display.run.footer entered the builtin layer (registry 11, no bump):
// the configuration digest moved, the draft's own fields did not. Re-pinned
// once for the eight output.files keys (registry 11, no bump), the same
// way: a comparison of the two drafts showed config_digest as the only
// line that differs. Re-pinned once for daemon.shutdown-idle-timer
// (registry 11, no bump), the same way and with the same comparison. The registry
// moved to 12 at the v0.13.0 number for those ten keys at once (11 had
// been released in v0.12.0); the number is not in the digest, so the pin
// did not move with it. Re-pinned once at the configuration review:
// twenty keys nothing read and the session-cap pattern left the builtin
// layer, which moved every configuration digest; registry 12 then, and 13
// at the v0.14.0 number, which moved no digest: the number is not in it.
// Re-pinned in the same review for the spool threshold's removal (digest
// moves are no concern at this stage).
// Re-pinned once when five display defaults gained the "! " prefix, and the configuration digest covers the
// builtin layer's values, so it moved with them; the draft's own fields did
// not (config_digest the only line that differs).
// Re-pinned at plan schema 4: the draft's output
// gained persist, files, and root, and its sources lost the inventory
// digest, so the draft's own fields changed for the first time since 3.
// Re-pinned at plan schema 5: the schema
// number in the draft moved; the draft's own fields did not.
// Re-pinned at plan schema 7: the schema number
// moved for platform_commands and the collection sub-block, neither in
// this draft.
// Re-pinned at plan schema 6: the draft's output gained crop_to_dot, and
// the configuration digest moved with registry 14's four keys and two
// changed defaults.
// Re-pinned at registry 15: the configuration
// digest moved with watch.refresh's default; the draft is the same.
// Re-pinned at registry 16: the configuration digest moved with the
// sharedroot key; the draft's own fields did not change. Re-pinned at
// registry 17: the digest moved with
// platform-resolution.default's shipped value, cisco_ios; the k03 rows
// set their platforms, so the draft's targets did not change. Re-pinned at
// registry 18: the digest moved with crun.after and crun.after-timeout;
// the draft's own fields did not change. Re-pinned at registry 19 and plan
// schema 9: the schema number is in the digest; the draft's own fields did
// not change. Re-pinned at registry 20: the configuration digest moved
// with spooldir, spoolfreecheck, and output.spool-threshold-bytes entering
// the builtin layer; the plan schema stays 9 and the draft's own fields did
// not change. Re-pinned at registry 21:
// freecheck replaced spoolfreecheck and output.min-free-bytes-after-job's
// default moved to 2 GiB; the plan schema stays 9.
// Re-pinned at the rename to karvi:
// the draft's output root names the executable's XDG directory and the
// configuration digest covers texts that name the executable, so both
// moved with the name; no counter moved and the draft's own fields did
// not change. Re-pinned once more when the fixture home was fixed: the fixture's
// home is the tests' own fixed path, not the real operator's, so the
// draft's output root is /tmp/karvi-k03-home/.local/share/karvi/jobs on
// every host; the draft's own fields did not change.
// Re-pinned at registry 22: display.ping.header,
// a template, replaced the boolean display.ping; the plan schema stays 9.
// Re-pinned at registry 23: display.record.header and
// display.record.footer were added; the plan schema stays 9.
// Re-pinned at registry 24 and plan schema 10: display.collection.footer
// was added and the collection's word entered the plan.
// Re-pinned when output.files.failures-jsonl became errors-jsonl, and the
// plan's failures_jsonl errors_jsonl; registry 24 and plan schema 10 stay.
// Re-pinned at registry 25 and plan schema 11: each target carries its
// channel.
// Re-pinned when ssh.identities replaced ssh.pubkey-authentication;
// registry 25 and plan schema 11 stay.
// Re-pinned when the plan gained the execution block, the invocation's
// timeouts; plan schema 11 stays (unreleased).
// Re-pinned when the plan gained timeouts_ns and max_bytes, each command's
// own bounds; plan schema 11 stays (unreleased).
// Re-pinned when scoreboards replaced watch.directory (registry 26): the
// configuration digest alone moved (the draft with the previous one sums to
// the previous pin).
// Re-pinned at registry 27: the three logging keys were removed; the plan
// schema stays 11.
// Re-pinned when the load made path-valued keys absolute (registry 28):
// the configuration digest alone moved, ssh.identities' default now under
// the fixture home, which the test configuration takes.
// Re-pinned at plan schema 12: the configuration block, the test
// configuration's 174 values, added; nothing else moved.
// Re-pinned when the fields that copied a key left the plan (12 still
// unreleased): blind_wait_ns, execution, ping, output's limits, persist,
// files, and crop_to_dot, dispatch's halt and gate values; nothing else
// moved.
// Re-pinned at registry 29: daemon.sockets in place of daemon.socket in the
// configuration block and its digest; nothing else moved.
// Re-pinned when ssh-algorithms.source joined registry 29: the
// configuration block's new value and its digest; nothing else moved.
// Re-pinned when name.default-transform, read by nothing, left registry 29:
// the configuration block's value and its digest; nothing else moved.
// Re-pinned when the credential helper's four creds.helper keys joined
// registry 29: the configuration block's four values and its digest; nothing
// else moved.
// Re-pinned when creds.helper-timeout's default became 60s: the
// configuration block's value and its digest; nothing else moved.
// Re-pinned at execution plan 13 (EXAMPLES chapter 57, issue 3): the draft's
// schema_version alone; the logged draft at 12 gave the former digest.
// Re-pinned when daemon.shutdown-grace-seconds' default became 60 (EXAMPLES
// chapter 57): the configuration block's value and its digest; nothing else
// moved.
// Re-pinned at daemon.launch (EXAMPLES chapter 57, issue 15): the
// configuration block's new key and its digest; nothing else moved.
// Re-pinned when daemon.shutdown-idle-timer's default became 10m (EXAMPLES
// chapter 57, issue 18): the configuration block's value and its digest;
// nothing else moved.
// Re-pinned when output.files.summary-json was removed (EXAMPLES chapter 61,
// issue 5): the configuration block's key and its digest; nothing else
// moved.
// Re-pinned when display.collection.footer's default took replace and keep
// (EXAMPLES chapter 63, issue 7): the configuration block's value and its
// digest; nothing else moved.
// Re-pinned at the mask (EXAMPLES chapter 63, issue 8): the schema 14, and
// the configuration block's new key crun.mask and its digest; the k03
// set's platform has no masks, so the plan carries none; nothing else
// moved.
// Re-pinned at schema 15, command_plan_digest removed (EXAMPLES chapter
// 79); nothing else moved.
// Re-pinned when ssh.transports.native was removed (EXAMPLES chapter 82):
// the configuration block's key and its digest; nothing else moved.
// Re-pinned when platform-resolution.default took cisco_ios (EXAMPLES
// chapter 86): the configuration block's value and its digest; nothing else
// moved.
// Re-pinned at schema 16, sleeps_ns, each command's --sleep (EXAMPLES
// chapter 95); nothing else moved.
// Re-pinned when security.require-fips was removed (EXAMPLES chapter 101):
// the configuration block's key and its digest; nothing else moved.
// Re-pinned at targets.max-created-names (EXAMPLES chapter 103): the
// configuration block's new key and its digest; nothing else moved.
// Re-pinned at targets.inventory-only (EXAMPLES chapter 103): the
// configuration block's new key and its digest; nothing else moved.
// Re-pinned at display.run.gather, display.run.prefix, and
// display.gather.header (EXAMPLES chapter 106): the configuration block's
// three new keys and its digest; the plan schema stays 17, nothing else
// moved. Re-pinned at display.command.gather, and at
// display.command.prefix: each time the configuration block's new key and
// its digest; nothing else moved.
// Re-pinned when the fixture home took the tests' prefix, pinnedHome:
// the output root and the configuration block's paths under the home, and
// its digest; nothing else moved.
// Re-pinned at creds.source: the configuration block's new key and its
// digest; nothing else moved.
// The pin is taken under the default prefix. Under another, pinnedSum puts
// pinnedHome back before it sums: the pin then proves the draft is the
// same but for the fixture home's path.
const goldenK03Draft = "9e06b5ac461c4777d01e418f74916618f73756e3f6327422e8f62919dccfa2d0"

// pinnedSum is the draft's digest (executionplan.SumPlan) with the fixture
// home's path, which carries the prefix in force, written as pinnedHome:
// in the draft, and in the configuration whose digest the draft holds,
// that digest summed again. Under the default prefix it is SumPlan's own.
func pinnedSum(draft executionplan.ExecutionPlan, cfg configload.Snapshot) (executionplan.Digest, error) {
	cfgJSON, err := cfg.CanonicalJSON()
	if err != nil {
		return executionplan.Digest{}, err
	}
	if executionplan.Sum(cfgJSON).String() != cfg.Digest {
		return executionplan.Digest{}, fmt.Errorf("config digest %s is not the sum of its canonical form", cfg.Digest)
	}
	draft.PlanDigest = executionplan.Digest{}
	planJSON, err := json.Marshal(draft)
	if err != nil {
		return executionplan.Digest{}, err
	}
	pinned := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte(fixtureHome()), []byte(pinnedHome)) }
	cfgSum := executionplan.Sum(pinned(cfgJSON)).String()
	return executionplan.Sum(bytes.ReplaceAll(pinned(planJSON), []byte(cfg.Digest), []byte(cfgSum))), nil
}

func TestDraftFromK03PinsDigest(t *testing.T) {
	cfg := testConfig(t)
	draft, err := Draft(context.Background(), cfg, operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if err := draft.Validate(executionplan.Draft); err != nil {
		t.Fatal(err)
	}
	data, _ := json.MarshalIndent(draft, "", "  ")
	t.Logf("draft:\n%s", data)
	sum, err := pinnedSum(draft, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sum.String() != goldenK03Draft {
		t.Errorf("draft digest %s, golden %s", sum, goldenK03Draft)
	}
	// The digest depends on the configuration digest, so the pin holds only
	// while the internal-only configuration is stable; show it.
	t.Logf("config digest %s", cfg.Digest)
	if draft.PlanID != plantest.PlanID || len(draft.Targets) != 2 || draft.Targets[0].TargetID != "name:core-a" || draft.Targets[1].TargetID != "name:edge-b" || draft.Dispatch.Width != 4 || draft.Dispatch.StartWidth != 16 || draft.Dispatch.MaxWidth != 32 || !draft.Output.Follow || draft.Operator.Username != "netops" {
		t.Fatalf("draft=%+v", draft)
	}
	for _, x := range draft.Targets {
		if x.Device.Transport != "system" || x.Device.Port != 22 || x.AddressPlan.Selected.String() != "127.0.0.1" {
			t.Fatalf("target=%+v", x)
		}
	}
}

// TestDraftSettingsPrecedence: the dispatch settings are the configuration's
// keys (run's Dispatch options reach them as overrides in the cli layer),
// configuration over the CPU default.
func TestDraftSettingsPrecedence(t *testing.T) {
	sets := []string{"dispatch.default=wave", "dispatch.parallel-workers=8", "dispatch.wave-start-width=20", "dispatch.wave-max-width=40", "dispatch.halt-on-error-count=5", "dispatch.halt-on-error-percent=50", "dispatch.wave-gate-error-count=6", "dispatch.wave-gate-error-percent=60", `dispatch.wave-gate-timed-delay="7s"`, "display.run.echo=true"}
	set := k03Set(t)
	for _, tc := range []struct {
		name string
		sets []string
		opts func(*DraftOptions)
		want executionplan.DispatchSettings
		echo bool
	}{
		{"cpu defaults", nil, nil, executionplan.DispatchSettings{Mode: "serial", Width: 4, StartWidth: 16, MaxWidth: 32, DispatchOrder: "default"}, false},
		{"configuration beats cpu", sets, nil, executionplan.DispatchSettings{Mode: "wave", Width: 8, StartWidth: 20, MaxWidth: 40, DispatchOrder: "default"}, true},
	} {
		opts := draftOptions(plantest.Commands)
		if tc.opts != nil {
			tc.opts(&opts)
		}
		draft, err := Draft(context.Background(), testConfig(t, tc.sets...), operator, set, opts, plantest.DraftedAt)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if draft.Dispatch != tc.want || draft.Output.Echo != tc.echo {
			t.Errorf("%s: dispatch=%+v echo=%v, want %+v echo=%v", tc.name, draft.Dispatch, draft.Output.Echo, tc.want, tc.echo)
		}
	}
	// command mode is serial, width 1, whatever the configuration says; the
	// shuffle key travels with the order; jsonl is a plan format.
	key := "rollout-7"
	shuffled := set
	shuffled.Order, shuffled.ShuffleKey = executionplan.OrderShuffle, &key
	opts := draftOptions(plantest.Commands[:1])
	opts.ActivityType, opts.Format = "command", "jsonl"
	draft, err := Draft(context.Background(), testConfig(t, sets...), operator, shuffled, opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Dispatch.Mode != "serial" || draft.Dispatch.Width != 1 || draft.Dispatch.DispatchOrder != "shuffle" || *draft.Dispatch.ShuffleKey != key || draft.Output.Format != "jsonl" || draft.Output.Echo {
		t.Fatalf("command draft=%+v", draft)
	}
}

// TestDraftCarriesNoCopyOfAKey: the draft's configuration block holds the
// invocation's values, set and default alike, and the plan holds no field
// that copies a key: no execution or ping block, no blind wait, no byte
// limits, files, crop, gather, or prefix in output, no collection file mode,
// no halt or gate value in dispatch. The gathered display and line mode are
// the configuration's display.run.gather and display.run.prefix, which every
// path's renderer reads as it reads display.run.header.
func TestDraftCarriesNoCopyOfAKey(t *testing.T) {
	sets := []string{`execution.command-timeout="45m"`, `execution.device-timeout="2h"`, "execution.halt-device-on-command-error=false", "network.ping-targets=true", "dispatch.halt-on-error-count=5", `crun.file-mode="0640"`, "display.run.gather=true", "display.run.prefix=true"}
	opts := draftOptions(plantest.Commands)
	opts.Collection = "crun"
	draft, err := Draft(context.Background(), testConfig(t, append(sets, `crun.directory="`+t.TempDir()+`"`)...), operator, k03Set(t), opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	c := draft.Configuration
	if c["execution.command-timeout"] != "45m" || c["execution.device-timeout"] != "2h" || c["execution.halt-device-on-command-error"] != false || c["network.ping-targets"] != true || c["dispatch.halt-on-error-count"] != int64(5) || c["crun.file-mode"] != "0640" || c["execution.prompt-timeout"] != "10s" || c["display.run.gather"] != true || c["display.run.prefix"] != true || c["display.gather.header"] != "! <targets> (<count>)" {
		t.Fatalf("the configuration block: %v", c)
	}
	data, err := json.Marshal(draft)
	if err != nil {
		t.Fatal(err)
	}
	var plan map[string]any
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"execution", "ping", "blind_wait_ns"} {
		if _, ok := plan[key]; ok {
			t.Errorf("the plan carries %s", key)
		}
	}
	for block, keys := range map[string][]string{
		"output":   {"max_command_bytes", "max_job_bytes", "persist", "files", "crop_to_dot", "gather", "prefix"},
		"dispatch": {"halt_error_count", "halt_error_percent", "wave_gate_error_count", "wave_gate_error_percent", "wave_gate_timed_delay_ns", "continue_device_on_error"},
	} {
		for _, key := range keys {
			if _, ok := plan[block].(map[string]any)[key]; ok {
				t.Errorf("the plan's %s carries %s", block, key)
			}
		}
	}
	if _, ok := plan["output"].(map[string]any)["collection"].(map[string]any)["file_mode"]; ok {
		t.Error("the plan's collection carries file_mode")
	}
}

// TestDraftCommandBounds: each command's own bounds reach the plan as
// given, empty lists when none; a timeout above a set device timeout and a
// limit above the job limit are refused before any device, naming both
// values and the --set that raises the ceiling; at the device timeout and at
// the job limit, and with the device timeout unset, they are accepted.
func TestDraftCommandBounds(t *testing.T) {
	draft, err := Draft(context.Background(), testConfig(t), operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if draft.TimeoutsNS == nil || len(draft.TimeoutsNS) != 0 || draft.MaxBytes == nil || len(draft.MaxBytes) != 0 {
		t.Fatalf("no declaration: timeouts %#v maxbytes %#v", draft.TimeoutsNS, draft.MaxBytes)
	}
	n := len(plantest.Commands)
	at := func(i int, v int64) []int64 {
		list := make([]int64, n)
		list[i] = v
		return list
	}
	for _, tc := range []struct {
		name     string
		sets     []string
		timeouts []int64
		maxBytes []int64
		code     string
		text     string
	}{
		{"no ceiling", nil, at(0, int64(12*time.Hour)), at(1, 1<<30), "", ""},
		{"at the device timeout", []string{`execution.device-timeout="45m"`}, at(0, int64(45*time.Minute)), nil, "", ""},
		{"above the device timeout", []string{`execution.device-timeout="30m"`}, at(1, int64(45*time.Minute)), nil, "timeout_over_device_timeout", "command 2: --timeout 45m0s is above execution.device-timeout 30m0s, the bound on the device's whole list; lower the --timeout or raise the ceiling with --set execution.device-timeout=45m0s"},
		{"at the job limit", []string{"output.max-command-bytes=1024", "output.max-job-bytes=4096"}, nil, at(0, 4096), "", ""},
		{"above the job limit", []string{"output.max-command-bytes=1024", "output.max-job-bytes=4096"}, nil, at(0, 4097), "maxbytes_over_job_limit", "command 1: --maxbytes 4097 is above output.max-job-bytes 4096, the bound on the job's whole output; lower the --maxbytes or raise the limit with --set output.max-job-bytes=4097"},
	} {
		opts := draftOptions(plantest.Commands)
		opts.Timeouts, opts.MaxBytes = tc.timeouts, tc.maxBytes
		draft, err := Draft(context.Background(), testConfig(t, tc.sets...), operator, k03Set(t), opts, plantest.DraftedAt)
		if errorcodes.Of(err) != tc.code || (err != nil && err.Error() != tc.code+": "+tc.text) {
			t.Errorf("%s: %v, want %s: %s", tc.name, err, tc.code, tc.text)
			continue
		}
		if err == nil && (!reflect.DeepEqual(draft.TimeoutsNS, append([]int64{}, tc.timeouts...)) || !reflect.DeepEqual(draft.MaxBytes, append([]int64{}, tc.maxBytes...))) {
			t.Errorf("%s: timeouts %v maxbytes %v", tc.name, draft.TimeoutsNS, draft.MaxBytes)
		}
	}
}

// TestDraftRefusesSleepsOverTheDeviceTimeout: the sleeps are waited in
// full, so their total above a set execution.device-timeout is refused at
// planning; at the ceiling, or with none, the plan carries them (EXAMPLES
// chapter 95).
func TestDraftRefusesSleepsOverTheDeviceTimeout(t *testing.T) {
	n := len(plantest.Commands)
	sleeps := make([]int64, n)
	sleeps[1], sleeps[n-1] = int64(20*time.Minute), int64(25*time.Minute)
	for _, tc := range []struct {
		name string
		sets []string
		code string
		text string
	}{
		{"no ceiling", nil, "", ""},
		{"at the device timeout", []string{`execution.device-timeout="45m"`}, "", ""},
		{"above the device timeout", []string{`execution.device-timeout="30m"`}, "sleep_over_device_timeout", "the --sleep total 45m0s is above execution.device-timeout 30m0s, the bound on the device's whole list; shorten the sleeps or raise the ceiling with --set execution.device-timeout=45m0s"},
	} {
		opts := draftOptions(plantest.Commands)
		opts.Sleeps = sleeps
		draft, err := Draft(context.Background(), testConfig(t, tc.sets...), operator, k03Set(t), opts, plantest.DraftedAt)
		if errorcodes.Of(err) != tc.code || (err != nil && err.Error() != tc.code+": "+tc.text) {
			t.Errorf("%s: %v, want %s: %s", tc.name, err, tc.code, tc.text)
			continue
		}
		if err == nil && !reflect.DeepEqual(draft.SleepsNS, sleeps) {
			t.Errorf("%s: sleeps %v", tc.name, draft.SleepsNS)
		}
	}
	draft, err := Draft(context.Background(), testConfig(t), operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil || draft.SleepsNS == nil || len(draft.SleepsNS) != 0 {
		t.Fatalf("no sleep: %v %#v", err, draft.SleepsNS)
	}
}

// TestDraftRefusesSudoOnAShellChannel: the client's plan refuses a --sudo
// command for a target on a shell channel, naming the device and the
// command's index, before any device is contacted; on an exec channel the
// plan carries the flags, and with no --sudo an empty list (EXAMPLES
// chapter 96).
func TestDraftRefusesSudoOnAShellChannel(t *testing.T) {
	n := len(plantest.Commands)
	sudo := make([]bool, n)
	sudo[n-1] = true
	set := func() TargetSet {
		s := k03Set(t)
		for i := range s.Devices {
			s.Devices[i].Platform = "srv"
		}
		return s
	}
	for _, tc := range []struct{ channel, code string }{{"exec", ""}, {"shell", "channel_shell_sudo_refused"}} {
		opts := draftOptions(plantest.Commands)
		opts.Sudo, opts.Transport = sudo, "native"
		draft, err := Draft(context.Background(), testConfig(t, `platform.srv.driver="linux"`, `platform.srv.channel="`+tc.channel+`"`), operator, set(), opts, plantest.DraftedAt)
		if errorcodes.Of(err) != tc.code || (err != nil && !strings.Contains(err.Error(), fmt.Sprintf(": command %d is a --sudo command", n))) {
			t.Fatalf("%s: %v", tc.channel, err)
		}
		if err == nil && !reflect.DeepEqual(draft.Sudo, sudo) {
			t.Fatalf("%s: sudo %v", tc.channel, draft.Sudo)
		}
	}
	draft, err := Draft(context.Background(), testConfig(t), operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil || draft.Sudo == nil || len(draft.Sudo) != 0 {
		t.Fatalf("no --sudo: %v %#v", err, draft.Sudo)
	}
}

// TestDraftReadsCrunCommandsAsFileLines: a crun with no command reads each
// crun-commands entry as a --cf file's line is (EXAMPLES chapter 96): a
// --sleep entry waits before the next, a --sudo entry is a root command, a
// trailing \r is the entry's text; --literal sends every entry as written;
// an entry refused as a file line is, a sleep with no entry after it, and a
// sleep total above a set execution.device-timeout are refused naming the
// platform; a --sudo entry on a shell channel is the plan's refusal.
func TestDraftReadsCrunCommandsAsFileLines(t *testing.T) {
	set := func() TargetSet {
		s := k03Set(t)
		for i := range s.Devices {
			s.Devices[i].Platform = "srv"
		}
		return s
	}
	cfg := func(entries string, more ...string) configload.Snapshot {
		return testConfig(t, append([]string{`platform.srv.driver="linux"`, `platform.srv.channel="exec"`, `platform.srv.crun-commands=` + entries}, more...)...)
	}
	opts := draftOptions(nil)
	opts.PlatformCommands, opts.Collection, opts.Transport = true, "crun", "native"
	entries := `["uptime", "--sleep 5s", "--sudo iptables-save", "--sudo=id -u", "--sudoers", "show"]`
	draft, err := Draft(context.Background(), cfg(entries), operator, set(), opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	list := draft.PlatformCommands["srv"]
	if want := []string{"uptime", "iptables-save", "id -u", "--sudoers", "show"}; !reflect.DeepEqual(list.Commands, want) {
		t.Fatalf("commands %q, want %q", list.Commands, want)
	}
	if !reflect.DeepEqual(list.SleepsNS, []int64{0, int64(5 * time.Second), 0, 0, 0}) || !reflect.DeepEqual(list.Sudo, []bool{false, true, true, false, false}) || len(list.BlindReturns) != 0 || len(list.Blind) != 0 {
		t.Fatalf("sleeps %v sudo %v returns %v blind %v", list.SleepsNS, list.Sudo, list.BlindReturns, list.Blind)
	}
	literal := opts
	literal.Literal = true
	draft, err = Draft(context.Background(), cfg(entries), operator, set(), literal, plantest.DraftedAt)
	if list := draft.PlatformCommands["srv"]; err != nil || len(list.Commands) != 6 || list.Commands[2] != "--sudo iptables-save" || len(list.SleepsNS) != 0 || len(list.Sudo) != 0 {
		t.Fatalf("literal: %v %+v", err, list)
	}
	for _, tc := range []struct {
		entries string
		more    []string
		code    string
		text    string
	}{
		{`["uptime", "--sudo"]`, nil, "commands_file_sudo_invalid", "platform srv crun-commands entry 2: --sudo has no command; the line is --sudo TEXT"},
		{`["--sleep 3", "uptime"]`, nil, "commands_file_sleep_invalid", `platform srv crun-commands entry 1: --sleep takes a duration of 1s..12h (30s, 5m, 1h30m), not "3"`},
		{`["uptime", "--sleep 5s"]`, nil, "sleep_without_command", "platform srv crun-commands: a --sleep of 5s comes after the last entry"},
		{`["--sleep 5s", "uptime"]`, []string{`execution.device-timeout="3s"`}, "sleep_over_device_timeout", "platform srv crun-commands: the --sleep total 5s is above execution.device-timeout 3s"},
		{`["--sudo iptables-save"]`, []string{`platform.srv.channel="shell"`}, "channel_shell_sudo_refused", ": command 1 is a --sudo command"},
		{`["uptime", 'reload\r']`, nil, "channel_exec_declaration_refused", ": command 2 carries "},
		{`["uptime", 'reload` + strings.Repeat(`\r`, 21) + `']`, []string{`platform.srv.channel="shell"`}, "blind_return_out_of_range", `platform srv crun-commands: command 2 ends in 21 \r sequences; at most 20 blind returns`},
	} {
		_, err := Draft(context.Background(), cfg(tc.entries, tc.more...), operator, set(), opts, plantest.DraftedAt)
		if errorcodes.Of(err) != tc.code || !strings.Contains(err.Error(), tc.text) {
			t.Errorf("%s: %v, want %s containing %q", tc.entries, err, tc.code, tc.text)
		}
	}
}

// TestDraftReadsCrunCommandsReturns: a \r sequence at the end of a
// crun-commands entry is one more Enter, as at a commands file's line's end: a
// blind return and its flag; --literal sends the entry as written.
func TestDraftReadsCrunCommandsReturns(t *testing.T) {
	set := k03Set(t)
	for i := range set.Devices {
		set.Devices[i].Platform = "rtr"
	}
	cfg := testConfig(t, `platform.rtr.driver="cisco_ios"`, `platform.rtr.crun-commands=['copy a b\r', "show clock", 'reload\r\r', '\r', 'show \r x']`)
	opts := draftOptions(nil)
	opts.PlatformCommands, opts.Collection, opts.Transport = true, "crun", "native"
	draft, err := Draft(context.Background(), cfg, operator, set, opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	list := draft.PlatformCommands["rtr"]
	if want := []string{"copy a b", "show clock", "reload", "", `show \r x`}; !reflect.DeepEqual(list.Commands, want) {
		t.Errorf("commands %q, want %q", list.Commands, want)
	}
	if !reflect.DeepEqual(list.BlindReturns, []int{1, 0, 2, 1, 0}) || !reflect.DeepEqual(list.Blind, []bool{true, false, true, true, false}) {
		t.Errorf("returns %v, blind %v", list.BlindReturns, list.Blind)
	}
	opts.Literal = true
	draft, err = Draft(context.Background(), cfg, operator, set, opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if list := draft.PlatformCommands["rtr"]; list.Commands[0] != `copy a b\r` || len(list.BlindReturns) != 0 || len(list.Blind) != 0 {
		t.Errorf("literal: %+v", list)
	}
}

// TestDraftFixesTransportKindAndPort: the projection's transport is the
// selection kind and its port the effective port, non-zero for a device
// without one under a platform override; Telnet is gated.
func TestDraftFixesTransportKindAndPort(t *testing.T) {
	set := k03Set(t)
	draft, err := Draft(context.Background(), testConfig(t, "platform.generic.ssh-port=2222"), operator, set, draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if x := draft.Targets[0]; x.Device.Transport != "system" || x.Device.Port != 2222 {
		t.Fatalf("target=%+v", x.Device)
	}
	telnet := k03Set(t)
	telnet.Devices[0].Transport = "telnet"
	if _, err := Draft(context.Background(), testConfig(t), operator, telnet, draftOptions(plantest.Commands), plantest.DraftedAt); errorcodes.Of(err) != "telnet_not_allowed" {
		t.Fatalf("telnet gate: %v", err)
	}
	draft, err = Draft(context.Background(), testConfig(t, "security.allow-telnet=true"), operator, telnet, draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if x := draft.Targets[0]; x.Device.Transport != "telnet" || x.Device.Port != 23 {
		t.Fatalf("telnet target=%+v", x.Device)
	}
	if _, err := Draft(context.Background(), testConfig(t), operator, set, draftOptions(nil), plantest.DraftedAt); errorcodes.Of(err) != "activity_scope_empty" {
		t.Fatalf("no commands: %v", err)
	}
}

// TestHeaderAtDraftAndCommitted: the same key and job ID,
// the draft digest before preparation and the final digest after.
func TestHeaderAtDraftAndCommitted(t *testing.T) {
	draft, err := Draft(context.Background(), testConfig(t), operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	h, err := Header(draft, plantest.JobID, executionplan.ModeLive)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Validate(executionplan.Draft); err != nil {
		t.Fatal(err)
	}
	if err := h.Matches(&draft, executionplan.Draft); err != nil {
		t.Fatal(err)
	}
	if h.IdempotencyKey != plantest.JobID || h.JobID != plantest.JobID || h.Client.Hostname == "" || h.Client.PID == 0 || h.Priority != 0 || h.ExecutionDomain != "local" {
		t.Fatalf("header=%+v", h)
	}
	for i := range draft.Targets {
		draft.Targets[i].CredentialBindingID = plantest.GrantA
	}
	final, err := executionplan.Finalize(draft, plantest.FinalizedAt)
	if err != nil {
		t.Fatal(err)
	}
	c, err := CommitHeader(final, plantest.JobID, executionplan.ModeLive, executionplan.PackageReference{Protection: executionplan.ProtectionLocalPeer, Digest: executionplan.Sum([]byte("package"))})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(executionplan.Committed); err != nil {
		t.Fatal(err)
	}
	if err := c.Matches(&final, executionplan.Committed); err != nil {
		t.Fatal(err)
	}
	if c.PlanDigest != final.PlanDigest || c.PlanDigest == h.PlanDigest {
		t.Fatalf("commit header digest %s, final %s, draft %s", c.PlanDigest, final.PlanDigest, h.PlanDigest)
	}
}

// The interactive-prompt declarations reach the plan as given, a command
// with no declaration gets an empty list rather than null, and a pattern
// that does not compile is execution_plan_invalid at drafting, before any
// daemon call.
// TestDraftCarriesTheCommandFiles: the plan names each --cf by its base
// name in the order given, - for standard input, for the scoreboard; a job
// with none names none.
func TestDraftCarriesTheCommandFiles(t *testing.T) {
	cfg := testConfig(t)
	opts := draftOptions([]string{"show clock", "show users", "show version"})
	opts.CommandsFiles = []string{"/srv/lists/one.txt", "-", "two.txt"}
	draft, err := Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"one.txt", "-", "two.txt"}; !reflect.DeepEqual(draft.CommandsFiles, want) {
		t.Fatalf("commands_files %q, want %q", draft.CommandsFiles, want)
	}
	if draft, err = Draft(context.Background(), cfg, operator, k03Set(t), draftOptions([]string{"show clock"}), plantest.DraftedAt); err != nil || draft.CommandsFiles != nil {
		t.Fatalf("no --cf: %q %v", draft.CommandsFiles, err)
	}
}

func TestDraftCarriesTheDeclarations(t *testing.T) {
	cfg := testConfig(t)
	opts := draftOptions([]string{"copy running-config startup-config", "reload"})
	opts.Blind = []bool{false, true}
	opts.Expectations = [][]executionplan.Expectation{{{Pattern: `filename \[startup-config\]\?`, Response: ""}}, nil}
	draft, err := Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Blind) != 2 || draft.Blind[0] || !draft.Blind[1] {
		t.Errorf("blind %v, want [false true]", draft.Blind)
	}
	if len(draft.Expectations) != 2 || len(draft.Expectations[0]) != 1 || draft.Expectations[0][0].Pattern != `filename \[startup-config\]\?` || draft.Expectations[1] == nil || len(draft.Expectations[1]) != 0 {
		t.Errorf("expectations %v", draft.Expectations)
	}
	data, err := json.Marshal(draft)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"expectations":[[{"pattern":"filename \\[startup-config\\]\\?","response":""}],[]]`; !strings.Contains(string(data), want) {
		t.Errorf("plan JSON lacks %s:\n%s", want, data)
	}
	// The planner's copy is the plan's own: editing the options afterwards
	// does not reach it.
	opts.Expectations[0][0].Pattern = "("
	if draft.Expectations[0][0].Pattern == "(" {
		t.Error("the plan shares the caller's declaration list")
	}
	if _, err := Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt); err == nil || !strings.HasPrefix(err.Error(), "execution_plan_invalid: expectations: command 1 declaration 1: pattern \"(\"") {
		t.Errorf("uncompilable pattern: %v", err)
	}
}

// TestCheckFileNames covers the file-name collision rule: two devices whose
// file names are one are refused naming both; without the crop the same
// pair is two files; an address and a name never collide; a collection
// names its suffixed file.
func TestCheckFileNames(t *testing.T) {
	target := func(name string) executionplan.ExecutionTarget {
		return executionplan.ExecutionTarget{Device: executionplan.DeviceProjection{CanonicalName: name}}
	}
	pair := []executionplan.ExecutionTarget{target("core.example.net"), target("r1"), target("core.example.com")}
	err := checkFileNames(pair, true, nil)
	if errorcodes.Of(err) != "output_file_name_collision" || !strings.Contains(err.Error(), "core.example.net and core.example.com") || !strings.Contains(err.Error(), "output.core.txt") {
		t.Fatalf("the pair under the crop: %v", err)
	}
	if err := checkFileNames(pair, false, nil); err != nil {
		t.Fatalf("the pair without the crop: %v", err)
	}
	if err := checkFileNames([]executionplan.ExecutionTarget{target("10.1.2.3"), target("10-1-2-3.example.net")}, true, nil); errorcodes.Of(err) != "output_file_name_collision" {
		t.Fatalf("an address and a name that crops to its spelling are one file: %v", err)
	}
	if err := checkFileNames([]executionplan.ExecutionTarget{target("Core.example.net"), target("core.example.net")}, false, nil); errorcodes.Of(err) != "output_file_name_collision" {
		t.Fatalf("two spellings of one name are one file: %v", err)
	}
	// A collection names its own file, the suffix appended.
	err = checkFileNames(pair, true, &executionplan.CollectionSettings{Suffix: ".cfg"})
	if errorcodes.Of(err) != "output_file_name_collision" || !strings.Contains(err.Error(), "the file core.cfg;") {
		t.Fatalf("a collection's file: %v", err)
	}
}

// TestCheckCollectionInputs covers the refusal of a collection over the
// run's own --cf inputs (EXAMPLES chapter 79): a --cf folder that is the
// collection folder, by a link and with a suffix too; a --cf file that is a
// selected device's collection file, the suffix counted and a link
// followed; and what is kept: a file under no selected device's name, the
// name the suffix leaves free, a hard link elsewhere, standard input, and
// a collection folder not yet made.
func TestCheckCollectionInputs(t *testing.T) {
	dir := t.TempDir()
	coll := filepath.Join(dir, "coll")
	if err := os.Mkdir(coll, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"core-nyc-01", "core-nyc-02", "core-nyc-01.txt"} {
		if err := os.WriteFile(filepath.Join(coll, name), []byte("show clock\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link, file, hard := filepath.Join(dir, "link"), filepath.Join(dir, "file.txt"), filepath.Join(dir, "hard.txt")
	if err := os.Symlink("coll", link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("coll", "core-nyc-01"), file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(coll, "core-nyc-01"), hard); err != nil {
		t.Fatal(err)
	}
	targets := []executionplan.ExecutionTarget{{Device: executionplan.DeviceProjection{CanonicalName: "core-nyc-01.example.net"}}}
	collection := func(dir, suffix string) *executionplan.CollectionSettings {
		return &executionplan.CollectionSettings{Directory: dir, Word: "crun", Suffix: suffix}
	}
	for _, tc := range []struct {
		name           string
		paths, folders []string
		suffix, want   string
	}{
		{"the folder", []string{coll}, []string{coll}, "", "a --cf folder is the collection folder\n  " + coll + "\n  " + coll},
		{"the folder by a link", []string{"-", link}, []string{link}, "", "a --cf folder is the collection folder\n  " + link + "\n  " + coll},
		{"the folder with a suffix", []string{coll}, []string{coll}, ".txt", "a --cf folder is the collection folder\n  " + coll + "\n  " + coll},
		{"a device's file", []string{filepath.Join(coll, "core-nyc-01")}, nil, "", "a --cf file is the collection file of core-nyc-01.example.net\n  " + filepath.Join(coll, "core-nyc-01") + "\n  " + filepath.Join(coll, "core-nyc-01")},
		{"a device's file with its suffix", []string{filepath.Join(coll, "core-nyc-01.txt")}, nil, ".txt", "a --cf file is the collection file of core-nyc-01.example.net\n  " + filepath.Join(coll, "core-nyc-01.txt") + "\n  " + filepath.Join(coll, "core-nyc-01.txt")},
		{"a device's file by a link", []string{file}, nil, "", "a --cf file is the collection file of core-nyc-01.example.net\n  " + file + "\n  " + filepath.Join(coll, "core-nyc-01")},
		{"the name the suffix leaves free", []string{filepath.Join(coll, "core-nyc-01")}, nil, ".txt", ""},
		{"a file under no selected device's name", []string{filepath.Join(coll, "core-nyc-02")}, nil, "", ""},
		{"a hard link elsewhere", []string{hard}, nil, "", ""},
		{"standard input", []string{"-"}, nil, "", ""},
	} {
		err := checkCollectionInputs(targets, true, collection(coll, tc.suffix), tc.paths, tc.folders)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.name, err)
		case tc.want != "" && (errorcodes.Of(err) != "commands_file_in_collection" || err.Error() != "commands_file_in_collection: "+tc.want):
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if err := checkCollectionInputs(targets, true, collection(filepath.Join(dir, "absent"), ""), []string{coll}, []string{coll}); err != nil {
		t.Errorf("a collection folder not yet made: %v", err)
	}
}

// TestDraftPlatformCommands covers the platform command lists and the
// collection sub-block in the planner: with PlatformCommands and no command the
// plan carries each target platform's list and the digest covers it; a
// platform without a list refuses the draft naming it; with a command
// the lists are not consulted; Collection fills the output's sub-block
// from crun.directory (auto is <basedir>/crun), crun.file-mode, and the
// word, and a crun's alone turns output.NAME.txt off.
func TestDraftPlatformCommands(t *testing.T) {
	operator := credentials.Operator{Username: "netops", UID: 1000, PrimaryGID: 1000, Home: t.TempDir()}
	opts := draftOptions(nil)
	opts.PlatformCommands, opts.Collection = true, "crun"
	cfg := testConfig(t, `platform.generic.crun-commands=["show version", "show clock"]`, "crun.file-mode=\"0644\"")
	draft, err := Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Commands) != 0 || len(draft.PlatformCommands) != 1 || len(draft.PlatformCommands["generic"].Commands) != 2 {
		t.Fatalf("lists: commands %q platform_commands %+v", draft.Commands, draft.PlatformCommands)
	}
	if err := draft.Validate(executionplan.Draft); err != nil {
		t.Fatal(err)
	}
	c := draft.Output.Collection
	if c == nil || !strings.HasSuffix(c.Directory, "/crun") || c.Word != "crun" || draft.Configuration["crun.file-mode"] != "0644" {
		t.Fatalf("collection: %+v, crun.file-mode %v", c, draft.Configuration["crun.file-mode"])
	}
	if !strings.HasPrefix(c.Directory, "/") {
		t.Fatalf("the directory is not absolute: %s", c.Directory)
	}
	// generic has no built-in list: refused naming the platform and a device.
	_, err = Draft(context.Background(), testConfig(t), operator, k03Set(t), opts, plantest.DraftedAt)
	if errorcodes.Of(err) != "crun_platform_commands_missing" || !strings.Contains(err.Error(), "platform generic") || !strings.Contains(err.Error(), ", so Core-A cannot ") {
		t.Fatalf("a platform without a list: %v", err)
	}
	// With a command the lists are not consulted.
	with := draftOptions(plantest.Commands[:1])
	with.PlatformCommands = true
	draft, err = Draft(context.Background(), testConfig(t), operator, k03Set(t), with, plantest.DraftedAt)
	if err != nil || len(draft.PlatformCommands) != 0 || len(draft.Commands) != 1 || draft.Output.Collection != nil {
		t.Fatalf("with a command: %v %q %+v %+v", err, draft.Commands, draft.PlatformCommands, draft.Output.Collection)
	}
	// An explicit directory, relative to the working directory.
	cfg = testConfig(t, `platform.generic.crun-commands=["show version"]`, "crun.directory=\"configs\"")
	draft, err = Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt)
	if err != nil || !filepath.IsAbs(draft.Output.Collection.Directory) || filepath.Base(draft.Output.Collection.Directory) != "configs" {
		t.Fatalf("an explicit directory: %v %+v", err, draft.Output.Collection)
	}
	// A run's or a command's collection (--cd): the word carried, the
	// folder's output.NAME.txt kept as it is without one.
	for _, word := range []string{"run", "command"} {
		o := draftOptions(plantest.Commands[:1])
		o.ActivityType, o.Collection = word, word
		draft, err = Draft(context.Background(), cfg, operator, k03Set(t), o, plantest.DraftedAt)
		if err != nil || draft.Output.Collection == nil || draft.Output.Collection.Word != word || output.SkippedFiles(cfg, draft.Output.Crun()).OutputTxt {
			t.Fatalf("%s's collection: %v %+v", word, err, draft.Output.Collection)
		}
		if err := draft.Validate(executionplan.Draft); err != nil {
			t.Fatalf("%s's collection: %v", word, err)
		}
	}
}

// A target's channel is its platform's, resolved at planning: shell carried
// in the plan; exec over telnet refused naming both; exec on either SSH
// transport carried.
func TestTargetChannel(t *testing.T) {
	ssh := transportselect.Selection{Kind: transportselect.KindNative}
	system := transportselect.Selection{Kind: transportselect.KindSystem}
	telnet := transportselect.Selection{Kind: transportselect.KindTelnet}
	tables := map[string]map[string]any{"srv": {"driver": "linux", "channel": "exec"}}
	if c, err := targetChannel(platform.Resolve("linux_shell", tables), "r1", ssh); err != nil || c != platform.ChannelShell {
		t.Fatalf("linux_shell: %q %v", c, err)
	}
	if _, err := targetChannel(platform.Resolve("srv", tables), "srv1", telnet); errorcodes.Of(err) != "channel_exec_over_telnet" || !strings.Contains(err.Error(), "srv1: platform srv") || !strings.Contains(err.Error(), "telnet") {
		t.Fatalf("exec over telnet: %v", err)
	}
	if c, err := targetChannel(platform.Resolve("srv", tables), "srv1", ssh); err != nil || c != platform.ChannelExec {
		t.Fatalf("exec on native: %q %v", c, err)
	}
	if c, err := targetChannel(platform.Resolve("srv", tables), "srv1", system); err != nil || c != platform.ChannelExec {
		t.Fatalf("exec on system: %q %v", c, err)
	}
	draft, err := Draft(context.Background(), testConfig(t), operator, k03Set(t), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, tg := range draft.Targets {
		if tg.Channel != executionplan.ChannelShell {
			t.Fatalf("%s: channel %q", tg.TargetID, tg.Channel)
		}
	}
}

// The first exec target over the system transport checks the control-path
// root: one too long for a control socket is control_path_root_too_long,
// naming the root, its length, and the limit; a root of 73 bytes passes,
// and a shell platform's target does not check it.
func TestControlPathRootCheckedForExecOverSystem(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "base"), 0o700); err != nil {
		t.Fatal(err)
	}
	op := credentials.Operator{Username: "netops", UID: 1000, PrimaryGID: 1000, Home: home}
	long := "/" + strings.Repeat("r", osutil.MaxControlPathRoot)
	set := func() TargetSet {
		s := k03Set(t)
		for i := range s.Devices {
			s.Devices[i].Platform = "srv"
		}
		return s
	}
	exec := []string{`platform.srv.driver="linux"`, `platform.srv.channel="exec"`, `basedir="` + filepath.Join(home, "base") + `"`}
	_, err := Draft(context.Background(), testConfig(t, append(exec, `ssh.control-path-root="`+long+`"`)...), op, set(), draftOptions(plantest.Commands), plantest.DraftedAt)
	if errorcodes.Of(err) != "control_path_root_too_long" || !strings.Contains(err.Error(), long+" too long") || !strings.Contains(err.Error(), "\n  length 74 bytes\n  limit  73 bytes") {
		t.Fatalf("a root of 74 bytes: %v", err)
	}
	draft, err := Draft(context.Background(), testConfig(t, append(exec, `ssh.control-path-root="`+long[:73]+`"`)...), op, set(), draftOptions(plantest.Commands), plantest.DraftedAt)
	if err != nil || draft.Targets[0].Channel != executionplan.ChannelExec {
		t.Fatalf("a root of 73 bytes: %v", err)
	}
	shell := []string{`platform.srv.driver="linux"`, `platform.srv.channel="shell"`, `basedir="` + filepath.Join(home, "base") + `"`, `ssh.control-path-root="` + long + `"`}
	if _, err := Draft(context.Background(), testConfig(t, shell...), op, set(), draftOptions(plantest.Commands), plantest.DraftedAt); err != nil {
		t.Fatalf("a shell platform: %v", err)
	}
}
