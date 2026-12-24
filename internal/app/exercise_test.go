package app

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestAnExerciseWithoutAReport: an exercise that failed made no report, and
// the client's result is the job's, its own exit and error. A job that ended
// as an exercise has one, and a report the client cannot read is
// exercise_report_unreadable.
func TestAnExerciseWithoutAReport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exercise.json")
	for _, c := range []struct {
		status, jobError string
		jobExit          int
		want             string
		exit             int
	}{
		{"error", "plan_report_invalid: counts: wrong", exitcode.ExitGenericError, "plan_report_invalid: counts: wrong", exitcode.ExitGenericError},
		{"exercise", "", exitcode.ExitSuccess, "exercise_report_unreadable: " + path + ": open: ", exitcode.ExitOutputFailure},
	} {
		job := ActivityResult{ExitCode: c.jobExit, JobID: "261212-120000-00", ArtifactDir: dir, Summary: records.Summary{FinalStatus: c.status}, Error: c.jobError}
		var out bytes.Buffer
		got := showExercise(&out, "text", "", path, executionplan.Digest{}, job)
		if got.ExitCode != c.exit || !strings.HasPrefix(got.Error, c.want) || got.JobID != job.JobID || got.ArtifactDir != dir || out.Len() != 0 {
			t.Errorf("%s: exit=%d error=%q job=%q dir=%q stdout=%q\nwant exit %d, %s", c.status, got.ExitCode, got.Error, got.JobID, got.ArtifactDir, out.String(), c.exit, c.want)
		}
	}
}

// TestExerciseReportActsOnNoTerminal: every value of the exercise's text shows
// its control characters, a line break among them, as the dry run's does, and a
// percent sign in one is text; the JSON form is the report's, unchanged.
func TestExerciseReportActsOnNoTerminal(t *testing.T) {
	const raw, shown = "x%d\x1b]0;TITLE\a\n- r9: ready", `x%d\x1b]0;TITLE\a\n- r9: ready`
	r := records.PlanReport{
		JobID:    "j1",
		Daemons:  []executionplan.DaemonReadiness{{ExecutionEndpoint: "local", Status: executionplan.DaemonRunning, Version: "v" + raw, Build: "b" + raw}},
		Findings: []executionplan.Finding{{Severity: "warning", Code: "a_code", Message: "m" + raw}},
		Plan:     executionplan.ExecutionPlan{Targets: []executionplan.ExecutionTarget{{TargetID: "r1", Device: executionplan.DeviceProjection{CanonicalName: "R1" + raw}}, {TargetID: "r2", Device: executionplan.DeviceProjection{CanonicalName: "R2"}}}},
		Targets: []records.TargetReport{{TargetID: "r1", Readiness: "ready",
			Address:           records.AddressReport{Authority: executionplan.AddressByClient, Selected: netip.MustParseAddr("fe80::1%z" + raw)},
			CredentialBinding: records.CredentialBindingReport{Status: records.BindingBound, CredentialID: "c1", Policy: "default", Backend: "b", DeviceUsername: "u" + raw},
			IntendedTransport: records.IntendedTransport{Transport: "system", Available: records.CheckAvailable, HostKeyPolicy: "secure"},
			Findings: []executionplan.Finding{
				{Severity: executionplan.SeverityInfo, Code: "transport_assessment", Details: map[string]string{"binary": "/s" + raw}},
				{Severity: "warning", Code: "b_code", Message: "n" + raw},
			},
		}, {TargetID: "r2", Readiness: "ready",
			Address: records.AddressReport{Authority: executionplan.AddressByDaemon, Selected: netip.MustParseAddr("fe80::2%y" + raw)},
		}},
	}
	var b strings.Builder
	if err := renderExercise(&b, "text", r, "/k"+raw); err != nil {
		t.Fatal(err)
	}
	text := b.String()
	for _, want := range []string{
		" version=v" + shown + " build=b" + shown + " ", " socket=/k" + shown + "\nfinding: warning a_code m" + shown + "\n- R1" + shown + ": ready\n  address: client fe80::1%z" + shown + "\n", " user=u" + shown + "; value",
		"\n  transport: system available (/s" + shown + ") host_key=secure\n", "\n  finding: warning b_code n" + shown + "\n- R2: ready\n  address: daemon fe80::2%y" + shown + " (",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the text lacks %q:\n%q", want, text)
		}
	}
	if strings.ContainsAny(text, "\x1b\a") || strings.Contains(text, "\n- r9: ready") {
		t.Errorf("a raw control character, or a line that a value made:\n%q", text)
	}
	for _, format := range []string{"json", "jsonl"} {
		b.Reset()
		if err := renderExercise(&b, format, r, ""); err != nil {
			t.Fatal(err)
		}
		var back records.PlanReport
		if err := json.Unmarshal([]byte(b.String()), &back); err != nil || len(back.Targets) != 2 || back.Targets[0].CredentialBinding.DeviceUsername != "u"+raw {
			t.Errorf("%s: %v, not the report's user name:\n%s", format, err, b.String())
		}
	}
}
