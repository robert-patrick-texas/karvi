package jobexec

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/robert-patrick-texas/karvi/dispatch"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/audit"
	"github.com/robert-patrick-texas/karvi/internal/buildinfo"
	"github.com/robert-patrick-texas/karvi/internal/capacity"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/icmpgate"
	"github.com/robert-patrick-texas/karvi/internal/metrics"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/output"
	"github.com/robert-patrick-texas/karvi/internal/scoreboard"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
	"github.com/robert-patrick-texas/karvi/platform"
	"github.com/robert-patrick-texas/karvi/records"
)

// Run executes the plan and writes every durable artifact of the job. It
// returns the safe activity result; the exit code follows the dispatch
// summary and the output state as before.
func Run(ctx context.Context, req Request, streams IO) (result ActivityResult) {
	if streams.Stdout == nil {
		streams.Stdout = io.Discard
	}
	if streams.Stderr == nil {
		streams.Stderr = io.Discard
	}
	plan := req.Plan
	if len(plan.Targets) == 0 || plan.CommandCount() == 0 {
		return FailedResult("activity_scope_empty", fmt.Errorf("at least one device and one command are required"))
	}
	if err := plan.Verify(); err != nil {
		return FailedResult("plan_digest_mismatch", err)
	}
	cpuProfile := osutil.ApplyGOMAXPROCS()
	if cpuProfile.PreviousGOMAXPROCS != cpuProfile.GOMAXPROCS && !req.Quiet {
		WriteWarning(streams.Stderr, req.Config, fmt.Sprintf("adjusted GOMAXPROCS from %d to effective CPU count %d", cpuProfile.PreviousGOMAXPROCS, cpuProfile.GOMAXPROCS))
	}
	now := time.Now()
	// The ID its client claimed; a job's ID is its activity's, a cmd's as a
	// run's.
	id := req.ActivityID
	if id == "" {
		return FailedResult("activity_id_generation_failed", errorcodes.Errorf("activity_id_generation_failed", "the request names no activity ID"))
	}
	result = ActivityResult{ActivityID: id, JobID: id}
	cfg := req.Config
	// The gathered display's progress line at a terminal (progress.go):
	// standard error is its writer for the whole job, so every line the job
	// writes there (a warning, a debug line, a host-key line) erases it and
	// draws it again after; it is drawn once the display gathers
	// (gatherFrom), and erased at the display's end or the job's.
	var progress *ProgressLine
	if !req.Daemon && cfg.Bool(gatherKey(req.ActivityType)) && ShowsProgress(streams.Stderr, req.Quiet) {
		progress = NewProgressLine(streams.Stderr, DisplayLineStyle(cfg, DisplayDestination(streams.Stderr)), len(plan.Targets))
		streams.Stderr = progress
		defer progress.Stop()
	}
	// The ICMP gate's capability, once per live job and before anything is
	// written: an enabled gate with no
	// allowed method refuses the job here, so a daemon commit is refused
	// with the code and no device sees one misleading error per target. An
	// exercise reports the capability instead.
	var pinger icmpgate.Pinger
	if cfg.Bool("network.ping-targets") && req.Mode != executionplan.ModeExercise {
		capability := icmpgate.Detect(icmpgate.Options{Socket: cfg.Bool("network.ping-socket"), System: cfg.Bool("network.ping-system")})
		if !capability.Available {
			return FailedResult("icmp_capability_unavailable", errorcodes.Errorf("icmp_capability_unavailable", "the ICMP gate is enabled but %s", capability.Reason))
		}
		pinger = capability.Pinger()
	}
	base, err := osutil.ResolveBaseDir(cfg.String("basedir"), req.Operator.Home, req.Operator.Username)
	if err != nil {
		return FailedResult("base_directory_unavailable", err)
	}
	directoryMode := osutil.DirectoryMode(cfg.String("output.directory-mode"))
	if err := osutil.EnsureStateTree(base, req.Operator.UID, directoryMode); err != nil {
		return FailedResult("state_tree_create_failed", err)
	}
	scratch, err := osutil.ResolveScratch(cfg.String("tempdir"), base, req.Operator.Home, req.Operator.Username, req.Operator.UID)
	if err != nil {
		return FailedResult("scratch_directory_unavailable", err)
	}
	// The spool directory: resolved at
	// admission, so a job that cannot spool fails here, before any device
	// is touched. It is never the scratch directory above: tempdir's chain
	// prefers a tmpfs by design, and a spool must cost disk. The sweep and
	// the free-space rule follow once the job's width is known (below).
	spoolDir, err := osutil.ResolveSpoolDir(cfg.String("spooldir"), req.Operator.Home, req.Operator.UID)
	if err != nil {
		return FailedResult("spool_directory_unavailable", err)
	}
	controlRoot, err := osutil.ControlPathRoot(cfg.String("ssh.control-path-root"), base, req.Operator.Home, req.Operator.Username, req.Operator.UID)
	if err != nil {
		return FailedResult("control_path_root_unavailable", err)
	}
	// The trust store's path, as each session resolves it: a path that
	// cannot be resolved, or whose folder would be a place setup shared
	// makes, refuses the job here rather than each device.
	if _, err := hostkey.StorePath(cfg.String("ssh.known-hosts-file"), req.Operator.Home, base); err != nil {
		return FailedResult("host_key_trust_store_unavailable", err)
	}
	location, err := display.Location(cfg.String("timezone"))
	if err != nil {
		return FailedResult("config_display_timestamp_invalid", err)
	}
	// The text files' header time is display.timestamp in that zone, as the
	// display's own lines are; both keys were
	// validated at load, so this cannot fail on a loaded configuration.
	formatter, err := display.NewFormatter(cfg.String("display.timestamp"), cfg.String("timezone"))
	if err != nil {
		return FailedResult("config_display_timestamp_invalid", err)
	}
	// The invocation decides the job's files on every path: the plan
	// carries its output.root resolved, its
	// output.files switches, and output.persist-command. The keys that
	// describe this host's disk (directory-mode, fsync, the space preflight)
	// are read from the configuration here, the daemon's on its path.
	// The directory is the one the client reserved under the day folder of
	// the ID's own stamp, so it is derived from
	// the ID and not from this clock: a job accepted across midnight or
	// stamped in another process still lands where its ID says.
	stamped, err := osutil.JobIDTime(id, location)
	if err != nil {
		return FailedResult("job_request_malformed", err)
	}
	artifact := osutil.JobDirectory(plan.Output.Root, id, stamped, location)
	// output.persist-command=false (`--nof`): the activity runs
	// and displays, and no job folder and no output file is created. The
	// store skips every file and is otherwise the same, so the records are
	// validated, counted, and rendered from memory as they always are, and
	// on the daemon's path they reach the follower over the socket. The
	// audit log and the scoreboard are not the job's output files and stay
	// as configured.
	skip := output.SkippedFiles(cfg, plan.Output.Crun())
	// shownArtifact is the footer's <artifacts>: the folder, or "none", so
	// that the line does not end in a bare "artifacts=" that reads as a
	// fault. The result's ArtifactDir is empty: there is no folder.
	shownArtifact := artifact
	// Every file skipped, by --nof or output.persist-command = false, is one
	// case: no folder, so none is named.
	if skip == output.AllFiles {
		// An exercise's report is a file in the job folder: a job that keeps
		// none is refused before anything of it is written, as the client
		// refuses it.
		if req.Mode == executionplan.ModeExercise {
			return FailedResult("run_mode_conflict", errorcodes.Errorf("run_mode_conflict", "output.persist-command = false: the exercise report is a file in the job folder"))
		}
		artifact, shownArtifact = "", "none"
	}
	// Built before the job is accepted, since it refuses a border that cannot
	// be rendered: a load refuses one too, but a daemon's job runs under its
	// plan's configuration block.
	renderer, err := newRecordRenderer(streams.Stdout, plan.Output.Format, cfg, req.Quiet, req.Debug, id, shownArtifact, req.ActivityType, plan.Output.Echo, plan.Output.DynamicBorder, plan.Output.NoBorder)
	if err != nil {
		return FailedResult("config_display_border_invalid", err)
	}
	result.ArtifactDir = artifact
	// A job refused before its acceptance leaves no trace: its files go once
	// the store is closed, and its scoreboard (below); the client then
	// releases the empty folder.
	refused := true
	// The job's folder, held to the job's end: every file of the job goes
	// through it, whatever its path leads to by then.
	var claimed osutil.Folder
	if artifact != "" {
		// The reserved directory is claimed empty; one
		// holding another job's files refuses this job before a byte is
		// written.
		if claimed, err = osutil.ClaimJobDirectory(artifact, directoryMode); err != nil {
			return FailedResult("output_directory_in_use", err)
		}
		defer func() {
			if refused {
				osutil.ClearJobDirectory(claimed, os.Geteuid())
			}
			claimed.Close()
		}()
	}
	warn := func(msg string) { WriteWarning(streams.Stderr, req.Config, msg) }
	// A crun's directory is checked once, before any device is contacted,
	// with the runner's crun.directory-mode for a missing one.
	var collection *output.CollectionOptions
	if c := plan.Output.Collection; c != nil {
		if err := osutil.EnsureCollectionDirectory(c.Directory, osutil.DirectoryMode(cfg.String("crun.directory-mode"))); err != nil {
			return FailedResult("crun_directory_not_writable", err)
		}
		collection = &output.CollectionOptions{Directory: c.Directory, FileMode: osutil.FileMode(cfg.String("crun.file-mode")), Filters: plan.PlatformFilters, Suffix: c.Suffix}
		if cfg.Bool("crun.mask") {
			collection.Masks = plan.PlatformMasks
		}
	}
	debug := DebugLogger(req.Debug, cfg, streams.Stderr)
	serverLimit := cfg.Int("dispatch.server-max-inflight")
	cpu := osutil.EffectiveCPU()
	if serverLimit == 0 {
		serverLimit = minInt(256, maxInt(32, 8*cpu.EffectiveCPUs))
	}
	// logEvent carries an operational event off the client's standard
	// error: into the daemon's log when the daemon runs the job, else onto
	// the debug stream in process.
	logEvent := func(level slog.Level, code, msg string) {
		if req.Logger != nil {
			req.Logger.Log(ctx, level, msg, slog.String("code", code), slog.String("job_id", id))
			return
		}
		debug(code + ": " + msg)
	}
	// The daemon's job has no standard error: each of its warnings goes to
	// the daemon's log, and to the client with the receipt or the refusal
	// (admissionWarnings) or, where its devices give it, with the outcome
	// (kept).
	var admissionWarnings []string
	defer func() {
		if refused && req.Daemon {
			result.Warnings = admissionWarnings
		}
	}()
	var kept keptWarnings
	warnAtStart := func(code string) func(string) {
		if !req.Daemon {
			return warn
		}
		return func(msg string) {
			logEvent(slog.LevelWarn, code, msg)
			admissionWarnings = append(admissionWarnings, msg)
		}
	}
	warnOfDevice := warn
	if req.Daemon {
		warnOfDevice = func(msg string) {
			code, _, _ := strings.Cut(msg, ":")
			logEvent(slog.LevelWarn, code, msg)
			kept.add(msg)
		}
	}
	// The spool directory's sweep, then the one free-space check of
	// admission:
	// the places this job writes, grouped by volume and read once each
	// under `freecheck`. The output root asks its finished size (the device
	// estimate for each of its copies), a crun's collection directory one
	// copy, the spool directory the width in flight × the command limit, and
	// every volume the floor once. The width the job would run at is the
	// smaller of its workers (the wave's maximum, or 1 for a serial job),
	// the server's cap, and its device count; `auto` narrows that width to
	// what fits above the fixed terms and says so; `never` reads nothing.
	// The dispatch settings the job runs under take the narrowed width; the
	// plan and its manifest stay as committed.
	output.SweepSpools(spoolDir, func(name string) {
		logEvent(slog.LevelInfo, "spool_abandoned_removed", "removed the abandoned spool "+filepath.Join(spoolDir, name))
	})
	osutil.SweepControlSockets(controlRoot, func(name string) {
		logEvent(slog.LevelInfo, "control_socket_abandoned_removed", "removed the abandoned control socket "+filepath.Join(controlRoot, name))
	})
	osutil.SweepScratch(scratch, func(name string) {
		logEvent(slog.LevelInfo, "scratch_abandoned_removed", "removed the abandoned scratch file "+filepath.Join(scratch, name))
	})
	dispatchSettings := plan.Dispatch
	expected, multiplier := cfg.Int64("output.expected-bytes-per-device"), cfg.Float("output.reserve-multiplier")
	var places []output.Place
	if artifact != "" {
		places = append(places, output.Place{Path: artifact, Need: output.FinishedSize(expected, len(plan.Targets), skip.OutputCopies(), multiplier)})
	}
	if collection != nil {
		places = append(places, output.Place{Path: collection.Directory, Need: output.FinishedSize(expected, len(plan.Targets), 1, multiplier)})
	}
	places = append(places, output.Place{Path: spoolDir, Spool: true})
	freecheck := cfg.String("freecheck")
	limit, declared := plan.LargestCommandLimit(cfg.Int64("output.max-command-bytes"))
	admission, err := output.Preflight{Check: freecheck, Floor: cfg.Int64("output.min-free-bytes-after-job"), Places: places, Limit: limit, Declared: declared, Width: jobWidth(dispatchSettings, serverLimit, len(plan.Targets))}.Run()
	if err != nil {
		return FailedResult("output_preflight_space", err)
	}
	// The in-process job prints the admission warnings here. The job's
	// host-key policy is the configuration it runs under, its invocation's on
	// every path: under insecure it is said once for the job, not at every
	// connection.
	if cfg.String("ssh.host-key-policy") == "insecure" {
		logEvent(slog.LevelWarn, PolicyInsecureCode, PolicyInsecureWarning())
		admissionWarnings = append(admissionWarnings, PolicyInsecureWarning())
	}
	if admission.Warning != "" {
		logEvent(slog.LevelWarn, "spool_width_narrowed", admission.Warning)
		admissionWarnings = append(admissionWarnings, admission.Warning)
		dispatchSettings = narrowDispatch(dispatchSettings, admission.Width)
	}
	if streams.Stderr != nil {
		WriteAdmissionWarnings(streams.Stderr, cfg, admissionWarnings)
	}
	debug(fmt.Sprintf("spooldir=%s freecheck=%s volumes=%d width=%d", spoolDir, freecheck, admission.Volumes, admission.Width))
	// The store opens the job's files only once every volume has passed
	// (a failed preflight leaves the reserved folder empty, as the
	// reservation left it).
	store, err := output.Create(output.Options{
		// The daemon's followers take each record's notice from the store,
		// in sequence.
		Warn: warnOfDevice, Skip: skip, OnDurable: req.OnDurable, Timestamp: formatter.Timestamp,
		Folder: claimed, ID: id, CropNames: cfg.Bool("output.crop-to-dot"), Collection: collection, DirectoryMode: directoryMode, Fsync: cfg.Bool("output.fsync-command-records"),
		MaxJobBytes: cfg.Int64("output.max-job-bytes"),
	})
	if err != nil {
		return FailedResult("output_store_create_failed", err)
	}
	defer store.Close()
	if err := store.WriteCommands(&plan); err != nil {
		return FailedResult("output_commands_write_failed", err)
	}
	auditSink, err := audit.New(cfg, req.Operator.Home)
	if err != nil {
		return FailedResult("audit_sink_open_failed", err)
	}
	defer auditSink.Close()
	masks, err := jobMasks(plan.PlatformMasks)
	if err != nil {
		return FailedResult("execution_plan_invalid", err)
	}
	auditSink.SetMasks(masks)
	debug(fmt.Sprintf("activity=%s activity_id=%s plan_id=%s plan_digest=%s config_digest=%s config_sources=%q", req.ActivityType, id, plan.PlanID, plan.PlanDigest, cfg.Digest, strings.Join(cfg.Sources, ",")))
	capManager, err := capacity.New(cfg.String("sessions.shared-capacity-root"), req.Operator.Home, base, id, serverLimit, warnAtStart("capacity_root_unusable"))
	if err != nil {
		return FailedResult("shared_capacity_unavailable", err)
	}
	capManager.PollMin = cfg.Duration("dispatch.admission-poll-min")
	capManager.PollMax = cfg.Duration("dispatch.admission-poll-max")
	sampler := metrics.New(id, cfg.Duration("metrics.process-sample-interval"), cfg.Duration("dispatch.wave-cpu-half-life"), cfg.Int("dispatch.wave-cpu-warmup-samples"), cfg.Float("dispatch.wave-cpu-threshold-percent"), cfg.Float("dispatch.wave-cpu-target-zone-percent"))
	sampler.Start(ctx)
	scoreboardWriter, err := scoreboard.NewWriter(cfg.String("scoreboards"), req.Operator.Home, base, cfg.Bool("watch.enabled"), warnAtStart("scoreboard_root_invalid"))
	if err != nil {
		return FailedResult("scoreboard_directory_unavailable", err)
	}
	// The activity's ID was claimed by its client before the draft.
	scoreboardWriter.Use(id)
	defer func() {
		if refused {
			_ = scoreboardWriter.Remove()
		}
	}()
	producer := producerInfo()
	// The scoreboard's schema 2 state: the
	// targets with their states, the inputs and the commands from the plan,
	// the metrics and the collection counts from the store at each write.
	// The scoreboard's first width is the one the job starts at (one for
	// serial, the pool, the wave's start), after any narrowing above.
	board := newScoreboardState(req, id, now, producer, store, buildPlan(cfg, req.ActivityType, dispatchSettings, nil).StartWidth())
	initial := board.snapshot()
	if err := scoreboardWriter.Write(initial); err != nil {
		return FailedResult("scoreboard_write_failed", err)
	}
	if err := store.WriteManifest(buildManifest(req, id, now)); err != nil {
		return FailedResult("output_manifest_write_failed", err)
	}
	// The summary at acceptance names the job's devices; the end writes it
	// whole again with the result.
	accepted := acceptedSummary(req, store.Paths(), id, now)
	if err := store.WriteSummary(accepted); err != nil {
		return FailedResult("output_summary_write_failed", err)
	}
	if err := writeActivityAudit(auditSink, req, id, "start", "", 0, ""); err != nil {
		failed := FailedResult("audit_write_failed", err)
		// One sink may have taken the start: it gets the end too.
		_ = writeActivityAudit(auditSink, req, id, "end", "error", failed.ExitCode, failed.Error)
		return failed
	}
	refused = false
	// warnMoved looks at the job's path once, after the job's last file: where
	// it no longer leads to the folder, the operator is told. The exit stays.
	warnMoved := func() []string {
		if artifact == "" {
			return nil
		}
		now, moved := claimed.Moved()
		if !moved {
			return nil
		}
		text := fmt.Sprintf("output_directory_moved: the job's folder was moved while it ran\n  was  %s", termtext.Visible(artifact))
		if now != "" {
			text += "\n  now  " + termtext.Visible(now)
		}
		logEvent(slog.LevelWarn, "output_directory_moved", strings.ReplaceAll(text, "\n ", ";"))
		warn(text)
		return []string{text}
	}
	if req.OnAccepted != nil {
		req.OnAccepted(artifact, store.CommandsReader(), admissionWarnings)
	}
	if req.Mode == executionplan.ModeExercise {
		// The exercise branch: everything above is
		// the accepted job; nothing below it is built.
		result := runExercise(ctx, req, exerciseState{id: id, folder: claimed, started: now, accepted: accepted, store: store, auditSink: auditSink, scoreboardWriter: scoreboardWriter, initial: initial, capManager: capManager, sampler: sampler, base: base})
		result.Warnings = warnMoved()
		return result
	}
	// The daemon's job has no reader of its standard output: the renderer
	// keeps the counts and formats nothing.
	renderer.daemon = req.Daemon
	renderer.live = req.Live
	// The gathered display (display.run.gather, a command's
	// display.command.gather), read back at the end from the job's
	// commands.jsonl through the file the store holds open, checked at its
	// creation as the store's own (CommandsReader), never by its name, where
	// a member of a group's job folder may have put another file: none where
	// the job keeps no such file (--nof, output.files.commands-jsonl false),
	// which shows today's display, nor where the display goes nowhere
	// (Unshown); gatherFrom refuses another format, the daemon, and --live.
	// The read-back takes the file from the store when it reads
	// (endGathered, before the store's close below) and closes it; a
	// display that never reads it back (gatherFrom refusing, no answer to
	// show, an error or an interrupt first) leaves it with the store, whose
	// Close closes it before Run returns. The error below, the file handed
	// over before the read-back, cannot be reached: in process nothing else
	// takes it, and the daemon, which takes it first (OnAccepted), never
	// reads back. The invocation's interrupt (ctx, its signals alone in
	// process) stops the display at once: a Ctrl-C while the job runs
	// cancels the job and shows nothing gathered, one during the read-back
	// stops it; the job's end, exit 113, and the footer follow.
	if store.Paths().CommandsJSONL != "" && !req.Unshown && cfg.Bool(gatherKey(req.ActivityType)) {
		renderer.gatherFrom(func() (*os.File, error) {
			if commands := store.CommandsReader(); commands != nil {
				return commands, nil
			}
			return nil, errorcodes.Errorf("run_output_records_unreadable", "%s was handed over before the read-back", store.Paths().CommandsJSONL)
		}, ctx.Done(), progress)
	}
	var live func(records.CommandRecord) executor.LiveView
	if req.Live {
		live = renderer.LiveDevice
	}
	if !req.Daemon {
		renderer.sayTo(streams.Stderr, cfg)
	}
	devExec := executor.New(executor.Options{
		Config: cfg, Operator: req.Operator, ActivityID: id, ActivityType: req.ActivityType, Kind: jobKind(req),
		Commands: plan.Commands, PlatformCommands: plan.PlatformCommands, TargetCommands: plan.TargetCommands, BlindReturns: plan.BlindReturns, Blind: plan.Blind, Expectations: plan.Expectations, TimeoutsNS: plan.TimeoutsNS, MaxBytes: plan.MaxBytes, SleepsNS: plan.SleepsNS, Sudo: plan.Sudo,
		SessionInit: plan.SessionInit, CandidateCount: req.CandidateCount, DispatchOrder: plan.Dispatch.DispatchOrder, ShuffleKey: plan.Dispatch.ShuffleKey,
		Grants: req.Grants, Protection: req.Protection, Pinger: pinger,
		Capacity: capManager, Store: store, Audit: auditSink, Metrics: sampler,
		ScratchDir: scratch, ControlRoot: controlRoot, Home: req.Operator.Home, BaseDir: base, SpoolDir: spoolDir, InFlight: board.inFlight,
		OnRecord: renderer.OnRecordFrom, Debug: debug, Live: live,
	})
	tasks := make([]dispatch.Task, len(plan.Targets))
	queued := time.Now()
	for i, t := range plan.Targets {
		tasks[i] = dispatch.Task{Key: t.TargetID, Position: i + 1, Value: executor.Work{Target: t, QueuedAt: queued}}
	}
	dispatchPlan := buildPlan(cfg, req.ActivityType, dispatchSettings, tasks)
	eventSink := dispatch.EventSinkFunc(func(e dispatch.Event) {
		if e.Kind == "wave_decision" {
			sampler.RecordWave(e.Wave, e.PreviousWidth, e.Width, e.Reason)
		}
		board.apply(e, now)
		if err := scoreboardWriter.Write(board.snapshot()); err != nil {
			renderer.SetError("scoreboard_write_failed", err)
		}
	})
	// The heartbeat: the snapshot rewritten every
	// watch.refresh while the devices run, carrying the running byte count.
	stopHeartbeat := scoreboardWriter.Heartbeat(cfg.Duration("watch.refresh"), board.snapshot)
	summary := (dispatch.LocalDispatcher{Signal: sampler}).Execute(ctx, dispatchPlan, devExec, eventSink)
	stopHeartbeat()
	seen := map[int]bool{}
	for _, r := range summary.Results {
		seen[r.Task.Position] = true
	}
	// Each reason is a registered code; run_halted is the fallback.
	// Under a shutdown cause every unfinished unit is incomplete_shutdown
	// and the halt reason names the cause. The cause is the message of
	// each device never started.
	shutdown := ShutdownCause(ctx)
	unstartedStatus, unstartedReason := "not_started_halt", "run_halted"
	var unstartedCause error
	switch {
	case shutdown != nil:
		unstartedStatus, unstartedReason, unstartedCause = executor.CancelStatus(ctx)
		summary.HaltReason = errorcodes.Of(shutdown)
	case summary.GateReason == "error_count":
		unstartedStatus, unstartedReason = "not_started_wave_gate", "wave_gate_error_count"
	case summary.GateReason == "error_percent":
		unstartedStatus, unstartedReason = "not_started_wave_gate", "wave_gate_error_percent"
	case summary.GateReason != "":
		unstartedStatus = "not_started_wave_gate"
	case summary.HaltReason == "cancelled" || ctx.Err() != nil:
		unstartedStatus, unstartedReason, unstartedCause = executor.CancelStatus(ctx)
	case summary.HaltReason == "host_key_mismatch":
		unstartedReason = "halt_host_key_mismatch"
	case summary.HaltReason == "error_count":
		unstartedReason = "halt_error_count"
	case summary.HaltReason == "error_percent":
		unstartedReason = "halt_error_percent"
	case summary.HaltReason == "invalid_dispatch_mode":
		unstartedReason = "halt_invalid_dispatch_mode"
	}
	if unstartedCause == nil {
		unstartedCause = stopCause(unstartedReason, summary, dispatchPlan)
	}
	for _, task := range tasks {
		if seen[task.Position] {
			continue
		}
		work := task.Value.(executor.Work)
		devExec.EmitUnstarted(work, dispatch.Context{Mode: plan.Dispatch.Mode, ScopePosition: task.Position, DesiredWidth: summary.FinalWidth}, unstartedStatus, unstartedReason, unstartedCause)
	}
	// Every record is in commands.jsonl: the gathered display is written
	// here, where today's display has shown its last record, and the job's
	// own failures found after (the store's close, below) end it as they
	// end today's.
	renderer.endGathered()
	if err := store.Close(); err != nil {
		renderer.SetError("output_store_close_failed", err)
	}
	// A record that could not be appended (output.max-job-bytes, a full
	// disk) is the job's output failure, said on standard error and in the
	// summary's causes; the device's own result carries the code nowhere.
	if err := store.Err(); err != nil {
		renderer.SetError("output_write_failed", err)
	}
	incomplete, cancelled := terminalCounts(&summary, shutdown, ctx.Err() != nil)
	exit := determineExit(req.ActivityType, summary, renderer.Error(), ctx.Err(), shutdown)
	ended := time.Now()
	finalStatus := finalScoreboardStatus(exit, summary)
	board.finishQueued(unstartedStatus)
	finalSnap := board.snapshot()
	finalSnap.Status = finalStatus
	finalSnap.LastUpdatedAt, finalSnap.EndedAt, finalSnap.ElapsedNS = ended, &ended, ended.Sub(now).Nanoseconds()
	finalSnap.WaveNumber, finalSnap.Width = summary.Waves, maxInt(1, summary.FinalWidth)
	finalSnap.Counts = records.Counts{Total: len(plan.Targets), Completed: summary.Counts.Terminal, Succeeded: summary.Counts.Succeeded, Failed: summary.Counts.Failed, NotStarted: summary.Counts.NotStarted, Incomplete: incomplete, Cancelled: cancelled}
	if summary.HaltReason != "" || summary.GateReason != "" {
		finalSnap.Halt = map[string]any{"halt_reason": summary.HaltReason, "gate_reason": summary.GateReason}
	}
	if summary.Counts.Failed > 0 {
		finalSnap.ErrorSummary = map[string]any{"code": "device_errors", "category": "device", "count": summary.Counts.Failed}
	}
	if err := scoreboardWriter.Write(finalSnap); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		renderer.SetError("scoreboard_write_failed", err)
	}
	pingSummary := devExec.PingSummary()
	metric := sampler.Final(map[string]any{"devices": len(plan.Targets), "commands": plan.CommandCount(), "dispatch": plan.Dispatch.Mode, "output_bytes": store.Bytes(), "ping": pingSummary}, renderer.ErrorCounts(), map[string]any{"bytes": store.Bytes()}, []string{"engineering-preview build does not yet expose full admission fairness histograms"})
	if err := store.WriteMetrics(metric); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		renderer.SetError("output_metrics_write_failed", err)
	}
	accepted.Devices = deviceOutcomes(accepted.Devices, plan.Targets, summary, shutdown, ctx.Err() != nil)
	recordSummary := buildSummary(accepted, store.Paths(), ended, exit, summary, incomplete, cancelled, cancellationOf(ctx), shutdown, renderer, auditSink.Status(), metric.Bottleneck, pingSummary)
	recordSummary.Collection = store.CollectionSummary()
	if err := store.WriteSummary(recordSummary); err != nil {
		exit = exitcode.ExitOutputFailure
		renderer.SetError("output_summary_write_failed", err)
		recordSummary.ExitCode, recordSummary.ExitName = exit, exitcode.ExitName(exit)
	}
	completedExtra := []map[string]any{}
	if c := cancellationOf(ctx); c != nil {
		completedExtra = append(completedExtra, map[string]any{"cancellation": c.AuditDetails()})
	}
	if err := writeActivityAudit(auditSink, req, id, "end", finalStatus, exit, summary.HaltReason+summary.GateReason, completedExtra...); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		recordSummary.ExitCode, recordSummary.ExitName = exit, exitcode.ExitName(exit)
		_ = store.WriteSummary(recordSummary)
	}
	result.Warnings = append(kept.list(), warnMoved()...)
	// Render the operator-facing footer only after durable finalization has
	// completed so its exit-status field reflects the process result rather
	// than an earlier execution-only result. A footer write failure is itself
	// an output failure; update the durable summary and scoreboard best-effort
	// so machine consumers still receive the authoritative outcome.
	// The display's end: the footer with this process's exit and elapsed
	// time; under jsonl a run's summary as the stream's last line, as the
	// daemon path ends.
	endDisplay := func() error {
		if req.ActivityType == "run" && renderer.format == "jsonl" {
			return renderer.finish(&recordSummary)
		}
		return renderer.WriteFooter(ended, exit, ended.Sub(now), recordSummary.Collection)
	}
	if err := endDisplay(); err != nil {
		exit = exitcode.ExitOutputFailure
		renderer.SetError("terminal_write_failed", err)
		finalStatus = finalScoreboardStatus(exit, summary)
		finalSnap.Status = finalStatus
		finalSnap.LastUpdatedAt = time.Now()
		recordSummary.ExitCode, recordSummary.ExitName = exit, exitcode.ExitName(exit)
		_ = scoreboardWriter.Write(finalSnap)
		_ = store.WriteSummary(recordSummary)
	}
	result.ExitCode, result.ExitName, result.Summary = exit, exitcode.ExitName(exit), recordSummary
	if renderer.Error() != nil {
		result.Error = errorcodes.Message(renderer.Error())
	} else if req.ActivityType == "command" && exit != exitcode.ExitSuccess {
		// A direct command has no later summary screen to make a device failure
		// visible.  Preserve --quiet as "no routine narration", not "suppress
		// errors", and return the first stable device error code to the CLI.
		// The complete structured details remain in commands.jsonl.
		for _, deviceResult := range summary.Results {
			if !deviceResult.Success && deviceResult.ErrorCode != "" {
				result.Error = fmt.Sprintf("%s: command failed for %s", deviceResult.ErrorCode, deviceResult.Task.Value.(executor.Work).Target.Device.CanonicalName)
				break
			}
		}
	}
	return result
}

// buildManifest is the job's manifest: typed around the header, the plan
// with its configuration block, and the package projection.
func buildManifest(req Request, id string, accepted time.Time) records.Manifest {
	initial := make([]records.InitialState, 0, len(req.Plan.Targets)*req.Plan.CommandCount())
	for _, t := range req.Plan.Targets {
		for i := range req.Plan.CommandsFor(&t) {
			initial = append(initial, records.InitialState{DeviceID: t.TargetID, CommandIndex: i + 1, State: "not_started"})
		}
	}
	selection := req.Selection
	if selection.Inputs == nil {
		selection.Inputs = []records.TargetInput{}
	}
	if selection.Excludes == nil {
		selection.Excludes = []string{}
	}
	if selection.AddressAuthorities == nil {
		selection.AddressAuthorities = []string{}
	}
	mode := req.Mode
	if mode == "" {
		mode = executionplan.ModeLive
	}
	return records.Manifest{
		SchemaVersion: records.JobSchemaVersion, JobID: req.Header.JobID, ActivityID: id, AcceptedAt: accepted,
		Operator: osutil.RecordOperator(req.Operator), App: map[string]any{"build": buildinfo.Current()}, Mode: string(mode),
		Header: req.Header, Plan: req.Plan, CredentialPackage: req.Package, Selection: selection, InitialStates: initial,
	}
}

// summaryFiles is the summary's "paths" and "output" for a job's store:
// only the files this job writes (output.Paths leaves a skipped file's path
// empty), so no reader is sent to a file that will not exist. The devices'
// output.TARGET.txt files are not listed: there is one per device and the
// name follows from the device's (output.TextFileName).
func summaryFiles(paths output.Paths, outputBytes int64) (files map[string]string, out map[string]any) {
	files = map[string]string{}
	for key, path := range map[string]string{"commands_jsonl": paths.CommandsJSONL, "commands_txt": paths.CommandsText, "errors_jsonl": paths.ErrorsJSONL, "failed_devices": paths.FailedDevices, "metrics": paths.Metrics, "summary": paths.Summary, "manifest": paths.Manifest} {
		if path != "" {
			files[key] = path
		}
	}
	out = map[string]any{"bytes": outputBytes}
	if paths.CommandsJSONL != "" {
		out["commands_jsonl"] = paths.CommandsJSONL
	}
	return files, out
}

// acceptedSummary is the summary a job's acceptance writes: the job, its
// plan, the files it writes, and its devices in the plan's order without
// their outcomes. The end's summary is this with the result after it.
func acceptedSummary(req Request, paths output.Paths, id string, start time.Time) records.AcceptedSummary {
	authorities := map[string]int{}
	devices := make([]records.SummaryDevice, len(req.Plan.Targets))
	for i, t := range req.Plan.Targets {
		authorities[string(t.AddressPlan.Authority)]++
		devices[i] = records.SummaryDevice{Name: t.Device.CanonicalName}
	}
	mode := req.Mode
	if mode == "" {
		mode = executionplan.ModeLive
	}
	files, _ := summaryFiles(paths, 0)
	return records.AcceptedSummary{SchemaVersion: records.JobSchemaVersion, JobID: id, ActivityID: id, StartedAt: start, DispatchOrder: req.Plan.Dispatch.DispatchOrder, ShuffleKey: req.Plan.Dispatch.ShuffleKey,
		PlanID: req.Plan.PlanID, PlanDigest: req.Plan.PlanDigest.String(), Mode: string(mode), Kind: jobKind(req), AddressAuthorityCounts: authorities, Devices: devices, Paths: files}
}

// buildSummary is the end's summary: accepted, its devices with their
// outcomes, and the job's result.
func buildSummary(accepted records.AcceptedSummary, paths output.Paths, end time.Time, code int, d dispatch.Summary, incomplete, cancelled int, cancellation *records.Cancellation, shutdown error, rr *recordRenderer, auditStatus audit.Status, bottleneck map[string]any, ping *records.PingSummary) records.Summary {
	causes := []string{}
	switch {
	case shutdown != nil:
		causes = append(causes, "shutdown:"+errorcodes.Of(shutdown))
	case d.HaltReason != "":
		causes = append(causes, "halt:"+d.HaltReason)
	}
	if d.GateReason != "" {
		causes = append(causes, "gate:"+d.GateReason)
	}
	if rr.Error() != nil {
		causes = append(causes, "output:"+errorcodes.Message(rr.Error()))
	}
	if len(causes) == 0 && d.Counts.Failed > 0 {
		causes = append(causes, "device_failures")
	}
	_, out := summaryFiles(paths, rr.OutputBytes())
	return records.Summary{AcceptedSummary: accepted, EndedAt: end, DurationNS: end.Sub(accepted.StartedAt).Nanoseconds(), FinalStatus: finalScoreboardStatus(code, d), ExitCode: code, ExitName: exitcode.ExitName(code), TerminalCauses: causes, Ping: ping, Cancellation: cancellation,
		DeviceCounts: map[string]int{"total": d.Counts.Total, "done": d.Counts.Terminal, "success": d.Counts.Succeeded, "fail": d.Counts.Failed, "not_started": d.Counts.NotStarted, "incomplete": incomplete, "cancel": cancelled}, RequestedCommandCounts: rr.RequestedCounts(), SessionInitCounts: rr.SessionInitCounts(), Halt: map[string]any{"run_wide": d.HaltReason, "wave_gate": d.GateReason}, Output: out, AuditSinkStatus: map[string]any{"journald": auditStatus.Journald, "file": auditStatus.File, "warnings": auditStatus.Warnings}, Bottleneck: bottleneck, Recovery: map[string]any{"status": "not_required"}}
}

// writeActivityAudit writes a job's own event, <kind>.<event> (start, cancel,
// or end; docs/EXAMPLES.md, chapter 63), under the job's ID, which is its
// activity's in every kind; a start and a cancel pass no outcome, and the
// start alone carries the job's statements, when every device is sent one
// list: beside a list per platform or per device each device's command
// events name its own (EXAMPLES chapter 79), and the count is the longest
// list's.
func writeActivityAudit(s *audit.Sink, req Request, id, event, outcome string, code int, reason string, extra ...map[string]any) error {
	eventID, _ := osutil.NewID(time.Now())
	telnet := false
	for _, t := range req.Plan.Targets {
		if t.Device.Transport == transportselect.KindTelnet {
			telnet = true
		}
	}
	action := map[string]any{"mode": jobKind(req), "operation": "command_sequence", "command_count": req.Plan.CommandCount(), "plan_id": req.Plan.PlanID}
	if event == "start" && len(req.Plan.Commands) > 0 {
		action["commands"] = req.Plan.Commands
	}
	return s.WriteAudit(records.AuditRecord{EventID: eventID, EventName: jobKind(req) + "." + event, Timestamp: time.Now(), Outcome: outcome, Severity: func() string {
		if code == 0 {
			return "info"
		}
		return "warning"
	}(), Operator: osutil.RecordOperator(req.Operator), LoginUser: req.Operator.LoginUser, Process: map[string]any{"pid": os.Getpid(), "executable": buildinfo.AppName, "version": buildinfo.Version, "host": hostname()}, JobID: id, Action: action, Policy: map[string]any{"telnet": telnet, "ssh_host_key_policy": req.Config.String("ssh.host-key-policy"), "ssh_halt_run_on_host_key_mismatch": req.Config.Bool("ssh.halt-run-on-host-key-mismatch")}, Result: map[string]any{"code": exitcode.ExitName(code), "exit_code": code, "reason": reason}, Source: map[string]any{"client": "karvi"}, Details: auditDetails(len(req.Plan.Targets), extra...)})
}

// jobMasks is the job's one mask list, the plan's masks of every target
// platform together, each pattern compiled once: every audit event of the
// job, its start and each device's command events, is masked by it
// (docs/EXAMPLES.md, chapter 63, issue 8). The plan validated the lists
// already; a pattern that does not compile here is the plan's fault.
func jobMasks(lists map[string][]string) ([]*regexp.Regexp, error) {
	var res []*regexp.Regexp
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(lists)) {
		compiled, i, err := platform.CompileMasks(lists[name])
		if err != nil {
			return nil, errorcodes.Errorf("execution_plan_invalid", "platform_masks: platform %s pattern %d %v", name, i+1, err)
		}
		for j, re := range compiled {
			if p := lists[name][j]; !seen[p] {
				seen[p] = true
				res = append(res, re)
			}
		}
	}
	return res, nil
}

func auditDetails(devices int, extra ...map[string]any) map[string]any {
	d := map[string]any{"device_count": devices}
	for _, m := range extra {
		for k, v := range m {
			d[k] = v
		}
	}
	return d
}

// FailedResult reports err under the site code that names its cause, unless
// err carries a more specific registered code; the exit comes from the
// registry.
func FailedResult(code string, err error) ActivityResult {
	err = errorcodes.Ensure(err, code)
	return ActivityResult{ExitCode: errorcodes.ExitAt(err, code), ExitName: exitcode.ExitName(errorcodes.ExitAt(err, code)), Error: errorcodes.Message(err)}
}
