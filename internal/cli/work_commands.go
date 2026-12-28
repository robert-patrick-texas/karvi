package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/commandfile"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/output"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/targetsource"
	"github.com/robert-patrick-texas/karvi/records"
)

// checkTargetSources refuses, before the read, what the target inputs'
// sources cannot be on their own: standard input read by more than one input
// (--cf -, and --tf - or a device of "-", which the parser records as a --tf
// -), and --tfr -.
func checkTargetSources(inv *Invocation, w io.Writer) (int, bool) {
	stdinUses := 0
	for _, s := range inv.Sources {
		if s.File && s.Value == "-" {
			stdinUses++
		}
	}
	for _, t := range inv.Targets {
		switch t.Kind {
		case "tf":
			if t.Value == "-" {
				stdinUses++
			}
		case "tfr":
			if t.Value == "-" {
				return inv.Global.usageError(w, "target_source_stdin_invalid", "--tfr - is not accepted; --tf - reads standard input"), false
			}
		}
	}
	if stdinUses > 1 {
		return inv.Global.usageError(w, "stdin_source_repeated", "standard input may be read by one input: one --cf -, --tf -, --target -, --tl -, or device -"), false
	}
	return 0, true
}

// addressAuthorities are run's and ssh check's --address-authority
// values, as typed, each checked before the configuration is read.
func addressAuthorities(inv *Invocation, w io.Writer) ([]string, int, bool) {
	authorities := inv.Strings(optAddrAuthorityRun)
	for _, raw := range authorities {
		if _, _, err := app.ParseAddressAuthority(raw); err != nil {
			return nil, inv.Global.reportError(w, errorcodes.Of(err), err), false
		}
	}
	return authorities, 0, true
}

// targetInputs converts the parsed target inputs into the assembly inputs:
// each keeps its command-line position, and a --tf or --tfr source is read
// here, after the read, so the daemon never opens an operator file. The
// source rules come from cfg: targets.empty-source and
// targets.recursion-max-depth. targets.max-created-names bounds the names a
// target value's ranges create (app.CheckCreatedNames): every command-line
// value is counted first, before any target file is read, and a file's or
// standard input's lines as they are read. Under targets.inventory-only a
// range creates nothing and is not counted.
func targetInputs(inv *Invocation, cfg configload.Snapshot, streams app.IO) ([]records.TargetInput, int, bool) {
	emptyRule, maxDepth := cfg.String("targets.empty-source"), cfg.Int("targets.recursion-max-depth")
	maxCreated, counted := cfg.Int("targets.max-created-names"), !cfg.Bool("targets.inventory-only")
	for _, t := range inv.Targets {
		if t.Kind != "target" || !counted {
			continue
		}
		if err := app.CheckCreatedNames(t.Label, t.Value, maxCreated); err != nil {
			return nil, inv.Global.reportError(streams.Stderr, "target_created_names_exceeded", err), false
		}
	}
	inputs := make([]records.TargetInput, 0, len(inv.Targets))
	for _, t := range inv.Targets {
		switch t.Kind {
		case "tf", "tfr":
			var names []string
			var err error
			switch {
			case t.Value == "-":
				names, err = targetsource.Lines(streams.Stdin, "standard input")
			case t.Kind == "tf":
				names, err = targetsource.Read(t.Value, targetsource.Options{})
			default:
				names, err = targetsource.Read(t.Value, targetsource.Options{Recursive: true, MaxDepth: maxDepth})
			}
			if err != nil {
				return nil, inv.Global.reportError(streams.Stderr, "target_source_unreadable", err), false
			}
			source := t.Value
			if source == "-" {
				source = "standard input"
			}
			for _, name := range names {
				if err := checkSelector("target file "+source+" entry", name, false); err != nil {
					return nil, inv.Global.reportError(streams.Stderr, "target_selector_pattern_invalid", err), false
				}
				if !counted {
					continue
				}
				if err := app.CheckCreatedNames("target file "+source+" entry", name, maxCreated); err != nil {
					return nil, inv.Global.reportError(streams.Stderr, "target_created_names_exceeded", err), false
				}
			}
			if len(names) == 0 {
				what := "target file"
				if t.Kind == "tfr" {
					what = "target folder tree"
				} else if t.Value == "-" {
					what = "standard input"
				} else if info, statErr := os.Stat(t.Value); statErr == nil && info.IsDir() {
					what = "target folder"
				}
				if emptyRule == "error" {
					return nil, inv.Global.reportError(streams.Stderr, "target_source_empty", errorcodes.Errorf("target_source_empty", "%s %s yields no targets (targets.empty-source is error)", what, t.Value)), false
				}
				jobexec.WriteWarning(streams.Stderr, cfg, fmt.Sprintf("%s %s yields no targets; continuing with the other inputs", what, t.Value))
			}
			inputs = append(inputs, records.TargetInput{Kind: "names", Names: names, Source: t.Value})
		case "all":
			inputs = append(inputs, records.TargetInput{Kind: "all"})
		default: // target, site, device-group, platform
			inputs = append(inputs, records.TargetInput{Kind: t.Kind, Value: t.Value})
		}
	}
	return inputs, 0, true
}

// shortcut is the device word of `karvi DEVICE` for login and command
// (EXAMPLES chapter 71), with the command word one slip from it; empty when
// the line began with a command.
func (inv *Invocation) shortcut() app.Shortcut {
	if len(inv.Targets) == 0 || !inv.Targets[0].Shortcut {
		return app.Shortcut{}
	}
	word := inv.Targets[0].Value
	return app.Shortcut{Word: word, Near: nearCommand(word)}
}

func checkPort(inv *Invocation, w io.Writer) (int, bool) {
	port := inv.Int(optPort)
	if inv.Set(optPort) && (port < 1 || port > 65535) {
		return inv.Global.usageError(w, "port_out_of_range", "--port must be 1..65535, got %d", port), false
	}
	return 0, true
}

// checkExclusive refuses two flags given together under code: --border with
// --noborder (border_options_conflict), --of with --nof
// (output_options_conflict).
func checkExclusive(inv *Invocation, w io.Writer, code string, a, b *option) (int, bool) {
	if inv.Flag(a) && inv.Flag(b) {
		return inv.Global.usageError(w, code, "--%s and --%s are mutually exclusive", a.name, b.name), false
	}
	return 0, true
}

func checkBorders(inv *Invocation, w io.Writer) (int, bool) {
	return checkExclusive(inv, w, "border_options_conflict", optBorder, optNoBorder)
}

// checkLive refuses, beside --live, the options that shape the text display
// it replaces: --format jsonl or json, --echo, --border, --noborder,
// --gather, and --prefix. It comes before the other display checks but
// the --border and --noborder pair (checkBorders), so a line such as
// --live --gather --nof names --live, the mode chosen (DECISIONS point 1,
// settled at S6, gather-2026-11).
func checkLive(inv *Invocation, w io.Writer) (int, bool) {
	if !inv.Flag(optLive) {
		return 0, true
	}
	if format := inv.String(optFormat); format != "" && format != "text" {
		return inv.Global.usageError(w, "live_option_conflict", "--live and --format %s are mutually exclusive", format), false
	}
	for _, o := range []*option{optEcho, optBorder, optNoBorder, optGather, optPrefix} {
		if code, ok := checkExclusive(inv, w, "live_option_conflict", optLive, o); !ok {
			return code, false
		}
	}
	return 0, true
}

// checkGather refuses --gather (the flag; --gather=false asks for today's
// display and is never refused) beside what leaves the gathered display
// nowhere to show it or nothing to read back, gather_option_conflict, in
// this order: --format jsonl or json (a gathered JSON has no reader; a
// script groups by output_sha256), --echo (DECISIONS point 3), --detach
// and --follow=false (nothing shown; the job's display gathered later by
// job follow), and --nof (no commands.jsonl to read back, point 4), each
// as far as the word has it (command has neither --detach nor --follow;
// job follow has --format and --echo alone, jobFollow calling it before
// the job ID's check). A configuration that keeps no commands.jsonl is
// refused after the read (checkGatherRecords), on run and command; on job
// follow a job that kept none is refused when the follow learns it (app,
// DECISIONS point 4, settled at S6). The key set true is never refused:
// it shapes the text display alone, so a site's true never breaks a
// script's --format jsonl (point 1). --dry-run and --exercise are
// accepted, a rehearsal taking the real line (point 1, settled at S6).
func checkGather(inv *Invocation, w io.Writer) (int, bool) {
	if !inv.Flag(optGather) {
		return 0, true
	}
	if beside := shownBeside(inv, optEcho, optDetach, optFollow, optNof); beside != "" {
		return inv.Global.usageError(w, "gather_option_conflict", "--gather and %s are mutually exclusive", beside), false
	}
	return 0, true
}

// checkPrefix refuses --prefix (the flag; --prefix=false is never
// refused) beside what line mode cannot take, prefix_option_conflict, in
// this order: --format jsonl or json, --border and --noborder (line mode
// draws no border), --detach and --follow=false (nothing shown), as far as
// the word has each (DECISIONS point 6; job follow has --format, --border,
// and --noborder). Line mode needs no file, so --nof and a configuration
// keeping no commands.jsonl are accepted; the key set true is never
// refused.
func checkPrefix(inv *Invocation, w io.Writer) (int, bool) {
	if !inv.Flag(optPrefix) {
		return 0, true
	}
	if beside := shownBeside(inv, optBorder, optNoBorder, optDetach, optFollow); beside != "" {
		return inv.Global.usageError(w, "prefix_option_conflict", "--prefix and %s are mutually exclusive", beside), false
	}
	return 0, true
}

// shownBeside is the first option on the line that a display option is
// refused beside, as the refusal names it: --format jsonl or json first,
// then each of others in order, a flag given true (--echo), --follow
// given false (--follow=false, as checkLiveRun judges it); empty when the
// line gives none. An option the word does not have is never given.
func shownBeside(inv *Invocation, others ...*option) string {
	if format := inv.String(optFormat); format != "" && format != "text" {
		return "--format " + format
	}
	for _, o := range others {
		switch {
		case o == optFollow:
			if inv.Set(optFollow) && !inv.Flag(optFollow) {
				return "--follow=false"
			}
		case inv.Flag(o):
			return longName(o)
		}
	}
	return ""
}

// checkGatherRecords refuses --gather where the read configuration keeps
// no commands.jsonl, the file the gathered display reads each group's
// answer back from at the job's end (DECISIONS point 4):
// gather_option_conflict, the key that decided it named with its value
// and where it was set (a file's line, a KARVI__ variable, a --set), as
// liveDispatch names dispatch.default. output.SkippedFiles, the one rule
// for a job's files, decides; output.persist-command first, as the rule
// reads it, else output.files.commands-jsonl. The first ends with
// ofRemedy's hint; the second takes none (--of does not set it). After
// the read, so on every word and under --dry-run and --exercise alike (a
// rehearsed line is refused as the real one), before a credential is
// asked for or a daemon reached; --nof was refused before the read
// (checkGather). The key set true keeps today's display there instead,
// unrefused (point 1).
func checkGatherRecords(inv *Invocation, cfg configload.Snapshot, crun bool, w io.Writer) (int, bool) {
	if !inv.Flag(optGather) || !output.SkippedFiles(cfg, crun).CommandsJSONL {
		return 0, true
	}
	key := "output.files.commands-jsonl"
	remedy := ""
	if !cfg.Bool("output.persist-command") {
		key, remedy = "output.persist-command", ofRemedy(cfg)
	}
	v, _ := cfg.Provenance(key)
	return inv.Global.usageError(w, "gather_option_conflict", "--gather and %s = false at %s are mutually exclusive%s", key, v.Source, remedy), false
}

// checkExerciseFolder refuses --exercise where the read configuration
// keeps no job folder (planner.OutputFilesOn: output.persist-command
// false), the exercise report being a file in it: run_mode_conflict, as
// --nof beside --exercise is before the read, the key named with its
// value and where it was set, as checkGatherRecords names it, and
// ofRemedy's hint. After the read and before checkGatherRecords, so
// --gather --exercise under the key false is this refusal; before a
// credential is asked for or a daemon reached. The daemon's own check
// (jobexec) names the values alone: it sees no source and no option.
func checkExerciseFolder(inv *Invocation, cfg configload.Snapshot, w io.Writer) (int, bool) {
	if !inv.Flag(optExercise) || planner.OutputFilesOn(cfg) {
		return 0, true
	}
	v, _ := cfg.Provenance("output.persist-command")
	return inv.Global.usageError(w, "run_mode_conflict", "--exercise with output.persist-command = false at %s: the exercise report is a file in the job folder%s", v.Source, ofRemedy(cfg)), false
}

// ofRemedy is the end of a refusal under output.persist-command = false
// (checkGatherRecords, checkExerciseFolder): "; --of" where --of would
// take effect (it makes persistence true), the key set by a file or a
// KARVI__ variable and not locked; after a --set of the key, which beats
// --of (the same line again), or under a site's lock, which refuses it
// (exit 3), empty, the message naming the key and its source alone
// (settled at S6 for --gather, gather-2026-11, DECISIONS point 4; at S7
// for --exercise).
func ofRemedy(cfg configload.Snapshot) string {
	v, _ := cfg.Provenance("output.persist-command")
	if v.Source.Layer == "set" || cfg.Locked("output.persist-command") {
		return ""
	}
	return "; --of"
}

// collectionOptionsError is the check of the collection options' values,
// shared by the handlers and by stream mode when a line is read: a bare
// --cd or --fs (or one given = and nothing) is refused, the value
// attaching with = alone, and a suffix that cannot be appended to a file
// name is crun_suffix_invalid.
func collectionOptionsError(inv *Invocation) error {
	if inv.Set(optCd) && inv.String(optCd) == "" {
		return missingValue(optCd)
	}
	if inv.Set(optFs) {
		// A bare --fs and --fs= are one to the parser, as --cd's are.
		suffix := inv.String(optFs)
		if suffix == "" {
			return missingValue(optFs)
		}
		if problem := executionplan.SuffixProblem(suffix); problem != "" {
			return errorcodes.Errorf("crun_suffix_invalid", "--fs=%q %s; the suffix is appended as written to each collection file's name, so it is not empty and holds no /, NUL, or control character", suffix, problem)
		}
	}
	return nil
}

// exclusiveOptionsError refuses both of --ipv4 and --ipv6, --ping and
// --noping, or --credenv and --credcsv, a stream's own options counted for
// each of its lines, and --credcsv with no FILE.
func exclusiveOptionsError(inv *Invocation) error {
	if inv.Set(optCredCSV) && strings.TrimSpace(inv.String(optCredCSV)) == "" {
		return missingValue(optCredCSV)
	}
	g := inv.global()
	switch {
	case g.ipv4 && g.ipv6:
		return errorcodes.Errorf("address_family_conflict", "--ipv4/--4 and --ipv6/--6 are mutually exclusive")
	case inv.Flag(optPing) && inv.Flag(optNoPing):
		return errorcodes.Errorf("ping_flag_conflict", "--ping and --noping are mutually exclusive")
	case g.credEnv && g.credCSV != "":
		return errorcodes.Errorf("credential_options_conflict", "--credenv and --credcsv are mutually exclusive")
	}
	return nil
}

// collection is what the collection options ask for: the word (a crun
// always, a run or command given --cd or --fs, empty otherwise), the
// suffix, and whether --fs implied --cd=. (named in a directory failure).
type collection struct {
	word, suffix string
	implied      bool
}

// collectionOptions applies --cd=PATH as crun.directory, a flag-origin
// value as --of=PATH is output.root (a site that locks the key refuses
// it); on run and command, --fs without --cd is --cd=., the working
// directory, while a crun's --fs alone keeps crun.directory.
func collectionOptions(inv *Invocation, word string, flags map[string]configload.FlagValue) collection {
	c := collection{suffix: inv.String(optFs)}
	path, source := inv.String(optCd), longName(optCd)
	if path == "" && c.suffix != "" && word != "crun" {
		path, c.implied, source = ".", true, longName(optFs)
	}
	if path != "" {
		setKey(flags, source, "crun.directory", path)
	}
	if word == "crun" || path != "" {
		c.word = word
	}
	return c
}

// impliedDirectory names the directory --fs implied in a failure to
// resolve or prepare it, so the operator sees which option asked for it.
func (c collection) impliedDirectory(result *app.ActivityResult) {
	if c.implied && strings.HasPrefix(result.Error, "crun_directory_not_writable:") {
		result.Error += " (the working directory, implied by --fs)"
	}
}

// outputOptions applies --nof and --of[=PATH] as flag-origin configuration
// values, so a site that locks a key refuses the option as it refuses any
// other origin
// (config_lock_violation). --nof is output.persist-command=false and --of
// is the opposite, for command and run alike, on every path: the plan
// carries the value to whoever runs the job. --of=PATH is output.root for
// the invocation, resolved as the key is: ~ expanded, a relative path from
// the working directory.
func outputOptions(inv *Invocation, flags map[string]configload.FlagValue) {
	if inv.Flag(optNof) {
		setKey(flags, longName(optNof), "output.persist-command", false)
	}
	if inv.Set(optOf) {
		setKey(flags, longName(optOf), "output.persist-command", true)
	}
	if path := inv.String(optOf); path != "" {
		setKey(flags, longName(optOf), "output.root", path)
	}
}

// displayOptions writes the display keys --gather and --prefix set for
// the invocation, whenever given, as --order writes dispatch.order: true,
// or false from --gather=false and --prefix=false, which turn a site's
// true off (DECISIONS point 1, its precedent corrected at S6; not --echo's
// field ORed with its key). The plan holds no field copying a key (settled
// at S2): the run's renderer, in process or the daemon follow's, and the
// dry run's plan read the value from the invocation's configuration. The
// keys are the word's family, as its header and footer are:
// display.run.gather and display.run.prefix on run, crun, and a stream's
// lines (run's handler), display.command.gather and display.command.prefix
// on command (settled at S3c); on job follow (word "follow") run's, which
// show every job, a command's too. A site's lock on the key refuses either
// form at the read (config_lock_violation, the source the option), and
// --set, applied after this layer, beats it.
func displayOptions(inv *Invocation, word string, flags map[string]configload.FlagValue) {
	gather, prefix := "display.run.gather", "display.run.prefix"
	if word == "command" {
		gather, prefix = "display.command.gather", "display.command.prefix"
	}
	if inv.Set(optGather) {
		setKey(flags, longName(optGather), gather, inv.Flag(optGather))
	}
	if inv.Set(optPrefix) {
		setKey(flags, longName(optPrefix), prefix, inv.Flag(optPrefix))
	}
}

// continueOptions writes execution.halt-device-on-command-error false
// when the device's later commands run past an error: for
// --continue-device-on-error, or for the crun word, which always does,
// each named as the source a lock's refusal or config show gives.
func continueOptions(inv *Invocation, word string, flags map[string]configload.FlagValue) {
	switch {
	case word == "crun":
		setKey(flags, "crun", "execution.halt-device-on-command-error", false)
	case inv.Flag(optContinue):
		setKey(flags, longName(optContinue), "execution.halt-device-on-command-error", false)
	}
}

func commandCommand(ctx context.Context, inv *Invocation, streams app.IO) int {
	if code, ok := checkPort(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkBorders(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkLive(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkGather(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkPrefix(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkExclusive(inv, streams.Stderr, "output_options_conflict", optOf, optNof); !ok {
		return code
	}
	if err := collectionOptionsError(inv); err != nil {
		return inv.Global.reportError(streams.Stderr, errorcodes.Of(err), err)
	}
	if code, ok := checkTargetSources(inv, streams.Stderr); !ok {
		return code
	}
	set, code, ok := commandPlan(inv, streams)
	if !ok {
		return code
	}
	common, collection, code, ok := workRead(inv, "command", streams.Stderr)
	if !ok {
		return code
	}
	if code, ok := checkGatherRecords(inv, common.Config, false, streams.Stderr); !ok {
		return code
	}
	inputs, code, ok := targetInputs(inv, common.Config, streams)
	if !ok {
		return code
	}
	format := inv.String(optFormat)
	if format == "" {
		format = "text"
	}
	result := app.ExecuteCommand(ctx, app.CommandOptions{Collection: collection.word, Suffix: collection.suffix, CommonOptions: common, Targets: inputs, Excludes: inv.Strings(optExclude), Address: inv.String(optAddress), Platform: inv.String(optPlatform), Transport: inv.String(optTransport), Port: inv.Int(optPort), AddressAuthority: inv.String(optAddrAuthority), Commands: set.commands, CommandsFiles: commandsFileNames(inv), TargetCommands: set.perTarget, CommandFolders: set.folders, BlindReturns: set.decl.returns, Blind: set.decl.blind, Expectations: set.decl.expect, Timeouts: set.decl.timeouts, MaxBytes: set.decl.maxBytes, Sleeps: set.decl.sleeps, Sudo: set.decl.sudo, Format: format, Echo: inv.Flag(optEcho), DynamicBorder: inv.Flag(optBorder), NoBorder: inv.Flag(optNoBorder), Live: inv.Flag(optLive), Shortcut: inv.shortcut()}, streams)
	collection.impliedDirectory(&result)
	inv.Global.printResultError(result, streams.Stderr)
	return result.ExitCode
}

// workRead is command's and run's read, after every refusal their command
// line can be given without it: the keys their options set (the
// invocation's, --blind-wait, --nof and --of, the continue option or the
// crun word, the collection directory, and --gather and --prefix)
// gathered, then the one read.
func workRead(inv *Invocation, word string, stderr io.Writer) (app.CommonOptions, collection, int, bool) {
	flags := inv.flags()
	if inv.Set(optBlindWait) {
		setKey(flags, longName(optBlindWait), "execution.blind-wait", inv.Duration(optBlindWait).String())
	}
	outputOptions(inv, flags)
	continueOptions(inv, word, flags)
	displayOptions(inv, word, flags)
	c := collectionOptions(inv, word, flags)
	if code, ok := liveOptions(inv, word, flags, stderr); !ok {
		return app.CommonOptions{}, c, code, false
	}
	common, code, ok := inv.read(flags, stderr)
	return common, c, code, ok
}

// liveOptions makes a --live run serial (a command has one device): when the
// configuration says another mode, dispatch.default is set to serial from
// --live in the lock-aware cli layer, as --ds sets it, so that a site's lock
// on the key refuses the run in the read that follows; another mode from
// --set is refused here. An explicit --dispatch was judged before
// (checkLiveRun). A configuration that does not read is left to that read
// to report.
func liveOptions(inv *Invocation, word string, flags map[string]configload.FlagValue, stderr io.Writer) (int, bool) {
	if word == "command" || !inv.Flag(optLive) || inv.Set(optDispatch) {
		return 0, true
	}
	reading := inv.Global.reading
	if reading == nil {
		r, err := app.ReadConfigFiles(app.ConfigRequest{Roots: inv.Global.configs, Sets: inv.Global.sets})
		if err != nil {
			return 0, true
		}
		reading = &r
	}
	cfg, _, err := reading.Snapshot(flags, nil)
	if err != nil {
		return 0, true
	}
	set, err := liveDispatch(cfg)
	if err != nil {
		return inv.Global.reportError(stderr, "live_option_conflict", err), false
	}
	if set {
		setKey(flags, longName(optLive), "dispatch.default", "serial")
	}
	return 0, true
}

// liveDispatch says whether a --live run's configuration needs
// dispatch.default set to serial: not when it says serial; refused when
// --set says another mode.
func liveDispatch(cfg configload.Snapshot) (bool, error) {
	mode := cfg.String("dispatch.default")
	if mode == "serial" {
		return false, nil
	}
	if v, _ := cfg.Provenance("dispatch.default"); v.Source.Layer == "set" {
		return false, errorcodes.Errorf("live_option_conflict", "--live and dispatch.default = %q at %s are mutually exclusive", mode, v.Source)
	}
	return true, nil
}

// checkLiveRun refuses --live on a run that has no display in this process
// or runs devices side by side: without --no-daemon, with --dry-run,
// --exercise, or --follow=false, and with a dispatch other than serial.
func checkLiveRun(inv *Invocation, w io.Writer) (int, bool) {
	if !inv.Flag(optLive) {
		return 0, true
	}
	for _, o := range []*option{optDryRun, optExercise} {
		if code, ok := checkExclusive(inv, w, "live_option_conflict", optLive, o); !ok {
			return code, false
		}
	}
	if !inv.Flag(optNoDaemon) {
		return inv.Global.usageError(w, "live_option_conflict", "--live without --no-daemon; add --no-daemon"), false
	}
	if inv.Set(optFollow) && !inv.Flag(optFollow) {
		return inv.Global.usageError(w, "live_option_conflict", "--live and --follow=false are mutually exclusive"), false
	}
	if mode := inv.String(optDispatch); inv.Set(optDispatch) && mode != "serial" {
		return inv.Global.usageError(w, "live_option_conflict", "--live and --dispatch %s are mutually exclusive", mode), false
	}
	return 0, true
}

// declarations are the per-command interactive-prompt lists the client
// interprets once and the plan carries: the blind returns, the tolerance
// flags, and the
// expect-and-send declarations, each command's own timeout and byte
// limit (0 the job's), the --sleep waited before it (0 none), and its
// root flag (--sudo), each empty when no command has any.
type declarations struct {
	returns  []int
	blind    []bool
	expect   [][]executionplan.Expectation
	timeouts []int64
	maxBytes []int64
	sleeps   []int64
	sudo     []bool
}

// commandSet is a run's commands: one list for every target, the commands
// and their declarations, or, with a --cf folder on the line, perTarget,
// which planning calls for each target once the targets are known, and
// the folders as given.
type commandSet struct {
	commands  []string
	decl      declarations
	perTarget planner.TargetCommands
	folders   []string
}

// commandPlan returns the device commands in the order the command line
// gives their sources, a --cmd its command and a --cf its file's lines
// (EXAMPLES chapter 79), and their declarations after declarationLists. A
// --sleep, or a file line that is one (commandfile.SleepLine; sent as
// written under --literal), is no command: it is waited before the next
// command, the sleeps in a row adding up, and one with no command after it
// is refused (sleep_without_command; EXAMPLES chapter 95). A --sudo, or a
// file line that is one (commandfile.SudoLine; sent as written under
// --literal), is a root command (EXAMPLES chapter 96).
// The parser has already ensured at least one source and placed every
// declaration on the --cmd before it (or the freeform command), so a file's
// lines carry none; each declaration's source is turned into its command's
// place in the list. A --cf file is read here; a --cf folder is read at
// planning, each target's file in it, by the set's perTarget.
func commandPlan(inv *Invocation, streams app.IO) (commandSet, int, bool) {
	files := make([][]string, len(inv.Sources))
	folder := make([]bool, len(inv.Sources))
	var folders []string
	for i, s := range inv.Sources {
		if !s.File {
			continue
		}
		if info, err := os.Stat(s.Value); s.Value != "-" && err == nil && info.IsDir() {
			folder[i], folders = true, append(folders, s.Value)
			continue
		}
		lines, err := loadCommandsFile(s.Value, streams.Stdin)
		if err != nil {
			return commandSet{}, inv.Global.reportError(streams.Stderr, "commands_file_unreadable", err), false
		}
		files[i] = lines
	}
	literal := inv.Flag(optLiteral)
	// build is the list for one name in the folders: the sources in order,
	// a folder's file for the name in its place.
	build := func(name string) ([]string, declarations, error) {
		var list commandfile.List
		addLines := func(path string, lines []string) error {
			for n, line := range lines {
				if err := list.Line(line, literal); err != nil {
					return errorcodes.Errorf(errorcodes.Of(err), "commands file %s line %d: %s", path, n+1, errorcodes.Text(err))
				}
			}
			return nil
		}
		at := make([]int, len(inv.Sources)) // each source's first command, one-based
		var lacking []string                // the folders without name's file
		for i, s := range inv.Sources {
			at[i] = len(list.Commands) + 1
			switch {
			case s.Sleep:
				d, _ := commandfile.SleepDuration(s.Value) // the parser checked it
				list.Sleep(d)
			case !s.File:
				list.Add(s.Value, s.Sudo)
			case folder[i]:
				path := filepath.Join(s.Value, name)
				lines, err := loadCommandsFile(path, nil)
				if errors.Is(err, fs.ErrNotExist) {
					if !slices.ContainsFunc(lacking, func(l string) bool { return filepath.Clean(l) == filepath.Clean(s.Value) }) {
						lacking = append(lacking, s.Value)
					}
					continue
				}
				if err != nil {
					return nil, declarations{}, err
				}
				if err := addLines(path, lines); err != nil {
					return nil, declarations{}, err
				}
			default:
				if err := addLines(s.Value, files[i]); err != nil {
					return nil, declarations{}, err
				}
			}
		}
		if lacking != nil {
			return nil, declarations{}, &planner.MissingCommandsFile{Folders: lacking, Name: name}
		}
		if d := list.Pending(); d > 0 {
			return nil, declarations{}, errorcodes.Errorf("sleep_without_command", "a --sleep of %s comes after the last command; a sleep waits before the next command, so put one after it or remove the sleep", d)
		}
		decls := make([]Declaration, len(inv.Declarations))
		for i, d := range inv.Declarations {
			if d.Command >= 1 && d.Command <= len(at) {
				d.Command = at[d.Command-1]
			}
			decls[i] = d
		}
		decl, err := declarationLists(list.Commands, decls, literal)
		decl.sleeps, decl.sudo = list.SleepsNS(), list.Sudo()
		return list.Commands, decl, err
	}
	if len(folders) == 0 {
		commands, decl, err := build("")
		if err != nil {
			return commandSet{}, inv.Global.reportError(streams.Stderr, errorcodes.Of(err), err), false
		}
		return commandSet{commands: commands, decl: decl}, 0, true
	}
	perTarget := func(name string) (executionplan.CommandList, error) {
		commands, decl, err := build(name)
		if err != nil {
			return executionplan.CommandList{}, err
		}
		return executionplan.CommandList{Commands: commands, BlindReturns: decl.returns, Blind: decl.blind, Expectations: decl.expect, TimeoutsNS: decl.timeouts, MaxBytes: decl.maxBytes, SleepsNS: decl.sleeps, Sudo: decl.sudo}, nil
	}
	return commandSet{perTarget: perTarget, folders: folders}, 0, true
}

// commandsFileNames are the --cf paths as given, in order: the planner keeps
// their base names for the scoreboard.
func commandsFileNames(inv *Invocation) []string {
	var names []string
	for _, s := range inv.Sources {
		if s.File {
			names = append(names, s.Value)
		}
	}
	return names
}

// declarationLists applies the escape rule and the declarations to the
// command list and returns each command's blind returns, its tolerance flag,
// its expectations, its timeout, and its byte limit, each empty when no
// command has any. The commands
// are edited in place: a command's trailing \r sequences are removed and
// counted; nothing else in the text is interpreted, so a malformed escape
// has no case; literal sends every command as written. Each declaration has
// been placed by the parser on a command (Declaration.Command, one-based).
//
// The rules, one command at a time, each a usage error before any
// connection: a trailing escape and --blind-return on one command, or
// --blind-return twice, contradict (blind_return_conflict); a count outside
// 0..executionplan.BlindReturnsMax, from the option or the escapes, is
// blind_return_out_of_range; more than executionplan.ExpectationsMax
// declarations is expect_too_many; and blind returns beside a declaration is
// expect_with_blind_return, since typed-ahead returns and answered prompts on
// one command reproduce the miscount hazard, and the expectations cover
// every case the returns do. --timeout or --maxbytes twice on one command
// is declaration_repeated; --timeout on a blind command (the flag, a count,
// or the escape) is timeout_with_blind, the blind wait being that command's
// own; the parser checked each bound's range. A count above zero, or a
// trailing escape, implies the tolerance, so the flag is set beside it (the
// plan's Validate refuses a count without its flag); --blind sets the flag
// alone, the command then awaited for the blind wait with no return written.
// --blind-return 0 declares nothing, as at D3.
func declarationLists(commands []string, decls []Declaration, literal bool) (declarations, error) {
	counts := make([]int, len(commands))
	flags := make([]bool, len(commands))
	expect := make([][]executionplan.Expectation, len(commands))
	for i := range commands {
		expect[i] = []executionplan.Expectation{}
	}
	escaped := make([]bool, len(commands)) // the command ended in \r sequences
	if !literal {
		var err error
		if counts, escaped, err = commandfile.CutReturns(commands, executionplan.BlindReturnsMax); err != nil {
			return declarations{}, err
		}
	}
	timeouts := make([]int64, len(commands)) // nanoseconds; 0 the job's
	maxBytes := make([]int64, len(commands)) // 0 the job's
	optioned := make([]bool, len(commands))  // the command was given --blind-return
	for _, d := range decls {
		i := d.Command - 1
		if i < 0 || i >= len(commands) {
			// The parser places every declaration; a record outside the
			// list is a programming error, reported rather than dropped.
			return declarations{}, errorcodes.Errorf("declaration_before_command", "--%s is not placed on a command", d.Option)
		}
		switch d.Option {
		case "blind-return":
			n, _ := strconv.Atoi(d.Value) // the parser checked the integer
			switch {
			case escaped[i]:
				return declarations{}, errorcodes.Errorf("blind_return_conflict", "command %d ends in %s sequences and is given --blind-return; write one or the other", i+1, commandfile.Escape)
			case optioned[i]:
				return declarations{}, errorcodes.Errorf("blind_return_conflict", "command %d is given --blind-return more than once", i+1)
			case n < 0 || n > executionplan.BlindReturnsMax:
				return declarations{}, errorcodes.Errorf("blind_return_out_of_range", "--blind-return must be 0..%d, got %d", executionplan.BlindReturnsMax, n)
			}
			counts[i], optioned[i] = n, true
		case "blind":
			flags[i] = true
		case "expect":
			pattern, response, _ := splitExpect(d.Value) // the parser checked the grammar
			if len(expect[i]) == executionplan.ExpectationsMax {
				return declarations{}, errorcodes.Errorf("expect_too_many", "command %d is given more than %d --expect declarations", i+1, executionplan.ExpectationsMax)
			}
			expect[i] = append(expect[i], executionplan.Expectation{Pattern: pattern, Response: response})
		case "timeout":
			if timeouts[i] != 0 {
				return declarations{}, errorcodes.Errorf("declaration_repeated", "command %d is given --timeout more than once", i+1)
			}
			dur, _ := time.ParseDuration(d.Value) // the parser checked the form and range
			timeouts[i] = int64(dur)
		case "maxbytes":
			if maxBytes[i] != 0 {
				return declarations{}, errorcodes.Errorf("declaration_repeated", "command %d is given --maxbytes more than once", i+1)
			}
			maxBytes[i], _ = strconv.ParseInt(d.Value, 10, 64) // the parser checked the form and range
		}
	}
	// Each list is one entry per command, or empty when no command has
	// any: the counts and the flags travel together (a blind command with
	// no returns still needs its flag), the expectations on their own.
	blindUsed, expectUsed, timeoutUsed, maxBytesUsed := false, false, false, false
	for i := range commands {
		if (escaped[i] || optioned[i]) && len(expect[i]) > 0 {
			return declarations{}, errorcodes.Errorf("expect_with_blind_return", "command %d carries blind returns and an --expect declaration; a command takes one or the other, and --blind alone declares the tolerance beside --expect", i+1)
		}
		flags[i] = flags[i] || counts[i] > 0
		if flags[i] && timeouts[i] != 0 {
			return declarations{}, errorcodes.Errorf("timeout_with_blind", "command %d is blind (--blind, --blind-return, or a trailing %s) and is given --timeout; a blind command waits for execution.blind-wait (--blind-wait), not a timeout", i+1, commandfile.Escape)
		}
		blindUsed = blindUsed || flags[i]
		expectUsed = expectUsed || len(expect[i]) > 0
		timeoutUsed = timeoutUsed || timeouts[i] != 0
		maxBytesUsed = maxBytesUsed || maxBytes[i] != 0
	}
	out := declarations{returns: []int{}, blind: []bool{}, expect: [][]executionplan.Expectation{}, timeouts: []int64{}, maxBytes: []int64{}}
	if blindUsed {
		out.returns, out.blind = counts, flags
	}
	if expectUsed {
		out.expect = expect
	}
	if timeoutUsed {
		out.timeouts = timeouts
	}
	if maxBytesUsed {
		out.maxBytes = maxBytes
	}
	return out, nil
}

func commandRun(ctx context.Context, inv *Invocation, streams app.IO) int {
	// The word: run, or crun, the collection run: the same handler with the
	// collection switched on, as --cd switches it on for a run.
	word := inv.Path
	crun := word == "crun"
	if code, ok := checkBorders(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkLive(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkLiveRun(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkGather(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkPrefix(inv, streams.Stderr); !ok {
		return code
	}
	if err := collectionOptionsError(inv); err != nil {
		return inv.Global.reportError(streams.Stderr, errorcodes.Of(err), err)
	}
	if code, ok := checkExclusive(inv, streams.Stderr, "output_options_conflict", optOf, optNof); !ok {
		return code
	}
	address := inv.String(optAddress)
	if address != "" {
		if _, err := netip.ParseAddr(address); err != nil {
			return inv.Global.reportError(streams.Stderr, "management_address_invalid", fmt.Errorf("invalid --management-address %q: %w", address, err))
		}
	}
	authorities, code, ok := addressAuthorities(inv, streams.Stderr)
	if !ok {
		return code
	}
	if len(inv.Targets) == 0 {
		// run's --platform was once the selector; say where it went.
		hint := ""
		if inv.Set(optPlatform) {
			hint = " (--platform names the platform the devices run as and selects none; --select-platform selects by platform)"
		}
		return inv.Global.reportError(streams.Stderr, "inventory_positive_selector_missing", errorcodes.Errorf("inventory_positive_selector_missing", "%s requires a target input: --target, --tf, --site, --device-group, --select-platform, or --all%s", word, hint))
	}
	if code, ok := checkTargetSources(inv, streams.Stderr); !ok {
		return code
	}
	set, code, ok := commandPlan(inv, streams)
	if !ok {
		return code
	}
	// The rehearsal flags exclude one another, neither detaches, and an
	// exercise needs a
	// daemon. While --detach is pending, the parser's refusal comes first.
	switch {
	case inv.Flag(optDryRun) && inv.Flag(optExercise):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--dry-run and --exercise are mutually exclusive")
	case (inv.Flag(optDryRun) || inv.Flag(optExercise)) && inv.Flag(optDetach):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--dry-run and --exercise cannot be combined with --detach")
	case inv.Flag(optExercise) && inv.Flag(optNoDaemon):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--exercise is daemon-side validation and cannot be combined with --no-daemon; use --dry-run for the in-process rehearsal")
	case inv.Flag(optDetach) && inv.Set(optFollow) && inv.Flag(optFollow):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--detach and --follow contradict each other; follow is true unless detached")
	case inv.Flag(optDetach) && inv.Flag(optNoDaemon):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--detach needs a daemon to leave the job with and cannot be combined with --no-daemon")
	case inv.Flag(optNof) && inv.Flag(optDetach):
		// Nothing persisted and nobody following; --nof --follow=false is
		// allowed, a run for its exit code.
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--nof with --detach would leave a job that persists nothing and that nobody follows")
	case inv.Flag(optNof) && inv.Flag(optExercise):
		return inv.Global.usageError(streams.Stderr, "run_mode_conflict", "--nof with --exercise contradict each other; the exercise report is a file in the job folder")
	}
	started := time.Now()
	common, collection, code, ok := workRead(inv, word, streams.Stderr)
	if !ok {
		return code
	}
	// --nof's conflict with --exercise from the configuration, which the
	// read decides.
	if code, ok := checkExerciseFolder(inv, common.Config, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkGatherRecords(inv, common.Config, crun, streams.Stderr); !ok {
		return code
	}
	read := app.ReadTiming{Start: started, Duration: time.Since(started)}
	inputs, code, ok := targetInputs(inv, common.Config, streams)
	if !ok {
		return code
	}
	format := inv.String(optFormat)
	if format == "" {
		format = "text"
	}
	follow := !inv.Set(optFollow) || inv.Flag(optFollow)
	echo, dynamicBorder, noBorder := inv.Flag(optEcho), inv.Flag(optBorder), inv.Flag(optNoBorder)
	opts := app.RunOptions{CommonOptions: common, Follow: follow, Exercise: inv.Flag(optExercise), Detach: inv.Flag(optDetach), Targets: inputs, Excludes: inv.Strings(optExclude), ManagementAddress: address, Platform: inv.String(optPlatform), AddressAuthorities: authorities, Commands: set.commands, CommandsFiles: commandsFileNames(inv), TargetCommands: set.perTarget, CommandFolders: set.folders, BlindReturns: set.decl.returns, Blind: set.decl.blind, Expectations: set.decl.expect, Timeouts: set.decl.timeouts, MaxBytes: set.decl.maxBytes, Sleeps: set.decl.sleeps, Sudo: set.decl.sudo, Transport: inv.String(optTransport), Format: format, Echo: echo, DynamicBorder: dynamicBorder, NoBorder: noBorder, Live: inv.Flag(optLive)}
	opts.Collection, opts.Suffix = collection.word, collection.suffix
	if crun {
		// With no command on the line, each device runs its platform's
		// list; the word runs the device's whole list past a rejected
		// statement through its flag-origin key (continueOptions).
		opts.PlatformCommands = len(set.commands) == 0 && set.perTarget == nil
		// The platform's entries are read as a --cf file's lines are,
		// --literal sending them as written (EXAMPLES chapter 96).
		opts.Literal = inv.Flag(optLiteral)
	}
	if inv.Flag(optDryRun) {
		result := app.InspectRun(ctx, opts, !inv.Flag(optNoDaemon), read, streams)
		collection.impliedDirectory(&result)
		inv.Global.printResultError(result, streams.Stderr)
		return result.ExitCode
	}
	if inv.Flag(optNoDaemon) {
		// The run executes in this process and is displayed as command is:
		// each record rendered from memory as its device answers, then the
		// footer (display.run.footer) and a collection's line; gathered
		// (display.run.gather), each group's answer read back from the job's
		// commands.jsonl at its end. Under --follow=false the display goes
		// nowhere and nothing is gathered (Unshown). A broken standard
		// output must be a write error that the job outlives, never a SIGPIPE
		// death with devices mid-list, so the signal is ignored as on the
		// daemon-backed path.
		signal.Ignore(syscall.SIGPIPE)
		runStreams := streams
		if !follow {
			runStreams.Stdout = io.Discard
		}
		result := app.ExecuteRunLocal(ctx, opts, runStreams)
		collection.impliedDirectory(&result)
		inv.Global.printResultError(result, streams.Stderr)
		if crun {
			// The hook after the display's end, a crun's alone.
			app.RunCollectionHook(ctx, common, result, streams.Stderr)
		}
		return result.ExitCode
	}
	// The daemon is probed, and launched when absent, just before the first
	// request, inside RunViaDaemon; here only the paths are resolved.
	rt, e := app.ResolveDaemonRuntime(common)
	if e != nil {
		return inv.Global.reportError(streams.Stderr, "daemon_start_failed", e)
	}
	ensure := func(ctx context.Context) error { return ensureDaemon(ctx, rt, inv.Global, streams.Stderr) }
	// The records are rendered as the daemon makes them durable, through
	// the follow stream inside RunViaDaemon. A broken stdout must surface
	// as a write error, not a SIGPIPE death, so the signal is ignored for
	// the daemon-backed run.
	signal.Ignore(syscall.SIGPIPE)
	result := app.RunViaDaemon(ctx, opts, rt.Socket, rt.MaxFrame, ensure, streams)
	if !common.Quiet && opts.Detach && result.JobID != "" && result.ExitCode == 0 {
		fmt.Fprintln(streams.Stderr, app.AcceptedLine(word, result.JobID, result.ArtifactDir))
	}
	collection.impliedDirectory(&result)
	inv.Global.printResultError(result, streams.Stderr)
	if crun && !opts.Detach {
		// The hook after the display's end (the footer and the collection
		// line), on the daemon path as on the in-process one; a detached
		// run has no client at its end.
		app.RunCollectionHook(ctx, common, result, streams.Stderr)
	}
	return result.ExitCode
}

func commandLogin(ctx context.Context, inv *Invocation, streams app.IO) int {
	if code, ok := checkPort(inv, streams.Stderr); !ok {
		return code
	}
	if code, ok := checkTargetSources(inv, streams.Stderr); !ok {
		return code
	}
	common, code, ok := inv.read(inv.flags(), streams.Stderr)
	if !ok {
		return code
	}
	inputs, code, ok := targetInputs(inv, common.Config, streams)
	if !ok {
		return code
	}
	// Recording is performed by the script(1) wrapper around this process
	// (login_record.go); the child never records in-process.
	result := app.ExecuteLogin(ctx, app.LoginOptions{CommonOptions: common, Targets: inputs, Excludes: inv.Strings(optExclude), Address: inv.String(optAddress), Platform: inv.String(optPlatform), Transport: inv.String(optTransport), Port: inv.Int(optPort), AddressAuthority: inv.String(optAddrAuthority), Shortcut: inv.shortcut()}, streams)
	inv.Global.printResultError(result, streams.Stderr)
	return result.ExitCode
}

// loadCommandsFile reads a commands file as written: each
// line is one device command after removing only its LF or CRLF terminator;
// blank and comment lines are sent; a final terminator adds no command.
func loadCommandsFile(path string, stdin io.Reader) ([]string, error) {
	var r io.Reader
	if path == "-" {
		r = stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, errorcodes.Errorf("commands_file_unreadable", "commands file %s: %w", path, err)
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil && info.IsDir() {
			return nil, errorcodes.Errorf("commands_file_unreadable", "commands file %s is a folder", path)
		}
		r = f
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, errorcodes.Errorf("commands_file_unreadable", "commands file %s: %w", path, err)
	}
	if len(data) == 0 {
		return nil, errorcodes.Errorf("commands_file_empty", "commands file %s has zero bytes", path)
	}
	text := string(data)
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines, nil
}
