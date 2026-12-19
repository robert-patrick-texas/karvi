package systemssh

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/platform"
)

func loadPolicyConfig(t *testing.T, home string, sets ...string) configload.Snapshot {
	t.Helper()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestAutoPolicyUsesKarviTrustStore(t *testing.T) {
	home := t.TempDir()
	// The store follows the private root, here the site's users directory.
	base := filepath.Join(t.TempDir(), "users", "op")
	if err := os.MkdirAll(base, 0o750); err != nil {
		t.Fatal(err)
	}
	cfg := loadPolicyConfig(t, home)
	text, err := (Factory{Config: cfg, Home: home, BaseDir: base}).renderConfig()
	if err != nil {
		t.Fatal(err)
	}
	expected := filepath.Join(base, "known_hosts")
	for _, want := range []string{
		"StrictHostKeyChecking accept-new",
		"UserKnownHostsFile \"" + expected + "\"",
		"GlobalKnownHostsFile \"/dev/null\"",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q:\n%s", want, text)
		}
	}
}

func TestSecurePolicyRequiresAndUsesEnrolledStore(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "share", "karvi")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	known := filepath.Join(dir, "known_hosts")
	if err := os.WriteFile(known, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := loadPolicyConfig(t, home, "ssh.host-key-policy=secure")
	text, err := (Factory{Config: cfg, Home: home, BaseDir: dir}).renderConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "StrictHostKeyChecking yes") || !strings.Contains(text, known) {
		t.Fatalf("secure config:\n%s", text)
	}
}

func TestInsecurePolicyUsesNoTrustFileForConnection(t *testing.T) {
	home := t.TempDir()
	cfg := loadPolicyConfig(t, home, "ssh.host-key-policy=insecure")
	text, err := (Factory{Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi")}).renderConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "StrictHostKeyChecking no") {
		t.Fatalf("insecure config:\n%s", text)
	}
	if strings.Count(text, "KnownHostsFile \"/dev/null\"") != 2 {
		t.Fatalf("insecure config should isolate user and global stores:\n%s", text)
	}
}

// openSSHRevokedKey is OpenSSH 10.2's standard error, verbatim, refusing a
// key its UserKnownHostsFile marks @revoked under StrictHostKeyChecking yes
// and accept-new alike (HostKeyAlias router1).
const openSSHRevokedKey = "@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@\r\n" +
	"@       WARNING: REVOKED HOST KEY DETECTED!               @\r\n" +
	"@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@\r\n" +
	"The ED25519 host key for router1 is marked as revoked.\r\n" +
	"This could mean that a stolen key is being used to\r\n" +
	"impersonate this host.\r\n" +
	"ED25519 host key for router1 was revoked and you have requested strict checking.\r\n" +
	"Host key verification failed.\r\n"

func TestHostKeyFailureClassification(t *testing.T) {
	tests := []struct {
		name   string
		stderr string
		code   string
	}{
		{name: "changed", stderr: openSSHChangedKey, code: "host_key_changed"},
		{name: "secure unknown", stderr: "No ED25519 host key is known for switch.example and you have requested strict checking.\r\nHost key verification failed.\r\n", code: "host_key_not_enrolled"},
		{name: "revoked", stderr: openSSHRevokedKey, code: "host_key_revoked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, category, external, retryable := classify(tt.stderr, os.ErrPermission)
			if code != tt.code || category != "connection" || !external || retryable {
				t.Fatalf("classify() = %q %q %v %v", code, category, external, retryable)
			}
		})
	}
}

// TestInsecureRefusesARevokedScannedKey: under insecure, a key the
// ssh-keyscan beside the connection reads that the store marks @revoked for
// the device is host_key_revoked before OpenSSH starts, with or without a
// notice callback, and no notice is said.
func TestInsecureRefusesARevokedScannedKey(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(t.TempDir(), "karvi")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	blob := "AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g"
	if err := os.WriteFile(filepath.Join(base, "known_hosts"), []byte("@revoked * ssh-ed25519 "+blob+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scanners := t.TempDir()
	if err := os.WriteFile(filepath.Join(scanners, "ssh-keyscan"), []byte("#!/bin/sh\nprintf '%s\\n' \"192.0.2.10 ssh-ed25519 "+blob+"\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", scanners+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := loadPolicyConfig(t, home, "ssh.include-user-config=false", "ssh.host-key-policy=insecure")
	var said []platform.HostKeyNotice
	for _, notice := range []func(platform.HostKeyNotice){nil, func(n platform.HostKeyNotice) { said = append(said, n) }} {
		f := Factory{Binary: fakeQueryBinary(t, true), Config: cfg, Home: home, BaseDir: base, ScratchDir: t.TempDir()}
		driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "jsmith", Metadata: map[string]string{"canonical_name": "router1"}, HostKeyNotice: notice})
		if driver != nil {
			driver.Close()
		}
		if errorcodes.Of(err) != "host_key_revoked" || !strings.Contains(err.Error(), "host=router1") {
			t.Fatalf("notice %t: %v", notice != nil, err)
		}
	}
	if len(said) != 0 {
		t.Fatalf("said %+v", said)
	}
}

// TestRefusedListContactsNoDevice: under insecure, for a device with a stored
// key, a list with nothing to offer is refused before the ssh-keyscan that
// compares the key runs; a list with something to offer still runs it.
func TestRefusedListContactsNoDevice(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(t.TempDir(), "karvi")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	blob := "AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g"
	if err := os.WriteFile(filepath.Join(base, "known_hosts"), []byte("router1 ssh-ed25519 "+blob+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scanners := t.TempDir()
	scanner := filepath.Join(scanners, "ssh-keyscan")
	if err := os.WriteFile(scanner, []byte("#!/bin/sh\necho \"$*\" >>\"$0.log\"\nprintf '%s\\n' \"192.0.2.10 ssh-ed25519 "+blob+"\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", scanners+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := loadPolicyConfig(t, home, "ssh.include-user-config=false", "ssh.host-key-policy=insecure")
	lists := sshalgorithms.Apply(cfg.SSHAlgorithms(), map[string]any{"kex": []any{"mlkem768x25519-sha256"}})
	scans := 0
	for _, c := range []struct {
		name     string
		defaults bool // the binary's own defaults, which fill the list
		code     string
	}{
		{name: "nothing to offer", code: "ssh_algorithms_unavailable"},
		{name: "something to offer", defaults: true},
	} {
		f := Factory{Binary: fakeQueryBinary(t, c.defaults), Config: cfg, Home: home, BaseDir: base, ScratchDir: t.TempDir(), Algorithms: lists}
		driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "jsmith", Metadata: map[string]string{"canonical_name": "router1"}})
		if driver != nil {
			driver.Close()
		}
		if c.code == "" {
			scans++
		}
		log, _ := os.ReadFile(scanner + ".log")
		if errorcodes.Of(err) != c.code || strings.Count(string(log), "\n") != scans {
			t.Errorf("%s: %v; ssh-keyscan ran %d times, want %d", c.name, err, strings.Count(string(log), "\n"), scans)
		}
	}
}

func TestHostKeyAlgorithmsStrongestFirstFilteredByAlias(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "share", "karvi")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	known := filepath.Join(dir, "known_hosts")
	entry := "switch1 ecdsa-sha2-nistp256 AAAAE2VjZHNhLXNoYTItbmlzdHAyNTYAAAAIbmlzdHAyNTYAAABBBKdLeu+Gh6muvMCpEbo6wtbvWFqSXH4l4+pwLHHg5ZJF8QNOlquvLFKchmZSk2S3ZzpY1cKpkHQyBJTcBkTKaQE=\n"
	if err := os.WriteFile(known, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}
	whole := "  HostKeyAlgorithms " + strings.Join(sshalgorithms.Ranked()[sshalgorithms.HostKey], ",") + "\n"
	for _, c := range []struct {
		name, policy string
		identity     string
		want         string
	}{
		{name: "unknown alias", policy: "accept-new", identity: "switch2", want: whole},
		{name: "enrolled alias", policy: "accept-new", identity: "switch1", want: "  HostKeyAlgorithms ecdsa-sha2-nistp256\n"},
		{name: "secure enrolled alias", policy: "secure", identity: "switch1", want: "  HostKeyAlgorithms ecdsa-sha2-nistp256\n"},
		{name: "insecure", policy: "insecure", identity: "switch1", want: whole},
	} {
		cfg := loadPolicyConfig(t, home, "ssh.host-key-policy="+c.policy)
		text, err := (Factory{Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), hostKeyIdentity: c.identity}).renderConfig()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text, "Host *\n  StrictHostKeyChecking") || !strings.Contains(text, c.want) {
			t.Fatalf("%s: want %q in:\n%s", c.name, c.want, text)
		}
	}
}

func TestNegotiationDiagnostics(t *testing.T) {
	stderr := "Warning: Permanently added 'switch1' (ED25519) to the list of known hosts.\r\nUnable to negotiate with 192.0.2.10 port 22: no matching host key type found. Their offer: ssh-ed25519,ecdsa-sha2-nistp256\r\n"
	offered, ok := hostKeyTypesOffered(stderr)
	if !ok || strings.Join(offered, "|") != "ssh-ed25519|ecdsa-sha2-nistp256" {
		t.Fatalf("offered %q %t", offered, ok)
	}
	if _, ok := hostKeyTypesOffered("Permission denied (password)."); ok {
		t.Fatal("matched an unrelated diagnostic")
	}
	// The first-contact line never reaches the diagnostics (authFilter,
	// masterLines); the closing line does and is not the failure.
	got := safeDiagnostic("netops@192.0.2.10: Permission denied (password).\r\nConnection to 192.0.2.10 closed.\r\n", nil)
	if got != "netops@192.0.2.10: Permission denied (password)." {
		t.Fatalf("diagnostic %q", got)
	}
}

// TestEnrollmentSaidOnlyUnderAcceptNew: OpenSSH's "Permanently added" line
// reaches the request's HostKeyEnrolled under accept-new alone; under
// insecure the store is /dev/null and OpenSSH says the line of a key it did
// not keep, and secure stores nothing.
func TestEnrollmentSaidOnlyUnderAcceptNew(t *testing.T) {
	for mode, want := range map[hostkey.Mode]bool{hostkey.AcceptNew: true, hostkey.Insecure: false, hostkey.Secure: false} {
		d := &Driver{f: Factory{hostKey: hostkey.Policy{Mode: mode}}, req: platform.OpenRequest{HostKeyNotice: func(platform.HostKeyNotice) {}}}
		if got := d.hostKeyEnrolled() != nil; got != want {
			t.Errorf("%s: a callback %t, want %t", mode, got, want)
		}
	}
}

// TestFirstContact: a login's check under accept-new. A store holding the
// device's key, or unreadable, gives no check; an empty one is read once
// more, and the key stored meanwhile is said once with its type's label,
// however often the check is called; a store still without it says nothing.
func TestFirstContact(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "known_hosts")
	entry := "[r1]:2222 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n"
	driver := func(said *[]string) *Driver {
		return &Driver{f: Factory{hostKey: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: file}, hostKeyIdentity: "[r1]:2222"},
			req: platform.OpenRequest{HostKeyNotice: func(n platform.HostKeyNotice) { *said = append(*said, n.Code+" "+n.Label) }}}
	}
	var said []string
	check := driver(&said).firstContact()
	if check == nil {
		t.Fatal("no check with the store absent")
	}
	check()
	if len(said) != 0 {
		t.Fatalf("said %q with no key stored", said)
	}
	check = driver(&said).firstContact()
	if err := os.WriteFile(file, []byte(entry), 0600); err != nil {
		t.Fatal(err)
	}
	check()
	check()
	if len(said) != 1 || said[0] != platform.HostKeyEnrolled+" ED25519" {
		t.Fatalf("said %q", said)
	}
	if driver(&said).firstContact() != nil {
		t.Fatal("a check with the key already stored")
	}
	if err := os.WriteFile(file, []byte("[r1]:2222 ssh-ed25519 !!!\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if driver(&said).firstContact() != nil {
		t.Fatal("a check with the store unreadable")
	}
}

// TestAcceptNewRefusesAMisreadName: under accept-new OpenSSH writes the
// store line itself, under HostKeyAlias. A device name a known_hosts host
// field would misread (router1,* names every host; rtr1], [rtr1 and [rtr1]
// keep their brackets) is refused with host_key_identity_invalid before any
// OpenSSH runs. Under secure OpenSSH writes nothing, and the name goes on.
// A name OpenSSH would read as another in HostKeyAlias (white space, a
// quote, a backslash) is refused the same way under every policy.
func TestAcceptNewRefusesAMisreadName(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(t.TempDir(), "karvi")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "known_hosts"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// open opens a session for name under policy with a fake OpenSSH of
	// its own (karvi keeps each binary's answers), which marks that it ran.
	marker := filepath.Join(t.TempDir(), "ran")
	ran := func() bool {
		_, err := os.Stat(marker)
		os.Remove(marker)
		return err == nil
	}
	open := func(policy, name string) error {
		bin := filepath.Join(t.TempDir(), "ssh")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n: >"+marker+"\nexit 0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		cfg := loadPolicyConfig(t, home, "ssh.include-user-config=false", "ssh.host-key-policy="+policy)
		f := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: base, ScratchDir: t.TempDir()}
		driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "jsmith", Metadata: map[string]string{"canonical_name": name}})
		if driver != nil {
			driver.Close()
		}
		return err
	}
	var coded *hostkey.Error
	refused := func(policy, name string) {
		t.Helper()
		err := open(policy, name)
		if started := ran(); !errors.As(err, &coded) || coded.Code != "host_key_identity_invalid" || started {
			t.Errorf("%s %q: %v", policy, name, err)
		}
	}
	for _, name := range []string{"router1,*", "rtr1]", "[rtr1", "[rtr1]"} {
		refused("accept-new", name)
	}
	for _, policy := range []string{"secure", "accept-new", "insecure"} {
		for _, name := range []string{" rtr1", "rtr1 ", "\trtr1", `"rtr1"`, "'rtr1'", `rtr\1`} {
			refused(policy, name)
		}
	}
	if err := open("accept-new", "router1"); errors.As(err, &coded) && coded.Code == "host_key_identity_invalid" || !ran() {
		t.Fatalf("accept-new router1: %v", err)
	}
	if err := open("secure", "router1,*"); errors.As(err, &coded) && coded.Code == "host_key_identity_invalid" || !ran() {
		t.Fatalf("secure router1,*: %v", err)
	}
}
