package systemssh

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/platform"
)

// storedTypesLab is this host's OpenSSH and a fake device that logs in by
// a key, each case with a trust store of its own.
type storedTypesLab struct {
	t       *testing.T
	ssh     string
	dir     string
	keyPath string
	key     []byte
	n       int
}

func newStoredTypesLab(t *testing.T) *storedTypesLab {
	t.Helper()
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	key, _ := sshkeytest.Ed25519(t, "")
	dir := testsocket.Dir(t)
	keyPath := filepath.Join(dir, "k")
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		t.Fatal(err)
	}
	return &storedTypesLab{t: t, ssh: ssh, dir: dir, keyPath: keyPath, key: key}
}

// device starts a fake that authorizes the lab's key.
func (l *storedTypesLab) device(opts fakedevice.Options) *fakedevice.Server {
	l.t.Helper()
	opts.AuthorizedKeys = sshkeytest.Authorized(l.t, l.key)
	srv, err := fakedevice.Start(opts)
	if err != nil {
		l.t.Fatal(err)
	}
	l.t.Cleanup(srv.Close)
	return srv
}

// store writes a trust store of its own holding content.
func (l *storedTypesLab) store(content string) string {
	l.t.Helper()
	l.n++
	file := filepath.Join(l.dir, fmt.Sprintf("kh%d", l.n))
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		l.t.Fatal(err)
	}
	return file
}

// open opens a driver for srv as the device "fake" under the policy and
// trust store, with sets added, and its notices kept in said.
func (l *storedTypesLab) open(srv *fakedevice.Server, persona, channel, policy, file string, said *[]platform.HostKeyNotice, sets ...string) (*Driver, error) {
	l.t.Helper()
	l.n++
	control := filepath.Join(l.dir, fmt.Sprintf("c%d", l.n))
	if err := os.Mkdir(control, 0o700); err != nil {
		l.t.Fatal(err)
	}
	home := l.t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: append([]string{
		"ssh.include-user-config=false", "audit.journald-required=false", "ssh.host-key-policy=" + policy, `ssh.known-hosts-file="` + file + `"`}, sets...)})
	if err != nil {
		l.t.Fatal(err)
	}
	def, _ := platform.Builtin(persona)
	factory := Factory{Binary: l.ssh, Config: cfg, Home: home, BaseDir: home, ScratchDir: l.dir, ControlRoot: control, AskpassPath: "/bin/true"}
	opened, err := factory.Open(context.Background(), platform.OpenRequest{
		Address: "127.0.0.1", Port: uint16(srv.Port()), Username: "netops", Keys: []string{l.keyPath},
		Definition: def, Channel: channel, Metadata: map[string]string{"canonical_name": "fake"},
		HostKeyNotice: func(n platform.HostKeyNotice) { *said = append(*said, n) },
	})
	if err != nil {
		return nil, err
	}
	d := opened.(*Driver)
	l.t.Cleanup(func() { d.Close() })
	return d, nil
}

// TestOpenSSHNewToSystem: native learned a device's ML-DSA key, which
// OpenSSH cannot read, so the device is new to system. accept-new lets
// OpenSSH learn the Ed25519 key it presents, keeps the ML-DSA line, and
// says so naming the unread key; the next open matches it and says
// nothing. secure refuses it as host_key_not_enrolled, the store
// unchanged. On the shell and the exec channel alike.
func TestOpenSSHNewToSystem(t *testing.T) {
	lab := newStoredTypesLab(t)
	for _, tc := range []struct {
		persona, channel string
		opts             fakedevice.Options
	}{
		{"cisco_ios", platform.ChannelShell, fakedevice.Options{StartPrivileged: true}},
		{"linux", platform.ChannelExec, fakedevice.Options{Persona: fakedevice.PersonaLinux}},
	} {
		t.Run(tc.channel, func(t *testing.T) {
			tc.opts.ExtraHostKeys = []string{"mldsa65"}
			srv := lab.device(tc.opts)
			keys := srv.HostKeys() // ssh-ed25519, ssh-mldsa-65
			identity := fmt.Sprintf("[fake]:%d", srv.Port())
			stored := identity + " " + keys[1] + " karvi-auto-enrolled\n"

			file := lab.store(stored)
			var said []platform.HostKeyNotice
			d, err := lab.open(srv, tc.persona, tc.channel, "accept-new", file, &said)
			if err != nil {
				t.Fatalf("accept-new open: %v", err)
			}
			if err := d.Prepare(context.Background()); err != nil {
				t.Fatalf("accept-new prepare: %v", err)
			}
			d.Close()
			after, _ := os.ReadFile(file)
			if !strings.HasPrefix(string(after), stored) || !strings.Contains(string(after), "\n"+identity+" "+keys[0]) {
				t.Fatalf("store after the open:\n%s", after)
			}
			if len(said) != 1 || said[0].Code != platform.HostKeyEnrolled || said[0].Label != "ED25519" || strings.Join(said[0].Unread, ",") != "SSH-MLDSA-65" {
				t.Fatalf("notices %+v", said)
			}
			d, err = lab.open(srv, tc.persona, tc.channel, "accept-new", file, &said)
			if err != nil {
				t.Fatalf("second open: %v", err)
			}
			if err := d.Prepare(context.Background()); err != nil {
				t.Fatalf("second prepare: %v", err)
			}
			d.Close()
			if len(said) != 1 {
				t.Fatalf("the learned key said again: %+v", said)
			}

			file = lab.store(stored)
			said = nil
			d, err = lab.open(srv, tc.persona, tc.channel, "secure", file, &said)
			if err == nil {
				err = d.Prepare(context.Background())
			}
			if errorcodes.Of(err) != "host_key_not_enrolled" {
				t.Fatalf("secure: %v", err)
			}
			if after, _ := os.ReadFile(file); string(after) != stored || len(said) != 0 {
				t.Fatalf("secure: store %q notices %+v", after, said)
			}
		})
	}
}

// TestOpenSSHStoredTypeProhibited: a store whose keys are all of types
// every algorithm of which is prohibited fails before OpenSSH starts with
// host_key_type_prohibited, naming the type and the remedy: by
// ssh-algorithms.prohibit (RSA), or by karvi itself (a security key, which
// OpenSSH reads, and DSA, which it does not). The store is unchanged.
func TestOpenSSHStoredTypeProhibited(t *testing.T) {
	lab := newStoredTypesLab(t)
	srv := lab.device(fakedevice.Options{StartPrivileged: true, ExtraHostKeys: []string{"rsa"}})
	identity := fmt.Sprintf("[fake]:%d ", srv.Port())
	for _, c := range []struct {
		name, content, keyType string
		sets                   []string
	}{
		{"RSA, by the site", identity + srv.HostKeys()[1] + "\n", "ssh-rsa", []string{`ssh-algorithms.prohibit=["ssh-rsa","rsa-sha2-256","rsa-sha2-512"]`}},
		{"a security key", identity + "sk-ssh-ed25519@openssh.com AAAAGnNrLXNzaC1lZDI1NTE5QG9wZW5zc2guY29tAAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gAAAABHNzaDo=\n", "sk-ssh-ed25519@openssh.com", nil},
		{"DSA", identity + "ssh-dss AAAAB3NzaC1kc3MAAAABAQ==\n", "ssh-dss", nil},
	} {
		for _, policy := range []string{"accept-new", "secure"} {
			file := lab.store(c.content)
			var said []platform.HostKeyNotice
			_, err := lab.open(srv, "cisco_ios", platform.ChannelShell, policy, file, &said, c.sets...)
			if errorcodes.Of(err) != "host_key_type_prohibited" || !strings.Contains(err.Error(), "stored key type "+c.keyType+" prohibited; use karvi ssh check --replace") {
				t.Fatalf("%s, %s: %v", c.name, policy, err)
			}
			if after, _ := os.ReadFile(file); string(after) != c.content {
				t.Fatalf("%s, %s: store changed: %q", c.name, policy, after)
			}
		}
	}
	if srv.Connections() != 0 {
		t.Fatalf("connections=%d, want none", srv.Connections())
	}
}

// TestOpenSSHNoAlgorithmForTheStoredType: an RSA key stored, its SHA-2
// methods prohibited, and a list without ssh-rsa: system has no host-key
// algorithm to offer for the stored type. It fails before OpenSSH starts
// with ssh_algorithms_unavailable, never host_key_changed: no key was
// seen. The store is unchanged.
func TestOpenSSHNoAlgorithmForTheStoredType(t *testing.T) {
	lab := newStoredTypesLab(t)
	srv := lab.device(fakedevice.Options{StartPrivileged: true, ExtraHostKeys: []string{"rsa"}})
	content := fmt.Sprintf("[fake]:%d %s\n", srv.Port(), srv.HostKeys()[1])
	for _, policy := range []string{"accept-new", "secure"} {
		file := lab.store(content)
		var said []platform.HostKeyNotice
		_, err := lab.open(srv, "cisco_ios", platform.ChannelShell, policy, file, &said, `ssh-algorithms.host-key=["ssh-ed25519"]`, `ssh-algorithms.prohibit=["rsa-sha2-256","rsa-sha2-512"]`)
		if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.Contains(err.Error(), "no host-key algorithm to offer for stored key type ssh-rsa; use karvi ssh check --enroll") {
			t.Fatalf("%s: %v", policy, err)
		}
		if after, _ := os.ReadFile(file); string(after) != content {
			t.Fatalf("%s: store changed: %q", policy, after)
		}
	}
	if srv.Connections() != 0 {
		t.Fatalf("connections=%d, want none", srv.Connections())
	}
}

// TestOpenSSHNoHostKeyMethodInCommon: a device new to system that offers
// only a host-key method OpenSSH lacks is a failed negotiation, not a
// changed key.
func TestOpenSSHNoHostKeyMethodInCommon(t *testing.T) {
	lab := newStoredTypesLab(t)
	srv := lab.device(fakedevice.Options{StartPrivileged: true, ExtraHostKeys: []string{"mldsa65"}, HostKeyAlgorithms: []string{"ssh-mldsa-65"}})
	file := lab.store(fmt.Sprintf("[fake]:%d %s\n", srv.Port(), srv.HostKeys()[0]))
	var said []platform.HostKeyNotice
	d, err := lab.open(srv, "cisco_ios", platform.ChannelShell, "accept-new", file, &said)
	if err == nil {
		err = d.Prepare(context.Background())
	}
	if errorcodes.Of(err) != "ssh_algorithm_negotiation_failed" || !strings.Contains(err.Error(), "no host key algorithm in common") {
		t.Fatalf("%v", err)
	}
}

// TestOpenSSHEnrolledTypeLeftOutOfTheList: an RSA key enrolled, a device
// that signs only with ssh-rsa, a list without ssh-rsa: the negotiation
// failed, naming both offers; the key may not have changed. With ssh-rsa
// in the list the key matches. An Ed25519 key enrolled: the device offers
// no algorithm of the enrolled type, so the key changed.
func TestOpenSSHEnrolledTypeLeftOutOfTheList(t *testing.T) {
	lab := newStoredTypesLab(t)
	legacy := lab.device(fakedevice.Options{StartPrivileged: true, RSASHA1Only: true})
	identity := fmt.Sprintf("[fake]:%d ", legacy.Port())
	rsa := identity + legacy.HostKeys()[0] + "\n"
	ed25519 := identity + lab.device(fakedevice.Options{}).HostKeys()[0] + "\n"
	for _, policy := range []string{"accept-new", "secure"} {
		for _, c := range []struct {
			name, store, hostKeys, code, detail string
		}{
			{"RSA enrolled, no ssh-rsa in the list", rsa, `["rsa-sha2-512","rsa-sha2-256"]`, "ssh_algorithm_negotiation_failed", "no host key algorithm in common: karvi offered rsa-sha2-512,rsa-sha2-256; the device offered ssh-rsa"},
			{"RSA enrolled, ssh-rsa in the list", rsa, `["rsa-sha2-512","rsa-sha2-256","ssh-rsa"]`, "", ""},
			{"Ed25519 enrolled", ed25519, "", "host_key_changed", "the device offers no key of the enrolled types (offered: ssh-rsa)"},
		} {
			var sets []string
			if c.hostKeys != "" {
				sets = []string{"ssh-algorithms.host-key=" + c.hostKeys}
			}
			var said []platform.HostKeyNotice
			d, err := lab.open(legacy, "cisco_ios", platform.ChannelShell, policy, lab.store(c.store), &said, sets...)
			if err == nil {
				err = d.Prepare(context.Background())
			}
			if errorcodes.Of(err) != c.code || (err != nil && !strings.Contains(err.Error(), c.detail)) {
				t.Errorf("%s, %s: %v", policy, c.name, err)
			}
		}
	}
}

// TestFirstContactNewToSystem: a login's first-contact check runs for a
// device whose stored keys OpenSSH cannot read, and says the key OpenSSH
// stored meanwhile, naming the unread one; a store holding a key OpenSSH
// reads gives no check.
func TestFirstContactNewToSystem(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "known_hosts")
	mldsa := "[r1]:2222 ssh-mldsa-65 AAAADHNzaC1tbGRzYS02NQAAAAQBAgME\n"
	ed25519 := "[r1]:2222 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n"
	openssh := func(algorithm string) bool { return algorithm == "ssh-ed25519" || algorithm == "rsa-sha2-512" }
	var said []platform.HostKeyNotice
	driver := &Driver{f: Factory{hostKey: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: file, Implements: openssh}, hostKeyIdentity: "[r1]:2222"},
		req: platform.OpenRequest{HostKeyNotice: func(n platform.HostKeyNotice) { said = append(said, n) }}}
	if err := os.WriteFile(file, []byte(mldsa), 0o600); err != nil {
		t.Fatal(err)
	}
	check := driver.firstContact()
	if check == nil {
		t.Fatal("no check with only an unread key stored")
	}
	if err := os.WriteFile(file, []byte(mldsa+ed25519), 0o600); err != nil {
		t.Fatal(err)
	}
	check()
	if len(said) != 1 || said[0].Code != platform.HostKeyEnrolled || said[0].Label != "ED25519" || strings.Join(said[0].Unread, ",") != "SSH-MLDSA-65" {
		t.Fatalf("said %+v", said)
	}
	if driver.firstContact() != nil {
		t.Fatal("a check with a key OpenSSH reads stored")
	}
}

// TestNoKeyLearnedAfterLogin: the generated configuration turns off
// OpenSSH's UpdateHostKeys, which learns the keys a device adds after
// login, though the included ~/.ssh/config turns it on.
func TestNoKeyLearnedAfterLogin(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".ssh", "config"), []byte("UpdateHostKeys yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := loadPolicyConfig(t, home, "ssh.include-user-config=true", "ssh.host-key-policy=insecure")
	f := Factory{Config: cfg, Home: home, BaseDir: home}
	m, _ := methods(cfg, ssh, nil)
	if f.offered, err = f.offeredAlgorithms(m); err != nil {
		t.Fatal(err)
	}
	text, err := f.renderConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Include ") {
		t.Fatalf("no Include:\n%s", text)
	}
	file := filepath.Join(t.TempDir(), "ssh.conf")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(ssh, "-G", "-F", file, "example.invalid").CombinedOutput()
	if err != nil {
		t.Fatalf("ssh -G: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "\nupdatehostkeys false\n") {
		t.Fatalf("ssh -G:\n%s", out)
	}
}
