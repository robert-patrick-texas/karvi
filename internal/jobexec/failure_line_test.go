package jobexec

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/records"
)

// failureMessages is each form of a record's message and what stands after
// the failure line's "error=CODE:".
var failureMessages = []struct{ name, message, want string }{
	{"one line", "ssh: connect to host 192.0.2.11 port 22: Connection refused", " ssh: connect to host 192.0.2.11 port 22: Connection refused"},
	{"one line, its break at the end", "timed out\n", " timed out"},
	{"a banner, then the failure", "Authorized users only.\nAll activity is logged.\nj@192.0.2.11: Permission denied (password).",
		"\n  Authorized users only.\n  All activity is logged.\n  j@192.0.2.11: Permission denied (password)."},
	{"a banner with an empty and an indented line", "NOTICE\n\n    Keep out\nj@192.0.2.11: Permission denied (password).",
		"\n  NOTICE\n  \n      Keep out\n  j@192.0.2.11: Permission denied (password)."},
	{"karvi's heading over its values", "ssh.control-path-root /x too long\n  length 120 bytes\n  limit  90 bytes",
		" ssh.control-path-root /x too long\n  length 120 bytes\n  limit  90 bytes"},
	{"a banner whose second line is indented", "NOTICE\n  Keep out\nj@h: Permission denied", "\n  NOTICE\n    Keep out\n  j@h: Permission denied"},
	{"a banner whose last line is indented", "NOTICE\nKeep out\n  signed", "\n  NOTICE\n  Keep out\n    signed"},
	{"a banner indented by one space", "NOTICE\n Keep out\n signed", "\n  NOTICE\n   Keep out\n   signed"},
	{"control characters", "a\x1b]0;T\x07b\r\n- rtr9: ready\nlast", "\n  a\\x1b]0;T\\ab\\r\n  - rtr9: ready\n  last"},
	{"control characters in one line", "disconnected: \x1b[2Jbye", " disconnected: \\x1b[2Jbye"},
}

// TestFailureLineForms: a failure line's message of one line stands beside
// the code, one of more lines below it, two spaces in, in each display that
// writes the line; no control character of it reaches the terminal.
func TestFailureLineForms(t *testing.T) {
	for _, tc := range failureMessages {
		t.Run(tc.name, func(t *testing.T) {
			failed := func() records.CommandRecord {
				return withError(shellAnswer("r1", 1, 1, 1, "show clock", "connection_error", ""), "connection_refused", tc.message)
			}
			setup := withError(sessionInit("r1", 1, 1, 2, "iosxe", "terminal length 0", "timeout"), "command_timeout", tc.message)
			each := func(prefix, text string) string {
				return prefix + strings.ReplaceAll(text, "\n", "\n"+prefix) + "\n"
			}
			check := func(form, got, want string) {
				t.Helper()
				if got != want {
					t.Errorf("%s:\n got %q\nwant %q", form, got, want)
				}
			}
			const line, initLine = "status=connection_error error=connection_refused:", "session_init=iosxe command=1/2 status=timeout error=command_timeout:"
			bare := []string{"display.run.footer=", "display.run.header="}
			prefixed := append([]string{"display.run.prefix=true"}, bare...)
			check("plain", streamed(t, "run", false, false, []records.CommandRecord{failed()}, bare...), "karvi: target=r1 "+line+tc.want+"\n")
			check("--prefix", streamed(t, "run", false, false, []records.CommandRecord{failed()}, prefixed...), each("r1: ", "karvi: "+line+tc.want))
			check("a session-init failure", streamed(t, "run", false, false, []records.CommandRecord{setup}, bare...), "karvi: target=r1 "+initLine+tc.want+"\n")
			check("a session-init failure, --prefix", streamed(t, "run", false, false, []records.CommandRecord{setup}, prefixed...), each("r1: ", "karvi: "+initLine+tc.want))

			got, err := gatherRecords(t, []records.CommandRecord{failed()})
			if err != nil {
				t.Fatal(err)
			}
			check("--gather", got, "! show clock\n! r1 (1)\nkarvi: "+line+tc.want+"\n")
			if got, err = gatherRecords(t, []records.CommandRecord{failed()}, "display.run.prefix=true"); err != nil {
				t.Fatal(err)
			}
			check("--gather --prefix", got, "! show clock\n"+each("r1: ", "karvi: "+line+tc.want))

			r, out := liveRenderer(t, "run", true)
			r.OnRecord(liveCommand("router1", "show clock", "connection_error", "", failed().Error))
			check("--live", out.String(), "karvi: target=router1 "+line+tc.want+"\n")
		})
	}
}

// TestFailureLineColours: each line of a failure is opened and closed on
// itself in the error colour, after line mode's prefix when there is one.
func TestFailureLineColours(t *testing.T) {
	sets := []string{"display.color=always", "display.theme=dark", "display.run.footer=", "display.run.header="}
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	style := DisplayLineStyle(cfg, DisplayDestination(&bytes.Buffer{}))
	red := func(text string) string { return display.ANSIStyle(text, style.Error, true, true) }
	recs := []records.CommandRecord{withError(shellAnswer("r1", 1, 1, 1, "show clock", "connection_error", ""), "connection_refused", "a banner\nrefused")}

	want := red("karvi: target=r1 status=connection_error error=connection_refused:") + "\n" + red("  a banner") + "\n" + red("  refused") + "\n"
	if got := streamed(t, "run", false, false, recs, sets...); got != want {
		t.Errorf("plain:\n got %q\nwant %q", got, want)
	}
	name := display.ANSIStyle("r1", style.Target, true, true) + display.ANSIStyle(": ", style.Label, true, false)
	want = name + red("karvi: status=connection_error error=connection_refused:") + "\n" + name + red("  a banner") + "\n" + name + red("  refused") + "\n"
	if got := streamed(t, "run", false, false, recs, append(sets, "display.run.prefix=true")...); got != want {
		t.Errorf("--prefix:\n got %q\nwant %q", got, want)
	}

	path, recs := writeJob(t, recs)
	var out bytes.Buffer
	r := gatheringRenderer(t, &out, path, true, "display.color=always", "display.theme=dark")
	r.OnRecord(recs[0])
	if err := r.WriteFooter(time.Now(), 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	want = red("karvi: status=connection_error error=connection_refused:") + "\n" + red("  a banner") + "\n" + red("  refused") + "\n"
	if out.String() != want {
		t.Errorf("--gather:\n got %q\nwant %q", out.String(), want)
	}
}

// TestGatheredFailuresOfSeveralDevices: a group of more than one device
// shows its code alone, whatever its devices' messages.
func TestGatheredFailuresOfSeveralDevices(t *testing.T) {
	got, err := gatherRecords(t, []records.CommandRecord{
		withError(shellAnswer("r1", 1, 1, 1, "show clock", "connection_error", ""), "connection_refused", "a banner\nrefused"),
		withError(shellAnswer("r2", 2, 1, 1, "show clock", "connection_error", ""), "connection_refused", "refused"),
	})
	if want := "! show clock\n! r[1-2] (2)\nkarvi: status=connection_error error=connection_refused\n"; err != nil || got != want {
		t.Errorf("%v\n got %q\nwant %q", err, got, want)
	}
}
