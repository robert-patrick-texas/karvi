package jobexec

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// TestADaemonsJobKeepsTheWarningsOfItsDevices: where the text files of a
// daemon's job cannot be written, the log has a line for each device, and the
// job's result the first ten warnings and the count of the rest, before the
// one that its folder was moved. In process each is on standard error, and
// neither the log nor the result has one.
func TestADaemonsJobKeepsTheWarningsOfItsDevices(t *testing.T) {
	for _, c := range []struct {
		devices int
		daemon  bool
		moved   bool     // the day's folder is renamed while the job runs
		last    []string // how the result ends, after the devices' warnings
	}{
		{1, true, false, nil},
		{10, true, false, nil},
		{11, true, false, []string{"1 more warning is in the daemon's log"}},
		{30, true, false, []string{"20 more warnings are in the daemon's log"}},
		{30, true, true, []string{"20 more warnings are in the daemon's log", "output_directory_moved: "}},
		{30, false, false, nil},
	} {
		t.Run(fmt.Sprintf("%d devices, daemon %v, moved %v", c.devices, c.daemon, c.moved), func(t *testing.T) {
			// No job makes a connection: there is no askpass helper.
			t.Setenv("PATH", t.TempDir())
			devices := make([]inventory.Device, c.devices)
			for i := range devices {
				devices[i] = inventory.Direct(fmt.Sprintf("127.0.0.%d", i+1), "generic", "system", 0)
			}
			req := exerciseRequestOf(t, devices, `ssh.run.transport="system"`, `dispatch.default="parallel"`, "dispatch.parallel-workers=30")
			req.Mode, req.Daemon = executionplan.ModeLive, c.daemon
			req.OnAccepted = func(dir string, commands *os.File, warnings []string) {
				commands.Close()
				if len(warnings) != 0 {
					t.Errorf("at the start: %q", warnings)
				}
				for i := range devices {
					if err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("output.127-0-0-%d.txt", i+1)), 0o700); err != nil {
						t.Error(err)
					}
				}
				if day := filepath.Dir(dir); c.moved {
					if err := os.Rename(day, day+".aside"); err != nil {
						t.Error(err)
					}
				}
			}
			var stderr syncBuffer // the devices write it at one time
			var log bytes.Buffer
			req.Logger = slog.New(slog.NewTextHandler(&log, nil))
			result := Run(context.Background(), req, IO{Stderr: &stderr})
			const code = "output_text_write_failed"
			if !c.daemon {
				if n := strings.Count(stderr.String(), "warning: "+code+": "); n != c.devices || log.Len() != 0 || result.Warnings != nil {
					t.Errorf("%d on standard error; the log %q; the result %q", n, log.String(), result.Warnings)
				}
				return
			}
			if n := strings.Count(log.String(), " code="+code+" job_id="+req.ActivityID+"\n"); n != c.devices || strings.Count(log.String(), "\n") != n+strings.Count(log.String(), " code=output_directory_moved ") {
				t.Errorf("%d lines in the log:\n%s", n, log.String())
			}
			first := min(c.devices, 10)
			if len(result.Warnings) != first+len(c.last) {
				t.Fatalf("%d warnings: %q", len(result.Warnings), result.Warnings)
			}
			shown, last := result.Warnings[:first], result.Warnings[first:]
			for i, w := range c.last {
				if !strings.HasPrefix(last[i], w) {
					t.Errorf("after the devices' %q, want %q", last, c.last)
				}
			}
			if len(slices.Compact(slices.Sorted(slices.Values(shown)))) != first {
				t.Errorf("a device twice: %q", shown)
			}
			for _, w := range shown {
				if !strings.HasPrefix(w, code+": output.127-0-0-") || !strings.Contains(log.String(), strings.TrimSuffix(fmt.Sprintf("%q", w), `"`)) {
					t.Errorf("%q is not the log's", w)
				}
			}
		})
	}
}

// TestADaemonsJobSaysItsPrivateFolders: where neither shared scratch folder
// can be used, a daemon's job gives both warnings at its acceptance and to the
// log, each under its code, and not again at its end. In process each is on
// standard error once, under --debug too.
func TestADaemonsJobSaysItsPrivateFolders(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes in a closed folder")
	}
	for _, mode := range []executionplan.Mode{executionplan.ModeLive, executionplan.ModeExercise} {
		for _, daemon := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, daemon %v", mode, daemon), func(t *testing.T) {
				t.Setenv("PATH", t.TempDir())
				root := t.TempDir()
				if err := os.Chmod(root, 0o500); err != nil {
					t.Fatal(err)
				}
				saved := osutil.ScratchRoot
				osutil.ScratchRoot = root
				t.Cleanup(func() { osutil.ScratchRoot = saved })
				// A tempdir of its own: the auto chain, with root closed and this
				// basedir too long, ends at the host's /tmp/karvi-<uid>.
				req := exerciseRequest(t, `ssh.run.transport="system"`, `scoreboards="auto"`, `sessions.shared-capacity-root="auto"`, `tempdir="`+testdir.Short(t)+`"`)
				req.Mode, req.Daemon, req.Debug = mode, daemon, !daemon
				state := filepath.Join(req.Config.String("basedir"), "state")
				want := []string{
					"shared capacity root unavailable (capacity_root_unusable: mkdir " + root + "/capacity: permission denied); using private fallback " + state + "/capacity",
					"shared scoreboard directory unavailable (" + root + "/scoreboards: permission denied); using private fallback " + state + "/scoreboards",
				}
				accepted := false
				req.OnAccepted = func(_ string, commands *os.File, warnings []string) {
					accepted = true
					commands.Close()
					if daemon && !slices.Equal(warnings, want) {
						t.Errorf("at the start:\n%q, want\n%q", warnings, want)
					}
				}
				var stderr, log bytes.Buffer
				if daemon {
					req.Logger = slog.New(slog.NewTextHandler(&log, nil))
				}
				result := Run(context.Background(), req, IO{Stderr: &stderr})
				if !accepted || result.Warnings != nil {
					t.Fatalf("accepted %v (%q); at the end %q", accepted, result.Error, result.Warnings)
				}
				for i, code := range []string{"capacity_root_unusable", "scoreboard_root_invalid"} {
					if n := strings.Count(stderr.String(), want[i]); !daemon && n != 1 {
						t.Errorf("said %d times:\n%s", n, stderr.String())
					}
					if line := fmt.Sprintf("level=WARN msg=%q code=%s job_id=%s\n", want[i], code, req.ActivityID); daemon && strings.Count(log.String(), line) != 1 {
						t.Errorf("the log:\n%s\nwant once\n%s", log.String(), line)
					}
				}
			})
		}
	}
}
