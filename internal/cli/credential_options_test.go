package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestCredentialOptionsSetTheSource: --credenv, --ce, and --credcsv=FILE set
// creds.source in the lock-aware cli layer, each under its long name. A FILE
// spelled as one of the key's words is still a file.
func TestCredentialOptionsSetTheSource(t *testing.T) {
	env := configload.FlagValue{Value: "env", Option: "--credenv"}
	csv := func(path string) configload.FlagValue {
		return configload.FlagValue{Value: path, Option: "--credcsv"}
	}
	for _, tc := range []struct {
		args []string
		want configload.FlagValue
	}{
		{[]string{"login", "--ce", "--pi", "192.0.2.50"}, env},
		{[]string{"command", "router1", "--credenv", "show", "clock"}, env},
		{[]string{"router1", "--ce"}, env},
		{[]string{"router1", "--ce", "show", "clock"}, env},
		{[]string{"stream", "--ce"}, env},
		{[]string{"run", "--credcsv=once.csv", "--target", "router1", "--cmd", "show clock"}, csv("once.csv")},
		{[]string{"crun", "--all", "--credcsv=~/once.csv"}, csv("~/once.csv")},
		{[]string{"ssh", "check", "router1", "--credcsv=env"}, csv("./env")},
		{[]string{"login", "router1", "--credcsv=policy"}, csv("./policy")},
		{[]string{"run", "--credenv=false", "--target", "router1", "--cmd", "show clock"}, configload.FlagValue{}},
		{[]string{"run", "--target", "router1", "--cmd", "show clock"}, configload.FlagValue{}},
	} {
		if inv, err := Parse(tc.args); err != nil {
			t.Errorf("%q: %v", tc.args, err)
		} else if got := inv.flags()["creds.source"]; got != tc.want {
			t.Errorf("%q: %+v, want %+v", tc.args, got, tc.want)
		}
	}
}

// TestCredentialOptionsRefused: both options together, and --credcsv without
// a FILE attached, are refused on every word. The missing configuration
// shows that the refusal comes before the read.
func TestCredentialOptionsRefused(t *testing.T) {
	missing := "cli_option_value_missing: --credcsv takes its FILE with =: --credcsv=FILE (the next word may be a device)\n"
	for _, word := range [][2][]string{
		{{"login"}, {"router1"}},
		{{"command"}, {"router1", "show", "clock"}},
		{{"run"}, {"--target", "router1", "show", "clock"}},
		{{"crun"}, {"--all"}},
		{{"ssh", "check"}, {"router1"}},
		{{"stream"}, nil},
	} {
		for _, tc := range []struct {
			options []string
			want    string
		}{
			{[]string{"--ce", "--credcsv=once.csv"}, "credential_options_conflict: --credenv and --credcsv are mutually exclusive\n"},
			{[]string{"--credcsv"}, missing},
			{[]string{"--credcsv="}, missing},
			{[]string{"--credcsv= "}, missing},
			{[]string{"--credcsv", "./once.csv"}, "cli_option_value_detached: --credcsv takes its FILE with =: --credcsv=./once.csv\n"},
		} {
			args := slices.Concat([]string{"--config", "/nonexistent/karvi.toml"}, word[0], tc.options, word[1])
			if code, _, stderr := runMain(args...); code != exitcode.ExitUsageError || stderr != tc.want {
				t.Errorf("%q: exit %d, stderr %q, want %q", args, code, stderr, tc.want)
			}
		}
	}
}

// TestStreamCredentialLines: a credential option's line stays in the draft
// from one job to the next and --reset clears it. A line that would put both
// options in the draft, or --credcsv without a FILE, is dropped as it is read.
func TestStreamCredentialLines(t *testing.T) {
	var runs [][]string
	execute := func(_ int, argv []string) int {
		runs = append(runs, slices.Clone(argv))
		return 0
	}
	in := strings.NewReader(strings.Join([]string{
		"--credcsv=once.csv",
		"--target box01",
		"show clock",
		"--go",
		"--ce",
		"--credcsv",
		"show version",
		"--go",
		"--reset",
		"--ce",
		"--target box01",
		"show users",
		"--go",
	}, "\n") + "\n")
	var stderr bytes.Buffer
	streamLoop(context.Background(), streamScanner(in), globalOptions{}, &stderr, execute, restartNone)
	if want := [][]string{
		{"run", "--credcsv=once.csv", "--target", "box01", "--cmd", "show clock"},
		{"run", "--credcsv=once.csv", "--target", "box01", "--cmd", "show version"},
		{"run", "--ce", "--target", "box01", "--cmd", "show users"},
	}; !reflect.DeepEqual(runs, want) {
		t.Errorf("runs:\n%q\nwant:\n%q", runs, want)
	}
	if want := "stream line 5 dropped: credential_options_conflict: --credenv and --credcsv are mutually exclusive\n" +
		"stream line 6 dropped: cli_option_value_missing: --credcsv takes its FILE with =: --credcsv=FILE (the next word may be a device)\n"; stderr.String() != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", stderr.String(), want)
	}
}

// TestStreamExclusiveOptions: a line that gives the second of two options that
// exclude each other is dropped, as run refuses the two, and the draft keeps
// the first; the stream's own global option counts.
func TestStreamExclusiveOptions(t *testing.T) {
	for _, tc := range []struct {
		g                  globalOptions
		first, second, err string
	}{
		{globalOptions{}, "--ping", "--noping", "ping_flag_conflict: --ping and --noping are mutually exclusive"},
		{globalOptions{}, "--noping", "--ping", "ping_flag_conflict: --ping and --noping are mutually exclusive"},
		{globalOptions{}, "--4", "--ipv6", "address_family_conflict: --ipv4/--4 and --ipv6/--6 are mutually exclusive"},
		{globalOptions{ipv4: true}, "--order=sorted", "--6", "address_family_conflict: --ipv4/--4 and --ipv6/--6 are mutually exclusive"},
	} {
		var runs [][]string
		var stderr bytes.Buffer
		execute := func(_ int, argv []string) int { runs = append(runs, slices.Clone(argv)); return 0 }
		in := strings.Join([]string{tc.first, tc.second, "--target box01", "show clock", "--go"}, "\n") + "\n"
		streamLoop(context.Background(), streamScanner(strings.NewReader(in)), tc.g, &stderr, execute, restartNone)
		if want := [][]string{{"run", tc.first, "--target", "box01", "--cmd", "show clock"}}; !reflect.DeepEqual(runs, want) || stderr.String() != "stream line 2 dropped: "+tc.err+"\n" {
			t.Errorf("%s, %s: runs %q, want %q\n%s", tc.first, tc.second, runs, want, stderr.String())
		}
	}
}

// TestStreamCredentialOptionIsEveryJobs: an option on the stream's command
// line reaches the plan of every job, past --reset, and a line with the
// other option is dropped. A line's option reaches the jobs whose draft
// holds it, and its FILE wins there over the stream's.
func TestStreamCredentialOptionIsEveryJobs(t *testing.T) {
	t.Setenv("NETUSER", "u")
	t.Setenv("NETPASS", "p")
	dir := t.TempDir()
	file, other := filepath.Join(dir, "once.csv"), filepath.Join(dir, "other.csv")
	for _, path := range []string{file, other} {
		if err := os.WriteFile(path, []byte("device_name,username,password\n*,oneoff,p\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	job := "--target 127.0.0.1\n--transport system\n--dry-run\n--no-daemon\n--format jsonl\nshow clock\n--go\n--reset\n"
	for _, tc := range []struct {
		option, in string
		sources    []string
		stderr     string
	}{
		{"--ce", "--credcsv=" + file + "\n" + job + job, []string{"env", "env"}, "stream line 1 dropped: credential_options_conflict: "},
		{"--credcsv=" + file, "--ce\n" + job + job, []string{file, file}, "stream line 1 dropped: credential_options_conflict: "},
		{"--credcsv=" + file, "--credcsv=" + other + "\n" + job + job, []string{other, file}, ""},
		{"--no-credh", "--ce\n" + job + job, []string{"env", "policy"}, ""},
	} {
		var stdout, stderr bytes.Buffer
		code := Main(append(dryRunSets(t, t.TempDir()), "stream", tc.option), strings.NewReader(tc.in), &stdout, &stderr)
		var sources []string
		for plans := json.NewDecoder(&stdout); plans.More(); {
			var report records.PlanReport
			if err := plans.Decode(&report); err != nil {
				t.Fatalf("%s: %v\n%s", tc.option, err, stderr.String())
			}
			source, _ := report.Plan.Configuration["creds.source"].(string)
			sources = append(sources, source)
		}
		if code != 0 || !slices.Equal(sources, tc.sources) || !strings.HasPrefix(stderr.String(), tc.stderr) {
			t.Errorf("%s: exit %d, sources %q, want %q\n%s", tc.option, code, sources, tc.sources, stderr.String())
		}
	}
}
