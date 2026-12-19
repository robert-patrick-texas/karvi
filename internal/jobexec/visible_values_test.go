package jobexec

import (
	"bytes"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/termtext/termtexttest"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestDebugLineShowsControlsAsText: a --debug line shows a value's controls
// as text, so it stays one line and the terminal acts on none.
func TestDebugLineShowsControlsAsText(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{"display.timestamp=hh:mm:ss"}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	DebugLogger(true, cfg, &out)("prompt " + termtexttest.Hostile)
	if got := out.String(); !strings.HasSuffix(got, " DEBUG prompt "+termtexttest.Shown+"\n") {
		t.Errorf("%q", got)
	}
}

// TestPingDebugLinesShowControlsAsText: a ping's --debug lines show the
// controls of a record's detail, source and notice as text.
func TestPingDebugLinesShowControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	p := &records.PingReport{Outcomes: []records.PingOutcome{{Sequence: 1, Status: records.PingError, Detail: v, From: v}}}
	got := strings.Join(PingDebugLines(p, []records.Notice{{Message: v}}), "\n")
	if want := "karvi: ping(1) error: " + shown + ", from " + shown + "\nkarvi: " + shown; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestHostKeyLinesShowControlsAsText: a host-key line shows the controls of
// a record's key type, unread key types and cause as text.
func TestHostKeyLinesShowControlsAsText(t *testing.T) {
	const v, shown = termtexttest.Hostile, termtexttest.Shown
	notices := []records.Notice{
		{Code: "host_key_enrolled", Details: map[string]any{"key_type": v, "unread_key_types": []any{v}}},
		{Code: "host_key_not_compared", Details: map[string]any{"cause": v}},
	}
	got := strings.Join(HostKeyLines("r1", notices, display.LineStyle{}), "\n")
	if want := "! ssh accepted new host-key r1 (" + shown + "); cannot read stored " + shown + "\n! ssh host-key r1 not compared: " + shown; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestGatherCheckShowsControlsAsText: a forged line read back is refused with
// its device, status, code, signal and digests shown as text, so a value
// starts no line of its own below the refusal.
func TestGatherCheckShowsControlsAsText(t *testing.T) {
	v := termtexttest.Hostile
	g := newGatherer(nil, nil)
	g.names = []string{v}
	group := &gatherGroup{key: answerKey{status: "success", output: "ab12"}, first: 1}
	rec := &records.CommandRecord{Sequence: 2, Device: records.DeviceProjection{CanonicalName: v}, Status: v, OutputSHA256: v, Error: &records.StructuredError{Code: v}, ExitSignal: &v, StderrSHA256: &v}
	msg := g.check("commands.jsonl", group, rec).Error()
	if strings.Count(msg, termtexttest.Shown) != 7 || strings.Count(msg, "\n") != 2 {
		t.Errorf("%q", msg)
	}
}
