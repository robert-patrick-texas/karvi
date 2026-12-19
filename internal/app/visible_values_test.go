package app

import (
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

// TestReceiptShowsFolderAsText: the text receipt of --detach shows the job's
// folder, as the daemon names it, as text.
func TestReceiptShowsFolderAsText(t *testing.T) {
	var b strings.Builder
	if err := renderReceipt(&b, "text", ipc.JobReceipt{JobID: "j", ArtifactDir: "/srv/" + termtexttest.Hostile}); err != nil {
		t.Fatal(err)
	}
	if want := "job_id: j\nartifact_dir: /srv/" + termtexttest.Shown + "\n"; b.String() != want {
		t.Errorf("got  %q\nwant %q", b.String(), want)
	}
}
