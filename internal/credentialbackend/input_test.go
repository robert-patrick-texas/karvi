package credentialbackend

import "testing"

// TestPromptNamesTheDeviceAsEveryDisplayDoes: the question shows a character
// of the device's name that a terminal does not show as text, so a password is
// not given to a device whose name only looks like the one meant.
func TestPromptNamesTheDeviceAsEveryDisplayDoes(t *testing.T) {
	req := PromptRequest{Field: FieldPassword, Target: "rtr\u200b1"}
	if got, want := req.question(), req.Label()+` for rtr\u200b1: `; got != want {
		t.Errorf("question %q, want %q", got, want)
	}
}
