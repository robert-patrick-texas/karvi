package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/records"
)

// closedTerminal is a terminal whose writes fail, as a closed stdout's do.
type closedTerminal struct{}

func (closedTerminal) Write([]byte) (int, error) {
	return 0, errors.New("write /dev/stdout: broken pipe")
}

// fakeLogin runs a login of 127.0.0.1 over a system transport whose ssh
// exits at once, with its trust store and scoreboards under a folder of
// the test's and its audit file at auditFile (required when required); it
// returns the result, the scoreboards folder, and the standard error.
func fakeLogin(t *testing.T, stdout io.Writer, auditFile string, required bool) (ActivityResult, string, string) {
	t.Helper()
	return fakeLoginWith(t, "exit 1\n", stdout, auditFile, required)
}

// fakeLoginWith is fakeLogin with script as the fake ssh's body (sh).
func fakeLoginWith(t *testing.T, script string, stdout io.Writer, auditFile string, required bool) (ActivityResult, string, string) {
	t.Helper()
	t.Setenv("NETUSER", "jsmith")
	t.Setenv("NETPASS", "S3cret")
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	common := loginCommon(t, dir, fakeSSH(t, dir, script), nil, `audit.file="`+auditFile+`"`, fmt.Sprintf("audit.file-required=%t", required))
	var stderr bytes.Buffer
	streams := IO{Stdin: strings.NewReader(""), Stdout: stdout, Stderr: &stderr}
	result := ExecuteLogin(context.Background(), LoginOptions{CommonOptions: common, Targets: []records.TargetInput{{Kind: "target", Value: "127.0.0.1"}}, Platform: "cisco_ios", Transport: "system"}, streams)
	return result, filepath.Join(dir, "scoreboards"), stderr.String()
}

// fakeSSH writes script (sh) into dir as a stand-in for OpenSSH and returns
// its path.
func fakeSSH(t *testing.T, dir, script string) string {
	t.Helper()
	fake := filepath.Join(dir, "fake-ssh")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	return fake
}

// loginCommon is a login's options for the operator jsmith, everything
// kept under dir: the base and trust store folders made there (0700), the
// scoreboards, the audit file audit.jsonl, the trust store
// trust/known_hosts, OpenSSH at ssh, no colour, and no prompt. roots are
// configuration files; each of sets is added, one naming a key again
// taking its place.
func loginCommon(t *testing.T, dir, ssh string, roots []string, sets ...string) CommonOptions {
	t.Helper()
	base, trust := filepath.Join(dir, "base"), filepath.Join(dir, "trust")
	for _, d := range []string{base, trust} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: roots, HomeDir: dir, SkipAuto: true, Environment: []string{}, Sets: append([]string{
		`basedir="` + base + `"`, `scoreboards="` + filepath.Join(dir, "scoreboards") + `"`,
		`audit.journald-required=false`, `audit.file="` + filepath.Join(dir, "audit.jsonl") + `"`,
		`ssh.known-hosts-file="` + filepath.Join(trust, "known_hosts") + `"`,
		`ssh.transports.system="` + ssh + `"`, `display.color="never"`,
		"creds.interactive-prompt=false",
	}, sets...)})
	if err != nil {
		t.Fatal(err)
	}
	return CommonOptions{Config: cfg, Operator: credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: dir}}
}

// TestLoginRefusesAMalformedSessionID: the ID the recording wrapper hands its
// child names files, so one that is not a job ID ends the login.
func TestLoginRefusesAMalformedSessionID(t *testing.T) {
	t.Setenv("NETUSER", "u")
	t.Setenv("NETPASS", "p")
	t.Setenv(RecorderSessionIDEnv, "../router1")
	dir := t.TempDir()
	common := loginCommon(t, dir, fakeSSH(t, dir, "exit 1\n"), nil)
	result := ExecuteLogin(context.Background(), LoginOptions{CommonOptions: common, Targets: []records.TargetInput{{Kind: "target", Value: "127.0.0.1"}}, Platform: "cisco_ios", Transport: "system"}, IO{Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: io.Discard})
	if want := RecorderSessionIDEnv + `: "../router1" is not a job ID (YYMMDD-HHMMSS-xx)`; !strings.HasPrefix(result.Error, "job_request_malformed: ") || !strings.HasSuffix(result.Error, want) {
		t.Errorf("exit %d, %q, want %s", result.ExitCode, result.Error, want)
	}
}

// loginSnapshot is the one scoreboard file in boards, decoded.
func loginSnapshot(t *testing.T, boards string) records.ScoreboardSnapshot {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(boards, "*.json"))
	if len(files) != 1 {
		t.Fatalf("scoreboard files %v", files)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var snap records.ScoreboardSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	return snap
}

// TestLoginHeaderWriteFailureEndsTheLogin: a login whose header cannot be
// written after its login.start ends as a session does: terminal_write_failed,
// a login.end with the error, and the scoreboard's final snapshot, never a
// running one.
func TestLoginHeaderWriteFailureEndsTheLogin(t *testing.T) {
	auditFile := filepath.Join(t.TempDir(), "audit.jsonl")
	result, boards, stderr := fakeLogin(t, closedTerminal{}, auditFile, false)
	if !strings.HasPrefix(result.Error, "terminal_write_failed: ") || result.ExitCode == 0 {
		t.Errorf("exit=%d error=%q, want terminal_write_failed; stderr %q", result.ExitCode, result.Error, stderr)
	}
	data, err := os.ReadFile(auditFile)
	if err != nil {
		t.Fatal(err)
	}
	var events []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var r records.AuditRecord
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		events = append(events, r.EventName+":"+r.Outcome)
	}
	if got := strings.Join(events, " "); got != "login.start: login.end:error" {
		t.Errorf("audit events %q, want login.start then login.end with the error", got)
	}
	snap := loginSnapshot(t, boards)
	canarytest.SchemaParityAt(t, "../../schema/scoreboard.schema.json", "#/properties/activity_id", snap.ActivityID)
	summary, _ := snap.ErrorSummary.(map[string]any)
	if snap.Status != "error" || snap.EndedAt == nil || snap.Counts.Failed != 1 || snap.Counts.InFlight != 0 || summary["code"] != "terminal_write_failed" {
		t.Errorf("scoreboard: status=%q ended=%v counts=%+v errors=%v", snap.Status, snap.EndedAt, snap.Counts, snap.ErrorSummary)
	}
}

// TestLoginStartAuditFailureEndsTheScoreboard: a login whose login.start
// cannot be written (a required audit file that refuses every write) ends
// before its session starts, as one whose header cannot be written does:
// audit_write_failed, and the scoreboard's final snapshot at error with
// the target failed, never a running one.
func TestLoginStartAuditFailureEndsTheScoreboard(t *testing.T) {
	result, boards, stderr := fakeLogin(t, &bytes.Buffer{}, "/dev/full", true)
	if !strings.HasPrefix(result.Error, "audit_write_failed: ") || result.ExitCode == 0 {
		t.Fatalf("exit=%d error=%q, want audit_write_failed; stderr %q", result.ExitCode, result.Error, stderr)
	}
	snap := loginSnapshot(t, boards)
	canarytest.SchemaParityAt(t, "../../schema/scoreboard.schema.json", "#/properties/activity_id", snap.ActivityID)
	summary, _ := snap.ErrorSummary.(map[string]any)
	entry, _ := errorcodes.Lookup("audit_write_failed")
	if snap.Status != "error" || snap.EndedAt == nil || snap.ElapsedNS < 0 || snap.Counts != (records.Counts{Total: 1, Completed: 1, Failed: 1}) || len(snap.Targets) != 1 || snap.Targets[0].State != records.TargetFail || summary["code"] != "audit_write_failed" || summary["category"] != entry.Category {
		t.Errorf("scoreboard: status=%q ended=%v counts=%+v targets=%+v errors=%v", snap.Status, snap.EndedAt, snap.Counts, snap.Targets, snap.ErrorSummary)
	}
}
