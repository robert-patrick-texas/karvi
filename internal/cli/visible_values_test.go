package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestDaemonValuesShowControlsAsText: the values a daemon reports show their
// controls as text in daemon status and in the lines that name its version
// and build.
func TestDaemonValuesShowControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	if displayUnknown(v) != shown || displayNone(v) != shown {
		t.Errorf("version %q, build %q", displayUnknown(v), displayNone(v))
	}
	view := statusView
	view.Status, view.Socket, view.DaemonVersion, view.DaemonCommit, view.DaemonBuild = v, v, v, v, v
	var out bytes.Buffer
	view.render(&out, display.LineStyle{}, "")
	if strings.Count(out.String(), ": "+shown+"\n") != 5 {
		t.Errorf("status:\n%q", out.String())
	}
}

// TestConfigShowSourcesShowControlsAsText: config show --show-sources names a
// configuration file with its name's controls as text.
func TestConfigShowSourcesShowControlsAsText(t *testing.T) {
	dir := testdir.Short(t)
	cfg := filepath.Join(dir, termtexttest.Hostile+".toml")
	if err := os.WriteFile(cfg, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "base")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Main(append(append([]string{"--config", cfg}, dryRunSets(t, base)...), "config", "show", "--show-sources", "basedir"), strings.NewReader(""), &stdout, &stderr)
	if want := "source: " + filepath.Join(dir, termtexttest.Shown+".toml") + "\n"; code != 0 || !strings.Contains(stderr.String(), want) {
		t.Errorf("exit %d stderr=%q, want %q", code, stderr.String(), want)
	}
	stdout.Reset()
	stderr.Reset()
	code = Main(append(append([]string{"--config", cfg}, dryRunSets(t, base)...), "config", "validate"), strings.NewReader(""), &stdout, &stderr)
	if want := "sources: " + filepath.Join(dir, termtexttest.Shown+".toml"); code != 0 || !strings.Contains(stdout.String(), want) {
		t.Errorf("config validate: exit %d stdout=%q, want %q", code, stdout.String(), want)
	}
}

// TestCancelLinesShowDaemonValuesAsText: job cancel's lines show the job ID
// and the final status, as the daemon names them, as text.
func TestCancelLinesShowDaemonValuesAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	ended := ipc.CancelResult{JobID: v, State: ipc.CancelStateTerminal, Outcome: &ipc.ActivityOutcome{ExitCode: exitcode.ExitOutputFailure, Summary: records.Summary{FinalStatus: v}}}
	for _, c := range []struct{ got, want string }{
		{cancelResultLine(ended), "job " + shown + " already ended: " + shown + " (exit 111); artifacts none"},
		{cancelResultLine(ipc.CancelResult{JobID: v, State: ipc.CancelStateCancelling}), "cancel requested: job " + shown + "; artifacts none"},
	} {
		if c.got != c.want {
			t.Errorf("got  %q\nwant %q", c.got, c.want)
		}
	}
}

// TestJobVerbsNameTheCauses: job follow names the summary's terminal causes
// that carry their own message (a marker such as halt:error_count is not
// named) after its text display, job cancel --follow after its ended line, and job
// cancel after its already ended line, each on its own line on standard
// error; the ended lines show the final status as text. Under --format jsonl
// job follow adds nothing. --quiet leaves out the ended lines and keeps the causes.
func TestJobVerbsNameTheCauses(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 0, nil)
	const cause = "output_manifest_write_failed: file exists"
	dir := "/tmp/jobs/" + fixtureJobID
	f.terminal = &ipc.ActivityOutcome{ExitCode: exitcode.ExitOutputFailure, ExitName: "ExitOutputFailure", ActivityID: fixtureJobID, JobID: fixtureJobID, ArtifactDir: dir, Summary: records.Summary{FinalStatus: termtexttest.Hostile, TerminalCauses: []string{cause, "halt:error_count"}}}
	causes := cause + "\n"
	var stdout, stderr bytes.Buffer
	run := func(verb func(context.Context, *Invocation, app.IO) int, inv *Invocation) int {
		stdout.Reset()
		stderr.Reset()
		return verb(context.Background(), inv, app.IO{Stdout: &stdout, Stderr: &stderr})
	}
	if got := run(jobFollow, followInvocation(t, g, fixtureJobID)); got != exitcode.ExitOutputFailure || stderr.String() != causes || !strings.HasPrefix(stdout.String(), "! exit=111 ") {
		t.Errorf("follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	if got := run(jobFollow, followInvocation(t, g, fixtureJobID, "--format", "jsonl")); got != exitcode.ExitOutputFailure || stderr.String() != "" {
		t.Errorf("follow jsonl: exit=%d stderr=%q", got, stderr.String())
	}
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID)); got != 0 || stderr.String() != causes || stdout.String() != "job "+fixtureJobID+" already ended: "+termtexttest.Shown+" (exit 111); artifacts "+dir+"\n" {
		t.Errorf("cancel: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	f.active.Store(1)
	want := "cancel requested: job " + fixtureJobID + "; artifacts " + dir + "\njob " + fixtureJobID + " ended: " + termtexttest.Shown + " (exit 111); artifacts " + dir + "\n"
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID, "--follow")); got != exitcode.ExitOutputFailure || stderr.String() != causes || stdout.String() != want {
		t.Errorf("cancel --follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	g.quiet = true
	f.active.Store(0)
	if got := run(jobFollow, followInvocation(t, g, fixtureJobID)); got != exitcode.ExitOutputFailure || stderr.String() != causes || stdout.String() != "" {
		t.Errorf("--quiet follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID)); got != 0 || stderr.String() != causes || stdout.String() != "" {
		t.Errorf("--quiet cancel: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID, "--format", "json")); got != 0 || stderr.String() != "" {
		t.Errorf("--quiet cancel json: exit=%d stderr=%q", got, stderr.String())
	}
	f.active.Store(1)
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID, "--follow")); got != exitcode.ExitOutputFailure || stderr.String() != causes || stdout.String() != "" {
		t.Errorf("--quiet cancel --follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
}

// TestCancelledJobNamesNoCause: a job that ended cancelled names no cause
// (its "halt:cancelled") after its cancelled or already ended line, which
// already says why. Under --quiet nothing is shown.
func TestCancelledJobNamesNoCause(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 0, nil)
	dir := "/tmp/jobs/" + fixtureJobID
	f.terminal = &ipc.ActivityOutcome{ExitCode: exitcode.ExitCancelled, ExitName: "ExitCancelled", ActivityID: fixtureJobID, JobID: fixtureJobID, ArtifactDir: dir, Summary: records.Summary{FinalStatus: "cancel", Cancellation: &records.Cancellation{Reason: "change of plan"}, TerminalCauses: []string{"halt:cancelled"}}}
	cancelled := "job " + fixtureJobID + " cancelled: change of plan; artifacts " + dir
	var stdout, stderr bytes.Buffer
	run := func(verb func(context.Context, *Invocation, app.IO) int, inv *Invocation) int {
		stdout.Reset()
		stderr.Reset()
		return verb(context.Background(), inv, app.IO{Stdout: &stdout, Stderr: &stderr})
	}
	if got := run(jobFollow, followInvocation(t, g, fixtureJobID)); got != exitcode.ExitCancelled || stderr.String() != cancelled+"\n" {
		t.Errorf("follow: exit=%d stderr=%q", got, stderr.String())
	}
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID)); got != 0 || stderr.String() != "" || stdout.String() != "job "+fixtureJobID+" already ended: cancel (exit 113); artifacts "+dir+"\n" {
		t.Errorf("cancel: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	f.active.Store(1)
	want := "cancel requested: job " + fixtureJobID + "; artifacts " + dir + "\n" + cancelled + " (exit 113)\n"
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID, "--follow")); got != exitcode.ExitCancelled || stderr.String() != "" || stdout.String() != want {
		t.Errorf("cancel --follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	g.quiet = true
	f.active.Store(1)
	if got := run(jobCancel, cancelInvocation(t, g, fixtureJobID, "--follow")); got != exitcode.ExitCancelled || stderr.String() != "" || stdout.String() != "" {
		t.Errorf("--quiet cancel --follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
	if got := run(jobFollow, followInvocation(t, g, fixtureJobID)); got != exitcode.ExitCancelled || stderr.String() != "" || stdout.String() != "" {
		t.Errorf("--quiet follow: exit=%d stdout=%q stderr=%q", got, stdout.String(), stderr.String())
	}
}

// TestJobFollowCauseForm: a cause is shown as a run shows its own failure
// (refusalLine): its controls as text, a line break with two spaces as the
// stacked form's next line, in the error colour where colour is on; --quiet
// shows it too, and the json form shows none.
func TestJobFollowCauseForm(t *testing.T) {
	cause := "output_manifest_write_failed: " + termtexttest.Hostile
	summary := records.Summary{FinalStatus: "error", TerminalCauses: []string{cause}}
	stacked := "output_manifest_write_failed: " + strings.Replace(termtexttest.Shown, `\n  `, "\n  ", 1) + "\n"
	always, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: []string{"display.color=always"}})
	if err != nil {
		t.Fatal(err)
	}
	coloured := refusalLine(cause, globalOptions{shown: &always}.style(&bytes.Buffer{})) + "\n"
	if !strings.HasPrefix(coloured, "\x1b[") {
		t.Fatalf("no colour under display.color=always: %q", coloured)
	}
	for _, c := range []struct {
		g      globalOptions
		format string
		want   string
	}{
		{globalOptions{}, "text", stacked},
		{globalOptions{quiet: true}, "text", stacked},
		{globalOptions{}, "json", ""},
		{globalOptions{quiet: true}, "json", ""},
		{globalOptions{shown: &always}, "text", coloured},
	} {
		var stderr bytes.Buffer
		if exit := jobFollowResult(c.g, app.IO{Stdout: &bytes.Buffer{}, Stderr: &stderr}, c.format, "j", "/a", summary, 111); exit != 111 || stderr.String() != c.want {
			t.Errorf("%s quiet=%v: exit=%d stderr=%q\nwant %q", c.format, c.g.quiet, exit, stderr.String(), c.want)
		}
	}
}

// TestJobFollowNamesNoMarker: the summary's markers, which stand for what the
// display has shown already, are not named; nor is a cause whose first word
// is not a registered code.
func TestJobFollowNamesNoMarker(t *testing.T) {
	for _, marker := range []string{"device_failures", "exercise_not_ready", "halt:error_count", "halt:cancelled", "gate:icmp_unreachable", "shutdown:daemon_shutdown", "output:display failed", "not_a_code: words"} {
		var stderr bytes.Buffer
		summary := records.Summary{FinalStatus: "error", TerminalCauses: []string{marker}}
		if exit := jobFollowResult(globalOptions{}, app.IO{Stdout: &bytes.Buffer{}, Stderr: &stderr}, "text", "j", "/a", summary, 101); exit != 101 || stderr.Len() != 0 {
			t.Errorf("%s: exit=%d stderr=%q, want none", marker, exit, stderr.String())
		}
	}
}
