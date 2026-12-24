package planner

import (
	"context"
	"net/netip"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// CheckTarget is one device of ssh check, resolved as Draft resolves a run's
// target.
type CheckTarget struct {
	// Device is the set's device with the platform Draft uses
	// (ResolvePlatforms). Its CanonicalName is the name a run's session keys
	// the host-key store under.
	Device inventory.Device
	// Credential is the set's device as a run's credential lookup is given
	// it (credentialView): the address reached, the set platform, and the
	// platform used. Its transport is the inventory's, not the kind a run
	// selects; the lookup reads it only where the keys fallback refuses
	// telnet.
	Credential inventory.Device
	// Address is the address a run reaches: the client's selection, or, for
	// a daemon-authority device, the selection this process makes as run
	// --no-daemon does (resolver.PrepareDaemon).
	Address netip.Addr
	// Port is the device's SSH port (resolver.EffectivePort, native).
	Port int
}

// CheckTargets resolves every device of set in the set's order as Draft and
// run --no-daemon do: the platforms (their notices to opts.Warn), the daemon
// resolution gate, the address plan, and the daemon-authority devices
// prepared in this process. Nothing is written and no transport is chosen.
// A failure refuses the whole set with the draft's own code, as a run's
// draft does.
func CheckTargets(ctx context.Context, cfg configload.Snapshot, set TargetSet, opts AddressOptions) ([]CheckTarget, error) {
	platforms, err := ResolvePlatforms(cfg, set.Devices, opts.Warn)
	if err != nil {
		return nil, err
	}
	// PlanAddresses applies the daemon resolution gate before any lookup.
	addresses, err := PlanAddresses(ctx, cfg, set.Devices, opts)
	if err != nil {
		return nil, err
	}
	// This process is the endpoint, as in run --no-daemon: it prepares the
	// daemon-authority devices (PrepareDaemon skips the others), and their
	// evidence goes into the targets as into a run's plan. Preparation reads
	// only each target's ID, full name, address plan and endpoint.
	plan := executionplan.ExecutionPlan{Targets: make([]executionplan.ExecutionTarget, len(set.Devices))}
	for i, d := range set.Devices {
		plan.Targets[i] = executionplan.ExecutionTarget{TargetID: d.ID, Device: executionplan.ProjectDevice(d), AddressPlan: addresses[i], ExecutionEndpoint: executionplan.EndpointLocal}
	}
	var evidence []executionplan.AddressEvidence
	if opts.Capabilities != nil {
		evidence, err = resolver.PrepareDaemonWith(ctx, cfg, plan.Targets, *opts.Capabilities, opts.Lookup)
	} else {
		evidence, err = resolver.PrepareDaemon(ctx, cfg, plan.Targets, opts.Lookup)
	}
	if err != nil {
		return nil, err
	}
	if plan, err = executionplan.IncorporatePreparation(plan, executionplan.PreparationEvidence{ExecutionEndpoint: executionplan.EndpointLocal, Addresses: evidence}); err != nil {
		return nil, err
	}
	out := make([]CheckTarget, len(set.Devices))
	setPlatform := SetPlatformFunc(cfg)
	for i, d := range set.Devices {
		view := credentialView(d, setPlatform, platforms[i].Platform, plan.Targets[i].AddressPlan)
		d.Platform = platforms[i].Platform
		out[i] = CheckTarget{Device: d, Credential: view, Address: plan.Targets[i].AddressPlan.Selected, Port: int(resolver.EffectivePort(d, transportselect.KindNative, cfg))}
	}
	return out, nil
}

// ParallelWorkers is dispatch.parallel-workers as a run's dispatch reads it:
// the configured value, else cpus, and at least 1.
func ParallelWorkers(cfg configload.Snapshot, cpus int) int {
	return firstPositive(cfg.Int("dispatch.parallel-workers"), cpus, 1)
}
