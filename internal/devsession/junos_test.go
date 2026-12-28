package devsession

import (
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/platform"
)

// junosSession is a session whose reads are Junos's: what a real EX4400
// virtual chassis wrote for each command, its user and host made up.
func junosSession(t *testing.T) *Session {
	t.Helper()
	def, ok := platform.Builtin("juniper_junos")
	if !ok {
		t.Fatal("no juniper_junos")
	}
	return &Session{opts: Options{Definition: def}}
}

const junosPrompt = "jsmith@austin-sw1>"

// TestJunosAnswersAsTheSwitchWroteThem: the line a virtual chassis writes
// above each prompt, {master:0}, is no part of an answer; the echo is
// removed when the switch completed the command's words as they were typed; a
// line that begins "error: " is the device's refusal. Each answer is cut into
// chunks at every byte, since the line above the prompt often arrives before
// the prompt does.
func TestJunosAnswersAsTheSwitchWroteThem(t *testing.T) {
	above := "\r\n{master:0}\r\n" + junosPrompt + " "
	for _, c := range []struct {
		name, sent, wrote, want string
		failed                  bool
	}{
		{"an answer", "show configuration version", "show configuration version \r\n## Last commit: 2026-12-01 10:00:00 UTC by jsmith\r\nversion 24.4R2-S4.10;\r\n" + above,
			"## Last commit: 2026-12-01 10:00:00 UTC by jsmith\nversion 24.4R2-S4.10;\n", false},
		{"no answer", "set cli screen-length 0", "set cli screen-length 0 \r\n" + above, "", false},
		{"words completed", "sh ver | match Junos", "show version | match Junos \r\nJunos: 24.4R2-S4.10\r\n" + above, "Junos: 24.4R2-S4.10\n", false},
		{"a refusal", "show interfaces bogus0", "show interfaces bogus0 \r\nerror: device bogus0 not found\r\n" + above, "error: device bogus0 not found\n", true},
		{"a refusal after a line", "show x", "show x \r\nfpc0:\r\nerror: not found\r\n" + above, "fpc0:\nerror: not found\n", true},
		{"the word inside a line", "show log messages", "show log messages \r\nDec  1 10:00:00 sw1 sshd: error: closed\r\n" + above, "Dec  1 10:00:00 sw1 sshd: error: closed\n", false},
		{"a syntax error", "show bogus", "show bogus\r\n                         ^\r\nsyntax error, expecting <command>.\r\n" + above, "                         ^\nsyntax error, expecting <command>.\n", true},
		{"such a line inside an answer", "show x", "show x \r\n{master:0}\r\nmore\r\n" + above, "{master:0}\nmore\n", false},
		{"a first line that is no echo", "show version", "Hostname: sw1\r\nModel: ex4400\r\n" + above, "Hostname: sw1\nModel: ex4400\n", false},
		{"another chassis's line", "show x", "show x \r\na\r\n\r\n{master:member0-re0}\r\n" + junosPrompt + " ", "a\n", false},
		{"configuration mode", "show x", "show x \r\na\r\n\r\n{master:0}[edit interfaces ge-0/0/0]\r\n" + junosPrompt + " ", "a\n", false},
		{"configuration mode, one switch", "show x", "show x \r\na\r\n\r\n[edit]\r\n" + junosPrompt + " ", "a\n", false},
		{"a switch with no such line", "show x", "show x \r\na\r\n\r\n" + junosPrompt + " ", "a\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			for size := range len(c.wrote) {
				s := junosSession(t)
				sink := newSettled(1<<20, Spool{}, 1, s.opts.Definition.FailurePatterns, nil)
				r := s.newResponse(c.sent, junosPrompt, sink)
				var chunks []string
				for rest := c.wrote; rest != ""; {
					n := min(size+1, len(rest))
					chunks, rest = append(chunks, rest[:n]), rest[n:]
				}
				if err := feedAll(t, r, chunks, junosPrompt); err != nil {
					t.Fatal(err)
				}
				if got := string(sink.mem); got != c.want || sink.failures.found != c.failed {
					t.Fatalf("chunks of %d: got %q, failed %v; want %q, failed %v", size+1, got, sink.failures.found, c.want, c.failed)
				}
			}
		})
	}
}

// TestALineAbovePromptIsKeptWithoutThePrompt: an answer cut short, no
// prompt returned, keeps every line the device wrote.
func TestALineAbovePromptIsKeptWithoutThePrompt(t *testing.T) {
	s := junosSession(t)
	sink := newSettled(1<<20, Spool{}, 1, nil, nil)
	r := s.newResponse("show x", junosPrompt, sink)
	if err := feedAll(t, r, []string{"show x \r\na\r\n\r\n{master:0}\r\n"}, ""); err != nil {
		t.Fatal(err)
	}
	if got, want := string(sink.mem), "a\n\n{master:0}\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestOnlyJunosCompletesWordsAndWritesALine: on another platform the same
// bytes stay as the device wrote them.
func TestOnlyJunosCompletesWordsAndWritesALine(t *testing.T) {
	def, _ := platform.Builtin("cisco_ios")
	s := &Session{opts: Options{Definition: def}}
	sink := newSettled(1<<20, Spool{}, 1, def.FailurePatterns, nil)
	r := s.newResponse("sh ver", "R1#", sink)
	if err := feedAll(t, r, []string{"show version\r\nerror: x\r\n{master:0}\r\nR1#"}, "R1#"); err != nil {
		t.Fatal(err)
	}
	if got := string(sink.mem); !strings.HasPrefix(got, "show version\n") || !strings.HasSuffix(got, "{master:0}\n") || sink.failures.found {
		t.Fatalf("got %q, failed %v", got, sink.failures.found)
	}
}
