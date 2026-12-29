package watchui

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestTheOperatorIsTheFilesOwner: a scoreboard's operator is its file's owner,
// whatever name the file holds, in the table, the filter, the sort, and the
// detail pane; --format json prints the name as written.
func TestTheOperatorIsTheFilesOwner(t *testing.T) {
	me, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// By the names in the files alice's row is first, by time bob's.
	for id, name := range map[string]string{"260924-134403-00": "alice", "260924-134500-00": "bob"} {
		s := snap("run", "complete", records.Counts{Total: 1, Completed: 1}, nil, nil)
		s.ActivityID, s.Operator.Username = id, name
		if name == "bob" {
			s.StartedAt = s.StartedAt.Add(1)
		}
		body, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, id+".json"), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	show := func(o Options, keys string) string {
		t.Helper()
		o.Directory, o.Theme, o.Rows, o.Columns = dir, "nocolor", 24, 120
		var out bytes.Buffer
		if err := Run(context.Background(), o, strings.NewReader(keys), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	table := show(Options{Format: "table", Sort: "operator"}, "")
	if lines := strings.Split(table, "\n"); len(lines) != 4 || !strings.Contains(lines[1], "260924-134500-00") || strings.Count(table, " "+me.Username+" ") != 2 || strings.Contains(table, "alice") || strings.Contains(table, "bob") {
		t.Errorf("the table:\n%s", table)
	}
	if got := show(Options{Format: "table", Filter: "alice"}, ""); strings.Contains(got, "260924") {
		t.Errorf("--filter by the name in the file:\n%s", got)
	}
	if got := show(Options{Format: "table", Filter: me.Username}, ""); got != show(Options{Format: "table"}, "") {
		t.Errorf("--filter by the owner:\n%s", got)
	}
	if got := show(Options{Format: "tui"}, "\rq"); !strings.Contains(got, "operator "+me.Username+"  host") || strings.Contains(got, "alice") || strings.Contains(got, "bob") {
		t.Errorf("the detail pane: %q", got)
	}
	if got := show(Options{Format: "json"}, ""); !strings.Contains(got, `"username": "alice"`) || !strings.Contains(got, `"username": "bob"`) {
		t.Errorf("the JSON:\n%s", got)
	}
}
