package app

import (
	"context"
	"fmt"
	"os"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/records"
)

// SSHCheckOptions are karvi ssh check's: the device as command takes it,
// and --keys.
type SSHCheckOptions struct {
	CommonOptions
	Targets  []records.TargetInput
	Address  string
	Platform string
	Port     int
	Keys     bool
	// Probes are the reads of the device (sshcheck.Real in a run).
	Probes sshcheck.Probes
}

// ExecuteSSHCheck checks the one device of the target set (a set of more
// is refused), found as command finds it: its inventory address or
// --management-address, its port, its platform, and the algorithm lists
// its profile selects. It
// prints the report (sshcheck) on standard output and exits as the
// report's first red says (Report.Exit). It runs in this process, with no
// daemon, job, record, credential, or prompt, and makes nothing: the
// store is read where it is, never created or written. The login probe
// and --keys name the device user NETUSER names, else the operator's own.
func ExecuteSSHCheck(ctx context.Context, opts SSHCheckOptions, streams IO) ActivityResult {
	cfg, operator := opts.Config, opts.Operator
	debug := jobexec.DebugLogger(opts.Debug, cfg, streams.Stderr)
	warn := func(s string) { jobexec.WriteWarning(streams.Stderr, cfg, s) }
	platformName, err := CheckPlatformOption(cfg, opts.Platform)
	if err != nil {
		return failedResult("platform_option_unknown", err)
	}
	set, err := assembleTargets(ctx, opts.CommonOptions, opts.Targets, nil, streams.Stderr)
	if err != nil {
		return failedResult("inventory_load_failed", err)
	}
	// One device: a pattern or standard input that names more is refused,
	// not cut to its first.
	if n := len(set.Devices); n > 1 {
		return failedResult("ssh_check_one_device", errorcodes.Errorf("ssh_check_one_device", "%d devices match; ssh check takes one", n))
	}
	if err := applyManagementAddress(&set, opts.Address); err != nil {
		return failedResult("management_address_invalid", err)
	}
	d := firstDevice(set, platformName, "", opts.Port)
	if err := d.Validate(); err != nil {
		return failedResult("device_invalid", err)
	}
	resolution, err := resolver.Resolve(ctx, cfg, d, resolver.ProbeFamilies(), nil)
	if err != nil {
		return failedResult("name_resolution_error", err)
	}
	d = resolution.Device
	platforms, err := planner.ResolvePlatforms(cfg, []inventory.Device{d}, warn)
	if err != nil {
		return failedResult("platform_unknown", err)
	}
	d.Platform = platforms[0].Platform
	algorithms, err := executor.SSHAlgorithms(cfg, executionplan.ProjectDevice(d), resolution.SelectedAddress)
	if err != nil {
		return failedResult(errorcodes.Of(err), err)
	}
	debug(fmt.Sprintf("ssh check device target=%q platform=%q ssh algorithms %s", d.CanonicalName, d.Platform, algorithms.Describe()))
	policy, err := checkPolicy(cfg, operator)
	if err != nil {
		return failedResult("host_key_trust_store_unavailable", err)
	}
	user := os.Getenv("NETUSER")
	if user == "" {
		user = operator.Username
	}
	target := sshcheck.Target{Name: d.CanonicalName, Address: resolution.SelectedAddress.String(), Port: int(resolver.EffectivePort(d, transportselect.KindNative, cfg)), User: user, Lists: algorithms.Lists}
	report := sshcheck.Gather(ctx, target, sshcheck.Options{Config: cfg, Operator: operator, Policy: policy, Keys: opts.Keys, Timeout: cfg.Duration("ssh.connect-timeout"), Debug: debug, Probes: opts.Probes})
	// A check cut short by Ctrl-C or a signal shows no report: its reads
	// ended in the cancel, not at the device.
	if ctx.Err() != nil {
		return failedResult("cancelled", ctx.Err())
	}
	style := jobexec.DisplayLineStyle(cfg, jobexec.DisplayDestination(streams.Stdout))
	if err := writeGeneratedLines(streams.Stdout, report.Lines(style)); err != nil {
		return failedResult("terminal_write_failed", err)
	}
	exit := report.Exit()
	return ActivityResult{ExitCode: exit, ExitName: exitcode.ExitName(exit)}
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
