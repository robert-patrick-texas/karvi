package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
)

// TestSSHWordParses: ssh is a command word with subcommands as config
// and setup are: ss m is ssh methods, a bare ssh names its subcommands,
// methods takes no positional, and each prints its help.
func TestSSHWordParses(t *testing.T) {
	for _, args := range [][]string{{"ss", "m"}, {"ssh", "methods"}, {"ssh", "meth"}} {
		if inv := mustParse(t, args...); inv.Path != "ssh methods" || inv.Help {
			t.Errorf("%q: path %q", args, inv.Path)
		}
	}
	for _, args := range [][]string{{"ssh", "--help"}, {"ss", "-h"}, {"ssh", "methods", "--help"}, {"ss", "m", "--h"}, {"ssh", "help"}} {
		if inv := mustParse(t, args...); !inv.Help || inv.helpText() != sshHelp {
			t.Errorf("%q: help %t", args, inv.Help)
		}
	}
	for args, code := range map[string]string{
		"ssh":                 "cli_subcommand_missing",
		"ssh x":               "cli_subcommand_unknown",
		"ssh methods router1": "cli_positional_unexpected",
		"ssh methods --all":   "cli_option_unknown",
	} {
		if got, _ := parseCode(t, strings.Fields(args)...); got != code {
			t.Errorf("%q: %s, want %s", args, got, code)
		}
	}
}

// sshMethodsSets are the global options of an ssh methods under a
// configuration of the test: OpenSSH system, the keys under the test's
// folder (one of a type no x/crypto reads, which the stand-in's ssh-keygen
// refuses too), and every place karvi might write named under a folder
// that does not exist.
func sshMethodsSets(t *testing.T, system string) (sets []string, keys, unmade string) {
	t.Helper()
	dir := testdir.Short(t)
	keys, unmade = filepath.Join(dir, "keys"), filepath.Join(dir, "unmade")
	if err := os.Mkdir(keys, 0o700); err != nil {
		t.Fatal(err)
	}
	ed, _ := sshkeytest.Ed25519(t, "")
	locked, _ := sshkeytest.Ed25519(t, "sentinel-passphrase")
	unknown, _ := sshkeytest.OpenSSH(t, "ssh-unknown@example.com", false)
	for name, data := range map[string][]byte{"id_ed25519": ed, "id_" + testopenssh.Refused: unknown, "id_locked": locked} {
		if err := os.WriteFile(filepath.Join(keys, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(cfg, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return []string{
		"--config", cfg,
		"--set", fmt.Sprintf("basedir=%q", filepath.Join(unmade, "base")),
		"--set", `sharedroot="none"`,
		"--set", fmt.Sprintf("spooldir=%q", filepath.Join(unmade, "spool")),
		"--set", fmt.Sprintf("ssh.known-hosts-file=%q", filepath.Join(unmade, "known_hosts")),
		"--set", fmt.Sprintf("audit.file=%q", filepath.Join(unmade, "audit.jsonl")),
		"--set", "audit.journald-required=false",
		"--set", fmt.Sprintf("ssh.transports.system=%q", system),
		"--set", fmt.Sprintf("ssh.identities=[%q, %q, %q, %q]", filepath.Join(keys, "id_absent"), filepath.Join(keys, "id_ed25519"), filepath.Join(keys, "id_"+testopenssh.Refused), filepath.Join(keys, "id_locked")),
	}, keys, unmade
}

// sshStandIn writes the stand-in OpenSSH (testopenssh) of short lists.
func sshStandIn(t *testing.T) string {
	t.Helper()
	return testopenssh.Write(t, testdir.Short(t), testopenssh.Options{Methods: sshalgorithms.Methods{
		Implemented: sshalgorithms.Lists{
			sshalgorithms.Kex:     {"curve25519-sha256", "sntrup761x25519-sha512", "diffie-hellman-group1-sha1"},
			sshalgorithms.HostKey: {"ssh-ed25519", "ssh-rsa", "ssh-dss"},
			sshalgorithms.Ciphers: {"aes256-gcm@openssh.com", "aes256-cbc", "3des-cbc"},
			sshalgorithms.MACs:    {"hmac-sha2-512", "umac-128@openssh.com", "hmac-md5"},
		},
		Defaults: sshalgorithms.Lists{
			sshalgorithms.Kex:     {"sntrup761x25519-sha512", "curve25519-sha256"},
			sshalgorithms.HostKey: {"ssh-ed25519"},
			sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"},
			sshalgorithms.MACs:    {"umac-128@openssh.com", "hmac-sha2-512"},
		},
	}})
}

// methodRow is the row ssh methods prints for name under out's kex
// heading's columns: native's word from native's own offer for karvi's
// lists less prohibit, then system's word; "" when the row would be -
// in both columns.
func methodRow(t *testing.T, out string, kind sshalgorithms.Kind, name, system string, prohibit []string) string {
	t.Helper()
	var first, col int
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "kex ") {
			first, col = strings.Index(line, "native"), strings.Index(line, "system")-strings.Index(line, "native")
		}
	}
	if first <= 0 || col <= 0 {
		t.Fatalf("no kex heading in\n%s", out)
	}
	offered, err := native.Offered(sshalgorithms.Ranked(), prohibit)
	if err != nil {
		t.Fatal(err)
	}
	word := "-"
	switch {
	case slices.Contains(offered[kind], name):
		word = "on"
	case native.Methods().Implements(kind, name):
		word = "off"
	}
	if word == "-" && system == "-" {
		return ""
	}
	pad := func(s string, w int) string { return s + strings.Repeat(" ", w-len(s)) }
	row := "  " + pad(name, first-2) + pad(word, col) + pad(system, col)
	if sshalgorithms.Weak(kind, name) {
		row += "weak"
	}
	return strings.TrimRight(row, " ")
}

// TestSSHMethodsShowsThisHost: karvi ss m shows each transport's line, the
// stand-in OpenSSH's methods in karvi's order with a site's prohibition
// on its kind's prohibited line, and the keys: the absent file left out,
// the one under a passphrase skipped with planning's reason, one of a
// type neither reads. It exits 0 and makes nothing: no base, no spool, no
// trust store, no daemon.
func TestSSHMethodsShowsThisHost(t *testing.T) {
	sets, keys, unmade := sshMethodsSets(t, sshStandIn(t))
	prohibit := []string{"umac-128@openssh.com"}
	sets = append(sets, "--set", `ssh-algorithms.prohibit=["umac-128@openssh.com"]`)
	var stdout, stderr bytes.Buffer
	if code := Main(append(sets, "ss", "m"), strings.NewReader(""), &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
	out := stdout.String()
	lines := strings.Split(out, "\n")
	if lines[0] != "native  "+native.Library() || lines[1] != "system  OpenSSH_10.2p1" {
		t.Fatalf("headers %q", lines[:2])
	}
	keyCol := len(keys) + len("/id_ed25519") + 4
	pad := func(s string, w int) string { return s + strings.Repeat(" ", w-len(s)) }
	wants := []string{
		"\n  prohibited  hmac-md5 hmac-md5-etm@openssh.com hmac-md5-96\n",
		" umac-64-etm@openssh.com umac-128@openssh.com\n",
		"\n" + pad("your keys", keyCol) + "native  system\n",
		"\n  " + pad(filepath.Join(keys, "id_ed25519"), keyCol-2) + "yes     yes\n",
		"\n  " + pad(filepath.Join(keys, "id_"+testopenssh.Refused), keyCol-2) + "no      no      x/crypto can't read it; OpenSSH can't load it\n",
		"\n  " + pad(filepath.Join(keys, "id_locked"), keyCol-2) + "skipped: protected by a passphrase\n",
	}
	for _, r := range []struct {
		kind         sshalgorithms.Kind
		name, system string
	}{
		{sshalgorithms.Kex, "curve25519-sha256", "on"},
		{sshalgorithms.Kex, "sntrup761x25519-sha512", "on"},
		{sshalgorithms.Ciphers, "aes256-cbc", "on"},
		{sshalgorithms.MACs, "hmac-sha2-512", "on"},
	} {
		wants = append(wants, "\n"+methodRow(t, out, r.kind, r.name, r.system, prohibit)+"\n")
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "id_absent") || strings.Contains(out, "\x1b") || strings.Contains(out, "\n  umac-128@openssh.com") {
		t.Errorf("output:\n%s", out)
	}
	if _, err := os.Stat(unmade); !os.IsNotExist(err) {
		t.Fatalf("made %s: %v", unmade, err)
	}
}

// TestSSHMethodsWithoutOpenSSH: an OpenSSH that cannot be found leaves
// the system column -, its line saying so; a name only it would have is
// no row; native's column shows as ever; the exit is 0, as karvi
// version's whatever the host's OpenSSH.
func TestSSHMethodsWithoutOpenSSH(t *testing.T) {
	sets, keys, _ := sshMethodsSets(t, filepath.Join(testdir.Short(t), "ssh"))
	var stdout, stderr bytes.Buffer
	if code := Main(append(sets, "ssh", "methods"), strings.NewReader(""), &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "\nsystem  not found\n") || !strings.Contains(out, "\n  "+filepath.Join(keys, "id_ed25519")+"  yes     -\n") {
		t.Errorf("output:\n%s", out)
	}
	for _, name := range []string{"curve25519-sha256", "sntrup761x25519-sha512", "diffie-hellman-group18-sha512"} {
		row := methodRow(t, out, sshalgorithms.Kex, name, "-", nil)
		if row == "" && strings.Contains(out, "\n  "+name+" ") {
			t.Errorf("%s is - in both columns, yet a row in\n%s", name, out)
		}
		if row != "" && !strings.Contains(out, "\n"+row+"\n") {
			t.Errorf("no %q in\n%s", row, out)
		}
	}
}

// TestSSHMethodsColour: display.color always colours a pipe; --nocolor
// turns it off; a configuration that fails to load is refused as config
// show refuses it.
func TestSSHMethodsColour(t *testing.T) {
	sets, _, _ := sshMethodsSets(t, sshStandIn(t))
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := Main(args, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	always := append(append([]string{}, sets...), "--set", `display.color="always"`)
	if code, out, _ := run(append(always, "ssh", "methods")...); code != 0 || !strings.Contains(out, "\x1b[") {
		t.Fatalf("always: exit %d, no escape", code)
	}
	if code, out, _ := run(append(append([]string{"--nocolor"}, always...), "ssh", "methods")...); code != 0 || strings.Contains(out, "\x1b") {
		t.Fatalf("--nocolor: exit %d %q", code, out)
	}
	code, out, errText := run(append(append([]string{}, sets...), "--set", `ssh-algorithms.prohibit=["x", "x"]`, "ssh", "methods")...)
	if code != 2 || out != "" || !strings.HasPrefix(errText, "config_ssh_algorithm_duplicate: ") {
		t.Fatalf("bad configuration: exit %d %q %q", code, out, errText)
	}
}
