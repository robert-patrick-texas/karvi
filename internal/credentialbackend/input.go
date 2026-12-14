package credentialbackend

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/robert-patrick-texas/karvi/internal/termline"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
)

// Prompt fields of the built-in fallback.
const (
	FieldUsername       = "username"
	FieldPassword       = "password"
	FieldEnablePassword = "enable_password"
)

// PromptRequest is one field the built-in fallback needs from the operator.
type PromptRequest struct {
	// Field is username, password, or enable_password.
	Field string
	// Masked says the answer must not echo.
	Masked bool
	// Target is the device the resolver is working on; a provider that
	// prompts once for many targets may name the count instead.
	Target string
}

// Label is the operator-facing name of the field.
func (r PromptRequest) Label() string {
	switch r.Field {
	case FieldUsername:
		return "Username"
	case FieldEnablePassword:
		return "Enable password"
	default:
		return "Password"
	}
}

// question is what the operator is asked, the device named as every display
// names it (termtext.Visible).
func (r PromptRequest) question() string {
	return fmt.Sprintf("%s for %s: ", r.Label(), termtext.Visible(r.Target))
}

// InputProvider is the resolver's input: its one lookup of a variable, which
// the built-in fallback reads for NETUSER, NETPASS, NETENABLE, and NETSUDO
// and every backend reads through its request, and how the fallback asks for what is
// missing. It is local to the submitting client; the daemon supplies none,
// so a resolver without a provider has no environment and no terminal.
type InputProvider interface {
	LookupEnv(name string) (string, bool)
	Prompt(ctx context.Context, req PromptRequest) (string, error)
}

// TTYInput is the process environment and the controlling terminal, the
// provider command, login, and the client planner use.
type TTYInput struct{}

func (TTYInput) LookupEnv(name string) (string, bool) { return os.LookupEnv(name) }

// Prompt asks on the controlling terminal through the line editor
// (termline.Prompt): the answer is edited as a stream line is, and Ctrl-C
// or the context's end interrupts it. The editor reads in raw mode, where
// Ctrl-C is a key and not the signal, so the key is given back to the
// process as the interrupt it would have been: the run stops as at any
// other moment, and a stream ends with it.
func (TTYInput) Prompt(ctx context.Context, req PromptRequest) (string, error) {
	answer, err := termline.Prompt(ctx, req.question(), req.Masked)
	if errors.Is(err, termline.ErrInterrupt) {
		_ = syscall.Kill(os.Getpid(), syscall.SIGINT)
	}
	return answer, err
}

// SetInput replaces the provider; nil disables the environment fallback and
// every prompt, which is the daemon's configuration.
func (r *Resolver) SetInput(p InputProvider) { r.input = p }

// OmitEnable makes the resolver resolve no enable secret, for a login, whose
// operator types enable at the device: no platform requires one, NETENABLE
// and NETSUDO are not read, no prompt asks for one, and one a backend holds
// is dropped.
func (r *Resolver) OmitEnable() { r.omitEnable = true }

// UsernameOnly makes the resolver find the username alone, for ssh check,
// by a run's own walk. It makes no prompt. A username a run would ask for
// is credential_username_missing; a password it would ask for stays empty.
// No password is required. No enable secret is resolved (OmitEnable). A
// skipped operator key is not warned of; its notice stays on the answer.
func (r *Resolver) UsernameOnly() { r.usernameOnly, r.omitEnable = true, true }

// RegisterBackend adds or replaces a backend adapter under name, for adapters
// built outside the configuration table and for tests.
func (r *Resolver) RegisterBackend(name string, b credentialsBackend) { r.backends[name] = b }
