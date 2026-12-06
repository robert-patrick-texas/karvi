package app

import (
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestReportShowsEachKey: the dry-run text names each key the credential
// offers, in order, with its fingerprint, and a key without one by its
// path alone.
func TestReportShowsEachKey(t *testing.T) {
	r := records.PlanReport{
		ActivityID: "a1",
		Plan:       executionplan.ExecutionPlan{Commands: []string{"uptime"}, Targets: []executionplan.ExecutionTarget{{TargetID: "srv1"}}},
		Targets: []records.TargetReport{{TargetID: "srv1", Readiness: "ready", CredentialBinding: records.CredentialBindingReport{
			Status: records.BindingBound, CredentialID: "c1", Policy: "default", Backend: "builtin-operator-keys", DeviceUsername: "jsmith",
			Keys: []credentials.KeyRef{{Path: "/home/jsmith/.ssh/id_mldsa"}, {Path: "/home/jsmith/.ssh/id_ed25519", Fingerprint: "SHA256:gqWb9XUFl9LR7ILFQuaLvkS1Esy9lHfYs8O1LZE8eDY"}},
		}}},
	}
	var b strings.Builder
	if err := renderInspection(&b, "text", r, "", "parallel", "0640"); err != nil {
		t.Fatal(err)
	}
	want := "value not displayed)\n  key: /home/jsmith/.ssh/id_mldsa\n  key: /home/jsmith/.ssh/id_ed25519 SHA256:gqWb9XUFl9LR7ILFQuaLvkS1Esy9lHfYs8O1LZE8eDY\n"
	if !strings.Contains(b.String(), want) {
		t.Fatalf("the text lacks %q:\n%s", want, b.String())
	}
}
