package cli

import (
	"fmt"

	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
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
