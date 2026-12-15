package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// TestSSHCheckAgainstTheFakeDevice: karvi ssh check reads a device itself,
// the fake device standing in: its version line, its lists and each
// transport's choice, each host key against the store (the stored ed25519
// key ok, the ECDSA key new), the login part from this host's OpenSSH,
// and with --keys the operator's key it takes, asked as the operator, the
// user a run logs in to a linux device as. Nothing logs in: no request
// the device logged carries a signature, and no session opened. Once the
// device is gone the check fails, exit 110.
func TestSSHCheckAgainstTheFakeDevice(t *testing.T) {
	openssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH on PATH")
	}
	op, err := osutil.CurrentOperator()
	if err != nil {
		t.Fatal(err)
	}
	key, _ := sshkeytest.Ed25519(t, "")
	seed := make([]byte, 32)
	dev, err := fakedevice.Start(fakedevice.Options{HostKeySeed: seed, ExtraHostKeys: []string{"ecdsa256"}, ServerVersion: "SSH-2.0-Cisco-1.25", Username: op.Username, AuthorizedKeys: sshkeytest.Authorized(t, key)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dev.Close)
	port := dev.Port()
	sets, keys, unmade := sshMethodsSets(t, openssh)
	// The test's keys: the one the device takes, alone.
	if err := os.WriteFile(filepath.Join(keys, "id_ed25519"), key, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := testdir.Short(t)
	inv := filepath.Join(dir, "inv.csv")
	if err := os.WriteFile(inv, []byte(fmt.Sprintf("name,management_address,platform,port\nrouter1,127.0.0.1,linux,%d\n", port)), 0o600); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(dir, "known_hosts")
	ed := dev.HostKeys()[0]
	if err := os.WriteFile(store, []byte(fmt.Sprintf("[router1]:%d %s\n", port, ed)), 0o600); err != nil {
		t.Fatal(err)
	}
	sets = append(sets, "--set", fmt.Sprintf("ssh.known-hosts-file=%q", store), "--set", fmt.Sprintf("ssh.identities=[%q]", filepath.Join(keys, "id_ed25519")))
	code, out, errText := runMain(append(sets, "ssh", "check", "--inventory="+inv, "router1", "--keys")...)
	if code != 0 || errText != "" {
		t.Fatalf("exit %d %q\n%s", code, errText, out)
	}
	t.Logf("karvi ssh check router1 --keys:\n%s", out)
	for _, want := range []string{
		fmt.Sprintf("[router1]:%d  127.0.0.1:%d  Cisco-1.25\n", port, port),
		"\n  ssh-ed25519          " + fingerprint(t, ed) + "  ok\n",
		"\n  ecdsa-sha2-nistp256  " + fingerprint(t, dev.HostKeys()[1]) + "  new\n",
		"\nyour keys\n  " + filepath.Join(keys, "id_ed25519") + "  takes",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	// The device answered the key's query (logged accepted, unsigned):
	// that is all. A login would need a signature, and would open a
	// session.
	for _, l := range dev.Logins() {
		if l.Signature {
			t.Errorf("a key signed: %+v", l)
		}
	}
	if n := dev.Sessions(); n != 0 {
		t.Errorf("%d sessions opened", n)
	}
	if _, err := os.Stat(unmade); !os.IsNotExist(err) {
		t.Fatalf("made %s: %v", unmade, err)
	}

	// The device gone: its line says failed, in ReadOffer's words, and
	// the exit is a connection failure's.
	dev.Close()
	code, out, errText = runMain(append(sets, "ssh", "check", "--inventory="+inv, "router1")...)
	if want := fmt.Sprintf("[router1]:%d  127.0.0.1:%d  failed  connect: connection refused\n", port, port); code != 110 || errText != "" || out != want {
		t.Fatalf("exit %d %q %q", code, errText, out)
	}
}

// checkFake runs karvi ssh check router1 against dev, through this host's
// OpenSSH, the store holding stored (an authorized-keys line) for the
// device, and returns the exit and the report, logged.
func checkFake(t *testing.T, dev *fakedevice.Server, stored string) (int, string) {
	t.Helper()
	code, out, _ := checkFakeStore(t, dev, stored)
	return code, out
}

// checkFakeStore is checkFake with args after the device, and the store's
// path.
func checkFakeStore(t *testing.T, dev *fakedevice.Server, stored string, args ...string) (int, string, string) {
	t.Helper()
	openssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH on PATH")
	}
	port := dev.Port()
	sets, _, _ := sshMethodsSets(t, openssh)
	dir := testdir.Short(t)
	inv := filepath.Join(dir, "inv.csv")
	if err := os.WriteFile(inv, []byte(fmt.Sprintf("name,management_address,platform,port\nrouter1,127.0.0.1,linux,%d\n", port)), 0o600); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(dir, "known_hosts")
	if err := os.WriteFile(store, []byte(fmt.Sprintf("[router1]:%d %s\n", port, stored)), 0o600); err != nil {
		t.Fatal(err)
	}
	sets = append(sets, "--set", fmt.Sprintf("ssh.known-hosts-file=%q", store))
	code, out, errText := runMain(append(append(sets, "ssh", "check", "--inventory="+inv, "router1"), args...)...)
	t.Logf("karvi ssh check router1 %s (exit %d):\n%s", strings.Join(args, " "), code, out)
	if errText != "" {
		t.Fatalf("stderr %q", errText)
	}
	return code, out, store
}

// startFake starts a fake device of opts, stopped when the test ends.
func startFake(t *testing.T, opts fakedevice.Options) *fakedevice.Server {
	t.Helper()
	dev, err := fakedevice.Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dev.Close)
	return dev
}

// fingerprint is an authorized-keys line's SHA256 fingerprint.
func fingerprint(t *testing.T, authorized string) string {
	t.Helper()
	k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(authorized))
	if err != nil {
		t.Fatal(err)
	}
	return ssh.FingerprintSHA256(k)
}

// otherEd25519 is an ed25519 key the fake devices of these tests do not
// serve: a fake's own key from another seed.
func otherEd25519(t *testing.T) string {
	t.Helper()
	return startFake(t, fakedevice.Options{HostKeySeed: []byte(strings.Repeat("o", 32))}).HostKeys()[0]
}

// TestSSHCheckChangedHostKeyAgainstTheFakeDevice: a device whose stored
// key type it no longer serves fails a run with host_key_changed. The
// store holds an ed25519 key for router1; the fake device serves only an
// ECDSA key. Each transport's host-key row says host_key_changed in place
// of none in common, the key rows keep their states (the ECDSA key new,
// the stored ed25519 key gone), the first line says changed (both
// transports match by their lists), and the exit is a host-key failure's,
// 109.
func TestSSHCheckChangedHostKeyAgainstTheFakeDevice(t *testing.T) {
	dev := startFake(t, fakedevice.Options{HostKeySeed: make([]byte, 32), ExtraHostKeys: []string{"ecdsa256"}, HostKeyAlgorithms: []string{"ecdsa-sha2-nistp256"}, ServerVersion: "SSH-2.0-Cisco-1.25"})
	stored := otherEd25519(t)
	code, out := checkFake(t, dev, stored)
	if code != 109 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{
		fmt.Sprintf("[router1]:%d  127.0.0.1:%d  Cisco-1.25  changed\n", dev.Port(), dev.Port()),
		"\nhost key\n  device   ecdsa-sha2-nistp256\n  native   host_key_changed\n  system   host_key_changed\n",
		"\n  ecdsa-sha2-nistp256  " + fingerprint(t, dev.HostKeys()[0]) + "  new\n",
		"\n  ssh-ed25519          " + fingerprint(t, stored) + "  gone\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
}

// TestSSHCheckChangedKeyAgainstTheFakeDevice: a device that presents
// another key of the stored type fails a run with host_key_changed. The
// store holds an ed25519 key for router1; the fake device serves another.
// Each transport chooses ssh-ed25519, so its host-key row says
// host_key_changed, red; the key row and the first line say changed; the
// exit is 109.
func TestSSHCheckChangedKeyAgainstTheFakeDevice(t *testing.T) {
	dev := startFake(t, fakedevice.Options{HostKeySeed: make([]byte, 32), ServerVersion: "SSH-2.0-Cisco-1.25"})
	code, out := checkFake(t, dev, otherEd25519(t))
	if code != 109 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{
		fmt.Sprintf("[router1]:%d  127.0.0.1:%d  Cisco-1.25  changed\n", dev.Port(), dev.Port()),
		"\nhost key\n  device   ssh-ed25519\n  native   host_key_changed\n  system   host_key_changed\n",
		"\nhost keys\n  ssh-ed25519  " + fingerprint(t, dev.HostKeys()[0]) + "  changed\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
}

// TestSSHCheckReplaceAgainstTheFakeDevice: --replace reads the fake
// device's two keys itself. The store's other ed25519 key for router1 is
// replaced in place, as sed s/old/new/ would (the line keeps its form, no
// karvi-ssh-check comment); the ECDSA key, of a type no line holds, is a
// new line. The store part counts the in-place change as the old key
// removed and the new added. The report, judged again, shows both ok and
// a run's choices plain, the exit 0 where the check alone exits 109.
func TestSSHCheckReplaceAgainstTheFakeDevice(t *testing.T) {
	dev := startFake(t, fakedevice.Options{HostKeySeed: make([]byte, 32), ExtraHostKeys: []string{"ecdsa256"}, ServerVersion: "SSH-2.0-Cisco-1.25"})
	stored := otherEd25519(t)
	code, out, store := checkFakeStore(t, dev, stored, "--replace")
	ed, ecdsa := dev.HostKeys()[0], dev.HostKeys()[1]
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{
		"\nhost keys\n  ssh-ed25519          " + fingerprint(t, ed) + "  ok\n  ecdsa-sha2-nistp256  " + fingerprint(t, ecdsa) + "  ok\n",
		"\nhost key\n  device   ",
		"\n  native   ssh-ed25519\n",
		"\nstore\n  added    ssh-ed25519          " + fingerprint(t, ed) + "\n  added    ecdsa-sha2-nistp256  " + fingerprint(t, ecdsa) + "\n  removed  ssh-ed25519          " + fingerprint(t, stored) + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	data, err := os.ReadFile(store)
	key := func(authorized string) string { return strings.Join(strings.Fields(authorized)[:2], " ") }
	want := fmt.Sprintf("[router1]:%d %s\n[router1]:%d %s karvi-ssh-check\n", dev.Port(), key(ed), dev.Port(), key(ecdsa))
	if err != nil || string(data) != want {
		t.Fatalf("store %q %v, want %q", data, err, want)
	}
	if n := dev.Sessions(); n != 0 {
		t.Errorf("%d sessions opened", n)
	}
}

// TestNoAlgorithmForTheStoredTypeAgainstTheFakeDevice: the store holds
// router1's RSA key, the site prohibits RSA's SHA-2 methods, and its list
// leaves ssh-rsa out, so neither transport has a host-key algorithm to
// offer for the stored type. The device and its keys are unchanged. ssh
// check says incompatible beside the stored key's ok, exit 2 (a
// configuration error's). A run under ssh.halt-run-on-host-key-mismatch
// fails router1 with ssh_algorithms_unavailable and goes on to router2:
// no key changed.
func TestNoAlgorithmForTheStoredTypeAgainstTheFakeDevice(t *testing.T) {
	openssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH on PATH")
	}
	dev := startFake(t, fakedevice.Options{Username: "u", Password: "p", StartPrivileged: true, ExtraHostKeys: []string{"rsa"}})
	base, _, _ := daemonTestRuntime(t)
	t.Setenv("NETUSER", "u")
	t.Setenv("NETPASS", "p")
	inv, store := filepath.Join(base, "inv.csv"), filepath.Join(base, "trust", "known_hosts")
	sets := append(dryRunSets(t, base),
		"--set", fmt.Sprintf("ssh.transports.system=%q", openssh),
		"--set", `ssh-algorithms.host-key=["ssh-ed25519"]`,
		"--set", `ssh-algorithms.prohibit=["rsa-sha2-256","rsa-sha2-512"]`,
		"--set", "ssh.halt-run-on-host-key-mismatch=true")
	rsa := dev.HostKeys()[1]
	for path, content := range map[string]string{
		inv:   fmt.Sprintf("name,management_address,platform,port\nrouter1,127.0.0.1,cisco_ios,%d\nrouter2,127.0.0.1,cisco_ios,%d\n", dev.Port(), dev.Port()),
		store: fmt.Sprintf("[router1]:%d %s\n", dev.Port(), rsa),
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	code, out, errText := runMain(append(sets, "ssh", "check", "--inventory="+inv, "router1")...)
	first, _, _ := strings.Cut(out, "\n")
	if code != 2 || errText != "" || !strings.HasPrefix(first, fmt.Sprintf("[router1]:%d  127.0.0.1:%d  ", dev.Port(), dev.Port())) || !strings.HasSuffix(first, "  incompatible") {
		t.Fatalf("ssh check: exit %d %q\n%s", code, errText, out)
	}
	for _, want := range []string{
		"\n  native   ssh_algorithms_unavailable\n  system   ssh_algorithms_unavailable\n",
		"\n  ssh-rsa      " + fingerprint(t, rsa) + "  ok\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}

	code, out, errText = runMain(append(sets, "run", "--no-daemon", "--transport", "native", "--dispatch", "serial", "--inventory="+inv, "--target", "router1", "--target", "router2", "--cmd", "show clock")...)
	if code != 101 || strings.Count(out, "ssh_algorithms_unavailable") != 1 || strings.Contains(out, "halt") || strings.Contains(out, "host_key_changed") || dev.Sessions() != 1 {
		t.Fatalf("run: exit %d, %d sessions, %q\n%s", code, dev.Sessions(), errText, out)
	}
}
