package jobexec

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
)

// TestAMovedJobFolderIsSaidOnce: a job whose day folder is renamed while it
// runs, a link to another member's folder put at the name, keeps every file in
// its own folder and its exit, and says once, before the display's last line
// and in the daemon's log, where the folder was and is. A job whose folder
// stayed says nothing. Neither leaves the folder open.
func TestAMovedJobFolderIsSaidOnce(t *testing.T) {
	esc := "\x1b"
	for _, c := range []struct {
		name string
		// move moves the day folder; other is another member's.
		move func(day, other string) error
		// now is the day folder's new name as the warning shows it: "" where
		// the job's folder is gone, and "-" where it stayed.
		now string
	}{
		{"it stays", func(string, string) error { return nil }, "-"},
		{"a link to another folder", func(day, other string) error {
			return errors.Join(os.Rename(day, day+".aside"), os.Symlink(other, day))
		}, "DAY.aside"},
		{"a link back to it", func(day, _ string) error {
			return errors.Join(os.Rename(day, day+".aside"), os.Symlink(day+".aside", day))
		}, "DAY.aside"},
		{"a name that a terminal would act on", func(day, _ string) error { return os.Rename(day, day+"\n"+esc+"[31m") }, `DAY\n\x1b[31m`},
		{"it is removed", func(day, _ string) error { return os.RemoveAll(day) }, ""},
	} {
		for _, mode := range []executionplan.Mode{executionplan.ModeLive, executionplan.ModeExercise} {
			t.Run(c.name+", "+string(mode), func(t *testing.T) {
				// No job makes a connection: there is no askpass helper.
				t.Setenv("PATH", t.TempDir())
				req := exerciseRequest(t, `ssh.run.transport="system"`)
				req.Mode, req.Daemon, req.Quiet = mode, false, false
				dir, other := requestFolder(t, req), t.TempDir()
				day := filepath.Dir(dir)
				if err := os.Mkdir(filepath.Join(other, filepath.Base(dir)), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(other, filepath.Base(dir), "summary.json"), []byte("another member's\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				before := osutiltest.Tree(t, other)
				accepted := false
				req.OnAccepted = func(_ string, commands *os.File, _ []string) {
					accepted = true
					commands.Close()
					if err := c.move(day, other); err != nil {
						t.Error(err)
					}
				}
				var shown, log bytes.Buffer
				req.Logger = slog.New(slog.NewTextHandler(&log, nil))
				result := Run(context.Background(), req, IO{Stdout: &shown, Stderr: &shown})
				if !accepted {
					t.Fatalf("not accepted: %q", result.Error)
				}
				if after := osutiltest.Tree(t, other); after != before {
					t.Errorf("another member's folder was\n%sand is now\n%s", before, after)
				}
				// What the job ends with where its folder stays.
				exit, file := 8, ExerciseReportName
				if mode == executionplan.ModeLive {
					exit, file = 101, "output.127-0-0-1.txt"
				}
				if c.now == "" {
					exit = 111
				}
				if result.ExitCode != exit || result.ArtifactDir != dir {
					t.Errorf("exit=%d, want %d; folder %q; error=%q", result.ExitCode, exit, result.ArtifactDir, result.Error)
				}
				warning := "warning: output_directory_moved: the job's folder was moved while it ran\n  was  " + dir + "\n"
				switch c.now {
				case "-":
					warning = ""
				case "":
				default:
					warning += "  now  " + strings.Replace(c.now, "DAY", day, 1) + "/" + filepath.Base(dir) + "\n"
				}
				if n := strings.Count(shown.String(), "output_directory_moved"); !strings.Contains(shown.String(), warning) || n != strings.Count(warning, "output_directory_moved") {
					t.Errorf("shown %d times:\n%q\nwant\n%q", n, shown.String(), warning)
				}
				// A display that failed has no last line.
				if warning != "" && c.now != "" && mode == executionplan.ModeLive && !strings.Contains(shown.String(), warning+"! ") {
					t.Errorf("not before the last line:\n%s", shown.String())
				}
				if n := strings.Count(log.String(), "\n"); n != strings.Count(log.String(), "code=") || strings.Count(log.String(), "code=output_directory_moved") != strings.Count(warning, "warning: ") {
					t.Errorf("the log:\n%s", log.String())
				}
				if strings.Contains(shown.String()+log.String()+result.Error, "/proc/self/fd") {
					t.Errorf("a descriptor's path is shown:\n%s%s%s", shown.String(), log.String(), result.Error)
				}
				if c.now == "" {
					return
				}
				folders, err := filepath.Glob(day + "*/" + filepath.Base(dir))
				if open := osutiltest.OpenPaths(t, folders...); err != nil || len(folders) == 0 || len(open) != 0 {
					t.Errorf("of %q still open: %v %v", folders, open, err)
				}
				held, err := filepath.Glob(day + "*/" + filepath.Base(dir) + "/*")
				if err != nil {
					t.Fatal(err)
				}
				for _, name := range []string{"commands.jsonl", "commands.txt", "errors.jsonl", "failed-devices.txt", "manifest.json", "metrics.json", "summary.json", file} {
					if !strings.Contains(strings.Join(held, "\n")+"\n", filepath.Base(dir)+"/"+name+"\n") {
						t.Errorf("no %s in the job's folder: %q", name, held)
					}
				}
			})
		}
	}
}
