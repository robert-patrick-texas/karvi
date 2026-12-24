package jobexec

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/robert-patrick-texas/karvi/dispatch"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/audit"
	"github.com/robert-patrick-texas/karvi/internal/capacity"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/icmpgate"
	"github.com/robert-patrick-texas/karvi/internal/metrics"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/output"
	"github.com/robert-patrick-texas/karvi/internal/scoreboard"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
	"github.com/robert-patrick-texas/karvi/records"
)

// ExerciseReportName is the exercise artifact in the job directory.
const ExerciseReportName = "exercise.json"

// exerciseFailed is the outcome of an exercise that made no report, and then
// its job's final status too.
const exerciseFailed = "error"

// exerciseState is what Run built before the branch: the accepted job's
// store, sinks, and managers, none of which has touched a device.
type exerciseState struct {
	id               string
	folder           osutil.Folder // the job's, as it claimed it
	started          time.Time
	store            *output.Store
	auditSink        *audit.Sink
	scoreboardWriter *scoreboard.Writer
	initial          records.ScoreboardSnapshot
	capManager       *capacity.Manager
	sampler          *metrics.Sampler
	// accepted is the summary the acceptance wrote, the end's first part.
	accepted records.AcceptedSummary
	// base is the operator's private root, the trust store's under "auto".
	base string
}

// runExercise is the exercise branch of Run: every
// check is local and read-only, the executor is never built, and the job
// finalizes with exercise.json, the summary, the scoreboard, and the audit
// record. Grants are read only through ForTarget and SafeProjection.
//
// The job is accepted, so it always ends: a report that fails its checks or
// cannot be written is the job's error, and the same end follows, with the
// status error and every device not started.
//
// The context is read once, for the summary's cancellation block, and
// never observed: an exercise never ends cancelled. Its work is local, so a
// cancel_job the daemon accepted while it ran changes no outcome, no exit
// code, and nothing in exercise.json; the summary names the request as a
// live job's does when a cancel reached it too late to interrupt anything.
func runExercise(ctx context.Context, req Request, st exerciseState) ActivityResult {
	plan, cfg := req.Plan, req.Config
	validationStart := time.Now()
	result := ActivityResult{ActivityID: st.id, JobID: st.id, ArtifactDir: st.folder.Path()}
	// The heartbeat for an exercise as for a run:
	// its snapshot is the initial one until the final write, before which
	// it stops.
	stopHeartbeat := st.scoreboardWriter.Heartbeat(cfg.Duration("watch.refresh"), func() records.ScoreboardSnapshot { return st.initial })

	// Host-key inputs once per job, the transport's own call.
	hk := exerciseHostKey(cfg, req.Operator.Home, st.base)
	// The askpass helper once per job, located and never run.
	askpass, askpassErr := systemssh.FindAskpass("")
	// What each OpenSSH answers, once per job.
	findings := []executionplan.Finding{}
	openssh := askEachOnce(cfg, &findings)
	// The ICMP gate's capability once per job when the gate is enabled:
	// detected, never probed. Unavailable is an error on every target, so
	// the exercise
	// predicts the live refusal at commit.
	var ping *icmpgate.Capability
	if cfg.Bool("network.ping-targets") {
		c := icmpgate.Detect(icmpgate.OptionsFrom(cfg))
		ping = &c
	}

	targets := make([]records.TargetReport, 0, len(plan.Targets))
	caps := map[string]int{}
	byReadiness, byAuthority := map[string]int{}, map[string]int{}
	for _, t := range plan.Targets {
		tr := exerciseTarget(req, t, hk, openssh, askpass, askpassErr, ping)
		def, known := executor.Definition(cfg, t.Device.Platform)
		if !known {
			// The executor would refuse this target before any connection:
			// the plan names a platform its own configuration does not know,
			// a plan this client did not write.
			tr.Findings = append(tr.Findings, exerciseFinding("platform", executionplan.SeverityError, t.TargetID, errorcodes.Errorf("platform_unknown", "platform %q is not a known platform here", t.Device.Platform), map[string]string{"platform": t.Device.Platform}))
			tr.Readiness = records.ReadinessNotReady
		}
		targets = append(targets, tr)
		byReadiness[tr.Readiness]++
		byAuthority[string(t.AddressPlan.Authority)]++
		cap := def.SessionCap
		if t.Device.SessionCap != nil {
			cap = *t.Device.SessionCap
		}
		caps[t.Device.CanonicalName] = cap
	}
	// Dispatch arithmetic: the dispatcher's own plan, checked, not executed.
	tasks := make([]dispatch.Task, len(plan.Targets))
	for i, t := range plan.Targets {
		tasks[i] = dispatch.Task{Key: t.TargetID, Position: i + 1}
	}
	dp := buildPlan(cfg, "run", plan.Dispatch, tasks)
	if err := dp.Check(); err != nil {
		findings = append(findings, exerciseFinding("capacity", executionplan.SeverityError, "", err, nil))
	} else {
		eff := dp.Effective()
		findings = append(findings, exerciseFinding("capacity", executionplan.SeverityInfo, "", errorcodes.Errorf("dispatch_assessment", "dispatch %s", dp.Describe()), map[string]string{
			"mode": eff.Mode, "width": strconv.Itoa(eff.Width), "wave_start_width": strconv.Itoa(eff.WaveStartWidth), "wave_max_width": strconv.Itoa(eff.WaveMaxWidth), "absolute_max_width": strconv.Itoa(eff.AbsoluteMaxWidth),
		}))
	}
	// Capacity: the ledgers read under a shared lock, no lease taken. A
	// failure without a code of its own (a lock or ledger file that cannot
	// be opened, locked, or read) is the root's; a malformed ledger, or a
	// link refused, keeps its code.
	if a, err := st.capManager.Assess(caps); err != nil {
		findings = append(findings, exerciseFinding("capacity", executionplan.SeverityWarning, "", errorcodes.Ensure(err, "capacity_root_unusable"), nil))
	} else {
		details := map[string]string{"server_limit": strconv.Itoa(a.ServerLimit), "server_in_use": strconv.Itoa(a.ServerInUse), "devices": strconv.Itoa(len(a.Devices))}
		names := make([]string, 0, len(a.Devices))
		for name := range a.Devices {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			d := a.Devices[name]
			details["device."+name] = fmt.Sprintf("cap=%d in_use=%d", d.Cap, d.InUse)
		}
		severity := executionplan.SeverityInfo
		msg := fmt.Sprintf("server ledger %d of %d in use", a.ServerInUse, a.ServerLimit)
		if a.ServerInUse >= a.ServerLimit {
			severity = executionplan.SeverityWarning
			msg += "; a live run would wait for a slot"
		}
		findings = append(findings, exerciseFinding("capacity", severity, "", errorcodes.Errorf("capacity_assessment", "%s", msg), details))
	}

	// The report.
	errorsN, warningsN := 0, 0
	tally := func(fs []executionplan.Finding) {
		for _, f := range fs {
			switch f.Severity {
			case executionplan.SeverityError:
				errorsN++
			case executionplan.SeverityWarning:
				warningsN++
			}
		}
	}
	tally(findings)
	for _, t := range targets {
		tally(t.Findings)
	}
	outcome := records.OutcomeExercise
	if errorsN > 0 || byReadiness[records.ReadinessNotReady] > 0 {
		outcome = records.OutcomeNotReady
	}
	daemons := []executionplan.DaemonReadiness{}
	seen := map[string]bool{}
	for _, p := range req.Preparations {
		if !seen[p.ExecutionEndpoint] {
			seen[p.ExecutionEndpoint] = true
			daemons = append(daemons, p.Daemon)
		}
	}
	preparations := req.Preparations
	if preparations == nil {
		preparations = []executionplan.PreparationReport{}
	}
	pkg := req.Package
	timing := req.Timing
	validation := time.Since(validationStart).Nanoseconds()
	timing.DaemonValidationNS = &validation
	timing.TotalNS = 0
	for _, v := range []*int64{timing.DaemonPrepareNS, timing.DaemonDNSNS, timing.PackageTransferNS, timing.CommitNS, timing.DaemonValidationNS} {
		if v != nil {
			timing.TotalNS += *v
		}
	}
	report := records.PlanReport{
		SchemaVersion: records.PlanReportSchemaVersion, Kind: records.ReportExercise, GeneratedAt: time.Now(),
		Producer: producerInfo(), ProducerRole: records.ProducerDaemon, Operator: osutil.RecordOperator(req.Operator), ActivityID: st.id, JobID: st.id,
		Plan: plan, PlanDigest: plan.PlanDigest,
		Daemons: daemons, Preparations: preparations, CredentialPackage: &pkg,
		Targets: targets,
		Counts:  records.ReportCounts{Targets: len(targets), ByReadiness: byReadiness, ByAuthority: byAuthority, Commands: plan.CommandCount(), Errors: errorsN, Warnings: warningsN},
		Timing:  timing, Findings: findings, Outcome: outcome,
		JobSubmitted: true, TargetDataSubmitted: true, DeviceContacted: false, NextOperation: records.NextSubmitNewLiveJob,
	}
	reportPath := filepath.Join(st.folder.Path(), ExerciseReportName)
	failed := writeExerciseReport(st.folder, report)

	// Exit and error text: the report's failure, or the first error
	// finding's registry exit; exercise_not_ready names the outcome.
	exit, errText := failed.ExitCode, failed.Error
	if errText != "" {
		outcome = exerciseFailed
	} else if outcome == records.OutcomeNotReady {
		exit = exitcode.ExitDependencyError
		notReady := []string{}
		first := ""
		for i, t := range targets {
			for _, f := range t.Findings {
				if f.Severity != executionplan.SeverityError {
					continue
				}
				if first == "" {
					first = f.Code
				}
				if len(notReady) < 5 {
					notReady = append(notReady, fmt.Sprintf("%s: %s (%s)", plan.Targets[i].Device.CanonicalName, f.Message, f.Code))
				}
			}
		}
		for _, f := range findings {
			if f.Severity == executionplan.SeverityError {
				if first == "" {
					first = f.Code
				}
				if len(notReady) < 5 {
					notReady = append(notReady, fmt.Sprintf("%s (%s)", f.Message, f.Code))
				}
			}
		}
		if e, ok := errorcodes.Lookup(first); ok && e.Exit != 0 {
			exit = e.Exit
		}
		errText = errorcodes.Message(errorcodes.Errorf("exercise_not_ready", "%d of %d targets not ready; %s", byReadiness[records.ReadinessNotReady], len(targets), strings.Join(notReady, "; ")))
	}

	// Finalize: the empty record files, metrics, scoreboard, summary, audit.
	if err := st.store.Close(); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		errText = errorcodes.Message(errorcodes.Ensure(err, "output_store_close_failed"))
	}
	ended := time.Now()
	finalSnap := st.initial
	finalSnap.Status = "exercise"
	finalSnap.LastUpdatedAt, finalSnap.EndedAt, finalSnap.ElapsedNS = ended, &ended, ended.Sub(st.started).Nanoseconds()
	finalSnap.Counts = records.Counts{Total: len(plan.Targets), Completed: len(plan.Targets)}
	if outcome == exerciseFailed {
		finalSnap.Status, finalSnap.Counts = exerciseFailed, st.initial.Counts
	}
	stopHeartbeat()
	if err := st.scoreboardWriter.Write(finalSnap); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		errText = errorcodes.Message(errorcodes.Ensure(err, "scoreboard_write_failed"))
	}
	metric := st.sampler.Final(map[string]any{"devices": len(plan.Targets), "commands": plan.CommandCount(), "dispatch": plan.Dispatch.Mode, "output_bytes": int64(0), "mode": "exercise"}, map[string]any{}, map[string]any{"bytes": int64(0)}, []string{"exercise: no device was contacted"})
	if err := st.store.WriteMetrics(metric); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		errText = errorcodes.Message(errorcodes.Ensure(err, "output_metrics_write_failed"))
	}
	// Each device's outcome is its readiness, as device_counts counts it.
	accepted := st.accepted
	accepted.Devices = make([]records.SummaryDevice, len(targets))
	for i, tr := range targets {
		accepted.Devices[i] = records.SummaryDevice{Name: st.accepted.Devices[i].Name, Outcome: tr.Readiness}
	}
	summary := buildExerciseSummary(req, accepted, st.store.Paths(), reportPath, ended, exit, outcome, byReadiness, cancellationOf(ctx), st.auditSink.Status(), metric.Bottleneck, ping)
	reason, details := "no_device_contact", map[string]any{"device_contacted": false, "ready": byReadiness[records.ReadinessReady], "not_ready": byReadiness[records.ReadinessNotReady], "report": reportPath}
	if outcome == exerciseFailed {
		// The failure is the cause, no report is named, and no device started.
		summary.FinalStatus, summary.TerminalCauses = exerciseFailed, []string{errText}
		summary.DeviceCounts = map[string]int{"total": len(targets), "done": 0, "not_started": len(targets)}
		summary.Devices = deviceOutcomes(summary.Devices, plan.Targets, dispatch.Summary{}, nil, false)
		delete(summary.Paths, "exercise")
		reason, details = errText, map[string]any{"device_contacted": false}
	}
	// A job that failed keeps its first error.
	if err := st.store.WriteSummary(summary); err != nil && outcome != exerciseFailed {
		exit = exitcode.ExitOutputFailure
		errText = errorcodes.Message(errorcodes.Ensure(err, "output_summary_write_failed"))
		summary.ExitCode, summary.ExitName = exit, exitcode.ExitName(exit)
	}
	if err := writeActivityAudit(st.auditSink, req, st.id, "end", outcome, exit, reason, details); err != nil && exit == exitcode.ExitSuccess {
		exit = exitcode.ExitOutputFailure
		errText = errorcodes.Message(errorcodes.Ensure(err, "audit_write_failed"))
		summary.ExitCode, summary.ExitName = exit, exitcode.ExitName(exit)
		_ = st.store.WriteSummary(summary)
	}
	result.ExitCode, result.ExitName, result.Summary, result.Error = exit, exitcode.ExitName(exit), summary, errText
	return result
}

// writeExerciseReport names, checks, and writes the report in folder. The
// result is a failure's (FailedResult), or zero when the report is written.
func writeExerciseReport(folder osutil.Folder, report records.PlanReport) ActivityResult {
	var err error
	if report.ReportID, err = osutil.NewID(time.Now()); err != nil {
		return FailedResult("activity_id_generation_failed", err)
	}
	if err := report.Validate(); err != nil {
		return FailedResult("plan_report_invalid", err)
	}
	if err := folder.AtomicJSON(ExerciseReportName, report, osutil.OutputFileMode); err != nil {
		return FailedResult("output_manifest_write_failed", err)
	}
	return ActivityResult{}
}

// hostKeyState is the job's host-key policy resolution.
type hostKeyState struct {
	policy hostkey.Policy
	err    error
}

func exerciseHostKey(cfg interface {
	String(string) string
}, home, base string) hostKeyState {
	p, err := hostkey.Resolve(cfg.String("ssh.host-key-policy"), cfg.String("ssh.known-hosts-file"), home, base)
	return hostKeyState{policy: p, err: err}
}

// askEachOnce is systemssh.AskEachOnce for the job: a query that fails would
// else be asked again for every device, and one that hangs takes its whole
// timeout each time. A binary whose ask failed is one warning for the job in
// findings, naming the binary and its first failure.
func askEachOnce(cfg configload.Snapshot, findings *[]executionplan.Finding) func(binary string) sshalgorithms.Methods {
	ask, warned := systemssh.AskEachOnce(cfg), map[string]bool{}
	return func(binary string) sshalgorithms.Methods {
		m, failed := ask(binary)
		if len(failed) > 0 && !warned[binary] {
			warned[binary] = true
			*findings = append(*findings, exerciseFinding("transport", executionplan.SeverityWarning, "", failed[0], map[string]string{"binary": binary}))
		}
		return m
	}
}

// exerciseTarget runs the per-target checks. openssh answers for each
// OpenSSH (askEachOnce).
func exerciseTarget(req Request, t executionplan.ExecutionTarget, hk hostKeyState, openssh func(binary string) sshalgorithms.Methods, askpass string, askpassErr error, ping *icmpgate.Capability) records.TargetReport {
	cfg := req.Config
	tr := records.TargetReport{
		TargetID: t.TargetID, Findings: []executionplan.Finding{},
		Address:           records.AddressReport{Authority: t.AddressPlan.Authority, ResolutionActor: t.AddressPlan.ResolverContext, ClientCandidates: t.AddressPlan.ClientCandidates, DaemonCandidates: t.AddressPlan.DaemonCandidates, Selected: t.AddressPlan.Selected},
		CredentialBinding: records.CredentialBindingReport{Status: records.BindingUnresolved},
		IntendedPing:      IntendedPing(req.Config),
		IntendedTransport: records.IntendedTransport{Transport: t.Device.Transport, Port: exercisePort(t), SessionInitProfile: t.SessionInitProfile, Available: records.CheckNotChecked},
	}
	if tr.Address.ResolutionActor == "" {
		tr.Address.ResolutionActor = executionplan.ResolverContextClient
	}
	add := func(stage, severity string, err error, details map[string]string) {
		tr.Findings = append(tr.Findings, exerciseFinding(stage, severity, t.TargetID, err, details))
	}
	// The ICMP gate's capability, from the once-per-job
	// detection; nil when the gate is disabled.
	if ping != nil {
		if ping.Available {
			tr.IntendedPing.Capability, tr.IntendedPing.Method = records.CheckAvailable, ping.Method
			add("ping", executionplan.SeverityInfo, errorcodes.Errorf("icmp_assessment", "ICMP gate available via %s", ping.Method), map[string]string{"method": ping.Method})
		} else {
			tr.IntendedPing.Capability = records.CheckUnavailable
			add("ping", executionplan.SeverityError, errorcodes.Errorf("icmp_capability_unavailable", "the ICMP gate is enabled but %s", ping.Reason), nil)
		}
	}
	// The target's planning notices (a not-set or fallen-back platform) as
	// warning findings; readiness unchanged.
	tr.Findings = append(tr.Findings, NoticeFindings(t)...)
	// Credential binding: present in the package, provenance from the
	// projection only.
	if grant, ok := req.Grants.ForTarget(t.TargetID); !ok {
		add("credential_package", executionplan.SeverityError, errorcodes.Errorf("credential_resolution_failed", "target %s has no credential grant in the package", t.Device.CanonicalName), nil)
	} else if proj, err := grant.SafeProjection(); err != nil {
		add("credential_package", executionplan.SeverityError, errorcodes.Ensure(err, "credential_material_error"), nil)
	} else {
		matched := proj.MatchedOn
		tr.CredentialBinding = records.CredentialBindingReport{Status: records.BindingBound, CredentialID: proj.CredentialID, Policy: proj.Policy, Backend: proj.Backend, DeviceUsername: proj.DeviceUsername, MatchedOn: &matched}
	}
	// Transport: the executor's own selection, the algorithms an SSH kind
	// would offer the device, and the located helper for the system kind. No
	// session is opened, and the helper is not run.
	sel, err := transportselect.Resolve(cfg, "run", t.Device.TransportSelector)
	var offered sshalgorithms.Lists
	var offerErr error
	if err == nil && sel.Kind != transportselect.KindTelnet {
		offered, offerErr = exerciseOffer(cfg, t, sel, openssh)
	}
	details := map[string]string{"kind": sel.Kind}
	if sel.Binary != "" {
		details["binary"] = sel.Binary
	}
	switch {
	case err != nil:
		tr.IntendedTransport.Available = records.CheckUnavailable
		add("transport", executionplan.SeverityError, errorcodes.Ensure(err, "transport_unavailable"), nil)
	case sel.Kind == transportselect.KindTelnet && !cfg.Bool("security.allow-telnet"):
		tr.IntendedTransport.Available = records.CheckUnavailable
		add("transport", executionplan.SeverityError, errorcodes.Errorf("telnet_not_allowed", "device %s selects Telnet but security.allow-telnet is false", t.Device.CanonicalName), nil)
	case offerErr != nil:
		tr.IntendedTransport.Available = records.CheckUnavailable
		add("transport", executionplan.SeverityError, offerErr, details)
	case sel.Kind == transportselect.KindSystem && askpassErr != nil:
		tr.IntendedTransport.Available = records.CheckUnavailable
		add("transport", executionplan.SeverityError, errorcodes.Errorf("dependency_askpass_unavailable", "locate karvi-askpass: %w", askpassErr), details)
	default:
		tr.IntendedTransport.Available = records.CheckAvailable
		if sel.Kind == transportselect.KindSystem {
			details["helper"] = askpass
		}
		add("transport", executionplan.SeverityInfo, errorcodes.Errorf("transport_assessment", "%s transport available", sel.Kind), details)
	}
	// Host key, SSH kinds only.
	if err == nil && sel.Kind != transportselect.KindTelnet {
		if hk.err != nil {
			add("host_key", executionplan.SeverityError, errorcodes.Ensure(hk.err, "host_key_trust_store_unavailable"), nil)
		} else {
			tr.IntendedTransport.HostKeyPolicy = string(hk.policy.Mode)
			identity := hostkey.Identity(t.Device.CanonicalName, int(tr.IntendedTransport.Port))
			// The stored keys as the transport reads them, by the rule its
			// session follows: a device new to it is not enrolled.
			var policy hostkey.Policy
			var nameErr error
			if sel.Kind == transportselect.KindSystem {
				policy = systemssh.HostKeyPolicy(hk.policy, cfg, openssh(sel.Binary))
				nameErr = systemssh.CheckName(policy, identity)
			} else {
				policy = native.HostKeyPolicy(hk.policy, cfg.SSHAlgorithmsProhibit())
			}
			read, _, storeErr := policy.StoredTypes(identity)
			enrolled := len(read) > 0
			// The offer must hold an algorithm for a stored key.
			if storeErr == nil && offerErr == nil {
				_, storeErr = policy.AlgorithmsFor(offered[sshalgorithms.HostKey], read, identity)
			}
			// accept-new stores a new device's key, which refuses a name the
			// store line would misread (hostkey.Enroll).
			if storeErr == nil && !enrolled && policy.Mode == hostkey.AcceptNew {
				storeErr = hostkey.CheckIdentity(identity)
			}
			details := map[string]string{"enrolled": strconv.FormatBool(enrolled), "file": hk.policy.KnownHostsFile}
			switch {
			case nameErr != nil:
				add("host_key", executionplan.SeverityError, nameErr, details)
			case storeErr != nil && hk.policy.Mode != hostkey.Insecure:
				add("host_key", executionplan.SeverityError, errorcodes.Ensure(storeErr, "host_key_trust_store_unavailable"), details)
			case hk.policy.Mode == hostkey.Secure && !enrolled:
				add("host_key", executionplan.SeverityError, errorcodes.Errorf("host_key_not_enrolled", "secure policy: no host key is enrolled for %s [%s]:%d", t.Device.CanonicalName, t.AddressPlan.Selected, tr.IntendedTransport.Port), details)
			default:
				add("host_key", executionplan.SeverityInfo, errorcodes.Errorf("host_key_enrollment", "host key enrolled=%t under %s", enrolled, hk.policy.Mode), details)
			}
		}
	}
	tr.Readiness = records.ReadinessReady
	for _, f := range tr.Findings {
		if f.Severity == executionplan.SeverityError {
			tr.Readiness = records.ReadinessNotReady
			break
		}
	}
	return tr
}

// exerciseOffer is what a run's session would offer t over sel, an SSH kind:
// the executor's choice of t's lists, as the transport offers them; openssh
// answers for system's binary.
func exerciseOffer(cfg configload.Snapshot, t executionplan.ExecutionTarget, sel transportselect.Selection, openssh func(binary string) sshalgorithms.Methods) (sshalgorithms.Lists, error) {
	chosen, err := executor.SSHAlgorithms(cfg, t.Device, t.AddressPlan.Selected)
	if err != nil {
		return nil, err
	}
	if sel.Kind == transportselect.KindSystem {
		return systemssh.Offer(cfg, openssh(sel.Binary), chosen.Lists)
	}
	return native.Offered(chosen.Lists, cfg.SSHAlgorithmsProhibit())
}

// NoticeFindings is one warning finding per planning notice on the target,
// for the dry-run and exercise reports: the notice's code, message, and
// details, so the report shows why a device runs as the platform it does
// or why a key of the operator's is not offered.
func NoticeFindings(t executionplan.ExecutionTarget) []executionplan.Finding {
	out := []executionplan.Finding{}
	for _, n := range t.Notices {
		out = append(out, NoticeFinding(t.TargetID, n))
	}
	return out
}

// NoticeFinding is one planning notice as a warning finding: stage
// client_credential for a skipped operator key, platform for the rest.
func NoticeFinding(targetID string, n executionplan.TargetNotice) executionplan.Finding {
	details := map[string]string{}
	for k, v := range n.Details {
		details[k] = v
	}
	stage := "platform"
	if n.Code == "operator_key_skipped" {
		stage = "client_credential"
	}
	return executionplan.Finding{Code: n.Code, Severity: executionplan.SeverityWarning, Stage: stage, TargetID: targetID, Message: n.Message, Details: details}
}

// exerciseFinding builds a finding from a coded error so the registry's
// source scan sees the code emitted; the message is the error's text
// without its code (errorcodes.Text), which the finding's code field
// carries.
func exerciseFinding(stage, severity, targetID string, err error, details map[string]string) executionplan.Finding {
	code := errorcodes.Of(err)
	if code == "" {
		code = "transport_unavailable"
	}
	return executionplan.Finding{Code: code, Severity: severity, Stage: stage, TargetID: targetID, Message: errorcodes.Text(err), Details: details}
}

func exercisePort(t executionplan.ExecutionTarget) uint16 {
	if t.Device.Port != 0 {
		return t.Device.Port
	}
	if t.Device.Transport == transportselect.KindTelnet {
		return 23
	}
	return 22
}

// IntendedPing is a report's ICMP gate as the configuration has it, the
// capability not yet checked: the plan report's and the exercise's.
func IntendedPing(cfg configload.Snapshot) records.IntendedPing {
	return records.IntendedPing{Enabled: cfg.Bool("network.ping-targets"), Probes: executionplan.PingProbes, TimeoutNS: cfg.Duration("network.ping-timeout").Nanoseconds(), Capability: records.CheckNotChecked}
}

// exercisePingSummary is the exercise summary's ping block:
// the settings, the detected method and capability, counters at zero; nil
// when the gate is disabled.
func exercisePingSummary(cfg configload.Snapshot, ping *icmpgate.Capability) *records.PingSummary {
	if ping == nil {
		return nil
	}
	capability := records.CheckUnavailable
	if ping.Available {
		capability = records.CheckAvailable
	}
	return &records.PingSummary{Enabled: true, Method: ping.Method, Capability: capability, Probes: executionplan.PingProbes, TimeoutNS: cfg.Duration("network.ping-timeout").Nanoseconds(),
		Devices: map[string]int{records.PingDevicesGated: 0, records.PingDevicesProceed: 0, records.PingDevicesProceedDegraded: 0, records.PingDevicesSkip: 0, records.PingDevicesCapabilityUnavailable: 0}}
}

// buildExerciseSummary is the exercise's summary. cancellation is the block
// of the request for a cancel_job accepted before this point,
// nil otherwise; it is a record of the request only, and the final status
// stays exercised. A cancel accepted after this point is in the
// run.cancel audit event alone.
func buildExerciseSummary(req Request, accepted records.AcceptedSummary, paths output.Paths, reportPath string, end time.Time, code int, outcome string, byReadiness map[string]int, cancellation *records.Cancellation, auditStatus audit.Status, bottleneck map[string]any, ping *icmpgate.Capability) records.Summary {
	causes := []string{}
	if outcome == records.OutcomeNotReady {
		causes = append(causes, "exercise_not_ready")
	}
	files, out := summaryFiles(paths, 0)
	files["exercise"] = reportPath
	accepted.Paths = files
	return records.Summary{AcceptedSummary: accepted, EndedAt: end, DurationNS: end.Sub(accepted.StartedAt).Nanoseconds(), FinalStatus: "exercise", ExitCode: code, ExitName: exitcode.ExitName(code), TerminalCauses: causes, Ping: exercisePingSummary(req.Config, ping), Cancellation: cancellation,
		DeviceCounts: map[string]int{"total": len(req.Plan.Targets), "ready": byReadiness[records.ReadinessReady], "not_ready": byReadiness[records.ReadinessNotReady]}, RequestedCommandCounts: map[string]int{}, SessionInitCounts: map[string]int{}, Halt: map[string]any{"run_wide": "", "wave_gate": ""}, Output: out, AuditSinkStatus: map[string]any{"journald": auditStatus.Journald, "file": auditStatus.File, "warnings": auditStatus.Warnings}, Bottleneck: bottleneck, Recovery: map[string]any{"status": "not_required"}}
}
