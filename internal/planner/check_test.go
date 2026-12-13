package planner

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/dispatch"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/executionplan/plantest"
	"github.com/robert-patrick-texas/karvi/internal/capacity"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/internal/output"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// suffixTransform is a name transform that adds a domain to the name the
// lookup asks for.
const suffixTransform = `name-transform.lab.operations=[{op="add-suffix", suffix=".example.com"}]`

// checkDevice is an inventory row for a cisco_ios device on the native
// transport.
func checkDevice(t *testing.T, name string) inventory.Device {
	t.Helper()
	d := inventory.Device{Name: name, Platform: "cisco_ios", Transport: "native", Source: inventory.SourceRef{Name: "lab", Path: "/tmp/inv.csv", Line: 2, Digest: strings.Repeat("cd", 32)}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	d.TransportExplicit = true
	return d
}

// fakeDNS answers each name it holds with its IPv4 address, and any other
// name with NXDOMAIN. It records each name asked; lookups run in a pool.
type fakeDNS struct {
	mu      sync.Mutex
	answers map[string]string
	asked   map[string]bool
}

func newFakeDNS(answers map[string]string) *fakeDNS {
	return &fakeDNS{answers: answers, asked: map[string]bool{}}
}

func (f *fakeDNS) lookup(_ context.Context, network, host string) ([]netip.Addr, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked[host] = true
	addr, ok := f.answers[host]
	if !ok {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	if network != "ip4" {
		return nil, nil
	}
	return mustAddrs(addr), nil
}

// names are the names asked, sorted; nil for none.
func (f *fakeDNS) names() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Sorted(maps.Keys(f.asked))
}

// runDraft is what a run --no-daemon plans for set: the draft, then the
// daemon-authority targets prepared in this process and their evidence
// taken into the plan (app.planAndPackage).
func runDraft(t *testing.T, cfg configload.Snapshot, set TargetSet, opts AddressOptions) (executionplan.ExecutionPlan, error) {
	t.Helper()
	dopts := draftOptions(plantest.Commands)
	dopts.Address, dopts.Warn = opts, opts.Warn
	plan, err := Draft(context.Background(), cfg, operator, set, dopts, plantest.DraftedAt)
	if err != nil {
		return plan, err
	}
	evidence, err := resolver.PrepareDaemonWith(context.Background(), cfg, plan.Targets, *opts.Capabilities, opts.Lookup)
	if err != nil {
		return plan, err
	}
	return executionplan.IncorporatePreparation(plan, executionplan.PreparationEvidence{ExecutionEndpoint: executionplan.EndpointLocal, Addresses: evidence})
}

// TestCheckTargetsResolveAsTheDraft: each device comes back in the set's
// order as a run's plan holds it: the set's device with the platform the
// session uses, the address it reaches, and the port. The set holds a DNS
// name with an inventory port, a literal, a daemon-authority name and
// literal (prepared in this process, as run --no-daemon does), an unknown
// platform that falls back with its notice, and a client and a daemon name
// under a suffix transform. The transform changes the name looked up,
// never the device's name, which a run's session keys the store under. No
// literal is looked up, and the warnings are the draft's.
func TestCheckTargetsResolveAsTheDraft(t *testing.T) {
	cfg := testConfig(t, suffixTransform, "name.allow-daemon-resolution=true", `platform-resolution.on-unknown="warn"`)
	dns := checkDevice(t, "router3")
	dns.Port = 2222
	literal := checkDevice(t, "router1")
	literal.ManagementAddress = netip.MustParseAddr("192.0.2.11")
	daemonDNS := checkDevice(t, "router2") // daemon by the command line
	daemonLiteral := checkDevice(t, "router4")
	daemonLiteral.AddressAuthority = "daemon"
	daemonLiteral.ManagementAddress = netip.MustParseAddr("192.0.2.14")
	fallen := checkDevice(t, "router5")
	fallen.Platform = "c9999"
	clientSuffix := checkDevice(t, "router6")
	clientSuffix.NameTransform = "lab"
	daemonSuffix := checkDevice(t, "router7")
	daemonSuffix.NameTransform, daemonSuffix.AddressAuthority = "lab", "daemon"
	set := TargetSet{Devices: []inventory.Device{dns, literal, daemonDNS, daemonLiteral, fallen, clientSuffix, daemonSuffix}, Order: executionplan.OrderDefault}
	// The literals' names answer elsewhere, so a literal looked up shows.
	answers := map[string]string{"router3": "192.0.2.13", "router2": "192.0.2.12", "router5": "192.0.2.15", "router6.example.com": "192.0.2.16", "router7.example.com": "192.0.2.17", "router1": "198.51.100.1", "router4": "198.51.100.4"}

	fake := newFakeDNS(answers)
	var warned []string
	opts := AddressOptions{Capabilities: &dual, Lookup: fake.lookup, Overrides: map[string]string{"name:router2": "daemon"}, Warn: func(s string) { warned = append(warned, s) }}
	got, err := CheckTargets(context.Background(), cfg, set, opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		platform, address string
		port              int
	}{
		{"cisco_ios", "192.0.2.13", 2222},
		{"cisco_ios", "192.0.2.11", 22},
		{"cisco_ios", "192.0.2.12", 22},
		{"cisco_ios", "192.0.2.14", 22},
		{"generic", "192.0.2.15", 22},
		{"cisco_ios", "192.0.2.16", 22},
		{"cisco_ios", "192.0.2.17", 22},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d targets: %+v", len(got), got)
	}
	for i, w := range want {
		device := set.Devices[i]
		device.Platform = w.platform
		if g := got[i]; !reflect.DeepEqual(g.Device, device) || g.Address != netip.MustParseAddr(w.address) || g.Port != w.port {
			t.Errorf("target %d: %s %s %s:%d, want %s %s %s:%d", i, g.Device.CanonicalName, g.Device.Platform, g.Address, g.Port, device.CanonicalName, w.platform, w.address, w.port)
		}
	}
	if asked := fake.names(); !reflect.DeepEqual(asked, []string{"router2", "router3", "router5", "router6.example.com", "router7.example.com"}) {
		t.Errorf("looked up %v", asked)
	}
	if len(warned) != 1 || !strings.HasPrefix(warned[0], NoticePlatformUnknownFallback+": ") || !strings.HasSuffix(warned[0], ": router5") {
		t.Errorf("warnings %q", warned)
	}

	// A run's draft and preparation of the same set: the same name,
	// platform, address and port for each device, and the same warnings.
	var drafted []string
	opts.Lookup, opts.Warn = newFakeDNS(answers).lookup, func(s string) { drafted = append(drafted, s) }
	plan, err := runDraft(t, cfg, set, opts)
	if err != nil {
		t.Fatal(err)
	}
	for i, x := range plan.Targets {
		g := got[i]
		if x.Device.CanonicalName != g.Device.CanonicalName || x.Device.Platform != g.Device.Platform || x.AddressPlan.Selected != g.Address || int(x.Device.Port) != g.Port {
			t.Errorf("target %d: the run has %s %s %s:%d, the check %s %s %s:%d", i, x.Device.CanonicalName, x.Device.Platform, x.AddressPlan.Selected, x.Device.Port, g.Device.CanonicalName, g.Device.Platform, g.Address, g.Port)
		}
	}
	if !reflect.DeepEqual(drafted, warned) {
		t.Errorf("the run warned %q, the check %q", drafted, warned)
	}
}

// oneGrant hands every target the same grant.
type oneGrant struct {
	g credentialpackage.CredentialGrant
}

func (o oneGrant) ForTarget(string) (credentialpackage.CredentialGrant, bool) { return o.g, true }

// TestRunSessionKeysTheStoreUnderTheSetName proves which name a run's
// session keys the host-key store under: a run's executor takes router1's
// target from its draft, under a suffix transform, to a fake device, and
// accept-new writes the device's key under [router1]:PORT, not the
// transformed name. That is hostkey.Identity of the check target's
// CanonicalName and Port.
func TestRunSessionKeysTheStoreUnderTheSetName(t *testing.T) {
	srv, err := fakedevice.Start(fakedevice.Options{StartPrivileged: true, Username: "u", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	dir := t.TempDir()
	// accept-new makes the store's folder 0700; t.TempDir's mode follows
	// the umask, which may let the group write it.
	store := filepath.Join(dir, "trust", "known_hosts")
	cfg := testConfig(t, suffixTransform, `ssh.host-key-policy="accept-new"`, fmt.Sprintf("ssh.known-hosts-file=%q", store))
	d := checkDevice(t, "router1")
	d.NameTransform = "lab"
	d.Port = uint16(srv.Port())
	set := TargetSet{Devices: []inventory.Device{d}, Order: executionplan.OrderDefault}
	opts := AddressOptions{Capabilities: &dual, Lookup: newFakeDNS(map[string]string{"router1.example.com": "127.0.0.1"}).lookup}
	checks, err := CheckTargets(context.Background(), cfg, set, opts)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := runDraft(t, cfg, set, opts)
	if err != nil {
		t.Fatal(err)
	}

	capMgr, err := capacity.New(filepath.Join(dir, "capacity"), "", "", plantest.JobID, 4, nil)
	if err != nil {
		t.Fatal(err)
	}
	job, err := output.Create(output.Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: plantest.JobID})
	if err != nil {
		t.Fatal(err)
	}
	defer job.Close()
	grant := credentialpackage.CredentialGrant{CredentialID: plantest.GrantA, Method: credentialpackage.MethodEmbeddedSecret, Username: credentials.NewSecretString("u"), Password: credentials.NewSecretString("p"), Policy: "default", Backend: "env", MatchedOn: credentials.Match{Category: "operator", SafeValue: "netops"}}
	// The native transport reads none of the system transport's options.
	e := executor.New(executor.Options{
		Config: cfg, Operator: operator, ActivityID: plantest.JobID, ActivityType: "run", Kind: "run",
		Commands: []string{"show clock"}, DispatchOrder: executionplan.OrderDefault, Grants: oneGrant{grant}, Protection: "local-peer",
		Capacity: capMgr, Store: job, Home: operator.Home,
	})
	target := plan.Targets[0]
	res := e.Execute(context.Background(), dispatch.Task{Key: target.TargetID, Position: 1, Value: executor.Work{Target: target, QueuedAt: time.Now()}}, dispatch.Context{Mode: executionplan.DispatchSerial, ScopePosition: 1, DesiredWidth: 1, EffectiveInflight: 1})
	if !res.Success {
		t.Fatalf("the run's session failed: %s", res.ErrorCode)
	}
	data, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(data))
	want := fmt.Sprintf("[router1]:%d", srv.Port())
	if len(fields) < 3 || fields[0] != want {
		t.Fatalf("the session stored %q, want the host field %s", data, want)
	}
	if id := hostkey.Identity(checks[0].Device.CanonicalName, checks[0].Port); id != want || checks[0].Address != netip.MustParseAddr("127.0.0.1") {
		t.Fatalf("the check keys %s at %s, the session %s", id, checks[0].Address, want)
	}
}

// TestCheckTargetsRefuseTheWholeSet: a device that does not resolve
// refuses the whole set with the draft's code and message, as a run's
// draft and preparation refuse it: a client lookup, a daemon-authority
// lookup made in this process, an unknown platform, and the gate. The gate
// refuses a daemon-authority device, from the inventory or the command
// line, while name.allow-daemon-resolution is false. The platform and the
// gate refuse before any lookup.
func TestCheckTargetsRefuseTheWholeSet(t *testing.T) {
	allowed, gated := testConfig(t, "name.allow-daemon-resolution=true"), testConfig(t)
	three := func() TargetSet {
		return TargetSet{Devices: []inventory.Device{checkDevice(t, "router1"), checkDevice(t, "router2"), checkDevice(t, "router3")}, Order: executionplan.OrderDefault}
	}
	daemon := three()
	daemon.Devices[1].AddressAuthority = "daemon"
	unknown := three()
	unknown.Devices[2].Platform = "c9999"
	// router2 has no answer.
	answers := map[string]string{"router1": "192.0.2.1", "router3": "192.0.2.3"}
	for _, tc := range []struct {
		name, code string
		cfg        configload.Snapshot
		set        TargetSet
		overrides  map[string]string
		asked      []string
	}{
		{"client lookup", "dns_nxdomain", allowed, three(), nil, []string{"router1", "router2", "router3"}},
		{"daemon lookup", "dns_nxdomain", allowed, daemon, nil, []string{"router1", "router2", "router3"}},
		{"unknown platform", "platform_unknown", allowed, unknown, nil, nil},
		{"gate, inventory", "daemon_resolution_not_allowed", gated, daemon, nil, nil},
		{"gate, command line", "daemon_resolution_not_allowed", gated, three(), map[string]string{"name:router2": "daemon"}, nil},
	} {
		fake := newFakeDNS(answers)
		got, err := CheckTargets(context.Background(), tc.cfg, tc.set, AddressOptions{Capabilities: &dual, Lookup: fake.lookup, Overrides: tc.overrides})
		if got != nil || errorcodes.Of(err) != tc.code {
			t.Errorf("%s: targets %+v, err %v", tc.name, got, err)
			continue
		}
		if asked := fake.names(); !reflect.DeepEqual(asked, tc.asked) {
			t.Errorf("%s: looked up %v", tc.name, asked)
		}
		_, runErr := runDraft(t, tc.cfg, tc.set, AddressOptions{Capabilities: &dual, Lookup: newFakeDNS(answers).lookup, Overrides: tc.overrides})
		if runErr == nil || runErr.Error() != err.Error() || errorcodes.ExitFor(err, 1) != errorcodes.ExitFor(runErr, 1) {
			t.Errorf("%s: the check refused %v, the run %v", tc.name, err, runErr)
		}
	}
}

// TestCheckTargetsCredentialViewIsTheRuns: each check target's Credential
// is the device a run's credential lookup is given: its name, site, groups
// and credkeyref; the address the run reaches, which address-cidr rules
// match; the set platform, which the maps match (blank for a platform not
// set or fallen back); and the platform used, which the fallback reads. A
// daemon-authority device's address is the one this process prepares.
func TestCheckTargetsCredentialViewIsTheRuns(t *testing.T) {
	cfg := testConfig(t, `platform-resolution.on-unknown="warn"`, `platform-resolution.default="cisco_ios"`, "name.allow-daemon-resolution=true")
	dns := checkDevice(t, "router3")
	dns.Site, dns.Groups, dns.CredKeyRef = "austin", []string{"core"}, "core-admin"
	literal := checkDevice(t, "router1")
	literal.ManagementAddress = netip.MustParseAddr("192.0.2.11")
	notSet := checkDevice(t, "router8")
	notSet.Platform = ""
	fallen := checkDevice(t, "router5")
	fallen.Platform = "c9999"
	daemon := checkDevice(t, "router2") // daemon by the command line
	set := TargetSet{Devices: []inventory.Device{dns, literal, notSet, fallen, daemon}, Order: executionplan.OrderDefault}
	answers := map[string]string{"router3": "192.0.2.13", "router8": "192.0.2.18", "router5": "192.0.2.15", "router2": "192.0.2.12"}
	overrides := map[string]string{"name:router2": "daemon"}
	checks, err := CheckTargets(context.Background(), cfg, set, AddressOptions{Capabilities: &dual, Lookup: newFakeDNS(answers).lookup, Overrides: overrides})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := runDraft(t, cfg, set, AddressOptions{Capabilities: &dual, Lookup: newFakeDNS(answers).lookup, Overrides: overrides})
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewCredentialPlanner(cfg, operator, set.Devices, plantest.DraftedAt, CredentialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	var mu sync.Mutex
	run := map[string]inventory.Device{}
	p.resolver = resolverFunc(func(_ context.Context, _ credentials.Operator, d inventory.Device) (credentials.Resolved, error) {
		mu.Lock()
		defer mu.Unlock()
		run[d.ID] = d
		return credentials.Resolved{}, errors.New("recorded")
	})
	_ = p.Resolve(context.Background(), plan)

	// view is what the lookup reads of a device.
	view := func(d inventory.Device) string {
		return fmt.Sprintf("%s %s site=%s groups=%v credkeyref=%s platform=%q used=%q", d.CanonicalName, d.ManagementAddress, d.Site, d.Groups, d.CredKeyRef, d.Platform, d.PlatformUsed)
	}
	want := []string{
		`router3 192.0.2.13 site=austin groups=[core] credkeyref=core-admin platform="cisco_ios" used="cisco_ios"`,
		`router1 192.0.2.11 site= groups=[] credkeyref= platform="cisco_ios" used="cisco_ios"`,
		`router8 192.0.2.18 site= groups=[] credkeyref= platform="" used="cisco_ios"`,
		`router5 192.0.2.15 site= groups=[] credkeyref= platform="" used="generic"`,
		`router2 192.0.2.12 site= groups=[] credkeyref= platform="cisco_ios" used="cisco_ios"`,
	}
	if len(checks) != len(want) || len(run) != len(want) {
		t.Fatalf("%d check targets, %d resolved in the run", len(checks), len(run))
	}
	for i, c := range checks {
		if got := view(c.Credential); got != want[i] || got != view(run[c.Device.ID]) {
			t.Errorf("target %d: the check's view\n%s\nthe run's\n%s\nwant\n%s", i, got, view(run[c.Device.ID]), want[i])
		}
	}
}

// TestParallelWorkers: the configured dispatch.parallel-workers wins; 0
// (not set) gives the CPU count; the result is at least 1. A run's draft
// takes the same width.
func TestParallelWorkers(t *testing.T) {
	for _, tc := range []struct {
		sets       []string
		cpus, want int
	}{
		{nil, 6, 6},
		{[]string{"dispatch.parallel-workers=0"}, 6, 6},
		{[]string{"dispatch.parallel-workers=3"}, 6, 3},
		{[]string{"dispatch.parallel-workers=12"}, 6, 12},
		{nil, 0, 1},
	} {
		cfg := testConfig(t, tc.sets...)
		if got := ParallelWorkers(cfg, tc.cpus); got != tc.want {
			t.Errorf("sets %v, cpus %d: %d, want %d", tc.sets, tc.cpus, got, tc.want)
		}
		if tc.cpus == 0 {
			continue
		}
		opts := draftOptions(plantest.Commands)
		opts.CPUs = tc.cpus
		draft, err := Draft(context.Background(), cfg, operator, k03Set(t), opts, plantest.DraftedAt)
		if err != nil {
			t.Fatal(err)
		}
		if draft.Dispatch.Width != tc.want {
			t.Errorf("sets %v, cpus %d: the draft's width %d, want %d", tc.sets, tc.cpus, draft.Dispatch.Width, tc.want)
		}
	}
}
