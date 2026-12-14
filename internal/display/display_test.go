package display

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

func TestTimestampExamples(t *testing.T) {
	value := time.Date(2026, 9, 10, 18, 7, 6, 123000000, time.FixedZone("EDT", -4*60*60))
	tests := map[string]string{
		"hh:mm:ss yyyy-mm-dd":       "18:07:06 2026-09-10",
		"dd/mm/yyyy hh:mm:ss.sss":   "10/09/2026 18:07:06.123",
		"yyyy mm dd - hh:mm:ss.sss": "2026 09 10 - 18:07:06.123",
		"YYYY-MM-DD HH:mm:ss.SSS":   "2026-09-10 18:07:06.123",
	}
	for pattern, want := range tests {
		formatter, err := NewFormatter(pattern, "America/New_York")
		if err != nil {
			t.Fatalf("%q: %v", pattern, err)
		}
		if got := formatter.Timestamp(value); got != want {
			t.Fatalf("%q = %q, want %q", pattern, got, want)
		}
	}
}

func TestTimestampMMBetweenDateAndTimeIsAmbiguous(t *testing.T) {
	for _, pattern := range []string{
		"dd-mm hh:mm",
		"yyyy-mm hh:mm",
		"hh:mm:ss mm/dd/yyyy",
		"yyyy-dd-mm hh:mm:ss",
	} {
		_, err := NewFormatter(pattern, "UTC")
		if got := errorcodes.Of(err); got != "display_timestamp_mm_ambiguous" {
			t.Errorf("%q: code %q, want display_timestamp_mm_ambiguous (%v)", pattern, got, err)
		}
	}
}

// timestampsAt formats value by each pattern in UTC and reports each that
// differs from the text it maps to.
func timestampsAt(t *testing.T, value time.Time, tests map[string]string) {
	t.Helper()
	for pattern, want := range tests {
		formatter, err := NewFormatter(pattern, "UTC")
		if err != nil {
			t.Errorf("%q: %v", pattern, err)
			continue
		}
		if got := formatter.Timestamp(value); got != want {
			t.Errorf("%q = %q, want %q", pattern, got, want)
		}
	}
}

func TestTimestampLiteralTextIsWrittenAsItIs(t *testing.T) {
	value := time.Date(2026, 10, 31, 14, 25, 9, 123456789, time.UTC)
	timestampsAt(t, value, map[string]string{
		"hh:mm:ss yyyy-MM-dd (UTC+1)":                      "14:25:09 2026-10-31 (UTC+1)",
		`hh:mm:ss \1 Jan Mon MST PM pm _2 Z07 002 15 2006`: "14:25:09 1 Jan Mon MST PM pm _2 Z07 002 15 2006",
		`yyyy-MM-dd \h\h hh`:                               "2026-10-31 hh 14",
	})
}

func TestTimestampMillisecondsWithoutADot(t *testing.T) {
	value := time.Date(2026, 10, 31, 14, 25, 9, 123456789, time.UTC)
	timestampsAt(t, value, map[string]string{
		"hh:mm:ss:sss": "14:25:09:123",
		"hh:mm:ss sss": "14:25:09 123",
		"SSS":          "123",
		"hh:mm:ss.sss": "14:25:09.123",
		"hh:mm:ss,SSS": "14:25:09,123",
	})
}

func TestThemeRoleColors(t *testing.T) {
	if got := RoleColor("dark", "accent", "default"); got != "cyan" {
		t.Fatalf("dark accent=%q, want cyan", got)
	}
	if got := RoleColor("light", "warning", "default"); got != "orange" {
		t.Fatalf("light warning=%q, want orange", got)
	}
	if got := RoleColor("dark", "warning", "blue"); got != "blue" {
		t.Fatalf("explicit override=%q, want blue", got)
	}
	old := os.Getenv("COLORFGBG")
	t.Cleanup(func() { _ = os.Setenv("COLORFGBG", old) })
	if err := os.Setenv("COLORFGBG", "0;15"); err != nil {
		t.Fatal(err)
	}
	if got := EffectiveTheme("auto"); got != "light" {
		t.Fatalf("auto theme=%q, want light", got)
	}
}

func TestLineTemplate(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	got, err := formatter.RenderLine("<target> [<address>] user=<user>", Values{Target: "r1", Address: "192.0.2.1", User: "netops"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "r1 [192.0.2.1] user=netops" {
		t.Fatalf("got %q", got)
	}
	if err := ValidateLineTemplate("<secret>"); err == nil {
		t.Fatal("expected unknown placeholder failure")
	}
	if err := ValidateLineTemplate("one\ntwo"); err == nil {
		t.Fatal("expected multiline failure")
	}
}

// TestGatherHeaderPlaceholders: <targets> and <count>, the gathered
// display's group header (display.gather.header), render plain as written
// and styled by role: the folded names in the target role, bold as a
// target is, the count a value.
func TestGatherHeaderPlaceholders(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	values := Values{Targets: "edge[1-2],router[01-04,10]", Count: 7}
	got, err := formatter.RenderLine("! <targets> (<count>)", values)
	if err != nil {
		t.Fatal(err)
	}
	if got != "! edge[1-2],router[01-04,10] (7)" {
		t.Fatalf("plain %q", got)
	}
	style := LineStyle{Enabled: true, Target: "cyan", Label: "gray", Value: "white"}
	styled, err := formatter.RenderStyledLine("! <targets> (<count>)", values, style)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\x1b[90m! \x1b[0m\x1b[1;36medge[1-2],router[01-04,10]\x1b[0m\x1b[90m (\x1b[0m\x1b[37m7\x1b[0m\x1b[90m)\x1b[0m"; styled != want {
		t.Fatalf("styled %q\nwant   %q", styled, want)
	}
}

// TestGatherHeaderNamesNotCounted: a group header's folded names are the
// job's own, however many, and the header is one line never cut, so the
// rendered line's limit does not count the <targets> value, plain or
// styled; a second copy of it and the template's other values are still
// counted, so a line made long by them is refused as before.
func TestGatherHeaderNamesNotCounted(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	style := LineStyle{Enabled: true, Target: "cyan", Label: "gray", Value: "white"}
	names := strings.Repeat("sitea-core,", 40000) + "sitea-core"
	values := Values{Targets: names, Count: 40001}
	plain, err := formatter.RenderLine("! <targets> (<count>)", values)
	if err != nil || plain != "! "+names+" (40001)" {
		t.Fatalf("plain: %d bytes, %v", len(plain), err)
	}
	// A second copy counts, so a template repeating it stays bounded.
	if _, err := formatter.RenderLine("! <targets> <targets>", values); errorcodes.Of(err) != "display_line_too_long" {
		t.Fatalf("the names twice, plain: %v", err)
	}
	if _, err := formatter.RenderStyledLine("! <targets> <targets> <targets> <targets> <targets>", values, style); errorcodes.Of(err) != "display_line_too_long" {
		t.Fatalf("the names five times, styled: %v", err)
	}
	styled, err := formatter.RenderStyledLine("! <targets> (<count>)", values, style)
	if err != nil || !strings.Contains(styled, names) || strings.Contains(styled, "\n") {
		t.Fatalf("styled: %d bytes, %v", len(styled), err)
	}
	long := Values{Targets: "edge1", Artifacts: strings.Repeat("a", maxTemplateBytes)}
	if _, err := formatter.RenderLine("! <targets> <artifacts>", long); errorcodes.Of(err) != "display_line_too_long" {
		t.Fatalf("another value past the limit, plain: %v", err)
	}
	long.Artifacts = strings.Repeat("a", 4*maxTemplateBytes)
	if _, err := formatter.RenderStyledLine("! <targets> <artifacts>", long, style); errorcodes.Of(err) != "display_line_too_long" {
		t.Fatalf("another value past the limit, styled: %v", err)
	}
}

func TestBorderRepeat(t *testing.T) {
	got, err := RenderBorder("<repeat:-:40>\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.Repeat("-", 40)+"\n" {
		t.Fatalf("got %q", got)
	}
	if _, err := RenderBorder("<repeat:-:0>"); err == nil {
		t.Fatal("expected invalid count")
	}
}

func TestStyledLineUsesDistinctSemanticColors(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	style := LineStyle{
		Enabled: true,
		Target:  "cyan", Address: "yellow", Label: "gray", Value: "white",
		Accent: "blue", Success: "green", Warning: "magenta", Error: "red", Muted: "gray",
	}
	got, err := formatter.RenderStyledLine("<target> [<address>] platform=<platform> user=<user>", Values{
		Target: "router1", Address: "192.0.2.10", Platform: "cisco_ios", User: "svc.operator",
	}, style)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\x1b[1;36mrouter1\x1b[0m",
		"\x1b[90m [\x1b[0m",
		"\x1b[1;33m192.0.2.10\x1b[0m",
		"\x1b[90m] platform=\x1b[0m",
		"\x1b[37mcisco_ios\x1b[0m",
		"\x1b[90m user=\x1b[0m",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("styled line missing %q: %q", want, got)
		}
	}
	plain := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(got, "")
	if plain != "router1 [192.0.2.10] platform=cisco_ios user=svc.operator" {
		t.Fatalf("plain projection = %q", plain)
	}
}

func TestStyledLineDisabledMatchesPlainLine(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	values := Values{Target: "r1", Address: "192.0.2.1", Platform: "generic"}
	plain, err := formatter.RenderLine("<target> [<address>] platform=<platform>", values)
	if err != nil {
		t.Fatal(err)
	}
	styled, err := formatter.RenderStyledLine("<target> [<address>] platform=<platform>", values, LineStyle{Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if styled != plain {
		t.Fatalf("disabled styled line = %q, want %q", styled, plain)
	}
}

func TestDarkThemeIdentityAndTimestampRoles(t *testing.T) {
	if got := RoleColor("dark", "target", "default"); got != "yellow" {
		t.Fatalf("dark target=%q, want yellow", got)
	}
	if got := RoleColor("dark", "address", "default"); got != "magenta" {
		t.Fatalf("dark address=%q, want magenta", got)
	}
	if got := RoleColor("dark", "label", "default"); got != "blue" {
		t.Fatalf("dark label=%q, want blue", got)
	}
	if got := RoleColor("light", "address", "default"); got != "magenta" {
		t.Fatalf("light address=%q, want magenta", got)
	}
	formatter, err := NewFormatter("hh:mm:ss", "America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	line, err := formatter.RenderStyledLine("<timestamp> <reference-id>", Values{
		Timestamp:   time.Date(2026, 9, 10, 12, 34, 56, 0, time.FixedZone("EDT", -4*60*60)),
		ReferenceID: "abc123",
	}, LineStyle{Enabled: true, Timestamp: "magenta", Accent: "blue"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "\x1b[35m12:34:56\x1b[0m") {
		t.Fatalf("timestamp did not use independent timestamp role: %q", line)
	}
	if !strings.Contains(line, "\x1b[34mabc123\x1b[0m") {
		t.Fatalf("reference did not retain accent role: %q", line)
	}
}

func TestRenderLinesMovesArtifactsToSecondLineFirst(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := formatter.RenderLines(
		"exit=<exit-code> elapsed=<elapsed> artifacts=<artifacts>",
		Values{ExitCode: 101, Elapsed: 3 * time.Second, Artifacts: "/home/operator/.local/share/karvi/jobs/a-very-long-id"},
		36,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("lines=%#v, want two", lines)
	}
	if lines[0] != "exit=101 elapsed=3s" {
		t.Fatalf("first line=%q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "artifacts=") {
		t.Fatalf("second line=%q, want artifacts element", lines[1])
	}
}

func TestRenderLinesSplitsAtElementBoundary(t *testing.T) {
	formatter, err := NewFormatter(DefaultTimestampPattern, "auto")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := formatter.RenderLines(
		"<target> [<address>] platform=<platform> user=<user>",
		Values{Target: "r1", Address: "192.0.2.10", Platform: "cisco_ios", User: "svc.operator"},
		31,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("lines=%#v, want two", lines)
	}
	if strings.Contains(lines[0], "\n") || strings.Contains(lines[1], "\n") {
		t.Fatalf("unexpected embedded newline: %#v", lines)
	}
	if strings.Contains(strings.Join(lines, "|"), "svc.|operator") {
		t.Fatalf("value was split: %#v", lines)
	}
}

func TestVisibleWidthIgnoresANSIAndCropLinesOnlyCropsContent(t *testing.T) {
	colored := "\x1b[1;33mrouter1\x1b[0m"
	if got := VisibleWidth(colored); got != len("router1") {
		t.Fatalf("visible width=%d, want %d", got, len("router1"))
	}
	if got := CropLines("----------\nshort\n", 6); got != "------\nshort\n" {
		t.Fatalf("cropped=%q", got)
	}
}

// TestCropLinesKeepsEscapesWhole: a cut through a coloured cell keeps the
// escape sequence whole at zero width and closes the colour with a reset;
// a cut before the colour opens carries no reset; a line with no escape is
// cut as before (the watch screen fits its frame this way).
func TestCropLinesKeepsEscapesWhole(t *testing.T) {
	line := "ab \x1b[36mrunning\x1b[0m cd"
	cases := map[int]string{
		6:  "ab \x1b[36mrun\x1b[0m",
		2:  "ab",
		13: "ab \x1b[36mrunning\x1b[0m cd",
		20: line,
	}
	for width, want := range cases {
		if got := CropLines(line, width); got != want {
			t.Errorf("CropLines(%q, %d) = %q, want %q", line, width, got, want)
		}
	}
	if got := CropLines("plain text", 5); got != "plain" {
		t.Errorf("plain %q", got)
	}
}

// TestColorEnabledNoColor: under auto, colour is on at a terminal unless
// NO_COLOR is set and not empty; always and never are explicit choices
// NO_COLOR does not override; the nocolor theme is off whatever the mode;
// a regular file is plain whatever the mode, and always colours a pipe.
func TestColorEnabledNoColor(t *testing.T) {
	for _, tc := range []struct {
		mode, theme, noColor string
		to                   Destination
		want                 bool
	}{
		{"auto", "dark", "", Terminal, true},
		{"auto", "dark", "1", Terminal, false},
		{"auto", "dark", "", Elsewhere, false},
		{"auto", "dark", "", File, false},
		{"always", "dark", "1", Elsewhere, true},
		{"always", "dark", "", Terminal, true},
		{"always", "dark", "", File, false},
		{"never", "dark", "", Terminal, false},
		{"always", "nocolor", "", Terminal, false},
	} {
		t.Setenv("NO_COLOR", tc.noColor)
		if got := ColorEnabled(tc.mode, tc.theme, tc.to); got != tc.want {
			t.Errorf("ColorEnabled(%s, %s, %d) with NO_COLOR=%q = %v, want %v", tc.mode, tc.theme, tc.to, tc.noColor, got, tc.want)
		}
	}
}

// TestDestinationOf: a terminal is a terminal whatever else it is, a
// regular file a file, and anything else elsewhere.
func TestDestinationOf(t *testing.T) {
	if DestinationOf(true, false) != Terminal || DestinationOf(false, true) != File || DestinationOf(false, false) != Elsewhere {
		t.Errorf("terminal %d, file %d, other %d", DestinationOf(true, false), DestinationOf(false, true), DestinationOf(false, false))
	}
}

// TestANSILinesShowsControlCharacters: a message's text may hold a name or a
// path that another person wrote. Each line shows a control character as a
// quoted string does (termtext.Visible), so that the terminal acts on none;
// the only escapes are the line's own colour, and the line breaks stay.
func TestANSILinesShowsControlCharacters(t *testing.T) {
	const (
		text = "not found\n  x\x1b]0;TITLE\x07\n  a\rb\tc\x7f\u009b0m\xff\n  é İ 日本 100%"
		want = "not found\n  x\\x1b]0;TITLE\\a\n  a\\rb\\tc\\x7f\\u009b0m\\xff\n  é İ 日本 100%"
	)
	if got := ANSILines(text, "red", false, true); got != want {
		t.Errorf("no colour:\n%q, want\n%q", got, want)
	}
	lines := strings.Split(want, "\n")
	for i, l := range lines {
		lines[i] = "\x1b[1;31m" + l + "\x1b[0m"
	}
	if got := ANSILines(text, "red", true, true); got != strings.Join(lines, "\n") {
		t.Errorf("colour:\n%q, want\n%q", got, strings.Join(lines, "\n"))
	}
}

// TestANSILinesKeepsStackedBreaksAlone: a line break with two spaces after it
// is karvi's, and stacks a value on a line of its own. Any other is in a value,
// and shows as text: a name or a path makes no line that karvi did not write.
func TestANSILinesKeepsStackedBreaksAlone(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []string
	}{
		{"not found: a\n- r9: ready\n b", []string{`not found: a\n- r9: ready\n b`}},
		{"not found\n  a\n- r9: ready\n  b", []string{"not found", `  a\n- r9: ready`, "  b"}},
		{"\na, \n\n  b, c\n", []string{`\na, \n`, `  b, c\n`}},
		{"daemon\n  was  a\n  now  b", []string{"daemon", "  was  a", "  now  b"}},
		{"a_code: \n  one: two\n    three: \n- r9: ready", []string{"a_code:", "  one: two", `    three: \n- r9: ready`}},
		{"a_code: \n  was  a: \n  now  b", []string{"a_code:", "  was  a: ", "  now  b"}},
		{"", []string{""}},
	} {
		if got := ANSILines(tc.text, "red", false, true); got != strings.Join(tc.want, "\n") {
			t.Errorf("%q: %q, want the lines %q", tc.text, got, tc.want)
		}
		coloured := make([]string, len(tc.want))
		for i, l := range tc.want {
			coloured[i] = ANSIStyle(l, "red", true, true)
		}
		if got := ANSILines(tc.text, "red", true, true); got != strings.Join(coloured, "\n") {
			t.Errorf("%q in colour: %q, want %q", tc.text, got, coloured)
		}
	}
}
