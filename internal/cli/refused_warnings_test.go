package cli

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestARefusedJobShowsItsWarnings: a job the daemon refuses after an
// admission warning (the insecure host-key policy's; the capacity root is
// /dev/null) shows the warning, then the refusal, on standard error, as
// --no-daemon does: the same lines in the same order, the refusal naming its
// stage. A refused job with no warning shows the refusal alone. Nothing goes
// to standard output, and the exit is the refusal's. A job the same daemon
// accepts shows its warning once.
func TestARefusedJobShowsItsWarnings(t *testing.T) {
	for policy, warnings := range map[string]int{"insecure": 1, "accept-new": 0} {
		t.Run(policy, func(t *testing.T) {
			base, _, socket := daemonTestRuntime(t)
			accepted := append(gatherSets(t, base), "--set", fmt.Sprintf("ssh.host-key-policy=%q", policy))
			sets := append(accepted[:len(accepted):len(accepted)], "--set", `sessions.shared-capacity-root="/dev/null"`)
			run := func(sets []string, extra ...string) (int, string, string) {
				args := append(append(append([]string{}, sets...), "run"), extra...)
				return runMain(append(args, "--format", "text", "--target", "127.0.0.1", "--transport", "system", "--cmd", "show version")...)
			}
			alone, aloneOut, aloneErr := run(sets, "--no-daemon")
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			var launch bytes.Buffer
			rt, err := ensureTestDaemon(ctx, globalsFor(sets), &launch)
			if err != nil {
				t.Fatalf("ensureDaemon: %v (%s)", err, launch.String())
			}
			defer stopTestDaemon(t, socket, rt.MaxFrame)
			code, stdout, stderr := run(sets)
			const refusal = "capacity_root_unusable: "
			want := strings.Replace(aloneErr, refusal, refusal+"daemon validation: ", 1)
			if alone == 0 || code != alone || aloneOut+stdout != "" || strings.Count(aloneErr, insecureWarning) != warnings || stderr != want {
				t.Errorf("through the daemon: exit=%d stdout %q\nstderr %q\nwant exit=%d stderr %q", code, stdout, stderr, alone, want)
			}
			if code, _, stderr := run(accepted); code != 0 || strings.Count(stderr, insecureWarning) != warnings {
				t.Errorf("an accepted job: exit=%d, want 0; stderr %q, want the warning %d times", code, stderr, warnings)
			}
		})
	}
}
