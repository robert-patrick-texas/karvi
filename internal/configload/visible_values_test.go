package configload

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// TestExplainShowsControlsAsText: config show --explain shows a lock's
// pattern, the resolved place or its error, and each place passed by with its
// reason, with their controls as text.
func TestExplainShowsControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	snap, err := Load(Options{InternalOnly: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	value := snap.Values["basedir"]
	value.Lock = &LockDecl{Pattern: v, Source: SourceRef{Layer: "global", Path: "/srv/karvi.toml", Line: 2}}
	snap.Values["basedir"] = value
	resolve := func(key string) (Place, bool) {
		if key == "basedir" {
			return Place{Path: "/srv/" + v, Passed: []PassedCandidate{{"/srv/" + v, v}}}, true
		}
		return Place{Err: errors.New(v)}, true
	}
	got, err := snap.Explain([]string{"basedir", "tempdir"}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nresolved:   /srv/" + shown + "\npassed:     /srv/" + shown + ": " + shown + "\n",
		"\nlock:        " + shown + " (/srv/karvi.toml:2)\n",
		"\nresolved:   error: " + shown + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("explain:\n%s\nwant %q", got, want)
		}
	}
}

// TestUnknownEnvironmentNameShowsControlsAsText: the warning for an unknown
// KARVI__ variable, under config.reject-unknown-env false, shows its name's
// controls as text.
func TestUnknownEnvironmentNameShowsControlsAsText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "karvi.toml")
	if err := os.WriteFile(path, []byte("[config]\nreject-unknown-env = false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := Load(Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{"KARVI__" + termtexttest.Hostile + "=1"}, ExplicitRoots: []string{path}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "ignored unknown environment variable KARVI__" + termtexttest.Shown; !slices.Contains(snap.Warnings, want) {
		t.Errorf("warnings %q\nwant %q", snap.Warnings, want)
	}
}
