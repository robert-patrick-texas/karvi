package display

import (
	"strings"
	"testing"
	"time"
)

// TestHeaderValuesAreVisible: a header or footer line shows each of its values
// with the characters that a terminal acts on or does not show as text, so a
// device has the same name there as in every other display; the line is laid
// out at the width that it then takes.
func TestHeaderValuesAreVisible(t *testing.T) {
	f, err := NewFormatter(DefaultTimestampPattern, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	const raw, shown = "a\u200bb\x1b\u202e", `a\u200bb\x1b\u202e`
	values := Values{Target: raw, Address: raw, Platform: raw, User: raw, AuthBackend: raw, Transport: raw, ReferenceID: raw, ExitStatus: raw,
		Artifacts: raw, Status: raw, RTT1: raw, RTT2: raw, Result: raw, Transcript: raw, Collection: raw, Targets: raw}
	for _, name := range []string{"target", "address", "platform", "user", "auth-backend", "transport", "reference-id", "exit-status",
		"artifacts", "status", "rtt1", "rtt2", "result", "transcript", "collection", "targets"} {
		template := "! <" + name + ">"
		plain, err := f.RenderLine(template, values)
		if err != nil || plain != "! "+shown {
			t.Errorf("%s: %q, %v; want %q", template, plain, err, "! "+shown)
		}
		styled, err := f.RenderStyledLine(template, values, LineStyle{Enabled: true, Target: "cyan", Value: "green"})
		if err != nil || StripANSI(styled) != "! "+shown {
			t.Errorf("%s in colour: %q, %v; want %q", template, styled, err, "! "+shown)
		}
	}
	const template = "! <target> user=<user>"
	full := strings.ReplaceAll(strings.ReplaceAll(template, "<target>", shown), "<user>", shown)
	for width, want := range map[int]string{len(full): full, len(full) - 1: "! " + shown + "\nuser=" + shown} {
		lines, err := f.RenderStyledLines(template, values, LineStyle{}, width)
		if err != nil || strings.Join(lines, "\n") != want {
			t.Errorf("at %d: %q, %v; want %q", width, lines, err, want)
		}
	}
}

// TestHeaderKeepsTheSitesOwnText: the text of a template and of the timestamp's
// pattern is the site's own, and is written as the configuration holds it.
func TestHeaderKeepsTheSitesOwnText(t *testing.T) {
	f, err := NewFormatter("yyyy-mm-dd\u00a0hh:mm:ss", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	values := Values{Timestamp: time.Date(2026, 12, 14, 1, 2, 3, 0, time.UTC), Target: "rtr1"}
	got, err := f.RenderStyledLine("\u00bb\u00a0<timestamp> <target>", values, LineStyle{})
	if want := "\u00bb\u00a02026-12-14\u00a001:02:03 rtr1"; err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}
