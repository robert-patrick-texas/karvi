package credentialbackend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// oneOffPlace is an operator's home with a usable key, a .cloginrc whose
// one row serves every device as site, a CSV with a row keyed core as
// pinned, and once.csv holding body.
func oneOffPlace(t *testing.T, body string) (op credentials.Operator, once string) {
	t.Helper()
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	key, _ := sshkeytest.Ed25519(t, "")
	for name, data := range map[string]string{
		".ssh/id_ed25519": string(key),
		".cloginrc":       "add user * {site}\nadd password * {site-pw} {site-en}\n",
		"keyed.csv":       "credkey,username,password\ncore,pinned,pinned-pw\n",
		"once.csv":        body,
	} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: home}, filepath.Join(home, "once.csv")
}

// oneOffResolver is New under sets, its input input.
func oneOffResolver(t *testing.T, op credentials.Operator, input InputProvider, sets ...string) (*Resolver, error) {
	t.Helper()
	cfg, err := configload.Load(configload.Options{HomeDir: op.Home, SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(cfg, op, nil)
	if err == nil {
		r.SetInput(input)
	}
	return r, err
}

// answer is the login d gets as "user/password/enable policy backend", or
// the error's text.
func answer(r *Resolver, op credentials.Operator, d inventory.Device) string {
	got, err := r.Resolve(context.Background(), op, d)
	if err != nil {
		return err.Error()
	}
	defer got.Credential.Material.Destroy()
	user, password, enable, err := materialStrings(got.Credential.Material)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%s/%s/%s %s %s keys=%d", user, password, enable, got.Credential.Policy, got.Credential.Backend, len(got.Credential.Keys))
}

// TestOneOffReplacesEverySource: each source of a login answers under the
// policy and is passed by under creds.source, for the variables and for a
// file alike.
func TestOneOffReplacesEverySource(t *testing.T) {
	op, once := oneOffPlace(t, "device_name,username,password\n*,filed,filed-pw\n")
	router, server := inventory.Direct("router1", "cisco_ios", "native", 22), inventory.Direct("srv1", "linux", "native", 22)
	pinned := router
	pinned.CredKeyRef = "core"
	site := []string{`credential-backend.site.type="cloginrc"`}
	for _, c := range []struct {
		what   string
		device inventory.Device
		sets   []string
		policy string // the answer under creds.source = "policy"
	}{
		{"a * row", router, append(site, `creds.backend-sequence=["site"]`), "site/site-pw/site-en default site keys=0"},
		{"the operator's keys", server, nil, "jsmith// default builtin-operator-keys keys=1"},
		{"a pin", pinned, []string{`credential-backend.keyed.type="csv"`, `credential-backend.keyed.scope="user"`, `credential-backend.keyed.path="~/keyed.csv"`, `creds.backend-sequence=["keyed"]`}, "pinned/pinned-pw/ default keyed keys=0"},
		{"a pin no backend holds", pinned, nil, `credkeyref_unresolved: device router1: credkeyref "core": no keyed backend answered (asked: none; skipped, unkeyed: none); policy=default`},
		{"an empty fallback", router, []string{"platform.cisco_ios.fallback=[]"}, "credential_username_missing: no backend answered and the platform's fallback (none) supplied no username; policy=default"},
		{"a policy map", router, append(site, `credential-policy.lab.backend-sequence=["site"]`, `credential-policy-map.0.name="*"`, `credential-policy-map.0.policy="lab"`), "site/site-pw/site-en lab site keys=0"},
		{"the default transform", router, []string{`credential-transform.default.username=[{op="add-suffix", suffix="-adm"}]`}, "oneoff-adm/typed-pw/ default builtin-env-fallback keys=0"},
	} {
		for source, want := range map[string]string{
			"policy": c.policy,
			"env":    "oneoff/typed-pw/ one-off builtin-env-fallback keys=0",
			once:     "filed/filed-pw/ one-off builtin-credcsv keys=0",
		} {
			r, err := oneOffResolver(t, op, &scriptedInput{env: map[string]string{"NETUSER": "oneoff", "NETPASS": "typed-pw"}}, append([]string{"creds.source=" + source}, c.sets...)...)
			if err != nil {
				t.Fatalf("%s, %s: %v", c.what, source, err)
			}
			if got := answer(r, op, c.device); got != want {
				t.Errorf("%s, %s: %s\nwant %s", c.what, source, got, want)
			}
		}
	}
}

// TestOneOffFromTheVariables: under creds.source = "env" the terminal is
// asked for a missing or empty NETUSER or NETPASS, and for the enable
// secret only where the platform requires one; with no prompt the missing
// field is the failure. A --sudo device's password is NETSUDO's.
func TestOneOffFromTheVariables(t *testing.T) {
	op, _ := oneOffPlace(t, "")
	router, server := inventory.Direct("router1", "cisco_ios", "native", 22), inventory.Direct("srv1", "linux", "native", 22)
	root := server
	root.Sudo = true
	required, silent := "platform.cisco_ios.requires-enable=true", "creds.interactive-prompt=false"
	for _, c := range []struct {
		what   string
		device inventory.Device
		env    map[string]string
		sets   []string
		asked  string
		want   string
	}{
		{"nothing set", router, nil, nil, "username,password", "typed-username/typed-password/ one-off interactive-tty keys=0"},
		{"both empty", router, map[string]string{"NETUSER": "", "NETPASS": ""}, nil, "username,password", "typed-username/typed-password/ one-off interactive-tty keys=0"},
		{"no NETUSER", router, map[string]string{"NETPASS": "pw"}, nil, "username", "typed-username/pw/ one-off interactive-tty keys=0"},
		{"no NETPASS, on Linux", server, map[string]string{"NETUSER": "oneoff"}, nil, "password", "oneoff/typed-password/ one-off interactive-tty keys=0"},
		{"no NETENABLE", router, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw"}, nil, "", "oneoff/pw/ one-off builtin-env-fallback keys=0"},
		{"no NETENABLE, one required", router, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw"}, []string{required}, "enable_password", "oneoff/pw/typed-enable_password one-off interactive-tty keys=0"},
		{"all three", router, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw", "NETENABLE": "en"}, []string{required}, "", "oneoff/pw/en one-off builtin-env-fallback keys=0"},
		{"a sudo password", root, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw", "NETSUDO": "su"}, nil, "", "oneoff/pw/su one-off builtin-env-fallback keys=0"},
		{"no sudo password", root, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw"}, nil, "", "oneoff/pw/ one-off builtin-env-fallback keys=0"},
		{"no prompt, no NETUSER", router, nil, []string{silent}, "", "credential_username_missing: NETUSER is not set, and no prompt asked for a username; policy=one-off"},
		{"no prompt, no NETPASS", router, map[string]string{"NETUSER": "oneoff"}, []string{silent}, "", "credential_password_missing: password is required for the selected authentication policy; policy=one-off backend=builtin-env-fallback"},
	} {
		input := &scriptedInput{env: c.env, answers: map[string]string{}}
		for _, field := range []string{FieldUsername, FieldPassword, FieldEnablePassword} {
			input.answers[field] = "typed-" + field
		}
		r, err := oneOffResolver(t, op, input, append([]string{"creds.source=env"}, c.sets...)...)
		if err != nil {
			t.Fatal(err)
		}
		if got := answer(r, op, c.device); got != c.want || strings.Join(input.asked, ",") != c.asked {
			t.Errorf("%s: %s, asked %v\nwant %s, asked %s", c.what, got, input.asked, c.want, c.asked)
		}
	}
}

// TestOneOffFromAFile: under creds.source = PATH the first row that matches
// is the answer, whole or not, and no variable or prompt fills it: a blank
// username is the operator's own name, and a row with a credkey alone
// matches nothing, a pin that names it included.
func TestOneOffFromAFile(t *testing.T) {
	op, once := oneOffPlace(t, "device_name,credkey,username,password,enable_password\n"+
		",core,keyed,keyed-pw,\nrouter1,,first,pw1,en1\nrouter*,,second,pw2,\nsw1,,,pw3,\nsw2,,svc,,\n")
	device := func(name, pin string) inventory.Device {
		d := inventory.Direct(name, "cisco_ios", "native", 22)
		d.CredKeyRef = pin
		return d
	}
	input := noPrompt{t, map[string]string{"NETUSER": "oneoff", "NETPASS": "pw"}}
	r, err := oneOffResolver(t, op, input, "creds.source="+once)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		device inventory.Device
		want   string
	}{
		{device("router1", ""), "first/pw1/en1 one-off builtin-credcsv keys=0"},
		{device("router2", "core"), "second/pw2/ one-off builtin-credcsv keys=0"},
		{device("sw1", ""), "jsmith/pw3/ one-off builtin-credcsv keys=0"},
		{device("sw2", ""), "credential_password_missing: password is required for the selected authentication policy; policy=one-off backend=builtin-credcsv"},
		{device("sw3", "core"), "credential_csv_unmatched: no row of " + once + " matches"},
	} {
		if got := answer(r, op, c.device); got != c.want {
			t.Errorf("%s: %s\nwant %s", c.device.CanonicalName, got, c.want)
		}
	}
}

// TestOneOffFileRefusedOnce: a file that does not stand refuses the
// resolver itself, so a run says so once and before any device; the message
// names the file, no backend, and no cell.
func TestOneOffFileRefusedOnce(t *testing.T) {
	for _, c := range []struct {
		what, body string
		mode       os.FileMode
		code, says string
	}{
		{"others may read it", "device_name,username,password\n*,svc,Hunter2\n", 0o644, "credential_file_mode_unsafe", "once.csv mode is 0644; remediation: chmod o= "},
		{"an env: cell no device takes", "device_name,username,password\n*,svc,Hunter2\nsw1,env:Hunter2,pw\n", 0o600, "credential_csv_row_invalid", "once.csv:3: column username: "},
		{"no header row, equal cells", "*,svc,Hunter2,Hunter2\n", 0o600, "credential_csv_malformed", "once.csv: a header appears twice (the file needs a header row)"},
	} {
		op, once := oneOffPlace(t, c.body)
		if err := os.Chmod(once, c.mode); err != nil {
			t.Fatal(err)
		}
		_, err := oneOffResolver(t, op, nil, "creds.source="+once)
		if errorcodes.Of(err) != c.code || !strings.HasPrefix(errorcodes.Text(err), filepath.Dir(once)) || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), "Hunter2") {
			t.Errorf("%s: %v", c.what, err)
		}
	}
	op, once := oneOffPlace(t, "")
	if _, err := oneOffResolver(t, op, nil, "creds.source="+once+".absent"); errorcodes.Of(err) != "credential_file_unavailable" {
		t.Errorf("absent: %v", err)
	}
}
