package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestACrunThroughTheDaemonSaysAFileItCannotSave: a device whose file a crun
// cannot put in place is named once on the client's standard error, and once in
// the daemon's log, with the job's files and without (--nof). The exit code is 0,
// and the job's failed-devices.txt lists the device.
func TestACrunThroughTheDaemonSaysAFileItCannotSave(t *testing.T) {
	base, _, socket := daemonTestRuntime(t)
	sets := gatherSets(t, base)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var launch bytes.Buffer
	rt, err := ensureTestDaemon(ctx, globalsFor(sets), &launch)
	if err != nil {
		t.Fatalf("ensureDaemon: %v (%s)", err, launch.String())
	}
	defer stopTestDaemon(t, socket, rt.MaxFrame)
	folder := filepath.Join(base, "crun")
	if err := os.MkdirAll(filepath.Join(folder, "127-0-0-1"), 0o700); err != nil {
		t.Fatal(err)
	}
	const warning = "collection_write_failed: 127.0.0.1 is not collected: rename "
	for i, more := range [][]string{nil, {"--nof"}} {
		args := append(append([]string{}, sets...), "--set", `platform.cisco_ios.crun-commands=["show version"]`, "crun", "--cd="+folder, "--target", "127.0.0.1", "--transport", "system")
		var stdout, stderr bytes.Buffer
		code := Main(append(args, more...), strings.NewReader(""), &stdout, &stderr)
		if n := strings.Count(stderr.String(), "warning: "+warning); code != 0 || n != 1 || strings.Contains(stdout.String(), "collection_write_failed") {
			t.Errorf("%q: exit=%d, said %d times\nstderr=%q\nstdout=%q", more, code, n, stderr.String(), stdout.String())
		}
		log, err := os.ReadFile(filepath.Join(base, "logs", "daemon.log"))
		if n := strings.Count(string(log), " code=collection_write_failed "); err != nil || n != i+1 {
			t.Errorf("%q: %d lines in the daemon's log, want %d: %v\n%s", more, n, i+1, err, log)
		}
	}
	lists, err := filepath.Glob(filepath.Join(base, "jobs", "*", "*", "failed-devices.txt"))
	if err != nil || len(lists) != 1 {
		t.Fatalf("the jobs' failed-devices.txt: %q %v, want one", lists, err)
	}
	if got, err := os.ReadFile(lists[0]); err != nil || string(got) != "127.0.0.1\n" {
		t.Errorf("failed-devices.txt %q %v, want the device", got, err)
	}
}
