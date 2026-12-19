package configload

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/termtext"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
)

// TestSourceShowsControlsAsText: a configuration file's name, and a key it
// holds, show their controls as text where karvi names them, in an error and
// in config show: a source with a line and without one, an os error's path in
// the cause, and two locks of equal weight.
func TestSourceShowsControlsAsText(t *testing.T) {
	src := SourceRef{Layer: "global", Path: "/srv/karvi/conf.d/" + termtexttest.Hostile + ".toml", Line: 3}
	want := "/srv/karvi/conf.d/" + termtexttest.Shown + ".toml:3"
	if got := src.String(); got != want {
		t.Errorf("source:\ngot  %q\nwant %q", got, want)
	}
	if got := newError("config_unknown_key", "unknown configuration key", termtexttest.Hostile, src, nil).Error(); got != "config_unknown_key: unknown configuration key for "+termtexttest.Shown+" at "+want {
		t.Errorf("error: %q", got)
	}
	path, shown := src.Path, "/srv/karvi/conf.d/"+termtexttest.Shown+".toml"
	if got := (SourceRef{Layer: "global", Path: path}).String(); got != shown {
		t.Errorf("source without a line:\ngot  %q\nwant %q", got, shown)
	}
	cause := &fs.PathError{Op: "open", Path: path, Err: fs.ErrPermission}
	if got, want := newError("config_read_error", "cannot read configuration file", "", SourceRef{Layer: "global", Path: path}, cause).Error(), "config_read_error: cannot read configuration file at "+shown+": open "+shown+": permission denied"; got != want {
		t.Errorf("os error:\ngot  %q\nwant %q", got, want)
	}
	_, err := winningLock([]LockDecl{{Pattern: "*.x", Source: SourceRef{Path: path, Line: 1}}, {Pattern: "*.x", Source: SourceRef{Path: "b", Line: 2}}}, "a.x")
	if want := `"*.x" at ` + shown + `:1 and "*.x" at b:2 both match "a.x"`; err == nil || err.Error() != want {
		t.Errorf("locks:\ngot  %q\nwant %q", fmt.Sprint(err), want)
	}
}

// TestIncludeCycleShowsControlsAsText: an include cycle through a folder's
// file names the file as text, in the chain and in its source.
func TestIncludeCycleShowsControlsAsText(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "conf")
	root := filepath.Join(dir, "root.toml")
	if err := os.Mkdir(conf, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root, []byte("@include "+conf+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conf, termtexttest.Hostile+".toml"), []byte("@include "+root+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Load(Options{HomeDir: dir, SkipAuto: true, Environment: []string{}, ExplicitRoots: []string{root}})
	shown := filepath.Join(conf, termtexttest.Shown+".toml")
	want := "config_include_cycle: circular include: " + root + " -> " + shown + " -> " + root + " at " + shown + ":1"
	var ce *Error
	if !errors.As(err, &ce) || ce.Code != "config_include_cycle" || err.Error() != want {
		t.Errorf("include cycle:\ngot  %q\nwant %q", fmt.Sprint(err), want)
	}
}

// TestOptionalIncludeMissingShowsControlsAsText: the warning for a missing
// optional include names the including file and the target in their shown form.
func TestOptionalIncludeMissingShowsControlsAsText(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, termtexttest.Hostile+".toml")
	// The target's name is a line of the including file: an ESC, no line break.
	missing := filepath.Join(dir, "rtr"+string(rune(27))+"[31m-gone.toml")
	if err := os.WriteFile(root, []byte("@include? "+missing+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := Load(Options{HomeDir: dir, SkipAuto: true, Environment: []string{}, ExplicitRoots: []string{root}})
	if err != nil {
		t.Fatal(err)
	}
	want := "optional include missing: " + filepath.Join(dir, termtexttest.Shown+".toml") + ":1 -> " + termtext.Visible(missing)
	if !slices.Contains(snap.Warnings, want) {
		t.Errorf("warnings %q\nwant %q", snap.Warnings, want)
	}
}
