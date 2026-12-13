package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestEachFollowerSaysTheJobsLastWarningsOnce: a warning of the job's end goes
// on a follower's standard error once, before the display's last line and after
// a resume too, and no follower has it for standard output. job cancel --follow,
// which shows no records, is not told which ones it missed.
func TestEachFollowerSaysTheJobsLastWarningsOnce(t *testing.T) {
	const jobID, warning = "261212-214500-00", "output_directory_moved: the job's folder was moved while it ran\n  was  /a\n  now  /b"
	socket := filepath.Join(testdir.Short(t), "d.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	// Each follow loses its first stream after the start.
	var first atomic.Int64
	go func() {
		for attempt := 1; ; attempt++ {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			var req ipc.Request
			if err := ipc.Read(conn, &req, 1<<20); err == nil {
				reply := func(event string, v any) {
					raw, _ := json.Marshal(v)
					_ = ipc.Write(conn, ipc.Response{IPCSchemaVersion: ipc.SchemaVersion, RequestID: req.RequestID, Event: event, Result: raw}, 1<<20)
				}
				reply("", ipc.FollowStart{JobID: jobID, ArtifactDir: "/a", FirstSequence: first.Load()})
				if attempt%2 == 0 {
					reply(ipc.EventStreamTerminal, ipc.FollowTerminal{Cursor: first.Load() - 1, Outcome: ipc.ActivityOutcome{ActivityID: jobID, JobID: jobID, ArtifactDir: "/a", Summary: records.Summary{FinalStatus: "complete"}, Warnings: []string{warning}}})
				}
			}
			conn.Close()
		}
	}()
	cfg, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: []string{"display.color=never"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rt := DaemonRuntime{Config: cfg, Socket: socket, MaxFrame: 1 << 20}
	for _, format := range []string{"text", "jsonl", "json", "none"} {
		for _, quiet := range []bool{false, true} {
			var shown, stdout, stderr bytes.Buffer
			both := func(b *bytes.Buffer) writerFunc {
				return func(p []byte) (int, error) { shown.Write(p); return b.Write(p) }
			}
			var terminal ipc.FollowTerminal
			first.Store(1)
			if format == "none" { // job cancel --follow
				first.Store(5)
				terminal, err = FollowJobToTerminal(ctx, rt, jobID, "/a", both(&stderr))
			} else {
				terminal, _, err = FollowJobRendering(ctx, CommonOptions{Config: cfg, Quiet: quiet}, rt, jobID, FollowRenderOptions{Format: format}, both(&stdout), both(&stderr))
			}
			if err != nil {
				t.Fatalf("%s: %v (stderr %q)", format, err, stderr.String())
			}
			if stderr.String() != "warning: "+warning+"\n" || strings.Contains(stdout.String(), "output_directory_moved") {
				t.Errorf("%s: standard error %q, standard output %q", format, stderr.String(), stdout.String())
			}
			if format == "text" && !quiet && stdout.Len() == 0 || stdout.Len() > 0 && strings.HasSuffix(shown.String(), stderr.String()) {
				t.Errorf("%s: not before the last line: %q", format, shown.String())
			}
			if terminal.Outcome.Warnings != nil {
				t.Errorf("%s: the caller could print %q again", format, terminal.Outcome.Warnings)
			}
		}
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
