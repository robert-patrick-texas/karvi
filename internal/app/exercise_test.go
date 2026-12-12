package app

import (
	"bytes"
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
