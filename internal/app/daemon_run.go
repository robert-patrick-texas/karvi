package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/daemon"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
)

// clientDraft is the first half of every daemon-backed run, shared by the
// live and exercise submission and by the dry-run inspection, so the
// inspection cannot drift from what a live run
// drafts: configuration, the target set, the overrides, the draft plan with
// client-authority DNS, and the credential planner run on the draft, which
// binds exactly the targets whose address the client selected.
type clientDraft struct {
	cfg      configload.Snapshot
	operator credentials.Operator
	set      planner.TargetSet
	draft    executionplan.ExecutionPlan
	planner  *planner.CredentialPlanner
	timing   draftTiming
	// id is the activity ID, and release removes its job directory when
	// the run ends before the daemon accepts the job; the claim stays.
	id      string
	release func()
}

// draftTiming is what the inspection report records per client stage after
// the read (ReadTiming).
type draftTiming struct {
	inventory, dns, credential time.Duration
}

// draftClient runs the shared first half of a run and of a dry run
// (dryRun). On failure it returns the site code that names the stage and
// the error; the caller reports both.
func draftClient(ctx context.Context, opts RunOptions, dryRun bool, streams IO) (*clientDraft, string, error) {
	if opts.Format == "" {
		opts.Format = "text"
	}
	cfg, operator := opts.Config, opts.Operator
	cd := &clientDraft{cfg: cfg, operator: operator}
	t0 := time.Now()
	set, overrides, code, err := runTargetSet(ctx, opts.CommonOptions, opts.Targets, opts.Excludes, opts.Platform, opts.ManagementAddress, opts.AddressAuthorities, streams.Stderr)
	if err != nil {
		return nil, code, err
	}
	cd.set = set
	cd.timing.inventory = time.Since(t0)
	// The run's ID is claimed before the draft, with its job directory when
	// it writes files (reserveActivityID); a dry run writes no job
	// directory and claims its ID alone.
	cd.release = func() {}
	if dryRun {
		cd.id, err = ClaimActivityID(cfg, operator, time.Now())
	} else {
		cd.id, cd.release, err = reserveActivityID(cfg, operator, time.Now())
	}
	if err != nil {
		return nil, "activity_id_generation_failed", err
	}
	// The reservation is released on every failure after it; a draft
	// returned is the caller's to release.
	drafted := false
	defer func() {
		if !drafted {
			cd.release()
		}
	}()
	warn := func(s string) { jobexec.WriteWarning(streams.Stderr, cfg, s) }
	draftOpts := planner.DraftOptions{
		ActivityType: "run", Commands: opts.Commands, CommandsFiles: opts.CommandsFiles, TargetCommands: opts.TargetCommands, CommandFolders: opts.CommandFolders, Inputs: opts.Targets, BlindReturns: opts.BlindReturns, Blind: opts.Blind, Expectations: opts.Expectations, Timeouts: opts.Timeouts, MaxBytes: opts.MaxBytes, Sleeps: opts.Sleeps, Sudo: opts.Sudo,
		Transport:        opts.Transport,
		PlatformCommands: opts.PlatformCommands, Literal: opts.Literal, Collection: opts.Collection, Suffix: opts.Suffix,
		Format: opts.Format, Echo: opts.Echo, DynamicBorder: opts.DynamicBorder, NoBorder: opts.NoBorder, Follow: !opts.Detach,
		Address: planner.AddressOptions{Overrides: overrides, Warn: warn},
		Warn:    warn,
	}
	now := time.Now()
	t0 = now
	draft, err := planner.Draft(ctx, cfg, operator, set, draftOpts, now)
	if err != nil {
		return nil, "execution_plan_invalid", err
	}
	cd.draft = draft
	cd.timing.dns = time.Since(t0)
	t0 = time.Now()
	input, err := credentialInput(ctx, opts.CommonOptions, streams)
	if err != nil {
		return nil, "credential_resolution_failed", err
	}
	cp, err := planner.NewCredentialPlanner(cfg, operator, set.Devices, now, planner.CredentialOptions{Warn: warn, Input: input})
	if err != nil {
		return nil, "credential_resolution_failed", err
	}
	// Client-authority targets bind before the daemon is touched, so the
	// preparation window never covers typing.
	if err := cp.Resolve(ctx, draft); err != nil {
		cp.Destroy()
		return nil, "credential_resolution_failed", err
	}
	cd.planner = cp
	cd.timing.credential = time.Since(t0)
	drafted = true
	return cd, "", nil
}

// RunViaDaemon is the client's submission sequence over IPC schema 6:
// draft the plan and header,
// resolve client-authority credentials, prepare_job, incorporate the
// evidence, resolve daemon-authority credentials, bind, finalize, build and
// validate the package, send it over the credential channel, commit, then
// follow the accepted job to its terminal. The daemon at socket must
// already be running and compatible.
//
// ensure makes a daemon of the client's build answer at socket, draining
// another and launching one when none does (the client's ensureDaemon). It
// is called after the client has planned and just before the first
// request, so that the idle timer has the least room to end the daemon
// between the probe and the request; and when that first request still
// finds the daemon gone or draining, or a daemon of another build prepares,
// ensure is called once more and the request repeated. Nothing before the
// request is repeated: the plan, the credentials, and the identifiers are
// the ones already made.
func RunViaDaemon(ctx context.Context, opts RunOptions, socket string, maxFrame int64, ensure func(context.Context) error, streams IO) ActivityResult {
	cd, code, err := draftClient(ctx, opts, false, streams)
	if err != nil {
		if ctx.Err() != nil {
			return interrupted(stageClientPlanning, err)
		}
		return failedResult(code, stageError(stageClientPlanning, err))
	}
	cp, draft, id := cd.planner, cd.draft, cd.id
	// Until the daemon accepts the job, the reservation is the client's to
	// release; from the receipt on, the directory is the job's.
	accepted := false
	defer func() {
		if !accepted {
			cd.release()
		}
	}()
	defer cp.Destroy()
	// The mode is in every header and the commit request; nothing else in
	// the sequence depends on it.
	mode := executionplan.ModeLive
	if opts.Exercise {
		mode = executionplan.ModeExercise
	}
	header, err := planner.Header(draft, id, mode)
	if err != nil {
		return failedResult("job_header_invalid", err)
	}
	if err := ensure(ctx); err != nil {
		return ensureFailed(ctx, err)
	}
	prepared, err := daemon.PrepareJob(ctx, socket, maxFrame, ipc.PrepareRequest{Header: header, Draft: draft})
	if err != nil && ctx.Err() == nil && prepareAgain(err) {
		// The daemon left between the probe and the request (its idle
		// timer, or a stop), or another build's took its place, whose
		// preparation is abandoned before any credential: once more, with
		// a daemon that answers.
		if err = ensure(ctx); err != nil {
			return ensureFailed(ctx, err)
		}
		prepared, err = daemon.PrepareJob(ctx, socket, maxFrame, ipc.PrepareRequest{Header: header, Draft: draft})
	}
	if err != nil {
		if ctx.Err() != nil {
			// Before the frame: the preparation expires in the daemon's
			// sweep.
			return interrupted(stageDaemonValidation, err)
		}
		return failedResult("daemon_submit_failed", stageError(stageDaemonValidation, err))
	}
	if !prepared.Preparation.Accepted {
		return failedResult("daemon_submit_failed", prepareRefusal(prepared.Preparation.Findings, draft.Targets))
	}
	plan, err := executionplan.IncorporatePreparation(draft, prepared.Preparation.Evidence)
	if err != nil {
		return failedResult("execution_plan_invalid", err)
	}
	if err := cp.Resolve(ctx, plan); err != nil {
		if ctx.Err() != nil {
			return interrupted(stageClientPlanning, err)
		}
		return failedResult("credential_resolution_failed", stageError(stageClientPlanning, err))
	}
	bound, err := cp.Bind(plan)
	if err != nil {
		return failedResult("credential_resolution_failed", err)
	}
	final, err := executionplan.Finalize(bound, time.Now())
	if err != nil {
		return failedResult("execution_plan_invalid", err)
	}
	finalHeader, err := planner.Header(final, id, mode)
	if err != nil {
		return failedResult("job_header_invalid", err)
	}
	hostname, _ := os.Hostname()
	pkg, err := cp.Package(final, finalHeader, prepared.Preparation.Audience, hostname, time.Now())
	if err != nil {
		return failedResult("credential_package_invalid", err)
	}
	defer pkg.Destroy()
	ref, projection, err := planner.PackageReference(pkg)
	if err != nil {
		return failedResult("credential_package_invalid", err)
	}
	commit, err := planner.CommitHeader(final, id, mode, ref)
	if err != nil {
		return failedResult("job_header_invalid", err)
	}
	// The local-peer protector derives the envelope and the body from the
	// one package.
	protector, err := credentialpackage.ProtectorFor(credentialpackage.ProtectionLocalPeer)
	if err != nil {
		return failedResult("credential_package_invalid", err)
	}
	protected, err := protector.Protect(ctx, pkg)
	if err != nil {
		return failedResult("credential_package_invalid", err)
	}
	// From the frame through the commit nothing is cancellable: an
	// interrupt cannot leave a package on the daemon
	// without a decision, and both steps are short.
	receipt, err := daemon.ProvideCredentials(context.WithoutCancel(ctx), prepared.CredentialChannel, prepared.Preparation.PreparationID, protected)
	protected.Destroy()
	pkg.Destroy()
	cp.Destroy()
	if err != nil {
		return failedResult("daemon_submit_failed", stageError(stageDaemonValidation, err))
	}
	if err := daemon.CheckReceipt(receipt, projection); err != nil {
		return failedResult("credential_package_invalid", stageError(stageDaemonValidation, err))
	}
	request := ipc.CommitRequest{Header: commit, Plan: final, Mode: mode, Preparations: []ipc.PreparationReference{{ExecutionEndpoint: prepared.Preparation.ExecutionEndpoint, PreparationID: prepared.Preparation.PreparationID, PreparationDigest: prepared.Preparation.PreparationDigest}}}
	// The commit is short and runs without cancellation: once the frame is
	// sent, the package is
	// consumed by the commit or expires with the preparation.
	committed, err := daemon.CommitJob(context.WithoutCancel(ctx), socket, maxFrame, request)
	// The daemon's admission warnings on standard error, as the in-process
	// path prints its own: before a refusal, or before the receipt or the
	// records, --detach and the follow alike.
	warnings := committed.Receipt.Warnings
	var refusal *ipc.Error
	if errors.As(err, &refusal) {
		warnings = refusal.Warnings
	}
	jobexec.WriteAdmissionWarnings(streams.Stderr, cd.cfg, warnings)
	if err != nil {
		return failedResult("daemon_submit_failed", stageError(stageDaemonValidation, err))
	}
	accepted = true
	jobReceipt := committed.Receipt
	if opts.Detach {
		// --detach: the receipt and nothing more;
		// exit 0 means accepted.
		if err := renderReceipt(streams.Stdout, opts.Format, jobReceipt); err != nil {
			r := failedResult("terminal_write_failed", err)
			r.JobID, r.ArtifactDir = jobReceipt.JobID, jobReceipt.ArtifactDir
			return r
		}
		return ActivityResult{ExitCode: exitcode.ExitSuccess, ExitName: exitcode.ExitName(exitcode.ExitSuccess), ActivityID: id, JobID: jobReceipt.JobID, ArtifactDir: jobReceipt.ArtifactDir}
	}
	// Then follow the accepted job to its terminal, rendering its records
	// as they become durable; an exercise has no record to render and its
	// report is read afterwards.
	// gathering says whether the display gathered, for an interrupt's line.
	var gathering bool
	terminal, err := followJob(ctx, followOptions{cfg: cd.cfg, socket: socket, maxFrame: maxFrame, jobID: jobReceipt.JobID, render: opts.Follow && mode == executionplan.ModeLive, format: opts.Format, quiet: opts.Quiet, debug: opts.Debug, echo: opts.Echo, dynamic: opts.DynamicBorder, noBorder: opts.NoBorder, devices: len(final.Targets), gathering: &gathering, stderr: streams.Stderr}, jobReceipt.ArtifactDir, streams.Stdout)
	if err != nil {
		// The invocation's interrupt during the gathered read-back, the
		// job ended: its ended line and cancelled, no summary, so no
		// crun.after (as for an interrupt during the follow).
		if line, cause, ok := InterruptedDisplay(jobReceipt.JobID, jobReceipt.ArtifactDir, err); ok {
			fmt.Fprintln(streams.Stderr, line)
			r := failedResult("cancelled", cause)
			r.JobID, r.ArtifactDir = jobReceipt.JobID, jobReceipt.ArtifactDir
			return r
		}
		if ctx.Err() != nil {
			fmt.Fprintln(streams.Stderr, InterruptedLine(jobReceipt.JobID, jobReceipt.ArtifactDir, "continues in the daemon", cd.cfg, gathering))
			r := failedResult("cancelled", errorcodes.Errorf("cancelled", "the follow of job %s was interrupted; the job continues", jobReceipt.JobID))
			r.JobID, r.ArtifactDir = jobReceipt.JobID, jobReceipt.ArtifactDir
			return r
		}
		if line := EndedLine(jobReceipt.JobID, jobReceipt.ArtifactDir, err); line != "" {
			fmt.Fprintln(streams.Stderr, line)
		} else {
			fmt.Fprintln(streams.Stderr, ContinuesLine(jobReceipt.JobID, jobReceipt.ArtifactDir))
		}
		r := failedResult("follow_stream_lost", err)
		r.JobID, r.ArtifactDir = jobReceipt.JobID, jobReceipt.ArtifactDir
		var ended *EndedError
		if errors.As(err, &ended) {
			// The job ended: its summary is the result's, so a crun's
			// hook runs after the display, as in process.
			r.Summary = terminal.Outcome.Summary
		}
		return r
	}
	o := terminal.Outcome
	// A job cancelled from another invocation: the
	// records rendered so far stand, the line names the reason and the
	// artifacts, and the exit is the job's, 113. A cancel accepted too late
	// to change the job, and any cancel of an exercise, leaves the block in
	// the summary and prints no line.
	if c := o.Summary.CancelledBy(); c != nil {
		fmt.Fprintln(streams.Stderr, cancelledLine(jobReceipt.JobID, c.Reason, jobReceipt.ArtifactDir))
	}
	result := ActivityResult{ExitCode: o.ExitCode, ExitName: o.ExitName, ActivityID: o.ActivityID, JobID: jobReceipt.JobID, ArtifactDir: jobReceipt.ArtifactDir, Summary: o.Summary, Error: o.Error}
	if mode == executionplan.ModeExercise {
		return showExercise(streams.Stdout, opts.Format, socket, jobReceipt.ReportPath, final.PlanDigest, result)
	}
	return result
}

// ArtifactsLabel is a result line's <artifacts>: the job's folder, or
// "none" for a job that keeps none (`--nof`),
// so that no line ends in a bare "artifacts=" that reads as a fault. The
// one rule for the daemon path's lines, as jobexec's footer has it for the
// in-process paths. The folder is shown as text (termtext.Visible); the
// footer's own pass over it changes nothing, as the text holds no control.
func ArtifactsLabel(artifactDir string) string {
	if artifactDir == "" {
		return "none"
	}
	return termtext.Visible(artifactDir)
}

// InterruptedLine is the line of an interrupted follow: the job continues,
// and the way back to it is job follow or the summary. One function builds
// it and decides its form: it names `karvi job follow --gather ID`, the one
// command that shows what the gathered display held back, where the
// interrupted display was gathering (gathering, the renderer's Gather took
// it) and the option would take effect, display.run.gather not locked in
// cfg; under a site's lock the line stays plain (a locked true gathers a
// plain follow, and the lock refuses the option, exit 3), as the "; --of"
// hint is given only where --of works (DECISIONS point 4, the fourth
// "Settled at S6", gather-2026-11). Otherwise the plain follow: job cancel
// --follow, which shows no display, and an interrupt before anything
// gathers pass gathering false. The job's ID and folder, as the daemon names
// them, are shown as text.
func InterruptedLine(jobID, artifactDir, state string, cfg configload.Snapshot, gathering bool) string {
	jobID = termtext.Visible(jobID)
	again := "karvi job follow " + jobID
	if gathering && !cfg.Locked("display.run.gather") {
		again = "karvi job follow --gather " + jobID
	}
	if artifactDir == "" {
		return fmt.Sprintf("interrupted: job %s %s; run \"%s\" again or read its summary.json when it ends", jobID, state, again)
	}
	shown := termtext.Visible(artifactDir)
	return fmt.Sprintf("interrupted: job %s %s; artifacts %s; run \"%s\" again or read %s/summary.json when it ends", jobID, state, shown, again, shown)
}

// CancelledLine is the line a client prints for a job cancelled through
// cancel_job: for a summary whose
// CancelledBy answers the request, never for the block alone.
func CancelledLine(jobID, reason, artifactDir string) string {
	return cancelledLine(jobID, reason, artifactDir)
}

// ContinuesLine is the line of a follow lost while its job runs on, the ID
// as text.
func ContinuesLine(jobID, artifactDir string) string {
	return fmt.Sprintf("job %s continues in the daemon; artifacts %s", termtext.Visible(jobID), ArtifactsLabel(artifactDir))
}

// AcceptedLine is the line of an accepted --detach, the ID as text.
func AcceptedLine(word, jobID, artifactDir string) string {
	return fmt.Sprintf("%s %s accepted artifacts=%s", word, termtext.Visible(jobID), ArtifactsLabel(artifactDir))
}

func cancelledLine(jobID, reason, artifactDir string) string {
	jobID = termtext.Visible(jobID)
	if reason == "" {
		return fmt.Sprintf("job %s cancelled; artifacts %s", jobID, ArtifactsLabel(artifactDir))
	}
	return fmt.Sprintf("job %s cancelled: %s; artifacts %s", jobID, termtext.Visible(reason), ArtifactsLabel(artifactDir))
}

// The stages of a submission, written after the code in an abort's
// message.
const (
	stageClientPlanning   = "client planning"
	stageDaemonDNS        = "daemon DNS preparation"
	stageDaemonValidation = "daemon validation"
)

// stageError names the stage after the code; the code is preserved.
func stageError(stage string, err error) error {
	return fmt.Errorf("%s: %w", stage, err)
}

// prepareRefusal is the abort of a prepare_job refusal: a refusal whose
// findings are all daemon DNS aborts under
// executor_dns_failed with the stage named; any other refusal aborts under
// its first finding's code as daemon validation. targets are the request's.
func prepareRefusal(findings []executionplan.Finding, targets []executionplan.ExecutionTarget) error {
	if len(findings) == 0 {
		return errorcodes.Errorf("job_rejected", "%s: the daemon did not accept the request and gave no finding", stageDaemonValidation)
	}
	allDNS := true
	for _, f := range findings {
		if f.Stage != "daemon_dns" {
			allDNS = false
		}
	}
	code, stage := findings[0].Code, stageDaemonValidation
	if allDNS {
		code, stage = "executor_dns_failed", stageDaemonDNS
	}
	return errorcodes.Errorf(code, "%s: %s", stage, daemon.FindingsText(code, findings, targets))
}

// ensureFailed is the abort of the client's sequence (ensure): an interrupt
// during its wait, for a drained daemon to exit or a launched one to answer,
// is an interrupt before any job was submitted.
func ensureFailed(ctx context.Context, err error) ActivityResult {
	if ctx.Err() != nil {
		return interrupted(stageDaemonValidation, err)
	}
	return failedResult("daemon_start_failed", err)
}

// interrupted is the abort of an interrupt before the frame: cancelled,
// the stage named, nothing left on the daemon
// that does not expire on its own.
func interrupted(stage string, cause error) ActivityResult {
	return failedResult("cancelled", errorcodes.Errorf("cancelled", "%s: interrupted before any job was submitted (%v)", stage, errorText(cause)))
}

// renderReceipt prints the accepted job for --detach.
func renderReceipt(out io.Writer, format string, r ipc.JobReceipt) error {
	switch format {
	case "json":
		b, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s\n", b)
		return err
	case "jsonl":
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s\n", b)
		return err
	}
	_, err := fmt.Fprintf(out, "job_id: %s\nartifact_dir: %s\n", termtext.Visible(r.JobID), termtext.Visible(r.ArtifactDir))
	return err
}

// JobsRunning names a draining daemon's jobs: "1 job running", "2 jobs
// running".
func JobsRunning(jobs int64) string {
	if jobs == 1 {
		return "1 job running"
	}
	return fmt.Sprintf("%d jobs running", jobs)
}

// daemonGone reports whether a request failed because no daemon accepts
// it: the socket is gone or refuses the connection, or the daemon answered
// daemon_draining. Any other failure is the request's own.
func daemonGone(err error) bool {
	return errorcodes.Of(err) == "daemon_draining" || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, fs.ErrNotExist)
}

// prepareAgain says whether a prepare_job that failed with err is made once
// more after the client's sequence: the daemon gone, or a daemon of another
// build than the client's preparing (EXAMPLES chapter 57, issue 3).
func prepareAgain(err error) bool {
	var other *daemon.OtherBuildError
	return daemonGone(err) || errors.As(err, &other)
}
