package canarytest

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// SchemaParity marshals value and checks its JSON against the schema file:
// every emitted key must be a declared property, every required key must be
// present, a value must be of its "type", enum and const values must match, a
// string must match its "pattern", and arrays and nested objects recurse. It resolves "$ref" to
// "#/$defs/..." in the same file and to "<file>.json#/$defs/..." relative
// to the schema's directory. It is a producer-drift test, not a validator:
// additionalProperties is ignored on purpose, so an emitted key the schema
// does not name always fails. An "if" of required keys alone applies its
// "then"'s required keys when every one of them is present (the job
// summary's finished shape); any other "if" is not judged.
func SchemaParity(t testing.TB, schemaPath string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	loader := &schemaLoader{files: map[string]map[string]any{}}
	root := loader.load(t, schemaPath)
	loader.check(t, schemaPath, root, root, decoded, "$")
}

// SchemaParityLines is SchemaParity for every line of a JSON Lines file's
// content, as an audit file or commands.jsonl holds it.
func SchemaParityLines(t testing.TB, schemaPath string, data []byte) {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		SchemaParity(t, schemaPath, json.RawMessage(line))
	}
}

type schemaLoader struct{ files map[string]map[string]any }

func (l *schemaLoader) load(t testing.TB, path string) map[string]any {
	t.Helper()
	if s, ok := l.files[path]; ok {
		return s
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("schema %s: %v", path, err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("schema %s: %v", path, err)
	}
	l.files[path] = s
	return s
}

// resolve follows a $ref and returns the node and the file it lives in.
func (l *schemaLoader) resolve(t testing.TB, file string, doc map[string]any, ref string) (map[string]any, string, map[string]any) {
	t.Helper()
	target, fragment, _ := strings.Cut(ref, "#")
	if target != "" {
		file = filepath.Join(filepath.Dir(file), target)
		doc = l.load(t, file)
	}
	node := any(doc)
	for _, part := range strings.Split(strings.TrimPrefix(fragment, "/"), "/") {
		if part == "" {
			continue
		}
		m, ok := node.(map[string]any)
		if !ok {
			t.Fatalf("%s: $ref %q does not resolve", file, ref)
		}
		node, ok = m[part]
		if !ok {
			t.Fatalf("%s: $ref %q does not resolve", file, ref)
		}
	}
	m, ok := node.(map[string]any)
	if !ok {
		t.Fatalf("%s: $ref %q is not an object", file, ref)
	}
	return m, file, doc
}

func (l *schemaLoader) check(t testing.TB, file string, doc, schema map[string]any, value any, path string) {
	t.Helper()
	if ref, ok := schema["$ref"].(string); ok {
		s, f, d := l.resolve(t, file, doc, ref)
		l.check(t, f, d, s, value, path)
		return
	}
	if want, ok := schema["type"]; ok && !ofType(value, want) {
		t.Errorf("%s: value %v is not of the type %v", path, value, want)
		return
	}
	if c, ok := schema["const"]; ok && fmt.Sprint(c) != fmt.Sprint(value) {
		t.Errorf("%s: value %v is not const %v", path, value, c)
	}
	if enum, ok := schema["enum"].([]any); ok {
		found := false
		for _, e := range enum {
			if fmt.Sprint(e) == fmt.Sprint(value) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: value %v is not in enum %v", path, value, enum)
		}
	}
	if pattern, ok := schema["pattern"].(string); ok {
		if s, ok := value.(string); ok && !compile(t, file, pattern).MatchString(s) {
			t.Errorf("%s: %q does not match the pattern %q", path, s, pattern)
		}
	}
	switch v := value.(type) {
	case map[string]any:
		props, _ := schema["properties"].(map[string]any)
		if _, additional := schema["additionalProperties"].(map[string]any); props == nil && !additional {
			if schema["type"] == "object" {
				t.Errorf("%s: schema declares no properties for an object", path)
			}
			return
		}
		for key, sub := range v {
			ps, ok := props[key].(map[string]any)
			if !ok {
				if additional, ok := schema["additionalProperties"].(map[string]any); ok {
					l.check(t, file, doc, additional, sub, path+"."+key)
					continue
				}
				t.Errorf("%s: emitted key %q is not declared in the schema", path, key)
				continue
			}
			l.check(t, file, doc, ps, sub, path+"."+key)
		}
		for _, r := range absent(schema, v) {
			t.Errorf("%s: required key %q is absent", path, r)
		}
		if cond, ok := schema["if"].(map[string]any); ok && len(cond) == 1 && cond["required"] != nil && len(absent(cond, v)) == 0 {
			then, _ := schema["then"].(map[string]any)
			for _, r := range absent(then, v) {
				t.Errorf("%s: required key %q is absent", path, r)
			}
		}
	case []any:
		items, ok := schema["items"].(map[string]any)
		if !ok {
			t.Errorf("%s: schema declares no items for an array", path)
			return
		}
		for i, e := range v {
			l.check(t, file, doc, items, e, fmt.Sprintf("%s[%d]", path, i))
		}
	}
}

// ofType says whether a decoded value is of a schema's "type": one name, or
// a list of them.
func ofType(value, want any) bool {
	if names, ok := want.([]any); ok {
		return slices.ContainsFunc(names, func(name any) bool { return ofType(value, name) })
	}
	switch v := value.(type) {
	case nil:
		return want == "null"
	case bool:
		return want == "boolean"
	case string:
		return want == "string"
	case float64:
		return want == "number" || want == "integer" && v == math.Trunc(v)
	case []any:
		return want == "array"
	}
	return want == "object"
}

// absent is the keys schema's "required" lists that v does not hold.
func absent(schema, v map[string]any) []string {
	var keys []string
	req, _ := schema["required"].([]any)
	for _, r := range req {
		if _, present := v[r.(string)]; !present {
			keys = append(keys, r.(string))
		}
	}
	return keys
}

// SchemaParityAt is SchemaParity against the definition at ref (for example
// "#/$defs/public_job_header") instead of the schema root.
func SchemaParityAt(t testing.TB, schemaPath, ref string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	loader := &schemaLoader{files: map[string]map[string]any{}}
	root := loader.load(t, schemaPath)
	loader.check(t, schemaPath, root, map[string]any{"$ref": ref}, decoded, "$")
}

// Node is the schema node at ref (for example "#/$defs/job_id"), for a
// test that checks its "type" and "pattern" against what Go applies. A
// node that holds a "$ref" gives the node it leads to, in another file too.
func Node(t testing.TB, schemaPath, ref string) map[string]any {
	t.Helper()
	loader := &schemaLoader{files: map[string]map[string]any{}}
	node, file, doc := loader.resolve(t, schemaPath, loader.load(t, schemaPath), ref)
	for next, ok := node["$ref"].(string); ok; next, ok = node["$ref"].(string) {
		node, file, doc = loader.resolve(t, file, doc, next)
	}
	return node
}

// compile is a schema's pattern as a Go regular expression.
func compile(t testing.TB, file, pattern string) *regexp.Regexp {
	t.Helper()
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("%s: pattern %q: %v", file, pattern, err)
	}
	return re
}
