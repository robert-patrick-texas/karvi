package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// TestDaemonValuesShowControlsAsText: the values a daemon reports show their
// controls as text in daemon status and in the lines that name its version
// and build.
func TestDaemonValuesShowControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	if displayUnknown(v) != shown || displayNone(v) != shown {
		t.Errorf("version %q, build %q", displayUnknown(v), displayNone(v))
	}
	view := statusView
	view.Status, view.Socket, view.DaemonVersion, view.DaemonCommit, view.DaemonBuild = v, v, v, v, v
	var out bytes.Buffer
	view.render(&out, display.LineStyle{}, "")
	if strings.Count(out.String(), ": "+shown+"\n") != 5 {
		t.Errorf("status:\n%q", out.String())
	}
}

// TestConfigShowSourcesShowControlsAsText: config show --show-sources names a
// configuration file with its name's controls as text.
func TestConfigShowSourcesShowControlsAsText(t *testing.T) {
	dir := testdir.Short(t)
	cfg := filepath.Join(dir, termtexttest.Hostile+".toml")
	if err := os.WriteFile(cfg, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "base")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Main(append(append([]string{"--config", cfg}, dryRunSets(t, base)...), "config", "show", "--show-sources", "basedir"), strings.NewReader(""), &stdout, &stderr)
	if want := "source: " + filepath.Join(dir, termtexttest.Shown+".toml") + "\n"; code != 0 || !strings.Contains(stderr.String(), want) {
		t.Errorf("exit %d stderr=%q, want %q", code, stderr.String(), want)
	}
	stdout.Reset()
	stderr.Reset()
	code = Main(append(append([]string{"--config", cfg}, dryRunSets(t, base)...), "config", "validate"), strings.NewReader(""), &stdout, &stderr)
	if want := "sources: " + filepath.Join(dir, termtexttest.Shown+".toml"); code != 0 || !strings.Contains(stdout.String(), want) {
		t.Errorf("config validate: exit %d stdout=%q, want %q", code, stdout.String(), want)
	}
}
