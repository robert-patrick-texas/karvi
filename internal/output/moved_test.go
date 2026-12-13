package output

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestAMovedFolderTakesEveryFile: another member of a group's tree renames the
// day folder of a running job and puts a link, or a folder of its own, at the
// name. Each file that the job makes, replaces, or adds to after that is in the
// job's own folder, and what the name leads to stays as it was. The folder
// commands/ is not left open.
func TestAMovedFolderTakesEveryFile(t *testing.T) {
	const day, id = "261212", "261212-214500-00"
	files := []string{"commands.jsonl", "commands.txt", "errors.jsonl", "failed-devices.txt", "manifest.json", "metrics.json", "output.r1.txt", "summary.json"}
	// taken makes a folder of the job's name in dir, with another member's
	// file at each of the job's names.
	taken := func(dir string) error {
		err := os.MkdirAll(filepath.Join(dir, id), 0o750)
		for _, name := range files {
			err = errors.Join(err, os.WriteFile(filepath.Join(dir, id, name), []byte("another member's\n"), 0o600))
		}
		return err
	}
	for _, c := range []struct {
		name string
		// put puts something at the name of the day folder in root, which leads
		// to or holds other.
		put func(root, other string) error
		// other is in the tree, not outside it.
		inside bool
	}{
		{"a link out of the tree", func(root, other string) error { return os.Symlink(other, filepath.Join(root, day)) }, false},
		{"a link in the tree", func(root, other string) error { return os.Symlink(other, filepath.Join(root, day)) }, true},
		{"a link to a folder with the job's names", func(root, other string) error {
			return errors.Join(taken(other), os.Symlink(other, filepath.Join(root, day)))
		}, false},
		{"another folder", func(root, _ string) error { return taken(filepath.Join(root, day)) }, false},
	} {
		for _, early := range []bool{true, false} {
			when := ", after the first record"
			if early {
				when = ", after the claim"
			}
			t.Run(c.name+when, func(t *testing.T) {
				root, other := t.TempDir(), t.TempDir()
				if c.inside {
					other = filepath.Join(root, "261211")
					if err := os.Mkdir(other, 0o750); err != nil {
						t.Fatal(err)
					}
				}
				before := ""
				swap := func() {
					t.Helper()
					if err := errors.Join(os.Rename(filepath.Join(root, day), filepath.Join(root, "aside")), c.put(root, other)); err != nil {
						t.Fatal(err)
					}
					before = osutiltest.Tree(t, other) + osutiltest.Tree(t, filepath.Join(root, day))
				}
				folder := osutiltest.Claim(t, filepath.Join(root, day, id))
				if early {
					swap()
				}
				s, err := Create(Options{Folder: folder, ID: "id"})
				if err != nil {
					t.Fatal(err)
				}
				add := func(command, status string) {
					t.Helper()
					r := records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "run", Device: records.DeviceProjection{CanonicalName: "r1"}, CommandKind: "requested", PromptBefore: "r1#", Command: command, Status: status, Output: "answer\n", OutputEncoding: "utf-8"}
					if _, err := appendRecord(s, &r); err != nil {
						t.Error(err)
					}
				}
				if !early {
					add("show clock", "success")
					swap()
				}
				plan := &executionplan.ExecutionPlan{Commands: []string{"show clock"},
					PlatformCommands: map[string]executionplan.CommandList{"ios-xe": {Commands: []string{"show clock"}}},
					TargetCommands:   map[string]executionplan.CommandList{"r1": {Commands: []string{"show clock"}}}}
				plan.Targets = []executionplan.ExecutionTarget{{TargetID: "r1"}}
				plan.Targets[0].Device.CanonicalName = "r1"
				if err := s.WriteCommands(plan); err != nil {
					t.Error(err)
				}
				if open := osutiltest.OpenPaths(t, filepath.Join(root, "aside", id, "commands")); len(open) != 0 {
					t.Errorf("still open: %v", open)
				}
				if early {
					add("show clock", "success")
				}
				add("show version", "device_error")
				for _, write := range []func(any) error{s.WriteManifest, s.WriteSummary, s.WriteMetrics, s.WriteSummary} {
					if err := write(map[string]string{"job": "this one"}); err != nil {
						t.Error(err)
					}
				}
				if err := s.Close(); err != nil {
					t.Error(err)
				}
				if s.Err() != nil {
					t.Error(s.Err())
				}
				if after := osutiltest.Tree(t, other) + osutiltest.Tree(t, filepath.Join(root, day)); after != before {
					t.Errorf("what the name leads to was\n%sand is now\n%s", before, after)
				}
				own := filepath.Join(root, "aside", id)
				for name, want := range map[string]string{
					"commands.jsonl": "show version", "errors.jsonl": "show version", "output.r1.txt": "show version", "failed-devices.txt": "r1\n",
					"manifest.json": "this one", "summary.json": "this one", "metrics.json": "this one",
					"commands.txt": "show clock\n", "commands.ios-xe.txt": "show clock\n", "commands/r1": "show clock\n",
				} {
					if got, err := os.ReadFile(filepath.Join(own, name)); err != nil || !strings.Contains(string(got), want) {
						t.Errorf("%s: %q %v", name, got, err)
					}
				}
				if entries, _ := os.ReadDir(own); len(entries) != len(files)+2 {
					t.Errorf("the job's folder holds %v", entries)
				}
				// A person reads the path by name.
				if p := s.Paths(); p.Summary != filepath.Join(root, day, id, "summary.json") {
					t.Errorf("paths %+v", p)
				}
			})
		}
	}
}
