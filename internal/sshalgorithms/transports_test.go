package sshalgorithms

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// fakeOpenSSH writes a stand-in ssh that answers -Q and -G as OpenSSH
// 10.2 does for kex, cipher, and mac, and garbage for HostKeyAlgorithms,
// logging each call to calls.
func fakeOpenSSH(t *testing.T) (bin, calls string) {
	t.Helper()
	dir := t.TempDir()
	bin, calls = filepath.Join(dir, "ssh"), filepath.Join(dir, "calls")
	script := `#!/bin/sh
echo "$*" >>"$(dirname "$0")/calls"
case "$1 $2" in
  "-Q kex") printf '` + strings.Join(opensshLike.Implemented[Kex], `\n`) + `\n' ;;
  "-Q cipher") printf '` + strings.Join(opensshLike.Implemented[Ciphers], `\n`) + `\n' ;;
  "-Q mac") printf '` + strings.Join(opensshLike.Implemented[MACs], `\n`) + `\n' ;;
  "-Q HostKeyAlgorithms") printf 'switch01#' ;;
  "-G -F")
    [ "$3 $4 $5" = "none -- example.invalid" ] || exit 255
    printf 'user operator\nkexalgorithms ` + strings.Join(opensshLike.Defaults[Kex], ",") + `\n'
    printf 'ciphers ` + strings.Join(opensshLike.Defaults[Ciphers], ",") + `\n'
    printf 'macs ` + strings.Join(opensshLike.Defaults[MACs], ",") + `\n'
    printf 'hostkeyalgorithms ` + strings.Join(opensshLike.Defaults[HostKey], ",") + `\n' ;;
  *) exit 255 ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, calls
}

// TestOpenSSHReadsQAndG: system implements what ssh -Q lists for each kind
// and its defaults are ssh -G's; a kind whose reply names none of karvi's
// ranked names was not answered and has no entry; each answer is asked
// once per process, the check's -Q alone included.
func TestOpenSSHReadsQAndG(t *testing.T) {
	bin, calls := fakeOpenSSH(t)
	m, _ := OpenSSH(bin, nil)
	for _, k := range []Kind{Kex, Ciphers, MACs} {
		if !reflect.DeepEqual(m.Implemented[k], opensshLike.Implemented[k]) {
			t.Errorf("%s implemented %v", k, m.Implemented[k])
		}
	}
	if _, answered := m.Implemented[HostKey]; answered {
		t.Errorf("a reply naming no host-key algorithm counted as an answer: %v", m.Implemented[HostKey])
	}
	if !reflect.DeepEqual(m.Defaults, opensshLike.Defaults) {
		t.Errorf("defaults %v", m.Defaults)
	}
	if !m.Implements(Kex, "sntrup761x25519-sha512") || m.Implements(Kex, "made-up-kex@example.com") || m.Implements(HostKey, "ssh-ed25519") {
		t.Error("Implements")
	}
	OpenSSH(bin, nil)
	if _, failed := OpenSSHImplemented(bin, nil); len(failed) != 0 {
		t.Fatal(failed)
	}
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(data)), "\n"); len(lines) != 5 {
		t.Fatalf("calls %q, want four -Q and one -G, once each", lines)
	}
}

// TestOpenSSHFailedQueryAskedAgain: a query that fails is not kept: the
// next call asks again, and the answers already kept are not asked again.
// Each call names the queries that failed, -Q before -G.
func TestOpenSSHFailedQueryAskedAgain(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "ssh")
	script := `#!/bin/sh
dir=$(dirname "$0")
echo "$1 $2" >>"$dir/calls"
case "$1 $2" in
  "-Q kex")
    [ -e "$dir/kex-failed" ] || { : >"$dir/kex-failed"; exit 1; }
    printf 'curve25519-sha256\necdh-sha2-nistp256\n' ;;
  "-G -F")
    [ -e "$dir/g-failed" ] || { : >"$dir/g-failed"; exit 255; }
    printf 'ciphers aes128-ctr\n' ;;
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	first, failed := OpenSSH(bin, nil)
	if _, answered := first.Implemented[Kex]; answered || len(first.Defaults) != 0 {
		t.Fatalf("first: %+v", first)
	}
	if len(failed) != 2 || failed[0].Error() != "transport_system_query_failed: "+bin+" -Q kex failed: exit status 1" ||
		failed[1].Error() != "transport_system_query_failed: "+bin+" -G -F none -- example.invalid failed: exit status 255" {
		t.Fatalf("first failed: %v", failed)
	}
	second, again := OpenSSH(bin, nil)
	if !second.Implements(Kex, "curve25519-sha256") || !reflect.DeepEqual(second.Defaults[Ciphers], []string{"aes128-ctr"}) || len(again) != 0 {
		t.Fatalf("second: %+v %v", second, again)
	}
	if _, answered := first.Implemented[Kex]; answered {
		t.Fatal("the first answer changed under its holder")
	}
	OpenSSH(bin, nil)
	data, _ := os.ReadFile(filepath.Join(dir, "calls"))
	text := string(data)
	if strings.Count(text, "-Q kex") != 2 || strings.Count(text, "-G -F") != 2 || strings.Count(text, "-Q cipher") != 1 {
		t.Fatalf("calls:\n%s", text)
	}
}

// TestOpenSSHAbsent: a binary that cannot run implements nothing, and the
// check's question says why.
func TestOpenSSHAbsent(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent")
	m, _ := OpenSSH(absent, nil)
	if len(m.Implemented) != 0 || len(m.Defaults) != 0 || m.Implements(Kex, "curve25519-sha256") {
		t.Fatalf("absent: %+v", m)
	}
	implemented, failed := OpenSSHImplemented(absent, nil)
	err := failed[Kex]
	if len(implemented) != 0 || len(failed) != len(Kinds) || errorcodes.Of(err) != "transport_system_query_failed" || !strings.Contains(err.Error(), absent+" -Q kex failed: ") || !strings.Contains(err.Error(), "no such file or directory") {
		t.Fatalf("absent: %v %v", implemented, failed)
	}
}

// TestOpenSSHQueryFailures: a -Q that exits non-zero or runs past its
// timeout is its kind's failure, naming the command and why, and is not
// kept: the next call asks again. The other kinds' answers stand.
func TestOpenSSHQueryFailures(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "ssh")
	script := `#!/bin/sh
case "$1 $2" in
  "-Q kex") printf 'curve25519-sha256\n' ;;
  "-Q cipher") printf 'aes256-ctr\n' ;;
  "-Q mac") [ -e "${0%/*}/mac-ok" ] && { printf 'hmac-sha1\n'; exit 0; }; echo 'ssh: unknown query' >&2; exit 255 ;;
  "-Q HostKeyAlgorithms") [ -e "${0%/*}/slow" ] && exec sleep 30; printf 'ssh-ed25519\n' ;;
esac
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "slow"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	saved := opensshTimeout
	opensshTimeout = 200 * time.Millisecond
	t.Cleanup(func() { opensshTimeout = saved })
	implemented, failed := OpenSSHImplemented(bin, nil)
	if err := failed[HostKey]; errorcodes.Of(err) != "transport_system_query_failed" || err.Error() != "transport_system_query_failed: "+bin+" -Q HostKeyAlgorithms timed out after 200ms" {
		t.Fatalf("timeout: %v", err)
	}
	if err := failed[MACs]; err == nil || err.Error() != "transport_system_query_failed: "+bin+" -Q mac failed: exit status 255: ssh: unknown query" {
		t.Fatalf("exit: %v", err)
	}
	if len(failed) != 2 || !slices.Contains(implemented[Kex], "curve25519-sha256") || implemented[MACs] != nil || implemented[HostKey] != nil {
		t.Fatalf("answers: %v %v", implemented, failed)
	}
	if err := os.Remove(filepath.Join(dir, "slow")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mac-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if implemented, failed = OpenSSHImplemented(bin, nil); len(failed) != 0 || !slices.Contains(implemented[MACs], "hmac-sha1") || !slices.Contains(implemented[HostKey], "ssh-ed25519") {
		t.Fatalf("asked again: %v %v", implemented, failed)
	}
}

// TestOpenSSHTimeoutLeavesTheChild: a query past its timeout returns soon
// after it, though a child of the binary still holds its output open.
func TestOpenSSHTimeoutLeavesTheChild(t *testing.T) {
	const child = 10 * time.Second
	bin := filepath.Join(t.TempDir(), "ssh")
	script := fmt.Sprintf("#!/bin/sh\n[ \"$1 $2\" = \"-Q kex\" ] && sleep %d\nexit 0\n", int(child.Seconds()))
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	saved := opensshTimeout
	opensshTimeout = 200 * time.Millisecond
	t.Cleanup(func() { opensshTimeout = saved })
	start := time.Now()
	_, failed := OpenSSHImplemented(bin, nil)
	took := time.Since(start)
	if err := failed[Kex]; err == nil || !strings.HasSuffix(err.Error(), bin+" -Q kex timed out after 200ms") {
		t.Fatalf("kex: %v", err)
	}
	if took >= child/2 {
		t.Fatalf("returned after %s: it waited on the child", took)
	}
}

// TestOpenSSHEnvironment: ssh -Q and ssh -G run with env as their whole
// environment, nothing of this process's; each environment is asked on its
// own.
func TestOpenSSHEnvironment(t *testing.T) {
	t.Setenv("KARVI_TEST_DENIED", "dropped")
	dir := t.TempDir()
	bin := filepath.Join(dir, "ssh")
	script := `#!/bin/sh
env >"${0%/*}/env.$1$2.$KARVI_TEST_RUN"
[ "$1 $2" = "-Q kex" ] && printf 'curve25519-sha256\n'
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, run := range []string{"one", "two"} {
		OpenSSH(bin, []string{"KARVI_TEST_RUN=" + run})
		for _, call := range []string{"-Qkex", "-Qmac", "-G-F"} {
			data, err := os.ReadFile(filepath.Join(dir, "env."+call+"."+run))
			if err != nil || strings.Contains(string(data), "KARVI_TEST_DENIED") || !strings.Contains(string(data), "KARVI_TEST_RUN="+run+"\n") {
				t.Fatalf("%s %s: %v\n%s", run, call, err, data)
			}
		}
	}
}

// TestOpenSSHOnThisHost is the one test that reads the host's own OpenSSH:
// every list answered, with defaults, and an offer for each kind.
func TestOpenSSHOnThisHost(t *testing.T) {
	path, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no ssh on this host")
	}
	m, _ := OpenSSH(path, []string{"PATH=" + os.Getenv("PATH")})
	for _, k := range Kinds {
		if _, answered := m.Implemented[k]; !answered || len(m.Defaults[k]) == 0 {
			t.Fatalf("%s: implemented %v defaults %v", k, m.Implemented[k], m.Defaults[k])
		}
	}
	offered, err := Ranked().Offer("system", m.Implements, m.Defaults, nil)
	if err != nil || !slices.Contains(offered[Kex], "curve25519-sha256") || !slices.Contains(offered[Ciphers], "aes256-ctr") {
		t.Fatalf("offered %v %v", offered, err)
	}
	for _, k := range Kinds {
		for _, name := range offered[k] {
			if Prohibited(k, name) {
				t.Fatalf("%s %s offered", k, name)
			}
		}
	}
}
