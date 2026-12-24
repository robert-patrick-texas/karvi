package sshcheck

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
)

// standIn is the stand-in OpenSSH (testopenssh) of short lists.
func standIn(t *testing.T) string {
	t.Helper()
	return testopenssh.Write(t, t.TempDir(), testopenssh.Options{Methods: sshalgorithms.Methods{
		Implemented: lists(list("curve25519-sha256 sntrup761x25519-sha512"), list("ssh-ed25519 rsa-sha2-512 rsa-sha2-256 ssh-rsa"), list("aes256-gcm@openssh.com aes256-ctr"), list("hmac-sha2-512 hmac-sha1")),
		Defaults:    lists(list("sntrup761x25519-sha512 curve25519-sha256"), list("ssh-ed25519 rsa-sha2-512"), list("aes256-gcm@openssh.com"), list("hmac-sha2-512")),
	}})
}

// config is a configuration of sets alone, with the operator's keys under
// the test's home: one read, one under a passphrase, one absent.
func config(t *testing.T, system string, sets ...string) (configload.Snapshot, credentials.Operator) {
	t.Helper()
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	ed, _ := sshkeytest.Ed25519(t, "")
	for name, data := range map[string][]byte{"id_ed25519": ed, "id_locked": sshkeytest.Locked(t)} {
		if err := os.WriteFile(filepath.Join(home, ".ssh", name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sets = append([]string{
		fmt.Sprintf("ssh.transports.system=%q", system),
		`ssh.identities=["~/.ssh/id_absent", "~/.ssh/id_ed25519", "~/.ssh/id_locked"]`,
	}, sets...)
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	return cfg, credentials.Operator{Username: "jsmith", UID: os.Getuid(), Home: home}
}

// calls records what each probe was asked, and answers as told.
type calls struct {
	offer    Offer
	offerErr error
	keys     []hostkey.Presented
	unread   []native.Unread
	login    systemssh.Login
	loginErr error
	answers  []native.KeyAnswer

	asked []string
	args  map[string][]any
}

func (c *calls) probes() Probes {
	c.args = map[string][]any{}
	note := func(name string, args ...any) { c.asked, c.args[name] = append(c.asked, name), args }
	return Probes{
		ReadOffer: func(ctx context.Context, address string, port int, timeout time.Duration) (Offer, error) {
			note("offer", address, port, timeout)
			return c.offer, c.offerErr
		},
		ScanHostKeys: func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread) {
			note("scan", address, port, deviceHostKey, prohibit, timeout)
			return c.keys, c.unread
		},
		LoginOffer: func(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error) {
			note("login", binary, address, port, user, prohibit, timeout)
			return c.login, c.loginErr
		},
		KeysTaken: func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer {
			note("keys", address, port, user, paths, prohibit, timeout)
			return c.answers
		},
	}
}

var router1 = Target{Name: "router1", Address: "192.0.2.10", Port: 2222, User: "jsmith", Lists: sshalgorithms.Ranked()}

func deviceOffer() Offer {
	return Offer{Version: "OpenSSH_10.2p1", Lists: lists(list("curve25519-sha256"), list("ssh-ed25519 rsa-sha2-512"), list("aes256-gcm@openssh.com"), list("hmac-sha2-512"))}
}

// TestGatherAsksOpenSSHOnce: a check asks the OpenSSH on this host once for
// its offer and the device's stored keys together, though each question
// fails. LoginOffer is a stand-in here.
func TestGatherAsksOpenSSHOnce(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >>\"$0.log\"\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, op := config(t, bin)
	key := sshkeytest.HostKey(t, "ed25519")
	c := &calls{offer: deviceOffer(), keys: []hostkey.Presented{{Type: key.Type(), Wire: key.Marshal()}}}
	policy := hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: knownHosts(t, entry("[router1]:2222", key))}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: policy, Timeout: 7 * time.Second, Probes: c.probes()})
	if len(r.HostKeys) != 1 || r.HostKeys[0].State != hostkey.KeyOK || r.StoreFailed != "" {
		t.Fatalf("host keys %+v %q", r.HostKeys, r.StoreFailed)
	}
	log, err := os.ReadFile(bin + ".log")
	if err != nil {
		t.Fatal(err)
	}
	if asked := strings.Count(string(log), "\n"); asked != 5 || strings.Count(string(log), "-Q mac\n") != 1 {
		t.Errorf("asked %d times, want each of 5 questions once:\n%s", asked, log)
	}
}

// TestGatherAsksEachProbe: the offer is read first, at the device's
// address and port; the host-key scan is given the device's host-key list
// and the site's prohibited names; the keys it read are compared with the
// store under the device's name and port; OpenSSH's login probe runs the
// configured OpenSSH as the device's user; with --keys the keys planning
// reads are asked about, in ssh.identities' order, the one planning skips
// not asked; each in the configured connect timeout. Each transport's
// offer is a session's for the device's lists, under the policy given
// (insecure narrows nothing).
func TestGatherAsksEachProbe(t *testing.T) {
	bin := standIn(t)
	cfg, op := config(t, bin, `ssh-algorithms.prohibit=["hmac-sha1"]`)
	key := sshkeytest.HostKey(t, "ed25519")
	c := &calls{offer: deviceOffer(), keys: []hostkey.Presented{{Type: key.Type(), Wire: key.Marshal()}}, unread: []native.Unread{{Type: "ssh-rsa", Why: "handshake failed"}},
		login:   systemssh.Login{Methods: list("publickey password"), SigAlgs: list("ssh-ed25519")},
		answers: []native.KeyAnswer{{Path: filepath.Join(op.Home, ".ssh", "id_ed25519"), Answer: "takes", Algorithm: "ssh-ed25519"}}}
	policy := hostkey.Policy{Mode: hostkey.Insecure, KnownHostsFile: knownHosts(t, entry("[router1]:2222", key))}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: policy, Keys: true, Timeout: 7 * time.Second, Probes: c.probes()})

	if want := []string{"offer", "scan", "login", "keys"}; !slices.Equal(c.asked, want) {
		t.Fatalf("asked %q, want %q", c.asked, want)
	}
	prohibit := []string{"hmac-sha1"}
	keyPath := filepath.Join(op.Home, ".ssh", "id_ed25519")
	for name, want := range map[string][]any{
		"offer": {"192.0.2.10", 2222, 7 * time.Second},
		"scan":  {"192.0.2.10", 2222, list("ssh-ed25519 rsa-sha2-512"), prohibit, 7 * time.Second},
		"login": {bin, "192.0.2.10", 2222, "jsmith", prohibit, 7 * time.Second},
		"keys":  {"192.0.2.10", 2222, "jsmith", []string{keyPath}, prohibit, 7 * time.Second},
	} {
		if !reflect.DeepEqual(c.args[name], want) {
			t.Errorf("%s: %#v, want %#v", name, c.args[name], want)
		}
	}
	if r.Device != "[router1]:2222" || r.Address != "192.0.2.10:2222" || r.User != "jsmith" || !reflect.DeepEqual(r.Offer, deviceOffer()) {
		t.Fatalf("%+v", r)
	}
	nativeOffer, err := native.Offered(router1.Lists, prohibit)
	if err != nil {
		t.Fatal(err)
	}
	_, systemOffer, _, err := systemssh.Offered(cfg, bin, router1.Lists)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Transports) != 2 || r.Transports[0].Name != "native" || r.Transports[1].Name != "system" ||
		!reflect.DeepEqual(r.Transports[0].Offered, nativeOffer) || !reflect.DeepEqual(r.Transports[1].Offered, systemOffer) {
		t.Fatalf("transports %+v", r.Transports)
	}
	if want := []hostkey.KeyRow{{Type: "ssh-ed25519", Fingerprint: ssh.FingerprintSHA256(key), State: hostkey.KeyOK}}; !reflect.DeepEqual(r.HostKeys, want) || !reflect.DeepEqual(r.Unread, c.unread) || r.StoreFailed != "" {
		t.Fatalf("host keys %+v %+v %q", r.HostKeys, r.Unread, r.StoreFailed)
	}
	if !reflect.DeepEqual(r.Login, Login{Methods: c.login.Methods, SigAlgs: c.login.SigAlgs}) {
		t.Fatalf("login %+v", r.Login)
	}
	want := []Key{{Shown: "~/.ssh/id_ed25519", Answer: "takes", Algorithm: "ssh-ed25519"}, {Shown: "~/.ssh/id_locked", Answer: "skipped", Why: "protected by a passphrase"}}
	if !r.KeysAsked || !reflect.DeepEqual(r.Keys, want) {
		t.Fatalf("keys %+v", r.Keys)
	}
	if r.Exit() != 0 {
		t.Fatalf("exit %d:\n%s", r.Exit(), text(r))
	}
}

// TestGatherNoKeysWithoutTheOption: without --keys no key is asked about.
func TestGatherNoKeysWithoutTheOption(t *testing.T) {
	cfg, op := config(t, standIn(t))
	c := &calls{offer: deviceOffer()}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Probes: c.probes()})
	if slices.Contains(c.asked, "keys") || r.KeysAsked || r.Keys != nil {
		t.Fatalf("asked %q, %+v", c.asked, r)
	}
}

// TestGatherUserUnknown: a user a run's lookup did not find is the
// report's, with its code. The login probe asks as Target.User (the
// operator's name), and --keys asks nothing: each key is skipped, the user
// unknown, and one planning skips keeps planning's reason.
func TestGatherUserUnknown(t *testing.T) {
	cfg, op := config(t, standIn(t))
	c := &calls{offer: deviceOffer(), login: systemssh.Login{Methods: list("password publickey")}}
	target := router1
	target.UserUnknown = "credential_username_missing"
	r := Gather(context.Background(), target, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Keys: true, Probes: c.probes()})
	if want := []string{"offer", "scan", "login"}; !slices.Equal(c.asked, want) || c.args["login"][3] != "jsmith" {
		t.Fatalf("asked %q, login %v", c.asked, c.args["login"])
	}
	want := []Key{{Shown: "~/.ssh/id_ed25519", Answer: "skipped", Why: "user unknown"}, {Shown: "~/.ssh/id_locked", Answer: "skipped", Why: "protected by a passphrase"}}
	if r.User != "jsmith" || r.UserUnknown != "credential_username_missing" || !r.KeysAsked || !reflect.DeepEqual(r.Keys, want) {
		t.Fatalf("%+v", r)
	}
}

// TestGatherFailed: an offer that cannot be read ends the check there,
// the reason in ReadOffer's own few words; nothing else reaches the device
// or the store (a store that is a folder would fail).
func TestGatherFailed(t *testing.T) {
	cfg, op := config(t, standIn(t))
	c := &calls{offerErr: errors.New("connect: connection refused")}
	policy := hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: t.TempDir()}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: policy, Keys: true, Probes: c.probes()})
	if !slices.Equal(c.asked, []string{"offer"}) || r.Failed != "connect: connection refused" || r.StoreFailed != "" || r.Transports != nil || r.Exit() != 110 {
		t.Fatalf("asked %q, %+v", c.asked, r)
	}
}

// TestGatherWithoutOpenSSH: an OpenSSH that cannot be found leaves
// system's rows saying so and the login part saying why, and runs no
// login probe; native's rows are whole, and the exit is 0.
func TestGatherWithoutOpenSSH(t *testing.T) {
	cfg, op := config(t, filepath.Join(t.TempDir(), "ssh"))
	c := &calls{offer: deviceOffer(), login: systemssh.Login{Methods: list("x")}}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Probes: c.probes()})
	if slices.Contains(c.asked, "login") {
		t.Fatalf("asked %q", c.asked)
	}
	if r.Transports[1].Problem != "not found" || r.Login.Problem != "OpenSSH not found" || r.Transports[0].Problem != "" || !r.Matches(r.Transports[0]) || r.Exit() != 0 {
		t.Fatalf("%+v\n%s", r, text(r))
	}
}

// TestGatherLoginFailed: a login probe that fails keeps OpenSSH's
// diagnosis, its words after the host and port: what failed and the
// device's offer. A failure in another form keeps its whole text. The
// methods row says why, wrapped at 80 columns; the keys row was not read;
// the exit stays 0.
func TestGatherLoginFailed(t *testing.T) {
	cfg, op := config(t, standIn(t))
	for err, want := range map[error]string{
		errors.New("Unable to negotiate with 192.0.2.10 port 2222: no matching cipher found. Their offer: 3des-cbc"): "no matching cipher found. Their offer: 3des-cbc",
		errors.New("ssh: connect to host 192.0.2.10 port 2222: Connection refused"):                                  "Connection refused",
		fmt.Errorf("timed out after 10s: %w", context.DeadlineExceeded):                                              "timed out after 10s: context deadline exceeded",
		errors.New("kex_exchange_identification: read: Connection reset by peer"):                                    "kex_exchange_identification: read: Connection reset by peer",
	} {
		c := &calls{offer: deviceOffer(), loginErr: err}
		r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Probes: c.probes()})
		if r.Login.Problem != want || r.Exit() != 0 {
			t.Errorf("%v: %q, exit %d", err, r.Login.Problem, r.Exit())
		}
	}
	// OpenSSH's offer list is one word of names joined by commas, the
	// device's protocol markers among them: it is split into names, the
	// markers left out, and wrapped as a list is.
	long := "Unable to negotiate with 192.0.2.10 port 2222: no matching key exchange method found. Their offer: diffie-hellman-group1-sha1,diffie-hellman-group-exchange-sha1,ext-info-s,kex-strict-s-v00@openssh.com,curve25519-sha256@libssh.org"
	c := &calls{offer: deviceOffer(), loginErr: errors.New(long)}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Probes: c.probes()})
	if r.Login.Problem != "no matching key exchange method found. Their offer: diffie-hellman-group1-sha1 diffie-hellman-group-exchange-sha1 curve25519-sha256@libssh.org" {
		t.Fatalf("%q", r.Login.Problem)
	}
	if !strings.HasSuffix(text(r), "\nlogin\n  user     jsmith\n  methods  no matching key exchange method found. Their offer:\n           diffie-hellman-group1-sha1 diffie-hellman-group-exchange-sha1\n           curve25519-sha256@libssh.org\n  keys     not read\n") {
		t.Fatalf("\n%s", text(r))
	}
}

// entry is a store line holding key under host.
func entry(host string, key ssh.PublicKey) string {
	return host + " " + string(ssh.MarshalAuthorizedKey(key))
}

// knownHosts writes a store of lines, 0600 in a folder of its own (0700,
// as a run requires: a test's folder is 0775 under umask 0002), and
// returns its path.
func knownHosts(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "known_hosts")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestGatherStoreNarrowsHostKeys: each transport's host-key offer is the
// one its session makes, narrowed to the types the store holds for the
// device under its name and port (each transport's HostKeyPolicy); a
// line of another device narrows nothing. Insecure narrows nothing.
func TestGatherStoreNarrowsHostKeys(t *testing.T) {
	bin := standIn(t)
	cfg, op := config(t, bin)
	c := &calls{offer: deviceOffer()}
	ed := func(host string) string { return entry(host, sshkeytest.HostKey(t, "ed25519")) }
	for store, want := range map[string][]string{knownHosts(t, ed("[router1]:2222"), ed("router9")): list("ssh-ed25519"), knownHosts(t, ed("router1"), ed("router9")): nil} {
		for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Insecure} {
			r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: mode, KnownHostsFile: store}, Probes: c.probes()})
			for _, tr := range r.Transports {
				got := tr.Offered[sshalgorithms.HostKey]
				if mode == hostkey.AcceptNew && want != nil {
					if !slices.Equal(got, want) || tr.Refused != "" {
						t.Errorf("%s %s: %+v", mode, tr.Name, tr)
					}
					continue
				}
				if len(got) < 2 || !slices.Contains(got, "rsa-sha2-512") || tr.Refused != "" {
					t.Errorf("%s %s narrowed: %+v", mode, tr.Name, tr)
				}
			}
		}
	}
}

// TestGatherRefused: a store holding only a type the site prohibits
// refuses each transport's host keys with host_key_type_prohibited, shown
// in red, and the exit is its code's, 109.
func TestGatherRefused(t *testing.T) {
	cfg, op := config(t, standIn(t), `ssh-algorithms.prohibit=["ssh-ed25519"]`)
	store := knownHosts(t, entry("[router1]:2222", sshkeytest.HostKey(t, "ed25519")))
	c := &calls{offer: deviceOffer()}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: store}, Probes: c.probes()})
	for _, tr := range r.Transports {
		if tr.Refused != "host_key_type_prohibited" {
			t.Errorf("%s: %+v", tr.Name, tr)
		}
	}
	if r.Exit() != 109 || !strings.Contains(text(r), "  native   host_key_type_prohibited\n") {
		t.Fatalf("exit %d\n%s", r.Exit(), text(r))
	}
}

// TestGatherGoneOnlyWhenNotOffered: a stored type the device offers but
// the scan could not read is no gone row: the type shows as not read; a
// stored type the device does not offer stays gone.
func TestGatherGoneOnlyWhenNotOffered(t *testing.T) {
	cfg, op := config(t, standIn(t))
	ed, p256, p384 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "p384")
	store := knownHosts(t, entry("[router1]:2222", ed), entry("[router1]:2222", p256), entry("[router1]:2222", p384))
	c := &calls{offer: deviceOffer(), keys: []hostkey.Presented{{Type: ed.Type(), Wire: ed.Marshal()}}, unread: []native.Unread{{Type: p256.Type(), Why: "handshake failed"}}}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: store}, Probes: c.probes()})
	want := []hostkey.KeyRow{{Type: ed.Type(), Fingerprint: ssh.FingerprintSHA256(ed), State: hostkey.KeyOK}, {Type: p384.Type(), Fingerprint: ssh.FingerprintSHA256(p384), State: hostkey.KeyGone}}
	if !reflect.DeepEqual(r.HostKeys, want) || !reflect.DeepEqual(r.Unread, c.unread) {
		t.Fatalf("%+v %+v", r.HostKeys, r.Unread)
	}
}

// TestGatherStoreFailed: a store a run refuses, or cannot read, says why
// under host keys, in red, with its code or the file's own words; the
// types the scan did not read follow it; the exit is a host-key
// failure's, 109.
func TestGatherStoreFailed(t *testing.T) {
	cfg, op := config(t, standIn(t))
	c := &calls{offer: deviceOffer(), unread: []native.Unread{{Type: "ssh-rsa", Why: "handshake failed"}}}
	folder := t.TempDir()
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: folder}, Probes: c.probes()})
	if !strings.HasPrefix(r.StoreFailed, "host_key_trust_store_invalid: ") || r.StoreCode != "host_key_trust_store_invalid" || r.HostKeys != nil || r.Exit() != 109 {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(text(r), "\nhost keys\n  failed  host_key_trust_store_invalid: known_hosts must be a regular\n          non-symlink file\n") || !strings.Contains(text(r), "\n  ssh-rsa  handshake failed\nlogin\n") {
		t.Fatalf("\n%s", text(r))
	}
	// Insecure passes a store's mode, so its read fails at the file.
	unreadable := knownHosts(t)
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	r = Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.Insecure, KnownHostsFile: unreadable}, Probes: c.probes()})
	if r.StoreFailed != "host_key_trust_store_unavailable: permission denied" || r.StoreCode != "host_key_trust_store_unavailable" || r.Exit() != 109 {
		t.Fatalf("%q %q", r.StoreFailed, r.StoreCode)
	}
	store := knownHosts(t, "[router1]:2222 ssh-ed25519 !!!\n")
	r = Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: store}, Probes: c.probes()})
	if r.StoreFailed != "host_key_trust_store_entry_invalid: matching known_hosts entry contains invalid key data: illegal base64 data at input byte 0" || r.Exit() != 109 {
		t.Fatalf("%q", r.StoreFailed)
	}
}

// TestGatherStoreFileRules: the store's file rules a run applies, read
// only (hostkey.CheckStore): a 0644 store, a symbolic link, and a folder
// group can write are refused with their codes, red under host keys, exit
// 109, and nothing is changed; insecure passes the mode; a missing store
// passes and is not made.
func TestGatherStoreFileRules(t *testing.T) {
	cfg, op := config(t, standIn(t))
	c := &calls{offer: deviceOffer()}
	open := knownHosts(t)
	if err := os.Chmod(open, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(filepath.Dir(knownHosts(t)), "link")
	if err := os.Symlink(knownHosts(t), link); err != nil {
		t.Fatal(err)
	}
	shared := knownHosts(t)
	if err := os.Chmod(filepath.Dir(shared), 0o770); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "absent", "known_hosts")
	// Open to the group whatever the umask: accept-new would make the store
	// there.
	inOpen := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.Chmod(filepath.Dir(inOpen), 0o775); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		store string
		mode  hostkey.Mode
		code  string
	}{
		{open, hostkey.AcceptNew, "host_key_trust_store_permission"},
		{open, hostkey.Secure, "host_key_trust_store_permission"},
		{open, hostkey.Insecure, ""},
		{link, hostkey.AcceptNew, "host_key_trust_store_invalid"},
		{shared, hostkey.Insecure, "host_key_directory_permission"},
		{missing, hostkey.AcceptNew, ""},
		{inOpen, hostkey.AcceptNew, "host_key_directory_permission"},
		{inOpen, hostkey.Insecure, ""},
	} {
		r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: tc.mode, KnownHostsFile: tc.store}, Probes: c.probes()})
		want := 0
		if tc.code != "" {
			want = 109
		}
		if r.StoreCode != tc.code || r.Exit() != want || (tc.code != "" && (!strings.Contains(text(r), "\n  failed  "+tc.code+": ") || strings.Contains(text(r), "known_hosts="))) {
			t.Errorf("%s %s: %q %q exit %d", filepath.Base(tc.store), tc.mode, r.StoreCode, r.StoreFailed, r.Exit())
		}
	}
	if info, err := os.Stat(open); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("changed %s: %v %v", open, info, err)
	}
	if _, err := os.Stat(filepath.Dir(missing)); !os.IsNotExist(err) {
		t.Fatalf("made %s: %v", filepath.Dir(missing), err)
	}
}

// TestGatherHostKeyRowNamesTheRunsCode: a transport's host-key row names
// the code a run over it would fail with, in red, and the exit is its
// (109); the key rows keep their states. A store that narrows the list to
// a type the device does not offer: host_key_changed. Under secure, a
// transport that reads no stored key of the device: host_key_not_enrolled,
// each transport judged by its own reading (the stand-in OpenSSH reads no
// ECDSA key). Under accept-new a device new to a transport is no fault. A
// refusal is never incompatible: that is the lists' alone.
func TestGatherHostKeyRowNamesTheRunsCode(t *testing.T) {
	cfg, op := config(t, standIn(t))
	ed, p256 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256")
	ecdsaOnly := deviceOffer()
	ecdsaOnly.Lists = ecdsaOnly.Lists.Clone()
	ecdsaOnly.Lists[sshalgorithms.HostKey] = list("ecdsa-sha2-nistp256")
	both := deviceOffer()
	both.Lists = both.Lists.Clone()
	both.Lists[sshalgorithms.HostKey] = list("ssh-ed25519 ecdsa-sha2-nistp256")
	other := knownHosts(t, entry("router9", ed))
	for _, tc := range []struct {
		name           string
		offer          Offer
		store          string
		mode           hostkey.Mode
		native, system string
		exit           int
	}{
		{"changed", ecdsaOnly, knownHosts(t, entry("[router1]:2222", ed)), hostkey.AcceptNew, "host_key_changed", "host_key_changed", 109},
		{"changed, secure", ecdsaOnly, knownHosts(t, entry("[router1]:2222", ed)), hostkey.Secure, "host_key_changed", "host_key_changed", 109},
		// Insecure narrows nothing; the stand-in OpenSSH has no ECDSA name,
		// so system's row is none in common.
		{"changed, insecure", ecdsaOnly, knownHosts(t, entry("[router1]:2222", ed)), hostkey.Insecure, "", "", 110},
		{"not enrolled", both, other, hostkey.Secure, "host_key_not_enrolled", "host_key_not_enrolled", 109},
		{"new", both, other, hostkey.AcceptNew, "", "", 0},
		// No stored key narrows the list: a type the stand-in OpenSSH
		// lacks is none in common, not host_key_changed.
		{"new, none in common", ecdsaOnly, other, hostkey.AcceptNew, "", "", 110},
		{"one reads it", both, knownHosts(t, entry("[router1]:2222", p256)), hostkey.Secure, "", "host_key_not_enrolled", 109},
		{"one reads it, accept-new", both, knownHosts(t, entry("[router1]:2222", p256)), hostkey.AcceptNew, "", "", 0},
	} {
		c := &calls{offer: tc.offer, keys: []hostkey.Presented{{Type: p256.Type(), Wire: p256.Marshal()}}}
		r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: tc.mode, KnownHostsFile: tc.store}, Probes: c.probes()})
		if r.Transports[0].Refused != tc.native || r.Transports[1].Refused != tc.system || r.Exit() != tc.exit {
			t.Errorf("%s: native %q system %q exit %d\n%s", tc.name, r.Transports[0].Refused, r.Transports[1].Refused, r.Exit(), text(r))
			continue
		}
		// A store's refusal is never incompatible: native's own list matches
		// the device in each case (choice 12).
		if r.Incompatible() || !r.Matches(r.Transports[0]) || strings.Contains(text(r), "incompatible") {
			t.Errorf("%s: incompatible\n%s", tc.name, text(r))
		}
		for _, tr := range []struct{ name, code string }{{"native", tc.native}, {"system", tc.system}} {
			if tr.code != "" && !strings.Contains(text(r), "\n  "+tr.name+"   "+tr.code+"\n") {
				t.Errorf("%s: no %s row\n%s", tc.name, tr.name, text(r))
			}
		}
	}
	// The key rows keep their states: the stored ed25519 key gone, the
	// presented ECDSA key new.
	c := &calls{offer: ecdsaOnly, keys: []hostkey.Presented{{Type: p256.Type(), Wire: p256.Marshal()}}}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: knownHosts(t, entry("[router1]:2222", ed))}, Probes: c.probes()})
	if want := []hostkey.KeyRow{{Type: p256.Type(), Fingerprint: ssh.FingerprintSHA256(p256), State: hostkey.KeyNew}, {Type: ed.Type(), Fingerprint: ssh.FingerprintSHA256(ed), State: hostkey.KeyGone}}; !reflect.DeepEqual(r.HostKeys, want) {
		t.Fatalf("%+v", r.HostKeys)
	}
}

// TestGatherEnrolledTypeLeftOutOfTheList: the prediction for an RSA key
// enrolled, a device offering only ssh-rsa, and a list without it: each
// host-key row ssh_algorithm_negotiation_failed, as a run fails, and its
// exit (110). With ssh-rsa in the list the key matches. An Ed25519 key
// enrolled: host_key_changed (109).
func TestGatherEnrolledTypeLeftOutOfTheList(t *testing.T) {
	cfg, op := config(t, standIn(t))
	rsa, ed := sshkeytest.HostKey(t, "rsa"), sshkeytest.HostKey(t, "ed25519")
	sha1Only := deviceOffer()
	sha1Only.Lists = sha1Only.Lists.Clone()
	sha1Only.Lists[sshalgorithms.HostKey] = list("ssh-rsa")
	withHostKeys := func(names string) Target {
		target := router1
		target.Lists = sshalgorithms.Ranked()
		target.Lists[sshalgorithms.HostKey] = list(names)
		return target
	}
	for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
		for _, tc := range []struct {
			name    string
			target  Target
			store   string
			refused string
			row     string
			exit    int
		}{
			{"RSA enrolled, no ssh-rsa in the list", withHostKeys("rsa-sha2-512 rsa-sha2-256"), entry("[router1]:2222", rsa), "ssh_algorithm_negotiation_failed", "ssh_algorithm_negotiation_failed", 110},
			{"RSA enrolled, ssh-rsa in the list", withHostKeys("rsa-sha2-512 rsa-sha2-256 ssh-rsa"), entry("[router1]:2222", rsa), "", "ssh-rsa", 0},
			{"Ed25519 enrolled", router1, entry("[router1]:2222", ed), "host_key_changed", "host_key_changed", 109},
		} {
			c := &calls{offer: sha1Only, keys: []hostkey.Presented{{Type: rsa.Type(), Wire: rsa.Marshal()}}}
			r := Gather(context.Background(), tc.target, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: mode, KnownHostsFile: knownHosts(t, tc.store)}, Probes: c.probes()})
			for _, tr := range r.Transports {
				if tr.Refused != tc.refused || !strings.Contains(text(r), "\n  "+tr.Name+"   "+tc.row+"\n") {
					t.Errorf("%s, %s: %s refused %q\n%s", mode, tc.name, tr.Name, tr.Refused, text(r))
				}
			}
			if r.Exit() != tc.exit {
				t.Errorf("%s, %s: exit %d, want %d\n%s", mode, tc.name, r.Exit(), tc.exit, text(r))
			}
		}
	}
	// A key that did change shows changed, though a run fails the
	// negotiation: RSA stored, the device shows another RSA key and offers
	// ssh-rsa beside ssh-ed25519.
	other := sshkeytest.HostKey(t, "rsa")
	both := deviceOffer()
	both.Lists = both.Lists.Clone()
	both.Lists[sshalgorithms.HostKey] = list("ssh-rsa ssh-ed25519")
	c := &calls{offer: both, keys: []hostkey.Presented{{Type: other.Type(), Wire: other.Marshal()}, {Type: ed.Type(), Wire: ed.Marshal()}}}
	r := Gather(context.Background(), withHostKeys("rsa-sha2-512 rsa-sha2-256 ssh-ed25519"), Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: knownHosts(t, entry("[router1]:2222", rsa))}, Probes: c.probes()})
	if state, detail := r.scopeState(); state != "changed" || r.Transports[0].Refused != "ssh_algorithm_negotiation_failed" {
		t.Errorf("another RSA key: %q %q\n%s", state, detail, text(r))
	}
}

// TestGatherDebugsFailedQueries: an ssh -Q that fails is named on a
// --debug line, with the device; system's offer still stands.
func TestGatherDebugsFailedQueries(t *testing.T) {
	failing := testopenssh.Write(t, t.TempDir(), testopenssh.Options{FailKex: true, Methods: sshalgorithms.Methods{
		Implemented: lists(list("curve25519-sha256"), list("ssh-ed25519"), list("aes256-gcm@openssh.com"), list("hmac-sha2-512")),
		Defaults:    lists(list("curve25519-sha256"), list("ssh-ed25519"), list("aes256-gcm@openssh.com"), list("hmac-sha2-512")),
	}})
	cfg, op := config(t, failing)
	var lines []string
	c := &calls{offer: deviceOffer()}
	Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Debug: func(s string) { lines = append(lines, s) }, Probes: c.probes()})
	if !slices.ContainsFunc(lines, func(l string) bool {
		return strings.HasPrefix(l, `ssh check target="router1" system query failed `) && strings.Contains(l, "kex")
	}) {
		t.Fatalf("%q", lines)
	}
}

// TestGatherChangedKeyFailsTheRun: a run fails on the key of the type its
// transport chooses when the store holds another key of that type
// (host_key_changed) or marks this one revoked (host_key_revoked), so
// each transport's host-key row names that code, red, exit 109; the key
// row keeps changed, orange. Insecure accepts a changed key: no red. A
// revoked key fails under every policy.
func TestGatherChangedKeyFailsTheRun(t *testing.T) {
	cfg, op := config(t, standIn(t))
	stored, presented := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519")
	c := &calls{offer: deviceOffer(), keys: []hostkey.Presented{{Type: presented.Type(), Wire: presented.Marshal()}}}
	changed := knownHosts(t, entry("[router1]:2222", stored))
	revoked := knownHosts(t, "@revoked "+entry("[router1]:2222", presented))
	for _, tc := range []struct {
		name  string
		store string
		mode  hostkey.Mode
		code  string
		state hostkey.KeyState
		exit  int
	}{
		{"changed", changed, hostkey.AcceptNew, "host_key_changed", hostkey.KeyChanged, 109},
		{"changed, secure", changed, hostkey.Secure, "host_key_changed", hostkey.KeyChanged, 109},
		{"changed, insecure", changed, hostkey.Insecure, "", hostkey.KeyChanged, 0},
		{"revoked", revoked, hostkey.AcceptNew, "host_key_revoked", hostkey.KeyRevoked, 109},
		{"revoked, insecure", revoked, hostkey.Insecure, "host_key_revoked", hostkey.KeyRevoked, 109},
	} {
		r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: tc.mode, KnownHostsFile: tc.store}, Probes: c.probes()})
		if r.Transports[0].Refused != tc.code || r.Transports[1].Refused != tc.code || r.Exit() != tc.exit || len(r.HostKeys) == 0 || r.HostKeys[0].State != tc.state {
			t.Errorf("%s: native %q system %q exit %d keys %+v\n%s", tc.name, r.Transports[0].Refused, r.Transports[1].Refused, r.Exit(), r.HostKeys, text(r))
			continue
		}
		out := text(r)
		if tc.code != "" && !strings.Contains(out, "\n  native   "+tc.code+"\n  system   "+tc.code+"\n") {
			t.Errorf("%s:\n%s", tc.name, out)
		}
		if tc.state == hostkey.KeyChanged && !strings.Contains(strings.Join(r.Lines(colours), "\n"), display.ANSIStyle("changed", "orange", true, true)) {
			t.Errorf("%s: changed not orange", tc.name)
		}
	}
	// An RSA key: the transports choose rsa-sha2-512, whose key type is
	// ssh-rsa.
	storedRSA, presentedRSA := sshkeytest.HostKey(t, "rsa"), sshkeytest.HostKey(t, "rsa")
	rsaOnly := deviceOffer()
	rsaOnly.Lists = rsaOnly.Lists.Clone()
	rsaOnly.Lists[sshalgorithms.HostKey] = list("rsa-sha2-512")
	c = &calls{offer: rsaOnly, keys: []hostkey.Presented{{Type: presentedRSA.Type(), Wire: presentedRSA.Marshal()}}}
	r := Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: knownHosts(t, entry("[router1]:2222", storedRSA))}, Probes: c.probes()})
	if r.Transports[0].Refused != "host_key_changed" || r.Transports[1].Refused != "host_key_changed" || r.Exit() != 109 {
		t.Fatalf("rsa: native %q system %q exit %d\n%s", r.Transports[0].Refused, r.Transports[1].Refused, r.Exit(), text(r))
	}

	// A changed key of a type no transport chooses fails no run: the
	// stored ed25519 key matches, and the ECDSA key the device now
	// presents is another than the stored one.
	p1, p2 := sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "p256")
	both := deviceOffer()
	both.Lists = both.Lists.Clone()
	both.Lists[sshalgorithms.HostKey] = list("ssh-ed25519 ecdsa-sha2-nistp256")
	c = &calls{offer: both, keys: []hostkey.Presented{{Type: presented.Type(), Wire: presented.Marshal()}, {Type: p2.Type(), Wire: p2.Marshal()}}}
	r = Gather(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.AcceptNew, KnownHostsFile: knownHosts(t, entry("[router1]:2222", presented), entry("[router1]:2222", p1))}, Probes: c.probes()})
	if r.Transports[0].Refused != "" || r.Transports[1].Refused != "" || r.Exit() != 0 || len(r.HostKeys) != 2 || r.HostKeys[1].State != hostkey.KeyChanged {
		t.Fatalf("native %q system %q exit %d\n%s", r.Transports[0].Refused, r.Transports[1].Refused, r.Exit(), text(r))
	}
}

// TestJudgeAgain: Judge reads the store each time and no probe, so a store
// written after the reads, as --enroll writes it, is the one the next
// Judge sees: under secure the device was not enrolled on either
// transport, and is ok once its key is stored. Stored counts a stored key
// of a type the scan did not read, whose row is not gone.
func TestJudgeAgain(t *testing.T) {
	cfg, op := config(t, standIn(t))
	ed, p256 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256")
	store := knownHosts(t)
	both := deviceOffer()
	both.Lists = both.Lists.Clone()
	both.Lists[sshalgorithms.HostKey] = list("ssh-ed25519 ecdsa-sha2-nistp256")
	c := &calls{offer: both, keys: []hostkey.Presented{{Type: ed.Type(), Wire: ed.Marshal()}}, unread: []native.Unread{{Type: p256.Type(), Why: "handshake failed"}}}
	g := Read(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.Secure, KnownHostsFile: store}, Probes: c.probes()})
	asked := slices.Clone(c.asked)
	r := g.Judge()
	if r.Stored || !reflect.DeepEqual(r.HostKeys, []hostkey.KeyRow{{Type: ed.Type(), Fingerprint: ssh.FingerprintSHA256(ed), State: hostkey.KeyNew}}) || r.Transports[0].Refused != "host_key_not_enrolled" || r.Exit() != 109 {
		t.Fatalf("before: %+v\n%s", r, text(r))
	}
	if err := os.WriteFile(store, []byte(entry("[router1]:2222", ed)+entry("[router1]:2222", p256)), 0o600); err != nil {
		t.Fatal(err)
	}
	r = g.Judge()
	if !r.Stored || !reflect.DeepEqual(r.HostKeys, []hostkey.KeyRow{{Type: ed.Type(), Fingerprint: ssh.FingerprintSHA256(ed), State: hostkey.KeyOK}}) || r.Transports[0].Refused != "" || r.Exit() != 0 {
		t.Fatalf("after: %+v\n%s", r, text(r))
	}
	if !slices.Equal(c.asked, asked) {
		t.Fatalf("Judge asked %q", c.asked[len(asked):])
	}
	// A device not read judges nothing: its failure alone.
	c = &calls{offerErr: errors.New("connect: connection refused")}
	failed := Read(context.Background(), router1, Options{Config: cfg, Ask: systemssh.AskEachOnce(cfg), Operator: op, Policy: hostkey.Policy{Mode: hostkey.Secure, KnownHostsFile: store}, Probes: c.probes()})
	if r := failed.Judge(); r.Failed != "connect: connection refused" || r.Transports != nil || r.HostKeys != nil || r.Stored {
		t.Fatalf("%+v", r)
	}
}
