package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/buildinfo"
	"github.com/robert-patrick-texas/karvi/internal/daemon"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/records"
)

// stopFixture emulates a current-schema daemon whose active-job count the test
// controls, recording every lifecycle operation it receives. Drained, it exits
// once it holds no job, as a daemon does (EXAMPLES chapter 57, issue 4): at
// the drain with none, else at finish.
type stopFixture struct {
	active   atomic.Int64
	draining atomic.Bool
	onDrain  func(*stopFixture)
	// build is the build its status names, the client's unless set.
	build string
	// stay keeps it running when drained with no job, as a daemon that
	// does not exit.
	stay atomic.Bool
	// wait is the stop answer's wait in milliseconds, none when zero (a
	// daemon of another build); linger keeps the socket file that long
	// after the stop, its listener closed, as a daemon accounting its jobs.
	wait     atomic.Int64
	linger   atomic.Int64
	listener net.Listener
	mu       sync.Mutex
	ops      []string
	done     chan struct{}

	// follow_job's answer: the start names the
	// fixture's artifact directory, no record follows, and terminal
	// replaces the default cancelled terminal, and the outcome of
	// cancel_job's answer for a finished job.
	terminal *ipc.ActivityOutcome
}

func startStopFixture(t *testing.T, socket string, active int64, onDrain func(*stopFixture)) *stopFixture {
	t.Helper()
	return startStopFixtureBuild(t, socket, active, buildinfo.BuildOrNone(), onDrain)
}

// startStopFixtureBuild is startStopFixture naming build in its status.
func startStopFixtureBuild(t *testing.T, socket string, active int64, build string, onDrain func(*stopFixture)) *stopFixture {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(socket), 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	f := &stopFixture{onDrain: onDrain, build: build, listener: listener, done: make(chan struct{})}
	f.active.Store(active)
	go func() {
		defer close(f.done)
		defer os.Remove(socket)
		defer listener.Close()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			stop := f.serve(conn, socket)
			conn.Close()
			if stop {
				if linger := time.Duration(f.linger.Load()); linger > 0 {
					listener.(*net.UnixListener).SetUnlinkOnClose(false)
					_ = listener.Close()
					time.Sleep(linger)
				}
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-f.done
	})
	return f
}

func (f *stopFixture) serve(conn net.Conn, socket string) bool {
	var req ipc.Request
	if err := ipc.Read(conn, &req, 1<<20); err != nil {
		return false
	}
	reply := func(v any) {
		raw, _ := json.Marshal(v)
		_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Result: raw}, 1<<20)
	}
	status := func() daemon.Status {
		state := "running"
		if f.draining.Load() {
			state = "draining"
		}
		return daemon.Status{IPCSchemaVersion: ipc.SchemaVersion, Status: state, PID: os.Getpid(), UID: os.Geteuid(), Socket: socket, StartedAt: time.Now(), ActiveJobs: f.active.Load(), Version: buildinfo.Version, Commit: buildinfo.Commit, Build: f.build}
	}
	switch req.Operation {
	case "ping", "status":
		reply(status())
	case "drain":
		f.record("drain")
		f.draining.Store(true)
		if f.onDrain != nil {
			f.onDrain(f)
		}
		reply(status())
		return f.active.Load() == 0 && !f.stay.Load()
	case "stop":
		var stop daemon.StopRequest
		_ = json.Unmarshal(req.Payload, &stop)
		f.record("stop:" + stop.Mode)
		if stop.Mode == daemon.StopIfIdle && f.active.Load() > 0 {
			_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Error: &ipc.Error{Code: "daemon_active_jobs", Message: fmt.Sprintf("daemon reports %d active job(s)", f.active.Load())}}, 1<<20)
			return false
		}
		if wait := f.wait.Load(); wait > 0 {
			reply(map[string]any{"stopping": true, "wait": wait})
		} else {
			reply(map[string]any{"stopping": true})
		}
		return true
	case ipc.OpCancelJob:
		// A running job answers cancelling, a finished
		// one terminal; the fixture's unknown ID answers job_unknown.
		var cr ipc.CancelRequest
		_ = json.Unmarshal(req.Payload, &cr)
		f.record("cancel:" + cr.Reason)
		if strings.HasSuffix(cr.JobID, unknownJobSuffix) {
			_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Error: &ipc.Error{Code: "job_unknown", Message: "the daemon holds no job " + cr.JobID}}, 1<<20)
			return false
		}
		res := ipc.CancelResult{JobID: cr.JobID, ArtifactDir: "/tmp/jobs/" + cr.JobID}
		if f.active.Load() > 0 {
			at := time.Date(2026, 9, 15, 17, 0, 0, 0, time.UTC)
			res.State, res.RequestedAt = ipc.CancelStateCancelling, &at
		} else {
			res.State, res.Outcome = ipc.CancelStateTerminal, &ipc.ActivityOutcome{ExitCode: 0, ExitName: "ExitSuccess", ActivityID: cr.JobID, JobID: cr.JobID, Summary: records.Summary{FinalStatus: "complete"}}
			if f.terminal != nil {
				res.Outcome = f.terminal
			}
		}
		reply(res)
	case ipc.OpFollowJob:
		// The start, then the terminal of a cancelled job with the
		// cancellation block; no record.
		var fr ipc.FollowRequest
		_ = json.Unmarshal(req.Payload, &fr)
		f.record("follow")
		if strings.HasSuffix(fr.JobID, unknownJobSuffix) {
			_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Error: &ipc.Error{Code: "job_unknown", Message: "the daemon holds no job " + fr.JobID}}, 1<<20)
			return false
		}
		reply(ipc.FollowStart{JobID: fr.JobID, ArtifactDir: "/tmp/jobs/" + fr.JobID, HighestDurableSequence: fr.Cursor, ResumeCursor: fr.Cursor, FirstSequence: fr.Cursor + 1})
		summary := records.Summary{FinalStatus: "cancel", Cancellation: &records.Cancellation{Reason: "fixture reason", RequestID: "r1"}}
		outcome := ipc.ActivityOutcome{ExitCode: exitcode.ExitCancelled, ExitName: "ExitCancelled", ActivityID: fr.JobID, JobID: fr.JobID, ArtifactDir: "/tmp/jobs/" + fr.JobID, Summary: summary}
		if f.terminal != nil {
			outcome = *f.terminal
		}
		raw, _ := json.Marshal(ipc.FollowTerminal{Cursor: fr.Cursor, Outcome: outcome})
		_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Event: ipc.EventStreamTerminal, Result: raw}, 1<<20)
	}
	return false
}

// unknownJobSuffix marks a job ID the fixture does not hold.
const unknownJobSuffix = "zz"

// finish ends the fixture's jobs: drained, it exits.
func (f *stopFixture) finish() {
	f.active.Store(0)
	if f.draining.Load() {
		_ = f.listener.Close()
	}
}

func (f *stopFixture) record(op string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ops = append(f.ops, op)
}

func (f *stopFixture) operations() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.ops, ",")
}

func TestDaemonStopOptionsAreMutuallyExclusive(t *testing.T) {
	for _, args := range [][]string{
		{"daemon", "stop", "--grace", "--force"},
		{"daemon", "stop", "--grace", "--after=1s"},
		{"daemon", "restart", "--after=1s", "--force"},
		{"daemon", "stop", "--after=0s"},
	} {
		t.Run(strings.Join(args[1:], "_"), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := Main(args, strings.NewReader(""), &stdout, &stderr); got != exitcode.ExitUsageError {
				t.Fatalf("exit=%d stderr=%q", got, stderr.String())
			}
		})
	}
}

func TestDaemonStopWithoutOptionRefusesActiveJobs(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 1, nil)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g), app.IO{Stdout: &stdout, Stderr: &stderr}); got != exitcode.ExitJobRejected {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	for _, want := range []string{"daemon_active_jobs", "1 active job", "--grace", "--after", "--force"} {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("stderr=%q missing %q", stderr.String(), want)
		}
	}
	if !strings.Contains(f.operations(), "stop:if_idle") {
		t.Fatalf("operations=%q", f.operations())
	}
	if _, err := os.Stat(socket); err != nil {
		t.Fatalf("refused stop removed the daemon socket: %v", err)
	}
}

func TestDaemonStopWithoutOptionSendsTheModeToAnotherBuild(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixtureBuild(t, socket, 1, otherBuild, nil)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g), app.IO{Stdout: &stdout, Stderr: &stderr}); got != exitcode.ExitJobRejected {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	// A daemon of the client's schema refuses the stop itself, whatever its
	// build.
	if ops := f.operations(); ops != "stop:if_idle" || !strings.Contains(stderr.String(), "daemon_active_jobs") {
		t.Fatalf("operations=%q stderr=%q", ops, stderr.String())
	}
}

func TestDaemonStopForceSendsTheModeToAnotherBuild(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixtureBuild(t, socket, 1, otherBuild, nil)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g, "--force"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != 0 {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	if ops := f.operations(); ops != "stop:force" {
		t.Fatalf("operations=%q, want stop:force", ops)
	}
}

// The waiting options (EXAMPLES chapter 57, issue 4): --grace drains the
// daemon, of any build, and waits for it to exit after its last job, sending
// no stop; --after drains, waits up to its limit, and forces; an interrupt
// ends the wait alone.

func TestDaemonStopGraceDrainsAndWaitsForTheExit(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 1, func(f *stopFixture) {
		go func() { time.Sleep(300 * time.Millisecond); f.finish() }()
	})
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g, "--grace"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != 0 {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	if ops := f.operations(); ops != "drain" {
		t.Fatalf("operations=%q, want the drain alone", ops)
	}
	if stderr.String() != "daemon draining: 1 job running; waiting for it to exit\n" {
		t.Fatalf("stderr=%q", stderr.String())
	}
	if _, err := os.Stat(socket); !os.IsNotExist(err) || stdout.String() != "daemon stopped\n" {
		t.Fatalf("socket: %v; stdout=%q", err, stdout.String())
	}
}

func TestDaemonStopGraceDrainsAnotherBuild(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixtureBuild(t, socket, 0, otherBuild, nil)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g, "--grace"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != 0 {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	// A daemon holding no job exits at once: no line before the wait.
	if ops := f.operations(); ops != "drain" || !strings.HasPrefix(stdout.String(), "daemon stopped (version=") || stderr.Len() != 0 {
		t.Fatalf("operations=%q stdout=%q stderr=%q", ops, stdout.String(), stderr.String())
	}
}

func TestDaemonStopAfterForcesWhenLimitElapses(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 1, nil)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(context.Background(), stopInvocation(t, g, "--after=300ms"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != 0 {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	if stderr.String() != "daemon draining: 1 job running; waiting up to 300ms, then forcing\ndaemon still reports 1 active job(s) after 300ms; forcing stop\n" {
		t.Fatalf("stderr=%q", stderr.String())
	}
	if ops := f.operations(); ops != "drain,stop:force" {
		t.Fatalf("operations=%q, want drain then stop:force", ops)
	}
}

func TestDaemonStopGraceInterruptEndsTheWaitAlone(t *testing.T) {
	_, g, socket := daemonTestRuntime(t)
	f := startStopFixture(t, socket, 1, nil)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(300*time.Millisecond, cancel)
	var stdout, stderr bytes.Buffer
	if got := daemonStop(ctx, stopInvocation(t, g, "--grace"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != exitcode.ExitCancelled {
		t.Fatalf("exit=%d stderr=%q", got, stderr.String())
	}
	if !strings.Contains(stderr.String(), "daemon_stop_wait_interrupted: stopped waiting; the daemon finishes its jobs and exits") || !f.draining.Load() {
		t.Fatalf("stderr=%q draining=%t", stderr.String(), f.draining.Load())
	}
	if ops := f.operations(); ops != "drain" {
		t.Fatalf("operations=%q, want the drain alone", ops)
	}
}

// TestDaemonStopGraceAgainNamesTheDrainBefore: an operator back after a
// broken wait drains again; the line says the daemon was draining before, and
// --quiet leaves it out.
func TestDaemonStopGraceAgainNamesTheDrainBefore(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		t.Run(fmt.Sprintf("quiet=%t", quiet), func(t *testing.T) {
			_, g, socket := daemonTestRuntime(t)
			g.quiet = quiet
			f := startStopFixture(t, socket, 2, func(f *stopFixture) {
				go func() { time.Sleep(200 * time.Millisecond); f.finish() }()
			})
			f.draining.Store(true)
			var stdout, stderr bytes.Buffer
			if got := daemonStop(context.Background(), stopInvocation(t, g, "--grace"), app.IO{Stdout: &stdout, Stderr: &stderr}); got != 0 {
				t.Fatalf("exit=%d stderr=%q", got, stderr.String())
			}
			want := "daemon already draining: 2 jobs running; waiting for it to exit\n"
			if quiet {
				want = ""
			}
			if stderr.String() != want {
				t.Fatalf("stderr=%q, want %q", stderr.String(), want)
			}
		})
	}
}

// otherBuild is a build no test binary has.
const otherBuild = "9Au3WHU839F5xE-67H93"

// stopInvocation parses "daemon stop" with args and attaches the fixture's
// global options.
func stopInvocation(t *testing.T, g globalOptions, args ...string) *Invocation {
	t.Helper()
	inv, err := Parse(append([]string{"daemon", "stop"}, args...))
	if err != nil {
		t.Fatal(err)
	}
	inv.Global = g
	return inv
}

// TestTheStopWaitEndsAtThePidsExit: the stopped daemon's socket path taken
// at once by a daemon started while it stopped (its lifetime lock, EXAMPLES
// chapter 108) still ends the wait, the stopped pid gone; a pid still alive
// with a socket there waits to the bound.
func TestTheStopWaitEndsAtThePidsExit(t *testing.T) {
	socket := filepath.Join(testsocket.Dir(t), "d.sock")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := waitStopped(ctx, socket, gone.Process.Pid); err != nil {
		t.Fatalf("the wait for an exited pid = %v", err)
	}
	short, cancelShort := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelShort()
	if err := waitStopped(short, socket, os.Getpid()); errorcodes.Of(err) != "daemon_stop_timeout" {
		t.Fatalf("the wait for a live pid = %v", err)
	}
}

// TestDaemonStopWaitsAsLongAsTheDaemonSays: the stop's answer names the
// daemon's wait, and the client waits start-timeout plus it, not plus its
// own forced-grace (EXAMPLES chapter 108). At start-timeout 1s: a daemon
// naming 1.5 s that keeps its socket 2 s is waited for at forced-grace 0;
// one naming none, a build from before the field, keeps the client's own
// bound, start-timeout plus its forced-grace: at 0 it times out at 1 s, at
// 2 it waits the 2 s out.
func TestDaemonStopWaitsAsLongAsTheDaemonSays(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, c := range []struct {
		name  string
		wait  int64
		grace string
		exit  int
	}{{"named", 1500, "0", 0}, {"none", 0, "0", exitcode.ExitShutdownIncomplete}, {"none-own-grace", 0, "2", 0}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, g, socket := parallelTestRuntime(t)
			g.sets = append(g.sets, `daemon.start-timeout="1s"`, "daemon.forced-grace-seconds="+c.grace)
			f := startStopFixture(t, socket, 1, nil)
			f.wait.Store(c.wait)
			f.linger.Store(int64(2 * time.Second))
			var stdout, stderr bytes.Buffer
			began := time.Now()
			got := daemonStop(context.Background(), stopInvocation(t, g, "--force"), app.IO{Stdout: &stdout, Stderr: &stderr})
			elapsed := time.Since(began)
			if got != c.exit {
				t.Fatalf("exit=%d after %v stderr=%q", got, elapsed, stderr.String())
			}
			if c.exit == 0 && (stdout.String() != "daemon stopped\n" || elapsed < 1900*time.Millisecond) {
				t.Fatalf("stdout=%q after %v", stdout.String(), elapsed)
			}
			if c.exit != 0 && (!strings.Contains(stderr.String(), "daemon_stop_timeout") || elapsed > 1400*time.Millisecond) {
				t.Fatalf("stderr=%q after %v", stderr.String(), elapsed)
			}
		})
	}
}
