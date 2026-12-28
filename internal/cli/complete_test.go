package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/completion"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestCompleteReachesTheTable keeps completion and the parser table in
// step: every visible command word is offered at
// the command position, every visible subcommand word after its command, and
// every built option of every command at its option position, so a word
// added to the table is completed by construction.
func TestCompleteReachesTheTable(t *testing.T) {
	has := func(cands []string, want string) bool {
		for _, c := range cands {
			if c == want {
				return true
			}
		}
		return false
	}
	top, _ := complete(nil, "")
	for _, o := range globalOptionTable {
		if !has(top, "--"+o.name) {
			t.Errorf("global --%s is not offered before the command", o.name)
		}
	}
	for _, c := range commandTable {
		if c.hidden {
			continue
		}
		if !has(top, c.word) {
			t.Errorf("command %s is not offered", c.word)
		}
		cmds := []*command{c}
		if c.subs != nil {
			subs, _ := complete([]string{c.word}, "")
			for _, s := range c.subs {
				if s.hidden {
					continue
				}
				if !has(subs, s.word) {
					t.Errorf("%s is not offered after %s", s.path, c.word)
				}
				cmds = append(cmds, s)
			}
		}
		for _, x := range cmds {
			line := strings.Fields(x.path)
			if x.subs != nil && x != c {
				continue
			}
			cands, _ := complete(line, "--")
			for _, o := range x.options {
				if o.pending {
					continue
				}
				if !has(cands, "--"+o.name) {
					t.Errorf("%s: --%s is not offered", x.path, o.name)
				}
			}
		}
	}
}

// completionLab writes a configuration with a two-device inventory and a
// scoreboard directory holding a running and a finished job, and returns the
// --config argument the line carries.
func completionLab(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	inv := filepath.Join(dir, "inv.csv")
	if err := os.WriteFile(inv, []byte("name,management_address,platform\ncore-nyc-01,192.0.2.1,cisco_ios\nedge-sfo-02,192.0.2.2,generic\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	score := filepath.Join(dir, "score")
	if err := os.MkdirAll(score, 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for id, status := range map[string]string{"260925-101010-00": "running", "260925-090909-00": "complete"} {
		snap := records.ScoreboardSnapshot{SchemaVersion: 2, ActivityID: id, JobID: id, Mode: "run", Status: status, StartedAt: now, LastUpdatedAt: now}
		data, _ := json.Marshal(snap)
		if err := os.WriteFile(filepath.Join(score, id+".json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := filepath.Join(dir, "karvi.toml")
	text := "basedir = \"" + filepath.Join(dir, "base") + "\"\nsharedroot = \"none\"\nscoreboards = \"" + score + "\"\n[[inventory-source]]\nname = \"lab\"\ntype = \"csv\"\npath = \"" + inv + "\"\nrequired = true\nmode = \"header\"\ndelimiter = \",\"\nmandatory-fields = [\"name\", \"platform\"]\n[inventory-source.mappings]\nname = [\"name\"]\nmanagement_address = [\"management_address\"]\nplatform = [\"platform\"]\n[platform.lab_switch]\ndriver = \"cisco_ios\"\n"
	if err := os.WriteFile(cfg, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// TestCompleteCases covers each kind of candidate and the boundaries: the
// command position with a prefix, an ambiguous and an unknown command, a
// subcommand, an option prefix, an enum value, --platform's names with the
// site's table, --set's keys with =, a device name for --target, for
// command's device, and for job list's --target, login's device, job
// follow's and job cancel's IDs, job list's options and formats, a path
// option's directive, the inline --opt=prefix form, the options still
// offered after command's device (the parser reads them until text begins),
// and nothing once device text has begun or a positional is taken.
func TestCompleteCases(t *testing.T) {
	cfg := completionLab(t)
	// The test binary's Isolate points KARVI__SCOREBOARDS at a directory
	// of the run, which beats the file; the line's --set beats both.
	g := []string{"--config", cfg, "--set", "scoreboards=\"" + filepath.Join(filepath.Dir(cfg), "score") + "\""}
	for _, tc := range []struct {
		name    string
		line    []string
		current string
		want    []string // every one present
		absent  []string // none present
		files   bool
		exact   []string // the whole list, when set
	}{
		{name: "command prefix", line: nil, current: "c", exact: []string{"command", "config", "crun"}},
		{name: "global option", line: nil, current: "--se", exact: []string{"--set"}},
		{name: "unknown command", line: []string{"nosuch"}, current: "", exact: nil},
		{name: "ambiguous command", line: []string{"co"}, current: "", exact: nil},
		{name: "subcommand", line: []string{"daemon"}, current: "st", exact: []string{"start", "status", "stop"}},
		{name: "subcommand by prefix", line: []string{"dae"}, current: "", want: []string{"serve", "--help"}},
		{name: "option prefix", line: []string{"run"}, current: "--tar", exact: []string{"--target"}},
		{name: "alias not offered", line: []string{"run"}, current: "--hos", exact: nil},
		{name: "pending option not offered", line: []string{"login"}, current: "--ssh-o", exact: nil},
		{name: "enum value", line: []string{"run", "--order"}, current: "", exact: []string{"default", "random", "shuffle", "sorted"}},
		{name: "enum value prefix", line: []string{"watch", "--format"}, current: "t", exact: []string{"table", "tui"}},
		{name: "platform names", line: append(g, "run", "--platform"), current: "", want: []string{"cisco_ios", "generic", "lab_switch"}},
		{name: "set keys", line: []string{"--set"}, current: "output.ro", exact: []string{"output.root="}},
		{name: "set keys inline", line: nil, current: "--set=output.ro", exact: []string{"--set=output.root="}},
		{name: "target device", line: append(g, "run", "--target"), current: "", exact: []string{"core-nyc-01", "edge-sfo-02"}},
		{name: "target device prefix", line: append(g, "run", "--t"), current: "e", exact: []string{"edge-sfo-02"}},
		{name: "command's device", line: append(g, "cmd"), current: "c", want: []string{"core-nyc-01"}, absent: []string{"edge-sfo-02"}},
		{name: "command's device by c", line: append(g, "c"), current: "c", want: []string{"core-nyc-01"}, absent: []string{"edge-sfo-02"}},
		{name: "command's device given", line: append(g, "cmd", "core-nyc-01"), current: "", want: []string{"--echo"}, absent: []string{"core-nyc-01", "edge-sfo-02"}},
		{name: "run's text begun", line: append(g, "run", "--target", "core-nyc-01", "show"), current: "", exact: nil},
		{name: "run before text", line: append(g, "run", "--target", "core-nyc-01"), current: "--e", exact: []string{"--echo", "--exclude", "--exercise", "--expect"}},
		{name: "run's --gather", line: []string{"run"}, current: "--ga", exact: []string{"--gather"}},
		{name: "crun's --gather", line: []string{"crun", "--all"}, current: "--g", exact: []string{"--gather"}},
		{name: "run's --prefix", line: []string{"run"}, current: "--pre", exact: []string{"--prefix"}},
		{name: "command's --prefix", line: append(g, "cmd", "core-nyc-01"), current: "--pre", exact: []string{"--prefix"}},
		{name: "command's --gather", line: []string{"command"}, current: "--g", exact: []string{"--gather"}},
		{name: "login takes neither", line: []string{"login"}, current: "--g", exact: nil},
		{name: "job follow's --gather", line: []string{"job", "follow"}, current: "--ga", exact: []string{"--gather"}},
		{name: "job follow's --prefix", line: []string{"job", "follow"}, current: "--p", exact: []string{"--prefix"}},
		{name: "job follow's --gather after the ID", line: append(g, "job", "follow", "260925-101010-00"), current: "--g", exact: []string{"--gather"}},
		{name: "job list takes neither", line: []string{"job", "list"}, current: "--g", exact: nil},
		{name: "after --", line: append(g, "run", "--"), current: "", exact: nil},
		{name: "command's device after --", line: append(g, "cmd", "--"), current: "", exact: []string{"core-nyc-01", "edge-sfo-02"}},
		{name: "login device", line: append(g, "login"), current: "core", exact: []string{"core-nyc-01"}},
		{name: "job words", line: []string{"job"}, current: "", exact: []string{"--help", "cancel", "follow", "list"}},
		{name: "job list options", line: []string{"job", "list"}, current: "", exact: []string{"--failed", "--format", "--help", "--last", "--operator", "--target"}},
		{name: "job list target device", line: append(g, "job", "list", "--target"), current: "", exact: []string{"core-nyc-01", "edge-sfo-02"}},
		{name: "job list format", line: []string{"job", "list", "--format"}, current: "", exact: []string{"json", "text"}},
		{name: "job follow ids", line: append(g, "job", "follow"), current: "", want: []string{"260925-101010-00", "260925-090909-00", "--format"}},
		{name: "job cancel ids", line: append(g, "job", "cancel"), current: "2609", exact: []string{"260925-090909-00", "260925-101010-00"}},
		{name: "job follow id taken", line: append(g, "job", "follow", "260925-101010-00"), current: "", absent: []string{"260925-090909-00"}, want: []string{"--echo"}},
		{name: "config show keys", line: []string{"config", "show"}, current: "watch.", want: []string{"watch.enabled", "watch.refresh"}},
		{name: "config generate file", line: []string{"config", "generate"}, current: "", files: true, exact: []string{"--force", "--full", "--help", "--minimal"}},
		{name: "path option", line: []string{"--config"}, current: "", files: true, exact: nil},
		{name: "path option inline", line: []string{"run"}, current: "--cf=", files: true, exact: nil},
		{name: "credential options", line: []string{"ssh", "check"}, current: "--cred", exact: []string{"--credcsv", "--credenv"}},
		{name: "--credcsv's file", line: []string{"stream"}, current: "--credcsv=", files: true, exact: nil},
		{name: "setup words", line: []string{"setup"}, current: "", exact: []string{"--help", "shared", "tab"}},
		{name: "setup tab options", line: []string{"setup", "tab"}, current: "", exact: []string{"--help"}},
		{name: "s words", line: nil, current: "s", exact: []string{"setup", "ssh", "stream"}},
		{name: "ssh words", line: []string{"ss"}, current: "", exact: []string{"--help", "check", "methods"}},
		{name: "ssh methods options", line: []string{"ssh", "m"}, current: "-", exact: []string{"--help"}},
		{name: "ssh check options", line: []string{"ssh", "ch"}, current: "--k", exact: []string{"--keys"}},
		{name: "ssh check takes run's scope", line: []string{"ssh", "check"}, current: "--s", exact: []string{"--select-platform", "--site", "--ssh-host-key-policy", "--ssh-known-hosts-file"}},
		{name: "ssh check writes the store", line: []string{"ssh", "check"}, current: "--re", exact: []string{"--replace"}},
		{name: "hidden word not offered", line: nil, current: "__", exact: nil},
	} {
		got, files := complete(tc.line, tc.current)
		if files != tc.files {
			t.Errorf("%s: files=%v, want %v", tc.name, files, tc.files)
		}
		if tc.exact != nil || (tc.want == nil && tc.absent == nil) {
			if strings.Join(got, " ") != strings.Join(tc.exact, " ") {
				t.Errorf("%s: %q, want %q", tc.name, got, tc.exact)
			}
			continue
		}
		set := map[string]bool{}
		for _, c := range got {
			set[c] = true
		}
		for _, w := range tc.want {
			if !set[w] {
				t.Errorf("%s: %q lacks %q", tc.name, got, w)
			}
		}
		for _, a := range tc.absent {
			if set[a] {
				t.Errorf("%s: %q holds %q", tc.name, got, a)
			}
		}
	}
}

// TestCompleteWord drives the hidden word through Main as the script does:
// the cursor index and the words, the candidates one per line, the :files
// directive last, exit 0 and silence on a bad cursor, a cursor past the
// last word as an empty current word, and no state created under a
// configuration that does not load.
func TestCompleteWord(t *testing.T) {
	cfg := completionLab(t)
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := Main(append([]string{completion.Word}, args...), strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	if code, out, errText := run("2", "karvi", "run", "--tar"); code != exitcode.ExitSuccess || out != "--target\n" || errText != "" {
		t.Errorf("--tar: %d %q %q", code, out, errText)
	}
	want, _ := complete([]string{"--config", cfg, "login"}, "")
	if code, out, _ := run("4", "karvi", "--config", cfg, "login"); code != 0 || out != strings.Join(want, "\n")+"\n" || !strings.Contains(out, "\ncore-nyc-01\nedge-sfo-02\n") || !strings.Contains(out, "--target\n") {
		t.Errorf("login position: %d\n%s", code, out)
	}
	if code, out, _ := run("2", "karvi", "--config"); code != 0 || out != ":files\n" {
		t.Errorf("--config: %d %q", code, out)
	}
	for _, bad := range [][]string{{}, {"x", "karvi"}, {"0", "karvi"}, {"3", "karvi"}, {"1"}} {
		if code, out, errText := run(bad...); code != 0 || out != "" || errText != "" {
			t.Errorf("%q: %d %q %q", bad, code, out, errText)
		}
	}
	if code, out, _ := run("5", "karvi", "--config", "/nonexistent/karvi.toml", "run", "--target"); code != 0 || out != "" {
		t.Errorf("a configuration that does not load: %d %q", code, out)
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(cfg), "base")); !os.IsNotExist(err) {
		t.Errorf("completion created the base directory: %v", err)
	}
	// The word is not in the table: it abbreviates to nothing, so __c is a
	// device for the shortcut (EXAMPLES chapter 71), and it has no help.
	if inv, err := Parse([]string{"__c"}); err != nil || inv.Path != "login" || len(inv.Targets) != 1 || !inv.Targets[0].Shortcut {
		t.Errorf("__c: %v %+v", err, inv)
	}
	if strings.Contains(topHelp, completion.Word) {
		t.Error("the hidden word is in the top help")
	}
}

// TestCompleteOffersAWordForEachDevice: a device's completion is the word
// that names it alone (app.SoleNames), so two tenants' router1 are offered
// by their full names, and a device whose full name is shared too by its
// ID; a name no other device shares is offered as written. A current word
// with a colon, as the bash function passes it whole, completes an ID.
func TestCompleteOffersAWordForEachDevice(t *testing.T) {
	for _, tc := range []struct {
		name    string
		suffixB string
		current string
		want    []string
	}{
		{"two transforms", ".example.com", "", []string{"edge1", "router1.example.com", "router1.example.net"}},
		{"a transform and none", "", "", []string{"edge1", "name:router1", "router1.example.net"}},
		{"a colon in the current word", "", "name:r", []string{"name:router1"}},
	} {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		text := "basedir = \"" + filepath.Join(dir, "base") + "\"\nsharedroot = \"none\"\nscoreboards = \"" + filepath.Join(dir, "score") + "\"\n"
		for _, s := range []struct{ name, rows, suffix string }{{"a", "router1,192.0.2.11\nedge1,192.0.2.33\n", ".example.net"}, {"b", "router1,192.0.2.22\n", tc.suffixB}} {
			csv := filepath.Join(dir, s.name+".csv")
			if err := os.WriteFile(csv, []byte("name,management_address\n"+s.rows), 0o600); err != nil {
				t.Fatal(err)
			}
			text += "[[inventory-source]]\nname = \"" + s.name + "\"\ntype = \"csv\"\npath = \"" + csv + "\"\nrequired = true\n"
			if s.suffix != "" {
				text += "name-transform = \"" + s.name + "\"\n[name-transform." + s.name + "]\noperations = [{op = \"add-suffix\", suffix = \"" + s.suffix + "\"}]\n"
			}
		}
		cfg := filepath.Join(dir, "karvi.toml")
		if err := os.WriteFile(cfg, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		got, _ := complete([]string{"--config", cfg, "--set", "scoreboards=\"" + filepath.Join(dir, "score") + "\"", "run", "--target"}, tc.current)
		if strings.Join(got, " ") != strings.Join(tc.want, " ") {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
