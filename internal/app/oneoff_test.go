package app

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/records"
)

// TestOneOffRunsNoHelper: the credential helper runs under the policy and
// not under creds.source = "env".
func TestOneOffRunsNoHelper(t *testing.T) {
	for source, want := range map[string]string{"policy": "helped", "env": ""} {
		dir := t.TempDir()
		helper := filepath.Join(dir, "credh")
		if err := os.WriteFile(helper, []byte("#!/bin/sh\necho export NETUSER=helped\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		unsetNETUSER(t)
		input, err := credentialInput(context.Background(), loginCommon(t, dir, "ssh", nil, "creds.source="+source, fmt.Sprintf("creds.helper=%q", helper)), IO{Stderr: &bytes.Buffer{}})
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := input.LookupEnv("NETUSER"); got != want {
			t.Errorf("%s: NETUSER %q, want %q", source, got, want)
		}
	}
}

// TestLoginRecordsTheOneOff: a login's audit events name its policy, one-off
// under creds.source, and no password reaches them, --debug, or the output.
func TestLoginRecordsTheOneOff(t *testing.T) {
	t.Setenv("NETUSER", "oneoff")
	t.Setenv("NETPASS", "Hunter2")
	for source, policy := range map[string]string{"policy": "default", "env": "one-off"} {
		got := loginRouter1(t, nil, false, "accept-new", "", "creds.source="+source)
		if len(got.audit) != 2 {
			t.Fatalf("%s: %d audit events; stderr %q", source, len(got.audit), got.stderr)
		}
		for _, event := range got.audit {
			if event.Policy["credential_policy"] != policy || event.DeviceIdentity["device_username"] != "oneoff" {
				t.Errorf("%s: %s names %v by %v, want policy %s", source, event.EventName, event.DeviceIdentity, event.Policy, policy)
			}
		}
		if text := fmt.Sprint(got.audit) + got.stdout + got.stderr; strings.Contains(text, "Hunter2") {
			t.Errorf("%s: a password shown:\n%s", source, text)
		}
	}
}

// TestDryRunNamesTheOneOff: the dry run shows the policy one-off and, as
// information, the pin of an inventory row that was not used; a run under
// the policy names no pin.
func TestDryRunNamesTheOneOff(t *testing.T) {
	t.Setenv("NETUSER", "oneoff")
	t.Setenv("NETPASS", "Hunter2")
	dir := t.TempDir()
	inv, keyed := filepath.Join(dir, "inv.csv"), filepath.Join(dir, "keyed.csv")
	for path, body := range map[string]string{
		inv:   "name,management_address,platform,credkeyref\nrouter1,192.0.2.21,cisco_ios,core\nrouter2,192.0.2.22,cisco_ios,\n",
		keyed: "credkey,device_name,username,password\ncore,,pinned,pw\n,router2,general,pw\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dryRun := func(source string) string {
		t.Helper()
		sub := filepath.Join(dir, source)
		if err := os.Mkdir(sub, 0o700); err != nil {
			t.Fatal(err)
		}
		common := loginCommon(t, sub, "ssh", nil, "creds.source="+source, `credential-backend.keyed.type="csv"`, `credential-backend.keyed.scope="user"`, fmt.Sprintf("credential-backend.keyed.path=%q", keyed), `creds.backend-sequence=["keyed"]`)
		common.Inventory = []string{inv}
		var out, errs bytes.Buffer
		result := InspectRun(context.Background(), RunOptions{CommonOptions: common, Commands: []string{"show clock"}, Targets: []records.TargetInput{{Kind: "target", Value: "router1"}, {Kind: "target", Value: "router2"}}}, false, ReadTiming{}, IO{Stdout: &out, Stderr: &errs})
		if result.ExitCode != 0 || errs.Len() != 0 || strings.Contains(out.String(), "Hunter2") {
			t.Fatalf("%s: exit %d %v\n%s%s", source, result.ExitCode, result.Error, out.String(), errs.String())
		}
		return out.String()
	}
	const finding = "finding: info credkeyref_unused "
	if out := dryRun("policy"); !strings.Contains(out, "policy=default backend=keyed user=pinned") || strings.Contains(out, finding) {
		t.Errorf("under the policy:\n%s", out)
	}
	if out := dryRun("env"); strings.Count(out, "policy=one-off backend=builtin-env-fallback user=oneoff") != 2 || strings.Count(out, finding) != 1 || !strings.Contains(out, finding+"credkeyref \"core\" not used") {
		t.Errorf("one-off:\n%s", out)
	}
}
