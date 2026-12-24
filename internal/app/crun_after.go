package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/audit"
	"github.com/robert-patrick-texas/karvi/internal/buildinfo"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/records"
)

// The collection hook, crun.after: one executable a
// site names, run by the client once a crun has ended and its display is
// printed, on the in-process path and the daemon path alike, never after a
// run or command given --cd. It runs in the
// collection directory with the replaced files' names on standard input, one
// per line, and the job in the environment; its output goes to karvi's
// standard error, after the display, so a --format jsonl standard output
// stays records only. A hook that cannot start, exits non-zero, or runs past
// crun.after-timeout is the warning crun_after_failed; the collection stands
// and the run's exit code is unchanged. The audit holds a crun.after event
// either way. A detached run has no client at its end, so no hook (the CLI's
// gate); a run without a collection summary (a follow lost, an interrupt
// through the daemon) has nothing to hand the hook; and an interrupt that
// comes before the hook starts, an interrupted in-process crun keeping its
// summary, starts none: no warning, no audit event, as through the daemon.
// One while the hook runs ends it, the warning and the event saying so.

// collectionHook is one run of crun.after: the path, the configured bound, and
// what the hook is told about the job.
type collectionHook struct {
	Path    string
	Timeout time.Duration
	JobID   string
	JobDir  string // empty under --nof
	Exit    int    // the run's exit code
	Summary *records.CollectionSummary
}

// hookOutcome is what the hook did: its exit code, how long it ran, whether
// the bound ended it, and the error a warning names (nil when it exited 0);
// or, notStarted, that the invocation's interrupt came before it started.
type hookOutcome struct {
	exit       int
	duration   time.Duration
	timedOut   bool
	err        error
	notStarted bool
}

// killGrace is how long the hook's process group has after SIGTERM before it
// is killed, and how long a killed group then has to be gone.
const killGrace = 5 * time.Second

// groupPoll is how often a signalled group is looked at.
const groupPoll = 20 * time.Millisecond

// RunCollectionHook runs crun.after for a crun that ended with a collection
// summary; without one, with the key empty, or interrupted before the hook
// starts, it does nothing. Every failure is a warning on stderr, never an
// exit code.
func RunCollectionHook(ctx context.Context, common CommonOptions, result ActivityResult, stderr io.Writer) {
	c := result.Summary.Collection
	if c == nil {
		return
	}
	// The invocation's read, the job's: the hook its configuration named.
	cfg, operator := common.Config, common.Operator
	path := cfg.String("crun.after")
	if path == "" {
		return
	}
	// `~/` is the operator's home. Any other value is exec's to find: a bare
	// name on PATH, a relative path from the collection directory. With no
	// home known the value stays as written, and the hook cannot start.
	if strings.HasPrefix(path, "~/") {
		if p, err := osutil.ResolvePath(path, operator.Home); err == nil {
			path = p
		}
	}
	h := collectionHook{Path: path, Timeout: cfg.Duration("crun.after-timeout"), JobID: result.JobID, JobDir: result.ArtifactDir, Exit: result.ExitCode, Summary: c}
	o := h.run(ctx, stderr)
	if o.notStarted {
		return
	}
	if o.err != nil {
		jobexec.WriteWarning(stderr, cfg, errorcodes.Message(o.err))
	}
	if err := writeCollectionHookAudit(cfg, operator, result, h, o); err != nil {
		jobexec.WriteWarning(stderr, cfg, "audit_write_failed: the crun.after event: "+safeError(err))
	}
}

// replacedFiles is the hook's standard input: the replaced files' names,
// sorted, one per line; empty when nothing was replaced.
func (h collectionHook) replacedFiles() string {
	files := make([]string, 0, len(h.Summary.Devices))
	for _, d := range h.Summary.Devices {
		if d.Outcome == records.CollectionReplace {
			files = append(files, d.File)
		}
	}
	if len(files) == 0 {
		return ""
	}
	sort.Strings(files)
	return strings.Join(files, "\n") + "\n"
}

// run executes the hook under its bound and returns what it did. The hook
// leads its own process group, so the bound, or the invocation's interrupt,
// ends a shell and its children together: SIGTERM to the group, then SIGKILL
// to what is left of it after killGrace; run returns once the group is gone.
func (h collectionHook) run(ctx context.Context, stderr io.Writer) hookOutcome {
	tctx, cancel := context.WithTimeout(ctx, h.Timeout)
	defer cancel()
	cmd := exec.CommandContext(tctx, h.Path)
	cmd.Dir = h.Summary.Directory
	cmd.Env = append(hookEnvironment(os.Environ()),
		"KARVI_JOB_ID="+h.JobID,
		"KARVI_JOB_DIR="+h.JobDir,
		"KARVI_CRUN_DIRECTORY="+h.Summary.Directory,
		fmt.Sprintf("KARVI_CRUN_REPLACE=%d", h.Summary.Replaced),
		fmt.Sprintf("KARVI_CRUN_KEEP=%d", h.Summary.Kept),
		fmt.Sprintf("KARVI_EXIT=%d", h.Exit))
	cmd.Stdin = strings.NewReader(h.replacedFiles())
	cmd.Stdout, cmd.Stderr = stderr, stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var signalled time.Time // set by Cancel, read after Run, which waits for it
	cmd.Cancel = func() error {
		signalled = time.Now()
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	cmd.WaitDelay = killGrace
	start := time.Now()
	err := cmd.Run()
	if cmd.Process == nil && ctx.Err() != nil {
		// The invocation's interrupt came first: exec starts no process
		// under a done context, so the hook never ran.
		return hookOutcome{notStarted: true}
	}
	o := hookOutcome{duration: time.Since(start)}
	if !signalled.IsZero() {
		endGroup(cmd.Process.Pid, signalled.Add(killGrace))
	}
	if cmd.ProcessState != nil {
		o.exit = cmd.ProcessState.ExitCode()
	}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case ctx.Err() != nil:
		o.err = errorcodes.Errorf("crun_after_failed", "%s was interrupted after %s", h.Path, o.duration.Round(time.Millisecond))
	case errors.Is(tctx.Err(), context.DeadlineExceeded):
		o.timedOut = true
		o.err = errorcodes.Errorf("crun_after_failed", "%s ran past crun.after-timeout (%s) and was ended", h.Path, h.Timeout)
	case errors.As(err, &exitErr):
		o.err = errorcodes.Errorf("crun_after_failed", "%s exited %d", h.Path, o.exit)
	default:
		o.err = errorcodes.Errorf("crun_after_failed", "%s could not be started: %v", h.Path, err)
	}
	return o
}

// hookEnvironment is the operator's shell environment, which the hook's git
// and mail read, without the device credentials NETUSER, NETPASS,
// NETENABLE, and NETSUDO (credentialbackend.NetVariables): the client
// resolved them, and the hook has no use for them.
func hookEnvironment(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, entry := range environ {
		if name, _, _ := strings.Cut(entry, "="); !slices.Contains(credentialbackend.NetVariables[:], name) {
			out = append(out, entry)
		}
	}
	return out
}

// endGroup waits for the signalled process group pgid to be gone, sending
// SIGKILL to what is left of it at deadline and waiting killGrace more: a
// process that does not die then (one in uninterruptible sleep) is left.
func endGroup(pgid int, deadline time.Time) {
	for killed := false; ; time.Sleep(groupPoll) {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		now := time.Now()
		switch {
		case !killed && !now.Before(deadline):
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
			killed, deadline = true, now.Add(killGrace)
		case killed && !now.Before(deadline):
			return
		}
	}
}

// writeCollectionHookAudit records the hook in the audit as crun.after, its
// outcome success or fail, under the job's ID: the path, the directory
// and counts, the exit code, the duration, whether the bound ended it, and
// the diagnostic.
func writeCollectionHookAudit(cfg configload.Snapshot, operator credentials.Operator, result ActivityResult, h collectionHook, o hookOutcome) error {
	sink, err := audit.New(cfg, operator.Home)
	if err != nil {
		return err
	}
	defer sink.Close()
	outcome, severity, diagnostic := "success", "info", ""
	if o.err != nil {
		outcome, severity, diagnostic = "fail", "warning", errorcodes.Message(o.err)
	}
	eventID, _ := osutil.NewID(time.Now())
	return sink.WriteAudit(records.AuditRecord{EventID: eventID, EventName: "crun.after", Timestamp: time.Now(), Outcome: outcome, Severity: severity,
		Operator:  osutil.RecordOperator(operator),
		LoginUser: operator.LoginUser,
		Process:   map[string]any{"pid": os.Getpid(), "version": buildinfo.Version, "host": hostname()},
		JobID:     result.JobID,
		Action:    map[string]any{"mode": "crun", "operation": "after"},
		Policy:    map[string]any{},
		Result:    map[string]any{"exit_code": o.exit},
		Source:    map[string]any{"client": "karvi"},
		Details:   map[string]any{"path": h.Path, "directory": h.Summary.Directory, "replace": h.Summary.Replaced, "keep": h.Summary.Kept, "duration_ms": o.duration.Milliseconds(), "timed_out": o.timedOut, "diagnostic": diagnostic}})
}
