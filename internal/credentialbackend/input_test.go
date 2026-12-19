package credentialbackend

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/testpty"
)

// TestPromptNamesTheDeviceAsEveryDisplayDoes: the question shows a character
// of the device's name that a terminal does not show as text, so a password is
// not given to a device whose name only looks like the one meant.
func TestPromptNamesTheDeviceAsEveryDisplayDoes(t *testing.T) {
	req := PromptRequest{Field: FieldPassword, Target: "rtr\u200b1"}
	if got, want := req.question(), req.Label()+` for rtr\u200b1: `; got != want {
		t.Errorf("question %q, want %q", got, want)
	}
}

// asked is TestTTYInputAsksTheQuestion's request: a device whose name holds
// a character that question() shows as text.
var asked = PromptRequest{Field: FieldPassword, Target: "rtr\u200b1"}

// TestTTYInputAsksTheQuestion: TTYInput.Prompt asks question() on the
// controlling terminal. A child of the test binary has the pseudo-terminal
// for its controlling one, so this process never opens /dev/tty.
func TestTTYInputAsksTheQuestion(t *testing.T) {
	master, slave := testpty.Open(t)
	sent := testpty.Record(master)
	cmd := exec.Command(os.Args[0], "-test.run=^TestTTYInputAsksTheQuestionChild$")
	cmd.Env = append(os.Environ(), "KARVI_TEST_TTYINPUT=1")
	cmd.Stdin = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the child: %v\n%s", err, out)
	}
	if got := sent.Wait(t, slave); !strings.Contains(got, asked.question()) {
		t.Errorf("the terminal was sent %q, want %q in it", got, asked.question())
	}
}

// TestTTYInputAsksTheQuestionChild is TestTTYInputAsksTheQuestion's child:
// it asks with a context already ended, so the prompt is shown and ends at
// once.
func TestTTYInputAsksTheQuestionChild(t *testing.T) {
	if os.Getenv("KARVI_TEST_TTYINPUT") == "" {
		t.Skip("run by TestTTYInputAsksTheQuestion")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (TTYInput{}).Prompt(ctx, asked); err != context.Canceled {
		t.Fatalf("Prompt: %v, want the context's end", err)
	}
}
