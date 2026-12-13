package jobexec

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestMain keeps the jobs these tests run off the host (osutiltest.Isolate).
func TestMain(m *testing.M) {
	done := osutiltest.Isolate()
	code := m.Run()
	done()
	os.Exit(code)
}

// netInput answers the credential planner from NETUSER and NETPASS.
type netInput struct{}

func (netInput) LookupEnv(name string) (string, bool) {
	v, ok := map[string]string{"NETUSER": "jsmith", "NETPASS": "not-a-real-secret"}[name]
	return v, ok
}

func (netInput) Prompt(context.Context, credentialbackend.PromptRequest) (string, error) {
	return "", os.ErrNotExist
}

// exerciseRequest is what the daemon hands Run for an exercise of one
// device, every folder of the job under the test's own, with more settings.
func exerciseRequest(t *testing.T, more ...string) Request {
	t.Helper()
	return exerciseRequestOf(t, []inventory.Device{inventory.Direct("127.0.0.1", "generic", "system", 0)}, more...)
}

// exerciseRequestOf is exerciseRequest for these devices.
func exerciseRequestOf(t *testing.T, devices []inventory.Device, more ...string) Request {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	for _, d := range []string{"home", "base", "trust", "sockets"} {
		must(os.Mkdir(filepath.Join(dir, d), 0o700))
	}
	sets := []string{
		`sharedroot="none"`, `ssh.transports.system="/bin/false"`, "audit.journald-required=false", "output.min-free-bytes-after-job=0", `timezone="UTC"`, `watch.refresh="250ms"`,
	}
	for key, name := range map[string]string{
		"basedir": "base", "spooldir": "spool", "scoreboards": "sb", "sessions.shared-capacity-root": "cap", "ssh.known-hosts-file": "trust/known_hosts", "ssh.control-path-root": "sockets", "audit.file": "audit.jsonl",
	} {
		sets = append(sets, key+`="`+filepath.Join(dir, name)+`"`)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: filepath.Join(dir, "home"), SkipAuto: true, Environment: []string{}, Sets: append(sets, more...)})
	must(err)
	operator := credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: filepath.Join(dir, "home")}
	now, ctx := time.Now(), context.Background()
	set := planner.TargetSet{Devices: devices, Order: executionplan.OrderDefault}
	draft, err := planner.Draft(ctx, cfg, operator, set, planner.DraftOptions{ActivityType: "run", Commands: []string{"show clock"}, Follow: true}, now)
	must(err)
	cp, err := planner.NewCredentialPlanner(cfg, operator, set.Devices, now, planner.CredentialOptions{Input: netInput{}})
	must(err)
	defer cp.Destroy()
	must(cp.Resolve(ctx, draft))
	bound, err := cp.Bind(draft)
	must(err)
	final, err := executionplan.Finalize(bound, now)
	must(err)
	id := osutil.JobIDStamp(now, time.UTC) + "-00"
	header, err := planner.Header(final, id, executionplan.ModeExercise)
	must(err)
	pkg, err := cp.Package(final, header, executionplan.EndpointLocal, "ops01", now)
	must(err)
	t.Cleanup(pkg.Destroy)
	ref, projection, err := planner.PackageReference(pkg)
	must(err)
	commit, err := planner.CommitHeader(final, id, executionplan.ModeExercise, ref)
	must(err)
	return Request{
		Plan: final, Header: commit, Package: projection, Grants: pkg, Protection: executionplan.ProtectionLocalPeer, Mode: executionplan.ModeExercise,
		Config: cfg, Operator: operator, Quiet: true, Daemon: true, ActivityType: "run", ActivityID: id,
	}
}

// blockReport puts a folder where the exercise writes its report, so the
// write fails and the rest of the job's folder takes every file.
func blockReport(t *testing.T, dir string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, ExerciseReportName), 0o700); err != nil {
		t.Error(err)
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// TestAnAcceptedExerciseThatFailsEnds: an exercise that fails after its
// acceptance, its report refused or not written, ends as every job does. The
// result names the job and its folder, with the failure's own exit and
// error; the summary is a finished job's, error, every device not started,
// the same on disk; the scoreboard is final, its heartbeat stopped; and the
// audit has one start and one end. A cancel accepted on the way is in the
// summary's block, and a summary that cannot be written changes neither the
// error nor the result's summary.
func TestAnAcceptedExerciseThatFailsEnds(t *testing.T) {
	for _, c := range []struct {
		name       string
		request    func(*Request)
		onAccepted func(t *testing.T, dir string)
		cancel     bool
		code       string
		exit       int
		noSummary  bool
	}{
		{name: "report not written", onAccepted: blockReport, code: "output_manifest_write_failed", exit: exitcode.ExitOutputFailure},
		{name: "report refused", request: func(r *Request) { r.Package = credentialpackage.SafePackageProjection{} }, code: "plan_report_invalid", exit: exitcode.ExitGenericError},
		{name: "cancelled on the way", onAccepted: blockReport, cancel: true, code: "output_manifest_write_failed", exit: exitcode.ExitOutputFailure},
		{name: "no file written", noSummary: true, code: "output_manifest_write_failed", exit: exitcode.ExitOutputFailure, onAccepted: func(t *testing.T, dir string) {
			blockReport(t, dir)
			for _, name := range []string{"summary.json", "metrics.json"} {
				_ = os.Remove(filepath.Join(dir, name))
				if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
					t.Error(err)
				}
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			req := exerciseRequest(t)
			if c.request != nil {
				c.request(&req)
			}
			ctx, cancel := context.WithCancelCause(context.Background())
			defer cancel(nil)
			var dir string
			req.OnAccepted = func(d string, commands *os.File, _ []string) {
				commands.Close()
				dir = d
				if c.onAccepted != nil {
					c.onAccepted(t, d)
				}
				if c.cancel {
					cancel(JobCancelRequest{Reason: "wrong change window", RequestedAt: time.Now(), RequestID: "request"}.Cause())
				}
			}
			result := Run(ctx, req, IO{})
			if dir == "" {
				t.Fatalf("not accepted: %+v", result)
			}
			if result.JobID != req.ActivityID || result.ActivityID != req.ActivityID || result.ArtifactDir != dir || result.ExitCode != c.exit || result.ExitName != exitcode.ExitName(c.exit) || !strings.HasPrefix(result.Error, c.code+": ") {
				t.Errorf("result: job=%q activity=%q dir=%q exit=%d (%s) error=%q\nwant job %s in %s, exit %d, %s", result.JobID, result.ActivityID, result.ArtifactDir, result.ExitCode, result.ExitName, result.Error, req.ActivityID, dir, c.exit, c.code)
			}
			s := result.Summary
			canarytest.SchemaParity(t, "../../schema/job-summary.schema.json", s)
			if s.JobID != req.ActivityID || s.FinalStatus != "error" || s.ExitCode != c.exit || !slices.Equal(s.TerminalCauses, []string{result.Error}) || s.EndedAt.Before(s.StartedAt) {
				t.Errorf("summary: job=%q final_status=%q exit=%d causes=%q", s.JobID, s.FinalStatus, s.ExitCode, s.TerminalCauses)
			}
			if want := map[string]int{"total": 1, "done": 0, "not_started": 1}; !maps.Equal(s.DeviceCounts, want) || !slices.Equal(s.Devices, []records.SummaryDevice{{Name: "127.0.0.1", Outcome: "not_started"}}) {
				t.Errorf("summary: device_counts=%v devices=%v", s.DeviceCounts, s.Devices)
			}
			if path, ok := s.Paths["exercise"]; ok {
				t.Errorf("the summary names a report that was not written: %s", path)
			}
			if (s.Cancellation != nil) != c.cancel {
				t.Errorf("cancellation=%+v", s.Cancellation)
			}
			if !c.noSummary {
				var onDisk records.Summary
				readJSON(t, filepath.Join(dir, "summary.json"), &onDisk)
				got, _ := json.Marshal(onDisk)
				if want, err := json.Marshal(s); err != nil || !bytes.Equal(got, want) {
					t.Errorf("summary.json %s\nwant the result's %s (%v)", got, want, err)
				}
				if _, err := os.Stat(filepath.Join(dir, "metrics.json")); err != nil {
					t.Errorf("the sampler's end: %v", err)
				}
			}
			var board records.ScoreboardSnapshot
			boardPath := filepath.Join(req.Config.String("scoreboards"), req.ActivityID+".json")
			readJSON(t, boardPath, &board)
			if want := (records.Counts{Total: 1, NotStarted: 1}); board.Status != "error" || board.EndedAt == nil || board.Counts != want {
				t.Errorf("scoreboard: status=%s ended_at=%v counts=%+v", board.Status, board.EndedAt, board.Counts)
			}
			data, err := os.ReadFile(req.Config.String("audit.file"))
			if err != nil {
				t.Fatal(err)
			}
			canarytest.SchemaParityLines(t, "../../schema/audit.schema.json", data)
			var events []string
			for line := range strings.Lines(string(data)) {
				var e records.AuditRecord
				if err := json.Unmarshal([]byte(line), &e); err != nil {
					t.Fatal(err)
				}
				events = append(events, strings.TrimSpace(e.EventName+" "+e.Outcome))
				if e.EventName == "run.end" && (e.Result["reason"] != result.Error || e.Result["exit_code"] != float64(c.exit)) {
					t.Errorf("run.end result: %v", e.Result)
				}
				// No device was ready or contacted, and no report is named.
				if e.EventName == "run.end" && !maps.Equal(e.Details, map[string]any{"device_contacted": false, "device_count": 1.0}) {
					t.Errorf("run.end details: %v", e.Details)
				}
			}
			if !slices.Equal(events, []string{"run.start", "run.end error"}) {
				t.Errorf("audit events %q, want one start and one end", events)
			}
			// A stopped heartbeat writes nothing more: the scoreboard, removed,
			// stays removed through several of its intervals.
			if err := os.Remove(boardPath); err != nil {
				t.Fatal(err)
			}
			refresh := req.Config.Duration("watch.refresh")
			for end := time.Now().Add(4 * refresh); time.Now().Before(end); time.Sleep(refresh / 10) {
				if _, err := os.Stat(boardPath); err == nil {
					t.Fatalf("the heartbeat still writes %s after the exercise returned %q", boardPath, result.Error)
				}
			}
		})
	}
}

// TestABorderThatCannotBeRenderedIsRefusedBeforeAcceptance: a load refuses
// such a border, but a daemon's job runs under its plan's configuration
// block, which another client may have written: the job is refused, and
// nothing of it is written.
func TestABorderThatCannotBeRenderedIsRefusedBeforeAcceptance(t *testing.T) {
	req := exerciseRequest(t)
	values := req.Config.ValueMap()
	values["display.run.border"] = "<repeat:-:0>"
	var err error
	if req.Config, err = configload.FromValues(values); err != nil {
		t.Fatal(err)
	}
	req.Mode = executionplan.ModeLive
	req.OnAccepted = func(string, *os.File, []string) { t.Error("accepted") }
	result := Run(context.Background(), req, IO{})
	if result.ExitCode != exitcode.ExitConfigValidationError || !strings.HasPrefix(result.Error, "display_repeat_count_invalid: ") {
		t.Errorf("exit=%d error=%q", result.ExitCode, result.Error)
	}
	if days, err := os.ReadDir(req.Plan.Output.Root); err != nil || len(days) != 0 {
		t.Errorf("the refused job's folder: %v %v", days, err)
	}
	for _, key := range []string{"scoreboards", "audit.file"} {
		if _, err := os.Stat(req.Config.String(key)); !os.IsNotExist(err) {
			t.Errorf("%s of the refused job: %v", key, err)
		}
	}
}
