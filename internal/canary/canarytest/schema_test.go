package canarytest

import (
	"os"
	"path/filepath"
	"testing"
)

// reported counts the failures a check reports, in place of failing the test.
type reported struct {
	testing.TB
	failures int
}

func (r *reported) Errorf(string, ...any) { r.failures++ }

// TestSchemaParityChecksTheType: a value of another JSON type than its
// schema's fails, one name or a list of them, null among them.
func TestSchemaParityChecksTheType(t *testing.T) {
	schema := filepath.Join(t.TempDir(), "s.schema.json")
	if err := os.WriteFile(schema, []byte(`{"type": "object", "properties": {"n": {"type": "integer"}, "s": {"type": ["string", "null"]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value map[string]any
		want  int
	}{
		{map[string]any{"n": 1, "s": "a"}, 0},
		{map[string]any{"s": nil}, 0},
		{map[string]any{"n": "1"}, 1},
		{map[string]any{"n": 1.5, "s": true}, 2},
	} {
		r := &reported{TB: t}
		if SchemaParity(r, schema, tc.value); r.failures != tc.want {
			t.Errorf("%v: %d failures, want %d", tc.value, r.failures, tc.want)
		}
	}
}
