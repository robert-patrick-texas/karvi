package executionplan

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
)

const (
	planSchema     = "../schema/execution-plan.schema.json"
	envelopeSchema = "../schema/credential-package-envelope.schema.json"
)

func reflectType(v any) reflect.Type { return reflect.TypeOf(v) }

func TestPlanAndHeaderMatchTheSchema(t *testing.T) {
	draft := fixtureDraftPlan(t)
	canarytest.SchemaParity(t, planSchema, draft)
	final := fixtureFinalPlan(t)
	canarytest.SchemaParity(t, planSchema, final)
}

// Header parity uses a wrapper schema whose root is the header definition.
func TestHeaderMatchesTheSchema(t *testing.T) {
	final := fixtureFinalPlan(t)
	h := fixtureHeader(t, final, Committed)
	canarytest.SchemaParityAt(t, planSchema, "#/$defs/public_job_header", h)
	hd := fixtureHeader(t, fixtureDraftPlan(t), Draft)
	canarytest.SchemaParityAt(t, planSchema, "#/$defs/public_job_header", hd)
}

// TestIDPatternsMatchTheSchemas: each schema's ID pattern is the one
// ValidID or ValidJobID applies, so a value Go accepts the schema accepts.
// The envelope keeps its own copies, so it validates without the plan's
// schema.
func TestIDPatternsMatchTheSchemas(t *testing.T) {
	for _, c := range []struct {
		schema, ref string
		goPattern   *regexp.Regexp
	}{
		{planSchema, "#/$defs/identifier", idPattern},
		{planSchema, "#/$defs/job_id", jobIDPattern},
		{envelopeSchema, "#/$defs/identifier", idPattern},
		{envelopeSchema, "#/$defs/job_id", jobIDPattern},
	} {
		if got := canarytest.Pattern(t, c.schema, c.ref); got != c.goPattern.String() {
			t.Errorf("%s %s:\nschema %s\nGo     %s", c.schema, c.ref, got, c.goPattern)
		}
	}
}

// TestEnvelopeSchemaStandsAlone: every "$ref" of the envelope schema names
// a place in the same file, so a validator needs no other schema.
func TestEnvelopeSchemaStandsAlone(t *testing.T) {
	raw, err := os.ReadFile(envelopeSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	var refs func(path string, node any)
	refs = func(path string, node any) {
		switch n := node.(type) {
		case map[string]any:
			for k, v := range n {
				if ref, ok := v.(string); ok && k == "$ref" && !strings.HasPrefix(ref, "#") {
					t.Errorf("%s: $ref %q names another file", path, ref)
				}
				refs(path+"/"+k, v)
			}
		case []any:
			for i, v := range n {
				refs(fmt.Sprintf("%s/%d", path, i), v)
			}
		}
	}
	refs("#", schema)
}

func TestPlanAndHeaderAreStructurallyNonSecret(t *testing.T) {
	allow := canarytest.Allow{Leaves: append(walkAllow.Leaves, "time.Time")}
	canarytest.Walk(t, reflect.TypeOf(ExecutionPlan{}), allow)
	canarytest.Walk(t, reflect.TypeOf(PublicJobHeader{}), allow)
}
