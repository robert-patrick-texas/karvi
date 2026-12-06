package cli

import (
	"context"
	"fmt"

	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/sshmethods"
)

// sshMethods prints this host's SSH methods and keys (sshmethods). It
// reads the configuration as config show does, but leaves the configured
// transports unchecked: an OpenSSH that cannot be found or asked is part
// of what it shows, on the system line, and the exit stays 0, as karvi
// version's does whatever the host's OpenSSH.
func sshMethods(inv *Invocation, streams app.IO) int {
	snap, op, code, ok := loadConfigSnapshot(inv, streams.Stderr, false)
	if !ok {
		return code
	}
	style := jobexec.DisplayLineStyle(snap, jobexec.DisplayDestination(streams.Stdout))
	for _, line := range sshmethods.Gather(snap, op).Lines(style) {
		fmt.Fprintln(streams.Stdout, line)
	}
	return 0
}

// sshCheck checks one device (app.ExecuteSSHCheck), found as command
// finds it. It reads the configuration as ssh methods does, with the keys
// its options set, so an OpenSSH that cannot be found shows on system's
// rows; the exit is the report's.
func sshCheck(ctx context.Context, inv *Invocation, streams app.IO) int {
	if code, ok := checkPort(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkTargetSources(inv, streams.Stderr); !ok {
		return code
	}
	snap, op, code, ok := loadConfigSnapshot(inv, streams.Stderr, false)
	if !ok {
		return code
	}
	common := app.CommonOptions{Config: snap, Operator: op, Inventory: inv.inventoryFiles(), Debug: inv.global().debug}
	inputs, code, ok := targetInputs(inv, snap, streams)
	if !ok {
		return code
	}
	result := app.ExecuteSSHCheck(ctx, app.SSHCheckOptions{CommonOptions: common, Targets: inputs, Address: inv.String(optAddress), Platform: inv.String(optPlatform), Port: inv.Int(optPort), Keys: inv.Flag(optKeys), Probes: sshCheckProbes}, streams)
	inv.Global.printResultError(result, streams.Stderr)
	return result.ExitCode
}

// sshCheckProbes are ssh check's reads of the device; a test puts its
// own in their place.
var sshCheckProbes = sshcheck.Real()
