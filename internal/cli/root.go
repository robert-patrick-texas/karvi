// Package cli implements the karvi process boundary. It deliberately keeps
// parsing separate from app use cases so daemon requests do not depend on CLI
// types or mutable global state.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"

	"github.com/robert-patrick-texas/karvi/configschema"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/app"
	"github.com/robert-patrick-texas/karvi/internal/buildinfo"
	"github.com/robert-patrick-texas/karvi/internal/completion"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/credhelper"
	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/helplayout"
	"github.com/robert-patrick-texas/karvi/internal/icmpgate"
	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

type globalOptions struct {
	configs, sets                          []string
	quiet, debug, debugShow, help, version bool
	ipv4, ipv6                             bool
	// noCredh is --no-credh, credEnv --credenv, and credCSV --credcsv's
	// FILE: on a word that takes them, or on a stream's command line for
	// every job.
	noCredh, credEnv bool
	credCSV          string
	// noColor is --nocolor: display.theme = "nocolor" in the read's
	// options layer, and for a refusal before the read (unread).
	noColor        bool
	timezone, ansi string
	// say says the load's warnings at the invocation's one read
	// (app.SayWarnings); nil says nothing.
	say app.WarningSink
	// reading is a stream's one reading of its configuration, from which
	// each of its jobs' reads makes the job's snapshot; nil elsewhere.
	reading *app.ConfigReading
	// helper holds the credential helper's values for the invocation, or
	// for a stream's jobs until --restart.
	helper *credhelper.Holder
	// shown is the snapshot whose display keys colour the invocation's
	// refusals and a stream's dropped lines (refuse, dropped): Main's holds
	// the built-in defaults under the command line's display keys (unread)
	// until the invocation's read puts its own there (show); nil, in an
	// invocation made without Main, the built-in defaults.
	shown *configload.Snapshot
}

// flags are the keys the global options set, in the read's options layer.
func (g globalOptions) flags() map[string]configload.FlagValue {
	values := map[string]configload.FlagValue{}
	if g.timezone != "" {
		setKey(values, "--timezone", "timezone", g.timezone)
	}
	if g.ansi != "" {
		setKey(values, "--ansi", "output.ansi", g.ansi)
	}
	if g.noColor {
		setKey(values, "--nocolor", "display.theme", "nocolor")
	}
	if g.ipv4 {
		setKey(values, "--ipv4", "name.address-family-preference", "ipv4")
	} else if g.ipv6 {
		setKey(values, "--ipv6", "name.address-family-preference", "ipv6")
	}
	if g.noCredh {
		setKey(values, "--no-credh", "creds.helper-enabled", false)
	}
	if g.credEnv {
		setKey(values, "--credenv", "creds.source", "env")
	} else if path := g.credCSV; path != "" {
		// A file named as one of the key's words (env) is still a file.
		if words, _ := configschema.Place("creds.source"); slices.Contains(words, path) {
			path = "./" + path
		}
		setKey(values, "--credcsv", "creds.source", path)
	}
	return values
}

// read is a work command's read (globalOptions.read) under flags, with the
// --inventory files the assembly reads in place of the configured sources.
func (inv *Invocation) read(flags map[string]configload.FlagValue, stderr io.Writer) (app.CommonOptions, int, bool) {
	common, code, ok := inv.global().read(flags, stderr)
	common.Inventory = inv.inventoryFiles()
	return common, code, ok
}

// inventoryFiles are the --inventory files in order; a bare --inventory
// adds none.
func (inv *Invocation) inventoryFiles() []string {
	var files []string
	for _, file := range inv.Strings(optInventory) {
		if file != "" {
			files = append(files, file)
		}
	}
	return files
}

// read is the invocation's one read of its configuration (app.ReadConfig)
// under flags, the keys its options set, and the common options every stage
// takes from it; a stream's job makes its snapshot from the stream's reading
// instead, its warnings said at the stream's start. A failure is reported on
// stderr, and its exit returned.
func (g globalOptions) read(flags map[string]configload.FlagValue, stderr io.Writer) (app.CommonOptions, int, bool) {
	var cfg configload.Snapshot
	var operator credentials.Operator
	var err error
	if g.reading != nil {
		cfg, operator, err = g.reading.Snapshot(flags, nil)
	} else {
		cfg, operator, err = app.ReadConfig(app.ConfigRequest{Roots: g.configs, Sets: g.sets, Flags: flags}, g.say)
	}
	if err != nil {
		return app.CommonOptions{}, g.reportError(stderr, "config_load_failed", err), false
	}
	g.show(cfg)
	return app.CommonOptions{Config: cfg, Operator: operator, Quiet: g.quiet, Debug: g.debug, DebugShowSecret: g.debugShow, Helper: g.helper}, 0, true
}

// Main executes one invocation and returns the stable karvi process exit code.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) (code int) {
	code = exitcode.ExitGenericError
	defer func() {
		if v := recover(); v != nil {
			incident, _ := osutil.NewID(now())
			fmt.Fprintf(stderr, "internal panic incident=%s: %v\n", incident, v)
			if os.Getenv("KARVI_DEBUG_PANIC") != "" {
				stderr.Write(debug.Stack())
			}
			code = exitcode.ExitGenericError
		}
	}()
	// The completion word stands outside the grammar (complete.go): it is
	// taken before parsing, since the words it carries are the line being
	// completed, not this invocation's.
	if len(args) > 0 && args[0] == completion.Word {
		return completeMain(args[1:], stdout)
	}
	inv, err := Parse(args)
	// The invocation's refusals are coloured by the built-in defaults and
	// the display keys its options set until its read (globalOptions.shown),
	// a refusal of the command line among them.
	inv.Global.shown = inv.Global.unread()
	if err != nil {
		return inv.Global.reportError(stderr, "cli_option_unknown", err)
	}
	if inv.Help {
		fmt.Fprint(stdout, helplayout.Layout(inv.helpText(), helpStyleFor(inv.Global, stdout)))
		return exitcode.ExitSuccess
	}
	if inv.Global.version {
		return renderVersion("text", stdout, stderr)
	}
	if inv.Path == "" {
		fmt.Fprint(stdout, helplayout.Layout(topHelp, helpStyleFor(inv.Global, stdout)))
		return exitcode.ExitSuccess
	}
	if len(inv.Pending) > 0 {
		o := inv.Pending[0]
		return inv.Global.usageError(stderr, "cli_option_unavailable", "--%s is in the specification but is not available in this executable", o.name)
	}
	if inv.Global.debugShow && !inv.Global.debug {
		return inv.Global.usageError(stderr, "debug_show_secrets_requires_debug", "--debug-show-secrets requires --debug")
	}
	if inv.Flag(optIPv4) && inv.Flag(optIPv6) {
		return inv.Global.usageError(stderr, "address_family_conflict", "--ipv4/--4 and --ipv6/--6 are mutually exclusive")
	}
	// Both ping flags are refused here, before any configuration loads,
	// hence before DNS, credentials, submission, ICMP, or a device.
	if inv.Flag(optPing) && inv.Flag(optNoPing) {
		return inv.Global.usageError(stderr, "ping_flag_conflict", "--ping and --noping are mutually exclusive")
	}
	if err := credentialOptionsError(inv); err != nil {
		return inv.Global.reportError(stderr, errorcodes.Of(err), err)
	}
	if inv.Path == "login" && inv.Record != nil && inv.Global.debugShow {
		return inv.Global.usageError(stderr, "record_debug_show_secrets_conflict", "--debug-show-secrets is incompatible with transcript recording")
	}
	// The load's warnings are said on standard error at the invocation's one
	// read; a recorded login's child leaves them to its wrapper, whose read
	// came first, and daemon serve logs its own.
	if inv.Path != "login" || os.Getenv(loginTranscriptChildEnv) == "" {
		inv.Global.say = app.WarningLines(stderr)
	}
	if inv.Path == "login" && inv.Record != nil && os.Getenv(loginTranscriptChildEnv) == "" {
		return recordedLogin(inv, args, stdin, stdout, stderr)
	}
	if inv.Path == "login" && os.Getenv(loginTranscriptChildEnv) != "" {
		// Under the recorder every stream is the pseudo-terminal that feeds the
		// transcript; diagnostics go to the wrapper's real stderr, passed as an
		// extra descriptor. script(1) holds that terminal raw for this
		// process's life, so each line feed is written after a carriage
		// return.
		if f := recorderDiagnostics(); f != nil {
			defer f.Close()
			stderr = osutil.RawTerminalLines(f)
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// The credential helper's values, held from the invocation's first
	// credential step to its end, and cleared then.
	inv.Global.helper = &credhelper.Holder{}
	defer inv.Global.helper.Destroy()
	streams := app.IO{Stdin: stdin, Stdout: stdout, Stderr: stderr}
	switch inv.Path {
	case "version":
		return renderVersion(inv.String(optFormatTJ), stdout, stderr)
	case "command":
		return commandCommand(ctx, inv, streams)
	case "run", "crun":
		return commandRun(ctx, inv, streams)
	case "stream":
		return commandStream(ctx, inv, streams)
	case "login":
		return commandLogin(ctx, inv, streams)
	case "config generate":
		return configGenerate(inv, streams)
	case "config validate":
		return configValidate(inv, streams)
	case "config show":
		return configShow(inv, streams)
	case "config colors":
		return configColors(inv, streams)
	case "ssh methods":
		return sshMethods(inv, streams)
	case "ssh check":
		return sshCheck(ctx, inv, streams)
	case "daemon start":
		return daemonStart(ctx, inv, streams)
	case "daemon serve":
		return serveDaemon(inv.Global, streams.Stderr)
	case "daemon status":
		return daemonStatus(ctx, inv, streams)
	case "daemon stop":
		return daemonStop(ctx, inv, streams)
	case "daemon restart":
		return daemonRestart(ctx, inv, streams)
	case "job list":
		return jobList(inv, streams)
	case "job cancel":
		return jobCancel(ctx, inv, streams)
	case "job follow":
		return jobFollow(ctx, inv, streams)
	case "setup shared":
		return setupShared(inv, streams)
	case "setup tab":
		return setupTab(inv, streams)
	case "watch":
		return commandWatch(ctx, inv, streams)
	}
	panic("unhandled command path " + inv.Path)
}

// global merges the global options with the same options given after the
// command word (--quiet, --debug, --ipv4, --ipv6 are accepted in both places)
// and a stream's credential options with a job's.
func (inv *Invocation) global() globalOptions {
	g := inv.Global
	g.quiet = g.quiet || inv.Flag(optQuiet)
	g.debug = g.debug || inv.Flag(optDebug)
	g.ipv4 = g.ipv4 || inv.Flag(optIPv4)
	g.ipv6 = g.ipv6 || inv.Flag(optIPv6)
	g.noCredh = g.noCredh || inv.Flag(optNoCredh)
	g.credEnv = g.credEnv || inv.Flag(optCredEnv)
	if inv.Set(optCredCSV) {
		g.credCSV = inv.String(optCredCSV)
	}
	return g
}

// flags are the keys the invocation's options set: the global options' and
// the command's host-key policy and file, --order, --inventory in any form,
// the dispatch options, and --ping or --noping; run and command add their
// own (workRead).
func (inv *Invocation) flags() map[string]configload.FlagValue {
	values := inv.global().flags()
	if inv.Set(optHostKeyPolicy) {
		setKey(values, longName(optHostKeyPolicy), "ssh.host-key-policy", inv.String(optHostKeyPolicy))
	}
	if inv.Set(optKnownHosts) {
		setKey(values, longName(optKnownHosts), "ssh.known-hosts-file", inv.String(optKnownHosts))
	}
	if inv.Set(optOrder) {
		setKey(values, longName(optOrder), "dispatch.order", inv.String(optOrder))
	}
	if inv.Set(optInventory) {
		setKey(values, longName(optInventory), "targets.inventory-only", true)
	}
	for _, d := range dispatchOptionKeys {
		if !inv.Set(d.opt) {
			continue
		}
		var v any = inv.String(d.opt)
		switch d.opt.typ {
		case typeInt:
			v = int64(inv.Int(d.opt))
		case typeDuration:
			v = inv.Duration(d.opt).String()
		}
		setKey(values, longName(d.opt), d.key, v)
	}
	// --ping and --noping set the effective network.ping-targets through the
	// lock-aware cli layer.
	if inv.Flag(optPing) {
		setKey(values, longName(optPing), "network.ping-targets", true)
	} else if inv.Flag(optNoPing) {
		setKey(values, longName(optNoPing), "network.ping-targets", false)
	}
	return values
}

// setKey records the value an option sets for its configuration key in the
// lock-aware cli layer, sourced to what set it: the option by its long name
// (longName), or the word that implies it (crun), which every message and
// config show then name.
func setKey(flags map[string]configload.FlagValue, source, key string, value any) {
	flags[key] = configload.FlagValue{Value: value, Option: source}
}

// longName is an option as a source names it: --NAME, the long name, which a
// shortcut (--dp) reaches as the option it stands for (--dispatch).
func longName(o *option) string { return "--" + o.name }

// dispatchOptionKeys are run's Dispatch options and the keys they stand
// for. Each is its key's override in the lock-aware cli layer, as --order
// is, so the key's range, its cross-key checks, and a site's lock apply to
// the option as they do to --set; the planner reads the keys alone.
// --dp, --dw, and --ds reach here as --dispatch.
var dispatchOptionKeys = []struct {
	opt *option
	key string
}{
	{optDispatch, "dispatch.default"},
	{optWorkers, "dispatch.parallel-workers"},
	{optStartWidth, "dispatch.wave-start-width"},
	{optMaxWidth, "dispatch.wave-max-width"},
	{optHaltCount, "dispatch.halt-on-error-count"},
	{optHaltPercent, "dispatch.halt-on-error-percent"},
	{optGateCount, "dispatch.wave-gate-error-count"},
	{optGatePercent, "dispatch.wave-gate-error-percent"},
	{optWaveDelay, "dispatch.wave-gate-timed-delay"},
}

func renderVersion(format string, stdout, stderr io.Writer) int {
	if format == "" {
		format = "text"
	}
	info := buildinfo.Current()
	info.ICMPMethod = icmpgate.Detect(icmpgate.DefaultOptions).Method
	switch format {
	case "json":
		b, _ := json.MarshalIndent(info, "", "  ")
		fmt.Fprintf(stdout, "%s\n", b)
	default:
		fmt.Fprintf(stdout, "%s %s\ncommit: %s\nbuild: %s\ngo: %s\nconfig_schema: %d\ncommand_record_schema: %d\nscoreboard_schema: %d\naudit_schema: %d\njob_schema: %d\ndaemon_ipc_schema: %d\nconfig_registry_schema: %d\nicmp_method: %s\nssh_transports:\n", info.Application, info.Version, info.Commit, info.Build, info.GoVersion, info.ConfigSchemaVersion, info.CommandRecordSchemaVersion, info.ScoreboardSchemaVersion, info.AuditSchemaVersion, info.JobSchemaVersion, info.DaemonIPCSchemaVersion, info.ConfigRegistrySchemaVersion, info.ICMPMethod)
		for _, transport := range info.SSHTransports {
			fmt.Fprintf(stdout, "  %s: %s\n", transport.Name, transport.Linkage)
		}
	}
	return 0
}

// printResultError prints an activity's refusal, its result's code and
// message, as reportError prints one.
func (g globalOptions) printResultError(result app.ActivityResult, stderr io.Writer) {
	if result.Error != "" {
		fmt.Fprintln(stderr, refusalLine(result.Error, g.style(stderr)))
	}
}

// reportError prints err under the site code that names its cause, unless err
// carries a more specific registered code, and returns the registry exit.
func (g globalOptions) reportError(w io.Writer, code string, err error) int {
	return g.refuse(w, "", code, err)
}

// refuse is reportError with prefix before the code, on the one line: a
// stream's "stream line N: " for the line that sent the job it refuses.
func (g globalOptions) refuse(w io.Writer, prefix, code string, err error) int {
	err = errorcodes.Ensure(err, code)
	fmt.Fprintln(w, refusalLine(prefix+errorcodes.Message(err), g.style(w)))
	return errorcodes.ExitAt(err, code)
}

// usageError reports an option value or combination check made after parsing
// under its own registered code.
func (g globalOptions) usageError(w io.Writer, code, format string, args ...any) int {
	return g.reportError(w, code, errorcodes.Errorf(code, format, args...))
}

// dropped prints a line a stream drops and goes on from, the whole line in
// the warning colour and bold as a warning line is (jobexec.WarningText).
func (g globalOptions) dropped(w io.Writer, format string, args ...any) {
	style := g.style(w)
	fmt.Fprintln(w, display.ANSILines(fmt.Sprintf(format, args...), style.Warning, style.Enabled, display.RoleBold("warning")))
}

// refusalLine is a refusal, its code and message, the whole line in the
// error colour and bold when colour is on, as a device's failure line is
// (EXAMPLES chapter 56, issue 13).
func refusalLine(text string, style display.LineStyle) string {
	return display.ANSILines(text, style.Error, style.Enabled, true)
}

// style is the display style of g's refusals on w, by the display's one
// colour rule: the shown snapshot's display keys, the zero snapshot's empty
// ones being the built-in defaults (TestRefusalBuiltinStyle).
func (g globalOptions) style(w io.Writer) display.LineStyle {
	var cfg configload.Snapshot
	if g.shown != nil {
		cfg = *g.shown
	}
	return jobexec.DisplayLineStyle(cfg, jobexec.DisplayDestination(w))
}

// unread is the snapshot a refusal before the invocation's read is coloured
// by: the built-in defaults, the zero snapshot, under the display keys the
// command line's options set (--nocolor), which the read takes in its
// options layer.
func (g globalOptions) unread() *configload.Snapshot {
	cfg := configload.Snapshot{Values: map[string]configload.Value{}}
	for key, f := range g.flags() {
		if strings.HasPrefix(key, "display.") {
			cfg.Values[key] = configload.Value{Data: f.Value}
		}
	}
	return &cfg
}

// show makes cfg, a read's snapshot, the one the invocation's refusals are
// coloured by from here on.
func (g globalOptions) show(cfg configload.Snapshot) {
	if g.shown != nil {
		*g.shown = cfg
	}
}
