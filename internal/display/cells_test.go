package display

import (
	"slices"
	"testing"
)

// TestCells: each cell's text, then plain spaces to its width; a cell
// already wider than its width gets no fill; the line is trimmed at its
// right. Under colour each text takes its role's colour, bold for label,
// warning, error, target, and address; the fill stays plain.
func TestCells(t *testing.T) {
	cells := []Cell{{"", 2, ""}, {"kex", 6, "label"}, {"toolong", 3, "muted"}, {"x", 4, "error"}, {"", 9, ""}}
	if got := (LineStyle{}).Cells(cells...); got != "  kex   toolongx" {
		t.Fatalf("%q", got)
	}
	style := LineStyle{Enabled: true, Label: "blue", Muted: "gray", Error: "red", Warning: "orange", Target: "cyan", Address: "green"}
	want := "  " + ANSIStyle("kex", "blue", true, true) + "   " + ANSIStyle("toolong", "gray", true, false) + ANSIStyle("x", "red", true, true)
	if got := style.Cells(cells...); got != want {
		t.Fatalf("%q, want %q", got, want)
	}
	for role, colour := range map[string]string{"label": "blue", "warning": "orange", "error": "red", "muted": "gray", "target": "cyan", "address": "green", "": "", "other": ""} {
		if got := style.colour(role); got != colour {
			t.Errorf("%q: %q, want %q", role, got, colour)
		}
	}
}

// TestWrapWords: words go on a line, one space between, while the line
// stays within room; a word wider than room stands alone.
func TestWrapWords(t *testing.T) {
	got := WrapWords([]string{"aa", "bb", "cc", "toolongword", "d"}, 5)
	want := [][]string{{"aa", "bb"}, {"cc"}, {"toolongword"}, {"d"}}
	if len(got) != len(want) {
		t.Fatalf("%q", got)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("%q", got)
		}
	}
	if got := WrapWords(nil, 5); got != nil {
		t.Fatalf("%q", got)
	}
}
