package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/sshcheck"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/internal/testopenssh"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
)

// scopeDevice is what one fake device of the mock's scope answers: its
// key-exchange and host-key lists, the keys it presents, or the failure of
// its offer.
type scopeDevice struct {
	kex, hostKeys []string
	keys          []ssh.PublicKey
	offerErr      error
}

// scopeProbes stand in for ssh check's reads (sshCheckProbes) with the
// devices by address.
func scopeProbes(t *testing.T, devices map[string]scopeDevice) {
	t.Helper()
	saved := sshCheckProbes
	t.Cleanup(func() { sshCheckProbes = saved })
	var mu sync.Mutex
	device := func(address string) scopeDevice {
		mu.Lock()
		defer mu.Unlock()
		d, ok := devices[address]
		if !ok {
			t.Errorf("read %s", address)
		}
		return d
	}
	sshCheckProbes = sshcheck.Probes{
		ReadOffer: func(ctx context.Context, address string, port int, timeout time.Duration) (sshcheck.Offer, error) {
			d := device(address)
			return sshcheck.Offer{Version: "OpenSSH_10.2p1", Lists: sshalgorithms.Lists{
				sshalgorithms.Kex: d.kex, sshalgorithms.HostKey: d.hostKeys,
				sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"}, sshalgorithms.MACs: {"hmac-sha2-512-etm@openssh.com"},
			}}, d.offerErr
		},
		ScanHostKeys: func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread) {
			var out []hostkey.Presented
			for _, k := range device(address).keys {
				out = append(out, hostkey.Presented{Type: k.Type(), Wire: k.Marshal()})
			}
			return out, nil
		},
		LoginOffer: func(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error) {
			return systemssh.Login{Methods: []string{"publickey"}}, nil
		},
		KeysTaken: func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer {
			return nil
		},
	}
}

// TestSSHCheckMockScopes: karvi ssh check --site austin, then the same
// with --replace, over the mock's five devices, print mock.txt's two scope
// blocks byte for byte (sshcheck's testdata, laid out by script). router1
// is stored and presents its key; router2 presents an ed25519 key where
// the store holds an ECDSA one, which both transports read (the stand-in
// OpenSSH reads ECDSA keys, as a real one does), so each refuses it with
// host_key_changed: its line is changed, not incompatible, and red; router3 is
// new with two keys; router4 offers only a key exchange neither transport
// offers, its key stored; router5 is not read. Both exit 101: a line is
// red. --replace rewrites the store once: router2's ECDSA line goes, its
// ed25519 key and router3's two keys come, the others' lines stay; an
// audit event each for router2 and router3.
func TestSSHCheckMockScopes(t *testing.T) {
	openssh := testopenssh.Write(t, testdir.Short(t), testopenssh.Options{Methods: sshalgorithms.Methods{
		Implemented: sshalgorithms.Lists{
			sshalgorithms.Kex:     {"curve25519-sha256", "sntrup761x25519-sha512", "diffie-hellman-group1-sha1"},
			sshalgorithms.HostKey: {"ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
			sshalgorithms.Ciphers: {"aes256-gcm@openssh.com", "aes256-ctr"},
			sshalgorithms.MACs:    {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-512"},
		},
		Defaults: sshalgorithms.Lists{
			sshalgorithms.Kex:     {"sntrup761x25519-sha512", "curve25519-sha256"},
			sshalgorithms.HostKey: {"ssh-ed25519", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256"},
			sshalgorithms.Ciphers: {"aes256-gcm@openssh.com"},
			sshalgorithms.MACs:    {"hmac-sha2-512-etm@openssh.com"},
		},
	}})
	sets, _, _ := sshMethodsSets(t, openssh)
	dir := testdir.Short(t)
	inv := filepath.Join(dir, "inv.csv")
	rows := "name,management_address,platform,site\n"
	for i := 1; i <= 5; i++ {
		rows += fmt.Sprintf("router%d,192.0.2.1%d,linux,austin\n", i, i)
	}
	rows += "router6,192.0.2.16,linux,dallas\n"
	if err := os.WriteFile(inv, []byte(rows), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "kh"), 0o700); err != nil {
		t.Fatal(err)
	}
	store, audit := filepath.Join(dir, "kh", "known_hosts"), filepath.Join(dir, "audit.jsonl")
	ed1, ed2, p2, ed3, rsa3, rsa4 := sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "p256"), sshkeytest.HostKey(t, "ed25519"), sshkeytest.HostKey(t, "rsa"), sshkeytest.HostKey(t, "rsa")
	line := func(host string, key ssh.PublicKey) string { return host + " " + string(ssh.MarshalAuthorizedKey(key)) }
	before := line("router1", ed1) + line("router2", p2) + line("router4", rsa4)
	if err := os.WriteFile(store, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	sets = append(sets, "--set", fmt.Sprintf("ssh.known-hosts-file=%q", store), "--set", fmt.Sprintf("audit.file=%q", audit))
	check := func(args ...string) (int, string, string) {
		return runMain(append(append(append([]string{}, sets...), "ssh", "check", "--inventory="+inv), args...)...)
	}
	modern := []string{"curve25519-sha256"}
	scopeProbes(t, map[string]scopeDevice{
		"192.0.2.11": {kex: modern, hostKeys: []string{"ssh-ed25519"}, keys: []ssh.PublicKey{ed1}},
		"192.0.2.12": {kex: modern, hostKeys: []string{"ssh-ed25519"}, keys: []ssh.PublicKey{ed2}},
		"192.0.2.13": {kex: modern, hostKeys: []string{"ssh-ed25519", "rsa-sha2-512"}, keys: []ssh.PublicKey{ed3, rsa3}},
		"192.0.2.14": {kex: []string{"diffie-hellman-group1-sha1"}, hostKeys: []string{"ssh-rsa"}, keys: []ssh.PublicKey{rsa4}},
		"192.0.2.15": {offerErr: errors.New("connect: timed out")},
	})
	golden := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "sshcheck", "testdata", name+".golden"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	code, out, errText := check("--site", "austin")
	if code != 101 || errText != "" || out != golden("scope") {
		t.Fatalf("exit %d %q\n%s", code, errText, out)
	}
	// Under colour, router2's line is red (each transport's store refuses
	// its key: exit 109); router1's is plain.
	_, coloured, _ := runMain(append(append([]string{}, sets...), "--set", `display.color="always"`, "ssh", "check", "--inventory="+inv, "router1", "router2")...)
	if lines := strings.Split(coloured, "\n"); len(lines) < 2 || lines[0] != "router1  ok" || !strings.HasPrefix(lines[1], display.ANSIPrefix("red", true)+"router2") || display.StripANSI(lines[1]) != "router2  changed  ssh-ed25519 new; ecdsa-sha2-nistp256 gone" {
		t.Fatalf("colour:\n%q", coloured)
	}
	// One device, router2: its report's first line says changed, red;
	// each transport's host-key row host_key_changed; exit 109.
	code, out, _ = check("router2")
	if code != 109 || !strings.HasPrefix(out, "router2  192.0.2.12:22  OpenSSH_10.2p1  changed\n") || !strings.Contains(out, "\n  native   host_key_changed\n  system   host_key_changed\n") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if got, _ := os.ReadFile(store); string(got) != before {
		t.Fatalf("store changed:\n%s", got)
	}
	code, out, errText = check("--site", "austin", "--replace")
	if code != 101 || errText != "" || out != golden("scope-replace") {
		t.Fatalf("exit %d %q\n%s", code, errText, out)
	}
	added := func(host string, key ssh.PublicKey) string {
		return host + " " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))) + " karvi-ssh-check\n"
	}
	if got, _ := os.ReadFile(store); string(got) != line("router1", ed1)+line("router4", rsa4)+added("router2", ed2)+added("router3", ed3)+added("router3", rsa3) {
		t.Fatalf("store:\n%s", got)
	}
	if old, _ := os.ReadFile(store + ".old"); string(old) != before {
		t.Fatalf("known_hosts.old:\n%s", old)
	}
	events, _ := os.ReadFile(audit)
	if n := strings.Count(string(events), `"event_name":"ssh.replace"`); n != 2 || !strings.Contains(string(events), `"canonical_name":"router2"`) || !strings.Contains(string(events), `"canonical_name":"router3"`) {
		t.Fatalf("%d events:\n%s", n, events)
	}
	// After the write native reaches router2 too: its line is ok, plain
	// under colour, and the exit 0.
	sets = append(sets, "--set", `display.color="always"`)
	code, out, _ = check("router2", "router1")
	if code != 0 || !strings.HasPrefix(out, "router2  ok\n") || strings.Contains(out, display.ANSIPrefix("red", true)) {
		t.Fatalf("exit %d %q", code, out)
	}
}
