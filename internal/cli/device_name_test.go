package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/records"
)

// TestTextNamesADeviceByItsFullName: every text a person reads names a device
// by its full name alone, as written, with no ID and no "name:" before it: the
// dry run, the exercise, and each refusal, the client's and the daemon's. It
// holds for a device whose ID is not its name and for one with no ID of its
// own. The JSON form keeps both IDs in target_id, the one made from a name
// with a letter beyond ASCII too.
func TestTextNamesADeviceByItsFullName(t *testing.T) {
	base, sets, _, _, stop := exerciseRuntime(t)
	defer stop()
	const id = "01a29ef2-eb3f-72a5-8960-284d84e4714c"
	inventory := filepath.Join(base, "inv.csv")
	config := filepath.Join(base, "karvi.toml")
	for path, text := range map[string]string{
		inventory: "id,name,management_address,platform\n" + id + ",Router1,127.0.0.1,generic\n,Router2,127.0.0.1,generic\n,Rout\u00c9r3,127.0.0.1,generic\n" +
			"01a29ef2-eb41-759d-8849-8cc55c4d9993,nxdomain.invalid.,,generic\n",
		config: "[[inventory-source]]\nname = \"lab\"\ntype = \"csv\"\npath = \"" + inventory + "\"\nrequired = true\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sets = append([]string{"--config", config}, sets...)
	both := []string{"--target", "router1", "--target", "router2", "show", "clock"}
	// The name is rooted, so no search domain of the host's is tried after it.
	unknown := []string{"--target", "nxdomain.invalid.", "show", "clock"}
	daemonDNS := append([]string{"--address-authority", "nxdomain.invalid.=daemon"}, unknown...)
	for _, tc := range []struct {
		name, password string
		words, scope   []string
		want           []string
	}{
		{"dry run", "p", []string{"run", "--dry-run"}, both, []string{"\n- Router1: planned\n", "\n- Router2: planned\n"}},
		{"exercise", "p", []string{"run", "--exercise"}, both, []string{"\n- Router1: ready\n", "\n- Router2: ready\n"}},
		{"exercise not ready", "p", []string{"--set", "ssh.host-key-policy=\"secure\"", "run", "--exercise"}, both, []string{"2 of 2 targets not ready; Router1: ", "; Router2: "}},
		{"credential refusal", "", []string{"run", "--dry-run"}, both, []string{"2 of 2 targets failed credential resolution: Router1 (", "; Router2 ("}},
		{"client's address refusal", "p", []string{"run", "--dry-run"}, unknown, []string{"1 of 1 targets failed address resolution: nxdomain.invalid. ("}},
		{"endpoint's address refusal", "p", []string{"run", "--no-daemon"}, daemonDNS, []string{"1 of 1 targets failed address resolution: nxdomain.invalid. ("}},
		{"daemon's finding", "p", []string{"run"}, daemonDNS, []string{"1 finding(s): nxdomain.invalid.: lookup "}},
		{"command that failed", "p", []string{"command"}, []string{"router1", "show", "clock"}, []string{": command failed for Router1\n"}},
	} {
		t.Setenv("NETPASS", tc.password)
		args := append(append([]string{}, sets...), "--set", "creds.interactive-prompt=false")
		args = append(append(append(args, tc.words...), "--transport", "system"), tc.scope...)
		_, stdout, stderr := runMain(args...)
		text := stdout + stderr
		for _, want := range tc.want {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the text lacks %q:\n%s", tc.name, want, text)
			}
		}
		if strings.Contains(text, "01a29ef2") || strings.Contains(text, "name:") {
			t.Errorf("%s: the text holds an ID:\n%s", tc.name, text)
		}
	}

	t.Setenv("NETPASS", "p")
	for _, word := range []string{"--dry-run", "--exercise"} {
		code, stdout, stderr := runMain(append(append(append([]string{}, sets...), "run", word, "--format", "json", "--transport", "system", "--target", "rout\u00e9r3"), both...)...)
		var report records.PlanReport
		if err := json.Unmarshal([]byte(stdout), &report); code != 0 || err != nil || len(report.Targets) != 3 {
			t.Fatalf("%s json: exit %d, %v, stderr %q:\n%s", word, code, err, stderr, stdout)
		}
		if a, b, c := report.Targets[0].TargetID, report.Targets[1].TargetID, report.Targets[2].TargetID; a != `name:rout\u00e9r3` || b != id || c != "name:router2" {
			t.Errorf("%s json: target_id %q, %q and %q", word, a, b, c)
		}
	}
}
