package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestCollectionHook covers the collection hook at the
// runner: the hook runs in the collection directory with the replaced files
// sorted on stdin and the job in the environment, its output on stderr; a
// non-zero exit, a hook that cannot start, and one past its bound (a shell
// and its child ended together) each name their cause; nothing replaced is
// an empty stdin.
func TestCollectionHook(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "hook.out")
	t.Setenv("HOOK_OUT", out)
	script := filepath.Join(dir, "hook.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n{ echo \"pwd=$PWD\"; echo \"$KARVI_JOB_ID $KARVI_JOB_DIR $KARVI_CRUN_DIRECTORY $KARVI_CRUN_REPLACE $KARVI_CRUN_KEEP $KARVI_EXIT\"; cat; } >\"$HOOK_OUT\"\necho hook ran\nexit \"${HOOK_EXIT:-0}\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	summary := &records.CollectionSummary{Directory: dir, Replaced: 2, Kept: 1, Devices: map[string]records.CollectionDevice{
		"r2": {File: "r2", Outcome: records.CollectionReplace}, "r1": {File: "r1", Outcome: records.CollectionReplace}, "dead": {File: "dead", Outcome: records.CollectionKeep}}}
	h := collectionHook{Path: script, Timeout: 5 * time.Second, JobID: "260926-101515-00", JobDir: "/j/260926-101515-00", Exit: 101, Summary: summary}
	var stderr bytes.Buffer
	if o := h.run(context.Background(), &stderr); o.err != nil || o.exit != 0 || o.timedOut {
		t.Fatalf("a hook that exits 0: %+v", o)
	}
	if stderr.String() != "hook ran\n" {
		t.Fatalf("the hook's output goes to stderr: %q", stderr.String())
	}
	got, _ := os.ReadFile(out)
	want := "pwd=" + dir + "\n260926-101515-00 /j/260926-101515-00 " + dir + " 2 1 101\nr1\nr2\n"
	if string(got) != want {
		t.Fatalf("the hook's input:\n%s\nwant:\n%s", got, want)
	}

	t.Setenv("HOOK_EXIT", "3")
	if o := h.run(context.Background(), &stderr); o.err == nil || o.exit != 3 || !strings.Contains(o.err.Error(), "exited 3") {
		t.Fatalf("a hook that exits 3: %+v", o)
	}
	t.Setenv("HOOK_EXIT", "0")

	none := collectionHook{Path: script, Timeout: 5 * time.Second, Summary: &records.CollectionSummary{Directory: dir, Kept: 1, Devices: map[string]records.CollectionDevice{"dead": {File: "dead", Outcome: records.CollectionKeep}}}}
	if o := none.run(context.Background(), &stderr); o.err != nil {
		t.Fatalf("nothing replaced still runs the hook: %+v", o)
	}
	if got, _ := os.ReadFile(out); !strings.HasSuffix(string(got), " 0 1 0\n") {
		t.Fatalf("nothing replaced is an empty stdin: %q", got)
	}

	missing := collectionHook{Path: filepath.Join(dir, "absent"), Timeout: time.Second, Summary: summary}
	if o := missing.run(context.Background(), &stderr); o.err == nil || !strings.Contains(o.err.Error(), "could not be started") {
		t.Fatalf("a hook that cannot start: %+v", o)
	}

	slow := filepath.Join(dir, "slow.sh")
	if err := os.WriteFile(slow, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	bound := collectionHook{Path: slow, Timeout: 300 * time.Millisecond, Summary: summary}
	start := time.Now()
	o := bound.run(context.Background(), &stderr)
	if !o.timedOut || o.err == nil || !strings.Contains(o.err.Error(), "crun.after-timeout") {
		t.Fatalf("a hook past its bound: %+v", o)
	}
	if wall := time.Since(start); wall > 3*time.Second {
		t.Fatalf("the shell and its sleep were not ended together: %s", wall)
	}
}

// TestCollectionHookEndsItsGroup covers the bound on a hook whose child
// ignores SIGTERM: the shell goes at the signal, the child is killed killGrace
// later, and run returns once the hook's process group is gone.
func TestCollectionHookEndsItsGroup(t *testing.T) {
	dir := t.TempDir()
	pgid := filepath.Join(dir, "hook.pgid")
	script := filepath.Join(dir, "hook.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$$\" >\""+pgid+"\"\n(trap '' TERM; sleep 30)\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := collectionHook{Path: script, Timeout: 300 * time.Millisecond, Summary: &records.CollectionSummary{Directory: dir}}
	var stderr bytes.Buffer
	start := time.Now()
	o := h.run(context.Background(), &stderr)
	wall := time.Since(start)
	if !o.timedOut {
		t.Fatalf("a hook past its bound: %+v", o)
	}
	b, err := os.ReadFile(pgid)
	if err != nil {
		t.Fatal(err)
	}
	group, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(-group, 0); !errors.Is(err, syscall.ESRCH) {
		_ = syscall.Kill(-group, syscall.SIGKILL)
		t.Fatalf("the hook's group %d outlived run: %v", group, err)
	}
	if wall < killGrace || wall > killGrace+3*time.Second {
		t.Fatalf("run returned after %s, want the bound and killGrace", wall)
	}
}

// TestCollectionHookUnderTheInterrupt covers RunCollectionHook and the
// invocation's interrupt: one that came before the hook started (exec
// starts nothing under a done context) runs none, so nothing on stderr, no
// hook started, and no crun.after audit event, as through the daemon,
// where the interrupted follow hands the hook no summary. One while the
// hook runs ends it, "was interrupted after", and a hook that cannot start
// under a live context is "could not be started": each the warning and an
// event, outcome fail.
func TestCollectionHookUnderTheInterrupt(t *testing.T) {
	operator, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	// hook runs RunCollectionHook under ctx for a hook that says it started
	// (the file started) and waits to be ended, or for the path absent;
	// it returns stderr, whether the hook started, and the audit's
	// crun.after events, EVENT:OUTCOME.
	hook := func(t *testing.T, ctx context.Context, absent bool, cancel func()) (string, bool, []string) {
		t.Helper()
		dir := t.TempDir()
		started := filepath.Join(dir, "started")
		script := filepath.Join(dir, "hook.sh")
		if err := os.WriteFile(script, []byte("#!/bin/sh\n: >\""+started+"\"\nsleep 30\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if absent {
			script = filepath.Join(dir, "absent")
		}
		audit := filepath.Join(dir, "audit.jsonl")
		cfg, err := configload.Load(configload.Options{SkipAuto: true, HomeDir: dir, Environment: []string{}, Sets: []string{"audit.journald-required=false", fmt.Sprintf("audit.file=%q", audit), fmt.Sprintf("crun.after=%q", script)}})
		if err != nil {
			t.Fatal(err)
		}
		if cancel != nil {
			// The operator's Ctrl-C once the hook has started.
			go func() {
				for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
					if _, err := os.Stat(started); err == nil {
						break
					}
				}
				cancel()
			}()
		}
		result := ActivityResult{JobID: "261110-120000-00", ArtifactDir: filepath.Join(dir, "261110-120000-00"), ExitCode: 113, Summary: records.Summary{Collection: &records.CollectionSummary{Directory: dir}}}
		var stderr bytes.Buffer
		RunCollectionHook(ctx, CommonOptions{Config: cfg, Operator: operator}, result, &stderr)
		_, statErr := os.Stat(started)
		data, err := os.ReadFile(audit)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var events []string
		for line := range strings.Lines(string(data)) {
			var r records.AuditRecord
			if err := json.Unmarshal([]byte(line), &r); err != nil {
				t.Fatal(err)
			}
			if r.EventName == "crun.after" {
				events = append(events, r.EventName+":"+r.Outcome)
			}
		}
		return stderr.String(), statErr == nil, events
	}

	t.Run("before the hook starts", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if stderr, started, events := hook(t, ctx, false, nil); stderr != "" || started || len(events) != 0 {
			t.Fatalf("stderr=%q started=%v audit %q, want nothing", stderr, started, events)
		}
	})
	t.Run("while the hook runs", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		stderr, started, events := hook(t, ctx, false, cancel)
		if !started || !strings.Contains(stderr, "warning: crun_after_failed: ") || !strings.Contains(stderr, " was interrupted after ") || strings.Join(events, " ") != "crun.after:fail" {
			t.Fatalf("stderr=%q started=%v audit %q, want interrupted after and crun.after:fail", stderr, started, events)
		}
	})
	t.Run("a hook that cannot start", func(t *testing.T) {
		stderr, _, events := hook(t, context.Background(), true, nil)
		if !strings.Contains(stderr, "warning: crun_after_failed: ") || !strings.Contains(stderr, " could not be started: ") || strings.Join(events, " ") != "crun.after:fail" {
			t.Fatalf("stderr=%q audit %q, want could not be started and crun.after:fail", stderr, events)
		}
	})
}

// TestCollectionHookPath covers where the hook is found: `~/` is the
// operator's home, and every other value is exec's, a bare name from PATH and
// a relative path from the collection directory, a `~` inside it included.
// The warning names the path that ran.
func TestCollectionHookPath(t *testing.T) {
	operator, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	operator.Home = filepath.Join(dir, "home")
	collection := filepath.Join(dir, "collection")
	if err := os.Mkdir(collection, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(dir, "path")+":"+os.Getenv("PATH"))
	for _, c := range []struct{ value, ran string }{
		{"~/bin/hook", filepath.Join(operator.Home, "bin", "hook")},
		{"karvi-test-hook", filepath.Join(dir, "path", "karvi-test-hook")},
		{"./hook", filepath.Join(collection, "hook")},
		{"~jsmith/hook", filepath.Join(collection, "~jsmith", "hook")},
		{"hooks/~/hook", filepath.Join(collection, "hooks", "~", "hook")},
	} {
		if err := os.MkdirAll(filepath.Dir(c.ran), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(c.ran, []byte("#!/bin/sh\necho \"ran $(realpath \"$0\")\"\nexit 3\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		cfg, err := configload.Load(configload.Options{SkipAuto: true, HomeDir: operator.Home, Environment: []string{}, Sets: []string{"audit.journald-required=false", fmt.Sprintf("audit.file=%q", filepath.Join(dir, "audit.jsonl")), fmt.Sprintf("crun.after=%q", c.value)}})
		if err != nil {
			t.Fatal(err)
		}
		named := c.value
		if strings.HasPrefix(c.value, "~/") {
			named = c.ran
		}
		var stderr bytes.Buffer
		RunCollectionHook(context.Background(), CommonOptions{Config: cfg, Operator: operator}, ActivityResult{Summary: records.Summary{Collection: &records.CollectionSummary{Directory: collection}}}, &stderr)
		if got, want := stderr.String(), "ran "+c.ran+"\nwarning: crun_after_failed: "+named+" exited 3\n"; got != want {
			t.Errorf("crun.after = %q:\n%s\nwant:\n%s", c.value, got, want)
		}
	}
}

// TestCollectionHookHoldsNoDeviceCredentials: the hook has the operator's
// shell environment and the job's variables, without NETUSER, NETPASS,
// NETENABLE, and NETSUDO.
func TestCollectionHookHoldsNoDeviceCredentials(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "hook.env")
	t.Setenv("HOOK_OUT", out)
	t.Setenv("GIT_AUTHOR_NAME", "alice")
	t.Setenv("NETUSER", "jsmith")
	t.Setenv("NETPASS", "S3cret")
	t.Setenv("NETENABLE", "en-S3cret")
	t.Setenv("NETSUDO", "sudo-S3cret")
	script := filepath.Join(dir, "hook.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nenv >\"$HOOK_OUT\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := collectionHook{Path: script, Timeout: 5 * time.Second, JobID: "260926-101515-00", Summary: &records.CollectionSummary{Directory: dir}}
	var stderr bytes.Buffer
	if o := h.run(context.Background(), &stderr); o.err != nil {
		t.Fatalf("the hook: %+v %s", o, stderr.String())
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		env[line] = true
	}
	for _, want := range []string{"GIT_AUTHOR_NAME=alice", "HOOK_OUT=" + out, "KARVI_JOB_ID=260926-101515-00"} {
		if !env[want] {
			t.Errorf("the hook's environment lacks %s", want)
		}
	}
	for line := range env {
		for _, name := range []string{"NETUSER", "NETPASS", "NETENABLE", "NETSUDO"} {
			if strings.HasPrefix(line, name+"=") {
				t.Errorf("the hook's environment holds %s", line)
			}
		}
	}
}
