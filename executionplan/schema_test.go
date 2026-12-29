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
	planSchema       = "../schema/execution-plan.schema.json"
	envelopeSchema   = "../schema/credential-package-envelope.schema.json"
	auditSchema      = "../schema/audit.schema.json"
	recordSchema     = "../schema/command-record.schema.json"
	scoreboardSchema = "../schema/scoreboard.schema.json"
	manifestSchema   = "../schema/job-manifest.schema.json"
	summarySchema    = "../schema/job-summary.schema.json"
	ipcSchema        = "../schema/daemon-ipc.schema.json"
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

// TestIDPatternsMatchTheSchemas: each schema's ID is a string, and its
// pattern is the one ValidID or ValidJobID applies, so a value Go accepts
// the schema accepts. A field's row checks the node its "$ref" leads to.
// The envelope, the audit, the command record and the scoreboard keep their
// own copies, so each validates without the plan's schema. A receipt's
// package ID may be empty too.
func TestIDPatternsMatchTheSchemas(t *testing.T) {
	for _, c := range []struct {
		schema, ref string
		goPattern   *regexp.Regexp
	}{
		{planSchema, "#/$defs/identifier", idPattern},
		{planSchema, "#/$defs/job_id", jobIDPattern},
		{envelopeSchema, "#/$defs/identifier", idPattern},
		{envelopeSchema, "#/$defs/job_id", jobIDPattern},
		{auditSchema, "#/$defs/job_id", jobIDPattern},
		{auditSchema, "#/properties/job_id", jobIDPattern},
		{auditSchema, "#/properties/login_id", jobIDPattern},
		{recordSchema, "#/$defs/job_id", jobIDPattern},
		{recordSchema, "#/properties/job_id", jobIDPattern},
		{recordSchema, "#/properties/activity_id", jobIDPattern},
		{scoreboardSchema, "#/$defs/job_id", jobIDPattern},
		{scoreboardSchema, "#/properties/activity_id", jobIDPattern},
		{scoreboardSchema, "#/properties/job_id", jobIDPattern},
		{manifestSchema, "#/properties/job_id", jobIDPattern},
		{manifestSchema, "#/properties/activity_id", jobIDPattern},
		{summarySchema, "#/properties/job_id", jobIDPattern},
		{summarySchema, "#/properties/activity_id", jobIDPattern},
		{ipcSchema, "#/$defs/package_receipt/properties/package_id", regexp.MustCompile("^$|" + idPattern.String())},
	} {
		t.Run(c.schema+c.ref, func(t *testing.T) {
			node := canarytest.Node(t, c.schema, c.ref)
			if node["type"] != "string" {
				t.Errorf("%s %s: type %v, want string", c.schema, c.ref, node["type"])
			}
			if got := node["pattern"]; got != c.goPattern.String() {
				t.Errorf("%s %s:\nschema %v\nGo     %s", c.schema, c.ref, got, c.goPattern)
			}
		})
	}
}

// TestSchemasStandAlone: every "$ref" of the envelope, audit, command
// record and scoreboard schemas names a place in the same file, so a
// validator needs no other schema.
func TestSchemasStandAlone(t *testing.T) {
	for _, file := range []string{envelopeSchema, auditSchema, recordSchema, scoreboardSchema} {
		raw, err := os.ReadFile(file)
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
						t.Errorf("%s %s: $ref %q names another file", file, path, ref)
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
}

func TestPlanAndHeaderAreStructurallyNonSecret(t *testing.T) {
	allow := canarytest.Allow{Leaves: append(walkAllow.Leaves, "time.Time")}
	canarytest.Walk(t, reflect.TypeOf(ExecutionPlan{}), allow)
	canarytest.Walk(t, reflect.TypeOf(PublicJobHeader{}), allow)
}
