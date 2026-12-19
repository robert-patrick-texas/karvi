package app

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/audit"
	"github.com/robert-patrick-texas/karvi/internal/buildinfo"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/records"
)

// SSHCheckOptions are karvi ssh check's: the devices as run takes them
// (with command's --platform, --management-address, and --port), --keys,
// and --enroll or --replace.
type SSHCheckOptions struct {
	CommonOptions
	Targets  []records.TargetInput
	Excludes []string
	Address  string
	Platform string
	Port     int
	// AddressAuthorities are --address-authority's TARGET=client|daemon
	// values.
	AddressAuthorities []string
	Keys               bool
	// Enroll and Replace are --enroll and --replace, at most one (the
	// command line refuses both): they write the store.
	Enroll, Replace bool
	// Probes are the reads of the device (sshcheck.Real in a run).
	Probes sshcheck.Probes
	// Lookup is the DNS lookup; nil is the host's resolver.
	Lookup resolver.LookupFunc
}

// ExecuteSSHCheck checks the devices of the target set, assembled and
// resolved as a run's draft does (planner.CheckTargets): each device's
// address, port, platform, and the algorithm lists its profile selects.
// It reads the devices dispatch.parallel-workers at a time in this
// process, with no daemon, job, record, or prompt. The login probe and
// --keys ask as the user a run logs in as (checkUsers); when that is
// unknown, the probe asks as the operator and --keys asks nothing.
//
// One device prints its report (sshcheck), more than one a line each and
// a count line. Without --enroll or --replace the store is read where it
// is and nothing is made. With either, every device is read first, then
// one rewrite of the store (hostkey.Apply) makes each device's change; one
// audit event is written for each device whose lines changed, and its
// report is judged again against the store as written. One device exits
// as its report's first red says; more exit 0, or 101 when a line is red.
func ExecuteSSHCheck(ctx context.Context, opts SSHCheckOptions, streams IO) ActivityResult {
	cfg, operator := opts.Config, opts.Operator
	debug := jobexec.DebugLogger(opts.Debug, cfg, streams.Stderr)
	writes := opts.Enroll || opts.Replace
	resolved, code, err := sshCheckDevices(ctx, opts, streams)
	if err != nil {
		return failedResult(code, err)
	}
	policy, err := checkPolicy(cfg, operator)
	if err != nil {
		return failedResult("host_key_trust_store_unavailable", err)
	}
	targets := make([]sshcheck.Target, len(resolved))
	for i, ct := range resolved {
		algorithms, err := executor.SSHAlgorithms(cfg, executionplan.ProjectDevice(ct.Device), ct.Address)
		if err != nil {
			return failedResult(errorcodes.Of(err), err)
		}
		debug(fmt.Sprintf("ssh check device target=%q platform=%q ssh algorithms %s", ct.Device.CanonicalName, ct.Device.Platform, algorithms.Describe()))
		targets[i] = sshcheck.Target{Name: ct.Device.CanonicalName, Address: ct.Address.String(), Port: ct.Port, Lists: algorithms.Lists}
	}
	// A sink a site requires that cannot open stops the check before any
	// device is read, the store unchanged.
	var sink *audit.Sink
	if writes {
		if sink, err = audit.New(cfg, operator.Home); err != nil {
			return failedResult("audit_sink_open_failed", err)
		}
		defer sink.Close()
	}
	checkUsers(ctx, opts, streams, resolved, targets, debug)
	workers := planner.ParallelWorkers(cfg, osutil.EffectiveCPU().EffectiveCPUs)
	debug(fmt.Sprintf("ssh check devices=%d workers=%d", len(targets), workers))
	readOpts := sshcheck.Options{Config: cfg, Operator: operator, Policy: policy, Keys: opts.Keys, Timeout: cfg.Duration("ssh.connect-timeout"), Ask: systemssh.AskEachOnce(cfg), Debug: debug, Probes: opts.Probes}
	readings := readDevices(ctx, targets, workers, readOpts)
	// A check cut short by Ctrl-C or a signal shows nothing and writes
	// nothing: its reads ended in the cancel, not at the device.
	if ctx.Err() != nil {
		return failedResult("cancelled", ctx.Err())
	}
	reports := make([]sshcheck.Report, len(readings))
	for i, g := range readings {
		reports[i] = g.Judge()
	}
	var storeErr, auditErr error
	if writes {
		storeErr, auditErr = writeStore(cfg, operator, policy, sink, resolved, readings, reports, opts.Replace)
	}

	style := jobexec.DisplayLineStyle(cfg, jobexec.DisplayDestination(streams.Stdout))
	var lines []string
	exit := 0
	if len(reports) == 1 {
		lines, exit = reports[0].Lines(style), reports[0].Exit()
	} else {
		lines, exit = sshcheck.ScopeLines(reports, style), sshcheck.ScopeExit(reports)
	}
	if err := writeGeneratedLines(streams.Stdout, lines); err != nil {
		return failedResult("terminal_write_failed", err)
	}
	// An audit event not written sets the exit to its own code's; a store
	// not written keeps the exit the lines give.
	if auditErr != nil {
		return failedResult("audit_write_failed", auditErr)
	}
	return ActivityResult{ExitCode: exit, ExitName: exitcode.ExitName(exit), Error: errorcodes.Message(storeErr)}
}

// sshCheckDevices are the devices of the check, found as a run's draft
// finds them: the set (runTargetSet) with --port on every device, then each
// device resolved (planner.CheckTargets). --keys with more than one device,
// and a device that does not resolve, refuse the check, the latter with the
// draft's own code. A failure returns its code.
func sshCheckDevices(ctx context.Context, opts SSHCheckOptions, streams IO) ([]planner.CheckTarget, string, error) {
	cfg := opts.Config
	set, overrides, code, err := runTargetSet(ctx, opts.CommonOptions, opts.Targets, opts.Excludes, opts.Platform, opts.Address, opts.AddressAuthorities, streams.Stderr)
	if err != nil {
		return nil, code, err
	}
	if opts.Port != 0 {
		for i := range set.Devices {
			set.Devices[i].Port = uint16(opts.Port)
		}
	}
	// --keys has room on one device's report alone.
	if n := len(set.Devices); opts.Keys && n > 1 {
		return nil, "ssh_check_keys_one_device", errorcodes.Errorf("ssh_check_keys_one_device", "--keys checks one device; %d match", n)
	}
	resolved, err := planner.CheckTargets(ctx, cfg, set, planner.AddressOptions{Overrides: overrides, Lookup: opts.Lookup, Warn: func(s string) { jobexec.WriteWarning(streams.Stderr, cfg, s) }})
	if err != nil {
		return nil, "execution_plan_invalid", err
	}
	return resolved, "", nil
}

// checkUsers sets each target's user: the user a run logs in as, found by
// a run's own credential lookup in its username-only mode
// (credentialbackend.UsernameOnly), which asks nothing at the terminal.
// The resolver and its input are built once, as karvi login builds them,
// so the credential helper runs once. The password is dropped at once, and
// the resolver's held answers once every device is resolved. A user not
// found is unknown, with its code, and the target asks as the operator; a
// failure of the helper or of the resolver leaves every device's user
// unknown with its code. Credentials never stop the check.
func checkUsers(ctx context.Context, opts SSHCheckOptions, streams IO, resolved []planner.CheckTarget, targets []sshcheck.Target, debug func(string)) {
	cfg, operator := opts.Config, opts.Operator
	r, err := credentialbackend.New(cfg, operator, func(s string) { jobexec.WriteWarning(streams.Stderr, cfg, s) })
	if err == nil {
		defer r.Destroy()
		var input credentialbackend.InputProvider
		if input, err = credentialInput(ctx, opts.CommonOptions, streams); err == nil {
			r.SetInput(input)
			r.UsernameOnly()
		}
	}
	for i, ct := range resolved {
		failure := err
		if failure == nil {
			got, e := r.Resolve(ctx, operator, ct.Credential)
			if e == nil {
				got.Credential.Material.Destroy()
				targets[i].User = got.DeviceUsername
				debug(fmt.Sprintf("ssh check credential target=%q device_user=%q backend=%q policy=%q", ct.Device.CanonicalName, got.DeviceUsername, got.Credential.Backend, got.Credential.Policy))
				continue
			}
			failure = e
		}
		failure = errorcodes.Ensure(failure, "credential_resolution_failed")
		targets[i].User, targets[i].UserUnknown = operator.Username, errorcodes.Of(failure)
		debug(fmt.Sprintf("ssh check credential target=%q device_user=unknown error=%q", ct.Device.CanonicalName, errorcodes.Message(failure)))
	}
}

// readDevices reads each target (sshcheck.Read), workers at a time, and
// returns the readings in the targets' order. Once ctx ends no further
// device is started.
func readDevices(ctx context.Context, targets []sshcheck.Target, workers int, o sshcheck.Options) []sshcheck.Reading {
	readings := make([]sshcheck.Reading, len(targets))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(workers, len(targets)) {
		wg.Go(func() {
			// Each worker looks at ctx before it takes a device, so none
			// starts once ctx has ended.
			for ctx.Err() == nil {
				i := int(next.Add(1) - 1)
				if i >= len(targets) {
					return
				}
				readings[i] = sshcheck.Read(ctx, targets[i], o)
			}
		})
	}
	wg.Wait()
	return readings
}

// writeStore makes --enroll's or --replace's change (replace) in one
// rewrite of the store: an update for each device that can have one, the
// others' store parts saying why not. A device whose lines changed gets
// its audit event and its report judged again against the store as
// written. It returns the store's error, which left every device as it
// was, or else the first audit write's error, whatever its code.
func writeStore(cfg configload.Snapshot, operator credentials.Operator, policy hostkey.Policy, sink *audit.Sink, resolved []planner.CheckTarget, readings []sshcheck.Reading, reports []sshcheck.Report, replace bool) (storeErr, auditErr error) {
	var updates []hostkey.Update
	var owners []int
	for i, g := range readings {
		u, unchanged := g.Update(reports[i], replace)
		if unchanged != nil {
			reports[i].Store = unchanged
			continue
		}
		updates, owners = append(updates, u), append(owners, i)
	}
	if len(updates) == 0 {
		return nil, nil
	}
	// Apply refuses a presented key of a type prohibited by karvi or the
	// site; the scan reads none, as it offers no prohibited name.
	applied := policy
	applied.Prohibit = cfg.SSHAlgorithmsProhibit()
	outcomes, err := hostkey.Apply(applied, updates)
	if err != nil {
		for _, i := range owners {
			reports[i].Store = sshcheck.StoreError(err)
		}
		return errorcodes.Ensure(err, "host_key_trust_store_unavailable"), nil
	}
	for k, i := range owners {
		part := sshcheck.Applied(outcomes[k], replace)
		if part.Changed() {
			if err := writeSSHAudit(sink, operator, policy, resolved[i].Device, part); err != nil && auditErr == nil {
				auditErr = errorcodes.Ensure(err, "audit_write_failed")
			}
			reports[i] = readings[i].Judge()
		}
		reports[i].Store = part
	}
	return nil, auditErr
}

// writeAuditRecord writes an ssh check event to the sink; a test puts a
// failing one in its place.
var writeAuditRecord = (*audit.Sink).WriteAudit

// writeSSHAudit records a device's store change as ssh.enroll or
// ssh.replace, outcome success: a warning when it removed a key, else
// info. Its details are the store's path and the keys added and removed,
// each its type and fingerprint.
func writeSSHAudit(sink *audit.Sink, operator credentials.Operator, policy hostkey.Policy, d inventory.Device, part *sshcheck.StorePart) error {
	operation, severity := "enroll", "info"
	if part.Replace {
		operation = "replace"
	}
	if len(part.Removed) > 0 {
		severity = "warning"
	}
	keys := func(changes []hostkey.Change) []map[string]any {
		out := make([]map[string]any, 0, len(changes))
		for _, c := range changes {
			out = append(out, map[string]any{"type": c.Type, "fingerprint": c.Fingerprint})
		}
		return out
	}
	eventID, _ := osutil.NewID(time.Now())
	return writeAuditRecord(sink, records.AuditRecord{EventID: eventID, EventName: "ssh." + operation, Timestamp: time.Now(), Outcome: "success", Severity: severity,
		Operator:  osutil.RecordOperator(operator),
		LoginUser: operator.LoginUser,
		Process:   map[string]any{"pid": os.Getpid(), "version": buildinfo.Version, "host": hostname()},
		Device:    &records.AuditDevice{ID: d.ID, CanonicalName: d.CanonicalName, Platform: d.Platform},
		Action:    map[string]any{"mode": "ssh", "operation": operation},
		Policy:    map[string]any{"ssh_host_key_policy": string(policy.Mode)},
		Result:    map[string]any{},
		Source:    map[string]any{"client": "karvi"},
		Details:   map[string]any{"known_hosts": policy.KnownHostsFile, "added": keys(part.Added), "removed": keys(part.Removed)}})
}

// checkPolicy is the host-key policy's mode and store as a session would
// resolve them (hostkey.Resolve), found without creating or checking
// anything: under auto the store under the private root's path, made or
// not.
func checkPolicy(cfg configload.Snapshot, operator credentials.Operator) (hostkey.Policy, error) {
	mode, err := hostkey.Parse(cfg.String("ssh.host-key-policy"))
	if err != nil {
		return hostkey.Policy{}, errorcodes.Ensure(err, "host_key_policy_invalid")
	}
	configured, base := cfg.String("ssh.known-hosts-file"), ""
	if hostkey.StoreUsesBase(configured) {
		if base, err = osutil.BaseDirPath(cfg.String("basedir"), operator.Home, operator.Username); err != nil {
			return hostkey.Policy{}, err
		}
	}
	store, err := hostkey.StorePath(configured, operator.Home, base)
	if err != nil {
		return hostkey.Policy{}, err
	}
	return hostkey.Policy{Mode: mode, KnownHostsFile: store}, nil
}
