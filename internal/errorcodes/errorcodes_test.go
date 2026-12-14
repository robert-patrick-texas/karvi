package errorcodes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRegistryIsValid(t *testing.T) {
	for _, err := range Validate() {
		t.Error(err)
	}
}

func TestGeneratedDocumentIsCurrent(t *testing.T) {
	path := filepath.Join(moduleRoot(t), "docs", "ERROR-CODES.md")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run make generate)", path, err)
	}
	if string(got) != RenderMarkdown() {
		t.Fatalf("%s is stale; run make generate", path)
	}
}

type testCodedError struct{ code string }

func (e testCodedError) Error() string     { return "message without prefix" }
func (e testCodedError) ErrorCode() string { return e.code }

func TestOfFindsCodesThroughWrapping(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{errors.New("dns_timeout: lookup timed out"), "dns_timeout"},
		{errors.New("ipc_invalid_json"), "ipc_invalid_json"},
		{fmt.Errorf("open: %w", testCodedError{"host_key_changed"}), "host_key_changed"},
		{fmt.Errorf("open: %w", errors.New("connection_refused: refused")), "connection_refused"},
		{errors.New("unregistered_code: text"), ""},
		{errors.New("config_semantic_error: retired codes are not returned"), ""},
		{errors.New("plain failure"), ""},
		{nil, ""},
	}
	for _, tc := range cases {
		if got := Of(tc.err); got != tc.want {
			t.Errorf("Of(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestWithExitFixesExitAndKeepsCode(t *testing.T) {
	err := WithExit(errors.New("transport_mapping_invalid: not exec:PATH"), 2)
	if got := ExitAt(err, "config_load_failed"); got != 2 {
		t.Fatalf("exit = %d, want 2", got)
	}
	if got := Message(err); got != "transport_mapping_invalid: not exec:PATH" {
		t.Fatalf("message = %q", got)
	}
	if WithExit(nil, 2) != nil {
		t.Fatal("WithExit(nil) must be nil")
	}
}

func TestExitForUsesRegistryThenFallback(t *testing.T) {
	if got := ExitFor(errors.New("management_address_scope_error: two devices"), 5); got != 4 {
		t.Fatalf("exit = %d, want 4", got)
	}
	if got := ExitFor(errors.New("askpass_prompt_unrecognized"), 8); got != 8 {
		t.Fatalf("code without an exit should use fallback; got %d", got)
	}
	if got := ExitFor(errors.New("plain"), 8); got != 8 {
		t.Fatalf("uncoded error should use fallback; got %d", got)
	}
}

// TestTextIsTheMessageAfterItsCode: Text is Message's text after its code,
// the code written however often, through any wrapping, and an uncoded
// error's whole text.
func TestTextIsTheMessageAfterItsCode(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{Errorf("capacity_root_unusable", "/srv/cap/server.lock is a link, not a file; remove it"), "/srv/cap/server.lock is a link, not a file; remove it"},
		{Errorf("cloginrc_malformed", "%w", Errorf("cloginrc_malformed", "router1.rc:2: unmatched open brace")), "router1.rc:2: unmatched open brace"},
		{fmt.Errorf("router1: %w", Errorf("dns_timeout", "lookup timed out")), "router1: lookup timed out"},
		{Ensure(errors.New("open /srv/cap/server.lock: permission denied"), "capacity_root_unusable"), "open /srv/cap/server.lock: permission denied"},
		{errors.New("dns_timeout: lookup timed out"), "lookup timed out"},
		{testCodedError{"host_key_changed"}, "message without prefix"},
		{errors.New("unregistered_code: text"), "unregistered_code: text"},
		{errors.New("plain failure"), "plain failure"},
		{nil, ""},
	}
	for _, tc := range cases {
		if got := Text(tc.err); got != tc.want {
			t.Errorf("Text(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

// TestContentBelowItsCode: a text that begins with a line break and two spaces
// stands whole below its code: Message keeps that beginning, also under a
// wrapping text and from an error made of its own string, with the code once.
// Text, beside a code in its own field, leaves it out.
func TestContentBelowItsCode(t *testing.T) {
	err := Errorf("commands_file_missing", "\n  a\n  b")
	for _, tc := range []struct {
		err           error
		message, text string
	}{
		{err, "commands_file_missing: \n  a\n  b", "a\n  b"},
		{errors.New(Message(err)), "commands_file_missing: \n  a\n  b", "a\n  b"},
		{fmt.Errorf("client planning: %w", err), "commands_file_missing: client planning: \n  a\n  b", "client planning: \n  a\n  b"},
		{errors.New(Message(fmt.Errorf("client planning: %w", err))), "commands_file_missing: client planning: \n  a\n  b", "client planning: \n  a\n  b"},
		{Errorf("commands_file_missing", " a \n"), "commands_file_missing: a", "a"},
		{Errorf("commands_file_missing", "\na"), "commands_file_missing: a", "a"},
	} {
		if got := Message(tc.err); got != tc.message {
			t.Errorf("Message(%q) = %q, want %q", tc.err, got, tc.message)
		}
		if got := Text(tc.err); got != tc.text {
			t.Errorf("Text(%q) = %q, want %q", tc.err, got, tc.text)
		}
	}
}
