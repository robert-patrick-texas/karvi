package output

import (
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
)

// TestDigestMismatchShowsControlsAsText: a forged record's digest is shown
// with its controls as text, so it starts no line of its own.
func TestDigestMismatchShowsControlsAsText(t *testing.T) {
	err := digestMismatch("commands.jsonl", 4, "output", termtexttest.Hostile, "ab12")
	if want := "run_output_digest_mismatch: commands.jsonl line 4's output does not match the record's digest\n  record  " + termtexttest.Shown + "\n  read    ab12"; errorcodes.Message(err) != want {
		t.Errorf("got  %q\nwant %q", errorcodes.Message(err), want)
	}
}
