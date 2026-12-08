package systemssh

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/platform"
)

// fakeQueryBinary answers ssh -Q like OpenSSH 9.6 for kex (no ML-KEM) and
// cipher (no CBC but aes128-cbc), and nothing for mac and
// HostKeyAlgorithms, as a stand-in would; with defaults, ssh -G -F none
// gives its own lists, certificate, security-key and 64-bit names among
// them, else it fails.
func fakeQueryBinary(t *testing.T, defaults bool) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ssh")
	g := `  "-G -F") exit 255 ;;`
	if defaults {
		g = `  "-G -F") printf 'kexalgorithms curve25519-sha256,ecdh-sha2-nistp256\nciphers aes128-ctr,aes256-gcm@openssh.com\nmacs umac-64-etm@openssh.com,umac-128-etm@openssh.com,hmac-sha2-256\nhostkeyalgorithms ssh-ed25519-cert-v01@openssh.com,ssh-ed25519,sk-ssh-ed25519@openssh.com\n' ;;`
	}
	script := `#!/bin/sh
case "$1 $2" in
  "-Q kex") printf 'diffie-hellman-group14-sha1\nsntrup761x25519-sha512@openssh.com\ncurve25519-sha256\necdh-sha2-nistp256\n' ;;
  "-Q cipher") printf 'aes128-ctr\naes256-ctr\naes128-cbc\naes256-gcm@openssh.com\n' ;;
  "-Q mac") printf 'switch01#' ;;
` + g + `
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// TestGeneratedConfigOffersTheOrder: the generated configuration writes
// every list: the device's names the binary implements, in order, then
// the binary's own other defaults, less the prohibited names. A list the
// binary did not answer for passes as written.
func TestGeneratedConfigOffersTheOrder(t *testing.T) {
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`}})
	if err != nil {
		t.Fatal(err)
	}
	bin := fakeQueryBinary(t, true)
	lists := sshalgorithms.Apply(cfg.SSHAlgorithms(), map[string]any{"ciphers-append": []any{"aes128-cbc"}})
	f := Factory{Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), Algorithms: lists}
	m, _ := methods(cfg, bin, nil)
	f.offered, err = f.offeredAlgorithms(m)
	if err != nil {
		t.Fatal(err)
	}
	text, err := f.renderConfig()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"  KexAlgorithms sntrup761x25519-sha512@openssh.com,curve25519-sha256,ecdh-sha2-nistp256,diffie-hellman-group14-sha1\n",
		"  Ciphers aes256-gcm@openssh.com,aes256-ctr,aes128-ctr,aes128-cbc\n",
		"  MACs hmac-sha2-512-etm@openssh.com,hmac-sha2-256-etm@openssh.com,hmac-sha2-512,hmac-sha2-256,hmac-sha1,umac-128-etm@openssh.com\n",
		"  HostKeyAlgorithms " + strings.Join(sshalgorithms.Ranked()[sshalgorithms.HostKey], ",") + "\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("want %q in:\n%s", want, text)
		}
	}

	// A list the binary implements none of gives way to its own defaults.
	f = Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir(), Algorithms: sshalgorithms.Apply(cfg.SSHAlgorithms(), map[string]any{"kex": []any{"mlkem768x25519-sha256"}})}
	opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(opened.(*Driver).f.offered[sshalgorithms.Kex], ","); got != "curve25519-sha256,ecdh-sha2-nistp256" {
		t.Fatalf("kex offered %s", got)
	}
	opened.Close()

	// With no defaults of its own (ssh -G failed), it fails before any
	// connection.
	f.Binary = fakeQueryBinary(t, false)
	_, err = f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.Contains(err.Error(), "system has no key exchange algorithm left to offer: each name of the list (mlkem768x25519-sha256) and its own defaults is prohibited, not implemented, or weak and not in the list") {
		t.Fatalf("unavailable: %v", err)
	}
}

func TestNegotiationFailureDiagnostic(t *testing.T) {
	offered := sshalgorithms.Ranked()
	kind, err, ok := negotiationFailure("Unable to negotiate with 192.0.2.10 port 22: no matching key exchange method found. Their offer: diffie-hellman-group1-sha1,kex-strict-s-v00@openssh.com\r\n", offered)
	if !ok || kind != sshalgorithms.Kex || errorcodes.Of(err) != "ssh_algorithm_negotiation_failed" || !strings.Contains(err.Error(), "the device offered diffie-hellman-group1-sha1") {
		t.Fatalf("%s %v %t", kind, err, ok)
	}
	if kind, err, ok := negotiationFailure("Unable to negotiate with 192.0.2.10 port 22: no matching cipher found. Their offer: aes128-cbc,3des-cbc", offered); !ok || kind != sshalgorithms.Ciphers || !strings.Contains(err.Error(), "karvi offered "+strings.Join(offered[sshalgorithms.Ciphers], ",")+";") {
		t.Fatalf("cipher: %s %v %t", kind, err, ok)
	}
	if _, _, ok := negotiationFailure("Permission denied (password).", offered); ok {
		t.Fatal("matched an authentication failure")
	}
}

// TestHostKeyAliasIsTheIdentity: OpenSSH
// checks the device under the canonical name on port 22 and [canonical]:PORT
// on any other port. The name keeps every character: rtr1] is not rtr1.
func TestHostKeyAliasIsTheIdentity(t *testing.T) {
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		port uint16
		want string
	}{{"switch01", 22, "HostKeyAlias=switch01"}, {"switch01", 2222, "HostKeyAlias=[switch01]:2222"}, {"rtr1]", 22, "HostKeyAlias=rtr1]"}, {"rtr1]", 2222, "HostKeyAlias=[rtr1]]:2222"}} {
		f := Factory{Binary: fakeQueryBinary(t, true), Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir()}
		driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: tc.port, Username: "operator", Metadata: map[string]string{"canonical_name": tc.name}})
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Join(driver.(*Driver).baseArgs(), " ")
		driver.Close()
		if !strings.Contains(args, " "+tc.want+" ") {
			t.Errorf("%s port %d: %s", tc.name, tc.port, args)
		}
	}
}

// envBinary writes a stand-in ssh that answers one name for each -Q and
// ssh -G's key exchanges, and writes the environment of each call to a
// file beside it (env.-Qkex, env.-G-F, ...).
func envBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ssh")
	script := `#!/bin/sh
env >"${0%/*}/env.$1$2"
case "$1 $2" in
  "-Q kex") printf 'curve25519-sha256\n' ;;
  "-Q cipher") printf 'aes256-ctr\n' ;;
  "-Q mac") printf 'hmac-sha2-256\n' ;;
  "-Q HostKeyAlgorithms") printf 'ssh-ed25519\n' ;;
  "-G -F") printf 'kexalgorithms curve25519-sha256\n' ;;
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// TestOpenSSHQueriesTakeTheChildEnvironment: ssh -Q and ssh -G run with the
// environment the transport gives ssh: the child-environment allow-list,
// not this process's whole environment, and not PATH alone.
func TestOpenSSHQueriesTakeTheChildEnvironment(t *testing.T) {
	t.Setenv("KARVI_TEST_ALLOWED", "kept")
	t.Setenv("KARVI_TEST_DENIED", "dropped")
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`, `security.child-environment-allowlist=["KARVI_TEST_ALLOWED"]`}})
	if err != nil {
		t.Fatal(err)
	}
	bin := envBinary(t)
	f := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir()}
	opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if err != nil {
		t.Fatal(err)
	}
	opened.Close()
	for _, call := range []string{"-Qkex", "-Qcipher", "-Qmac", "-QHostKeyAlgorithms", "-G-F"} {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(bin), "env."+call))
		if err != nil {
			t.Fatalf("%s: %v", call, err)
		}
		env := "\n" + string(data)
		if !strings.Contains(env, "\nKARVI_TEST_ALLOWED=kept\n") || strings.Contains(env, "KARVI_TEST_DENIED") || !strings.Contains(env, "\nPATH=") {
			t.Fatalf("%s environment:\n%s", call, data)
		}
	}
}

// TestOfferDebugLine: under --debug, system names its offer in one line,
// in the shape of native's: the target, the address, the host-key policy,
// and each list.
func TestOfferDebugLine(t *testing.T) {
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`}})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	f := Factory{Binary: envBinary(t), Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir(), Debug: func(line string) { lines = append(lines, line) }}
	opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 2222, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if err != nil {
		t.Fatal(err)
	}
	opened.Close()
	want := `system SSH offer target="switch01" address=192.0.2.10:2222 host_key_policy=insecure host-key=ssh-ed25519 kex=curve25519-sha256 ciphers=aes256-ctr macs=hmac-sha2-256`
	found := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "system SSH offer ") {
			found++
			if line != want {
				t.Fatalf("offer line\n%s\nwant\n%s", line, want)
			}
		}
	}
	if found != 1 {
		t.Fatalf("%d offer lines in %q", found, lines)
	}
}

// TestFailedQueryDebugLine: under --debug, each ssh -Q or ssh -G that
// fails as a device opens gets one line naming the query and why; the
// device still opens.
func TestFailedQueryDebugLine(t *testing.T) {
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`}})
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "ssh")
	script := `#!/bin/sh
case "$1 $2" in
  "-Q kex") printf 'curve25519-sha256\n' ;;
  "-Q cipher") printf 'aes256-ctr\n' ;;
  "-Q mac") echo 'ssh: unknown query' >&2; exit 255 ;;
  "-Q HostKeyAlgorithms") printf 'ssh-ed25519\n' ;;
  "-G -F") echo 'ssh: no such option' >&2; exit 255 ;;
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var lines []string
	f := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir(), Debug: func(line string) { lines = append(lines, line) }}
	opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if err != nil {
		t.Fatal(err)
	}
	opened.Close()
	want := []string{
		"system SSH query " + bin + " -Q mac failed: exit status 255: ssh: unknown query",
		"system SSH query " + bin + " -G -F none -- example.invalid failed: exit status 255: ssh: no such option",
	}
	var got []string
	for _, line := range lines {
		if strings.HasPrefix(line, "system SSH query ") {
			got = append(got, line)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("query lines\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestSiteProhibitionsNeverOffered: a name in ssh-algorithms.prohibit
// leaves the offer, the binary's own defaults included.
func TestSiteProhibitionsNeverOffered(t *testing.T) {
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.host-key-policy="insecure"`,
		`ssh-algorithms.prohibit=["curve25519-sha256", "umac-128-etm@openssh.com", "aes128-ctr"]`}})
	if err != nil {
		t.Fatal(err)
	}
	f := Factory{Binary: fakeQueryBinary(t, true), Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir()}
	opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
	if err != nil {
		t.Fatal(err)
	}
	offered := opened.(*Driver).f.offered
	opened.Close()
	if got := strings.Join(offered[sshalgorithms.Kex], ","); got != "sntrup761x25519-sha512@openssh.com,ecdh-sha2-nistp256,diffie-hellman-group14-sha1" {
		t.Fatalf("kex offered %s", got)
	}
	if got := strings.Join(offered[sshalgorithms.Ciphers], ","); got != "aes256-gcm@openssh.com,aes256-ctr" {
		t.Fatalf("ciphers offered %s", got)
	}
	if got := strings.Join(offered[sshalgorithms.MACs], ","); got != strings.Join(sshalgorithms.Ranked()[sshalgorithms.MACs], ",") {
		t.Fatalf("macs offered %s", got)
	}
}

// TestWeakOnlyFromTheList: an OpenSSH whose own defaults hold the weak
// names, as an older one's may, offers one in a run only where the
// device's list names it, at the list's place.
func TestWeakOnlyFromTheList(t *testing.T) {
	every := sshalgorithms.Lists{
		sshalgorithms.Kex:     {"curve25519-sha256", "diffie-hellman-group14-sha1"},
		sshalgorithms.HostKey: {"ssh-ed25519", "rsa-sha2-512", "ssh-rsa"},
		sshalgorithms.Ciphers: {"aes256-ctr", "aes256-cbc"},
		sshalgorithms.MACs:    {"hmac-sha2-256"},
	}
	bin := testopenssh.Write(t, t.TempDir(), testopenssh.Options{Methods: sshalgorithms.Methods{Implemented: every, Defaults: every}})
	strong := sshalgorithms.Lists{sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519"}, sshalgorithms.Ciphers: {"aes256-ctr"}, sshalgorithms.MACs: {"hmac-sha2-256"}}
	sshRSAFirst := strong.Clone()
	sshRSAFirst[sshalgorithms.HostKey] = []string{"ssh-rsa", "ssh-ed25519"}
	cfg := shownConfig(t)
	home := t.TempDir()
	for _, c := range []struct {
		name        string
		lists, want sshalgorithms.Lists
	}{
		{"a list naming none", strong, sshalgorithms.Lists{sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-ed25519", "rsa-sha2-512"},
			sshalgorithms.Ciphers: {"aes256-ctr"}, sshalgorithms.MACs: {"hmac-sha2-256"}}},
		{"a list naming ssh-rsa first", sshRSAFirst, sshalgorithms.Lists{sshalgorithms.Kex: {"curve25519-sha256"}, sshalgorithms.HostKey: {"ssh-rsa", "ssh-ed25519", "rsa-sha2-512"},
			sshalgorithms.Ciphers: {"aes256-ctr"}, sshalgorithms.MACs: {"hmac-sha2-256"}}},
		{"karvi's lists", sshalgorithms.Ranked(), every},
	} {
		f := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: t.TempDir(), Algorithms: c.lists}
		opened, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "operator", Metadata: map[string]string{"canonical_name": "switch01"}})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		offered := opened.(*Driver).f.offered
		opened.Close()
		if !reflect.DeepEqual(offered, c.want) {
			t.Errorf("%s: offered %v\nwant %v", c.name, offered, c.want)
		}
	}
}
