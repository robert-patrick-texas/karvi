package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/completion"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
)

// TestSetupTab covers setup tab at the command: without
// root the command is refused before anything is looked at; as root (stood
// in for) the script is written at 0644 and reported created, a second run
// reports exists, an older karvi script is replaced and reported updated, a
// site's own file is reported and left, and a missing completions directory
// is refused with the package named, or made when the package is installed.
// A link or a file at its name is refused as not a folder and left. The
// script's first line is the marker.
func TestSetupTab(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bash_completion.d")
	savedDir, savedLibrary, savedRoot := completionDir, completionLibrary, setupIsRoot
	completionDir, completionLibrary = dir, filepath.Join(t.TempDir(), "bash_completion")
	t.Cleanup(func() { completionDir, completionLibrary, setupIsRoot = savedDir, savedLibrary, savedRoot })
	path := filepath.Join(dir, "karvi")
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := Main(args, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	setupIsRoot = func() bool { return false }
	if code, _, errText := run("setup", "tab"); code != exitcode.ExitPermissionError || !strings.Contains(errText, "setup_requires_root") || !strings.Contains(errText, "sudo karvi setup tab") {
		t.Fatalf("not root: %d %q", code, errText)
	}
	setupIsRoot = func() bool { return true }
	if code, _, errText := run("setup", "tab"); code != exitcode.ExitDependencyError || !strings.Contains(errText, "setup_completion_dir_missing") || !strings.Contains(errText, "bash-completion") {
		t.Fatalf("no directory: %d %q", code, errText)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("no directory and no package, and something was made: %v", err)
	}
	// The package is installed and did not make the directory: setup tab
	// makes it, 0755 under any umask, since every operator's shell reads it.
	if err := os.WriteFile(completionLibrary, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errText := run("--quiet", "setup", "tab"); code != 0 || out != "" || errText != "" {
		t.Fatalf("quiet, the directory made: %d %q %q", code, out, errText)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	// A link or a file at the directory's name is named as not a folder, and
	// it, and where the link leads, are left as they are.
	for name, place := range map[string]func() error{
		"link": func() error { return os.Symlink(dir+"-elsewhere", dir) },
		"file": func() error { return os.WriteFile(dir, []byte("the site's own\n"), 0o644) },
	} {
		if err := place(); err != nil {
			t.Fatal(err)
		}
		if code, out, errText := run("setup", "tab"); code != exitcode.ExitDependencyError || out != "" || !strings.Contains(errText, "setup_completion_dir_missing") || !strings.Contains(errText, dir+" exists and is not a folder") || strings.Contains(errText, "install") {
			t.Fatalf("a %s at the directory's name: %d %q %q", name, code, out, errText)
		}
		target, _ := os.Readlink(dir)
		data, _ := os.ReadFile(dir)
		if _, err := os.Lstat(dir + "-elsewhere"); !os.IsNotExist(err) || name == "link" && target != dir+"-elsewhere" || name == "file" && string(data) != "the site's own\n" {
			t.Fatalf("the %s was changed: %q %q %v", name, target, data, err)
		}
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
	}
	// A directory that cannot be looked at (its parent is a file) is refused
	// too.
	completionDir = filepath.Join(completionLibrary, "bash_completion.d")
	if code, out, errText := run("setup", "tab"); code != exitcode.ExitDependencyError || out != "" || !strings.Contains(errText, "setup_completion_dir_missing") {
		t.Fatalf("a parent that is a file: %d %q %q", code, out, errText)
	}
	completionDir = dir
	umask := syscall.Umask(0o077)
	code, out, errText := run("setup", "tab")
	syscall.Umask(umask)
	if code != 0 || errText != "" || out != "created  "+dir+"  mode 0755\ncreated  "+path+"  mode 0644\n" {
		t.Fatalf("as root: %d %q %q", code, out, errText)
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o755 {
		t.Fatalf("the directory made: %v %v", fi, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != completionScript {
		t.Fatalf("the file is not the script: %v", err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != completionMode {
		t.Errorf("mode %o", fi.Mode().Perm())
	}
	// The shape: the marker first, the hidden word called on the command
	// bash names ($1), and the one function registered for the three commands.
	if !strings.HasPrefix(completionScript, "# karvi bash completion") || !strings.Contains(completionScript, `"$1" `+completion.Word) || !strings.HasSuffix(completionScript, "complete -F _karvi karvi\ncomplete -F _karvi karvi-prune\ncomplete -F _karvi karvi-audit\n") {
		t.Error("the script's shape")
	}
	if code, out, _ = run("setup", "tab"); code != 0 || out != "exists   "+path+"  mode 0644\n" {
		t.Fatalf("second run: %d %q", code, out)
	}
	if code, out, _ = run("--quiet", "setup", "tab"); code != 0 || out != "" {
		t.Fatalf("quiet: %d %q", code, out)
	}
	// An older karvi script is replaced.
	if err := os.WriteFile(path, []byte(completionMarker+"\n_karvi() { :; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, _ = run("setup", "tab"); code != 0 || out != "updated  "+path+"  mode 0644\n" {
		t.Fatalf("older script: %d %q", code, out)
	}
	if data, _ := os.ReadFile(path); string(data) != completionScript {
		t.Error("the older script was not replaced")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != completionMode {
		t.Errorf("mode after the update %o", fi.Mode().Perm())
	}
	// A site's own file is left as it is.
	if err := os.WriteFile(path, []byte("# the site's own\ncomplete -W 'run login' karvi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errText = run("setup", "tab"); code != exitcode.ExitPermissionError || !strings.Contains(errText, "setup_completion_mismatch") {
		t.Fatalf("site's file: %d %q", code, errText)
	}
	if data, _ := os.ReadFile(path); !strings.HasPrefix(string(data), "# the site's own") {
		t.Error("the site's file was changed")
	}
	if code, out, _ = run("setup", "tab", "--help"); code != 0 || !strings.Contains(out, "sudo karvi setup tab") {
		t.Fatalf("help: %d\n%s", code, out)
	}
}
