package app

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
)

// TestDaemonPathLinesShowControlsAsText: the job's folder, as the daemon
// names it, and a cancel's reason, from summary.json, show their controls as
// text. ArtifactsLabel names the folder in the accepted, ended, cancelled and
// continues lines.
func TestDaemonPathLinesShowControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	for _, c := range []struct{ got, want string }{
		{ArtifactsLabel(v), shown},
		{CancelledLine("j", v, "/srv/j"), "job j cancelled: " + shown + "; artifacts /srv/j"},
		{InterruptedLine("j", v, "continues", configload.Snapshot{}, false), "interrupted: job j continues; artifacts " + shown + "; run \"karvi job follow j\" again or read " + shown + "/summary.json when it ends"},
	} {
		if c.got != c.want {
			t.Errorf("got  %q\nwant %q", c.got, c.want)
		}
	}
}

// TestDaemonJobIDShowsControlsAsText: the job ID, as the daemon names it,
// shows its controls as text in the daemon path's interrupted, cancelled,
// ended, continues and accepted lines.
func TestDaemonJobIDShowsControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	for _, c := range []struct{ got, want string }{
		{InterruptedLine(v, "", "continues", configload.Snapshot{}, false), "interrupted: job " + shown + " continues; run \"karvi job follow " + shown + "\" again or read its summary.json when it ends"},
		{CancelledLine(v, "", "/srv/j"), "job " + shown + " cancelled; artifacts /srv/j"},
		{EndedLine(v, "/srv/j", &EndedError{Exit: 111, Err: errors.New("lost")}), "job " + shown + " ended exit=111; artifacts /srv/j"},
		{ContinuesLine(v, "/srv/j"), "job " + shown + " continues in the daemon; artifacts /srv/j"},
		{AcceptedLine("run", v, "/srv/j"), "run " + shown + " accepted artifacts=/srv/j"},
	} {
		if c.got != c.want {
			t.Errorf("got  %q\nwant %q", c.got, c.want)
		}
	}
}

// TestReceiptShowsFolderAsText: the text receipt of --detach shows the job's
// ID and folder, as the daemon names them, as text; the json form keeps
// their bytes.
func TestReceiptShowsFolderAsText(t *testing.T) {
	r := ipc.JobReceipt{JobID: termtexttest.Hostile, ArtifactDir: "/srv/" + termtexttest.Hostile}
	var b strings.Builder
	if err := renderReceipt(&b, "text", r); err != nil {
		t.Fatal(err)
	}
	if want := "job_id: " + termtexttest.Shown + "\nartifact_dir: /srv/" + termtexttest.Shown + "\n"; b.String() != want {
		t.Errorf("got  %q\nwant %q", b.String(), want)
	}
	b.Reset()
	var back ipc.JobReceipt
	if err := renderReceipt(&b, "json", r); err != nil || json.Unmarshal([]byte(b.String()), &back) != nil || back.JobID != r.JobID || back.ArtifactDir != r.ArtifactDir {
		t.Errorf("json: %v %q", err, b.String())
	}
}
