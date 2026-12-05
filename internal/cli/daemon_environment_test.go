package cli

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/canary"
	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
	"github.com/robert-patrick-texas/karvi/internal/daemon"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// hangingDaemonMarker is a file in the daemon's TMPDIR that makes the daemon
// TestMain serves hang at its start.
const hangingDaemonMarker = "karvi-test-daemon-hangs"

// TestMain lets the test binary serve as the daemon the launcher spawns:
// ensureDaemon starts os.Executable() with "daemon serve" last on the
// command line, and this binary then runs the real command.
func TestMain(m *testing.M) {
	// Off the host first (osutiltest.Isolate): no test consults the host's
	// shared roots, and every activity a test starts writes its scoreboard
	// under a directory of this run; the daemon this binary serves
	// inherits the variable and the
	// same guard, since it runs this TestMain too, and removes the scratch
	// root its guard made when it ends.
	serving := len(os.Args) >= 3 && os.Args[len(os.Args)-2] == "daemon" && os.Args[len(os.Args)-1] == "serve"
	if serving {
		// The launcher passes the KARVI__ variables but not the tests'
		// prefix (testdir.Variable); the scoreboard folder that this
		// binary's first process made (osutiltest.Isolate) begins with it.
		// Only that folder's own form counts: a prefix that testdir.Check
		// accepts, "scoreboards.", and digits. Any other name leaves the
		// default.
		if p, rest, ok := strings.Cut(filepath.Base(os.Getenv("KARVI__SCOREBOARDS")), "scoreboards."); ok {
			_, refusal := testdir.Check(p)
			if _, err := strconv.ParseUint(rest, 10, 64); p != "" && refusal == "" && err == nil {
				os.Setenv(testdir.Variable, p)
			}
		}
		if _, err := os.Stat(filepath.Join(os.TempDir(), hangingDaemonMarker)); err == nil {
			// A daemon that neither answers nor ends, until its launcher
			// kills it; a minute at the most. Before the guard below, whose
			// scratch root a killed process would leave.
			time.Sleep(time.Minute)
			os.Exit(1)
		}
	}
	done := osutiltest.Isolate()
	if serving {
		code := Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
		done()
		os.Exit(code)
	}
	code := m.Run()
	done()
	os.Exit(code)
}

// TestEnsureDaemonPassesOnlyTheAllowList: the
// real launcher spawns the daemon with a canary in this process's
// environment, and the child's process carries no canary while a KARVI__
// variable and an allow-listed name survive.
func TestEnsureDaemonPassesOnlyTheAllowList(t *testing.T) {
	base, g, socket := daemonTestRuntime(t)
	_ = base
	seed := canarytest.Seed(t)
	t.Setenv("NETPASS", seed.Raw)
	t.Setenv("NETENABLE", seed.Raw)
	t.Setenv("NETSUDO", seed.Raw)
	t.Setenv("KARVI__DISPLAY__COLOR", "never")
	t.Setenv("TERM", "xterm-canary")
	t.Setenv("TZ", "UTC")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var stderr bytes.Buffer
	rt, err := ensureTestDaemon(ctx, g, &stderr)
	if err != nil {
		t.Fatalf("ensureDaemon: %v (stderr %q)", err, stderr.String())
	}
	defer func() {
		sctx, scancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer scancel()
		_, _ = daemon.StopCompatible(sctx, socket, rt.MaxFrame, daemon.StopForce)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(socket); os.IsNotExist(err) {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
	probe, err := daemon.Probe(ctx, socket, rt.MaxFrame)
	if err != nil {
		t.Fatal(err)
	}
	pid := probe.Status.PID
	if pid <= 0 || pid == os.Getpid() {
		t.Fatalf("daemon pid %d", pid)
	}
	hits, err := canary.ScanProcess(pid, seed)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("the daemon process carries the canary: %v", hits)
	}
	environ, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/environ")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, kv := range strings.Split(strings.TrimRight(string(environ), "\x00"), "\x00") {
		name, value, _ := strings.Cut(kv, "=")
		names[name] = value
	}
	for _, absent := range []string{"NETPASS", "NETENABLE", "NETSUDO"} {
		if _, ok := names[absent]; ok {
			t.Errorf("%s reached the daemon", absent)
		}
	}
	for name, want := range map[string]string{"KARVI__DISPLAY__COLOR": "never", "TERM": "xterm-canary", "TZ": "UTC"} {
		if names[name] != want {
			t.Errorf("%s=%q in the daemon, want %q", name, names[name], want)
		}
	}
	if _, ok := names["PATH"]; !ok {
		t.Error("PATH did not reach the daemon")
	}
	t.Logf("daemon pid %d: %d variables, no canary; KARVI__DISPLAY__COLOR, TERM, TZ, PATH present", pid, len(names))
}

// TestSecretVariableNotice: daemon serve writes one
// daemon_environment_secret_variable notice for each built-in credential
// variable in its own environment, NETSUDO among them, naming the variable
// and never its value; an unset one has none.
func TestSecretVariableNotice(t *testing.T) {
	t.Setenv("NETUSER", "jsmith")
	t.Setenv("NETPASS", "S3cret-pass")
	t.Setenv("NETSUDO", "S3cret-sudo")
	os.Unsetenv("NETENABLE")
	var b bytes.Buffer
	secretVariableNotice(slog.New(slog.NewTextHandler(&b, nil)))
	got := b.String()
	for _, name := range []string{"NETUSER", "NETPASS", "NETSUDO"} {
		if !strings.Contains(got, "daemon_environment_secret_variable: "+name+" is set") {
			t.Errorf("no notice for %s: %s", name, got)
		}
	}
	if strings.Contains(got, "NETENABLE") || strings.Count(got, "daemon_environment_secret_variable") != 3 {
		t.Errorf("notices: %s", got)
	}
	for _, value := range []string{"jsmith", "S3cret-pass", "S3cret-sudo"} {
		if strings.Contains(got, value) {
			t.Errorf("a notice holds the value %q: %s", value, got)
		}
	}
}
