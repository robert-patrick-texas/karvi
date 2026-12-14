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

// TestADeviceHasOneNameInEveryDisplay: a device whose name holds a character
// that shows nothing is named with that character as text wherever the text
// display names it, so it does not look like another device; the border below
// a header is as wide as the header shown, and the JSON form keeps the name.
func TestADeviceHasOneNameInEveryDisplay(t *testing.T) {
	const name, shown = "rtr\u200b1", `rtr\u200b1`
	check := func(form, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s:\n got %q\nwant %q", form, got, want)
		}
	}
	answer := shellAnswer(name, 1, 1, 2, "show clock", "success", "noon\n")
	notSent := shellAnswer(name, 1, 2, 2, "show users", "not_attempted_prior_command_failure", "")
	other := shellAnswer("rtr1", 2, 1, 1, "show clock", "success", "one\n")
	sets := []string{"display.run.header=! <target> up", "display.run.footer="}
	prefixed := append([]string{"display.run.prefix=true"}, sets...)

	const notSentLine = "status=not_attempted_prior_command_failure command=2/2\n"
	check("a command not sent", streamed(t, "run", false, false, []records.CommandRecord{notSent}, sets...), "karvi: target="+shown+" "+notSentLine)
	check("--prefix", streamed(t, "run", false, false, []records.CommandRecord{answer, notSent}, prefixed...), shown+": noon\n"+shown+": karvi: "+notSentLine)

	got, err := gatherRecords(t, []records.CommandRecord{answer, other})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "\n! "+shown+" (1)\nnoon\n") || !strings.Contains(got, "\n! rtr1 (1)\none\n") {
		t.Errorf("--gather: %q", got)
	}
	if got, err = gatherRecords(t, []records.CommandRecord{answer}, "display.run.prefix=true"); err != nil {
		t.Fatal(err)
	}
	check("--gather --prefix", got, "! show clock\n"+shown+": noon\n")

	for _, format := range []string{"text", "json"} {
		cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: append([]string{"display.color=never"}, sets...)})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		r, err := newRecordRenderer(&out, format, cfg, false, false, "", "/srv/jobs/x", "run", false, true, false)
		if err != nil {
			t.Fatal(err)
		}
		r.OnRecord(answer)
		r.OnRecord(other)
		if err := r.WriteFooter(time.Now(), 0, 0, nil); err != nil {
			t.Fatal(err)
		}
		if format == "json" {
			if !strings.Contains(out.String(), `"canonical_name": "`+name+`"`) {
				t.Errorf("--format json changed the name:\n%q", out.String())
			}
			continue
		}
		header := "! " + shown + " up"
		check("the header and --border", out.String(), header+"\nnoon\n! "+strings.Repeat("-", len(header)-2)+"\n! rtr1 up\none\n")
	}

	lines := HostKeyLines(name, []records.Notice{{Code: "host_key_mismatch_accepted"}}, display.LineStyle{})
	check("a host-key line", strings.Join(lines, "\n"), "! ssh host-key mismatch "+shown+" proceeding at risk")
}
