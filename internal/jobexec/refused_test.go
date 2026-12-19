package jobexec

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/records"
)

// setConfig changes keys of the request's configuration.
func setConfig(t *testing.T, req *Request, change map[string]any) {
	t.Helper()
	values := req.Config.ValueMap()
	for key, value := range change {
		values[key] = value
	}
	var err error
	if req.Config, err = configload.FromValues(values); err != nil {
		t.Fatal(err)
	}
}

// requestFolder is the job folder of req, as its client reserved it.
func requestFolder(t *testing.T, req Request) string {
	t.Helper()
	stamp, err := osutil.JobIDTime(req.ActivityID, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	return osutil.JobDirectory(req.Plan.Output.Root, req.ActivityID, stamp, time.UTC)
}

// TestARefusedJobLeavesNoTrace: a job refused after its folder holds files
// removes them and its scoreboard, so the client's release of the empty
// folder leaves nothing for job list to show.
func TestARefusedJobLeavesNoTrace(t *testing.T) {
	for _, c := range []struct {
		name string
		keys map[string]any
		code string
		exit int
	}{
		{"the start event cannot be written", map[string]any{"audit.file": "/dev/full", "audit.file-required": true}, "audit_write_failed", 111},
		{"the audit file cannot be opened", map[string]any{"audit.file": "/dev", "audit.file-required": true}, "audit_file_unavailable", 9},
		{"no capacity root", map[string]any{"sessions.shared-capacity-root": "/dev/null"}, "capacity_root_unusable", 9},
		{"no job folder", map[string]any{"audit.file": "/dev/full", "audit.file-required": true, "output.persist-command": false}, "audit_write_failed", 111},
	} {
		for _, mode := range []executionplan.Mode{executionplan.ModeLive, executionplan.ModeExercise} {
			if mode == executionplan.ModeExercise && c.keys["output.persist-command"] == false {
				continue // refused before anything is written
			}
			t.Run(c.name+", "+string(mode), func(t *testing.T) {
				req := exerciseRequest(t)
				req.Mode = mode
				setConfig(t, &req, c.keys)
				req.OnAccepted = func(string, *os.File, []string) { t.Error("accepted") }
				result := Run(context.Background(), req, IO{})
				if !strings.HasPrefix(result.Error, c.code+": ") || result.ExitCode != c.exit {
					t.Errorf("exit=%d error=%q", result.ExitCode, result.Error)
				}
				osutil.ReleaseJobID(requestFolder(t, req))
				for _, dir := range []string{req.Plan.Output.Root, req.Config.String("scoreboards")} {
					_ = filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
						if err == nil && path != dir {
							t.Errorf("left behind: %s", path)
						}
						return nil
					})
				}
			})
		}
	}
}

// onWarning runs at the job's insecure-policy warning, which comes between
// its claim of the folder and the files it opens there.
type onWarning func()

func (f onWarning) Write(p []byte) (int, error) { f(); return len(p), nil }

// TestARefusedJobClearsOnlyTheFolderItClaimed: a store that cannot open all
// its files leaves none; and where another member of a group's tree puts a
// link to another folder at the job folder's name, nothing in that folder is
// removed. The refused job gives its admission warning alone.
func TestARefusedJobClearsOnlyTheFolderItClaimed(t *testing.T) {
	other := t.TempDir()
	for _, name := range []string{"summary.json", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(other, name), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name   string
		do     func(dir string) error
		linked bool
	}{
		{"a folder at a file's name", func(string) error { return nil }, false},
		{"a link at the folder's name too", func(dir string) error {
			return errors.Join(os.Rename(dir, dir+".moved"), os.Symlink(other, dir))
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			req := exerciseRequest(t)
			setConfig(t, &req, map[string]any{"ssh.host-key-policy": "insecure"})
			dir := requestFolder(t, req)
			done := false
			result := Run(context.Background(), req, IO{Stderr: onWarning(func() {
				if !done {
					done = true
					// The store cannot open all its files.
					if err := errors.Join(os.Mkdir(filepath.Join(dir, "errors.jsonl"), 0o700), c.do(dir)); err != nil {
						t.Error(err)
					}
				}
			})})
			if !done || !strings.HasPrefix(result.Error, "output_store_create_failed: ") {
				t.Errorf("done=%t error=%q", done, result.Error)
			}
			if len(result.Warnings) != 1 || result.Warnings[0] != PolicyInsecureWarning() {
				t.Errorf("a refused job's warnings: %q, want its admission warning alone", result.Warnings)
			}
			for path, want := range map[string]int{other: 2, dir + ".moved": 0} {
				if entries, _ := os.ReadDir(path); len(entries) != want {
					t.Errorf("%s: %d entries, want %d", path, len(entries), want)
				}
			}
			if entries, _ := os.ReadDir(dir); !c.linked && len(entries) != 0 {
				t.Errorf("left behind: %v", entries)
			}
		})
	}
}

// TestAJobFolderInUseIsLeftAlone: the folder of another job is refused, and
// nothing in it is removed.
func TestAJobFolderInUseIsLeftAlone(t *testing.T) {
	req := exerciseRequest(t)
	other := filepath.Join(requestFolder(t, req), "summary.json")
	if err := os.MkdirAll(filepath.Dir(other), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if result := Run(context.Background(), req, IO{}); !strings.HasPrefix(result.Error, "output_directory_in_use: ") {
		t.Errorf("error=%q", result.Error)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("another job's file: %v", err)
	}
}

// TestARefusedStartHasItsEnd: a start event that one sink took and another
// refused has its end. The audit file is a FIFO, which takes each line and
// fails the sync after it, so the test reads what a sink took of a write
// that failed.
func TestARefusedStartHasItsEnd(t *testing.T) {
	req := exerciseRequest(t)
	path := filepath.Join(t.TempDir(), "audit")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	fifo, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer fifo.Close()
	setConfig(t, &req, map[string]any{"audit.file": path, "audit.file-required": true})
	result := Run(context.Background(), req, IO{})
	if !strings.HasPrefix(result.Error, "audit_write_failed: ") {
		t.Fatalf("error=%q", result.Error)
	}
	if err := fifo.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(fifo)
	for _, want := range []string{"run.start ", "run.end error"} {
		line, err := lines.ReadBytes('\n')
		if err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		var e records.AuditRecord
		if err := json.Unmarshal(line, &e); err != nil {
			t.Fatal(err)
		}
		if got := e.EventName + " " + e.Outcome; got != want || e.JobID != req.ActivityID {
			t.Errorf("event %q of job %s, want %q", got, e.JobID, want)
		}
		if e.EventName == "run.end" && (e.Result["reason"] != result.Error || e.Result["exit_code"] != float64(result.ExitCode)) {
			t.Errorf("run.end result: %v", e.Result)
		}
	}
	if err := fifo.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if line, err := lines.ReadString('\n'); err == nil {
		t.Errorf("a third event: %s", line)
	}
}
