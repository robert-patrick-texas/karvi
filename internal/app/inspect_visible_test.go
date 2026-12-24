package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestReportShowsWhatEachCommandSends: a device's own list in the dry-run
// text ends each command with the \r sequences it is sent with, and shows as
// text a character in one that a terminal acts on or does not show: a carriage
// return would write the rest of the line over the command, and U+202E would
// turn its order, and the operator would not see what is sent.
func TestReportShowsWhatEachCommandSends(t *testing.T) {
	for _, tc := range []struct {
		list executionplan.CommandList
		want string
	}{
		{executionplan.CommandList{Commands: []string{"copy a b", "show clock", "reload"}, BlindReturns: []int{1, 0, 2}}, `copy a b\r; show clock; reload\r\r`},
		{executionplan.CommandList{Commands: []string{"", "reload"}, BlindReturns: []int{1, 1}, SleepsNS: []int64{0, 5e9}}, `\r; --sleep 5s; reload\r`},
		{executionplan.CommandList{Commands: []string{"reboot"}, BlindReturns: []int{1}, Sudo: []bool{true}}, `--sudo reboot\r`},
		{executionplan.CommandList{Commands: []string{`copy a b\r`}}, `copy a b\r`}, // --literal: the two characters
		{executionplan.CommandList{Commands: []string{"reload\r  commands: show clock", "show x\x1b[2J", "a\nb"}}, `reload\r  commands: show clock; show x\x1b[2J; a\nb`},
		{executionplan.CommandList{Commands: []string{"uptime \u202e\u2066; reboot #\u2069", "show\u200b clock", "show\u00a0version"}}, `uptime \u202e\u2066; reboot #\u2069; show\u200b clock; show\u00a0version`},
	} {
		if got := joinCommands(tc.list); got != tc.want {
			t.Errorf("joinCommands(%q) = %q, want %q", tc.list.Commands, got, tc.want)
		}
	}
}

// TestReportActsOnNoTerminal: every value of the dry-run text shows its
// control characters, a line break among them, which would make a line of the
// report that karvi did not write; the JSON form is the report's, unchanged.
func TestReportActsOnNoTerminal(t *testing.T) {
	const raw, shown = "x\x1b]0;TITLE\a\n  commands: show clock", `x\x1b]0;TITLE\a\n  commands: show clock`
	r := records.PlanReport{
		ActivityID: "a1",
		Daemons:    []executionplan.DaemonReadiness{{ExecutionEndpoint: "local", Status: executionplan.DaemonRunning, Version: "v" + raw}},
		Findings:   []executionplan.Finding{{Severity: "warning", Code: "a_code", Message: "m" + raw}},
		Plan: executionplan.ExecutionPlan{
			Targets:          []executionplan.ExecutionTarget{{TargetID: "r1", Device: executionplan.DeviceProjection{CanonicalName: "R1" + raw}}, {TargetID: "r2", Device: executionplan.DeviceProjection{CanonicalName: "R2", Platform: "p"}}},
			TargetCommands:   map[string]executionplan.CommandList{"r1": {Commands: []string{"show " + raw}}},
			PlatformCommands: map[string]executionplan.CommandList{"p": {Commands: []string{"dir " + raw}}},
		},
		Targets: []records.TargetReport{{TargetID: "r1", Readiness: "ready",
			CredentialBinding: records.CredentialBindingReport{Status: records.BindingBound, CredentialID: "c1", Policy: "default", Backend: "b", DeviceUsername: "u" + raw, Keys: []credentials.KeyRef{{Path: "/k" + raw}}},
			Findings:          []executionplan.Finding{{Severity: "warning", Code: "b_code", Message: "n" + raw}},
		}, {TargetID: "r2", Readiness: "ready"}},
	}
	var b strings.Builder
	if err := renderInspection(&b, "text", r, "/s"+raw, "parallel", "0640"); err != nil {
		t.Fatal(err)
	}
	text := b.String()
	for _, want := range []string{
		"version=v" + shown + " ", " socket=/s" + shown + "\n", "\nfinding: warning a_code m" + shown + "\n", "\n- R1" + shown + ": ready\n",
		" user=u" + shown + "; value", "\n  key: /k" + shown + "\n", "\n  commands: show " + shown + "\n", "\n  finding: warning b_code n" + shown + "\n- R2: ", "\n  commands: dir " + shown + "\nnext: ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the text lacks %q:\n%q", want, text)
		}
	}
	if strings.ContainsAny(text, "\x1b\a") || strings.Contains(text, "\n  commands: show clock") {
		t.Errorf("a raw control character, or a line that a value made:\n%q", text)
	}
	b.Reset()
	if err := renderInspection(&b, "json", r, "", "parallel", "0640"); err != nil {
		t.Fatal(err)
	}
	var back records.PlanReport
	if err := json.Unmarshal([]byte(b.String()), &back); err != nil || back.Plan.TargetCommands["r1"].Commands[0] != "show "+raw {
		t.Errorf("json: %v, the command %q", err, back.Plan.TargetCommands["r1"].Commands)
	}
}
