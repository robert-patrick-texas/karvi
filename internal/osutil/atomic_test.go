package osutil

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The layout rule for a .json file: indented,
// multi-line, ending in a newline, HTML characters unescaped, the content
// unchanged. The .jsonl half of the rule (one compact object per line) is held
// by internal/output's line tests.
func TestAtomicJSONWritesAnIndentedFile(t *testing.T) {
	dir := t.TempDir()
	value := map[string]any{"final_status": "complete", "device_counts": map[string]int{"total": 2}, "text": "a<b>&c"}

	path := filepath.Join(dir, "summary.json")
	if err := AtomicJSON(path, value, 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"device_counts\": {\n    \"total\": 2\n  },\n  \"final_status\": \"complete\",\n  \"text\": \"a<b>&c\"\n}\n"
	if string(raw) != want {
		t.Fatalf(".json layout:\n got %q\nwant %q", raw, want)
	}
	var back map[string]any
	if err := json.Unmarshal(raw, &back); err != nil || back["final_status"] != "complete" {
		t.Fatalf("decode: %v %v", err, back)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v %v", info, err)
	}

}

// TestReplaceWorksInTheFolderHeld: through a held folder a file is replaced in
// that folder, whatever its name leads to; a link at the file's name is
// replaced, not followed; and a write that fails leaves the old file alone.
func TestReplaceWorksInTheFolderHeld(t *testing.T) {
	dir, other := filepath.Join(t.TempDir(), "job"), t.TempDir()
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	held, err := realDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	target := filepath.Join(other, "target")
	if err := errors.Join(os.WriteFile(target, []byte("theirs"), 0o600), os.Symlink(target, filepath.Join(dir, "file")), os.Rename(dir, dir+".aside"), os.Symlink(other, dir)); err != nil {
		t.Fatal(err)
	}
	fault := errors.New("no space")
	for _, want := range []error{nil, fault} {
		err := held.Replace("file", 0o640, func(w io.Writer) error {
			_, err := io.WriteString(w, "ours")
			return errors.Join(err, want)
		})
		if !errors.Is(err, want) {
			t.Errorf("%v, want %v", err, want)
		}
		file := filepath.Join(dir+".aside", "file")
		got, err := os.ReadFile(file)
		fi, statErr := os.Lstat(file)
		if err != nil || statErr != nil || string(got) != "ours" || fi.Mode() != 0o640 {
			t.Errorf("%q %v %v %v", got, fi.Mode(), err, statErr)
		}
	}
	for path, want := range map[string]string{dir + ".aside": "file", other: "target"} {
		if entries, err := os.ReadDir(path); err != nil || len(entries) != 1 || entries[0].Name() != want {
			t.Errorf("%s holds %v %v", path, entries, err)
		}
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "theirs" {
		t.Errorf("the link's target: %q %v", got, err)
	}
}

// TestReplaceFileReportsAFailedFolderSync: in a folder the operator may write in
// and not read, the file is put in place but the folder cannot be opened for its
// sync. The error says so, and no temporary file is left.
func TestReplaceFileReportsAFailedFolderSync(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any folder")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o300); err != nil {
		t.Fatal(err)
	}
	err := ReplaceFile(filepath.Join(dir, "file"), []byte("ours"), 0o640)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(err, os.ErrPermission) || !strings.Contains(err.Error(), "sync parent directory") {
		t.Errorf("%v, want the folder sync's refusal", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 || entries[0].Name() != "file" {
		t.Errorf("%s holds %v %v", dir, entries, err)
	}
}
