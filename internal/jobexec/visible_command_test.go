package jobexec

import (
	"bytes"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestTheEchoLineActsOnNoTerminal: the --echo line shows a character of the
// prompt or of the command that does not show as itself as text, a line break
// among them, so it is one line and the dry run's form of the command; the
// answer below it is the device's own text.
func TestTheEchoLineActsOnNoTerminal(t *testing.T) {
	const command, shown = "show\u200b clock\x1b[2J\nreload", `show\u200b clock\x1b[2J\nreload`
	shell := shellAnswer("r1", 1, 1, 1, command, "success", "a\u200bb\n")
	shell.PromptBefore, shell.PromptSource = "r1\u202e#", "observed"
	exec := execAnswer("srv\u200b1", 1, 1, 1, command, "a\u200bb\n", "", 0)
	for _, tc := range []struct {
		name         string
		rec          records.CommandRecord
		prefix, echo string
	}{
		{"a shell", shell, "r1: ", `r1\u202e#` + shown},
		{"an exec channel", exec, `srv\u200b1: `, `srv\u200b1# ` + shown},
	} {
		sets := []string{"display.run.header=", "display.run.footer="}
		if got, want := streamed(t, "run", false, true, []records.CommandRecord{tc.rec}, sets...), tc.echo+"\na\u200bb\n"; got != want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, want)
		}
		got, want := streamed(t, "run", false, true, []records.CommandRecord{tc.rec}, append(sets, "display.run.prefix=true")...), tc.prefix+tc.echo+"\n"+tc.prefix+"a\u200bb\n"
		if got != want {
			t.Errorf("%s, --prefix:\n got %q\nwant %q", tc.name, got, want)
		}
	}
}

// TestTheMarkerActsOnNoTerminal: a --gather block's first line shows its
// command as the dry run does, one line whatever the command holds; two
// commands that differ only in such a character are two blocks.
func TestTheMarkerActsOnNoTerminal(t *testing.T) {
	got, err := gatherRecords(t, []records.CommandRecord{
		shellAnswer("r1", 1, 1, 2, "show clock", "success", "a\n"),
		shellAnswer("r1", 1, 2, 2, "show\u200b clock\x1b[2J\n- rtr9: ready", "success", "b\n"),
	})
	if want := "! show clock\n! r1 (1)\na\n\n" + `! show\u200b clock\x1b[2J\n- rtr9: ready` + "\n! r1 (1)\nb\n"; err != nil || got != want {
		t.Errorf("%v\n got %q\nwant %q", err, got, want)
	}
	r := lineRenderer(t, new(bytes.Buffer), "run", false, false)
	for want, key := range map[string]blockKey{
		`! --sudo a\u200b`:            {root: true, command: "a\u200b"},
		`! session_init=p\u200b: a\n`: {setup: true, profile: "p\u200b", command: "a\n"},
	} {
		if got := r.markerLine(key); got != want {
			t.Errorf("markerLine(%+v) = %q, want %q", key, got, want)
		}
	}
}

// TestTheMarkerColoursWhatItShows: with colour on, the marker's command is
// shown as text inside its colour, and the colour's own escapes are written.
func TestTheMarkerColoursWhatItShows(t *testing.T) {
	r := lineRenderer(t, new(bytes.Buffer), "run", false, false, "display.color=always", "display.theme=dark")
	want := display.ANSIStyle("! ", r.lineStyle.Label, true, false) + display.ANSIStyle(`a\x1b[2J`, r.lineStyle.Value, true, false)
	if got := r.markerLine(blockKey{command: "a\x1b[2J"}); got != want || !strings.HasPrefix(got, "\x1b[") {
		t.Errorf("markerLine = %q, want %q", got, want)
	}
}

// TestTheLiveCommandActsOnNoTerminal: the line --live writes for a command on
// an exec channel shows a character that does not show as itself as text, and
// a secret in it is removed though it holds such a character; what the stream
// before it held back comes first.
func TestTheLiveCommandActsOnNoTerminal(t *testing.T) {
	for _, secret := range []string{"Zq7-pw", "Zq7\u00a0pw", "Zq7\tpw", "Zq7\xe9"} {
		r, out := liveRenderer(t, "run", true)
		v := r.LiveDevice(liveRecord("srv1"))
		v.Secret([]byte(secret))
		v.Write([]byte("uid=0(root)\nZq"))
		v.Command("srv\u200b1# login " + secret + "\necho \x1b[2J")
		v.Write([]byte("ok " + secret + "\n"))
		v.End()
		if got, want := out.String(), "uid=0(root)\nZq"+`srv\u200b1# login <removed>\necho \x1b[2J`+"\nok <removed>\n"; got != want {
			t.Errorf("secret %q:\n got %q\nwant %q", secret, got, want)
		}
	}
}
