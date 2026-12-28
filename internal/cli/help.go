package cli

import (
	"strings"
	"time"
)

func now() time.Time { return time.Now() }

// Help texts list every option of the parser table for their command; the
// drift test in help_test.go keeps them and the table in step.

// platformOptionHelp and selectPlatformHelp are the platform lines shared by
// login, command, and run: --platform means one thing in the three modes, and
// so does --select-platform, so each text exists once.
const platformOptionHelp = `  --platform NAME                The platform the devices of this invocation run
                                 as, whatever their inventory rows say: a
                                 built-in or a configured [platform.NAME]
                                 table; a name, never a pattern (cisco_xe and
                                 cisco_iosxe read as cisco_ios, cisco_iosxr as
                                 cisco_xr). login and command apply it to their
                                 one device, run to every device of the set.
                                 Without it an inventory row's platform
                                 applies, then the source default, then
                                 platform-resolution.default (generic when that
                                 is empty), which a direct target in no
                                 inventory takes too; an unknown row platform is
                                 refused unless platform-resolution.on-unknown =
                                 "warn"
  --pi, --pn, --pr, --pj, --pa, --pl, --ps, --pg
                                 Short for --platform cisco_ios, cisco_nxos,
                                 cisco_xr, juniper_junos, arista_eos, linux,
                                 linux_shell, generic
`

// commandBoundsHelp is the per-command bounds, shared by command and run:
// --timeout and --maxbytes are declarations in both.
const commandBoundsHelp = `A command's own bounds (each attaches to the --cmd or --sudo written right
before it, never after a --cf, or to the one freeform command; at most one of
each per command):
  --timeout DURATION             The command's timeout in place of
                                 execution.command-timeout, and over telnet of
                                 telnet.read-timeout (1s..12h); not on a blind
                                 command, nor above a set
                                 execution.device-timeout
  --maxbytes BYTES               The command's output limit in place of
                                 output.max-command-bytes, in whole bytes
                                 (1024..1073741824); not above
                                 output.max-job-bytes
`

// hostKeyPolicyHelp is --ssh-host-key-policy's entry, shared by login,
// command, and run: ssh.host-key-policy is one policy for the three.
const hostKeyPolicyHelp = `  --ssh-host-key-policy accept-new|secure|insecure
                                 The host-key policy (ssh.host-key-policy):
                                 accept-new accepts and persists a new key and
                                 rejects a changed one (the default); secure
                                 requires a matching pre-enrolled key before
                                 access; insecure accepts unknown or changed
                                 keys with prominent warnings
`

// credentialOptionsHelp is the credential options' lines, in the help of each
// word that takes them.
const credentialOptionsHelp = `  --credenv, --ce                One-off login: NETUSER, NETPASS, NETENABLE, the
                                 terminal for a missing name or password, and
                                 no other source (creds.source=env)
  --credcsv=FILE                 One-off login from this credential CSV alone;
                                 a device with no row has no login
                                 (creds.source=FILE); not with --credenv
  --no-credh                     Run no credential helper this invocation
                                 (creds.helper-enabled=false)
`

const streamHelp = `Usage:
  karvi stream
  karvi s
  karvi -

Reads a run line by line from standard input and executes it as run would.
A line is skipped when blank or when its first character is ! or #. A line
beginning with a dash is one run option, one dash or two alike: the word,
then its value as the rest of the line after a space or =, so --target
router1, -target=router1, --tl router1 router2, --dispatch parallel, --dp.
A value wholly wrapped in one pair of quotes loses them, as a shell would
remove them: --cmd "show clock". A line leaving text no option takes is
dropped. Any other line is one command, sent as written, quotes and all; \r
at its end is read as --cmd reads it, and a line of \r alone sends a blank
line. The targets and options stay from one job to the next, and so do the
commands given in option form (--cmd, -c, --command, --sudo, --cf, --sleep;
a --sudo line's value is one root command); a command given as a bare line
is the job's alone. --expect, --blind, --blind-return, --timeout, and
--maxbytes lines attach to the command before them, a --cmd, a --sudo, or a
bare line; one after a --cf line is dropped. A job's commands go in the
order typed, and a --cf folder is read as each job is planned. --cf, --tf,
--tfr, --target, and --tl may not name -: standard input is the stream.

Directives, each a whole line, one dash or two:
  --go, --sendit                 Execute the draft as run; the bare-line
                                 commands clear and everything else stays;
                                 with no command to send, a notice
  --clear                        Empty the bare-line commands; the targets,
                                 options, and option-form commands stay
  --purge-commands               Empty every command (from --purge-c)
  --purge-targets                Remove every target input (from --purge-t):
                                 --target, --tl, --tf, --tfr, --site,
                                 --device-group, --all, --select-platform
  --reset                        Empty the draft
  --restart                      Empty the draft and read the configuration
                                 again, as the stream's start does; the
                                 next job runs the credential helper again;
                                 a reading that fails ends the stream
  --end, --quit, --exit          Leave without executing; so do EOF (Ctrl-D)
                                 and Ctrl-C

Typed at a terminal, a line is edited with Ctrl-A, Ctrl-E, Ctrl-K, Ctrl-U,
Ctrl-W, and the arrows, and the up arrow recalls earlier lines. A line the
parser refuses is reported with its number and dropped. A line of one word
that begins a directive is never an option's abbreviation: it is dropped as
ambiguous, naming the words it begins, so a mistyped --go never becomes
--gather. The exit is the last executed job's, 0 when none ran; a read
failure or a line over 1 MiB ends the stream with stream_input_read_failed,
and a --restart whose reading fails ends it with the reading's code. A
restart keeps the line count, the last exit, and the recalled lines. Global
options go before the word: karvi --quiet --config FILE stream. A credential
option below is for every job; as a line, for the jobs whose draft holds it.

Options:
` + credentialOptionsHelp + `  --help, -h                     Show this help
`

// inventoryHelp is the --inventory line, in each command's target inputs
// after --exclude.
const inventoryHelp = `  --inventory[=FILE], --inv, --i
                                 Only inventory devices run: a plain name the
                                 inventory lacks refuses the job
                                 (targets.inventory-only); each =FILE, a CSV
                                 with karvi's column names or a hirdir bundle
                                 (~ and a glob karvi's), makes the files in
                                 this order the whole inventory, the
                                 configured sources unread; = form only,
                                 repeatable
`

// globHelp is the selector grammar's paragraph, in each command's target
// inputs.
const globHelp = `  A GLOB matches the whole value without regard to case: * ? [a-c] [!a-c],
  and \ escapes the next character; ^ and $ are refused. A bracket of digits,
  hyphens, and commas is a numeric range: [1-12], [01-12] (padded to the
  lower bound's width), [1,4,7-9]. A target name holding one creates the
  names it spells, each an inventory device or a direct target, at most
  targets.max-created-names; under --i it selects from the inventory, at any
  size. An inventory selector, --exclude, or ! value matches them. A
  selector value beginning with ! removes the devices it matches and selects
  none; in a target file, lines beginning with # or ! are comments. A plain
  name that more than one inventory device matches is refused.
`

const selectPlatformHelp = `  A --select-platform value is a selector over the known platforms (the
  built-ins and the configured [platform.NAME] tables) and matches the
  platform set on a device's row or source default, before any --platform
  acts; a value reaching no known platform is refused. A device whose platform
  is not set, or falls back under platform-resolution.on-unknown = "warn", is
  matched by no --select-platform value (it stays reachable by name, site,
  group, and --all).
`

// orderHelp is the --order line, in each command's target inputs after the
// selector paragraphs.
const orderHelp = `  --order default|sorted|shuffle|random
                                 Dispatch order for this invocation (sets the
                                 lock-aware dispatch.order): default, as
                                 encountered; sorted, by name, a run of digits
                                 by value (router2 before router10); shuffle,
                                 each name ranked by dispatch.shuffle-key;
                                 random, shuffle keyed by the epoch seconds
`

const topHelp = `karvi - run the fleet, gather the output

Usage:
  karvi [global-options] <command> [options] [payload]
  karvi [global-options] DEVICE [options]
  karvi [global-options] DEVICE [options] COMMAND TEXT...

Commands:
  login, l                       Open one interactive SSH session
  command, cmd, c                Run commands on one device
  run, r                         Run commands against an explicit scope
  crun                           Collect a scope's output, one file per device
  stream, s, -                   Read a run line by line from standard input
  daemon start|stop|restart|status|serve
                                 Manage the private per-user daemon
  job list|follow|cancel         List jobs, or follow or cancel one by its ID
  config generate|validate|show|colors
                                 Configuration tools
  ssh methods|check              This host's SSH methods and keys; check devices
  setup shared|tab               Set up shared trees and tab completion (root)
  watch                          Render safe activity scoreboards
  version                        Print build, schema, and SSH transport versions

Global options (before the command word):
  --config PATH, --cfg PATH      Add a config root (repeatable)
  --set KEY=VALUE                Highest-precedence override (repeatable,
                                 lock-aware)
  --quiet                        Suppress routine narration
  --debug                        Safe provenance diagnostics
  --debug-show-secrets           Console-only bounded hints; requires --debug
  --timezone ZONE                Override timezone
  --ansi auto|strip|preserve     Device stdout ANSI behavior
  --nocolor                      No colour: the nocolor theme (display.theme)
  --ipv4, --4                    Prefer IPv4 when both families are available
  --ipv6, --6                    Prefer IPv6 when both families are available
  --version                      Print version without creating state
  --help, --h                    Print this help without creating state

Every command word, subcommand word, and option may be abbreviated to any
prefix that names exactly one word valid at that position; a full name or
alias always matches exactly, so --t is --target and --h is --help. Options
take one or two leading dashes (-echo and --echo are the same), and a value
may be attached with =. In command and run, options are recognized only until
device command text begins; after that every argument, including -h and --,
is sent to the device. Use -- to begin device text with a dash.

A first word that is no command names a device: karvi DEVICE is a login at
it, and karvi DEVICE COMMAND TEXT... a command, as is a line with -- and words
after it or an option only command takes (--cmd, --cf, --echo, ...); the
options are the mode's. A command word, alias, or prefix wins, so a device
named as one is reached by karvi login NAME; a word one slip from a command
word is refused unless it is an inventory name.

An option that stands for a configuration key, such as --order for
dispatch.order or --workers for dispatch.parallel-workers, sets that key for
the invocation, above the files and the environment and below --set: a key
the site has locked refuses the option, and the key's range applies.
`

const versionHelp = `Usage:
  karvi version [--format text|json] [--help]

Reports the SSH transports in this executable: native, compiled in, and
system, the external OpenSSH executable.
`

const commandHelp = `Usage:
  karvi command [options] DEVICE <device command words...>
  karvi command [options] --target DEVICE --cmd TEXT [--cmd TEXT...]
  karvi cmd [options] DEVICE --cf PATH|- [--cf PATH...]
  karvi DEVICE [options] <device command words...>

Target inputs (command-line order is kept; command connects to the first
device of the assembled set):
  DEVICE                         Positional device: the first positional word,
                                 unless a target input precedes it; - reads
                                 stdin as --tf - does
  --target DEVICE, --host, --t   Repeatable inventory or direct target, glob,
                                 or range; single-quote a pattern (- reads
                                 stdin, one per line, as --tf - does)
  --tl LIST                      Targets in one argument, separated by commas
                                 or whitespace outside brackets; single-quote
                                 the list; each is a --target at this
                                 position, - reading stdin
  --tf FILE|PATH|-               Target file, or the files directly in a
                                 folder; - reads stdin
  --tfr PATH                     Target file, or a folder and its subfolders
                                 (targets.recursion-max-depth, default 3)
  --site GLOB, --device-group GLOB, --select-platform GLOB, --all
                                 Inventory selectors, matches at this position
  --exclude GLOB                 Remove name matches after duplicate removal
` + inventoryHelp + globHelp + selectPlatformHelp + orderHelp + `  Folder reads skip names beginning with . readme or disabled, and editor
  backups (~ .bak .swp .orig .rej #name#); an empty source follows
  targets.empty-source (error or warn).

Device commands (one form per invocation):
  Positional words after the device are joined with one space into one command.
  --cmd TEXT, --command, --c     Separate command; repeatable
  --sudo TEXT                    One command run as root by sudo, where the
                                 platform runs on the exec channel;
                                 repeatable, quoted as --cmd's value; a --cf
                                 line that is --sudo TEXT is the same; the
                                 password is the credential's enable field
                                 or NETSUDO (else NETENABLE), or none, sent
                                 as sudo -n
  --cf PATH|-                    One command per line, sent as written;
                                 repeatable; - reads standard input; a
                                 folder sends the device its own file,
                                 DIR/NAME, NAME its collection file's
  --cmd, --sudo, and --cf mix, sent in the order given.
  A lone --cmd or --sudo takes the words after it, to the line's end;
  after --cmd -- or --sudo --, every word to the line's end is the command.
  --sleep DURATION               Wait DURATION (1s..12h) before the next
                                 command, once the one before it returns;
                                 repeatable, in the order given, a command
                                 after the last; a --cf line that is --sleep
                                 DURATION alone is the same; the sleeps'
                                 total not above a set
                                 execution.device-timeout
  A command ending in \r sequences is sent without them, followed by that
  many carriage returns before the prompt is read (a [confirm] answer), and is
  blind; nothing else in the text is interpreted.

Interactive prompts (each attaches to the --cmd written right before it, never
after a --cf, or to the one freeform command; a command takes blind returns
or --expect, not both):
  --expect PATTERN=RESPONSE      When a line matching PATTERN (RE2) appears,
                                 type RESPONSE and a return; consumed once, in
                                 declared order; empty RESPONSE is a bare
                                 return; at most 20 per command. A response is
                                 device text, recorded in clear: not for a
                                 password
  --blind                        The prompt may not return: await the blind
                                 wait in place of the command timeout, and a
                                 prompt never seen is still a success with the
                                 notice prompt_not_observed_after_blind_send
  --blind-return N               Send N carriage returns with the command
                                 (0..20), before any read, and treat it as
                                 --blind
  --blind-wait DURATION          Prompt-return wait for a blind command, in
                                 place of the command timeout (0 does not wait;
                                 sets the lock-aware execution.blind-wait)
  --literal                      Send every command as written; no \r
                                 interpretation, a --cf line of --sleep or
                                 --sudo sent as text; a RESPONSE is always as
                                 written

` + commandBoundsHelp + `
Options:
` + platformOptionHelp + `  --management-address IP, --address, --a
                                 Literal management IP; selects no target
  --port N                       Device service port
  --transport SELECTOR           default, system, native, telnet,
                                 or a configured [ssh.transports] slot
` + hostKeyPolicyHelp + `  --ssh-known-hosts-file PATH|auto
                                 Unified karvi trust store
  --format text|jsonl|json       Text (default), compact JSON Lines, or an
                                 indented JSON array for human inspection
  --echo                         Show prompt plus sent command in text output,
                                 including device-reported command errors
  --live                         Print the device's bytes as they arrive, the
                                 session's setup included, in place of the text
                                 display; not with --format jsonl|json, --echo,
                                 --border, --noborder, --gather, or --prefix
  --border                       Replace the configured border with dashes
  --noborder                     Disable configured and dynamic borders
  --gather, --gather=false       Gather the text display at the job's end: a
                                 block per command, the answer under a group
                                 header (sets display.command.gather for the
                                 invocation, false turning a site's true off);
                                 not with --format jsonl|json, --echo, --nof,
                                 or --live, nor where the job keeps no
                                 commands.jsonl (output.persist-command or
                                 output.files.commands-jsonl false)
  --prefix, --prefix=false       Line mode: each line NAME: line, the device's
                                 name first, no header or border (sets
                                 display.command.prefix for the invocation,
                                 false turning a site's true off); not with
                                 --format jsonl|json, --border, --noborder, or
                                 --live
  --continue-device-on-error     Do not stop later commands after a device error
  --nof                          No output files: run and display, create no job
                                 folder (output.persist-command=false)
  --of[=PATH]                    Output files on (output.persist-command=true),
                                 to the configured folder or to PATH
                                 (output.root); PATH only with =, as the next
                                 word is the device (a path there is refused).
                                 The opposite of --nof
  --cd=PATH                      Also write the device's output to PATH/NAME,
                                 one file named by the device, a "! COMMAND"
                                 marker before each command's output and
                                 nothing else, replaced only when the device
                                 succeeds (crun.directory; ~ expanded, relative
                                 to the working directory; auto the collection
                                 tree)
  --fs=SUFFIX                    Append SUFFIX to the collection file's name
                                 (--fs=.cfg writes NAME.cfg); without --cd it
                                 is --cd=. as well
  --address-authority client|daemon
                                 Who selects the address: the client at planning
                                 (default) or the daemon at prepare
  --quiet                        Suppress configured header, footer, and border
  --debug                        Safe transport, resolution, timing diagnostics
  --ping                         Send two ICMP probes to each target before its
                                 transport; skip a target that answers neither
  --noping                       Send no ICMP probes (the default unless
                                 network.ping-targets is true)
` + credentialOptionsHelp + `  --ipv4, --4                    Prefer IPv4 when both families are available
  --ipv6, --6                    Prefer IPv6 when both families are available
  --help, --h                    Show this help

Options are recognized before the device and between the device and the first
device command word. Once device text begins, karvi recognizes no options,
abbreviations, --, or help flags: "command r1 show clock --echo" sends
"show clock --echo". All commands use one authenticated SSH session and
execute sequentially, on its shell or, for an exec platform (linux), on an exec
channel each; no connection outlives the device's session.
`

// crunHelpText is run's help under the crun word: the usage
// lines say what a collection is, --cd names its directory, and --fs
// never implies one.
func crunHelpText() string {
	text := strings.ReplaceAll(runHelpText(), "karvi run ", "karvi crun ")
	usage := `Usage:
  karvi crun [target inputs] [options]
  karvi crun [target inputs] [options] --cmd TEXT [--cmd TEXT...]
  karvi crun [target inputs] [options] --cf PATH|- [--cf PATH...]
  karvi crun [target inputs] [options] <device command words...>

The collection run: one file per device, named by the device, in one flat
directory (crun.directory: the shared /opt/karvi/shared/crun when the site
made it with setup shared, else <basedir>/crun, unless configured;
--cd=PATH for one run), replaced only when the device's collection
succeeded, holding each command's output under a "! COMMAND" marker line
and nothing else.
With no command on the line each device is sent its platform's
crun-commands list (a platform without one refuses the run at planning),
each entry read as a --cf line is, a --sleep or --sudo entry the statement;
a rejected statement does not stop the device's later commands. The job
folder is written as for any run, without output.NAME.txt.
A platform's crun-filters (regular expressions) drop the output lines that
match from the collection file alone: the built-in lists drop the byte
count, the clock period, the uptime, and the time of the show.
Under crun.mask = true (false by default) a platform's masks (regular
expressions, built in for the network platforms) replace the secrets in
every collection file by <removed>, the "! COMMAND" markers included; a
one-off crun.mask=false keeps one run's files whole unless the site locks
the key. The audit masks every statement always.
crun.after names an executable the client runs once the collection has
ended (not with --detach, nor after an interrupt): in the collection
directory, the replaced files' names on stdin, the job in KARVI_*
variables (docs/COLLECTION.md).
A recurring collection is the site's systemd timer or cron over this word
(/usr/share/karvi/systemd/user/karvi-crun.timer,
/usr/share/karvi/cron/karvi-crun).
`
	i := strings.Index(text, "Target inputs")
	text = usage + "\n" + text[i:]
	j := strings.Index(text, "  --cd=PATH ")
	k := strings.Index(text, "  --follow ")
	return text[:j] + `  --cd=PATH                      The collection directory for this run
                                 (crun.directory); PATH only with =
  --fs=SUFFIX                    Append SUFFIX to each file's name in the
                                 collection directory (--fs=.cfg writes
                                 NAME.cfg); the directory keeps its name
` + text[k:]
}

func runHelpText() string {
	return `Usage:
  karvi run [target inputs] [options] <device command words...>
  karvi run [target inputs] [options] --cmd TEXT [--cmd TEXT...]
  karvi run [target inputs] [options] --cf PATH|- [--cf PATH...]

Target inputs (at least one; command-line order is kept, the first occurrence
of a name keeps its position, names are lowercase):
  --target NAME, --host, --t     Repeatable inventory or direct target, glob,
                                 or range; single-quote a pattern (- reads
                                 stdin, one per line, as --tf - does)
  --tl LIST                      Targets in one argument, separated by commas
                                 or whitespace outside brackets; single-quote
                                 the list; each is a --target at this
                                 position, - reading stdin
  --tf FILE|PATH|-               Target file, or the files directly in a
                                 folder; - reads stdin
  --tfr PATH                     Target file, or a folder and its subfolders
                                 (targets.recursion-max-depth, default 3)
  --site GLOB, --device-group GLOB, --select-platform GLOB, --all
                                 Inventory selectors, matches at this position
  --exclude GLOB                 Remove name matches after duplicate removal
` + inventoryHelp + globHelp + selectPlatformHelp + `  An unknown row platform in the set refuses the run under the default, fail.
` + orderHelp + `  Folder reads skip names beginning with . readme or disabled, and editor
  backups (~ .bak .swp .orig .rej #name#); an empty source follows
  targets.empty-source (error or warn).

Device commands (one form per invocation):
  Positional words are joined with one space into one command.
  --cmd TEXT, --command, --c     Separate command; repeatable
  --sudo TEXT                    One command run as root by sudo, where the
                                 platform runs on the exec channel;
                                 repeatable, quoted as --cmd's value; a --cf
                                 line that is --sudo TEXT is the same; the
                                 password is the credential's enable field
                                 or NETSUDO (else NETENABLE), or none, sent
                                 as sudo -n
  --cf PATH|-                    One command per line, sent as written;
                                 repeatable; a folder sends each device its
                                 own file, DIR/NAME, NAME its collection
                                 file's (a device without one refuses the
                                 run)
  --cmd, --sudo, and --cf mix, sent in the order given.
  A lone --cmd or --sudo takes the words after it, to the line's end;
  after --cmd -- or --sudo --, every word to the line's end is the command.
  --sleep DURATION               Wait DURATION (1s..12h) before the next
                                 command, once the one before it returns;
                                 repeatable, in the order given, a command
                                 after the last; a --cf line that is --sleep
                                 DURATION alone is the same; the sleeps'
                                 total not above a set
                                 execution.device-timeout
  A command ending in \r sequences is sent without them, followed by that
  many carriage returns before the prompt is read (a [confirm] answer), and is
  blind; nothing else in the text is interpreted.

Interactive prompts (each attaches to the --cmd written right before it, never
after a --cf, or to the one freeform command; a command takes blind returns
or --expect, not both):
  --expect PATTERN=RESPONSE      When a line matching PATTERN (RE2) appears,
                                 type RESPONSE and a return; consumed once, in
                                 declared order; empty RESPONSE is a bare
                                 return; at most 20 per command. A response is
                                 device text, recorded in clear: not for a
                                 password
  --blind                        The prompt may not return: await the blind
                                 wait in place of the command timeout, and a
                                 prompt never seen is still a success with the
                                 notice prompt_not_observed_after_blind_send
  --blind-return N               Send N carriage returns with the command
                                 (0..20), before any read, and treat it as
                                 --blind
  --blind-wait DURATION          Prompt-return wait for a blind command, in
                                 place of the command timeout (0 does not wait;
                                 sets the lock-aware execution.blind-wait)
  --literal                      Send every command as written; no \r
                                 interpretation, a --cf line of --sleep or
                                 --sudo sent as text; a RESPONSE is always as
                                 written

` + commandBoundsHelp + `
Platform:
` + platformOptionHelp + `
Dispatch:
  --dispatch serial|parallel|wave
                                 How the devices run (dispatch.default, serial
                                 by default): one at a time; a fixed pool of
                                 workers over one queue; or waves whose width
                                 follows the host's CPU
  --dp, --dw, --ds               Short for --dispatch parallel, wave, serial
  --workers N                    The parallel pool's size
                                 (dispatch.parallel-workers; 0 the host's
                                 logical CPUs)
  --start-width N                A wave job's first width, and its floor
                                 (dispatch.wave-start-width; 0 from the host's
                                 CPUs)
  --max-width N                  A wave job's widest wave
                                 (dispatch.wave-max-width; 0 from the host's
                                 CPUs)
  --halt-on-error-count N        Start no further device once N have failed;
                                 those in flight finish
                                 (dispatch.halt-on-error-count; 0 off)
  --halt-on-error-percent N      Start no further device once the failed are
                                 N percent or more of the devices ended so
                                 far, checked as each ends, so a first
                                 device's failure halts at any N
                                 (dispatch.halt-on-error-percent; 0 off)
  --wave-gate-error-count N      Between waves, stop a wave job whose last
                                 wave had N failed devices
                                 (dispatch.wave-gate-error-count; 0 off)
  --wave-gate-error-percent N    The same at N percent of that wave's devices
                                 (dispatch.wave-gate-error-percent; 0 off)
  --wave-delay DURATION          A pause between waves
                                 (dispatch.wave-gate-timed-delay; 0s none)
  --continue-device-on-error     Do not stop later commands after a device error
  --no-daemon                    Execute in the client process
  --nof                          No output files: run and display, create no job
                                 folder (output.persist-command=false); not with
                                 --detach, --exercise, or --gather
  --of[=PATH]                    Output files on (output.persist-command=true),
                                 to the configured folder or to PATH
                                 (output.root), on every path; PATH only with =
                                 (a path as the next word is refused)
  --cd=PATH                      Also write each device's output to PATH/NAME,
                                 one file per device named by the device, a
                                 "! COMMAND" marker before each command's
                                 output and nothing else, replaced only when
                                 the device succeeds (crun.directory; ~
                                 expanded, relative to the working directory;
                                 auto the collection tree)
  --fs=SUFFIX                    Append SUFFIX to each collection file's name
                                 (--fs=.cfg writes NAME.cfg); without --cd it
                                 is --cd=. as well
  --follow                       Render durable records at the end (default)

Options:
  --transport SELECTOR           default, system, native, telnet,
                                 or a configured [ssh.transports] slot
  --management-address IP, --address, --a
                                 Override the address of the one selected device
  --address-authority TARGET=client|daemon
                                 Who selects TARGET's address: the client at
                                 planning (default) or the daemon at prepare;
                                 repeatable, TARGET names a device of the set
` + hostKeyPolicyHelp + `  --ssh-known-hosts-file PATH|auto
                                 Unified karvi trust store
  --format text|jsonl|json       Text (default), compact JSON Lines, or an
                                 indented JSON array for human inspection
  --echo                         Show prompt plus sent command in text output
  --live                         With --no-daemon: print each device's bytes as
                                 they arrive, one device after another (serial
                                 dispatch), in place of the text display; not
                                 with --format jsonl|json, --echo, --border,
                                 --noborder, --gather, --prefix, --dry-run, or
                                 another dispatch
  --border                       Replace the configured run border with dashes
  --noborder                     Disable configured and dynamic run borders
  --gather, --gather=false       Gather the text display at the job's end: a
                                 block per command, in it the devices that
                                 answered alike under one header (sets
                                 display.run.gather for the invocation, false
                                 turning a site's true off); not with --format
                                 jsonl|json, --echo, --detach, --follow=false,
                                 --nof, or --live, nor where the job keeps no
                                 commands.jsonl (output.persist-command or
                                 output.files.commands-jsonl false)
  --prefix, --prefix=false       Line mode: each line NAME: line, its device's
                                 name first, no header or border (sets
                                 display.run.prefix for the invocation, false
                                 turning a site's true off); not with --format
                                 jsonl|json, --border, --noborder, --detach,
                                 --follow=false, or --live
  --ipv4, --4                    Prefer IPv4 when both families are available
  --ipv6, --6                    Prefer IPv6 when both families are available
  --detach                       Submit and print the job ID and artifact
                                 directory; do not follow; exit 0 means accepted
  --follow, --follow=false       Show records as they become durable (default);
                                 false waits for the result without rendering
  --dry-run                      Plan on the client and probe the daemon; submit
                                 no job, send no target data, contact no device;
                                 print the inspection report in the --format
  --exercise                     Submit the plan and package for daemon-side
                                 validation of everything but the device; no
                                 ICMP, session, askpass, or command; print the
                                 exercise report in the --format
  --ping                         Send two ICMP probes to each target before its
                                 transport; skip a target that answers neither
  --noping                       Send no ICMP probes (the default unless
                                 network.ping-targets is true)
` + credentialOptionsHelp + `  --debug                        Safe transport, resolution, timing diagnostics
  --help, --h                    Show this help

Options are recognized until the first device command word; after it every
argument is device text. Run uses the per-user daemon unless --no-daemon is
supplied.

Set ssh.halt-run-on-host-key-mismatch=true to stop new scheduling after the
first changed or revoked host key while allowing already in-flight devices to
finish.
`
}

const loginHelp = `Usage:
  karvi login [options] DEVICE
  karvi login [options] --target DEVICE
  karvi login --host DEVICE [options]
  karvi DEVICE [options]

Open one interactive session with the first device of the assembled target
set. Options may appear before or after the device; -- makes a later argument
beginning with a dash a device.

Target inputs (command-line order is kept):
  DEVICE                         Positional device, repeatable; - reads stdin
                                 as --tf - does
  --target DEVICE, --host, --t   Repeatable inventory or direct target, glob,
                                 or range; single-quote a pattern (- reads
                                 stdin, one per line, as --tf - does)
  --tf FILE|PATH|-               Target file, or the files directly in a
                                 folder; - reads stdin
  --tfr PATH                     Target file, or a folder and its subfolders
                                 (targets.recursion-max-depth, default 3)
  --site GLOB, --device-group GLOB, --select-platform GLOB, --all
                                 Inventory selectors, matches at this position
  --exclude GLOB                 Remove name matches after duplicate removal
` + inventoryHelp + globHelp + selectPlatformHelp + orderHelp + `  Folder reads skip names beginning with . readme or disabled, and editor
  backups (~ .bak .swp .orig .rej #name#); an empty source follows
  targets.empty-source (error or warn).

Options:
` + platformOptionHelp + `  --management-address IP, --address, --a
                                 Literal management IP; selects no target
  --port N                       Destination port
  --transport SELECTOR           Default resolves to system; a login needs a
                                 system-compatible slot
` + hostKeyPolicyHelp + `  --ssh-known-hosts-file PATH|auto
                                 Unified karvi trust store
  --record[=PATH], --rec[=PATH]  Record the session; PATH only with = (a path
                                 as the next word is refused)
  --address-authority client|daemon
                                 Who selects the address: the client (default)
                                 or the daemon
  --ipv4, --4                    Prefer IPv4 when both families are available
  --ipv6, --6                    Prefer IPv6 when both families are available
  --ping                         Send two ICMP probes to each target before its
                                 transport; skip a target that answers neither
  --noping                       Send no ICMP probes (the default unless
                                 network.ping-targets is true)
` + credentialOptionsHelp + `  --quiet                        Suppress configured login header and footer
  --debug                        Safe transport, resolution, timing diagnostics
  --help, --h                    Show this help
  Specified, not yet available:  --ssh-option KEY=VALUE
`

const configHelp = `Usage:
  karvi config generate [--minimal|--full] [--force] [file]
  karvi config validate [--format text|json] [file|dir]
  karvi config show [--format toml|json] [--show-sources]
  karvi config show [--explain] [--show-sources] [key...]
  karvi config colors

Options may appear before or after the positional argument; -- makes a later
argument beginning with a dash positional. --help shows this text. config
colors prints every display.colors role in its colour, the configured theme
first and then the other: the key, the colour, what set it, and the escape.
Specified, not yet available: config validate --internal.

config show prints the effective configuration, its values as TOML lines or,
with --format json, a JSON object. With --explain, or with keys named, it
prints instead each key in turn as text, every key when none is named: its
value, source, default, environment variable, reload class, and lock. A key it
cannot show refuses the view, nothing printed: a name that is no key as the
load refuses it, config_unknown_key, and a key a table could hold that the
configuration does not set, config_key_unset. --format beside keys or
--explain is config_show_format_conflict. A key whose value is a place karvi
writes or reads has, after its default, a resolved: line, the path the next
activity in process would use, found by the activity's own rule without
creating anything, or error: CODE: message where the activity would refuse; a
candidate present on the host and passed by follows as a passed: line with its
reason, as do a scratch candidate too long for the askpass socket, present or
not, and a scratch root's folder absent that the operator cannot make, which
the activity warns about. The lines come from the configuration this
invocation loads, which its job runs under on every path; a running daemon
keeps only its socket, state, and log under the basedir it started with.
`
const sshHelp = `Usage:
  karvi ssh methods
  karvi ssh check [DEVICE...] [target inputs] [options]

ssh methods shows this host's SSH methods and keys. ssh check reads each
device's SSH and stops before it tries a key or password. No daemon runs.

ssh methods (reaches no device, writes nothing):
  A table for each kind: karvi's names first, then each transport's others.
  A site name no transport has gets a prohibited line of its own.
  OpenSSH is asked about each key through ssh-keygen -y, never a prompt.
  native, system                 x/crypto; the OpenSSH of ssh.transports.system
  on                             Offered; a stored key narrows the host keys
  off                            Not offered; a profile can add it
  -                              Lacks it; for a key, OpenSSH could not be asked
  weak                           Kept for old devices
  prohibited                     Ends a kind that has any: karvi's names,
                                 then ssh-algorithms.prohibit's
  your keys                      Each file of ssh.identities: yes or no, and why
  skipped                        Planning skips the file; why follows

ssh check:
  It finds each device of run's target inputs as a run does: address, port,
  platform, profile's lists. A device that does not resolve stops the check
  before any read. It writes nothing without --enroll or --replace. The
  policy (--ssh-host-key-policy) decides only the codes a run would fail with.

Report (one device):
  First line: the device as the store names it, address and port, SSH
  version. Then any red state: failed, incompatible, refused, or the key
  state when the store refuses each transport. OpenSSH reads the login part
  with no key, agent, or password.
  device                         The device's list of each kind
  native, system                 The choice: first of its list the device offers
  implicit                       The MAC under an AEAD cipher
  none in common                 The transport cannot reach the device
  host keys                      Each presented key, compared with the store:
                                 ok, changed, revoked; a type not read shows why
  new, gone                      Type not stored; stored type not presented
  failed CODE                    The store or its folder fails a run's checks
  user                           The user a run logs in as, or unknown CODE
  methods                        Login methods the device allows
  keys                           Key types it takes (server-sig-algs)
  your keys                      With --keys: the device's answer per key
  store                          With --enroll or --replace: each key added
                                 and removed, no change, or unchanged and why

Host key rows: the code a run would fail with (insecure accepts a changed key):
  host_key_changed               Only stored types the device does not offer,
                                 or another key of the chosen type
  host_key_revoked               The store marks the chosen type's key revoked
  host_key_not_enrolled          Under secure: no stored key the transport reads
  host_key_type_prohibited       No stored key the transport reads, and a
                                 prohibited type stored
  ssh_algorithm_negotiation_failed
                                 The device offers a stored type, by a method
                                 the transport does not offer
  ssh_algorithms_unavailable     No method to offer for any stored type

Device lines, more than one device (name, state, why; first that applies):
  TYPE not read: a type karvi could not read. A count line counts each state.
  failed                         The device or the store was not read
  incompatible                   No transport shares a method of each kind,
                                 whatever the store holds
  revoked                        It presents a key the store marks revoked
  prohibited                     host_key_type_prohibited on a row
  new                            No stored key, or host_key_not_enrolled
  changed                        A key changed, a type gone, or host_key_changed
  incompatible                   ssh_algorithm_negotiation_failed or
                                 ssh_algorithms_unavailable on a row
  ok                             None of these; TYPE new: type not stored

Store changes (--enroll or --replace):
  Both read every device first, then rewrite the store once, under its lock.
  The old file stays, its name plus .old. Both work under every policy, and
  make a missing store as accept-new does.
  Refusals: a pattern or negation (host_key_line_pattern), a line edited for
  another device, a misread name, a revoked key, --enroll and a changed key.
  never added                    A key x/crypto cannot read, a prohibited
                                 type, a revoked key; @revoked lines stay
  enrolled, replaced             Store lines edited; the audit log gets
                                 ssh.enroll or ssh.replace
  refused                        Store lines kept; the reason comes first
  failed, store unchanged        Not read in full, such as no host key offered
                                 (host_key_not_read), or the store not written

Colours and exits:
  Red marks a failure: failed, incompatible, none in common, a row's code,
  revoked, prohibited, refused, store unchanged. Orange marks a warning:
  changed where not red, weak, a problem, a type not read, a key skipped.
  One device exits as command does for its first red (110, 109, 5, 2), else 0.
  More devices exit 101 when any line is red, else 0.
  110                            Connection, no method in common, key not read
  109                            A host key or the store
  5                              A misread name (--enroll, --replace)
  2                              No method to offer for any stored type
  111                            Any count: audit event not written; change kept
  before any read                As command exits for the same code

Target inputs (at least one; command-line order is kept):
  DEVICE                         Positional device, repeatable; - reads stdin
                                 as --tf - does
  --target DEVICE, --host, --t   Repeatable inventory or direct target, glob,
                                 or range; single-quote a pattern (- reads
                                 stdin, one per line, as --tf - does)
  --tl LIST                      Targets in one argument, separated by commas
                                 or whitespace outside brackets; single-quote
                                 the list; each is a --target at this
                                 position, - reading stdin
  --tf FILE|PATH|-               Target file, or the files directly in a
                                 folder; - reads stdin
  --tfr PATH                     Target file, or a folder and its subfolders
                                 (targets.recursion-max-depth, default 3)
  --site GLOB, --device-group GLOB, --select-platform GLOB, --all
                                 Inventory selectors, matches at this position
  --exclude GLOB                 Remove name matches after duplicate removal
` + inventoryHelp + globHelp + selectPlatformHelp + orderHelp + `  Folder reads skip names beginning with . readme or disabled, and editor
  backups (~ .bak .swp .orig .rej #name#); an empty source follows
  targets.empty-source (error or warn).

Options:
  --keys                         Ask, as the login user, if the device takes
                                 each ssh.identities key; none signs; one device
  --enroll                       Add each presented key the store lacks; keep
                                 the rest; a changed key: refused, use --replace
  --replace                      Edit, as sed s/old/new/, every plain store
                                 line naming the device (alone, beside other
                                 names, or hashed): the presented key of the
                                 line's type for the old; a line of a type not
                                 presented removed; a key no line holds added;
                                 a new device enrolled
  --workers N                    Devices read at a time; 0 the host's logical
                                 CPUs (dispatch.parallel-workers)
  --address-authority TARGET=client|daemon
                                 Who selects TARGET's address: the client
                                 (default) or the daemon's rule, applied in
                                 this process; repeatable; TARGET in the set
` + platformOptionHelp + `  --management-address IP, --address, --a
                                 Literal management IP of the one selected
                                 device; does not select it
  --port N                       Destination port of every device
` + hostKeyPolicyHelp + `  --ssh-known-hosts-file PATH|auto
                                 Unified karvi trust store
` + credentialOptionsHelp + `  --ipv4, --4                    Prefer IPv4 when both families are available
  --ipv6, --6                    Prefer IPv6 when both families are available
  --debug                        What each read found, on standard error
  --help, --h                    Show this help
`
const daemonHelp = `Usage:
  karvi daemon start [--foreground]
  karvi daemon stop [--grace | --after=DURATION | --force]
  karvi daemon restart [--grace | --after=DURATION | --force]
  karvi daemon status [--format text|json]
  karvi daemon serve

Without an option, stop and restart refuse while the daemon reports active
jobs. --grace drains the daemon, of any version or build, so that it rejects
new jobs and exits after the last it holds, and waits for it to exit.
--after=DURATION drains and waits until the daemon exits or DURATION elapses,
whichever comes first, then forces the stop. --force stops at once; unfinished
work still receives terminal records. Interrupting a wait ends the wait alone:
the daemon finishes its jobs and exits. --help shows this text. Specified, not
yet available: daemon start --start-timeout DURATION.

A daemon serves the clients of its own build: its IPC schema and its build,
the Go build ID's last part that karvi version names, both equal the client's;
status shows each of the daemon's values over the client's. A submission (run,
crun, a stream's job) and daemon start drain a daemon of another build, killing
nothing: one holding no job exits and is replaced in the same invocation, and
one with jobs finishes them and exits, every submission refused until then
(daemon_draining). job follow and job cancel reach a daemon of any build at
the client's IPC schema. Status, stop, restart, and the drain reach a daemon of
an older IPC schema at its own; one of a newer schema is stopped with the newer
karvi.

Under daemon.launch = "systemd" the daemon is the unit
karvi-daemon@USER.service's, USER the client's own account (karvi-sysutil(8)
installs it), which no client drains or starts: a daemon of another build, or
none, refuses a submission and daemon start, naming systemctl restart or start
of the unit, and stop and restart are refused (daemon_managed).
`
const jobHelp = `Usage:
  karvi job list [--last N] [--failed] [--target NAME]... [--operator NAME]...
                 [--format text|json]
  karvi job follow JOB-ID [--format text|jsonl|json] [--echo]
                   [--border | --noborder] [--gather] [--prefix]
  karvi job cancel JOB-ID [--reason TEXT] [--follow] [--format text|json]

job lists the jobs of the output root, or operates on one accepted job, named
by the job ID of its receipt (the ID a detached run prints, and job list and
karvi watch show). No job verb launches a daemon.

list reads each job's folder and needs no daemon or credential: in shared
mode every job of the shared tree, every operator's, in individual mode the
operator's own. It shows the newest 20 jobs, newest first by job ID, whatever
their day: JOB-ID, TIME (the job's duration), STATUS, OPERATOR (the owner of
the job's summary), MODE (cmd, run, or crun), DONE as done/total, FAIL, and
TARGET, the devices, as many whole as the terminal's width leaves and the rest
counted as +N; to a pipe or a file nothing is cut. An unfinished job shows
STATUS unfinished, TIME blank, and u, unknown, in DONE and FAIL; ? flags a
folder whose summary cannot be read. --last N lists N rows, 0 every job kept.
--failed keeps the finished jobs whose exit is not 0. --target NAME keeps the
jobs that reached a matching device, NAME taken as run's --target takes it (a
glob, repeatable, a leading ! removing the devices it matches), and lists one
row per such device: JOB-ID, TIME, OPERATOR, MODE, OUTCOME (the device's own),
and DEVICE. --operator NAME, repeatable, keeps that operator's jobs. Each
filter judges a job before --last counts it. --format json prints an array of
the rows: each job's summary fields, its folder's path, and its operator.

follow renders the job's records from its beginning as the foreground run
would have, live until the job ends or at once for a job that has ended,
ends as the run's display ends (the footer, and a collection's line), then
in text lists the job's own failures from its summary (each "code: message")
on standard error, one to a line, and exits with the job's own exit.
--format, --echo, --border, --noborder, --gather, and --prefix mean what they
mean for run: every job, a command's too, is shown by run's display keys
(display.run.gather, display.run.prefix), which --gather and --prefix set
for the invocation. --gather of a job that kept no commands.jsonl (run with
output.persist-command or output.files.commands-jsonl false) is refused,
gather_option_conflict, the job untouched.
Ctrl-C stops only the follow; the job continues.

cancel stops the job and leaves every other job running; the daemon answers
at once and the job's unfinished work is recorded cancelled (exit 113).
--reason TEXT is recorded with the request. --follow waits for the job's end
and exits with the job's own exit. A job that already ended is reported with
its outcome; an unknown job ID is job_unknown. --help shows this text.
`
const setupHelp = `Usage:
  sudo karvi setup shared [--group NAME] [--mode 2770|2775]
  sudo karvi setup tab

setup shared prepares the site once, as root. Under /opt/karvi (0755) it
makes shared, and under that jobs, crun, and transcripts, the four in the
operators' group with group write and search and the setgid bit (2770, or
2775 with --mode), so every member writes into them and what is made below
stays in the group; beside shared, users (1770), where each operator's
private root is made. On /dev/shm it makes the scratch root /dev/shm/karvi
and its scoreboards (3770: the sticky bit too, so no member removes
another's folder or file) and capacity with its devices (2770, the
host-wide session ledger every member writes), and it writes
/etc/tmpfiles.d/karvi.conf, so systemd-tmpfiles makes the scratch root
again at every boot. --group NAME is the group; without it the primary
group of the operator who ran sudo is taken. Each directory is reported as
created, exists, or repaired (another group or mode set right, what it had
named); a path that is not a real directory is reported and left
(setup_directory_mismatch). The rule is reported as created, exists, or
updated; a file there that karvi did not write is reported and left
(setup_tmpfiles_mismatch). Run it again after changing the group or the
mode.

An operator's run never creates the scratch root: on a host without it,
the scratch, the control sockets, the scoreboards, and the capacity leases
stay under basedir, one operator's.

Once the trees exist, every operator's output.root, crun.directory, and
transcript.root default to them (sharedroot auto consults
/opt/karvi/shared, then /var/lib/karvi/shared) in place of the trees under
basedir; a tree the operator cannot write to is refused with the group
named. sharedroot none keeps the trees under basedir.

setup tab places karvi's bash completion under /etc/bash_completion.d, which
the bash-completion package reads at every login, so Tab completes karvi's
command words, options, values, device names from the inventory, and job
IDs from the scoreboard; the words come from the executable at each Tab, so
the file needs no change when karvi's words change. The file is reported as
created, exists, or updated; a file there that karvi did not write is
reported and left as it is (setup_completion_mismatch), and a host without
the bash-completion package is told (setup_completion_dir_missing). Where
the package is installed and /etc/bash_completion.d is missing, setup tab
makes it. --help shows this text.
`

const watchHelp = `Usage:
  karvi watch [--format tui|table|json] [--theme auto|dark|light|nocolor]
              [--color auto|always|never] [--refresh DURATION]
              [--stale-after DURATION] [--filter TEXT] [--sort KEY]
              [--once] [--help]

The screen shows one row per job from the scoreboards (scoreboards: the
shared folder and the operator's own), refreshed every watch.refresh (2s):
JOB-ID, TIME (the running duration, then the end time), STATUS, OPERATOR,
MODE, DONE as done/total, FAIL, ACTV (devices in flight), and TARGET,
with a line under the headings. Running jobs stand above a rule, finished
jobs below it newest first; the running rows and the rule stay on the
screen while the finished rows scroll; ! flags a stale running job, ? an
unreadable file. Keys: q or Ctrl-C leave; arrows or j/k select a row,
PgUp/PgDn a screen, Home/End the ends; Enter opens the detail pane on the
selected job and Escape closes it; left/right scroll the pane's
devices; / filters the rows by words, each a case-insensitive substring
that must occur in operator, job ID, target, mode, or status (Enter
keeps it, Escape clears it); s cycles the sort key in the columns' order
(time, status, operator, mode, fail, target) within each section and S
reverses it; t toggles dark and light for this screen; ? lists the keys.
--filter TEXT and --sort KEY start the screen with them and apply to
--format table, which prints the columns once; --format json prints every
snapshot and refuses both; the TUI needs a terminal on stdout. Human
timestamps, themes, and role colors are configured under [display]. karvi
job list lists the jobs the output root keeps.
`
