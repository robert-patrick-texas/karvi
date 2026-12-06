package app

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestSSHCheckCancelled: a check cut short by Ctrl-C or a signal, while
// it reads the device, prints no report and exits as a cancel.
func TestSSHCheckCancelled(t *testing.T) {
	dir := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: dir, SkipAuto: true, Environment: []string{}, Sets: []string{
		fmt.Sprintf("basedir=%q", filepath.Join(dir, "base")), `sharedroot="none"`, fmt.Sprintf("ssh.known-hosts-file=%q", filepath.Join(dir, "known_hosts")),
		fmt.Sprintf("ssh.transports.system=%q", filepath.Join(dir, "ssh")), "audit.journald-required=false", fmt.Sprintf("audit.file=%q", filepath.Join(dir, "audit.jsonl")),
	}})
	if err != nil {
		t.Fatal(err)
	}
	operator, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probes := sshcheck.Real()
	probes.ReadOffer = func(ctx context.Context, address string, port int, timeout time.Duration) (sshcheck.Offer, error) {
		cancel()
		return sshcheck.Offer{}, ctx.Err()
	}
	var stdout, stderr bytes.Buffer
	result := ExecuteSSHCheck(ctx, SSHCheckOptions{CommonOptions: CommonOptions{Config: cfg, Operator: operator}, Targets: []records.TargetInput{{Kind: "target", Value: "192.0.2.10"}}, Probes: probes}, IO{Stdout: &stdout, Stderr: &stderr})
	if result.ExitCode != exitcode.ExitCancelled || stdout.Len() != 0 || !strings.HasPrefix(result.Error, "cancelled: ") {
		t.Fatalf("%+v stdout %q stderr %q", result, stdout.String(), stderr.String())
	}
}
