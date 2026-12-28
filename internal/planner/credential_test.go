package planner

import (
	"context"
	"encoding/json"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/executionplan/plantest"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/canary"
	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/secrets"
	"github.com/robert-patrick-texas/karvi/internal/termline"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// fakeBackend answers every device with one account, records what it was
// asked, and can leave named devices unfound: its answer depends on the
// device, so it is device-keyed and asked for each.
type fakeBackend struct {
	password string
	enable   string
	missing  map[string]bool
	calls    int32
	match    func(inventory.Device) credentials.Match
}

func (b *fakeBackend) Name() string                  { return "fake" }
func (b *fakeBackend) Mode() credentials.BackendMode { return credentials.DeviceKeyed }
func (b *fakeBackend) Resolve(_ context.Context, req credentials.ResolveRequest) credentials.BackendResult {
	atomic.AddInt32(&b.calls, 1)
	if b.missing[req.Device.CanonicalName] {
		return credentials.BackendResult{Outcome: credentials.NotFound}
	}
	match := credentials.Match{Category: "operator", SafeValue: req.Operator.Username, Source: "fake"}
	if b.match != nil {
		match = b.match(req.Device)
	}
	return credentials.BackendResult{Outcome: credentials.Success, Credential: credentials.Credential{Material: secrets.NewMaterial("svc", b.password, b.enable), Backend: "fake", Policy: req.Policy, MatchedOn: match}}
}

// fakeInput is an operator whose environment holds NETUSER and whose
// terminal answers every prompt with one password, counting the prompts.
type fakeInput struct {
	prompts []string
	noEnv   bool
	// reply, when set, answers in place of the one password: an empty
	// answer, or a prompt ended by Ctrl-C or Ctrl-D.
	reply func(field string) (string, error)
}

func (f *fakeInput) LookupEnv(name string) (string, bool) {
	if name == "NETUSER" && !f.noEnv {
		return "typed", true
	}
	return "", false
}

func (f *fakeInput) Prompt(_ context.Context, req credentialbackend.PromptRequest) (string, error) {
	f.prompts = append(f.prompts, req.Label()+" for "+req.Target)
	if f.reply != nil {
		return f.reply(req.Field)
	}
	return "pw-" + req.Field, nil
}

func newResolver(t *testing.T, cfg configload.Snapshot, backend *fakeBackend) *credentialbackend.Resolver {
	t.Helper()
	r, err := credentialbackend.New(cfg, operator, nil)
	if err != nil {
		t.Fatal(err)
	}
	if backend != nil {
		r.RegisterBackend("fake", backend)
	}
	return r
}

func direct(name string) inventory.Device {
	d := inventory.Direct(name, "generic", "system", 0)
	d.TransportExplicit = true
	return d
}

func planFor(t *testing.T, cfg configload.Snapshot, devices []inventory.Device, overrides map[string]string) executionplan.ExecutionPlan {
	t.Helper()
	opts := draftOptions(plantest.Commands)
	opts.Address.Overrides = overrides
	draft, err := Draft(context.Background(), cfg, operator, TargetSet{Devices: devices, Order: executionplan.OrderDefault}, opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	return draft
}

func finish(t *testing.T, p *CredentialPlanner, plan executionplan.ExecutionPlan) (executionplan.ExecutionPlan, executionplan.PublicJobHeader, credentialpackage.CredentialPackage) {
	t.Helper()
	bound, err := p.Bind(plan)
	if err != nil {
		t.Fatal(err)
	}
	final, err := executionplan.Finalize(bound, plantest.FinalizedAt)
	if err != nil {
		t.Fatal(err)
	}
	header, err := Header(final, plantest.JobID, executionplan.ModeLive)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := p.Package(final, header, "daemon:ops01:1000", "ops01", plantest.FinalizedAt)
	if err != nil {
		t.Fatal(err)
	}
	ref, projection, err := PackageReference(pkg)
	if err != nil {
		t.Fatal(err)
	}
	commit, err := CommitHeader(final, plantest.JobID, executionplan.ModeLive, ref)
	if err != nil {
		t.Fatal(err)
	}
	if err := commit.Validate(executionplan.Committed); err != nil {
		t.Fatal(err)
	}
	if err := pkg.Validate(&final, commit, "daemon:ops01:1000", plantest.FinalizedAt); err != nil {
		t.Fatal(err)
	}
	if projection.PackageDigest != ref.Digest || len(projection.Bindings) != len(final.Targets) {
		t.Fatalf("projection=%+v ref=%+v", projection, ref)
	}
	return final, commit, pkg
}

// TestSharedAccountGivesOneGrant: three targets sharing an
// account give one grant and three bindings; the same account over Telnet
// gives a second grant; the package validates against the final plan and
// commit header with the audience; the canary harness finds no secret
// byte in any sink of the planner's package.
func TestSharedAccountGivesOneGrant(t *testing.T) {
	seed := canarytest.Seed(t)
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`, "security.allow-telnet=true")
	backend := &fakeBackend{password: seed.Raw}
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.0.3"), direct("10.0.0.4")}
	devices[3].Transport = "telnet"
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend)})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	if p.Grants() != 2 || backend.calls != 4 {
		t.Fatalf("grants=%d calls=%d", p.Grants(), backend.calls)
	}
	final, _, pkg := finish(t, p, plan)
	ssh, telnet := pkg.Grants[0], pkg.Grants[1]
	if len(ssh.Scope.TargetIDs) != 3 || ssh.Scope.Transports[0] != "system" || ssh.Scope.Ports[0] != 22 || len(telnet.Scope.TargetIDs) != 1 || telnet.Scope.Transports[0] != "telnet" || telnet.Scope.Ports[0] != 23 || !ssh.Equivalent(telnet) {
		t.Fatalf("grants: %+v %+v", ssh.Scope, telnet.Scope)
	}
	if ssh.NotBefore != plantest.DraftedAt || ssh.NotAfter != plantest.DraftedAt.Add(credentialpackage.MaxGrantLifetime) || pkg.ExpiresAt != plantest.FinalizedAt.Add(credentialpackage.MaxPackageWindow) {
		t.Fatalf("windows: %v %v %v", ssh.NotBefore, ssh.NotAfter, pkg.ExpiresAt)
	}
	for _, x := range final.Targets {
		g, ok := pkg.GrantForTarget(x.TargetID)
		if !ok || g.CredentialID != x.CredentialBindingID {
			t.Fatalf("%s: grant %v bound %s", x.TargetID, ok, x.CredentialBindingID)
		}
	}
	canarytest.Exercise(t, pkg, canary.Refusing, seed)
	canarytest.Exercise(t, struct {
		P credentialpackage.CredentialPackage
	}{pkg}, canary.Refusing, seed)
	p.Destroy()
	if pkg.Grants[0].Password.IsSet() {
		t.Fatal("destroyed grant still reads")
	}
}

// TestDifferentMatchLinesGiveSeparateGrants: equal secrets under different
// match lines are different grants.
func TestDifferentMatchLinesGiveSeparateGrants(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`)
	backend := &fakeBackend{password: "same", match: func(d inventory.Device) credentials.Match {
		return credentials.Match{Category: "device", Pattern: d.CanonicalName[:strings.LastIndex(d.CanonicalName, ".")] + ".*", Source: "fake"}
	}}
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.1.1")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend)})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	_, _, pkg := finish(t, p, plan)
	if len(pkg.Grants) != 2 || !pkg.Grants[0].Equivalent(pkg.Grants[1]) || pkg.Grants[0].MatchedOn == pkg.Grants[1].MatchedOn {
		t.Fatalf("grants=%d", len(pkg.Grants))
	}
}

// TestPromptOnceForThreeTargets: the built-in fallback asks once and every
// later target reuses the answer; the prompt names the count.
func TestPromptOnceForThreeTargets(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=[]`, "creds.interactive-prompt=true")
	input := &fakeInput{}
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.0.3")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, nil), Input: input})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	if len(input.prompts) != 1 || input.prompts[0] != "Password for 3 targets" {
		t.Fatalf("prompts=%v", input.prompts)
	}
	_, _, pkg := finish(t, p, plan)
	if len(pkg.Grants) != 1 || len(pkg.Grants[0].Scope.TargetIDs) != 3 || pkg.Grants[0].Backend != "interactive-tty" {
		t.Fatalf("grants=%+v", pkg.Grants[0].Scope)
	}
	// A single target is prompted by name, as today.
	one := &fakeInput{}
	p1, _ := NewCredentialPlanner(cfg, operator, devices[:1], plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, nil), Input: one})
	defer p1.Destroy()
	if err := p1.Resolve(context.Background(), planFor(t, cfg, devices[:1], nil)); err != nil || len(one.prompts) != 1 || one.prompts[0] != "Password for 10.0.0.1" {
		t.Fatalf("prompts=%v err=%v", one.prompts, err)
	}
}

// TestOneOffForEveryTarget: under creds.source = "env" one answer serves
// every target, in one grant under the policy one-off; under a file with no
// row for one target of two, the run is refused and names it.
func TestOneOffForEveryTarget(t *testing.T) {
	once := filepath.Join(t.TempDir(), "once.csv")
	if err := os.WriteFile(once, []byte("device_name,username,password\n10.0.0.1,svc,pw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	op := operator
	op.UID = os.Getuid()
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2")}
	resolve := func(source string, input *fakeInput) (*CredentialPlanner, executionplan.ExecutionPlan, error) {
		t.Helper()
		cfg := testConfig(t, "creds.source="+source)
		p, err := NewCredentialPlanner(cfg, op, devices, plantest.DraftedAt, CredentialOptions{Input: input})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Destroy)
		plan := planFor(t, cfg, devices, nil)
		return p, plan, p.Resolve(context.Background(), plan)
	}
	input := &fakeInput{noEnv: true}
	p, plan, err := resolve("env", input)
	if err != nil || strings.Join(input.prompts, ", ") != "Username for 2 targets, Password for 2 targets" {
		t.Fatalf("prompts=%v err=%v", input.prompts, err)
	}
	if _, _, pkg := finish(t, p, plan); len(pkg.Grants) != 1 || len(pkg.Grants[0].Scope.TargetIDs) != 2 || pkg.Grants[0].Policy != credentialbackend.PolicyOneOff {
		t.Fatalf("grants=%d", len(pkg.Grants))
	}
	input = &fakeInput{}
	if _, _, err := resolve(once, input); errorcodes.Of(err) != "credential_csv_unmatched" || !strings.Contains(errorcodes.Message(err), "1 of 2 targets failed credential resolution: 10.0.0.2 (no row of "+once+" matches)") || len(input.prompts) != 0 {
		t.Fatalf("prompts=%v err=%v", input.prompts, err)
	}
}

// TestPromptStopsTheRun: no job runs without the credential a prompt asks
// for, so Ctrl-C at the prompt is credential_prompt_interrupted (exit 113),
// Ctrl-D on an empty line credential_prompt_unavailable, and an empty
// answer the field's missing code; each is asked once for three targets,
// the targets resolving beside the first are not asked again, and no
// later prompt follows the one left unanswered.
func TestPromptStopsTheRun(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=[]`, "creds.interactive-prompt=true")
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.0.3")}
	plan := planFor(t, cfg, devices, nil)
	for _, c := range []struct {
		name  string
		noEnv bool
		reply func(string) (string, error)
		code  string
		exit  int
		asked string
	}{
		{"Ctrl-C at the username", true, func(string) (string, error) { return "", termline.ErrInterrupt }, "credential_prompt_interrupted", exitcode.ExitCancelled, "Username for 3 targets"},
		{"Ctrl-C at the password", false, func(string) (string, error) { return "", termline.ErrInterrupt }, "credential_prompt_interrupted", exitcode.ExitCancelled, "Password for 3 targets"},
		{"Ctrl-D at the username", true, func(string) (string, error) { return "", io.EOF }, "credential_prompt_unavailable", exitcode.ExitCredentialResolutionError, "Username for 3 targets"},
		{"an empty username", true, func(string) (string, error) { return "", nil }, "credential_username_missing", exitcode.ExitCredentialResolutionError, "Username for 3 targets"},
		{"an empty password", false, func(string) (string, error) { return "", nil }, "credential_password_missing", exitcode.ExitCredentialResolutionError, "Password for 3 targets"},
	} {
		input := &fakeInput{noEnv: c.noEnv, reply: c.reply}
		p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, nil), Input: input})
		if err != nil {
			t.Fatal(err)
		}
		err = p.Resolve(context.Background(), plan)
		p.Destroy()
		if errorcodes.Of(err) != c.code || errorcodes.ExitAt(err, "credential_resolution_failed") != c.exit {
			t.Errorf("%s: %v (exit %d)", c.name, err, errorcodes.ExitAt(err, "credential_resolution_failed"))
		}
		if len(input.prompts) != 1 || input.prompts[0] != c.asked {
			t.Errorf("%s: prompts %q, want one: %s", c.name, input.prompts, c.asked)
		}
	}
}

// TestDaemonAuthorityBindsThePolicyOfTheDaemonAddress: an address-cidr rule
// sees the daemon-selected address after the evidence is incorporated, not
// the hint or the query name.
func TestDaemonAuthorityBindsThePolicyOfTheDaemonAddress(t *testing.T) {
	dir := t.TempDir()
	toml := "name.allow-daemon-resolution = true\ncreds.backend-sequence = [\"fake\"]\n[credential-backend.fake]\ntype = \"env\"\n[credential-policy.branch]\nbackend-sequence = [\"fake\"]\n[[credential-policy-map]]\npolicy = \"branch\"\naddress-cidr = \"198.51.100.0/24\"\n[[credential-policy-map]]\npolicy = \"default\"\nname = \"*\"\n"
	path := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(path, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: []string{path}, HomeDir: dir, SkipAuto: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	backend := &fakeBackend{password: "p"}
	devices := []inventory.Device{direct("10.0.0.1"), direct("branch.example")}
	overrides := map[string]string{"name:branch.example": "daemon"}
	draft := planFor(t, cfg, devices, overrides)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend)})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	// Phase one: the client-authority target only.
	if err := p.Resolve(context.Background(), draft); err != nil {
		t.Fatal(err)
	}
	if backend.calls != 1 || p.Grants() != 1 {
		t.Fatalf("phase one: calls=%d grants=%d", backend.calls, p.Grants())
	}
	if _, err := p.Bind(draft); errorcodes.Of(err) != "credential_resolution_failed" {
		t.Fatalf("binding before the daemon target resolved: %v", err)
	}
	lookup := func(_ context.Context, _, host string) ([]netip.Addr, error) { return mustAddrs("198.51.100.7"), nil }
	evidence, err := resolver.PrepareDaemonWith(context.Background(), cfg, draft.Targets, dual, lookup)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := executionplan.IncorporatePreparation(draft, executionplan.PreparationEvidence{ExecutionEndpoint: executionplan.EndpointLocal, PreparationID: plantest.PreparationID, PreparationDigest: executionplan.Sum([]byte("p")), PreparedAt: plantest.PreparedAt, Addresses: evidence})
	if err != nil {
		t.Fatal(err)
	}
	// Phase two: the daemon-authority target, with the daemon's address.
	if err := p.Resolve(context.Background(), prepared); err != nil {
		t.Fatal(err)
	}
	if backend.calls != 2 || p.Grants() != 2 {
		t.Fatalf("phase two: calls=%d grants=%d", backend.calls, p.Grants())
	}
	_, _, pkg := finish(t, p, prepared)
	g, _ := pkg.GrantForTarget("name:branch.example")
	if g.Policy != "branch" {
		t.Fatalf("daemon target bound policy %q, want branch (address 198.51.100.7)", g.Policy)
	}
	if g, _ := pkg.GrantForTarget("name:10.0.0.1"); g.Policy != "default" {
		t.Fatalf("client target bound policy %q", g.Policy)
	}
}

// TestCredentialFailureAbortsWithTheTargetList: any failure aborts and
// names the bounded target list.
func TestCredentialFailureAbortsWithTheTargetList(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`, "creds.interactive-prompt=false")
	backend := &fakeBackend{password: "p", missing: map[string]bool{"10.0.0.2": true}}
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.0.3")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend), Input: &fakeInput{noEnv: true}})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	err = p.Resolve(context.Background(), plan)
	if errorcodes.Of(err) != "credential_username_missing" || !strings.Contains(err.Error(), "1 of 3 targets failed credential resolution: 10.0.0.2 (") {
		t.Fatalf("err=%v", err)
	}
	if p.Grants() != 0 {
		t.Fatalf("grants kept after an abort: %d", p.Grants())
	}
}

// TestBindingReportsTheGrantProjection: Binding
// names a bound target's credential ID with the grant's safe projection
// and reports false for a target Resolve has not bound.
func TestBindingReportsTheGrantProjection(t *testing.T) {
	seed := canarytest.Seed(t)
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`)
	backend := &fakeBackend{password: seed.Raw}
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend)})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if _, _, ok := p.Binding(plan.Targets[0].TargetID); ok {
		t.Fatal("bound before Resolve")
	}
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	id, grant, ok := p.Binding(plan.Targets[0].TargetID)
	if !ok || id == "" || grant.CredentialID != id || grant.DeviceUsername != "svc" || grant.Backend != "fake" || grant.MatchedOn.Category != "operator" {
		t.Fatalf("binding: ok=%t id=%q grant=%+v", ok, id, grant)
	}
	if id2, _, ok := p.Binding(plan.Targets[1].TargetID); !ok || id2 != id {
		t.Fatalf("the shared account gives one grant: %q %q", id, id2)
	}
	if _, _, ok := p.Binding("name:unbound"); ok {
		t.Fatal("an unknown target reports a binding")
	}
	if b, _ := json.Marshal(grant); canary.Found(b, seed) {
		t.Fatal("the projection carries the secret")
	}
}

// TestCloginrcLineSharedByDevicesGivesOneGrant (formerly three grants for
// three devices): .cloginrc evidence no
// longer echoes the device, so devices that take one password line and one
// user line share one grant. A device whose user line differs keeps its own
// grant, since the planner compares the secrets, the username among them.
func TestCloginrcLineSharedByDevicesGivesOneGrant(t *testing.T) {
	home := t.TempDir()
	rc := filepath.Join(home, "cloginrc")
	body := "add user sw-bos-* {svc.bos}\nadd user * {svc.all}\nadd password sw-* {shared-pass}\n"
	if err := os.WriteFile(rc, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	me := operator
	me.UID, me.Home = os.Getuid(), home
	cfg := testConfig(t, `credential-backend.rancid.type="cloginrc"`, `credential-backend.rancid.path="`+rc+`"`, `creds.backend-sequence=["rancid"]`)
	devices := []inventory.Device{}
	for i, n := range []string{"sw-nyc-01", "sw-nyc-02", "sw-nyc-03", "sw-bos-01"} {
		d := inventory.Device{Name: n, Platform: "generic", Transport: "system", TransportExplicit: true, ManagementAddress: netip.MustParseAddr("10.0.0." + strconv.Itoa(i+1)), Source: inventory.SourceRef{Name: "inv", Path: "/tmp/inv.csv", Line: i + 2, Digest: strings.Repeat("ab", 32)}}
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
		devices = append(devices, d)
	}
	plan := planFor(t, cfg, devices, nil)
	r, err := credentialbackend.New(cfg, me, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewCredentialPlanner(cfg, me, devices, plantest.DraftedAt, CredentialOptions{Resolver: r})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	_, _, pkg := finish(t, p, plan)
	if len(pkg.Grants) != 2 {
		t.Fatalf("grants=%d, want 2 (three devices on one line, one on its own user line)", len(pkg.Grants))
	}
	nyc, bos := pkg.Grants[0], pkg.Grants[1]
	name := func(g credentialpackage.CredentialGrant) string {
		var u string
		_ = g.Username.WithBytes(func(b []byte) error { u = string(b); return nil })
		return u
	}
	if len(nyc.Scope.TargetIDs) != 3 || len(bos.Scope.TargetIDs) != 1 || name(nyc) != "svc.all" || name(bos) != "svc.bos" {
		t.Fatalf("scopes: %+v %s, %+v %s", nyc.Scope.TargetIDs, name(nyc), bos.Scope.TargetIDs, name(bos))
	}
	// The password line is the evidence for both; neither names a device.
	if nyc.MatchedOn != bos.MatchedOn || nyc.MatchedOn.SafeValue != "" || nyc.MatchedOn.Pattern != "sw-*" || nyc.MatchedOn.Line != 3 {
		t.Fatalf("evidence: %+v %+v", nyc.MatchedOn, bos.MatchedOn)
	}
}

// TestCredentialCSVRowSharedByDevicesGivesOneGrant goes through the planner
// with the real csv backend: devices that take one row
// share one grant, whose evidence carries the row's credkey and survives the
// package's wire form; a device on another row keeps its own grant.
func TestCredentialCSVRowSharedByDevicesGivesOneGrant(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "credentials.csv")
	body := "device_name,credkey,username,password\nsw-bos-*,bos,svc.bos,bos-pass\nsw-*,,svc.all,shared-pass\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	me := operator
	me.UID, me.Home = os.Getuid(), home
	cfg := testConfig(t, `credential-backend.creds.type="csv"`, `credential-backend.creds.scope="user"`, `credential-backend.creds.path="`+file+`"`, `creds.backend-sequence=["creds"]`)
	devices := []inventory.Device{}
	for i, n := range []string{"sw-nyc-01", "sw-nyc-02", "sw-nyc-03", "sw-bos-01"} {
		d := inventory.Device{Name: n, Platform: "generic", Transport: "system", TransportExplicit: true, ManagementAddress: netip.MustParseAddr("10.0.0." + strconv.Itoa(i+1)), Source: inventory.SourceRef{Name: "inv", Path: "/tmp/inv.csv", Line: i + 2, Digest: strings.Repeat("ab", 32)}}
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
		devices = append(devices, d)
	}
	plan := planFor(t, cfg, devices, nil)
	r, err := credentialbackend.New(cfg, me, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewCredentialPlanner(cfg, me, devices, plantest.DraftedAt, CredentialOptions{Resolver: r})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	_, _, pkg := finish(t, p, plan)
	if len(pkg.Grants) != 2 {
		t.Fatalf("grants=%d, want 2 (three devices on one row, one on its own)", len(pkg.Grants))
	}
	nyc, bos := pkg.Grants[0], pkg.Grants[1]
	if len(nyc.Scope.TargetIDs) != 3 || len(bos.Scope.TargetIDs) != 1 {
		t.Fatalf("scopes: %+v %+v", nyc.Scope.TargetIDs, bos.Scope.TargetIDs)
	}
	want := credentials.Match{Category: "csv_row", Pattern: "device_name=sw-*", Source: file, Line: 3, CredKey: "creds:3"}
	if nyc.MatchedOn != want {
		t.Fatalf("evidence %+v, want %+v", nyc.MatchedOn, want)
	}
	if bos.MatchedOn.CredKey != "bos" || bos.MatchedOn.Pattern != "device_name=sw-bos-* credkey=bos" || bos.MatchedOn.Line != 2 {
		t.Fatalf("evidence %+v", bos.MatchedOn)
	}
}

// TestOperatorKeysBindAndNotify: two linux targets reaching the operator's
// keys share one grant carrying the keys by path and fingerprint, no
// password, a key x/crypto does not read among them without a fingerprint;
// a skipped key is a notice on each plan target after Bind, the source
// digest covering it, and in Notices for the dry run.
func TestOperatorKeysBindAndNotify(t *testing.T) {
	dir := t.TempDir()
	key, fingerprint := sshkeytest.Ed25519(t, "")
	locked, _ := sshkeytest.Ed25519(t, "lab passphrase")
	good, skipped, mldsa := filepath.Join(dir, "id_ed25519"), filepath.Join(dir, "id_ecdsa"), filepath.Join(dir, "id_mldsa")
	for path, data := range map[string][]byte{good: key, skipped: locked, mldsa: sshkeytest.MLDSA(t)} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := testConfig(t, `creds.backend-sequence=[]`, `ssh.identities=["`+skipped+`", "`+good+`", "`+mldsa+`"]`)
	op := operator
	op.UID = os.Getuid()
	r, err := credentialbackend.New(cfg, op, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := func(name string) inventory.Device {
		d := inventory.Direct(name, "linux", "system", 0)
		d.TransportExplicit = true
		return d
	}
	devices := []inventory.Device{server("10.0.0.1"), server("10.0.0.2")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, op, devices, plantest.DraftedAt, CredentialOptions{Resolver: r, Input: &fakeInput{}})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	final, _, pkg := finish(t, p, plan)
	if len(pkg.Grants) != 1 || len(pkg.Grants[0].Scope.TargetIDs) != 2 || pkg.Grants[0].Backend != "builtin-operator-keys" || pkg.Grants[0].Password.IsSet() {
		t.Fatalf("grants: %d %+v", len(pkg.Grants), pkg.Grants[0].Scope)
	}
	want := []credentials.KeyRef{{Path: good, Fingerprint: fingerprint}, {Path: mldsa}}
	if !reflect.DeepEqual(pkg.Grants[0].Keys, want) {
		t.Fatalf("keys: %+v", pkg.Grants[0].Keys)
	}
	for i, target := range final.Targets {
		if len(target.Notices) != 1 || target.Notices[0].Code != "operator_key_skipped" || target.Notices[0].Details["file"] != skipped {
			t.Fatalf("target %d notices: %+v", i, target.Notices)
		}
		if sum, _ := executionplan.SumTarget(target); sum != target.SourceDigest {
			t.Fatalf("target %d source digest does not cover its notices", i)
		}
		if n := p.Notices(target.TargetID); len(n) != 1 {
			t.Fatalf("Notices: %+v", n)
		}
	}
	if _, grant, ok := p.Binding(final.Targets[0].TargetID); !ok || !reflect.DeepEqual(grant.Keys, want) || grant.DeviceUsername != "netops" {
		t.Fatalf("binding: %+v", grant)
	}
}

// heldMaterial is a password whose bytes the test holds, so that its wipe is
// seen as zeroed bytes.
type heldMaterial struct{ password []byte }

func (m *heldMaterial) UsernameSet() bool                              { return false }
func (m *heldMaterial) PasswordSet() bool                              { return true }
func (m *heldMaterial) EnablePasswordSet() bool                        { return false }
func (m *heldMaterial) WithUsername(fn func([]byte) error) error       { return fn(nil) }
func (m *heldMaterial) WithPassword(fn func([]byte) error) error       { return fn(m.password) }
func (m *heldMaterial) WithEnablePassword(fn func([]byte) error) error { return fn(nil) }
func (m *heldMaterial) Destroy()                                       { clear(m.password) }

// resolverFunc is a credentialResolver answered by a function.
type resolverFunc func(context.Context, credentials.Operator, inventory.Device) (credentials.Resolved, error)

func (f resolverFunc) Resolve(ctx context.Context, op credentials.Operator, d inventory.Device) (credentials.Resolved, error) {
	return f(ctx, op, d)
}

// Destroy is nothing: a resolverFunc holds no answer.
func (resolverFunc) Destroy() {}

// destroyedResolver counts its Destroy calls.
type destroyedResolver struct {
	resolverFunc
	destroyed int
}

func (r *destroyedResolver) Destroy() { r.destroyed++ }

// TestDestroyReachesTheResolver: the planner's Destroy wipes the answers the
// resolver holds with the grants.
func TestDestroyReachesTheResolver(t *testing.T) {
	r := &destroyedResolver{}
	(&CredentialPlanner{resolver: r}).Destroy()
	if r.destroyed != 1 {
		t.Errorf("the resolver was destroyed %d times, want 1", r.destroyed)
	}
}

// TestBindFailureWipesTheLaterTargets: when the first target's credential
// cannot be bound, the secrets resolved for the targets after it are wiped
// before Resolve returns.
func TestBindFailureWipesTheLaterTargets(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`)
	devices := []inventory.Device{direct("10.0.0.1"), direct("10.0.0.2"), direct("10.0.0.3")}
	plan := planFor(t, cfg, devices, nil)
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, &fakeBackend{password: "p"})})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	var mu sync.Mutex
	held := map[string]*heldMaterial{}
	p.resolver = resolverFunc(func(_ context.Context, _ credentials.Operator, d inventory.Device) (credentials.Resolved, error) {
		cred := credentials.Credential{Backend: "fake", Policy: "default", MatchedOn: credentials.Match{Category: "device", Pattern: d.ID}}
		if d.ID == plan.Targets[0].TargetID {
			return credentials.Resolved{Credential: cred}, nil
		}
		m := &heldMaterial{password: []byte("S3cret-" + d.ID)}
		mu.Lock()
		held[d.ID] = m
		mu.Unlock()
		cred.Material = m
		return credentials.Resolved{Credential: cred}, nil
	})
	if err := p.Resolve(context.Background(), plan); errorcodes.Of(err) != "credential_material_missing" {
		t.Fatalf("a credential without material: %v", err)
	}
	if len(held) != len(plan.Targets)-1 {
		t.Fatalf("resolved %d later targets, want %d", len(held), len(plan.Targets)-1)
	}
	for id, m := range held {
		if len(m.password) == 0 || strings.Trim(string(m.password), "\x00") != "" {
			t.Errorf("%s: the resolved password is not wiped: %q", id, m.password)
		}
	}
}

// TestSudoPasswordTravelsOnlyWithARootCommand: the device view tells the
// resolver which exec targets have a --sudo command in their list, so an
// exec target carries the backend's enable field, sudo's password, only
// with one (the source enable, which the dry run reports); an exec target
// without one carries none, and a shell target its enable secret as before
// (EXAMPLES chapter 96).
func TestSudoPasswordTravelsOnlyWithARootCommand(t *testing.T) {
	cfg := testConfig(t, `creds.backend-sequence=["fake"]`)
	backend := &fakeBackend{password: "pw", enable: "en-S3cret"}
	target := func(name, platform string) inventory.Device {
		d := inventory.Direct(name, platform, "native", 0)
		d.TransportExplicit = true
		return d
	}
	devices := []inventory.Device{target("10.0.0.1", "linux"), target("10.0.0.2", "linux"), target("10.0.0.3", "cisco_ios")}
	opts := draftOptions(nil)
	opts.CommandFolders = []string{"cmds"}
	opts.TargetCommands = func(name string) (executionplan.CommandList, error) {
		list := executionplan.NewCommandList([]string{"id -u", "systemctl restart nginx"})
		if name == "10-0-0-1" { // the --cf file name of 10.0.0.1
			list.Sudo = []bool{false, true}
		}
		return list, nil
	}
	plan, err := Draft(context.Background(), cfg, operator, TargetSet{Devices: devices, Order: executionplan.OrderDefault}, opts, plantest.DraftedAt)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewCredentialPlanner(cfg, operator, devices, plantest.DraftedAt, CredentialOptions{Resolver: newResolver(t, cfg, backend)})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if err := p.Resolve(context.Background(), plan); err != nil {
		t.Fatal(err)
	}
	final, _, pkg := finish(t, p, plan)
	for i, want := range []struct {
		channel, enable, sudo string
	}{
		{executionplan.ChannelExec, "en-S3cret", credentials.SudoEnable},
		{executionplan.ChannelExec, "", ""},
		{executionplan.ChannelShell, "en-S3cret", ""},
	} {
		x := final.Targets[i]
		g, ok := pkg.GrantForTarget(x.TargetID)
		if !ok {
			t.Fatalf("%s: no grant", x.TargetID)
		}
		enable := ""
		if g.EnablePassword.IsSet() {
			if err := g.EnablePassword.WithBytes(func(b []byte) error { enable = string(b); return nil }); err != nil {
				t.Fatal(err)
			}
		}
		if x.Channel != want.channel || enable != want.enable || p.Sudo(x.TargetID) != want.sudo {
			t.Errorf("%s: channel %s enable %q sudo %q, want %s %q %q", x.TargetID, x.Channel, enable, p.Sudo(x.TargetID), want.channel, want.enable, want.sudo)
		}
	}
}
