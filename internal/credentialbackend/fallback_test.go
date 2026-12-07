package credentialbackend

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// scriptedInput answers the variables from a map and each prompt from a
// map by field, recording the variables looked up (under mu: devices
// resolving in parallel share it) and the prompts.
type scriptedInput struct {
	env     map[string]string
	answers map[string]string
	asked   []string
	mu      sync.Mutex
	looked  []string
}

func (s *scriptedInput) LookupEnv(name string) (string, bool) {
	s.mu.Lock()
	s.looked = append(s.looked, name)
	s.mu.Unlock()
	v, ok := s.env[name]
	return v, ok
}

func (s *scriptedInput) Prompt(_ context.Context, req PromptRequest) (string, error) {
	s.asked = append(s.asked, req.Field)
	return s.answers[req.Field], nil
}

// TestPlatformFallback is the walk after the policy's backends (none here):
// the platform's fallback in order, netvars, keys, and prompt.
func TestPlatformFallback(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	key, fingerprint := sshkeytest.Ed25519(t, "")
	locked, _ := sshkeytest.Ed25519(t, "lab passphrase")
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_ed25519"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_ecdsa"), locked, 0o600); err != nil {
		t.Fatal(err)
	}
	op := credentials.Operator{Username: "netops", UID: os.Getuid(), Home: home}
	resolve := func(t *testing.T, d inventory.Device, input *scriptedInput, sets ...string) (credentials.Resolved, error) {
		t.Helper()
		cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(cfg, op, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.SetInput(input)
		got, err := r.Resolve(context.Background(), op, d)
		if err == nil {
			t.Cleanup(got.Credential.Material.Destroy)
		}
		return got, err
	}
	netvars := func() *scriptedInput {
		return &scriptedInput{env: map[string]string{"NETUSER": "netuser", "NETPASS": "netpass"}}
	}
	server := inventory.Direct("srv1", "linux", "native", 22)
	router := inventory.Direct("rtr1", "cisco_ios", "native", 22)

	// linux: keys alone; the variables never reach a server unasked, and a
	// key that fails is a notice on the credential.
	got, err := resolve(t, server, netvars())
	if err != nil {
		t.Fatal(err)
	}
	if got.Credential.Backend != "builtin-operator-keys" || got.DeviceUsername != "netops" || got.Credential.Material.PasswordSet() {
		t.Fatalf("keys: %+v %s", got.Credential, got.DeviceUsername)
	}
	if len(got.Credential.Keys) != 1 || got.Credential.Keys[0].Path != filepath.Join(home, ".ssh", "id_ed25519") || got.Credential.Keys[0].Fingerprint != fingerprint {
		t.Fatalf("keys: %+v", got.Credential.Keys)
	}
	if len(got.Notices) != 1 || got.Notices[0].Code != "operator_key_skipped" || got.Notices[0].Details["file"] != filepath.Join(home, ".ssh", "id_ecdsa") || got.Notices[0].Details["reason"] != "protected by a passphrase" {
		t.Fatalf("notices: %+v", got.Notices)
	}
	// linux_shell is linux's.
	if got, err := resolve(t, inventory.Direct("bast1", "linux_shell", "native", 22), netvars()); err != nil || got.Credential.Backend != "builtin-operator-keys" {
		t.Fatalf("linux_shell: %+v %v", got.Credential, err)
	}
	// No key left: the files examined are listed.
	_, err = resolve(t, server, netvars(), `ssh.identities=["~/.ssh/id_ecdsa", "~/.ssh/id_rsa"]`)
	if errorcodes.Of(err) != "credential_operator_keys_missing" || !strings.Contains(err.Error(), "id_ecdsa (skipped: protected by a passphrase), "+filepath.Join(home, ".ssh", "id_rsa")+" (absent)") {
		t.Fatalf("no key: %v", err)
	}
	// Telnet takes no key.
	if _, err := resolve(t, inventory.Direct("srv1", "linux", "telnet", 23), netvars()); errorcodes.Of(err) != "credential_password_missing" {
		t.Fatalf("telnet: %v", err)
	}
	// The site's option: the variables first, then the keys.
	opt := `platform.linux.fallback=["netvars", "keys"]`
	if got, err := resolve(t, server, netvars(), opt); err != nil || got.Credential.Backend != "builtin-env-fallback" || got.DeviceUsername != "netuser" || len(got.Credential.Keys) != 0 {
		t.Fatalf("netvars then keys: %+v %v", got.Credential, err)
	}
	// NETUSER alone makes no whole credential, and the keys answer.
	if got, err := resolve(t, server, &scriptedInput{env: map[string]string{"NETUSER": "netuser"}}, opt); err != nil || got.Credential.Backend != "builtin-operator-keys" {
		t.Fatalf("netuser alone: %+v %v", got.Credential, err)
	}
	// An alias takes its driver's fallback.
	if got, err := resolve(t, inventory.Direct("app1", "appliance", "native", 22), netvars(), `platform.appliance.driver="linux"`); err != nil || got.Credential.Backend != "builtin-operator-keys" {
		t.Fatalf("alias: %+v %v", got.Credential, err)
	}
	// An empty fallback is none.
	if _, err := resolve(t, server, netvars(), `platform.linux.fallback=[]`); errorcodes.Of(err) != "credential_username_missing" || !strings.Contains(err.Error(), "fallback (none)") {
		t.Fatalf("empty: %v", err)
	}

	// A router: the variables, then the prompt for what they leave.
	if got, err := resolve(t, router, netvars()); err != nil || got.Credential.Backend != "builtin-env-fallback" || got.DeviceUsername != "netuser" {
		t.Fatalf("router netvars: %+v %v", got.Credential, err)
	}
	input := &scriptedInput{env: map[string]string{"NETUSER": "netuser"}, answers: map[string]string{FieldPassword: "typed"}}
	if got, err := resolve(t, router, input); err != nil || got.Credential.Backend != "interactive-tty" || got.DeviceUsername != "netuser" || strings.Join(input.asked, ",") != FieldPassword {
		t.Fatalf("router prompt: %+v %v %v", got.Credential, err, input.asked)
	}
	// Without the prompt, the variables' missing field is the failure.
	if _, err := resolve(t, router, &scriptedInput{env: map[string]string{"NETUSER": "netuser"}}, "creds.interactive-prompt=false"); errorcodes.Of(err) != "credential_password_missing" {
		t.Fatalf("router no prompt: %v", err)
	}
	// NETPASS alone names no username, as before.
	if _, err := resolve(t, router, &scriptedInput{env: map[string]string{"NETPASS": "netpass"}}, "creds.interactive-prompt=false"); errorcodes.Of(err) != "credential_username_missing" {
		t.Fatalf("router netpass alone: %v", err)
	}
	// A router given the keys by its table.
	if got, err := resolve(t, router, &scriptedInput{}, `platform.cisco_ios.fallback=["keys"]`); err != nil || got.Credential.Backend != "builtin-operator-keys" {
		t.Fatalf("router keys: %+v %v", got.Credential, err)
	}
}

// TestOmitEnableResolvesNoEnableSecret: under OmitEnable, as for a login, a
// platform with requires-enable neither asks for the enable secret nor
// refuses a credential without one, NETENABLE is not read, and an enable
// secret a backend holds is dropped. A password is still required.
func TestOmitEnableResolvesNoEnableSecret(t *testing.T) {
	op := credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: t.TempDir()}
	router := inventory.Direct("router1", "cisco_ios", "system", 22)
	resolve := func(t *testing.T, input *scriptedInput, sets ...string) (credentials.Resolved, error) {
		t.Helper()
		cfg, err := configload.Load(configload.Options{HomeDir: op.Home, SkipAuto: true, Environment: []string{}, Sets: append([]string{"platform.cisco_ios.requires-enable=true"}, sets...)})
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(cfg, op, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.SetInput(input)
		r.OmitEnable()
		got, err := r.Resolve(context.Background(), op, router)
		if err == nil {
			t.Cleanup(got.Credential.Material.Destroy)
		}
		return got, err
	}
	prompted := &scriptedInput{answers: map[string]string{FieldUsername: "jsmith", FieldPassword: "S3cret", FieldEnablePassword: "en-S3cret"}}
	if got, err := resolve(t, prompted); err != nil || got.Credential.Material.EnablePasswordSet() || strings.Join(prompted.asked, ",") != "username,password" {
		t.Errorf("the prompts: asked %v, err %v", prompted.asked, err)
	}
	if _, err := resolve(t, &scriptedInput{env: map[string]string{"NETUSER": "jsmith", "NETPASS": "S3cret"}}, "creds.interactive-prompt=false"); err != nil {
		t.Errorf("no enable secret: %v", err)
	}
	// A login still needs a password.
	if _, err := resolve(t, &scriptedInput{env: map[string]string{"NETUSER": "jsmith"}}, "creds.interactive-prompt=false"); errorcodes.Of(err) != "credential_password_missing" {
		t.Errorf("no password: %v", err)
	}
	for backend, sets := range map[string][]string{
		"builtin-env-fallback": nil,
		"e":                    {`credential-backend.e.type="env"`, `credential-backend.e.username-var-template="NETUSER"`, `credential-backend.e.password-var-template="NETPASS"`, `credential-backend.e.enable-var-template="NETENABLE"`, `creds.backend-sequence=["e"]`},
	} {
		got, err := resolve(t, &scriptedInput{env: map[string]string{"NETUSER": "jsmith", "NETPASS": "S3cret", "NETENABLE": "en-S3cret"}}, append(sets, "creds.interactive-prompt=false")...)
		if err != nil || got.Credential.Backend != backend || got.Credential.Material.EnablePasswordSet() {
			t.Errorf("NETENABLE set, %s: backend %q, enable resolved %t, err %v", backend, got.Credential.Backend, err == nil && got.Credential.Material.EnablePasswordSet(), err)
		}
	}
}

// noPrompt answers the variables from a map and fails the test at any
// prompt.
type noPrompt struct {
	t   *testing.T
	env map[string]string
}

func (n noPrompt) LookupEnv(name string) (string, bool) { v, ok := n.env[name]; return v, ok }

func (n noPrompt) Prompt(_ context.Context, req PromptRequest) (string, error) {
	n.t.Errorf("prompted for the %s", req.Field)
	return "", errors.New("no prompt")
}

// TestUsernameOnly: the mode finds the user a run logs in as by the run's
// own walk, and never prompts: a backend's user with no password; NETUSER
// without NETPASS, where a run asks only for the password; the operator's
// name and keys on linux, NETUSER set; a user on a platform that requires
// an enable secret, none found. Where a run asks for the username, or
// nothing names one, the code is credential_username_missing; a pin no
// source answers, a backend's failure, and no usable key keep the run's
// codes. A .cloginrc user line alone matches nothing, in a run too: the
// walk goes on. Each case also runs in the run's mode, which differs only
// in what it asks and requires.
func TestUsernameOnly(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	key, _ := sshkeytest.Ed25519(t, "")
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_ed25519"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	rc := filepath.Join(home, "cloginrc")
	if err := os.WriteFile(rc, []byte("add user router1 {admin2}\nadd password router1 {}\nadd user router2 {admin3}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wide := filepath.Join(home, "wide.rc")
	if err := os.WriteFile(wide, []byte("add password router1 {pw}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	op := credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: home}
	rancid := func(path string) []string {
		return []string{`credential-backend.rancid.type="cloginrc"`, fmt.Sprintf("credential-backend.rancid.path=%q", path), `creds.backend-sequence=["rancid"]`}
	}
	type outcome struct {
		user, source string
		err, runErr  error
	}
	// resolve is the mode's answer, and the run's error for the same input.
	resolve := func(t *testing.T, d inventory.Device, env map[string]string, sets ...string) outcome {
		t.Helper()
		cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
		if err != nil {
			t.Fatal(err)
		}
		answer := func(usernameOnly bool, input InputProvider) (credentials.Resolved, error) {
			r, err := New(cfg, op, nil)
			if err != nil {
				t.Fatal(err)
			}
			r.SetInput(input)
			if usernameOnly {
				r.UsernameOnly()
			}
			got, err := r.Resolve(context.Background(), op, d)
			if err == nil {
				t.Cleanup(got.Credential.Material.Destroy)
			}
			return got, err
		}
		got, err := answer(true, noPrompt{t, env})
		if err == nil && got.Credential.Material.EnablePasswordSet() {
			t.Errorf("%s: an enable secret resolved", d.CanonicalName)
		}
		_, runErr := answer(false, &scriptedInput{env: env, answers: map[string]string{FieldUsername: "typed", FieldPassword: "typed"}})
		return outcome{got.DeviceUsername, got.Credential.Backend, err, runErr}
	}
	netuser := map[string]string{"NETUSER": "svc-net"}
	router1 := inventory.Direct("router1", "cisco_ios", "native", 22)
	router2 := inventory.Direct("router2", "cisco_ios", "native", 22)
	srv1 := inventory.Direct("srv1", "linux", "native", 22)
	pinned := router1
	pinned.CredKeyRef = "core-admin"

	for _, c := range []struct {
		what         string
		device       inventory.Device
		env          map[string]string
		sets         []string
		user, source string
		code         string // the mode's code; "" for a user
		runCode      string // the run's code; "" for a credential
	}{
		{"a .cloginrc user, its password empty", router1, nil, rancid(rc), "admin2", "rancid", "", "credential_password_missing"},
		{"a .cloginrc user line alone", router2, netuser, rancid(rc), "svc-net", "builtin-env-fallback", "", ""},
		{"NETUSER without NETPASS", router1, netuser, nil, "svc-net", "builtin-env-fallback", "", ""},
		{"NETUSER without NETPASS, no prompt", router1, netuser, []string{"creds.interactive-prompt=false"}, "svc-net", "builtin-env-fallback", "", "credential_password_missing"},
		{"linux, NETUSER set", srv1, netuser, nil, "jsmith", "builtin-operator-keys", "", ""},
		{"requires enable, none found", router1, map[string]string{"NETUSER": "svc-net", "NETPASS": "S3cret"}, []string{"platform.cisco_ios.requires-enable=true", "creds.interactive-prompt=false"}, "svc-net", "builtin-env-fallback", "", "credential_enable_missing"},
		{"a run asks the username", router1, nil, nil, "", "", "credential_username_missing", ""},
		{"a run asks the username before the keys", srv1, nil, []string{`platform.linux.fallback=["prompt", "keys"]`}, "", "", "credential_username_missing", ""},
		{"no username asked, the keys after", srv1, nil, []string{`platform.linux.fallback=["prompt", "keys"]`, "creds.prompt-for-username=false"}, "jsmith", "builtin-operator-keys", "", ""},
		{"nothing names a user", router1, nil, []string{"creds.interactive-prompt=false"}, "", "", "credential_username_missing", "credential_username_missing"},
		{"no username asked, nothing names one", router1, nil, []string{"creds.prompt-for-username=false"}, "", "", "credential_username_missing", "credential_username_missing"},
		{"a pin no source answers", pinned, netuser, nil, "", "", "credkeyref_unresolved", "credkeyref_unresolved"},
		{"a backend's failure", router1, netuser, rancid(wide), "", "", "credential_file_mode_unsafe", "credential_file_mode_unsafe"},
		{"no key usable", srv1, nil, []string{`ssh.identities=["~/.ssh/id_absent"]`}, "", "", "credential_operator_keys_missing", "credential_operator_keys_missing"},
	} {
		got := resolve(t, c.device, c.env, c.sets...)
		if got.user != c.user || got.source != c.source || errorcodes.Of(got.err) != c.code || (c.code != "") != (got.err != nil) {
			t.Errorf("%s: user %q from %q, err %v; want %q from %q, code %q", c.what, got.user, got.source, got.err, c.user, c.source, c.code)
		}
		if errorcodes.Of(got.runErr) != c.runCode || (c.runCode != "") != (got.runErr != nil) {
			t.Errorf("%s: the run's err %v, want code %q", c.what, got.runErr, c.runCode)
		}
	}

	// A skipped key is a notice on the answer, never a warning line.
	if err := os.WriteFile(filepath.Join(home, ".ssh", "id_locked"), sshkeytest.Locked(t), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{`ssh.identities=["~/.ssh/id_locked", "~/.ssh/id_ed25519"]`}})
	if err != nil {
		t.Fatal(err)
	}
	var warned []string
	r, err := New(cfg, op, func(s string) { warned = append(warned, s) })
	if err != nil {
		t.Fatal(err)
	}
	r.SetInput(noPrompt{t, nil})
	r.UsernameOnly()
	got, err := r.Resolve(context.Background(), op, srv1)
	if err != nil || got.DeviceUsername != "jsmith" || len(got.Notices) != 1 || got.Notices[0].Code != "operator_key_skipped" || len(warned) != 0 {
		t.Fatalf("a skipped key: user %q, notices %+v, warned %q, err %v", got.DeviceUsername, got.Notices, warned, err)
	}
	got.Credential.Material.Destroy()
}
