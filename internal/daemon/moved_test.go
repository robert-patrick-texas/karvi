package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
)

// TestAMovedJobFolderReachesEachFollower: a job whose day folder is renamed
// while a command is at the device, and which is then cancelled, gives its
// follower the warning, and one that follows after the end, but not the answer
// to another cancel, which its client prints on standard output.
func TestAMovedJobFolderReachesEachFollower(t *testing.T) {
	h := startHeldJob(t, "20s", nil)
	day, other := filepath.Dir(h.dir), t.TempDir()
	if err := errors.Join(os.Rename(day, day+".aside"), os.Symlink(other, day)); err != nil {
		t.Fatal(err)
	}
	if _, err := CancelJob(h.f.ctx(), h.f.socket, 1<<20, ipc.CancelRequest{JobID: h.jobID}); err != nil {
		t.Fatal(err)
	}
	want := "output_directory_moved: the job's folder was moved while it ran\n  was  " + h.dir + "\n  now  " + filepath.Join(day+".aside", h.jobID)
	for name, f := range map[string]followed{"live": h.waitTerminal(t, 15*time.Second), "after the end": h.f.follow(h.jobID, 0, 1<<20)} {
		if o := f.terminal.Outcome; f.err != nil || len(o.Warnings) != 1 || o.Warnings[0] != want || o.ExitCode != exitcode.ExitCancelled || o.ArtifactDir != h.dir {
			t.Errorf("%s: %v exit=%d folder=%s\n%q, want\n%q", name, f.err, o.ExitCode, o.ArtifactDir, o.Warnings, want)
		}
		canarytest.SchemaParityAt(t, "../../schema/daemon-ipc.schema.json", "#/$defs/follow_terminal", f.terminal)
	}
	after, err := CancelJob(h.f.ctx(), h.f.socket, 1<<20, ipc.CancelRequest{JobID: h.jobID})
	if err != nil || after.Outcome == nil || after.Outcome.Warnings != nil {
		t.Errorf("a cancel after the end: %+v %v", after, err)
	}
	if entries, err := os.ReadDir(other); err != nil || len(entries) != 0 {
		t.Errorf("made through the link: %v %v", entries, err)
	}
	assertAccounting(t, filepath.Join(day+".aside", h.jobID), len(h.devices), len(h.commands))
}
