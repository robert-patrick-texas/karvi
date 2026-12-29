<img width="1672" height="941" alt="A Viking with hammer and shield standing against a storm of flying network switches" src="../images/viking-versus-network-storm.png" />

# karvi design: why it does what it does

This document states the settled design decisions of karvi in present tense:
what the program does, why that was chosen, and what was not taken. It is the
distillation of the decision records and worked design sessions that built the
program; those records are kept whole in the operator's private archive and are
not needed to read this. [`docs/ARCHITECTURE.md`](ARCHITECTURE.md) describes the
structure, [`docs/OPERATIONS.md`](OPERATIONS.md) and the guides beside it
describe how to operate, and the code and its tests are the reference for what
karvi does.

Each entry gives the rule, the reason, and the alternatives rejected. Where a
decision was amended, the entry states the rule as it stands.

## 1. Principles

**Truthful accounting.** Every device and every command ends in exactly one
recorded state, and the counts partition the total. A command whose outcome is
unknown (sent, then the job was cancelled or the daemon stopped) is recorded
`cancel` or `incomplete_shutdown`, never `success` or an error, and is
excluded from the error count. *Why:* an operator reading a summary must be
able to trust that `fail` means the device said no and `complete` means every
command was answered. *Not taken:* letting the driver's error stand for
a command the cancel interrupted; counting an unfinished device as failed.

**No silent policy bypass.** A configuration value the reader cannot honour is
refused at load, never ignored. A key karvi does not have is refused, and a
`KARVI__` variable naming none unless `config.reject-unknown-env` is false (then
a warning). A malformed selector pattern is refused, never an empty selection. A
credential file that fails its permission check fails the run even when the
backend is optional. *Why:* dropping a site's intent silently is worse than
stopping; the fault is found where it was made. *Not taken:* documented no-op
keys; an empty match for a bad pattern.

**One mechanism per concern.** One host-key policy for every mode and
transport; one selector grammar for the command line and every map; one
session engine over two byte streams; one record writer that every consumer
streams from; one list of final statuses; one function that names a device's
file. *Why:* two mechanisms for one concern drift, and each drift found in
this program's history was of that kind (two matchers with departing
grammars, two session engines with different escalation, three copies of the
status list with the sixth status in two). *Not taken:* conformance suites
holding two implementations equal.

**Secret-safe by construction.** The types that hold secrets refuse every
sink (`fmt`, JSON, gob, `slog`, templates), and the contracts that must not
carry a secret are proven unable to by a reflection walk and an import list,
not by review. The daemon never loads inventory, expands selectors, or
resolves credentials, and a transitive import test makes that a property of
the tree. *Why:* a property stated in a test cannot drift from the code.
*Not taken:* review-based assurance; a deny-list of environment variables.

**Deterministic selection, bounded concurrency.** Every non-default order is
reproducible from the record; every queue, table, and frame has a fixed bound
read before allocation; a shuffle is a hash of a recorded key. *Why:* a run
must be repeatable from what it wrote, and no input may size memory.

**Breaking changes accepted.** The program is pre-1.0 and its operator has
chosen speed over compatibility: renamed options and removed keys are not
aliased, every build replaces the daemon, and a digest is kept only where a
consumer requires it. *Why:* aliases reintroduce the ambiguities a rename
removed and a compatibility lane is a maintenance line nobody asked for.

## 2. The command line

**Unique-prefix abbreviation.** Every karvi word, a command word, a
subcommand, or an option name, may be shortened to any prefix that identifies
exactly one word valid at that position; a full name or alias always matches
even when it is a prefix of a longer name (`--t` is `--target`). An ambiguous
prefix is a usage error naming every candidate. Abbreviation never touches
device text. *Why:* the operator required it, and no off-the-shelf flag
library provides it, so the parser is karvi's own. *Not taken:* Cobra and
pflag.

**The freeform boundary.** In `command`, options end at the first freeform
word; in `run`, at the first positional word. After that karvi recognises no
option, no abbreviation, no `--`, and no help flag: every remaining argument
reaches the device unchanged, `-4` and `-h` included. Freeform forms exactly
one device command, and so do the words right after the value of a line's one
`--cmd` or `--sudo`; after `--cmd --` or `--sudo --` every word to the line's
end is that command, which may end a line of others. Several commands
otherwise take repeated, quoted `--cmd` and `--sudo`, or `--cf`, and freeform
beside them is refused (`cli_command_text_mixed`); an unknown option right
after a command's first word names both fixes. *Why:* the earlier parser
captured karvi options inside device text, so `traceroute -4 host` lost its
`-4` and a trailing `-h` printed help; the words after a lone `--cmd` or
`--sudo` read as the freeform command's and a commands-file line's do, and a
command's own option right after its first word cannot be told from karvi's
without `--`, since the parser never sees the shell's quotes (`--cmd uptime
--timeout 5s` keeps its declaration; [`docs/EXAMPLES.md`, chapter
96](EXAMPLES.md#96-root-commands-on-the-exec-channel-2026-11-04)). *Not taken:*
recognising options after positional words; a dash word after a command's
first word read as the command's (`-c`, `-h`, and `-4` are karvi's, and an
option karvi adds later would change such a line); a one-letter option there
refused (`karvi r -cmd df -c free -c "uname -a"` is three commands, and `--sudo
sh -c '…'` unquoted two, the second the login user's).

**Spelling.** One or two leading dashes are equivalent, `=` attaches a value
in either form, and aliases match exactly (`--target`/`--host`/`-t`,
`--cmd`/`--command`/`-c`, `--address`/`-a`, `-4`/`-6`). The option table
lists every specified option, built or not, so an abbreviation unique today
stays unique when a feature ships; an option the executable does not
implement is refused with `cli_option_unavailable`. Enumerated values are
declared in the table, so an unlisted value is a parser diagnostic. *Why:*
abbreviation stability across releases; one place declares what a value may
be.

**One error code per parser rule.** Each rule the parser applies has its own
code, all exiting as usage errors before any connection; ambiguity messages name
every candidate. *Why:* the unique-error-code rule of the whole program (see
[§15](#15-configuration-and-errors)). *Not taken:* a single `cli_usage` code.

**A device as the first word.** A first word that reaches no command and is a
plain name, none of `* ? [ \ ^ $` and no leading `!`, names a device: `karvi
r1` is `karvi login r1`, and `karvi r1 show clock` is `karvi command r1 show
clock`. The words after the device are read as `login`'s options; command
text, `--` with words after it, or an option `login` does not know and
`command` knows or finds ambiguous makes the line a command, as does one
`login` finds ambiguous and `command` knows (`-c`), and the mode chosen parses
the whole line, its help included (`karvi r1 --help`). A command word, alias, or
prefix keeps its meaning, an ambiguous prefix stays `cli_command_ambiguous`, and
any other word is `cli_command_unknown` before the configuration is read; a
device named as a command word is reached by `karvi login NAME`. Where the target set is assembled, before any claim or lookup, a
word one slip from a command word of four letters or more, ignoring case (a
letter added, dropped, or changed, or two neighbours swapped), that is no
inventory name is `cli_command_near_miss`. Where the mode looks the word up, a
name DNS says does not exist is `cli_command_unknown`, neither a command nor a
target; a timeout or a server failure keeps its `dns_*` code. Nothing records
that the shortcut was used, and the host-key policy, a stream's lines, and tab
completion are unchanged. *Why:* the two most frequent invocations, shorter by
their action word, with nothing after the parser new but the guard and the
refusal; the guard keeps a mistyped command word from becoming a connection.
*Not taken:* a lookup before the mode's; reading the line as a command first;
a trust-store check for a name DNS alone found; an ambiguous prefix tried as a
device; a code of its own for a word DNS does not know; a bracketed IPv6
address with its brackets removed; tab completion for the shortcut
([`docs/EXAMPLES.md`, chapter
71](EXAMPLES.md#71-a-device-as-the-first-word-karvi-device-2026-10-19)).

**Shortcuts stand for an option with its value.** `--pi`, `--pn`, `--pr`,
`--pj`, `--pa`, `--pl`, `--ps`, `--pg` stand for `--platform` with a built-in
platform name; `--dp`, `--dw`, `--ds` stand for
`--dispatch parallel|wave|serial`. A shortcut is a whole word of the table that
carries the value, so no handler knows the shortcuts exist and the last
spelling on a line wins. `--tl LIST`, an option of `command`, `run`, `crun`,
and a stream's lines but not of `login`, adds each name as a `--target` at the
list's position, splitting at commas and white space outside brackets (a
backslash keeping the character after it), so `--tl 'router[1,4]'` is one name
and the plan and manifest record target inputs and never a list.
*Why:* the operator's most typed values; nothing after the parser changes.
*Not taken:* aliases (an alias still takes a value); a list kind in the plan.

**A device of `-` reads standard input.** `-` as the value of `--target`
(`--host`, `-t`), as a `--tl` name, alone or among others, or as the positional
device of `command` and `login`, reads the devices from standard input, one per
line, as `--tf -` does: the parser records it as a `--tf -` at its position.
Standard input is still read by one input (`stdin_source_repeated`), a stream
line may not give `-` to `--target` or `--tl`, and `job list --target -` is
refused (`target_source_stdin_invalid`), since that `--target` filters jobs.
`karvi -` stays the stream, and a device named `-` is reached through a target
file alone.
*Why:* operators type `-t` and `-tl` by habit and pipe their lists; one
recorded kind leaves every reader of `--tf -` as it was.
*Not taken:* `-` only as a whole `--tl` value (a list's names are each a
`--target`); a kind of its own in the parse; `job list` reading its filters
from standard input ([`docs/EXAMPLES.md`, chapter
93](EXAMPLES.md#93-standard-input-as-a-device-2026-11-03)).

**Declarations attach backwards.** `--expect`, `--blind`, `--blind-return`,
`--timeout`, and `--maxbytes` attach to the command source written right
before them, which must be a `--cmd`, or to the one freeform command; an option
that is no command between them does not count. A declaration before the first
command, or after a `--cf`, is a usage error (`declaration_before_command`,
`declaration_with_commands_file`). *Why:* position is meaningful in one
direction only, so a reader never guesses which command a leading declaration
meant, and one after a file would read as the file's last line's, which takes
no declaration ([`docs/EXAMPLES.md`, chapter
79](EXAMPLES.md#79-a-command-file-per-target-2026-10-25)).

**`--record[=PATH]` and `--of[=PATH]` take their path with `=` only.** A bare
`--record` or `--of` is the switch; a word after it is the device. *Why:*
executed examples showed `cmd --of xe-1 show clock` misread as a folder
`xe-1` and a device `show`, and a heuristic ("a path if it has a slash")
would make one line mean two things. *Not taken:* the space form; a new
parser kind.

**An option that takes its value with `=` alone refuses a detached value.**
`--of[=PATH]`, `--record[=PATH]`, `--cd=PATH`, `--fs=SUFFIX`, and
`--credcsv=FILE` are written alone (the last three never) or as `--NAME=VALUE`.
On a stream line, which holds one option, any text after a space is refused, the
line dropped with its number; on the command line, any of them bare and followed
by a word of a path's form (`/`, `~`, `./`, `../` at its start, or `.` or `..`
whole) is refused before any device is contacted or transcript claimed.
Both are `cli_option_value_detached`, the message naming `--NAME=WORD`; a bare
`--cd`, `--fs`, or `--credcsv` stays `cli_option_value_missing`. Any other word
keeps its position's meaning (`command --of r1 'show clock'`), so a relative path
without a prefix still reaches the device as text, and the documents say to write
`--of=out`. *Why:* executed, `run --of /x --cmd 'show clock'` sent `/x --cmd
show clock` to the device, `command --of /x r1` and `login --record /y r1` took
the path for the device (the latter naming a transcript after it), and a
stream's `--of PATH` line did the first at every job. The path form decides a
refusal, never a meaning, so the entry above stands: a line still means one
thing. *Not taken:* refusing every word after a bare switch (`command --of r1
…` would break); the spaced value on a stream line.

**The `job` word.** Every operation on accepted jobs lives under `job`: `job
list`, the jobs of the output root, and `job follow JOB-ID` and `job cancel
JOB-ID`, each taking one ID; none launches a daemon. *Why:* a verb on jobs
belongs to a `job` word, and the `daemon` word keeps the daemon's lifecycle.
*Not taken:* `run --follow JOB-ID` (`--follow` is a boolean); `watch JOB-ID`
(the watch screen shows counts, never records); `daemon cancel`.

**`crun` is a command word sharing `run`'s grammar.** It takes `run`'s option
slice, `--cd=PATH` and `--fs=SUFFIX` among them, may name no command, and
dispatches to `run`'s handler with the collection set. The record's activity
type stays `run`. *Why:* the site's most frequent invocation deserves its own
verb rather than a 44th option, and one shared slice means a new `run` option
reaches `crun` by construction. *Not taken:* `run --collect`; a new activity
type.

**Stream mode.** `karvi stream` (aliases `karvi s`, `karvi -`) reads standard
input line by line: a line beginning with a dash and one more character is one
run option, one dash or two alike as on run's command line; any other line, a
`-` alone among them, is one command sent as written, quotes and all; blank and
`!`/`#` lines are skipped. The draft has two parts: the part that stays from one
job to the next, the targets, the options, and the commands given in option
form, and the commands given as bare lines, which are the job's. A job's
commands go in the order typed, and a declaration line after a `--cf` line is
dropped, as `run` refuses the declaration there. An option line's word is
resolved through run's own table, so `--cmd` and its aliases, `--cf`, and the
`--expect`/`--blind`/`--blind-return` declarations belong to the commands, each
declaration with the command before it, an abbreviation or an `=` spelling means
what it means on a command line, and an `=` value runs to the end of the line.
The one exception is a line of one word that begins a directive, never an
option's abbreviation: a directive is always one word, so `--g` may be a
mistyped `--go`, and taken as `--gather` it would stay in the draft unsaid; the
line is dropped as `cli_option_ambiguous: --g is ambiguous in stream: --gather,
--go`, the options and the directives the word begins in one sorted list, as
`--purge`'s refusal names both purges, and a bare `--se` names
`--select-platform` and `--sendit`. Full names and aliases match as before
(`--gather`, `--c`, `--pr`), as do a word no directive begins (`--ga`), a word
with `=` (`--g=true`), and a line of two words (`--se cisco_ios`); `run` and
`command` keep the prefix rule, having no directive. A value wholly wrapped in
one pair of quotes, double or single, with no other of that quote inside, loses
them as a shell would remove them; every other quote is
sent as written. A line leaving text no option takes (`- foo`, `-- foo`,
`--no-daemon yes`), which `run` would read as freeform command text taking every
command after it, is dropped as `cli_positional_unexpected`. The directives are
whole lines, one dash or two alike: `--go` (or `--sendit`) executes the draft as
`run` would and clears the bare-line commands, with a notice and no job when no
command is left to send; `--clear` clears them alone; `--purge-commands` (from
`--purge-c`) empties every command; `--purge-targets` (from `--purge-t`) removes
every target input run's table marks (`--target`, `--tl`, `--tf`, `--tfr`,
`--site`, `--device-group`, `--all`, `--select-platform`); `--purge` or
`--purge-`, naming both, is refused as `cli_option_ambiguous`; `--reset` empties
the draft; `--restart` empties it and reads the configuration again (the next
entry); `--end`, `--quit`, `--exit`, EOF, or Ctrl-C leave, a Ctrl-C outranking
lines already read. A bad line is reported with its number and dropped, the
draft standing; `--cf`, `--tf`, and `--tfr` may not name `-` in any spelling,
since standard input is the stream; a read failure or a line over 1 MiB ends the
stream with `stream_input_read_failed`. The exit is the last job's, 0 when none
ran. `--cd` and `--fs` are option lines of the part that stays: `--go` and
`--clear` keep them, `--reset` removes them, a later line replaces the value
(the last spelling wins), and `--cd=.` is the stream's working directory; one
file per device per directory means a later job to a device replaces the earlier
job's file, which `--fs` keeps apart (`--fs=.ver`, then `--fs=.run`). An
`=`-only option line takes its value with `=` alone, text after a space refused
when the line is read; the value checks of `--cd` and `--fs`, and the check for
both of `--ping` and `--noping`, `--ipv4` and `--ipv6`, or `--credenv` and
`--credcsv`, run when the line is read too, so a bad line is dropped with its
number and the draft stands; at `--go`, a draft with `--fs` and no `--cd` takes
the stream's working directory. Typed at a terminal, a line is edited with the
usual keys, the Delete key among
them, and the up arrow recalls earlier lines (the line editor
`internal/termline` over `golang.org/x/term`, vendored, which the credential
prompts share): the terminal is in raw mode for one line's read alone, through
the tree's one raw-mode helper, and back in its own mode for every message and
every job, so a job's display, its Ctrl-C, and its credential prompt are
unchanged; the reader reads a line when the loop asks for it and never beside a
job, which would hold the raw mode through it; the editing echoes on the
controlling terminal, and a line typed ahead during a job, which the terminal's
own mode ends with `\n`, is translated to the Enter the editor takes. *Why:* a
job composed line by line at a terminal or piped from a script, reusing the
table parser and the run path so no rule lives twice; a typo must not cost the
draft; a command the operator gives in option form is a standing part of the
draft, sent by every job until purged, and a bare line is the job's alone; one
dash and quotes mean on a line what they mean to `run` and the shell, so an
operator's command-line habits carry over; a line `run` would read as
freeform text must never take the commands after it; and a one-word line that
begins a directive may be a mistyped one, so it never quietly becomes an option
for the rest of the stream. *Not taken:* directives as table options; shell-style splitting of an option line (`--tl r1 r2` gives the
case, and a command's own quotes would be lost); a `- foo` or `-- foo` line sent
as a command; `--purge` as both purges; every command cleared by `--go`; a
prompt; raw mode held across a job (the job's Ctrl-C would become a byte to
read), which a reader reading ahead had done until the credential prompts showed
it; GNU readline (not reachable without cgo; `rlwrap` remains an operator's
choice); a generic error for the read failure (every path carries its own
code); the prefix rule for a one-word line that begins a directive (`--g` taken
as `--gather`, unsaid); the exception on every line (`--se VALUE`, two words, can
be no directive); a minimum prefix length per option (it changes `run` and
`command`, which have no directive).

**A stream's restart.** `--restart`, a directive of its own (the word whole),
empties the draft, its commands and its targets, as `--reset` does, and reads
the configuration again as the stream's start does: the files with their
includes and locks, the environment, and the operator, under the stream's
command-line options and `--set`, the snapshot validated and its warnings said,
and at a terminal the opening line again. The read sits at the directive's
line, and every later job's snapshot is made from it; a job through a daemon
carries it in its plan, the daemon's own `daemon.*` values unchanged. A reading
that fails ends the stream as its start would have refused it, with the
failure's code and exit (2, or 3 for a lock violation), after `stream line N:`.
The line count, the last exit, and the recalled lines go on. *Why:* an edit
taken without leaving the stream and typing its draft again, at a line the
operator types, so one stream holds two readings only where the operator marks
the boundary; and no job runs under a configuration the operator meant to
replace. *Not taken:* `--reset` reading again; the draft kept across the read;
the read at the next `--go`; the process executed again (a pipe's buffered lines
and the recalled lines lost); the stream going on under the old reading, or with
none, after a failed read; the line count or the exit starting again
([`docs/EXAMPLES.md`, chapter 53](EXAMPLES.md#53-a-streams-restart-2026-10-10)).

**Help is laid out at print time.** The help texts are constants kept in step
with the parser table by a drift test; a pass at print time adds blank lines
and colour (headings bold, option words in the `accent` role, the action word
of every `Usage:` line in the `success` role, the title's tag in `label`),
following the display's colour rule, plain on a pipe under `auto`, in a file,
and under `--nocolor` or `--ansi strip`.
*Why:* readable on a terminal while the constants, the drift test, and pipes
carry no escapes. *Not taken:* escapes in the constants; a `--color` option
for help alone.

**Tab completion answers from the parser table.** A hidden word, `karvi
__complete CURSOR WORD...`, walks the table to the word under the cursor and
prints candidates: command and option words, enum values, known platforms,
registry keys for `--set`, device names from the inventory, job IDs from the
scoreboard directory, and `:files` where bash should complete paths. It creates
nothing, contacts no daemon, and prints nothing on any failure. One bash
function serves `karvi`, `karvi-prune`, and `karvi-audit`; `sudo karvi setup
tab` installs it. The function runs the command word it was given, so a shorter
name a site links to the executable completes once the site binds it in a file
of its own (`complete -F _karvi k`). *Why:* the grammar is data the drift test
already keeps honest, so a word added to the table is completed by construction.
*Not taken:* a generated static script (stale at the next change, blind to
inventory); listing aliases (the list would double); `k` bound in karvi's file
(an operator whose `k` is an alias, often kubectl's, would lose Tab on it); a
name given to `setup tab` (every later run would have to name it again or drop
it).

## 3. Targets, inventory, and platforms

**Target names ignore case.** A direct target's name is lowercased. Duplicate
removal (by full name) and `--exclude` ignore case as a typed name does;
ordering and the shuffle rank use the lowercase name. *Why:* a name typed in
another case names the same device. The Turkish `İ` is the one exception: its
lower case is a plain `i`, which makes another name, so a direct target that
holds it is refused (`device_name_letter_unsupported`). *Why:* `-t İrtr1` was
looked up as `irtr1`, past the inventory's own `irtr1`. *Not taken:* keep the
`İ` in the name; a `lowercase` name transform makes it an `i` again.

**One target set, assembled in command-line order, in every mode.** `login`,
`command`, and `run` assemble one list from a positional device, repeatable
`--target` (globs and numeric ranges allowed), `--tl` (not in `login`),
`--tf FILE`, `--tf DIR`, `--tfr PATH`, and the inventory selectors `--site`, `--device-group`,
`--select-platform`, `--all`, each contributing at its position; the first
occurrence of a name keeps its place, later duplicates are removed, then
`--exclude` matches, then `dispatch.order` orders the result. `login` and
`command` connect to the first device of the set, and refuse a literal
`--address` when the set holds more than one. *Why:* inventory matches had been placed before direct targets
regardless of the line, a defect; one rule covers every source and mode, and
an operator can pick a device from a file without a script.

**Negation on the command line removes.** A `--target`, `--site`,
`--device-group`, or `--select-platform` value beginning with an unescaped `!`
removes matching devices from the set the other inputs selected; alone it
selects nothing. `--exclude` matches names only and refuses a double negative.
In a target file a line beginning with `!` is a comment. *Why:* the operator's
direction: negation behaves as `--exclude` does.

**A plain name names one device.** A target name with no glob, typed, read from
a target file or standard input, or spelled by a range, matches an inventory
device by its name as written, its full name, or its ID, case ignored. A name
that more than one device matches is refused, `target_name_ambiguous`
(inventory, exit 5), after the inventory loads and before planning. The message
lists, for each device, the word that names it alone: its name as written, else
its full name, else its ID. The ID always names it alone: no ID is another
device's name. Tab completion offers the same word, and an
`--address-authority` TARGET names one device of the set the same way. A glob
selects every match, and `!` and `--exclude` remove every match;
under `--i` a range selects as a glob does. *Why:* the first match was taken
without a word: two tenants' `router1`, under the transforms to `.example.net`
and `.example.com`, reached the first tenant's device
([`docs/EXAMPLES.md`, chapter
117](EXAMPLES.md#117-one-name-one-device-2026-12-07)). *Not taken:* the first
match (a silent wrong device); the typed name taking the default name transform
(a site rule between the operator and the device, which renames a consultant's
customer devices by the laptop's home rule); DNS to confirm or choose among rows
(karvi resolves only the name chosen).

**A bracket of digits is a numeric range, in every selector.** A bracket
holding only digits, hyphens, and commas is a list whose every item is a number
or two numbers joined by one `-` (`[1-12]`, `[01-12]`, `[1,4,7-9]`), a range
written at its lower bound's width (`[01-12]` is 01 to 12, `[1-12]` unpadded);
brackets multiply. A pattern holding one matches a name exactly when the name is
one the pattern spells, tested by number with no list built, so a range of any
size matches. The grammar is one in every selector: `--target`, `--site`,
`--device-group`, `--select-platform`, `--exclude`, a `!` value, target files,
`job list --target`, the credential CSV's selector columns, and the rules of
`credential-policy-map`, `session-init-map`, and `ssh-algorithms-map`. A
single-digit range (`[1-3]`) and a bracket holding any other character
(`[a-c]`, `[!0-3]`) stay classes. A bracket of those characters that is no such
list (`[1-]`, `[-5]`, `[1,,3]`, `[1-3-5]`), or that holds white space beside a
digit (`[10, 12]`), is refused when the pattern compiles, as a reversed range
is, and a backslash reaches the class (`[1\-]` is `1` or `-`). A `.cloginrc`
pattern, a configuration lock, and a file-path glob keep their own grammars.
*Why:* as a class, a credential row `router[10-12]` matched none of router10 to
router12, which took the next row's account with no warning, and `--site
'pod[1-12]'` took pod1 and pod2 and missed pod10 to pod12; a pattern that
matches the names it would name on the command line means one thing wherever it
is written; a forgotten bound or a stray space is likelier than a wanted
literal `-`, `,`, or space ([`docs/EXAMPLES.md`, chapter
103](EXAMPLES.md#103-numeric-ranges-and-the-inventory-option-2026-11-07)).
*Not taken:* a hyphen at an edge kept literal as a class keeps it (two readings
of the same characters, `[1,,3]` and `[1-3-5]` then needing rules of their
own); the spaces ignored (a second spelling of one range); the `.cloginrc`
matcher following (it is read as RANCID's clogin reads it).

**A range in a target creates the names it spells.** A `--target`, a `--tl`
name, a positional device, and a target-file, standard-input, or stream line
whose only pattern is numeric ranges stands for the names it spells, in written
order, as if each were typed in its place: an inventory device or, absent from
the inventory, a direct target. A created device records the spelled name as
`input_target`, its typed case kept (`Switch0[1-2]` records `Switch01` and
`Switch02`), and an inventory device its inventory name, as for any typed name;
the job manifest keeps the value as typed. A value holding a glob as well spells
words that each select from the inventory (`router0[1-2]*` is `router01*`, then
`router02*`). A `!` value, `--exclude`, and the inventory selectors match and
create nothing. *Why:* a range only matched the inventory, so `--tl
'switch0[1-3]'` for devices not yet listed stopped with
`inventory_empty_selection`, and the operator typed the names out one by one;
a range on the command line is the operator's shorthand for the names; one
device's name per record, and the planner rebuilds a direct device from
`input_target`. *Not taken:* a range that
only matches (no creation); a range that always creates (no inventory-only run,
below); the value as typed in every record (a name no device has, the record
not saying which).

**`targets.max-created-names` bounds the names one value creates.** Unless the
run is inventory-only, a value whose ranges spell more than
`targets.max-created-names` names (1 to 100,000, default 1000, lockable;
brackets multiplying) is refused with `target_created_names_exceeded` (usage,
exit 4), the count stacked over the limit and a last line saying that with
`--i` it selects from the inventory: a command-line value after the
configuration is read and before any target file, the inventory, or DNS, a
file's or stream's line as it is read; nothing is made. The limit is per value.
*Why:* a mistyped bound (`box[78000-99999]` for `box[78000-78099]`) would
resolve and plan 22,000 names; measured on the released build, the client plans
100,000 devices in under a minute at under 1 GiB, and a daemon job's ceiling is
near 36,000 whatever the site sets (the credential frame's fixed body), so the
maximum sits above every job that can run and bounds a mistyped `--set`
(100,000,000 would build a list of tens of GB before any refusal); a site that
needs more names lists them in a target file, which has no bound. *Not taken:*
`targets.range-max` (reads as any range's size); no limit, or no maximum; a
total per run; a limit under `--i`, where nothing is built; 10,000 as the
maximum (near the default IPC frame's ceiling, refusing a raise `--no-daemon`
runs).

**`--inventory` runs only the inventory's devices.** `targets.inventory-only`
(default false, lockable) and the option that sets it for one invocation,
`--inventory[=FILE]`, `--inv`, `--i` (one dash as two), in `login`, `command`,
`run`, `crun`, and stream lines. Under it a plain name the inventory lacks is
not run: the job is refused after the inventory loads and before planning,
`target_not_in_inventory` (inventory, exit 5), every such name once as typed
under the count, after ten "and N more", ahead of `inventory_empty_selection`;
a range or glob creates nothing and selects the inventory's devices among its
names, in inventory order, at any size, the limit not applied and missing
numbers absent. Each `=FILE` adds a file in command-line order, and together
they are the run's whole inventory, the configured sources unread: a CSV, or a
hirdir bundle, read with the loader's defaults, `~` and a glob resolved by
karvi as for a configured path, a missing file or a glob matching none
`inventory_missing`, a file reached twice read once under its first value, a
device in two files one device, with the loader's coalesce warning, when its
rows agree and `inventory_conflict` when they differ. Each value is a source
named as typed (`--inv='pods/*.csv'` is the source
`pods/*.csv`), the name the plan's provenance and the notices carry; the
inventory selectors draw from the files and add up as everywhere. The value
attaches with `=` alone (`cli_option_value_detached`), and an empty `--inv=`
is `cli_option_value_missing`, never a bare `--inv`. The bare option goes
through the lock-aware layer, so a site's lock refuses it as it refuses
`--order`. A stream's `--inv` line stays from job to job; `--reset` clears it
and `--purge-targets` leaves it. *Why:* where a range creates, a mistyped name
becomes a direct target, and an operator working from a list of known devices
asks that only they run, often from a file of their own; the label on the line
is what was typed, as a glob source already puts one name on several files;
`--inv=$F` with F unset read as bare would put the site's whole inventory in
place of the operator's file. *Not taken:* a range's missing numbers refused
under `--i`; written order under the key (each match ranked by its place in
the range, which a glob has no counterpart for); refusal at the first absent
name (one rerun per name); `--i=false` (`=` carries a file, and `--set` turns
the key off where not locked); one fixed source name for every command-line
file, or the resolved path; an empty value read as bare, as `--of=` is; tab
completion reading the files on the line (later, if asked).

**A direct target is told by its path.** A device is a direct target when its
source path is `cli`, which no inventory path can be, since the loader makes
each absolute; a source's name, configured or an `--inv` value, is a label
alone, and `direct` is one like any other. The planner's `platform_not_set`
skip and the `karvi DEVICE` guard ask the inventory package. *Why:* a configured
source named `direct` lost its devices' `platform_not_set` notice, and `karvi
lgoin`, an inventory name there, was refused as `cli_command_near_miss`; names
typed on the line (`--inv=direct`) open the same collision. *Not taken:*
`direct` refused as a source name (an `--inv` value is a file name); a marker
field in the source (a plan schema change for what the path already tells).

**Quoting a pattern is the shell's, and the help says so.** The help's
`--target` and `--tl` lines say to single-quote a pattern or list, and the
operations guide says why: unquoted, bash may replace a bracket pattern with
file names from the current folder, splits a brace pattern into words (the
second becoming device text), and in an interactive shell expands a `!` even
inside double quotes, so double quotes serve unless the value holds `!` or
`$`. *Why:* karvi sees only the words bash passed and cannot tell them from
words typed. *Not taken:* a guard in karvi; braces given a meaning (a second
spelling of the range; a quoted brace already fails safe, a name DNS does not
know or a refusal under `--i`); a change to target files or stream lines,
which no shell reads.

**Target folders and recursive folders.** `--tf DIR` reads the regular files
directly in a folder in byte order, skipping dot files, `readme*`, `disabled*`,
and editor backup names; `--tfr PATH` descends depth-first to
`targets.recursion-max-depth` (default 3), a folder beyond the limit an error
never silently skipped. `targets.empty-source` (`warn` or `error`, default
`error`) governs a source that yields nothing; a missing or unreadable source
is always an error, and an empty final set always is. *Why:* hierarchical
host-list folders without scripts, with hidden and backup files never read by
accident, and no source silently ignored.

**Commands files are literal.** `--cf` reads a file and sends its contents as
written: blank and comment lines are sent, only the line terminator is
removed, and a zero-byte file is an error. *Why:* karvi does not alter device
text.

**Dispatch order is reproducible from the record.** `dispatch.order` is
`default` (as encountered), `sorted` (by name in natural order, as a gathered
header's fold lists names: `router2` before `router10`, `edge1` before
`edge01`), `shuffle` (each device ranked by SHA-256 of `dispatch.shuffle-key`,
a NUL, and the lowercase name, a permanent contract), or `random` (`shuffle`
with epoch seconds as the key). The order and the key are recorded in the
manifest, the command record, and the login metadata, so `shuffle` with the
recorded key reproduces a `random` run. *Why:* the previous manifest recorded
neither order nor seed; `sorted` orders a name's numbers as an operator reads
them, by the one comparison the fold uses. *Not taken:* a date in the shuffle;
lowercase byte order for `sorted`, which takes digits as characters
(`router10` before `router2`).

**Alternates are recorded, never retried.** karvi probes only the selected
address; inventory alternates exist for audit, exercise, and a future explicit
failover. *Why:* implicit failover would repeat a non-idempotent command on a
device the operator did not choose.

**The known platform set has one definition.** A known platform is one of the
eight built-ins (`generic`, `cisco_ios`, `cisco_xr`, `cisco_nxos`,
`juniper_junos`, `arista_eos`, `linux`, `linux_shell`) or a configured
`[platform.NAME]` table; names compare after trimming, case folding, and a
built-in's other spelling, and are recorded lowercase under the built-in's name.
A table for a built-in overrides that built-in's allowed fields; a table for a
new name is an alias whose `driver` must name a built-in and which inherits that
built-in's whole compiled definition (prompt levels, prompt and failure
patterns, paging, exit commands, ports, session cap), its own fields overriding.
A table name is a literal (no glob character, no leading `!`), and prompt and
error patterns are compiled data, never configuration. *Why:* before this rule a
table's `driver` was only a label: a new name ran as `generic`, so a rejected
command was recorded as succeeded. Reviewed data, not ad hoc configuration,
decides parser behaviour. *Not taken:* lowercasing table names in the loader (it
would change the configuration digest for a naming rule the platform package
owns).

**The built-ins carry the market's names, and the other spellings read as
them.** `cisco_ios` is IOS and IOS XE alike and `cisco_xr` IOS XR, as Netmiko
and NTC's TextFSM templates name them; `cisco_xe` and `cisco_iosxe` are read as
`cisco_ios`, and `cisco_iosxr` as `cisco_xr`, by `platform.Normalize`, wherever
a platform name is read: an inventory row and a source default, `--platform` and
`--select-platform`, `platform-resolution.default` and
`platform-resolution.unknown-fallback`, a `[platform.NAME]` table's name and its
`driver`, and a map rule's or a credential row's `platform`
(`matching.PlatformValue`). Records, tables, rules, and output name the
built-in; a glob matches built-in names alone; two tables read as one platform
are refused (`config_platform_name_invalid`). A table with a `driver` is a
derived definition, for a device family that differs, never a spelling. *Why:*
an inventory written for Netmiko, NTC's templates, or scrapli names a karvi
platform as it stands, and a spelling read where case is folded leaves no second
name for a site's table or map rule to miss ([`docs/EXAMPLES.md`, chapter
86](EXAMPLES.md#86-platform-names-the-markets-2026-10-28)). *Not taken:*
scrapli's names kept, with the market's shipped as aliases in code or as tables
in the generated configuration, each keeping its own name past the read (a
table's tuning and a map rule reach one spelling alone, and a missed copy fails
silently); aliases following their base's table and rules matching the base (a
new mechanism where `Normalize` gives the same); Netmiko's `cisco_xe` as the
built-in (the references name IOS and IOS XE `cisco_ios`).

**One `linux` platform; a class of servers is an alias.** Every Linux server is
the built-in `linux`, or `linux_shell` where it refuses exec, and karvi has no
definition per distribution. A site that wants other collection commands, caps,
or ports for a class of servers writes a `[platform.NAME]` alias with `driver =
"linux"`, as for any built-in. *Why:* a server runs the command in its own
shell, and what karvi reads back does not differ in kind between
distributions; an alias already carries what a class of servers needs. *Not
taken:* a built-in per distribution (`ubuntu`, `rhel`), each a copy of `linux`
with nothing of its own.

**A platform's `channel` says what karvi asks of the SSH session channel.**
`channel = "shell"` is the interactive shell of the device session; `channel =
"exec"` is one exec request per command. Built-in `linux` is `exec` and every
other built-in `shell`; an eighth built-in, `linux_shell`, is `linux`'s
definition with `channel = "shell"` and `linux` as its base driver, so it is
admitted wherever `linux` is and its records name `linux_shell`, and a table may
name it as its driver. Any `[platform.NAME]` table may set either word on any
driver, unchecked: an alias of `arista_eos` or `cisco_xr` with `channel =
"exec"` runs as asked, and a device that refuses the channel fails with
`ssh_session_channel_refused`. A definition that leaves `channel` unset is
`shell`. The channel is resolved once per target at planning and carried in
the plan and the manifest, shown on a dry run's `intended:` line; the daemon
does not re-evaluate it, and no option sets it for one run (`--platform NAME`
does). A target planned over telnet whose platform says `exec` is refused at
planning, naming both. `login` is always interactive; `crun` follows the
platform. *Why:* whether a device takes an exec channel is the device's nature,
which is what the platform carries, while the transport is only the SSH
implementation and either can open both; one job mixes routers, servers, and
servers that refuse exec, so the choice is per target, and an inventory row
naming `linux_shell` makes it without a table; what a vendor's later releases
accept is the operator's to decide, not a list karvi keeps; telnet has no exec
in any version, and a shell run in its place would record no exit status while
looking like a record with one. *Not taken:* exec as a transport or an
implementation ID; a per-run `--exec`; an admission list limiting `exec` to
`linux`; `session` as the field's name (`session-cap` and `session-init` use
the word for the whole device session); a boolean (the word leaves room for a
NETCONF subsystem); `linux_shell` as an alias in a shipped configuration file,
which a site's own global file would replace.

**A device's platform is resolved once, at planning, in a fixed order.**
`--platform NAME` on the command line, else the inventory row's value, else
the source's `defaults.platform`, else `platform-resolution.default`, whose
shipped value is `cisco_ios`; an empty value gives `generic`. A platform from
the first three steps is *set*; one from the default is *not set*, and the
distinction is what selectors and maps match on. *Why:* production fleets are
Cisco-dominated, and an unlisted target that ran as `generic` sent no enable,
no paging, and recorded a rejected command as succeeded, or the operator wrote
`--platform cisco_ios` on every line; karvi infers nothing from a name or an
address. *Not taken:* inferring a vendor; a prompt; keeping `generic`.

**An unknown row platform refuses the activity.** Under the default
`platform-resolution.on-unknown = "fail"`, an inventory row whose platform is
not known, for a device in the target set, refuses the run at planning with one
error naming every unknown value, its source and line, and the known names;
`warn` lets the device proceed as `platform-resolution.unknown-fallback` with
a notice on its first record. A configuration value that names an unknown
platform always fails validation. *Why:* silently driving an unknown name as
`generic` recorded rejected commands as succeeded; failing over the whole set
shows every typo at once; a configuration typo is the operator's own and is
never softened.

**`--platform` overrides; `--select-platform` selects.** `--platform NAME` is
the platform the invocation's devices run as, in all three modes and for every
device of `run`'s set, direct targets included; `--select-platform GLOB` is the
inventory selector, a target input of all three modes, matching set platforms
only, and its value must reach a known platform. The selector matches first on
what the inventory gave; the override acts afterwards on the assembled set.
*Why:* an operator who knew `command --platform` read `run --platform` as an
override and got a selector that silently selected nothing beside a direct
target. One word means one thing in every mode. *Not taken:* `--as-platform`
beside the old selector; applying the override before the selector matched.

**Notices explain a platform the row did not name.** `platform_not_set` and
`platform_unknown_fallback` are printed once per distinct value per source at
planning and carried in the plan target to the device's first record, whatever
that record's status; a dry run shows them as findings. *Why:* the operator
must see, before and after the fact, why a device ran as a platform its row
did not name, and a connection failure must not lose that explanation.

**An unknown name never reaches a session.** The executor, `login`, and the
exercise look a platform up with a function that says whether the name is known
and refuse an unknown one before any connection. *Why:* the lookup answers an
unknown name with `generic`'s definition under that name, so without the refusal
a daemon whose configuration lacks the client's alias table would run the alias
as `generic` under the alias's name.

**An inventory mapping wins over the field's own header.** A field reads the
first header of its `mappings.<field>` that the file has, then its own name,
then its shipped aliases. *Why:* the operator named the column, and a file from
another system often holds both (`name` and `fqdn`): the mapping was ignored
without a word, and the devices ran under the other column's names. *Not taken:*
a warning that both are there; refusing a file with no mapped header, since one
source can match files of several shapes. The credential CSV reads the field's
own header first, as its guide says
([`docs/CREDENTIAL-CSV.md`, section 3](CREDENTIAL-CSV.md#3-the-file)).

**A mapping fits its mode.** Under `mode = "numeric"` the file has no header
row, and each mapping, an attribute's too, is a column number from 1; under
`header` it is a header name or a list of them. A mapping of the other kind is
`config_type_error` when the configuration loads, in an inventory source as in
a credential CSV. *Why:* such a mapping can find no column, and the devices ran
without the field and without a word. An inventory source also refuses every
other value of the wrong kind (`config_type_error`), and an unknown `mode`
(`config_enum_value_invalid`). *Why:* `mode = 5` was read as `header`, and
`required = "no"` as true.

**A hirdir bundle is an inventory source.** `type = "bundle"` reads the file
that [hirdir](https://github.com/robert-patrick-texas/hirdir) writes for other
tools, in the format `netops/exchange/1` of
[netops-contract](https://github.com/robert-patrick-texas/netops-contract).
`--inventory=FILE` tells one by its first character, `{`; a configured source
goes by its type alone. Its devices are those of that project's
`contract.py devices`: active, not removed from the bundle's audience, and with a
management address. A bundle is read as a table whose header is the text fields of its
devices, so the rules for mappings, defaults, and conflicts are the CSV's. The
secret-name rule holds only for a field that is read. A device's group is its
`admin_state` unless `mappings.groups` says otherwise. Messages name a bundle's
device by its ID or name, since it has no line. *Why:* a site had to turn the
bundle into CSV first, on each host and after each change; with the state as the
group, a device in maintenance is left out with no setting. *Not taken:*
hirdir's API (a token among the credentials, and no run while the API is down,
where a scheduled copy needs neither); a list of the fields a mapping may name
(it would go stale at each new field of the format); the whole schema checked
(karvi reads a few fields, and the format asks a reader to pass over what it
does not know); the file's age checked (the site's schedule decides what is
old).

**An inventory file holds no secret column.** A header that is or ends with
`password`, `passwd`, `secret`, `token`, `private_key`, or `passphrase` is
refused, naming the column number and the word and never the header text; an
attribute mapping of such a name is refused at `config validate`. *Why:* an
inventory has none of a credential file's protections and is the file most
likely to be mailed or committed; a headerless file read in header mode has a
device row as its "header", so quoting it could print a password. *Not taken:*
a warning; an override key; scanning cells.

**Two rows for one device are one only when they agree on every field.** Rows
naming one device, in one source or several, become one only when every field
the device keeps from a row agrees, the pins compared folded; a row naming its
transport and one leaving it to the mode's default differ. Any difference is
`inventory_conflict`, naming both lines. *Why:* the first row stood for both,
so the device's session cap, risk tier, and attributes hung on the file's
order.

**A full name names one device.** A device's full name is its row's name after
its name transform. Two devices with one full name, case ignored, and different
IDs are refused at load, `inventory_name_conflict` (inventory, exit 5), in one
source or across every source loaded together. The message names the full name,
then each device's ID, file, and CSV line. Rows of one ID, case ignored, merge or
conflict as above. A device whose ID is another device's name as written or
full name, case ignored, is refused the same way, the message naming the ID.
An ID may be its own device's name. *Why:* the target set, the trust store,
the records, and `crun`'s files key on the full name. With an `id` column, two
sites' `router1` loaded as two devices: `--all` planned one and dropped the
other without a word, and both would have shared one host key. An ID could
leave a device no word reached: with `router1` of ID `edge1`, a device named
`edge1`, and another source's `router1`, the names `router1` and `edge1` were
each refused, and each refusal listed `edge1`. *Not taken:* the target set
keyed by ID (the store, the records, and `crun`'s files would still key on the
name); refusing only a device left with no word (a three-way check, a longer
message, and a typed ID could still match two devices).

**The inventory `credkeyref` pin.** A device row may carry `credkeyref`, a
literal key compared case-folded; it is outside the inventory digest (which
covers identity and connection facts alone) and outside the plan, and the key a
pinned device took appears in the grant's match evidence. Rows for one device
whose pins differ conflict, as any field that differs does. *Why:* the policy
map selects a device's policy, and a second way to choose it would need its
own precedence rule; coalescing conflicting pins would let file order pick the
credential.

## 4. Credentials

**Secrets live in one type that refuses every sink.** `credentials.SecretString`
and `SecretBytes` are value types holding one pointer to the internal secret
value; `String`, `GoString`, `Format` on every verb, and `LogValue` print
`<redacted>`, and JSON, text, gob, and binary marshalling return
`secret_serialization_refused`. Bytes are read only inside a scoped callback
that wipes its copy; `Destroy` wipes the shared value so every copy reads as
unset. Refusal canaries prove every sink for every secret-bearing type. *Why:*
a by-value copy of a pointer-receiver type would print its bytes under `fmt`
and marshal as `{}`; `fmt.Formatter` is the only hook covering every verb; a
public hint method would be callable from any template or log line.

**Credential files obey one set of rules on the opened descriptor.** A file is
opened first, without following a symlink and without blocking, and the checks
run on the descriptor that will be read. Under `user` scope the owner is the
operator and the mode `0600`; under `shared` scope the mode is `0640`, the
owner root or an approved administrator, and the group the site's shared group.
The codes are generic (`credential_file_symlink_rejected`,
`credential_file_mode_unsafe`, `credential_file_shared_mode_invalid`, and
their kin) whatever the format. Scope is declared, never inferred; a `shared`
backend is always required. `config validate` never opens a credential file.
*Why:* inspecting a path and then opening it leaves a gap a file swap falls
between; a shared file read under a defaulted `user` scope would fail with
`chmod 600` as the remedy, the wrong advice for a file a group must read.
*Not taken:* a second code family per format; a default CSV path.

**The credential CSV: first match wins, a row is an AND of its filled cells.**
Six selector columns (`device_name`, `address_cidr`, `platform`, `site`,
`device_group`, `credkey`) match the device; a blank cell is an absent
dimension, a negated cell must not match, a row needs a positive cell, and OR
is more rows. Rows are read top to bottom and the first match wins, for CIDR
prefixes too. The matching row is chosen by its selectors and judged
afterwards: a row whose password is missing where required fails, and karvi
does not look further down. The whole file is read and every row validated at
first use and cached for the resolver's lifetime. *Why:* in a file an operator
reads top to bottom, "the first match wins" is the whole rule, and one
exception for one column is discovered during an outage; letting cell contents
decide the winner would let a blanked password silently hand the device to a
broader row's credential; a file checked only when a device reached a bad row
would pass on Monday and fail on Tuesday. *Not taken:* longest-prefix
selection; "the first complete matching row".

**Secret cells are verbatim; no message quotes a cell.** A secret cell is never
trimmed and goes into a secret value as the row is read, unless it names a
variable (`env:NAME`, below). No credential CSV message quotes any cell, a
selector included, but the name an `env:` cell gives; a duplicate key names two
lines and not the key. *Why:* a password may begin or end with a space; a
misplaced delimiter shifts every cell one column along, and then the "selector"
in a message is the password.

**A result cell names a variable explicitly, and an unset one stops the
device.** A `username`, `password`, or `enable_password` cell that begins with
`env:`, the cell trimmed and the prefix's case ignored, names a variable: its
name, a portable variable name, is checked when the file loads, and its value is
read when a device selects the row. An unset or empty variable is
`credential_env_missing` at planning, naming the file, the line, the column, and
the variable, and the device moves on to no later row, backend, or fallback.
Every other cell is a literal. *Why:* a cell read as a name where its variable
is set and as a literal where it is not sends the name as the password: failed
logins and, on some devices, lockouts, with nothing naming the cause; a
reference marked as one fails before any device is reached, and its name may be
said, the prefix marking it as a name. *Not taken:* a flag making a column's
cells names, beside the prefix (a file under two rules); an escape for a literal
that begins with `env:` (a variable carries it); a reference only when its rest
is a valid name (a typo sent as a password); an empty variable taken as set (a
blank enable secret reaching the device); every row's variables read at load (a
run on one site's devices needing every site's variables).

**Every credential reader reads the environment through the resolver's one
lookup.** The resolver's lookup is its input provider's, the client's, the
credential helper's values ahead of the process environment, and reaches every
backend on `credentials.ResolveRequest.LookupEnv`: the credential CSV's `env:`
cells, the `NET*` fallback, the env backend's templates, Redis's
`auth-username-env` and `auth-password-env`, Vault's `token-env`, and a Redis or
Vault record's `env:` fields. No backend calls `os.LookupEnv`, and a resolver
without a provider reads no variable. A variable a Redis or Vault backend's
configuration names, unset or empty, is `credential_env_missing` (exit 6), read
before any connection, naming the backend, the key, and the variable
(`credential backend v: token-env: VAULT_TOKEN not set`). *Why:* the credential
helper's values are held as secrets and never put into the process environment a
child such as `ssh` inherits, so a reader of the process environment could not
see them; one door gives them to each reader; one reading treats an empty
variable alike in both stores, where a reading per store can send Redis an empty
`AUTH` for a variable Vault refuses as missing. *Not taken:* the helper's values
put into the process environment; a lookup given to each backend as it is built
(the backends are built before the planner sets the provider).

**`%operator%` is the operator's name in a template, and `%s` is text.**
`%operator%` is a built-in macro, the operator's login name from the password
database, filled when the configuration loads in every value of every layer, as
a site's macro is. Seven keys keep it as written for their backend, which fills
it when it is asked with the name after its `operator` transform: the env
backend's three variable templates, Redis's `key-template`, Vault's
`path-template`, and the `username-template` of a formula and of a policy; the
key being filled decides, so a site's macro holding `%operator%` keeps it there
too. Each `%operator%` is replaced as text, a template without one is used as
written (`karvi:shared`, `SRV_USER`), and the defaults are
`karvi:credential:%operator%` and `karvi/%operator%`. `[macros] operator` is
`config_macro_name_reserved` (exit 2), and `%Operator%` an ordinary macro. A
store's answer is data and is never expanded. *Why:* each template was Go's
`printf` given the operator's name, so `username-template = "svc"` sent
`svc%!(EXTRA string=netops)` and a fixed Redis key or Vault path was never
found, and `%s` stood beside the configuration's `%name%` macros with no rule
for how the two meet. A configuration that still writes `%s` reads it as text:
a Redis key or Vault path finds no record, a formula sends it, and an env
template names no variable and is refused at load (below). *Not taken:* `%s`
kept (`printf` exposed, a fixed name broken); the name filled at load in every
key (a backend's transform no longer reaching its templates); a placeholder
outside the macro syntax, `{operator}`; `%user%` (the device's username
everywhere else); `%s` refused in the seven keys (a guard for an upgrade); a
store's answer expanded (a password holding `%operator%` changed).

**A store names a variable as `env:NAME`.** A Redis or Vault record's username,
password, or enable field whose value, trimmed, begins with `env:`, the prefix's
case ignored, names a variable, read through the one lookup by the credential
CSV's own functions (`envindirect.Reference`, `Read`); unset or empty, it is
`credential_env_missing`, naming the backend, the record, the field, and the
variable; a rest that is no variable name is the store's code for a malformed
record (`redis_malformed`, `vault_response_malformed`), naming the field and
never the value. Any other value is a literal. An env backend's variable's value
is the value, its template naming the variable. *Why:* a field that is a name or
a value as the environment happens to say sends a name whose variable is unset
as the password (exit 108) and replaces a real password that names a variable by
its value; without a reference a store cannot name `NETENABLE`. *Not taken:* a
per-field flag making the field a name; such a flag with an unset name failing
(every field of the column a name); no reference in a store; `env:` in the env
backend's values (a variable naming a variable, which its template does); a new
code for a bad reference.

**A credential backend takes its type's keys alone.** The registry holds one key
list per backend type, and any other key on a table of that type is
`config_credential_backend_key_unsupported`, naming the types that read it. A
named type the registry does not list is
`config_credential_backend_type_unsupported`. *Why:* a key its type ignores is a
setting the operator takes to be in force that is not (a Redis backend's
`mount`, a CSV's `token-env`); a type no build can read validates and never
answers. *Not taken:* a warning (the setting left in the file); a code per
family of keys.

**A store backend's keys are judged at load.** Each key of the env, Redis, and
Vault types has a kind, a string but Redis's `tls` and both stores' `tls-verify`
(booleans), Redis's `database` (an integer of 0 or more), and `connect-timeout`
(a duration above zero), checked when the configuration loads, `config validate`
included, under the general codes. Redis's and Vault's `address` is required and
well formed, `host:port` or an `http://` or `https://` URL with a host
(`config_credential_backend_address_invalid`). `token-env`, `auth-username-env`,
`auth-password-env`, and the env templates, `%operator%` stood in by a letter,
are portable variable names (`config_credential_backend_variable_invalid`,
quoting the value); an env template that the operator's transformed name makes
no name stops the device at planning under the same code, naming `replace-chars`
as the remedy. A key the backend's other keys leave unread is
`config_credential_backend_key_unsupported`: `auth-username-env` without
`auth-password-env`, half a client pair, Redis's TLS keys under `tls = false`,
Vault's with an `http://` address, `ca-file` under `tls-verify = false`. `""` is
none where a key's default is none (the env templates, `ca-file`, the client
pair, Redis's login variables, Vault's `namespace`), and refused, `must not be
empty`, where the default is a value; a written value, the default's included,
is judged as any other, so `tls-verify = true` beside plain text is refused. The
defaults are set once, where the resolver builds the backend, and `Resolve`
never writes its backend. *Why:* a value not judged at load validates and is
silently a default, a key not in force, or a name no shell can export
(`tls = "false"` would send a TLS hello to a plain server, and
`token-env = "VAULT TOKEN"` would be missing with `VAULT_TOKEN` exported); a
`Resolve` that writes its defaults into the backend every device shares is a
data race under the planning pool; layers merge a backend's table key by key,
so `""` is the one way a later layer says none over an earlier one's value.
*Not taken:* a warning (the setting left in the file); the race fixed alone
(the defaults still silent); a code per key; the operator's name checked at
load (a shared configuration refused for `j.smith`, whose runs never reach the
env backend); `""` refused on every key; a word `none`.

**An operator-keyed store is asked once per resolver.** The env, Redis, and
Vault backends declare `credentials.OperatorKeyed`: their request is the
operator's name after the backend's transform, the same for every device. Such a
backend is asked once per resolver, once per invocation or per job of a stream,
and its answer held for every device the policies send to it: a credential, each
device given its own copy so that sealing one grant leaves the held answer
whole; not found; or a failure, every device given it without asking again.
Devices resolving in parallel wait for the one read, as `credfile.Cache` holds a
file's rows; a formula takes its source's held answer; a read the context ended
is not held. *Why:* forty devices made forty logins and reads, and a store that
never answered held a job for a timeout per device, sixteen at a time: for 2,500
devices about five minutes at Redis's two seconds. *Not taken:* a cache across
invocations (secrets at rest or in a resident process); answers held across a
stream's jobs (a rotation waiting for `--restart`); failures not held; planning
stopped at the first failure.

**TLS to a store trusts what its backend names.** `tls-verify`, `true` by
default, on a Redis or Vault backend verifies the server's certificate chain and
its name, the chain leading to a CA in `ca-file` when one is named, the file
then the backend's whole trust, or else to the host's trust; `false` checks
neither, the connection still encrypted. TLS 1.2 is the least. A client pair is
presented with its file's further certificates as the chain, and neither file's
permissions are checked. Plain text and `tls-verify = false` are the site's
choices, said nowhere. One function serves both stores (`storetls.Config`).
*Why:* `ca-file` was added to the host's pool, so under a site CA's file a
server from any CA the host trusted was given the token; a self-signed store is
trusted by naming its own certificate; one certificate may serve a site's
machine authentication. *Not taken:* `ca-file` added to the host's trust; no way
to skip verification; a warning under `tls-verify = false` or plain text; a
permission check on the client key.

**Every transform table is built at load, with the run's builder.** `config
validate` builds every `[name-transform.NAME]` and `[credential-transform.NAME]`
table with the one builder every reader at the run uses (`transform.Names`,
`transform.Credentials`), whether or not anything names the table, and refuses a
credential backend's `transform` or an inventory source's `name-transform` that
names none. A device that names no transform takes `[name-transform.default]`.
*Why:* the run builds every table, so a typo in a table nothing names stops
every run, and a `config validate` that passed it would not say so; copies of
the builder drift apart (one refusing a list that is no array, another reading
it as none). *Not taken:* the run building only the tables named (a typo hidden
until the day the table is used); a key naming the default table (two ways to
name one default).

**A pin is a pin.** A device with `credkeyref` matches only rows whose key
equals it, walks its policy's sequence asking only backends that declare the
keyed capability, skips a formula whatever its source, and never falls to a
catch-all row, the environment fallback, or a prompt; the failure
`credkeyref_unresolved` quotes the key and lists the backends asked and
skipped. A key-only row serves pinned devices alone. *Why:* a mistyped
reference that fell through would take a general credential and produce failed
logins and lockouts with nothing naming the cause; a formula asked for a pinned
device would return the key's password under a username the row does not
hold. *Not taken:* a type switch in the resolver (a capability lets a new store
join by one method); a request field every backend must remember.

**Match evidence describes the criterion, not the device.** For the file
backends `matched_on` carries the category, pattern, file, and line, and no
value naming the device, so devices sharing one line share one sealed grant;
grants are merged when secrets, policy, backend, evidence, transport, and port
are all equal. An operator-keyed store's evidence is the operator and the
record read, Redis's key or Vault's path, as its `source`. `value_digest`, which
nothing set or read, is not part of `credentials.Match` or the package schema's
match, and the package counter did not move for it, since no package carried it.
*Why:* at 2,500 devices on one shared line, per-device evidence meant 2,500
sealed copies of one secret; two lines holding the same secret must not merge
into a grant that can name only one; Redis's `source` was the text
`redis-key-digest-not-implemented`, the one store whose records did not say
where a credential came from.

**The enable secret is optional unless the platform requires it.** No built-in
requires one; `[platform.NAME] requires-enable = true` requires it for that
platform, read from the platform the device actually runs as. When optional,
resolution uses a secret if one is resolved, never prompts for one, and never
fails for its absence; the session's one attempt then decides. A login
resolves none on any platform: it asks for none, refuses no credential
without one, reads no `NETENABLE`, and drops one a backend holds. On the exec
channel the field is a root command's `sudo` password alone (section 5): a
device with a `--sudo` command carries it, and `requires-enable` requires it of
that device, `credential_enable_missing` at planning and never a prompt; a
device without one carries none, as a login. *Why:* many
organisations deliver privilege 15 at login or configure enable without a
secret; a login's operator types `enable` at the device, so nothing of the
login would send the secret; on exec nothing but `sudo` sends it, and a
secret no command uses would only travel to the daemon.

**A prompt gets the username or the password by what it asks for, each at most
once per connection, on both transports, and a change of a secret ends the
connection outside a login.** Over `system`, OpenSSH's questions reach karvi's
askpass broker; over `native`, a device's keyboard-interactive prompts reach its
callback. Both answer by one rule, `askpass.Field`: three lists of RE2
patterns, matched case-insensitively, in this order, the first list with a
match deciding, except that in `karvi login` the operator answers a change
prompt, a prompt no list matches, and a second ask (below):

- `change`: `new`, `next`, `re-?enter(ed)?`, `re-?typed?`,
  `(re)?confirm(ed)?`, `verify`, `repeat(ed)?`, `again`, `once more`,
  `chang(e|ed|es|ing)`, `renew(ed)?`, `generat(e|es|ed|ing)`, `creat(e|ed)`,
  `\(y/n\)`, `\[y/n\]`, `yes/no`: the device asks to change a secret.
  Nothing is answered: the connection ends with
  `authentication_change_requested` (exit 108), naming the prompt;
- `username`: `[\w-]*user[\w-]*`, `log ?[io]n`, `name\s*:`;
- `password`: `passw\w*`, `passcode`, `passphrase`, `pass\s*:`, `pin`,
  `token(code)?`, `code`, `otp`;
- no list: an empty answer (native sends it; the broker refuses, and OpenSSH
  sends it).

Each pattern is a word of its own: where its match's own first or last
character is an ASCII letter, digit, or underscore, the character beside it is
none of those and no hyphen, so `pin` matches `PIN:`, `PIN?`, and `Enter your
PIN.` but not `pin-gw1`, and `\(y/n\)` matches `Accept PIN(y/n)?`. The broker
answers only a prompt that begins with OpenSSH's `user@host` (`user@host's
password: ` before its password method's prompt, `(user@host) ` before a
keyboard-interactive server's) and judges the words after it; every other
prompt is OpenSSH's own question (a key's passphrase, a FIDO or PKCS#11 PIN,
user presence, the host key, a password change), refused
(`askpass_prompt_unrecognized`). The username is answered at most once and the
password at most once per connection: a prompt asking for a field already
answered ends the connection at that prompt, the device getting nothing in its
round, with `authentication_failed: device refused password` (or `username`,
exit 108); the password method after keyboard-interactive sent the password is
such an ask. So `Username:` then `Password:` logs in; a refused `Password:`
sends the password once; `Password:` twice in one round sends nothing, since
OpenSSH reads every prompt of a round before it sends any answer and the native
transport judges a round whole, in order, before answering; and a change prompt
at any position, a later round's included, ends the connection. At a change
prompt or a second ask the broker's hook ends OpenSSH (SIGTERM) before the
refusal goes back, while OpenSSH waits on the helper; the native transport's
callback returns the error, and its `AuthCallback` ends the handshake. The
broker serves every request of the session until its login is over, for a
command session a shell's first prompt or an exec device's master ready and for
`karvi login` its end, and closes five minutes after its start at the latest;
each exchange is bounded to ten seconds on both sides, a login's helper aside
(below); neither bound is a setting. A request without the
broker's token, a wrong one or one it cannot decode (nothing within the ten
seconds included), ends the broker: it answers nothing more and its hook ends
OpenSSH, and the session fails with
`askpass_auth_failed` (`a request to the askpass broker bears the wrong token`)
or `askpass_request_invalid` (`the askpass broker cannot decode a request`),
exit 108. OpenSSH's own questions, a prompt no list matches, and a field the
session did not resolve (`askpass_username_unset`, `askpass_password_unset`)
are refused and the broker serves on, OpenSSH sending an empty answer. Outside
a login, with a `ProxyJump` the hop's child
`ssh -W` reaches the same broker and, authenticating first, takes the fields it
asks for, so the device's own ask of one of them ends the connection as a second
ask (not executed: the fake cannot be a jump host); the hook ends the device's
OpenSSH, not the hop's own process, which still answers a change prompt or a
second ask at the jump host empty
([`ROADMAP.md`](../ROADMAP.md), "Jump hosts over the system transport"). The
enable secret goes to the device in-band, the command session sending it at the
escalate prompt, and a login resolves none (above). *Why:* the password goes
only where a prompt asks for it: a device asking for the username in
keyboard-interactive would otherwise have the password in a field it logs, and
a prompt to set a new PIN or password would set the stored one. Any prompt
naming `user` gets the username, so `Password for user jsmith:` gets it too
(the login fails; nothing leaks). A word of its own, since a device named in a
prompt (`Password for repeater1:`, `Username for pin-gw1:`) would otherwise end
the connection or draw the password. A change prompt is not answered empty:
OpenSSH would send the empty answer and go on to the password method, and
x/crypto to the next method after a callback's error, two failed attempts a
SecurID or RADIUS server counts. The yes/no questions are in `change`, since
SecurID's `Do you want to enter your own pin (y/n)` names a PIN, and `again`,
the confirm word (`Password again:`); an unrelated yes/no question is then
`authentication_change_requested`, not `authentication_failed`. OpenSSH's
`user@host` is cut and required, since it carries the device's name and the
username, and a device or user named with `enable` drew the enable secret where
the password was asked. A field is answered once: a second ask means the device
refused the answer, or wants a second factor karvi does not hold (a Duo-style
`Passcode or option (1-3):` matches `passcode`), and an empty answer or the
password again is one more failed attempt counted against the account's
lockout. SIGTERM, since a login's OpenSSH then restores the terminal (SIGKILL
left echo off), and during authentication it ends OpenSSH at once as SIGKILL
does. A request without the token ends the session, failing closed: only the
operator's account or root reaches the 0600 socket. A login's broker stays open
until the login ends, at most its five minutes, with no timer added to the
login: the device's prompts come in its first seconds; the cost is a stray
request in those minutes ending the login, and only the operator's account or
root can send one. *Not taken:* the password to every keyboard-interactive
prompt; the prompt's runs of letters as its words, the first rule (`Login for
pin-gw1:` drew the password, `pin` a word of its own); patterns bounded at
their start alone (`Password for repeater1:` was a change); `confirmation` in
`change` (`Enter confirmation code:` is a code); `.` as a joiner too (`Enter
your PIN.` would match nothing); a change prompt answered empty; the yes/no
questions only where they name a secret; a second ask refused, the broker
serving on (OpenSSH then sends an empty answer); a code or message of its own
for a second ask (it is a refusal); SIGKILL; a request without the token
refused, the broker serving on; a login's broker closed by a timer at the
login's bound, at the first output byte, or by OpenSSH's `LocalCommand`.

**In a login the operator answers a change prompt, a prompt no list matches,
and a second ask.** In `karvi login` (the system transport; native has no
login) the broker asks the operator for them at the controlling terminal, with
the credential prompts' editor (`termline.Prompt`) and echo off, any number of
them in a round or across rounds, the prompt shown as OpenSSH gives it
(`(jsmith@router1) Enter new PIN: `); karvi sends its stored username and
password each at most once. The line typed goes to OpenSSH alone, never stored
or logged; OpenSSH waits on the helper meanwhile, so nothing else reads the
terminal. OpenSSH's own questions and a field the session did not resolve stay
refused. The operator's answer has no askpass bound: the helper, told by its
environment that it serves a login (`KARVI_ASKPASS_LOGIN=1`), as it is told the
socket, waits on the broker without the ten seconds, and the broker, idle while
the operator types, renews its own for the answer. Ctrl-D on an empty line
sends an empty answer, as plain `ssh` does; Ctrl-C or a signal ends the login
with `credential_prompt_interrupted` (exit 113), the broker's hook ending
OpenSSH as at a change prompt, and any other failure at the terminal with
`credential_prompt_unavailable` (exit 6), as at a credential prompt. The
device's own limit (IOS XE `ip ssh time-out`) is the bound in practice: a device
that gives up meanwhile ends the login once the operator answers. The broker
still closes at its five minutes: a request after them finds no broker, OpenSSH
sending an empty answer. Without a controlling terminal (`karvi login` requires
none) nothing is asked, and the login answers as `command` does: a change prompt is `authentication_change_requested`, a second ask
`authentication_failed: device refused password` (or `username`), and a prompt
no list matches gets an empty answer. `command`, `run`, `crun`, and `stream`
keep the ten seconds and the errors above. *Why:* an operator at the terminal
can answer anything a device asks, as at plain `ssh`: a new PIN often takes two
or three entries (the PIN, its confirmation, a passcode of the new PIN and the
next tokencode), and a refused stored password is asked at the terminal, where
Ctrl-C ends it. Outside a login the exchange is karvi's helper and karvi's
broker on one host, answered from memory at once, and a slow device is bounded
by `ssh.connect-timeout` and `execution.prompt-timeout` (system) and
`native-ssh.handshake-timeout` (native). The costs: OpenSSH killed alone during
the prompt ends the login at the next Enter, and copies of the typed line stay
in memory until reused, as a credential prompt's do. *Not taken:* the helper
reading the terminal itself (Ctrl-C would only blank the answer, the login going on); a
second ask refused in a login; a setting for the exchange's bound; the
operator's prompt bounded at the broker's five minutes (a second bound, and an
error for a case the device has ended).

**Prompting once per invocation, and a prompt left unanswered ends the
run.** The client's input provider caches by field: the first target
needing a username, password, or enable secret asks, naming the device or
the count, and every later target reuses the answer, or the failure; the
daemon has no provider and prompts for nothing. The prompt reads through
the line editor stream mode uses. Ctrl-C at it is
`credential_prompt_interrupted` (exit 113), the key given back to the
process as the interrupt it would have been outside raw mode, so the run
stops as at any other moment and a stream ends; an empty answer is the
field's missing code at once, before any later prompt; Ctrl-D on an empty
line stays `credential_prompt_unavailable`. A signal ends it too
(`credential_prompt_interrupted`), by a read deadline: osutil's terminal calls
go through `SyscallConn`, never `f.Fd()`, which would make the descriptor
blocking and the deadline void. *Why:* under the daemon there
is no terminal; under the client, per-target prompting would ask once per
target; a prompt is asked only for a field the device needs, so no job can
run past one left unanswered, and the operator who presses Ctrl-C there
expects the shell back, where the prompt had held the key until the input
ended. *Not taken:* asking again after an empty answer; a generic code for
the three ways a prompt ends (each is its own cause); Ctrl-D as an
interrupt (it is the input's end, as everywhere else).

**The credential helper runs once per invocation in the client, and its values
reach the credential readers alone.** Under `creds.helper-enabled`, `true` by
default, an invocation that resolves credentials (`login`, `command`, `run`,
`crun`, `ssh check`) runs `creds.helper` once, at its first credential step,
before any backend or fallback is asked, and holds its values for the
invocation; a stream runs it at its first job and holds its values until
`--restart`. `creds.helper` is `karvi-credh` by default, a bare name being the
file beside the running executable, never searched on `PATH`, and any other
value a place. The values may set any portable variable name and sit behind the
provider's lookup ahead of the process environment; they configure nothing,
enter no child's environment, and reach the daemon only inside the sealed
credentials, `--debug` naming the path and the names. A helper that cannot be
run is passed by under `creds.helper-unavailable = "skip"`, the default, after a
warning under `warn`, and refuses the invocation under `fail`
(`credential_helper_unavailable`); one that ran and failed always refuses it
(`credential_helper_failed`), at planning before any device; a failure is never
held, so a stream's next job runs it again. `ssh check` alone goes on after any
helper failure: each device's user is `unknown`. `--no-credh` sets
`creds.helper-enabled = false` for the invocation. *Why:* a site's script
fetches secrets from a password manager, a vault client, or a keyring into
karvi's memory alone, where `eval "$(script)"` gives them to every program the
shell starts; the daemon resolves nothing, so the helper runs where resolution
runs; a helper that unlocks a store must not ask at every `--go`. *Not taken:*
per device with the device's name (a credential backend, a type of its own);
lazily at the first lookup (a failure landing on whichever device asked first);
per job of a stream; at the stream's start; a failure held until `--restart`;
the daemon running it; the credential names alone; the process environment
winning; `PATH` searched; a `required` boolean; going on after a non-zero exit.

**The helper's output is read, never evaluated.** Line by line: a blank line
and a comment skipped; otherwise an optional `export` and one or more
assignments, a portable variable name, `=` with no blank beside it, and a value
unquoted from letters, digits, and `_ . , : / @ % + = -`, double-quoted with the
four escapes `\"`, `\\`, `\$`, and `` \` `` and a bare `$` or `` ` `` refused,
single-quoted as written, or empty; no control character. A word that is no
assignment, a name set twice, output past 64 KiB, or a line past 4 KiB is
refused, `credential_helper_output_invalid`, naming the line and the reason and
quoting nothing. A line karvi accepts means what dash and bash give it under
`eval`, so a site tests its helper with `eval "$(karvi-credh)"`, and a test
holds `examples/karvi-credh`'s quoting function to `sh -c 'eval …'`. *Why:* a
shell runs what the output names (`A=a echo INJECTED`), and a line taken
verbatim makes `export NETPASS="x"` a password with quotes. *Not taken:* a
shell; blanks around `=` trimmed; `$` expanded from karvi's environment; `~`
unquoted (the shells disagree); the last assignment winning; a bad line dropped
silently (a stale export read in its place); the line's text in the error.

**The helper file is checked as a credential file is, and the file checked is
the file run.** karvi opens `creds.helper` without following a symlink unless
`security.allow-credential-symlinks` is on, checks the descriptor (a regular
file, owned by the operator, root, or an approved administrator, writable by
neither its group nor others), and runs it through that descriptor, so a
script's `$0` is `/proc/self/fd/3` and a binary the operator may execute and
not read runs too; a failed check is a credential file code, whatever
`creds.helper-unavailable` says. *Why:* on a shared host a second account in
the operator's group edited a group-writable helper through its directory and
read the secret it captured; a helper holds no secret and runs as the operator,
so others changing it is its risk, where others reading is a credential file's.
*Not taken:* no checks, as git's helpers and `SSH_ASKPASS` have; the credential
file's exact mode; group write under a private group; every directory checked;
symlinks always followed.

**The helper is the operator's program, ended with its tree.** It runs with
karvi's environment unfiltered, no argument, standard input `/dev/null`, the
operator's working directory, and karvi's process group, so it asks on
`/dev/tty` and Ctrl-C reaches it with karvi (exit 113); its standard error is
discarded. Past `creds.helper-timeout` (`60s` by default, `1s` to `1h`), or with
the invocation cancelled, karvi lists the processes descended from it by their
parents in `/proc` while it runs, holds each by a pidfd opened while its start
time matched, and sends SIGTERM to all and SIGKILL two seconds on to each still
running; a process that left the tree, a double fork, is left. After an exit
its output is read to the end, at most two seconds more while a process it left
holds it open. *Why:* fetching a secret needs the session's agents and bus,
which the child filter drops; a trace under `set -x` printed the secret on
standard error; in a group of its own Ctrl-C reached the helper alone and Ctrl-Z
held the terminal; a fetch hung in a command substitution outlived SIGTERM to
the helper's shell, one stray per timed-out run of a timer; a pidfd keeps a
signal from a process that took a pid since. *Not taken:* the filtered
environment; an allow-list key of its own; standard input passed through;
standard error shown; no timeout; a process group of its own; karvi the child
subreaper; descendants ended after a helper exits by itself.

**The helper has its own protocol.** Not git's credential helper (a request per
host on standard input, one credential per call) nor `SSH_ASKPASS` (one prompt,
one answer): no request, any number of named values once per invocation, as
`export` lines a shell can test. A helper that asks the operator asks on
`/dev/tty`, as `pinentry` does, and says why it failed there; karvi says only
that it failed. `examples/karvi-credh` is a commented POSIX `sh` helper over
`pass show`, and the package installs none. *Why:* karvi's readers ask by name,
and one run serves them all. *Not taken:* a git mode; an askpass mode; no
example (each site's own quoting, where mistakes are made).

**A server's credential is a backend's or its platform's fallback, and a key is
a file.** Servers take policies and backends as routers do, a policy map rule
selecting by platform. A credential is a username with a password, a key, or
both: the operator's username and the operator's own keys (`ssh.identities`); a
username and a password; a username and a key file a backend row names (a
credential CSV column `keyfile`, the row's selectors assigning the key to one
server or many, first match winning); or a key and a password, offered as the
server asks, the key first and the password on partial success. A key is a
reference to its file, never its bytes: the plan, the credential package, and
the records carry its path and its SHA-256 fingerprint, the process that
connects (`ssh`, or the native transport, both the operator's) reads the file at
the connection, and a `keyfile` passes the credential file checks (the owner,
`0600`, no symlink). A key protected by a passphrase is skipped with a notice,
never prompted for and never offered to the askpass helper; passphrases are
later work. What follows the policy's backends is the platform's `fallback`, an
ordered list of `netvars` (`NETUSER`, `NETPASS`, `NETENABLE`), `keys` (the
operator's username and keys), and `prompt` (the terminal prompts): the network
built-ins and `generic` are `["netvars", "prompt"]`, `linux` and `linux_shell`
`["keys"]`, a platform that leaves the field unset `["netvars", "prompt"]`, and
an empty list no fallback; a site that lets the variables serve its servers
writes `[platform.linux] fallback = ["netvars", "keys"]`. For a server on the
exec channel the enable field is a `--sudo` command's password; a fallback that
answered, by whichever word, reads `NETSUDO` for it, then `NETENABLE` where the
list holds `netvars`. Whether keys are offered is the credential's alone: a
credential with a key offers it, one without offers none, and a server whose
credential has no password needs none. *Why:* the production fleet needs all
four forms, and a backend's rows already map a credential to devices; a key's
bytes copied into a package would be one more copy of the most valuable secret,
while the daemon runs as the operator and reads the file itself; the variables
an operator exports for routers must not reach servers unasked, and a platform
table already holds a class of devices' settings. *Not taken:* a key's bytes in
the credential package; two boolean fields in place of `fallback`; the map
matching base drivers (every existing alias would change policy); `ssh-agent`
ahead of the key files (it follows them as a `keys` source).

**The operator's keys are a list in order, checked at planning, and the record
names the method that authenticated.** `ssh.identities` names the files, offered
in its order: by default `~/.ssh/id_ed25519`, `~/.ssh/id_ecdsa`,
`~/.ssh/id_rsa`, `~` the home the password database names; a site may lock it. A
file that does not exist is passed over; one that exists is checked in the
client at planning: the operator's own regular file with no group or other
access (`0600` or `0400`), a symbolic link under the credential file rule, at
most 64 KiB, and neither a DSA key nor a key that needs a person (a passphrase,
a hardware-backed `sk-` key). Planning does not judge the key's type: every
other file goes to the device's transport, one that holds no key too. A key
that fails is skipped with the notice `operator_key_skipped`, naming the file
and the reason and never the contents, on the device's first record and in the
dry run.
A DSA key whose file names its type is skipped by a reason of its own, ahead of
a passphrase's. A key under a passphrase is skipped by the passphrase's in each
form (PEM, OpenSSH's format, PKCS#8), in any block of the file; a PKCS#8 file
under a passphrase names no key type. With no key left the device fails with
`credential_operator_keys_missing` (exit 6), listing the files examined. The
credential is the operator's login name and the keys' paths, its backend
`builtin-operator-keys`; the dry run shows each key's fingerprint as seen at
planning, or its path alone where the file shows none. At the connection the
connecting process (the daemon for `run`, the client for `command`) reads the
files as they are then, compared with nothing:
the system transport's managed configuration sets `PubkeyAuthentication yes`,
`IdentitiesOnly yes`, `IdentityAgent none`, and one `IdentityFile` per key, with
password and keyboard-interactive off when the credential has no password; the
native transport offers the keys as signers, the password methods only beside a
password. Each transport passes over a key it cannot read: `native` a file
x/crypto does not parse, OpenSSH one it cannot load. A device that takes no
key, and has no password to fall back on, fails with `authentication_failed`.
A login the device refuses reads alike on both transports, by one function
(`askpass.Refused`): `SSH authentication failed for USER at ADDRESS:PORT: `, then
`device refused password`, `device refused key`, or `no login method left to
offer` where karvi sent neither. The message names each of the credential's keys
passed over and why: `native` after these words, `system` in OpenSSH's own line
above them. OpenSSH's `Permission denied (…).`, the device's banner, and
x/crypto's words are in `--debug`; a `login` over `system` also shows OpenSSH's
line on the terminal. A jump host's refusal keeps OpenSSH's words. A device's
disconnect keeps the transport's, and is `authentication_failed` on both where
it says `Too many authentication failures` (`too many` from a server written with
x/crypto) or `Authentication failed`. On both,
`ssh.keyboard-interactive-authentication` and `ssh.password-authentication`
each, set false, leaves its method out. Both
transports try the methods in one order, `publickey`, `keyboard-interactive`
(a prompt answered by what it asks for, above), then `password`, since some
servers allow keyboard-interactive and refuse password
(`PreferredAuthentications` in the managed configuration). The record's
credential projection names the method that authenticated, `auth` (`publickey`,
`keyboard-interactive`, or `password`, absent where the session never
authenticated), and every `<kind>.command` audit event names it beside the
device username and the credential backend: the system transport runs its
command sessions at `LogLevel VERBOSE` and takes OpenSSH's `Authenticated to …
using "M".` line from the stderr it already reads, keeping it from the
diagnostics, and the native transport notes the last of its callbacks x/crypto
called before succeeding. `login` stays at `ERROR`, its stderr being the
operator's terminal, and names no method. Which key authenticated is not
recorded; OpenSSH's `DEBUG1` lines on the same stderr would name it, a later
goal ([`ROADMAP.md`](../ROADMAP.md), "The key that authenticated"). The
`Include` of the operator's `~/.ssh/config` (`ssh.include-user-config`) stays:
OpenSSH adds that file's `IdentityFile` lines after karvi's even under
`IdentitiesOnly`, so a key of the operator's own configuration may be offered
once karvi's are refused. *Why:* each key offered spends one
of the server's authentication attempts (`MaxAuthTries`, 6 by default) and the
first authorized key offered is the one that logs in, so the order is the
operator's choice, defaulting to the strongest and fastest first; a key whose
passphrase is missing would cost every device a refused prompt and an error
naming neither; whoever can replace the operator's key file holds the account
already, and a key rotated while a long job runs is the operator's normal work,
so a comparison with the plan would protect nothing and fail the remaining
devices, while the server's refusal names a key it does not accept; OpenSSH's
`-E` moves its errors off the stderr the transport classifies and the terminal
`login` shows, and `VERBOSE` names the method with no change to either; the
method is what the operator asked to know, the key a further change. *Not
taken:* OpenSSH's log written with `-E` into the scratch; the key that
authenticated in the first build; the method in the job's summary or its closing
audit event as counts; the method on the device's first audit event alone; a
glob over `id_*` (it takes `id_rsa.old`); bare file names under `~/.ssh`; the
order fixed in the code; leaving out the `Include` of the operator's
`~/.ssh/config` for a credential with keys; `ssh-agent` before the files; a
fingerprint comparison at the connection (`credential_key_changed`).

**Over `native` an RSA key signs with SHA-2, the strongest the server names.**
An RSA key of the credential signs with `rsa-sha2-512` where the server's list
(`server-sig-algs`) holds it, with `rsa-sha2-256` where the list holds that and
not the first, and with `ssh-rsa` (SHA-1) only for a device that names neither;
a key of any other type has one algorithm. Under `--debug` the transport names
the key that signs and its algorithm, `native SSH connection key signs path=…
algorithm=…`; a key the server refuses signs nothing and writes no line. The
system transport's choice is OpenSSH's: the same order without `ssh-rsa`, so an
RSA key logs in to a device that takes `ssh-rsa` alone over `native` and not
over `system`. *Why:* karvi hands x/crypto each key in a wrapper that notes the
method that authenticated, and through a wrapper that offers no choice of
algorithm x/crypto signs with the key's format alone, `ssh-rsa`, which OpenSSH's
server has refused by default since 8.8; the wrapper names the key's algorithms.
The order is OpenSSH's client's and `ssh-algorithms.host-key`'s, strongest
first, where x/crypto's own leads with `rsa-sha2-256`; `ssh-rsa` stays last for
the older device that sends no list, the device the host-key list keeps its
`ssh-rsa` for. *Not taken:* x/crypto's order; `ssh-rsa` left out (an older
device's RSA user key would log in over neither transport); a signer that takes
no algorithm offered as before (it would sign with SHA-1 unseen: it is passed
over with its `--debug` line, and x/crypto parses none); a key for the list (no
site has asked to shape it) ([`docs/EXAMPLES.md`, chapter
111](EXAMPLES.md#111-an-rsa-key-over-native-signs-with-sha-2-2026-11-12)).

**The fallback is walked in order; what a source cannot use it passes.**
`netvars` fills the fields still empty from `NETUSER`, `NETPASS`, and
`NETENABLE` and ends the walk only when they make a whole credential (a
username, a password, and an enable secret where the platform requires one); a
following `prompt` asks for the rest; a following `keys` replaces the partial
values with the operator's login name and keys. Over telnet, which takes no key,
`keys` is passed over. When no source ends the walk, the failure is that of the
last source that found something: the fields incomplete (the missing field's
code), no key usable (`credential_operator_keys_missing`), or telnet
(`credential_password_missing`); with nothing found, no username was supplied
(`credential_username_missing`). A backend's credential holds no key until the
credential CSV's `keyfile` column is built, so it needs a password whatever the
settings; both password methods off is a key-only site, where a password
credential is refused by the device. A skipped key is a warning line once at
planning, as a platform not set is, beside its notice in the dry run and on each
device's first record. The key files are parsed in an adapter of their own,
`internal/adapters/sshkey`, so x/crypto stays out of the credential code as it
stays out of `hostkey`. *Why:* the order is the operator's, so a later source is
reached only when an earlier one gives nothing whole, and the error names the
last thing tried; the variables an operator exports for routers are often a
username alone, which must not stop a server that has a key; a key is judged
once per invocation, so the operator sees it once at the terminal and again on
every record it touches; the import boundary keeps the SSH library behind
adapters. *Not taken:* a partial `netvars` credential failing at once under
`["netvars", "keys"]`; the keys offered over telnet; a check that a password
method remains on (it would refuse a key-only site); key parsing in the
credential package itself.

**A one-off login replaces every other source.** `creds.source` says where every
device's login comes from: `policy`, the default, `env`, or the path of a
credential CSV. `--credenv` (`--ce`) and `--credcsv=FILE` set it for one
invocation, wherever `--no-credh` works, and exclude each other
(`credential_options_conflict`). Under `env` and under a path the resolver
selects no policy and passes by the credential helper, the platform's
`fallback`, the operator's keys, and a `credkeyref` pin. `env` is `netvars`,
then `prompt`, on every platform. A path is that file alone, under karvi's own
column names and commas; a device with no row refuses the run before any device
is contacted (`credential_csv_unmatched`) and never reaches a variable or a
prompt.
No transform changes the name. The evidence shows the policy as `one-off`, with
no warning, and the dry run names a pin not used. The file may be its group's to
read and write, never others', it is the operator's, root's, or the shared
group's, and an `env:` cell anywhere in it is refused. The key is lockable; a
lock on `credential-policy`, `credential-policy-map`, `creds.backend-sequence`,
or a `credential-backend`, and a credential helper locked on, refuse it too.
*Why:* a new device, or one with a login of its own, took a `--set` of the
backend sequence, which still failed for a pinned device, for a server, and
where the helper answered first; a login that fell through to another source
would send the site's password to a device the operator named another for; a
transform made `oneoff` into `oneoff-adm`; a colleague who can edit the file
could name `env:VAULT_TOKEN` as a user name and read the runner's token in the
shared job folder; a site that fixed its credentials by a lock written before
these options must not lose it to them. *Not taken:* `--username` and
`--password` (a password on a command line shows in the process list and the
shell's history); a short form for `--credcsv` (`--cc` is one key from `--cf`,
which sends the file to the device as commands); a guard on wide runs
(`--halt-on-error-count 1` stops after the first failure); a site's `mappings`
and `delimiter` for the file (they are its backend's); the wider modes for the
configured backends; a lock on a platform's `fallback` refusing the options (the
site locks `creds.source`).

**The credential CSV has its own guide.**
[`docs/CREDENTIAL-CSV.md`](CREDENTIAL-CSV.md) is the text an operator works from
with the file open; the shared file rules stay in OPERATIONS with a table saying
where in the guide to look. *Why:* two texts stating the same rules would have
to be kept equal.

## 5. Transports and the device session

**One session engine over two byte streams.** `internal/devsession` implements
the whole device session once (first prompt, privilege, paging, session-init,
command execution, failure detection, output normalisation, close) over a
`Stream` of `Read`, `Write`, `Close`, and `Abort`. The system transport
supplies the stream from an `ssh -tt` process's pipes; the native transport
supplies it from karvi's own SSH connection. Each
command is written once and read until the prompt; the two transports' records
differ only in `transport`, timings, and identifiers, and a parity suite runs
every case as four combinations (`command` and `run` over both) and compares
the records path by path. *Why:* two engines drift, as the pre-record system
session (no escalation, no paging) against scrapligo's driver (extra returns, a
secret sent nine times) showed; with one engine each transport is only a
connection. *Not taken:* two engines held equal by a conformance suite.

**One connection and one shell per device.** Each device whose platform's
`channel` is `shell` gets one connection and one interactive shell for its
whole command list, on both transports and in `command` and `run` alike;
OpenSSH ControlMaster reuse is off. *Why:* Cisco IOS
XE rejects secondary session channels; the contract the operator agreed is one
connection, no probes, no extra sessions. *Not taken:* a process per command;
mandatory ControlMaster reuse.

**An exec device has one connection for its command list, a channel per
command.** A device whose `channel` is `exec` gets one connection for its
command list, as a shell device does; each command is one exec channel on it, in
order, without a pty and with standard input at its end, and the connection
closes when the device's commands end: no `ControlPersist`, no reuse across
jobs. On `native` the channel is a session on karvi's connection, and
x/crypto's exit error gives the status and the signal's name; a channel closed
without either is `command_exit_missing` only when the connection answers a
keepalive request within 5 seconds, and a lost connection keeps the session's
codes. A device that refuses the channel or the exec request on a live
connection is `ssh_session_channel_refused`, and its session ends. On `system`
the connection is an OpenSSH ControlMaster: one `ssh -M -N` per device session,
with the managed configuration, host-key policy, and algorithms of the shell,
karvi's own child (never backgrounded by `-f`) set to die with its parent; one
`ssh -S SOCKET -n` client per command at `LogLevel QUIET` with `ProxyCommand
false`, so that it reaches the device only through the master and its stderr
holds only the command's; `ssh -O exit` at the end (none for a job stopped or
cancelled), and the master killed on an abort. Its socket is in
`ssh.control-path-root` under a 16-hex-character name karvi picks (`/dev/shm/karvi/<user>/sockets/NAME` in shared mode,
`<basedir>/socket/ssh/NAME` in individual), a root too long for the 108-byte
limit with OpenSSH's 17-character binding suffix refused at planning
(`control_path_root_too_long`, a root of at most 73 bytes passing), naming the
root and its length; a socket left by a killed master is swept at the daemon's
start and at admission, only names karvi made and only when nothing answers
(`control_socket_abandoned_removed`). `~` in the root is the home from the
password database. The master runs at `LogLevel DEBUG1` and writes no `-E` file:
karvi reads its stderr line by line, takes the method from its `Authenticated to
… using "M".` line (the record's `credential.auth`, as the shell's), each
command's `rtype` line, and the refusal line below, passes OpenSSH's other lines
to the bounded diagnostics, and drops every other `debug1:` line. The client's
exit is the command's status; on 255, once the master has written the command's
`free: client-session` line, its lines decide: `exit-status` is the command's
own 255 and `exit-signal` a signal (`exit_signal` `unnamed`, since OpenSSH names
none); with neither, a master that still answers `-O check` is
`command_exit_missing`, unless it wrote `chan_read_failed for istate 3`, its
sign of a refused exec request (`ssh_session_channel_refused`, the session
ending, as on `native`), and a master gone is the session's failure, its
code from the diagnostics. The shell keeps `ControlMaster no`. *Why:* a fresh
`ssh` per command took ten times as long as a master and authenticated once per
command; a channel at a time never meets `MaxSessions`, and the ledger counts
connections as before; a connection kept across jobs would run a later job under
the earlier job's authentication, whatever credential the later job resolved;
OpenSSH's client reports a remote signal as it reports its own failure, while
the master's lines tell them apart, and the commands on one master run one at a
time; OpenSSH's `%C` name spends 40 of the 108 bytes; a client that finds no
master opens a connection of its own and authenticates (executed, with a socket
a killed master left); `-E` takes OpenSSH's lines off a stderr where its `closed
by remote host` line still goes, and the `rtype` lines exist only at `DEBUG1`,
where the three 255s differ (at `VERBOSE` they are alike); a refused exec
request reaches neither the client's stderr nor the master's lines in its own
words (the `exec request failed` text is queued to the client and lost with the
channel), and without the one sign the case is `command_exit_missing`. *Not
taken:* a fresh `ssh` per command; masters kept across jobs; exec on
`native` alone (the operator's framing names the control path, and the
parity run needs both transports); the `%C` name; `-E` files for the master and
the clients; the master at `VERBOSE`; a refused exec request always
`command_exit_missing`.

**An exec command keeps the session's bounds, not its shell.** There is no first
prompt: the session is ready when the connection has authenticated
(`native`) or the master answers `-O check` (`system`), within
`ssh.connect-timeout` and `execution.prompt-timeout`, the bound a shell's login
has. No privilege step, paging command, or exit command is sent, an operator's
exec alias of a network driver included. A session-init profile runs, each
command on its own channel with the same records and `on-error` policy, a
precondition and nothing it sets carrying; no state carries between commands
(`cd`, variables, `umask`), and the remote shell is not interactive. Blind
sends, `\r` endings, `--blind-return`, and `--expect` are refused at planning
for an exec target, naming the target and the command's index
(`channel_exec_declaration_refused`, a usage error, the client's and the
daemon's plan check alike); `--literal` is accepted. `execution.command-timeout`
runs from the channel's opening to its exit status; at expiry `native`
asks for `KILL` and closes the channel, and `system`, whose client cannot send a
signal, kills the client and records the notice `remote_command_not_stopped`. A
command timeout falls under the device-error policy, the connection being
usable: the rest stop unless `--continue-device-on-error`.
`execution.device-timeout`, the keepalives, and a cancel are as for the shell
(`native` asking for `KILL` on the channel in flight), each closing the
connection (the next decision);
`execution.blind-wait` is not used. The output limit counts stdout and stderr
together, and each stream is spooled past the threshold on its own; at the limit
the command is stopped as at a timeout, the record is `output_limit_exceeded`
with the first limit bytes across the two streams, and the connection serves the
next command under the device-error policy. `--sudo` reaches the exec channel
alone: a target on a shell is refused at planning,
`channel_shell_sudo_refused`, by the client and by the daemon's plan check, and
the shell's form (`sudo -p` without `-S`, `sudo` reading the terminal with its
echo off) is not built ([`ROADMAP.md`](../ROADMAP.md), Later). *Why:*
a channel without a terminal has nothing to page, escalate, or log out of; a
declaration that answers a terminal cannot be honoured, and one dropped would
let the operator believe a confirmation was answered; on a shell a timeout
desynchronises the session, while a closed channel leaves the connection serving
the next command (executed on both transports), and closing a channel leaves the
server's command running unless a signal is asked for (`sleep 31` stayed, `sleep
32` went). *Not taken:* the declarations dropped for exec targets; a command
timeout ending the device under every setting; a pty so that closing it hangs up
the command; a remote watchdog (`timeout N …`) wrapped around each command on
`system`.

**A device that stops answering does not hold an exec command.** The command's
timeout counts from before its channel's opening, and it and the context's end
(a cancel, a stop, `execution.device-timeout`) each end an opening the device
has not answered by closing the connection: a timeout there is
`command_timeout`, its message saying the command had not started and the
connection was closed, its record without exec fields, as a refused channel's.
A command given up is stopped first, as above. Then the command's timeout and
the output limit give the device 2 seconds to close the channel (fixed, as the
2 seconds `native` gives a shell to end), the connection serving the next
command when it does, and closed when it does not, the message saying so and
the device's later commands not attempted. The context's end gives the device
0.5 seconds (fixed): for an opening in flight to be answered, since a device
that answers has taken the command, or is about to, and the stop needs its
channel; and for the stopped command's channel to close, which shows the stop
was taken. The connection is closed then, or as soon as the channel closes.
Each wait covers the sending of the stop. The rule is the exec session's, one
for both transports: on `system` the killed client ends the reads at once, so
there only the close at the context's end is new, where the session was
ending. *Why:* on `native` a channel's opening, its close, and its
reads end at the device's answer or the connection's close, so a device with
its connection up and nothing answered (executed: the fake stopped by
`SIGSTOP`) held the command until the keepalives, 57 to 60 s at the defaults
and without end with them off: a forced stop lost the job's record, a cancel
and a `--timeout 5s` each ended 57 s on, and the device, answering again, ran
the cancelled job's next command. Closing the connection is the one release of
an opening x/crypto gives, and after the context's end no command follows on
it. *Not taken:* a context handed to the transport's `Start` (both transports
changed, and the release still the connection's close); a key for the 2
seconds; the connection closed at the context's end with no wait (executed
against the fake with a cancel in the opening: 22 and 32 of 300 commands left
running with no `KILL`, none before); 2 seconds at the context's end (a
stopping daemon gives its jobs' records 2 seconds at the least).

**The platform definition is the authority for privilege and paging.** Every
built-in carries its privilege levels, prompt pattern, failure patterns, paging
commands, and exit commands as compiled data; the session validates the
definition before any connection. Privilege is one attempt per level along the
`previous` chain, `enable`, the secret at the escalate prompt, the privileged
prompt within `execution.enable-timeout`, and anything else is
`privilege_failed` with no command sent and never the secret in the message;
there is no de-escalation. Paging follows privilege; the session-init profile
follows paging; then the requested commands. *Why:* scrapligo's escalation loop
sent a wrong secret nine times; the contract fixes one attempt. *Not taken:*
loading patterns from scrapligo's assets at run time.

**A root command is a command source, and its password follows its own
prompt.** `--sudo TEXT` is one command run as root, a source in the order
written beside `--cmd`, `--cf`, and `--sleep`, repeatable, written as a
`--cmd` is (section 2's boundary), `--timeout` and `--maxbytes` after it its
own; a commands-file line, a stream line, and a `crun-commands` entry `--sudo
TEXT` are the same
statement, and one with no command is refused (`commands_file_sudo_invalid`,
naming the file and line, or the platform and entry). It reaches the exec
channel alone (above). The command runs as `sudo -S -p 'karvi-sudo-<16 hex>:' --
TEXT`, the prompt random per command and the input open; when the prompt
appears on stderr the session writes the password and a line end once and
closes the input. Without a password it runs as `sudo -n -- TEXT`, the input at
its end, and never waits. The prompt is recognised by its token in both forms
`sudo` writes (classic `sudo`'s, verbatim and without a line end; sudo-rs's,
Ubuntu 26.04's, `[sudo: PROMPT] Password: ` and a line end) and removed from
stderr whole, with one line end directly after it where `sudo` wrote one (every
sudo-rs prompt; a classic second prompt, at the input's end); a second prompt
is `privilege_failed`, the command not run. The password is chosen in the
client by the source that answered the credential: a backend's enable field as
it is, blank being none (no variable fills it, chapter 56's rule; a row names
one, `env:NETSUDO`); the fallback's `NETSUDO`, else `NETENABLE` where it holds
`netvars`, else none. `NETSUDO` is read only for a device with a `--sudo`
command, and nothing prompts for it. The record keeps the command as written
and adds `privilege: "sudo"`, as the audit's action does (audit schema 3);
execution plan 17 carries a `sudo` flag per command on each command list, the
plan's and the platforms' alike. The display shows a root command at `srv1#`,
a collection's marker is `! --sudo TEXT`, the rerun files write `--sudo TEXT`,
and the dry run names each device's source (`sudo: password from NETSUDO`,
`sudo: none, sudo -n`). *Why:* a statement of its own cannot attach to the
wrong command, and reads the same on the line, in a file, and in a stream
([`docs/EXAMPLES.md`, chapter
96](EXAMPLES.md#96-root-commands-on-the-exec-channel-2026-11-04)); without `sh
-c` the server's rules match the command and its log names it, where both
`sudo`s refused `sh -c 'id -u'` under a rule for `id`; a pipe or a `;` after the
first command runs as the login user, as `sudo TEXT` typed at a prompt does;
`-S -p` gives a prompt karvi chooses and prints it only when `sudo` asks, while
a password written before it reaches the command whenever `sudo` needs none, as
`printf SECRET | sudo -S cat` printed it; the source that answered the
credential is the one the site set for the device. The caution: where a
password is held and `sudo` asks none (`NOPASSWD`), the input stays open, so a
command that reads it waits to its command timeout. *Not taken:* `--sudo` as a
flag after its `--cmd` (two spellings, and attachment to the wrong command); a
run-wide `--sudo-all`; `--sudo` covering a `--cf`; `sh -c`; a password written
to the input blindly; recognising and rewriting a `sudo` the operator wrote
(`sudo`'s own prompt is set by each site and translated); a pty for `sudo`'s
prompt (the streams merge and the terminal returns); `SUDO_ASKPASS` (a program
on every server); `NETSUDO` filling a backend's blank; a separate sudo field in
the stores; a terminal prompt for the password; a record field or notice for
"no password"; a `sudo -n true` probe.

**A session-init profile is chosen by the client and carried in the plan.**
`[session-init.NAME]` profiles (commands, `on-error` of `fail-device` or
`continue`, an optional command timeout) are selected per target by the
`session-init-map` at the step that binds the target's credential; the plan
carries the selected profiles and each target's choice, the daemon validates and
never evaluates the map. Profile commands run through the same `Execute` as
requested commands and write `session_init` records in the same file with their
own index; under `continue` a profile failure does not fail the device and puts
a notice on the first requested record; under `fail-device`, or after a
session-ending failure, the requested commands are
`not_attempted_session_init_failure`. *Why:* the plan shows what was sent, each
target's profile resolved by its client; the administrator who writes
`continue` declared the profile optional. *Not taken:* the name alone in the
plan with the daemon looking the commands up.

**A session-ending failure ends the device's commands under every setting.** A
timeout, a lost stream, or output over the limit before the prompt makes the
session unusable, and the executor asks the session rather than inferring from
codes; the remaining commands are `not_attempted_prior_command_failure` even
under `--continue-device-on-error`. `generic` detects no command errors.
*Why:* a desynchronised shell cannot serve the next command.

**Timeouts, each wait its own.** Connect (`ssh.connect-timeout`,
`native-ssh.connect-timeout`), handshake (`native-ssh.handshake-timeout`),
first prompt (`execution.prompt-timeout`), enable (`execution.enable-timeout`),
per command (`execution.command-timeout`, a profile's override, a command's
`--timeout`), and the whole list (`execution.device-timeout`, default
unbounded), the earlier deadline naming the code on every transport.
Keepalives on karvi's connection send `keepalive@openssh.com` with want-reply
after `native-ssh.keepalive-interval` of silence, and
`native-ssh.keepalive-count-max` unanswered close the connection with
`session_keepalive_timeout`; the system transport reads OpenSSH's own timeout
into the same code. *Why:* a slow authentication must not be charged to the
prompt timeout on one transport only; a server must refuse an unknown global
request that asks for a reply, so the refusal is proof of life.

**An ended connection names why, and is not a silent device.** The native
transport keeps its connection's own end, x/crypto's client `Wait`, and a
command on a connection the device or the network ended fails
`command_session_lost: the connection ended:` and why: the socket's error in
the kernel's words (`connection reset by peer`), the device's disconnect
message as x/crypto quotes it (`ssh: disconnect, reason 11: "idle
timeout"`), or `closed by the device` for a close with no message; the
first 2048 bytes of it. One helper serves the exec channel and the shell's
read and write. A channel shows its end before the connection does, so the
first failure waits for the connection's end up to 500 ms, once per
connection; a shell the device ends with the connection up reads `the
device session ended` after that wait, and `Close` does not wait on it. The
keepalive stops at the connection's end, so `session_keepalive_timeout` is a
device silent with the connection up and nothing else. Which of a reset and
a close the message names is the socket's account: a close that met karvi's
bytes in flight reads as a reset, and a reset whose error a write took
before the read did reads as a close. In the device session, on every
transport, a command that cannot be written fails as one whose read failed:
the stream's code and message, with the registry's `retry_eligible`. The
system transport names an end in OpenSSH's words, unchanged. *Why:* since
x/crypto v0.59.0 a channel opened on an ended connection answers `EOF`
alone, and the shell never named why; a request that fails on an ended
connection is not a request unanswered, and the keepalive's message stated
what was not so. *Not taken:* reset and close folded into one text;
x/crypto's `read tcp A->B:` form and `EOF`; the disconnect's tail kept; no
wait; a hook in `vendor/` for the fake's disconnect
([`docs/EXAMPLES.md`, chapter
113](EXAMPLES.md#113-why-a-connection-ended-in-command_session_lost-2026-11-12)).

**Blind sends and expect-and-send.** A command with trailing `\r` escapes, or
`--blind` / `--blind-return N`, is written with its returns in one write and
awaited for `execution.blind-wait`; if no prompt returns the record succeeds
with the bytes read and the notice `prompt_not_observed_after_blind_send`, and
the session ends. `--expect PATTERN=RESPONSE` (at most twenty per command)
answers a non-standard prompt: after each chunk the unconsumed declarations are
tried in order on the last line since the mark, the first match is answered
with the response and one carriage return and consumed, under the command's
one deadline. A command carries blind returns or expectations, never both.
Responses are device text in clear in the plan and manifest; a password prompt
is never answered with `--expect`. *Why:* a `[confirm]` consumes a return
typed ahead in the same write; a device that reloads drops the connection, and
the operator who declared the send blind accepted that; a pattern tried on the
whole buffer would fire again on its own answer's echo. *Not taken:* `\r`
interpreted anywhere in the text; a heuristic refusing patterns that name a
password; draining stray prompts between commands.

**A command's own timeout and byte limit, declared.** `--timeout DURATION` and
`--maxbytes BYTES` are declarations on the command before them, at most one of
each per command, in the forms and ranges of `execution.command-timeout` (1s to
12h) and `output.max-command-bytes` (whole bytes, 1 KiB to 1 GiB), checked when
parsed; they belong to the requested commands (not a session-init profile's or a
`crun`'s platform lists) and, needing no terminal, are accepted on an exec
channel. `--timeout` replaces the command timeout for its command, on telnet
`telnet.read-timeout` as well; with `--expect` it is the one deadline across
every prompt and answer; on a blind command (`--blind`, `--blind-return`) it is
refused (`timeout_with_blind`), the blind wait being that command's own; above a
set `execution.device-timeout` it is refused at planning
(`timeout_over_device_timeout`), naming both values and the `--set` that raises
the ceiling. `--maxbytes` replaces the command limit for its command, a smaller
value allowed, reaching it as the configured limit does on each channel; above
`output.max-job-bytes` it is refused at planning (`maxbytes_over_job_limit`);
the free-space check's spool term is the job's width × the largest command limit
in the job. The plan carries `timeouts_ns` and `max_bytes`, each empty or one
entry per command with 0 the job's value, under `plan_digest` and in the
manifest; the daemon's plan check refuses only a length that does not match the
commands or a negative entry. A timeout's or a limit's message names its source
(`--timeout`, `execution.command-timeout`, `--maxbytes`,
`output.max-command-bytes`), and the `device command start` debug line carries
`timeout=` and `maxbytes=`. In stream mode they are declarations like
`--expect`, staying with a kept command. *Why:* one command needs a bound the
rest of the job must not have (a `copy` of an image for 45 minutes beside `show`
commands that should fail fast), and a site's device ceiling and job limit stay
ceilings the operator raises in the open. *Not taken:* size suffixes on
`--maxbytes` alone; one combined option; the names `--command-timeout` and
`--max-command-bytes`; `--timeout` as a blind command's wait; the device
deadline growing by a declared excess; refusing a list whose timeouts sum past
the device ceiling; a declared limit raising the job limit; `--maxbytes` above 1
GiB before the record holds output of several GiB; a record field for the
bounds; one list of objects in the plan.

**`--sleep` waits before the next command.** `--sleep DURATION` (1s..12h) is a
command source in the order written, beside `--cmd` and `--cf`, and a
commands-file line that is `--sleep DURATION` alone is the same statement
(`--literal` sends it as text). It is waited after the command before it
returns, before the next is sent; sleeps in a row add up; it is no command and
has no record. One with no command after it, a declaration after one, a file
line beginning `--sleep` that is not one, and a device's total above a set
`execution.device-timeout` are refused before any connection; the deadline and
a cancel end a sleep, and the command after it is then recorded as either
records an unsent command. The plan carries `sleeps_ns`, one entry per command
or empty, 0 none, as `timeouts_ns` is (execution plan 16). *Why:* a change
waits for its own effect before reading it (a peer cleared, a link brought up),
and IOS XE has no sleep of its own; a wait inside one session keeps one login,
one record, and in a run each device's own timing. The file line is the
option's own text, so that a line not taken as a sleep reaches IOS as `%
Invalid input`, never as a comment skipped while the next command runs early.
*Not taken:* a declaration on the `--cmd` before it (it could not follow a
`--cf` or stand in a file); `--cmd '\r' --blind-wait`, which sends a keystroke;
the device's own sleep (IOS has none); a comment-form file line (`!karvi
sleep`); the names pause, wait, and delay (a keypress, `--blind-wait`,
`--wave-delay`); a record per sleep. [`docs/EXAMPLES.md`, chapter
95](EXAMPLES.md#95-a-sleep-between-commands-2026-11-03).

**The native transport is karvi's own SSH connection.** An x/crypto dial with
karvi's host-key callback, a PTY and shell, the password read inside the
authentication callbacks at authentication time. No subprocess, no
`ssh-keyscan`, one TCP connection per open, and no SSH library beyond x/crypto.
`native` and `telnet` are selected by name; an `ssh.transports` slot maps a
name to an executable (`system`'s path, another slot's `exec:PATH`) and
nothing else. *Why:* a library's transport that checks a known-hosts file
strictly or not at all cannot enroll a first-seen key; a host-key pre-scan
makes every open more than one connection; and a wrapper that passes each read,
write, and close through to another library's connection moves with every
release of that library ([`docs/EXAMPLES.md`, chapter
82](EXAMPLES.md#82-the-native-transport-without-scrapligo-2026-10-27)). *Not
taken:* a new implementation ID such as `karvi-v1`; an `ssh.transports.native`
slot with one legal value; a ScrapliGo v2 behind `native`, which would be a
transport with its own selector.

**Platform admission is the native transport's table; every built-in is
admitted.** The native transport lists what it admits by the definition's
base driver, never a table's label; a platform not admitted is
`native_platform_not_qualified` before any connection. *Why:* the table shape
serves a later connector with its own admission list; with every built-in's
patterns compiled in and one session layer, nothing holds a built-in back.

**The fake device is the engineering fixture.** One SSH server,
`karvi-fake-device` (`internal/fakedevice`), with two personas sharing its host
keys, algorithms, keepalives, and recording. The IOS XE persona, the default,
models what the session layer sees (prompts, enable, paging, confirm and value
prompts, a slow command, a large one, silence, reload, configuration mode, a
syntax error). The Linux persona (`-persona linux`) answers exec channels from a
fixed table (the collection list; `fail N` on stderr with exit N; `both` on each
stream; `big` and `bigerr` for the two spools; `slow`, ended by a `KILL` request
and recorded as left running when its channel closes; `signal TERM`; `nostatus`;
`whoami` and `id -u`, the login user's, uid 1000; an unknown command `sh: 1:
NAME: not found`, exit 127) and a `sudo` before any of them: every root command
run as under `NOPASSWD`, or under `-sudo-asks` a password wanted (`-enable`,
else the login password), `sudo -n` refused and `sudo -S` prompting on stderr,
in classic `sudo`'s words or, under `-sudo-rs`, sudo-rs's, by the bytes both
write on Ubuntu 26.04 ([`docs/EXAMPLES.md`, chapter
96](EXAMPLES.md#96-root-commands-on-the-exec-channel-2026-11-04)); it sends a
command's status or signal before its end of output (OpenSSH's client closes a
channel as soon as its output ends, and x/crypto answers that close at once
and sends nothing after it, where `sshd` still sends the status), logs in by key (`-authorized-keys PATH`), by
password, and later by a key and then a password (`PartialSuccessError`), and
has a shell for `linux_shell` (`netops@fake:~$`, bash's decorations under an
option). Both record every line or exec request received, every pty request,
the channels per connection, and every signal request; a command is added when
a suite sends it, with a unit test. The renderer is tested on byte fixtures:
transcripts captured from a host, its names and addresses replaced by
documentation values, the editing keys with their expected text, wrapped lines,
and a resize from a timing log. The parity run compares the four combinations
over the exec persona path by path, one connection with a channel per command,
and a `linux_shell` row over the shell persona. A difference by design is
pinned, not excluded: `tools/paritycheck -pin` names a record, a path and
everything under it, and the value each transport must hold there, checked in
every stream and left out of the comparison across them; the exec cases pin
`exit_signal` (`TERM` on `native`, `unnamed` on `system`) with its
message, and `remote_command_not_stopped` on a command `system` gave up. The
suites never reach the host's `sshd`; a server's evidence is each build
section's run against a real OpenSSH and the qualification runbook's rows for a
production server. The real device matrix is the only proof of
interoperability. *Why:* a fake that imitates state invites tests that pass
against the imitation; a second server would copy the first; a build host may
have no `sshd`, and a suite must never change an operator's `authorized_keys`;
a transcript as captured carries the host's public addresses; an expected
difference pinned is checked, while one excluded is hidden. *Not taken:* a
second fake for Linux; the `iosxe` name for a fake that is also a server; the
suites against the host's `sshd`; captured transcripts committed as they are;
`exit_signal` excluded from the comparison; a fake that holds its close back
for the status, as `sshd` does (x/crypto answers a close itself).

**A login's normal end is qualified on the devices before karvi classifies it
differently.** A device that ends a session on `exit` without an exit status
makes OpenSSH exit 255, and `karvi login` reports it as
`ssh_process_failed`, exit 110, `ExitConnectionFailure` in its transcript's
metadata and audit; from the client such an end and a device dying mid-session
are the same, even in OpenSSH's own verbose log. The runbook's row D15 records,
on each laboratory device, plain `ssh`'s exit after `exit` and `karvi login`'s.
If the device sends a status, karvi is unchanged. Nine IOS and IOS XE devices
sent status 0 at the end of the device session's own logins, and the fake
sends it; `karvi login` itself has not run on one. If a device closes without one, an interactive login that authenticated
and ended with the device closing the session is a completed session, exit 0,
with the notice `login_closed_without_status`, "authenticated" read from
OpenSSH's log (`-E` at `VERBOSE`), and a device that dies mid-session ends 0
too. *Why:* either change made without the device is a guess: the classifier
loosened for a behaviour IOS XE may not have, or the fake changed to match a
device nobody observed. *Not taken:* every 255 a success (a refused or lost
connection is 255 as well).

## 6. Host keys and SSH algorithms

**Run until something breaks; judge no key or method ahead of the run.** A
transport uses any method that is not prohibited (below). A device that does
not match fails with an error that says why. Planning checks only the key file
([section 4](#4-credentials)). `karvi ssh methods` (this host) and `karvi ssh
check` (a device) give the diagnostics; only `ssh methods` asks OpenSSH about a
key (`ssh-keygen -y`). *Why:* a judgement ahead of the run copies each
transport's rules, and is wrong the day a transport reads a new key type or
method. *Not taken:* `ssh-keygen -y` on each key at planning; a list of allowed
methods as a gate.

**One host-key policy for every mode and transport.** `ssh.host-key-policy` is
`accept-new` (the default: enroll an unknown key, reject a changed one),
`secure` (require a pre-enrolled key), or `insecure` (accept and warn); each
transport translates the one enum into its own options. Failures are per
device, not per run. A site locks the key in the global configuration where
weakening is not allowed; the global file is the only place a lock may be
declared. *Why:* separate system and native settings drift apart; the three
approaches serve organisations with different risk tolerances behind a safe
default that cannot be weakened silently. *Not taken:* a second name for a
policy, such as `auto` or `default`.

**What a policy accepts unchecked is said on every path.** Under `accept-new`
a session that stores a key, unknown until then, is the notice
`host_key_enrolled` on the device's first record; under `insecure` a key
differing from the stored one is `host_key_mismatch_accepted` with both
fingerprints, a `system` comparison that could not complete is
`host_key_not_compared`, and the policy itself is said once per job at its
admission by the process whose policy governs the job (the daemon's for a
daemon's job), riding the receipt. The client draws each as a `!` line on
standard error, `--quiet` included, and the audit event's `details` name it.
*Why:* these are the moments karvi trusts a key nobody checked; the transports'
warnings went to the job's standard error, which the daemon discards, so
through the daemon a changed key was accepted in silence, and `system` said
nothing of a first contact; the record outlives the terminal. *Not taken:* the
job's standard error carried out of the daemon (lost to a later reader); the
store compared before and after a job's session (every overlapping job reports
one enrollment); the policy as a notice on every record (one line a thousand
times); an enrolled key's fingerprint (the store holds it).

**A revoked key is refused under every policy, and a marked line enrolls
nothing.** A presented key the trust store marks `@revoked` for the device is
`host_key_revoked` under `secure`, `accept-new`, and `insecure`, on both
transports (over `system`, OpenSSH's own refusal, and under `insecure` the
`ssh-keyscan` comparison beside the connection), and under
`ssh.halt-run-on-host-key-mismatch` it halts the run as a changed key does. A
`@cert-authority` line, or one with another marker, is passed by, so it enrolls
nothing; under `insecure` over `system`, a device whose comparison cannot
complete keeps `host_key_not_compared`. *Why:* a revoked line is the store's
word that the key is not the device's, and read as a plain line it matched over
`native`, while a certificate authority's key made the device's own a change;
the native transport has no certificates, and OpenSSH reads such lines itself.
*Not taken:* `host_key_changed` for a revoked key; a store holding a
`@cert-authority` line refused.

**A login learns of a first contact from the trust store.** A login runs
OpenSSH at `LogLevel ERROR`, where it writes neither a device's banner nor its
first-contact line. karvi reads the store before the session and, when it
holds nothing for the device, again at the session's first askpass request,
by which OpenSSH has finished key exchange and stored the key, else at the
session's end. *Why:* at `INFO` the banner reaches the diagnostics as well and
leads every failure line, and a Cisco IOS XE banner ends its lines in `\r\n`
as OpenSSH's own lines do, so nothing filters it out; the prompt is an exact
point, and no read waits on the store. *Not taken:* `INFO` with OpenSSH's
standard error sorted or the banner hidden (it stays in the diagnostics); `-E`
to a FIFO (it takes `SSH-TROUBLE.md`'s trace); a watch of the store bounded by
time.

**A karvi-owned trust store, created 0600, never repaired.** The store is
`<basedir>/known_hosts` under `auto`: `/opt/karvi/users/<user>/known_hosts`
where the site made `users`, `~/.local/share/karvi/known_hosts` otherwise (the
home from the passwd entry), or under an explicit `basedir`; an explicit
`ssh.known-hosts-file` is taken as given, `~` the home. Its directory must be
operator-owned and not writable by group or others; karvi creates the store
exclusively at first enrollment and never changes the mode of a store it did
not make: a wrong mode halts `accept-new` and `secure` with the remedy in the
message. *Why:* the store is the operator's private state and lives with the
rest of it, so in shared mode the site sees, backs up, and for `secure`
provisions every operator's store under `users`, and the home holds nothing of
karvi's but the configuration; a store one path repairs in silence and another
refuses makes the paths disagree; a chain of the store's own beside `basedir`'s
can pick another place by accident and split the operator's state. *Not
taken:* repairing with a warning; a shared trust store (the owner checks refuse
one); the home under `auto` whatever `basedir` is, which leaves the store alone
in the home on a shared host; a `<user>` placeholder in the key, which would
leave each site to write the rule `basedir` already applies.

**A writer waits 5 seconds for the trust store's lock.** A karvi that adds or
replaces a key takes an exclusive `flock` on the store. When another process
holds it for 5 seconds, the writer gives up with
`host_key_enrollment_lock_failed` and changes nothing. The writers of one
process queue among themselves, and that wait does not count: only the first in
the queue waits on the file, and when it gives up, so does every writer behind
it. A process whose writers take the lock one after another leaves it free for
20 ms after each 250 ms. *Why:* a stopped process that held the lock stopped
every later first contact for good, with no word why, and only SIGKILL ended
them; a run of 1,000 new devices on a slow disk is no fault. Without the free
20 ms, two processes of 500 new devices each, 20 ms a device, refused 484 of
one's: its tries, 10 ms apart, missed the moments between two holds.
*Not taken:* a wait with no limit; a configuration key; a blocking `flock` ended
by a timer, whose thread waits on and can take the lock after the refusal.

**`config show --explain` names the resolved path of every place.** Every key
whose value is a place karvi writes or reads has a `resolved: PATH` line, the
path the operator's next activity would use: `basedir`, the trust store, the
three trees, `tempdir`, `spooldir`, the control sockets, `scoreboards`, the
ledger's root, the daemon's socket directory, and, when set, `audit.file`, the
inventory sources' and the credential backends' files; an explicit value has it
too, an empty one none. Each chain is found by its own chooser, the one the
activity's maker calls, without creating anything: a candidate present is judged
by `access(2)`, its owner and mode where the place is private, and the free
inodes of its filesystem; one absent is the folder the activity would make where
its rule lets it, the scratch root's two folders or an explicit path for them
only in a parent that exists. A candidate present and passed by adds a `passed:`
line with the reason, in the activity's words where it warns, and so do a
scratch candidate too long for the askpass socket, present or not, and a scratch
root's folder absent that cannot be made, as the activity warns; a refusal is
`resolved: error: CODE: message`, and the view exits 0. The lines come from the
configuration the invocation loads, which its job runs under on every path; a
running daemon keeps only its own sockets, state, and log under the `basedir` it
started with, and swept its places at its start. The view takes several keys,
each checked before any is printed: a name that is no key is refused as `--set`
refuses it (`config_unknown_key`), and a key a table could hold that the
configuration does not set is `config_key_unset`, both exit 2. `--format`
encodes the full view alone, the values as TOML lines or a JSON object; beside
keys or `--explain`, whose view is text, it is refused,
`config_show_format_conflict`. The whole table is a recipe over it
([`docs/FILES.md`](FILES.md)). A controlled enrollment takes the store's path
from the line. *Why:* under `auto` a place depends on what the host holds, so a
view of the values alone makes the two modes look alike, and a literal default
names a place the activity may not use; a key the view cannot show, answered
with exit 0, lets a script take a misspelt key for one shown
([`docs/EXAMPLES.md`, chapter
83](EXAMPLES.md#83-config-show-refuses-a-key-it-cannot-show-2026-10-27)), and
text printed for `--format json` beside a key is output a JSON reader cannot
read ([`docs/EXAMPLES.md`, chapter
84](EXAMPLES.md#84-config-show-refuses---format-beside-keys-2026-10-27)). *Not
taken:* a new command word or option for paths; the rule repeated in shell in
each site's scripts; a probe file written by the view (it moves the shared
trees' times); `--explain` asking a running daemon; `sharedroot` and
`crun.after` (no one place, not a place); an unset key shown as `value: null`;
the keys before a refused one printed first; a JSON form of the keys' view, a
new contract for readers that take two lines with `sed`.

**The host-key identity is the canonical name and, off port 22, the port.** Both
transports enroll and look up `name` on port 22 and `[name]:PORT` elsewhere; the
address is not part of it. A typed name no inventory lists keeps that name, in
lower case, as its identity: the default name transform shapes only its DNS
query, so the same device listed under a transformed name has another store
line. The name keeps every character, so `rtr1]` never reads the key of `rtr1`,
and a name in the `[name]:PORT` form is not read as that port's identity. karvi
refuses a full name that a store line would misread: one that holds white space,
a comma, `*`, `?`, `!`, `[`, `]`, or `\`, or begins with `@`, `#`, or `|`
(`host_key_identity_invalid`, exit 5). One such name refuses the whole inventory
as it loads, the message naming the file and the row, as two devices of one full
name do. A direct target is refused before the plan. One function decides
(`hostkey.CheckName`), whatever the port and the policy. Under every policy,
`system` also refuses a name with a quote, at the first contact: OpenSSH would
read it in `HostKeyAlias` as another name. *Why:* different ports on one host may
be different SSH servers with different keys. The fault in a name shows as the
inventory loads, not at one device's first contact in the middle of a change.
The two transports had used different entry forms. A line `router1,* KEY` trusts
the key for every host. `[` and `]` would blur the `[name]:PORT` form. OpenSSH
reads `\\` in `HostKeyAlias` as `\`.

**Host-key algorithms strongest first, filtered to the stored types the
transport reads.** One preference list serves both transports (ML-DSA, ed25519,
the ECDSA curves, RSA with SHA-2, `ssh-rsa` last). A transport reads a stored
key type when it implements an algorithm that verifies it: `native` by
x/crypto's lists, `system` by `ssh -Q`. When the store holds a type the
transport reads, the offer keeps only those types, and any other key is
`host_key_changed`. An offer with no algorithm for those types fails before
connecting (`ssh_algorithms_unavailable`): no key was seen, so none changed.
When the store holds none, the device is new to that transport:
`accept-new` learns the key it presents, and the notice `host_key_enrolled`
names the stored type the transport cannot read; `secure` refuses it
(`host_key_not_enrolled`). A store with no type the transport reads and a
prohibited type is `host_key_type_prohibited` before any connection, and no key
is learned. `insecure` offers the whole list. No key a device adds is learned on
its own: `system` sets `UpdateHostKeys no`. *Why:* x/crypto's default order
preferred ECDSA and gave a false `host_key_changed` against a store holding the
device's ed25519 key; one store serves two transports that read different
types, and OpenSSH's own rule makes a key it cannot read new, not changed.
*Not taken:* one judgement of the stored keys for both transports (an ML-DSA
key `native` learned would make `system` fail with `host_key_changed`); a key a
device adds learned through OpenSSH's `hostkeys-00@openssh.com` proof.

**SSH algorithms are configured once for both transports.** `[ssh-algorithms]`
holds ordered `host-key`, `kex`, `ciphers`, and `macs` lists with defaults
strongest first (post-quantum first; AES by key size, GCM then CTR; a `weak`
name last, below);
a prohibited name is refused in every list. `[ssh-algorithms-profile.NAME]`
sets or appends lists, and `[[ssh-algorithms-map]]` rules select a profile by
name, CIDR, platform, site, or group; a legacy device is reached through a
profile the operator configured, which is itself the record of the exception.
Each transport offers a device's lists as an order (below). *Why:* the
operator's order, and the exception's record in configuration rather than a
per-device audit field.
*Not taken:* fixed classes of legacy hosts, each with its own algorithm block;
a `crypto_exception` field on every record.

**A list is an order, not a gate; a site keeps a method out by name.** A
transport offers the names of a device's list that it implements, in the list's
order, then its own other defaults in its own order, except the weak names
below. The defaults are x/crypto's for `native`; for `system`, OpenSSH's
compiled lists (`ssh -G -F none`). It never offers a prohibited name: karvi's
(`ssh-dss`, certificate, `sk-`, and `webauthn-` host keys; `3des-cbc`,
`blowfish-cbc`, `cast128-cbc`, `rijndael-cbc@lysator.liu.se`, the `arcfour`
ciphers, and `none`; MD5, truncated, and 64-bit MACs) or a name of
`ssh-algorithms.prohibit`, which a profile cannot lift. A list with nothing
left to offer fails before connecting (`ssh_algorithms_unavailable`). A
configured name is accepted when `native` or a configured OpenSSH implements it
(`ssh.transports.system` and each `exec:` slot, asked by `ssh -Q`); one none
implements is refused at load (`config_ssh_algorithm_unknown`), and a transport
skips a name it lacks. karvi's lists name three for older devices, marked
`weak`: `diffie-hellman-group14-sha1`, `ssh-rsa`, and `aes256-cbc`; a list that
leaves one out turns it off. `aes192-cbc` and `aes128-cbc` are offered only
where a list names them. *Why:* a method a newer transport brings works the
day it arrives, where a gate would make it wait for a karvi release; a site
refuses a method in one line. *Not taken:*
`ssh-algorithms.source`, a setting choosing karvi's lists or the transport's
own (the order serves both); the transports' lists copied into karvi.

**`karvi ssh check` reads a device up to the login, and writes the store only
when asked.** It finds each device as a run does and reads it in its own
process, `dispatch.parallel-workers` at a time, with no daemon, job, or record.
It asks this host's OpenSSH (`ssh -Q`, `ssh -G`) once for the check, whatever
it answers, as an exercise does.
It reads the device's offer, sending karvi's own first, since Cisco IOS 15.2
waits for it, each host key by one key exchange per type (as
`ssh-keyscan` does), and, through OpenSSH with no key, agent, or password, the
login methods and `server-sig-algs`; `--keys` (one device) asks the device about
each key and signs with none. Both ask as the user a run logs in as, found by a
run's own credential lookup with no enable secret. karvi asks nothing at the
terminal; the credential helper runs once, as in a run. The check drops the
password at once. A user not found is `unknown` and its code, orange: the probe
asks as the operator, `--keys` asks nothing, and the exit is unchanged. It shows
what each transport would choose, and each host key against the store. One
device exits as `command` does for the same failure; more exit 101 when any line
is red, as a run does. Without an option it writes nothing. `--enroll` adds each
presented key the store lacks, and refuses a changed one. `--replace` edits
every plain line that names the device (alone, beside aliases, or hashed) as
`sed s/old/new/` would. It removes each line of a
type the device no longer presents, or that is prohibited or `native` cannot
read, and adds a new one. A pattern line refuses the device
(`host_key_line_pattern`), and so does a line already changed for another device
of the command (`host_key_line_conflict`). Both read every device first, then
rewrite the store once under its lock. They keep `known_hosts.old` and every
`@revoked` line, never add a revoked or prohibited key or one `native` cannot
read, make a missing store under every policy, and write `ssh.enroll` or
`ssh.replace` to the audit log. OpenSSH appends to the store without that lock,
so an append just before the rename lands only in `known_hosts.old`. *Why:* a
device upgrade that changes its keys or methods shows before a run fails; one
step replaces a fleet's changed keys, under `secure` as under `accept-new`. *Not
taken:* a mode of `login` or of the dry run; `version --ssh`; a daemon job with
records; `--enroll` with a fingerprint; a prompt; a line that also names other
hosts refused (an alias names the same device).

**`--debug` names what the native handshake chose.** Once its handshake
completes, the native transport writes `native SSH connection negotiated`
with the key exchange, the host-key algorithm, the cipher, and the MAC (`kex=`,
`hostkey=`, `cipher=`, `mac=`), from x/crypto's own record of them; an AEAD
cipher's MAC is `<implicit>`, as OpenSSH's `-v` writes it, and a cipher or MAC
whose directions differ is `to-device/from-device`. A failed handshake names
none: the device's choice is the same at every connection, so a completed one
names what a failed one used. The system transport is unchanged; OpenSSH at
`-vvv` names its choice ([`docs/SSH-TROUBLE.md`](SSH-TROUBLE.md), section 1).
*Why:* the line before named only karvi's offer, and an intermittent failure
just after the key exchange turns on what was chosen. *Not taken:* the
device's offer read from the wire and x/crypto's choice repeated in karvi,
which would name a failed handshake's; OpenSSH's log level raised under
`--debug`, which changes the standard error karvi classifies; the line in the
command record ([`docs/EXAMPLES.md`, chapter 94](EXAMPLES.md#94-the-negotiated-ssh-algorithms-in---debug-2026-11-03)).

**Legacy cryptography is not an objective.** Support for legacy cryptography is
not an objective of this project, and we celebrate when outdated math is
retired. karvi leads each list with the strongest algorithm its transports
implement, post-quantum first (`mlkem768x25519-sha256` heads the key
exchanges), and an algorithm x/crypto or OpenSSH retires is retired here with
no path kept for it: a DSA key in `ssh.identities` is named and skipped. What
an older device still needs stays last in its list, or in a profile the
operator configured, while the transports carry it and no longer. *Why:* the
operator's word: onward to post-quantum cryptography (PQC) and the strongest
math available. *Not taken:* effort to keep a retired algorithm working
([`docs/EXAMPLES.md`, chapter
112](EXAMPLES.md#112-a-dsa-keys-own-reason-2026-11-12)).

**No FIPS 140-3 mode until Go's module performs AES-256-GCM for SSH.** karvi
leads with the strongest algorithms its transports implement, and has no mode
that holds it to FIPS 140-3: the set one implementation, submitted and passed
in testing for federal data protection, performs in its approved mode. For SSH
through Go 1.27's certified module that set holds AES-CTR and not AES-GCM:
x/crypto calls `crypto/cipher.NewGCM`, which the module refuses under
`GODEBUG=fips140=only`, and the module's SSH form of GCM is inside the standard
library alone. The mode waits on the ROADMAP until a `GOFIPS140=certified`
build negotiates `aes256-gcm@openssh.com` under `fips140=only`. *Why:* FIPS
140-3 names a validated implementation's set, not the strongest one, and karvi
does not lead with AES-CTR to have it. *Not taken:* AES-CTR as the mode's
cipher; the mode on an ordinary build under `GODEBUG=fips140=on`, whose module
is not the certified snapshot ([`docs/EXAMPLES.md`, chapter
101](EXAMPLES.md#101-a-fips-140-3-mode-waits-on-aes-256-gcm-for-ssh-2026-11-05)).

## 7. The plan, the daemon, and the credential channel

**The client plans; the daemon validates and executes.** The client owns
configuration, inventory, target assembly, address resolution under client
authority, and credential resolution; the daemon receives an immutable, fully
enumerated execution plan and a separately protected, job-scoped credential
package, and it never loads inventory, expands a selector, or reads a
credential backend. A transitive import test holds the daemon and executor
packages away from the loaders. *Why:* the daemon must be unable to do what
the client is responsible for, and a property of the import graph cannot drift.
*Not taken:* an orchestrating client inside the daemon package.

**The plan is a complete, hashed statement of intent.** The execution plan
carries the operator, the exact ordered targets (each a device projection with
its address plan, credential binding, and platform), the commands, what the
client decided for the job (dispatch, output, session-init), and the client's
resolved configuration as its `configuration` block, so the daemon reads no
configuration of its own to run it. It carries no job ID and no mode, so an
exercise and its live submission hash identically. Its
digest is over the canonical JSON, deterministic by field order; the plan and
IPC schemas are closed (`additionalProperties: false`), the report schema open.
*Why:* the daemon judges a plan it can only validate; an unknown field would be
content the daemon cannot judge that still affects the digest. *Not taken:*
reusing the inventory device type in the plan (address facts twice).

**Templates and decisions from a device's answer are a tool's outside karvi,
between jobs.** karvi sends the commands a plan enumerates and renders no
template. A configuration rendered from templates and data (Jinja2 over YAML,
TOML, or JSON) is text a tool outside karvi writes before planning; a command
chosen from a device's answer (a `show ip route vrf NAME` for each VRF a `show
vrf` printed) is chosen by such a tool from one job's records and sent by the
next job. The tool reads the records (`--format jsonl`, `commands.jsonl`,
`schema/command-record.schema.json`), the registered codes, and the dry run's
report for the exact targets, and leaves the selection of devices to karvi. A
macro file's plain substitution (`--mf`) is a question of its own
([`ROADMAP.md`](../ROADMAP.md#later)). *Why:* every job stays a complete
statement of intent: `--dry-run` shows each command, the digest covers it, and
the count of commands is known before the first is sent; the daemon never
interprets output; Jinja2's reference implementation is Python's, and the
parsing of a command's text changes with the platform and its release. The cost
is a second session per device and the seconds between the two jobs. *Not
taken:* a template engine in the client (gonja or pongo2: near Jinja2 but not
it, their filters and tests different and Ansible's absent); commands generated
in the session from a declared pattern over an earlier command's output (one
login, but the plan would state a rule and not the commands, and the daemon
would read output; `--expect` is the precedent and much narrower), open again
only if the second session proves the cost.

**A run's commands follow its command line, in the order written.** Each `--cmd`
adds its command, each `--cf FILE` its lines, and each `--cf DIR` the target's
own file, in the order the operator gave them, and every target is sent that
sequence; `--cf` may be given more than once, `--cf -` once. A declaration
(`--expect`, `--blind`, `--blind-return`, `--timeout`, `--maxbytes`) attaches to
the `--cmd` written right before it and goes with that command into every
target's list at its place; one written after a `--cf` is refused. The plan
names every `--cf` by its base name in the order given (`commands_files`, `-`
for standard input), and so does the scoreboard (`commands.files`), whose one
reader, the watch screen, joins them: `run: 3 statements from one.txt, two.txt`.
A command file's lines are statements, never karvi options; a trailing `\r` is
the one escape read in them. A real control character in a command, typed or in
a file, is sent as it is: Ctrl-C, ESC, a tab, an arrow key, Ctrl-A, Ctrl-E. A
carriage return or a line break in a command is Enter to the device, which then
runs two commands under the one record. The dry run shows each as text (`\x03`,
`\r`), and each other character that does not show as itself (`\u200b`). Device
text stays refused beside `--cmd` or `--cf`: its words may sit anywhere on the
line and have no place in an order. *Why:* a job is its arguments in the order
given, so an operator stacks actions on one line: a timestamp, each device's own
lines, a save (`--cmd "show clock" --cf DIR1 --cf DIR2 --cmd "write mem"`); a
name per file keeps the job told apart on the watch screen. *Not taken:* the
`--cmd` values first wherever `--cf` stands, and one `--cf`, the tree's rule
before, which no operator document stated; a declaration after a `--cf` on the
nearest `--cmd` however far back (defined, but not what the line shows); the
first file's name alone, or none, on the watch screen ([`docs/EXAMPLES.md`,
chapter 79](EXAMPLES.md#79-a-command-file-per-target-2026-10-25)); a refusal of
control characters (an operator needs them at some prompts, and a server's shell
takes a line break).

**A job may send each target its own command list: `--cf DIR`.** `--cf` names a
file or a folder. A folder sends each selected target the file `DIR/NAME`, NAME
its collection file's (`core-nyc-01`, lowercase; the whole name under
`output.crop-to-dot = false`), with no suffix and no skip list, read as a `--cf`
file is. A selected target without its file is refused at planning,
`commands_file_missing` naming each folder that lacks a file and up to ten
devices with the file each lacks, and so are two selected targets with one name,
`commands_file_name_collision` naming the file and the devices, whatever files
the job writes; a file that cannot serve takes the `--cf` file codes; a file no
selected target is named for is left unread, so a canary is the same command
with one target and the same folder. A collection into a `--cf` folder of the
same run, with or without a suffix, or onto a `--cf` file of it, links followed,
is refused at planning, `commands_file_in_collection` with the `--cf` path over
the collection's, on `crun` and on `run` or `command` with `--cd` or `--fs`; on
`crun`, commands on the line replace the platform's `crun-commands` as they
always have. The plan carries each target's
list and no digest of its own: `plan_digest`, which the daemon's commit, the
idempotency key, and the credential package read, covers the whole plan
(`target_commands`, each list with its commands' declarations). The lists travel
in the plan, bounded as any plan by `daemon.max-ipc-frame-bytes`, whose refusal
gives the request's size over the bound: the plan is about 900 bytes a target
before its list, so 2,500 targets of 40-line lists come to about 9 MB.
`--dry-run` shows each target's list. The job folder keeps what each device was
sent as `--cf` lines, each command's `\r` returns written back, the sleep
before it as `--sleep` lines, and a root command as `--sudo TEXT`:
`commands.txt` for one list, `commands.PLATFORM.txt` per platform, and
`commands/NAME` per target, so `--tf failed-devices.txt --cf commands` from the job folder reruns
the failures with their own lists; an `--expect`, a `--blind` without returns, a
`--timeout`, or a `--maxbytes` has no form in a file and is the plan's alone. A
copy is read without `--literal`, so a command whose own text ends in `\r`,
or is a `--sleep` or `--sudo` line's, which only `--literal` sends, reads back
as returns or the statement. The summary names
`commands.txt` only when it is written; the job's audit `start` lists the
statements only when every device is sent one list, its count the longest
list's, and each device's command events name what it was sent. In a stream, a
`--cf DIR` line stays from job to job as any `--cf` line does and is read at
each `--go`. *Why:* a rendered configuration and the checks before and after a
change differ per target; the plan already holds lists that differ by target, a
collection's platform lists, and one function names a device's file; a lookup by
exact name reads nothing else in the folder, so it needs no skip list; `--fs` is
the collection's suffix, which on a run turns a collection on, so as the
folder's it would write a device's output over its list; and a digest earns its
place by a reader that needs it, which the lists' never had; the codes are the
input's, not the output's, and two devices collide on a folder's file whether or
not anything is written. *Not taken:* a job per target (the one job's
accounting, scoreboard, dispatch, and admission lost); a separate option for the
folder (one more to learn, the same reader); a folder that must match the
selection (a canary would need a folder of its own); a suffix or `--tf`'s skip
list; `--cmd` refused beside a folder (the operator's stacked actions lost); a
digest over the lists; `output_file_name_collision` widened (its name and "would
both write" wrong for an input); a larger default frame (every request may hold
that much of the daemon's memory), each distinct list once (only lists devices
share, which `--cf FILE` sends once), or the lists in a transfer of their own (a
new channel for a limit not met); the collection refusal as an inventory one
(the selection is not at fault); the plan recording `--literal` for the copies
(two forms of copy, and the rerun would need to know which); every list in the
audit `start` (2,500 devices' lists come to megabytes in one event).

**Address authority is `client` or `daemon`, and one selection rule serves
both.** A literal address wins, then the inventory management address, then the
alternates; DNS runs only with no literal. Under client authority the client
resolves at planning; under daemon authority the client fills the query and
leaves the daemon's fields empty, and the daemon fills them at prepare and
signs them into the plan's preparation evidence. Any `daemon` target while
`name.allow-daemon-resolution` is false fails planning as a policy refusal
before any work. Planning failures abort before a job exists, listing the
failing targets. *Why:* a literal the client cannot reach is the bastion case a
remote daemon exists for; letting the daemon resolve is a site policy; a target
cannot be dropped without a terminal state. *Not taken:* continuing the run
with per-target failure records.

**Credentials bind after the authoritative address is known.** One credential
planner call binds every target that has a selected address and no grant, so
it serves the client-authority pass before prepare and the daemon-authority
pass after the evidence returns; an `address-cidr` rule sees the authoritative
address. *Why:* the rule may depend on the daemon's selection, and typing time
must not eat the preparation window.

**The credential package never has a wire form of its own.** Grants and the
package are secret-bearing values that refuse serialization; the package's
digest never covers secret bytes (under `local-peer` it is over the safe
projection, which is what manifests and audit carry). Lifetimes are constants:
a ten-minute acceptance window and a 24-hour grant validity. The `sealed`
protection is schema and interface only until a channel carries it, added as a
reviewed table entry, never a registration function. *Why:* a digest over the
plaintext package would be an offline-guessable password fingerprint; a key
would be revisited only after measuring provide-to-commit times. *Not taken:*
configuration keys for the bounds.

**Two sockets: the JSON envelope and the credential frame.** The
newline-delimited JSON envelope on `socket/d.sock` carries `prepare_job`,
`commit_job`, `follow_job`, `cancel_job`, and the lifecycle operations. A
second owner-only socket, `socket/c.sock`, carries one length-prefixed
binary frame per connection and one receipt back; its reader never parses an
envelope and the envelope reader never opens it, so exclusion of the secret
from request logging is a property of the code structure. The frame's bounds
are constants read before any allocation. *Why:* a JSON request followed by a
binary frame on one connection would put every logging hook one branch from
the secret bytes. *Not taken:* a mixed-mode connection.

**The channel token is a one-use capability.** Thirty-two random bytes, hex on
the wire, redacted under `fmt` and `slog`, marked used on the first frame read
whether or not the frame validates, expiring with the preparation; peer UID is
still checked on both sockets. *Why:* consuming before verification closes
replay; the token gates the frame but is not itself a secret worth refusing
serialization.

**The frame is refused early with its rule named; commit validates in full.**
The frame handler checks peer UID, decodes, finds the preparation, consumes the
token, unprotects, then runs every package rule that does not need the final
plan; a parity test asserts the same vectors are refused at both stages except
the two that need the plan. `commit_job` verifies the plan digest, the package
reference, and the whole package before running the job; the package lives in
daemon memory only from the frame to the job's end. A repeated commit under the
same key and digest replays the receipt; a different digest is a conflict.
*Why:* the daemon verifies rather than trusts; a package the commit would refuse
is refused at the frame.

**Two jobs of one operator against one device are isolated by structure.**
Target IDs are deterministic, so concurrent jobs share one; isolation comes
from the per-job package, and every cross-use (another job's package, token, or
preparation) is refused at its earliest step. A structural test fails on any
package-level variable holding a secret type in the daemon, executor, or
transport packages. *Why:* nothing may hold a secret outside a job's lifetime.

**The daemon's launch environment is an allow-list.** The client passes
`daemon serve` an explicit environment built by the one filter the system
transport applies to its `ssh` children (`HOME`, `USER`, `LOGNAME`, `PATH`,
`security.child-environment-allowlist`, plus every `KARVI__*` variable, `TZ`,
`TMPDIR`); a daemon that finds `NETUSER`, `NETPASS`, `NETENABLE`, or
`NETSUDO` in its own environment writes one notice per name and does not refuse. *Why:* one
filter cannot drift into two; the daemon has not read the built-in variables
since planning moved to the client. *Not taken:* a deny-list; re-executing
with a scrubbed environment; refusing to start.

**Exec devices need no new ledger, column, or lease; the daemon parents the
masters.** An exec device session is one connection: one lease against the
host's cap and one against the device's `session_cap`, as a shell session's, its
master and one client at a time being one session's processes; `linux`'s cap
stays 10. The daemon parents the system transport's masters for `run`, the
client for `command`, each started with a death signal (`SIGTERM`), as every
session process is (below); a master killed outright regardless leaves its
socket to the sweep at the daemon's start. The daemon checks the
plan's exec rules (the channel per target, no blind sends or `--expect` for exec
targets, no exec over telnet) as it checks the rest and evaluates no platform;
the execution plan's schema moves to 11 and the record's to 3, and a daemon
refuses a plan of another version as before. `watch` gains no column, a row's
bytes counting both streams. Every `<kind>.command` audit event names the
device username, the credential backend, and the method that authenticated the
session. `metrics.json` is unchanged. *Why:* a connection runs one channel at a
time, so `MaxSessions` is never reached and a lease per channel would count
nothing new; an `-N` master reads nothing and does not end with its parent:
killed outright, the parent left its master serving an authenticated session
through its socket (executed), while a master ended by `SIGTERM` removes its
socket; the security owners read the audit, which should name what the record
names. *Not taken:* a lease per channel; masters left to end with their parent;
a `watch` column for the channel.

**Every session process ends with karvi, and what a killed karvi leaves in the
scratch is swept.** Every OpenSSH or `script(1)` process karvi starts for a
device session, the shell channel's `ssh`, the exec masters, a login's `ssh`,
and a recorded login's `script(1)`, is started by `osutil.StartTied`: `SIGTERM`
as its parent-death signal, the start and the wait on one goroutine that holds
its OS thread until the wait, since the signal follows the thread that started
the child. A karvi, client or daemon, killed outright ends the device's session
as a closed connection does. The scratch's files and the askpass socket carry
their maker's pid (`karvi-ssh-<pid>-*.conf`, `karvi-script-<pid>-*.timing`,
`askpass-<pid>-<16 hex>.sock`), and `osutil.SweepScratch` removes, owned by the
operator, such an entry whose pid is not alive as a karvi executable, at every
admission, at the daemon's start, and at a login's start, logged as
`scratch_abandoned_removed`; anything else in the folder is left, and no
socket is connected to. A pid is alive as karvi when the file it runs
(`/proc/PID/exe`) is named `karvi…`, the spool sweep's rule too: a symbolic
link or an alias of another name, a site's `k`, runs karvi all the same.
*Why:* a shell session's `ssh` under a dead parent kept the remote shell, since
EOF on a pty does not end it: a router's vty until its exec-timeout, a server's
shell for good, and a killed login's `ssh` fought the shell for the terminal
(executed); in individual mode the scratch is on disk, so every kill's files
stayed. *Not taken:* a sweep of orphaned `ssh` processes (the session held
until karvi next runs); `ServerAlive` (the device answers it); a sweep by age (a
recorded login runs for hours); `karvi-prune` (no configuration, no judgement
of an owner alive); an askpass socket judged by connecting to it (a probe is a
request without the broker's token, which ends the live session it serves); a
broker that serves on past a connection that sends nothing (it fails closed at
a request without its token, and a probe would still race the helper); the
owner judged by its `argv[0]` (the name it was started by: a login started
through a site's link `k` had its timing log swept by its own child, executed).

**The scratch is bounded for the askpass socket.** A path socket holds 107
bytes, and the askpass socket's name, `askpass-<pid>-<16 hex>.sock`, is up to 37
with a seven-digit pid (Linux's `PID_MAX_LIMIT`, 4194304), so the scratch
directory may be at most 69 bytes (`osutil.MaxScratchDir`). `tempdir`'s `auto`
chain passes a longer candidate by, `config show --explain` naming it on a
`passed:` line, and an explicit `tempdir` longer is `tempdir_too_long`, naming
the directory and its length, where the scratch is resolved: at every job's
admission, under the configuration that governs the job, and at a login's start,
before any device, a native-only job included. *Why:* a scratch too long
admitted the job and failed every device over `system` with `bind: invalid
argument`, which names no length, and a 70-byte directory bound only while the
pids had six digits (executed); `auto` took `<basedir>/tmp` whatever its length.
*Not taken:* a check at planning, as the control-path root has (decided while a
daemon's job ran under the daemon's configuration; since a job runs under its
client's, admission is still the one check); the bound judged by the running
pid; a shorter name (the pid is the sweep's, and any name leaves a bound); an
abstract socket (no 0600 file, the token its only guard); a warning when `auto`
passes a candidate by (the next is as private).

**The `auto` chains take only the operator's own folder.** A present candidate
of `tempdir`'s or `spooldir`'s `auto` chain is taken only when the operator owns
it with no group or other access, judged when the place is resolved and again
once the folder is made; any other is passed by, `config show --explain` naming
why on a `passed:` line. An explicit `tempdir` or `spooldir` is the site's
choice, taken when it is a real folder the operator can write. *Why:* the
scratch holds the system transport's ssh configuration and a spool holds a
device's output, and `/tmp` is every user's, so another user who made
`/tmp/karvi-<uid>` first could replace either.

**The daemon's sockets are bounded in a directory of their own.**
`daemon.sockets` is the daemon's socket directory (`auto`: `<basedir>/socket`),
where the daemon binds `d.sock` and the credential channel's `c.sock` under
names of its own; a path socket holds 107 bytes, so the directory may be at
most 100 (`osutil.MaxDaemonSocketDir`), a `basedir` of at most 93 under `auto`.
A longer directory is `daemon_socket_too_long` where it is resolved, for every
caller (a run before the probe and the launch, every `daemon` word, `job`,
`follow`, `inspect`, and `config show --explain`), before the state tree is
made; under `auto` the message names `basedir`. *Why:* a socket too long let a
run wait out `daemon.start-timeout` and exit 112, `context deadline exceeded`,
the cause in `daemon.log` alone, the credential channel's longer name failing
first; and with the socket's file the operator's to name, an explicit file of
the credential socket's name, or two daemons' sockets in one directory, met on
the credential socket (executed). *Not taken:* a chain for `auto` (the socket
is the `basedir`'s daemon, and a shorter place would be shared by every long
`basedir`); `basedir` bounded at 93 (a long one with a short explicit directory
works); the file key with the credential socket's name refused (two daemons in
one directory still meet); the credential socket's name derived from the
daemon's (the bound then hangs on the operator's name); the sockets in
`<basedir>/tmp` beside the scratch (one directory with two rules for a length,
and a name that invites clearing under a running daemon); an abstract socket.

**The daemon leaves by itself when idle.** `daemon.shutdown-idle-timer`
(default `10m`; `0` never) ends a daemon with no active job and no live
preparation after the timer since its last request other than `ping` or
`status`; the client, finding the socket gone at its first request, launches
once more and repeats the request with the plan it already made. The packaged
unit starts the daemon with the timer off. *Why:* a team host gets one daemon
per operator and some sit for months, running the executable and the `daemon.*`
settings of that day; the cost is staleness, not memory; ten minutes, so that
after an upgrade or a downgrade a daemon of the old build is gone soon after
its last job, for a relaunch of some 80 ms; a unit's idle exit is a clean exit
`Restart=on-failure` would not restart. *Not taken:* default off; an hour (an
old build's daemon outstays the administrator's change); counting `status` as
activity (a dashboard would keep every daemon alive); a daemon that reloads
its configuration.

**The manifest is the record of intent.** It holds the commit header, the final
plan with its configuration block (every value the job ran under), the safe
package projection as typed fields, and the operator's selection inputs;
duplicates of plan content are gone, and a validator checks the plan's digest,
the header against the plan, and every record's device against a plan target.
*Why:* the plan and header are the record; duplicating them invites
disagreement.

**A build is its Go build ID's last part.** The process reads the Go build ID
from its own executable (`/proc/self/exe`, the ELF note `.note.go.buildid`),
the daemon at its start and the client when it reaches a daemon; the build is
the ID's last part, the content hash of the executable, its 20 characters shown
as they are. `karvi version` names it (`build:`), and with it the manifest's
`app.build`; the ping and status answer carries `build` and `commit`; `daemon
status` stacks each of the daemon's values over the client's,
`daemon_version:` over `client_version:`, then the commit, the IPC schema, and
the build, above `compatible:`, its JSON taking the same keys. A process that
cannot read its own build stops, `build_unreadable`: `daemon serve` refuses to
start and a client to submit through a daemon; an empty build is never
compared, and `karvi version` says `build: none`. *Why:* two programs of one
modified tree share a commit, and the build ID tells them apart in
microseconds, where a hash of the file takes 33 ms. *Not taken:* the commit
alone; Go's VCS stamp (the same, and it needs `.git`); the executable's SHA-256;
the whole build ID (83 characters, four hashes); the build in every record (the
manifest names it once a job).

**The client judges the daemon; the daemon checks nothing of the client's.**
Whether a daemon is acceptable is the client's judgment alone: the daemon takes
a job from a client of any version or build. The client reports neither its
version nor its build, and the job header's `client` holds the client's pid and
hostname alone. The daemon reports its own, and the prepare answer's `daemon`
block names its `build` and `commit`, so a client that finds the preparing
daemon unacceptable, one replaced between the probe and the request, abandons
the preparation before any credential is sent and runs its sequence once more; a
second such answer is refused, `daemon_incompatible`. *Why:* a later client may
accept a daemon of another build without the daemon changing, and the moment
between the probe and the submission is closed. *Not taken:* the daemon checking
the client's build; the moment left open.

## 8. Rehearsal, follow, cancel, and the daemon's lifecycle

**`--dry-run` shares the live run's first half and calls only the probe.** The
inspection drafts the plan exactly as a live run does, binds client-selected
targets, probes the daemon without launching it, and renders a report to
stdout alone: no job, no preparation, no artifact. Where a live run would
abort before submission, the dry run aborts the same way. *Why:* sharing the
first half means the rehearsal cannot drift from what a live run drafts.

**An exercise is a job that never builds the executor.** `--exercise` runs the
full submission (prepare, frame, commit) and the daemon runs every local,
read-only check the executor would (binding, transport, SSH algorithms, askpass,
host key name and enrollment, ICMP capability, output preflight, dispatch
arithmetic, capacity) and writes `exercise.json` in the job folder; no session,
probe, or command path exists in exercise mode, and the report has no command
status field, so it cannot claim success by construction. Status `exercise`,
exit 0 or the first error finding's exit. The algorithm check makes the offer
that the device's transport would make, by the run's own functions, and the
host-key check reads the stored keys as that transport would, against that
offer. For `system` the exercise may run `ssh -Q` and `ssh -G` on this host,
never reaching the device: once for the job and each OpenSSH, whatever it
answers, since one that hangs takes about 3 seconds each time. An OpenSSH that
fails or hangs is one warning for the job (`transport_system_query_failed`),
naming it and why. *Why:* the proof of "no device contact" is
structural; the exercise predicts the live refusal exactly.

**`commit_job` answers at acceptance; the job runs on its own goroutine.**
Acceptance is the moment the manifest is durable and the `start` audit event is
written; the job slot is released when the run returns, so `drain` and `stop`
still see the job. A failure after acceptance, such as an exercise's report that
cannot be written, ends the job as any other end does: the final scoreboard, the
whole summary, and the `end` audit event, with the status `error` and the
failure's own exit and error. What can be refused before acceptance is refused
there. *Why:* one client path and one daemon path for a followed run, a detached
run, and an exercise; a job without an end shows `unfinished` for good.

**The follow stream carries the records themselves.** `follow_job` answers one
request with a start, zero or more `record` frames each holding the record's
`commands.jsonl` line without its LF, and a terminal with the whole summary;
the cursor is the sequence alone. The client opens no file for the records (a
gathered display reads its groups' answers back from the job's `commands.jsonl`
at the end, [section 12](#12-display-and-help)), and `--format jsonl` output
equals the file byte for byte. A record whose frame would pass
`daemon.max-ipc-frame-bytes` (default 8 MiB) is sent without its output and
with the notice `follow_output_omitted` naming where the output is. Followers
are subscribed first and then caught up from the daemon's own reading of the
file; a follower's queue is bounded at 1,024 and a slow one is dropped to
resume from its cursor. *Why:* when the record is the frame, the file becomes
only the persisted copy and a job that writes no file can be followed;
subscribe-then-catch-up meets without a gap or a duplicate; a slow terminal
must never block the record writer. *Not taken:* chunking a record over
frames; backpressure on the executor (a paused terminal would hold device
sessions open).

**`--detach` returns at acceptance; `--follow=false` waits and renders nothing;
an interrupted client never cancels the job.** Ctrl-C during a follow ends the
client's follow alone with a line naming the job, the folder, and
`karvi job follow` (`karvi job follow --gather` where the display was gathering
and `display.run.gather` is not locked, [section 12](#12-display-and-help));
from the frame through the commit the client runs without cancellation so a
package is never left without a decision. A broken stdout while the job runs
ends the follow with `terminal_write_failed` (exit 111) and the job continues;
once the job has ended (its footer, or a gathered display's blocks, not
written), the line before the error is `job ID ended exit=N; artifacts DIR`,
and a `crun`'s `crun.after` runs, told exit 111. *Why:* cancellation proper is
`cancel_job`; a client's disappearance must not change the job; the job still
produces output the client would lose.

**`job follow` renders the whole job as the foreground run would have.** It
follows from the zero cursor; the daemon catches it up and feeds it live; the
display ends with the footer or the jsonl summary line, and the exit is the
job's own. A job no daemon of the caller's holds is followed from its
directory, located as the day folder holding a subdirectory named by the ID,
record by record until its summary names a final status; one whose summary is
not final and whose scoreboard is gone, or stale by `watch.stale-after` (one
naming the job's end included), is `job_orphaned`, the daemon judged before the
directory. `job follow` and `job cancel` use a daemon of any
version or build that speaks the client's IPC schema, and neither drains, since
neither submits; a daemon of another schema refuses a running job's follow and
cancel, `daemon_incompatible`, naming the karvi that speaks it, and a job that
has ended renders from its directory. *Why:* the operator who detached wants
the job; the files are the canonical record and the daemon serves the stream
from them; after an upgrade the jobs a draining daemon finishes are followed and
cancelled one at a time. *Not taken:* follow and cancel refused across builds
(the old daemon's jobs out of reach but by cancelling them all).

**A member follows another member's job from the shared tree.** The follow from
a folder takes a file another member owns when the output root is the shared
jobs tree and the file stands in its group, mode 0640 or stricter, a regular
file opened without following a link or waiting on a FIFO; outside that tree, or
in another group, it is refused `run_output_records_unreadable`, the file's
group stacked over the tree's. A job's scoreboard is the one sign that it runs:
with none (`watch.enabled = false`) the follow of a summary not final answers
`job_orphaned` at once. A summary naming no `commands_jsonl` is followed with
one warning that the job's records are not kept, then the job's end, live or
finished; under `job follow --gather` it is refused instead,
`gather_option_conflict`, before the warning ([section
12](#12-display-and-help)). *Why:* `job list` shows another member's running
jobs, and following one is the next thing an operator does; the summary at
acceptance says the job runs, and every member reads the tree's files through
the group. *Not taken:* a daemon serving followers of another UID (the daemon's
one boundary crossed); following on without a scoreboard (a dead job's follow
never ends); no warning where the records are not kept (the follower may not be
the one who chose it, and the daemon's follow warns); the file's absence alone
for that (a lost file and one never written alike).

**`job list` lists the output root's jobs from their summaries.** It reads the
day folders newest first and each one's job folders newest first by job ID, and
stops at `--last` (20 by default, 0 every job kept), every filter judging a job
before the count: `--failed` the finished jobs whose exit is not 0; `--target`
`run`'s rule over the summary's `devices`, a row per device left, a line of `!`
values alone refused as `run` refuses it; `--operator` the summary's owner, by
name or UID. In shared mode it reads the shared tree, every member's jobs and a
service account's; in individual mode the operator's own. OPERATOR is the
summary's owner, the file system's word. It makes nothing and needs no daemon or
credential. *Why:* it always answers, whatever the day or the timezone, at a
cost that does not grow with the retention; the searches an operator makes, at
the cost of the one file every site keeps; whether anyone ran a job at a device
is the team's question. *Not taken:* today's folder or the last 24 hours (empty
on a quiet day, and which day is today follows the effective timezone); every
job kept by default; `commands.jsonl` or the manifest searched for a device (the
cost grows with the output or the plan, and the manifest is a switch a site
turns off); dates, `--day` or `--since`; the operator's own jobs by default in
shared mode; OPERATOR from a field of the summary (a crafted file could name
another); `--failed` judged by a named device's outcome (one option with two
meanings).

**Cancellation is a job-scoped cause with shutdown's accounting.** `cancel_job`
cancels one job's context with a cause carrying the reason, requester, and
time; the daemon answers `cancelling` or `terminal` at once and never waits. A
command in flight is recorded `cancel`, a device any of whose units the
cancel interrupted counts `cancel` (neither `success` nor `fail`), the run ends
`cancel` at exit 113. An exercise is never `cancel`: the request is
accepted, changes nothing, and is recorded in the audit. The cancelled line is
printed only for a job whose final status is `cancel`. *Why:* a command
already sent must never be recorded as succeeded or errored; a cancelled
exercise would lose the report the operator asked for; a reader would
otherwise see "cancelled" over a job that ended `exercise` at exit 0.

**Shutdown is a cause, not a cancel, and forcing never skips accounting.** A
forced stop or grace expiry cancels every job's context with a shutdown cause;
in-flight and unstarted units are `incomplete_shutdown`, the run exits 106
with status `incomplete`, and the daemon waits for every job goroutine, bounded
by `daemon.forced-grace-seconds` with a two-second floor, before removing its
sockets and state. `daemon serve` handles SIGTERM and SIGINT itself: the first
drains and waits `daemon.shutdown-grace-seconds`, a second shortens the wait.
*Why:* before this the job goroutine was never awaited and units owed a
terminal record received none; a forced stop must be distinguishable from a
device failure and an operator cancel.

**A daemon holds a lock for its life.** `daemon serve` first takes an
exclusive `flock` on `d.lock` beside its socket, before its start's sweeps
and before it judges a socket file stale, and holds it until its sockets and
state file are removed; its exit releases it, a kill included. Held by a
daemon whose socket answers, a start is refused at once,
`daemon_already_running`; held by one whose socket does not answer, a daemon
still stopping, the start waits for it up to `daemon.start-timeout`, then is
refused, `daemon still stopping: pid N`, the pid the holder wrote into the
file; a signal ends the wait. With the lock taken, a socket file present is
stale and is removed; one that still answers, a running daemon whose lock
file was removed under it, is refused, `daemon_already_running`, not taken.
The file stays at exit. `daemon stop`
and `daemon restart` wait for the stopped pid's end or its socket's removal,
not the socket alone, since a daemon waiting for the lock binds the path at
once. *Why:* a stopping daemon keeps its
files until its jobs' records are written, and a start in that window
removed its socket as stale and bound its own, which the stopping daemon's
exit then removed with the new daemon's credential socket and state file,
leaving it running unreachable. *Not taken:* removing the lock file at exit
(it races its next taker); a pid file (a kill leaves it, and a reused pid
passes it); the dial alone (a stopping daemon's closed socket refuses as a
dead one's does).

**A start is decided by the daemon it launched.** The client that launches a
daemon (`daemon start`, `daemon restart`, a run) keeps the child and waits for
the first of three: a daemon answering a ping, the start (a socket that takes
a connection is not yet an answer: the daemon listens before it accepts);
the child's end, the failure, `daemon_start_failed`, its cause in
`daemon.log`, unless a daemon answers one more ping, another launcher's,
which is a start; and `daemon.start-timeout` plus 2 seconds, when the child is
killed and waited for, the failure saying so. A start succeeds only on an
answer and fails only once the child has ended, so a failed start leaves no
daemon. An interrupt leaves the child, which starts or fails by itself, and
the message says so; one after the kill only ends the wait, the failure
still the kill's. Under `daemon.launch = "systemd"` nothing is launched, and
`daemon serve` keeps its own bound. *Why:*
the client counted `daemon.start-timeout` from its spawn and the daemon from
after its start-up, so a lock freed between the two ends gave exit 112 and
then a running daemon (executed: 20 of 20 in a test, 4 and 8 of 10 in a lab),
and a released child could be neither waited for nor safely killed. *Not
taken:* the client's deadline handed to the daemon (it narrows the gap, with a
new `daemon serve` interface); a kill at the client's bound (the daemon's
refusal never reached, a slow healthy start killed); a readiness pipe (the
same rule with a daemon change).

**A stop waits as long as the daemon may.** The daemon's answer to a stop it
takes names its wait, `wait` in milliseconds: its accounting bound, its
start's `daemon.forced-grace-seconds` with the two-second floor. The daemon
sets one deadline as it answers, the wait from then, at which a follower's
wait for its job's terminal, the wait for the connections, and the wait for
the jobs' records all end. The client waits `daemon.start-timeout` plus the
wait for the stopped daemon to exit, its socket gone or its pid ended; an
answer naming none, a build's from before it, keeps `daemon.start-timeout`
plus the client's own forced-grace. The IPC schema stays: no schema names the
stop's answer, and the client reads it from any build. *Why:* the daemon
reads forced-grace at its start and alone applies the floor, so the client's
own value fell short, `daemon_stop_timeout` with the daemon still accounting.
*Not taken:* the client applying the floor itself (the daemon's value still
unknown to it); moving the IPC schema for an answer's field; a wait per
stage (a followed job's stop took twice the wait).

**A stopped or cancelled job's close does not wait.** A device session's
close waits for the device's logout: the system shell up to 2 s for
OpenSSH's end, then kills it and waits 0.5 s; the native shell up to 2 s for
the shell's end; the system exec master up to 2 s after `ssh -O exit` and
2 s after SIGTERM. Each wait also ends with the job's context, the one the
session was prepared under, which a stop or a cancel ends and a normal
finish does not: the shell's OpenSSH is killed and waited for 0.5 s at most,
the native connection shut at once, the master sent SIGTERM without `ssh -O
exit`, then SIGKILL 0.5 s on. The exit commands are still written. *Why:* a
forced stop landing as a session closed held its job past the daemon's
two-second floor (over system a ProxyCommand's child holding OpenSSH's
stderr kept its end from coming), and the job's record was lost. *Not
taken:* an abort the executor sends on a cancel during the close (a driver
interface down through the session engine to each stream, the streams' once
guards reworked so an abort cuts a close already running): the same result
in five packages.

**`daemon stop` and `daemon restart` refuse an active daemon without an
option.** Every stop names its mode, and the daemon alone counts its jobs,
under the lock that admits them. Without an option the mode is `if_idle`,
refused while any job runs (`daemon_active_jobs`), the refusal naming
`--grace`, `--after=DURATION`, and `--force`; a stop naming no mode is taken as
`if_idle`. `--grace` drains the daemon and waits for it to exit; `--after`
drains, waits up to the limit, and forces; `--force` cancels the jobs and
stops. Both drains reach any daemon, at its own schema. A wait begins with a
line naming the jobs (`daemon draining: 1 job running; waiting for it to
exit`), which `--quiet` leaves out; an interrupt ends the wait alone, the
daemon finishing its jobs and exiting. A stop or a signal after a drain takes
over from it, so the log names the stop that ended the daemon. *Why:* the
earlier `stop` stopped without checking, and a client's count is blind to the
jobs other clients submit before the stop arrives. *Not taken:* the client's
count; a stop naming no mode stopping at once (its jobs lost unrecorded); the
daemon holding `--after`'s limit (the wait and its limit are the client's).

**A daemon serves its own build; a client drains another's.** A daemon serves a
client only when its IPC schema and its build equal the client's; the version
and the commit, compiled into the program, differ only with the build. Every
submission (`run`, `crun`, `--exercise`, `--detach`, a stream's job, `daemon
start`) passes one sequence, `ensureDaemon`: nothing answering, the client
starts a daemon of its build; its own build, it uses it; another build, or any
daemon draining, it drains it at the daemon's own schema and reads its jobs
from the answer. With none the daemon exits, and the client waits up to
`daemon.start-timeout` for it to go, starts its own, and runs the job in the
same invocation, saying `daemon drained version=… build=…` before `daemon
started`. With jobs, or not gone within the wait, the submission is refused,
`daemon_draining` (exit 112), the daemon's build over the client's, and every
client alike until the daemon exits. A daemon of a newer schema, which the
client cannot drain, is refused `daemon_incompatible`, the schemas stacked. The
dry run drains nothing: an idle daemon of another build is the info finding
`daemon_other_build`, a busy one the error `daemon_draining`. `daemon status`
reads and never drains; `--no-daemon` never reaches the daemon. *Why:* an
upgrade needs nothing from the operator, and nothing is killed: the drain
finishes the jobs; two builds of one version are different programs, and a
daemon of one serving the other ran code the client did not plan with. *Not
taken:* the signal (it cancels the jobs past the old daemon's grace); a new
request beside the drain; the client waiting out the drain (a run held for the
old jobs' length); a second daemon beside the draining one (two daemons for one
operator, the old jobs out of reach of `job follow`); a notice alone; an older
client draining a newer daemon (a downgrade is the administrator's).

**A drained daemon exits after its last job.** From a drain the daemon admits
no job from any client, `prepare_job` and `commit_job` refused
`daemon_draining`, and finishes every job it holds with no time limit, killing
nothing; it exits when the last ends, at once with none, logging `stopping:
drained`, exit 0. Only accepted jobs hold it; a preparation not yet committed
does not, its commit refused. Until it exits it answers `ping` and `status`
(`draining`, its jobs), `follow_job`, and `cancel_job`, every follower
receiving its terminal before the exit. *Why:* a drained daemon refuses every
job, so one kept after its last job serves nothing. *Not taken:* a time limit
(the jobs finish); the draining daemon starting its successor (the client
starts one, or the unit).

**A unit's daemon is its administrator's.** Two shapes: an operator's own
daemon, launched by the operator's client, as on a jump box; and a service
account's daemon run by systemd, whose life is the unit's and the
administrator's. `daemon.launch` names who starts the account's daemon:
`"client"`, the default, or `"systemd"`, set by `karvi-sysutil daemon install`
in the service account's configuration, the daemon then the unit
`karvi-daemon@USER.service`'s, USER the client's own account. Under `"systemd"`
a client never drains or starts a daemon: a daemon of another build or a newer
schema refuses a submission and `daemon start`, `daemon_incompatible`, and none
refuses them `daemon_unreachable`, each naming `systemctl restart` or `start` of
the unit; `daemon stop` and `daemon restart` are refused `daemon_managed`. The
package ships the template `/usr/lib/systemd/system/karvi-daemon@.service`
(`User=%i`), and the bundle's `scripts/install.sh` places it under
`/usr/local/lib/systemd/system` with `karvi-sysutil` in `/usr/local/sbin`;
neither enables anything, and both reload systemd. Its `ExecStart` names
`karvi` bare, which systemd finds in `/usr/local/bin` before `/usr/bin`, and
`karvi-sysutil` runs the same, so one method serves both installs; neither
sets up a model, the site choosing operators' own daemons, with the shared
trees or without, or the service account's. The account is a system user with
no user manager or linger. The unit starts after the
network, signals the daemon alone at a stop (`KillMode=mixed`), and leaves the
bound to the daemon's grace (`TimeoutStopSec=infinity`), with
`Restart=on-failure` and the idle timer off. The daemon itself is unchanged: it
names no unit. *Why:* a drained daemon exits 0, which `Restart=on-failure` does
not restart, and the moment a service changes build is the administrator's; a
user unit is killed 5 s into every shutdown on Ubuntu (`user@.service`'s
drop-in) and orders nothing against the network; logind's `RemoveIPC` removes
an ordinary user's files under `/dev/shm` after the last logout, and a system
user's never; `control-group` cuts the system transport's OpenSSH sessions with
the daemon's SIGTERM. *Not taken:* socket activation and an exit status for
systemd to restart (a client's touch choosing the moment); `Restart=always` (a
stop undone); the user unit with linger or a drop-in for the account's user
manager; the daemon knowing its unit from `INVOCATION_ID` and its cgroup (the
client's setting says it); `daemon.launch` a boolean (`false` says what a
client does not do, not who does); the template edited at the bundle's install
(a unit other than the release's); the bundle's commands left by hand.

**The package's update is `karvi-sysutil self-update`, and it installs a signed
release alone.** Run as root, it reads the latest release from the redirect of
`releases/latest` to its tag, compares it with the installed package by `dpkg
--compare-versions`, and when it is newer fetches the package, `SHA256SUMS`,
and `SHA256SUMS.sig` with curl. `ssh-keygen -Y verify` checks the signature
against `/usr/share/karvi/release-signers`, the principal and the namespace both
`karvi-release`; the package must match its one line in `SHA256SUMS`; and
`apt-get` installs it. `--check` only reports and verifies nothing.
`--proxy URL` and `-k` are curl's, `-k` for GitHub's certificate and the
proxy's, for a site whose proxy inspects TLS. It is refused without curl,
beside a bundle install, without the package, and with no key in the signers
file, and it restarts no daemon: each running instance of the template is named
for the administrator's restart. *Why:* one command replaces section 10 of
`BUILD-HOWTO.md` by hand; a checksum from the release's own place finds a
damaged file and not a replaced one, and under `-k`, or with a stolen GitHub
login, another package could come with its own checksum, while the signing key
is not on GitHub; the namespace keeps a signature for another project from
passing; a bundle install runs before the package's, which an update would leave
behind it; a restart cancels what outlasts the grace, at a moment that is the
administrator's. *Not taken:* GPG or minisign (another tool and its keyring) and
GitHub's attestations (`gh` on every host), where `openssh-client` is a
dependency already; a setting that names another signers file; the old command
as an alias; the GitHub API (JSON, and a rate limit) for the redirect; a
signed apt repository on gh-pages (the hosting, a key in apt's keyring, the
pruning, and the restart still outside apt); curl as a dependency (the
refusal names it); a downgrade (an earlier package by hand); the instances
restarted after the install.

## 9. Dispatch and the ICMP gate

**Dispatch is `serial`, `parallel`, or `wave`, bounded by a shared cap.**
`serial` runs one device at a time (the default), `parallel` a fixed width,
`wave` a bounded cohort to completion before the next, widened or narrowed by
the CPU sampler under the `dispatch.wave-*` keys. `dispatch.server-max-inflight`
is the host's cap on device sessions in flight across every job, held as leases
in a capacity ledger; `0` means `min(256, max(32, 8 × CPU))`, and the range is
0 to 4096. Halt-on-error count and percent and the wave gates stop scheduling;
a halted or gated device is `not_started_halt` or `not_started_wave_gate`.
*Why:* a fleet run must never exceed what the host, the devices, and AAA carry,
and the cap is shared so several operators' daemons compose.

**The ICMP gate is an operator-selected admission check, two probes, carried
in the plan.** `network.ping-targets` (default off), `--ping`/`--noping` as
lock-aware writes to it, two probes with `network.ping-timeout` each; two
replies proceed, one proceeds with the notice `icmp_packet_loss`, none skips
the device as `icmp_unreachable` before any capacity lease, open, or askpass.
The flags are lock-aware writes to the keys, which reach the job in its
configuration. *Why:* a target that does not answer two pings should not consume
a session. *Not taken:* the daemon's own configuration governing the gate.

**Two pure-stdlib pingers, detected once per job.** A datagram ICMP socket
pinger and a system `ping` adapter, chosen per job by what the host allows;
neither method available is `icmp_capability_unavailable` before any directory
or record exists. Operators are advised to widen `net.ipv4.ping_group_range`.
*Why:* a hardened host may grant neither socket while the system `ping` carries
the capability; a setuid helper is forbidden; per-job detection lets a sysctl
change apply without a daemon restart. *Not taken:* the adapter alone; caching
detection for the daemon's lifetime.

**The gate's line is a template.** `display.ping.header` renders once per
gated device before its first record, `! <target> [<address>] ping(1) <rtt1>,
ping(2) <rtt2>, <result>` by default; an empty template prints no line, and the
gathered display and line mode print none, a skipped device shown by its
failure line ([section 12](#12-display-and-help)). The record carries a `ping`
object with both outcomes, and the summary a `ping` block. *Why:* the line
printed plain above a header carrying the `! ` prefix and the roles' colours;
as a template it reads as the header it precedes and a site can reorder it.
*Not taken:* a boolean beside a header key (TOML cannot hold both spellings).

## 10. Output: records, files, and the spool

**Every activity's artifacts live below `<output root>/YYMMDD/<id>/`.** The
job ID is the client's clock to the second in the effective timezone plus a
two-character sequence (`YYMMDD-HHMMSS-xx`), so the day folder is the ID's
prefix by construction; every activity's ID takes the same form, and a job's
`job_id` is its ID, a `cmd`'s as a `run`'s.

**Every activity claims its ID once, in one folder, before anything else.**
A `cmd`, a `run`, a `crun`, each run of a `stream`, a dry run, an exercise,
and a login create an empty file `<ID>.id` exclusively in the scoreboards
folder (`/dev/shm/karvi/scoreboards` in shared mode, else
`<basedir>/state/scoreboards`), whatever `watch.enabled` says: sequence `00`
first, the next when the name is taken. A job that writes files also creates
its job directory exclusively under the same ID, and a name taken in either
moves it to the next sequence. An activity never removes its claim; each claim
removes the operator's own claims of earlier days. The client releases an empty
job directory if the activity fails before the job is accepted. A job refused
after it wrote files removes them and its scoreboard first, so a refused run
leaves no folder and shows in no list. It clears the folder it holds open since
its claim, never the name again, where another member of a group's tree may have
put a link; that member's own entry in it stays, and the folder with it. The
daemon refuses an ID it already holds. A claim that cannot be created stops the
activity before anything runs
(`activity_id_generation_failed`); a shared folder that cannot be used falls
back to the private one with the scoreboards' one warning, and a site that
wants no fallback names the shared folder in `scoreboards` and locks the key.
*Why:* the ID is the one identifier an operator types and reads, and the audit
trail finds a job by it; a fan-out from a cron is the same-second case; one
folder for every activity makes the ID unique on the host in shared mode and
per operator otherwise, where the job directory alone left a `--nof` job, a
dry run, a login, and a job under `--of=PATH` each its own sequence, and a
claim released within its second would reopen the ID
([EXAMPLES, chapter 68](EXAMPLES.md#68-one-activity-id-for-every-activity-2026-10-18)).
*Not taken:* a random pair; microseconds; a separate short directory name
beside a long ID; one list file of IDs (a lock, a rewrite, and trimming, where
an exclusive create is atomic); a claim as an empty directory, or claims in a
folder of their own; a key to turn the claim off.

**Folders and files karvi creates, and never alters.** Folders it creates take
`output.directory-mode` (`0750` default) and keep an inherited setgid bit;
files are `0640`, created exclusively without following symlinks; an existing
folder is accepted when writable and never changed in mode or group. A day
folder under a setgid root takes the root's own bits so a second operator's
first job of the day is not refused. The umask can close that folder for the
moment between its `mkdir` and its `chmod`; another member's run that meets it
then looks again, 7 times at most with longer waits between. Below a tree's root
a day folder and a job folder are real folders: a link at either's name is refused
(`output_directory_not_writable`, `transcript_directory_not_writable`) and
nothing is made where it points. karvi holds the day folder open while it
makes the job folder, or a login's two files, so a link that comes in that
time is refused too. It holds the job folder open to the job's end, and every
file of the job goes through it, whatever its path leads to by then. When the
path no longer leads there, the job goes on, keeps its exit, and warns once at
its end with the old path and the new (`output_directory_moved`): the devices
did their work and the record is whole. A link at `output.root` or
`transcript.root`, or above either, is the site's and is followed. *Why:*
teams read output through group membership and setgid folders with no copying
and no karvi-managed ACLs; karvi sets permissions only on what it creates; a
shared tree's day folders are every member's to write, with no sticky bit,
and a link one member planted at a day's name would take every member's jobs
or logins of that day where the link points. *Not taken:* the day folder made on
a thread with a umask of its own (a container refuses it the call it needs).

**The record is the authority; every file derives from it.** `commands.jsonl`
holds one record per command, `errors.jsonl` the non-succeeded ones,
`output.TARGET.txt` one readable terminal session per device (header, prompt
and statement on one line, the answer, karvi's own lines as `!` comments), and
`tools/textfile` derives the text file from the records. Every command record
carries `promptbefore`, the prompt the device showed when the statement was
sent. A text block that cannot be written is a notice, not a failure, and the
device's file ends early. *Why:* the text is the copy and the copy gives way
first; the returned prompt is the wrong one whenever a statement changes the
mode. *Not taken:* device output inside `commands.txt` (it is the rerun's
input); building the text at the job's end.

**An exec command's record carries its exit and both streams.** Every record
carries `channel` (`shell` or `exec`); an exec record adds `exit_status` (null
when none came back), `exit_signal` (the signal's name, `unnamed` where the
transport gives none, or null), and `stderr` with `stderr_encoding` (`utf-8` or
`base64`, as `output_encoding`), `stderr_bytes`, and `stderr_sha256`, the stream
spooled past the threshold as `output` is and streamed into the record's line as
`output` is; on a shell record the new fields are null (record schema 3). On an
exec record a null `stderr` says the command did not run (its channel never
opened, or the device refused its exec request: a not-attempted record, a
connection that failed first, `ssh_session_channel_refused` on either
transport), an empty one that it ran and wrote nothing there; the text file and
the echo show `! not sent:` by it (a root command's `! not sent: --sudo TEXT`).
A root command's record adds `privilege:
"sudo"` and keeps its command as written, its stderr without `sudo`'s prompt
(section 5). Exec output is recorded as the program wrote
it, with no terminal between to render. Exit 0 is `success` whatever stderr
holds; a non-zero exit is `device_error` with `command_exit_nonzero`, a signal
`command_exit_signal`, and a channel closed without a status on a live
connection `command_exit_missing`, each in the `device` category, exit 107,
external and not retryable, so `errors.jsonl`, `failed-devices.txt`, the
summary, and the run's exit treat them as any device error; a lost connection
keeps its session codes. The platform's failure patterns apply to both streams
after the exit status, so status 0 with a match is `device_command_error`. The
device-error policy is unchanged: later commands are not attempted unless
`--continue-device-on-error`, and the connection stays usable. `promptbefore`
and `prompt` are empty, `prompt_source` is `none`, and `prompt_observed` is
false; `--echo` and `output.TARGET.txt` show the inferred prompt (`srv1$ uname
-s`), then stdout, then stderr, then a `!` line on failure, both streams on
karvi's stdout, their interleaving lost (`2>&1` in the command keeps it). *Why:*
the exit status is the command's own verdict, which no pattern over a server's
free text can give, and one status for "the device said no" keeps every consumer
as it is; patterns after the status keep an operator's exec alias of a network
driver honest when its device exits 0 on an error; an inferred prompt in the
record would be a prompt the device never sent. *Not taken:* stderr folded into
`output`; a pty under exec to keep the streams' order (the terminal back); a
non-zero exit as a success with a notice; a new status value; accepted exit
codes per command (`grep … || true` serves, and a declaration beside `--expect`
could follow).

**The set-up lines are in the text file; the enable secret is never kept.**
The text file opens as the session did, `enable` and the paging commands at
their prompts, and nothing read between sending the secret and the next
prompt is kept anywhere. *Why:* the plainest rule that makes "never shown"
hold without matching the secret's bytes against output; a device that echoes
the secret has put it in exactly those bytes.

**One boolean key per output file; the invocation decides on every path.**
`output.files.*` has a key per file but the summary, all true by default; each
skips its own file and no other; `--nof` writes no folder. The keys
reach the job in its configuration and the plan's output block carries the
resolved root, so the daemon writes what and where the invocation said, and `job
follow` looks under the same root. `cmd --nof` and `cmd --of[=PATH]` are
flag-origin values of `output.persist-command` and `output.root`, so a lock on
the key refuses the option by the lock alone. *Why:* a site chooses which files
it keeps; the daemon's store stays the one writer while the client's root
travels in the plan. *Not taken:* the daemon's configuration as the authority
for the files (two roots could disagree).

**A job's summary is its folder's index, written at acceptance and at the end.**
`summary.json` is written when the job is accepted, after the manifest, naming
the job, its kind, the files it writes, and its devices in the plan's order
without their outcomes, and written whole again at the job's end with the result
and each device's outcome, the `device_counts` category it is counted in. A job
has ended when its summary names a final status; `job list`, `job follow`, and
`karvi-prune` read the status, never the file's presence. Every job that makes a
folder writes it, no switch turning it off; no output at all is `--nof` or
`output.persist-command = false`, which make no folder. `kind` is `cmd`, `run`,
or `crun`, a job of `stream` being `run` and an exercise keeping its kind;
`mode` stays `live` or `exercise`. *Why:* a job cut short at any point names its
devices in the one file every site keeps, and the list, the follow, and the
pruner have one source wherever a folder is. *Not taken:* the manifest's
`plan.targets` (a site turns it off); the records alone (a job killed before its
first record matches nothing); a file of the devices beside the summary (a
switch too); the summary's switch kept and the functions it costs documented;
`--nof` writing the summary alone (the choice of nothing on disk overridden);
`activity_type` or `collection` for the kind (a `crun` not told at acceptance, a
`run --cd` taken for one).

**A job runs under its client's configuration.** The client sends its resolved
values, the key and value set its digest covers, as the plan's `configuration`
block under `plan_digest`; the daemon builds the job's configuration from it at
prepare and at commit (`configload.FromValues`), refuses a block whose digest is
not `sources.config_digest` as `execution_plan_invalid`, and reads none of its
own for the job; a `--no-daemon` job runs under the client's loaded snapshot,
the block's source. The plan carries no copy of a key: the timeouts, the blind
wait, the gate, the byte limits, the files, the halt and gate values, and the
collection's file mode are read from the job's configuration on every path, and
the plan keeps what the client decided or computed (the targets and commands,
the transports, the resolved roots and directory, the word, the format and
display choices with no key, the dispatch mode, widths, and order).
Path-valued keys, the registry's `place` mark with each key's `words`, are made
absolute at the load against the client's working directory and home, `auto`
and the other words kept for the daemon to resolve by the same chain on the same
host; a relative path from an unreadable working directory is
`config_working_directory_unavailable`. The daemon's own configuration feeds
its process alone: the `daemon.*` keys (`daemon-start` their reload class where
a running daemon keeps the value), its `basedir` for its socket, state, and
log, and the sweeps at its start. The client's load enforces the locks; the
daemon re-checks nothing. A job's audit events, its `cancel` among
them, go to the sinks its configuration names, and the client says its load's
warnings as every invocation does ([section 15](#15-configuration-and-errors)).
*Why:* a daemon started by one invocation ran every later
job under that invocation's `--config`, `--set`, environment, and working
directory, so a later client's settings silently missed its own job, the
execution policy among them, and a job's records named two configurations.
*Not taken:* the client's inputs sent for the daemon to load again; copies of
single keys in the plan beside the block; the daemon re-checking locked keys
against its own global file; the audit and capacity keys kept the daemon's as
host-wide ([`docs/EXAMPLES.md`, chapter
47](EXAMPLES.md#47-a-job-under-its-clients-configuration-2026-10-08)).

**`output.max-job-bytes` counts the lines and the text blocks; the record
decides.** A line that would pass the limit fails the append with
`output_job_limit_exceeded` and ends the job as an output failure; a text
block that would pass it is not written under the notice rule. *Why:* a job
passed its limit because only `commands.jsonl` counted.

**Indented `.json`, compact `.jsonl`.** Every `.json` file karvi writes is
indented; every `.jsonl` file is one compact object per line. Scripts read JSON
through one parser (`scripts/lib/json.sh`), never by matching text. *Why:*
nothing digests a `.json` file's bytes, and every reader decodes; text matches
held for one layout only.

**A response is cleaned as it arrives into settled bytes, held in memory to a
threshold and spooled above it.** The bytes are rendered (termtext) and the echo
dropped chunk by chunk; the first `output.spool-threshold-bytes` (default 1 MiB,
range 0 to 1 GiB) stay in memory and the byte that would cross opens one spool
file per command under `spooldir` and moves the head into it. The session holds
per command only the settled bytes to the threshold, a 4 KiB tail and an
unfinished line of at most 4 KiB, where prompts and declarations are matched,
small carries, and the running digest. The output
limit counts settled bytes. *Why:* the daemon's memory was in-flight responses
times output size times several whole copies; with the spool it is width times
the threshold plus small windows, a figure of keys the operator has, and a
device dumping one 60 MB line is the case the spool exists for. *Not taken:*
spooling the wire bytes and cleaning at the write; an unbounded last line; a
memory budget key or a check against available memory.

**An answer from Junos holds no line of the prompt and no echo.** A Junos
virtual chassis writes `{master:0}` above each prompt, and completes a
shortened word as it is typed, so `sh ver` comes back as `show version`. The
line above the prompt is dropped only where the prompt returned right after it;
the first line is the echo when it has as many words as the command and each
begins with the word sent. Both go by the platform's base
(`platform.Definition.AbovePrompt`, `CompletesWords`), so an alias has them. A
failure pattern that begins with a newline matches at a line's start:
`error: `, Junos's refusal of a name it does not have. *Why:* a real EX4400
showed all three: every record ended with the line, a collection
would change when the other member became master, and a refused name was a
success. The line's other forms (another role, `[edit]` in
configuration mode) are from Juniper's documents. The telnet transport has a
cleaner of its own and none of this. *Not taken:* the line dropped anywhere in an answer; `error: ` anywhere
in a line, which a log line holds; a key of the `[platform.NAME]` table for
either.

**One output source every consumer streams from, verified before commit.** The
record's output is a source (the string, plain text, or the spool file with its
count and digest) that the `commands.jsonl` line, the `errors.jsonl` line, the
text block, the collection block, and the counting pass stream through, escaping
32 KiB at a time; the measuring pass hashes a spool as it reads and refuses the
record with `output_spool_mismatch` before any byte of the line is committed.
The executor removes the spool once, after the append and the display's
hand-over, on every ending. Every ending before the prompt returns (timeouts, a
lost session, a cancel, a forced stop, the limit) records the settled bytes with
its status. *Why:* five readers of a string became five callers of one method;
verifying on the measuring pass is free; a `show tech-support` a timeout cut is
what the operator wants to see. *Not taken:* a record type that carries the
file; recording nothing at a cut.

**The spool lives under `spooldir`, never the scratch directory, named for its
owner process.** `auto` tries `/tmp/karvi-<uid>` then `/var/tmp/karvi-<uid>`,
each only when it is the operator's own
([section 7](#7-the-plan-the-daemon-and-the-credential-channel)); `tempdir`'s
tmpfs choice is by design and a spool under it would put the
response back into RAM. A spool is `<activity>.<device>.<index>.<pid>.spool`,
and at daemon start and every admission a file of that shape whose owner
process is dead is removed and logged; anything else in the directory is not
touched. *Why:* the name is the metadata, readable by `ls` and by the sweep
without opening a file; a signature keyed by nothing proves nothing about a
same-uid file in a 0700 directory. *Not taken:* the job's own folder (no folder
under `--nof`); metadata inside the file; a sweep by age.

**One free-space check of every volume the activity writes, before any device.**
The output root, a collection directory, `spooldir`, and a transcripts root are
grouped by volume and each volume read once. `freecheck` is `auto` (the sum of
what the places will hold plus `output.min-free-bytes-after-job`, 2 GiB, once; a
volume short only by the spool's term narrows the job's width with the warning
`spool_width_narrowed`), `always` (the floor alone), or `never`. A refusal names
every path on the short volume. The audit file, scoreboard, and state root take
no check. *Why:* a full disk on the collection or transcripts volume was found
by the write, after the devices had run; narrowing keeps the common job running
on a small `/tmp`; the small writers' first write lands before any device. *Not
taken:* a key per place; refusing whenever the worst case does not fit;
`fallocate` per command.

**The daemon formats nothing; the in-process renderer streams.** Under the
daemon the renderer keeps the counts the summary needs and returns before the
format step; in process the renderer streams a spooled record in every format
from the source. The follower's queue carries no output: the live feed reads
the durable line at its offset from the file. *Why:* the daemon paid a whole
escape per record for a writer that discarded it; the queue of records with
output was the memory the spool removed, back.

**The watch screen shows the bytes in flight.** The scoreboard's target row
carries the settled bytes of the running command from one atomic per device,
summed on the metrics line, and a heartbeat rewrites the snapshot every
`watch.refresh`. *Why:* reassurance that a long command is moving, at no cost
per byte; a follow event would move the IPC schema and message every
subscriber per interval.

**An outcome or a status is one present-tense word in every record.**
`success`, `complete`, `error`, `fail`, `cancel`, `halt`, and `exercise`, alike
in the command record, the summary, the scoreboard, `job list`, `watch`, and
the audit; the counts named after outcomes take their words (`done`, the
devices at an end, beside `success`, `fail`, and `cancel`), the collection's
are `replace` and `keep`, the ping gate's `proceed` and `skip`, and the plan
report's outcome `plan`. The error codes and the halt reasons drawn from them,
`unfinished`, and the compound causes (`not_attempted_prior_command_failure`)
stay for the review of the output strings. *Why:* one word for one outcome
wherever an operator reads it, the audit beside `job list`. *Not taken:* the
audit translating its words alone; the compound causes shortened now.

**The audit names every event alike in every mode, and records each statement,
masked.** Every event is `<kind>.<event>`: `cmd`, `run`, or `crun`, the
summary's `kind`, with `start`, `command` (one per device per command, a
command never sent included), `cancel`, and `end`; `login.start` and
`login.end`; `crun.after`; `ssh.enroll` and `ssh.replace`. An `ssh.*` event is
one per device whose store lines `ssh check` changed. It names no job or login.
Its outcome is `success`, its severity `warning` when it removed a key. Its
`details` hold the store's path and each key added and removed. Each names the
operator (`KARVI_OPERATOR`, the account it ran as, a daemon's job its client's;
`KARVI_LOGINUSER` when the kernel's login UID names another account), and a
job's or a login's event its job (`KARVI_JOB_ID`, a `cmd` job's included) or
login (`KARVI_LOGIN_ID`); a `command` event, a login's, and an `ssh.*` event name the device
(`KARVI_DEVICE`, its canonical name). The message is one line
of `key=value` pairs, `karvi.audit=<kind>.<event>` first and the statement
last, quoted always; the outcome is the record's word, and a `start` and a
`cancel` carry none. A `command` event carries its statement as sent and a
`start` the job's statements in order; the audit records no digest. Every
statement is masked, in journald and `audit.file` alike, by the `masks` of all
the job's platforms together (the plan's `platform_masks`), the text of each
capturing group replaced by `<removed>`; the job's folder keeps the statements
as sent. *Why:* journald itself answers what was run at a device, in which
job, and by whom, by name on every host, and a forwarder that sends the
message alone still links each line; a digest answers only someone who guesses
it; the audit is read more widely than a job's folder (the journal's readers,
syslog, and whatever it forwards to), and a statement can carry a secret in
clear; a device's events masked by its own platform's list alone would leave
in clear what another platform's list hides. *Not taken:* an event named
without its kind, or in the past tense; one activity ID for jobs and logins
alike as the link; journald's `_UID` alone (a host's number); the digests beside
the statements; each device's events masked by its own list
([`docs/EXAMPLES.md`, chapter
63](EXAMPLES.md#63-the-audit-trails-names-and-fields-2026-10-17)).

**A sink that is not required only warns, and an event of any size reaches
journald.** A write that fails on a sink not required (`audit.journald-required`
or `audit.file-required` false) is one warning per sink in the summary's
`audit_sink_status.warnings`, and the job goes on; a required sink's failure is
`audit_write_failed`. An event over the journal socket's datagram bound goes as
journald's protocol passes a large entry, in a memfd sealed against change, its
descriptor sent over the socket. *Why:* a sink the site does not require is one
the job need not stop for; a job's `start` naming a few thousand statements
passes the bound, and the audit records each statement. *Not taken:* a count
and a digest in place of the statements (nothing would read the digest).

**`karvi-audit` reads the trail through `journalctl`, and reads no
configuration.** A fourth executable beside karvi, `karvi-prune`, and
`karvi-askpass` runs `journalctl --no-pager -o json --all
--output-fields=KARVI_AUDIT_JSON SYSLOG_IDENTIFIER=karvi MESSAGE_ID=…`, the
audit's message ID, with its matches (`--all`, as journalctl writes a field over
4,096 bytes as null without it), and lays out each entry's JSON, decoded as the
writer's `records.AuditRecord`, as one row. `-S`, `-U`, `-g`, `-r`, `-f`,
and `-n` are journalctl's, passed as given; `-o NAME` matches `KARVI_OPERATOR`
or `KARVI_LOGINUSER`, `-d NAME` matches `KARVI_DEVICE` lowercased, each
repeatable, a flag's names ORed and the two flags ANDed. An entry with no
`KARVI_AUDIT_JSON`, JSON that does not decode, or an audit schema other than
the writer's has no row, and one line at the end counts them. *Why:*
following, reversing, the pattern, the window, and who reads whose events are
journald's already, on every host; the message ID tells the audit from the
daemon's log under the same identifier; a name is matched as journald matches
a field, whole. *Not taken:* a row for an event it cannot read (the old
schema's rows in the new table); a warning per such event (a host upgraded from
schema 1 holds hundreds of thousands); the configuration's `display.*` read (as
`karvi-prune`, it reads none) ([`docs/EXAMPLES.md`, chapter
64](EXAMPLES.md#64-karvi-audit-the-audit-trail-as-a-table-2026-10-17)).

**`karvi-audit`'s run: journalctl's refusals are its own, and the exits are
0, 1, and 2.** The reader refuses its own options alone, an unknown option, a
positional argument, or an `-n` that is not a number, in few words with the
help, exit 2. A value journalctl refuses, a time, a pattern, or `-r` with `-f`,
is journalctl's message on standard error as it wrote it, exit 1, and
journalctl missing is `karvi-audit: journalctl not found`, exit 1. Not
following, the heading comes with the first row, and when journalctl returned no
entry `karvi-audit: no matches` goes to standard error, no heading, exit 0;
following, the heading comes with the first row or once journalctl has run half
a second without ending. The exit is 0 when journalctl ended 0, a follow ended
by Ctrl-C or by its reader's closing included, and journalctl ended by the
Ctrl-C it got too counts as that; a reader that quits (`less`, `head`) ends it
quietly, under `-f` without waiting for the next event. *Why:* journalctl
already judges its values and says why in one line, so whose refusal is whose
has one rule; a heading over a refusal, or with no row, reads as a table cut
short; a message on standard output would be a row to a script reading the
pipe; on a host upgraded from schema 1 a window can hold the old events alone,
so "no matches" would be false there. *Not taken:* the reader refusing `-r`
with `-f` itself; the heading alone, or `(no matches)`, for nothing matched;
the message on standard output; exit 1 for nothing matched (grep's;
journalctl's 0 kept).

## 11. The collection run

**A collection is one flat directory of device files, replaced only on
success.** `crun` writes each device's output to `crun.directory` (default the
shared `crun` tree when usable, else `<basedir>/crun`) under one file name per
device, the canonical name's first label lowercased under `output.crop-to-dot`,
an address with its separators as hyphens, no suffix; two devices whose names
collide end the draft at planning. The file is written as a hidden temporary
and renamed into place at the device's last record; any status of a requested
command other than succeeded or a device-rejected statement leaves the previous
file untouched.
*Why:* RANCID and Oxidized write no suffix; a reader never sees a partial file,
and one statement a platform lacks must not cost the rest. *Not taken:* the
crop in the name-transform (it would rename the device everywhere); a `.cfg`
suffix; success as "the running-config alone succeeded".

**The collection file is output only, with one `! COMMAND` marker per block.**
No header, set-up lines, prompt, timestamp, or error line; a marker before each
block so a diff names the command that changed and an emptied block stays
visible. Lines matching a platform's `crun-filters` (Go regular expressions,
built-in lists dropping byte counts, uptimes, and NTP clock periods) are
dropped from the collection file alone. *Why:* a collection differs at every
run before anything changed, and with the hook that noise is a commit and a
mail a day; a change stamp says when and by whom, and is kept. *Not taken:*
masking in place of dropping.

**Under `crun.mask` a collection file's secrets are masked; off by default.**
`crun.mask = true` masks every collection file, a `crun`'s and a `--cd` run's:
the text of every capturing group of the device's own platform's `masks`, the
audit's lists, is replaced by `<removed>` in each line kept after the drop and
in each marker's statement; the record and the job's files keep the text as
sent. The job reads the key from the plan's configuration block, as it reads
`crun.file-mode`, and the plan carries each target platform's list. `--set
crun.mask=false` keeps one run's files whole unless the site locks the key.
*Why:* a collection is the device's backup, whose restore needs its secrets, and
it sits in the operator's or the team's folder, so the site decides; a `run
--cd` into the directory under the site's choice would put secrets back; the
marker is a line of the file. *Not taken:* the mask on by default (a backup
without its secrets); the mask a `crun`'s alone, as the filters are; the marker
whole under the mask (the file would keep a secret the audit hides); a `mask`
field in the plan's collection block (a copy of a key).

**A `run` or `command` with `--cd=PATH` writes the collection file, unfiltered,
replaced only when the device succeeds.** The file is the collection's: one per
device, named as a `crun` names it (a collision ends the draft with
`output_file_name_collision`), a `! COMMAND` marker before each requested
command's block and a blank line before every marker but the first, no header,
set-up lines, prompt, timestamp, or error line; written as the hidden temporary
`.NAME.JOBID` and renamed into place at the device's last record. A platform's
`crun-filters` are not applied: the file holds every line the device sent. It
is replaced only when every requested command of the device succeeded or is a
statement the device rejected. A session-init command that failed under
`on-error = "continue"` does not keep the previous file: the site chose to go on
without it. Any other outcome (connection, login, timeout, a command
not attempted, a halt, a cancel, an interrupt, a block that cannot be written)
leaves the previous file untouched and removes the temporary. A file that
cannot be written or renamed into place is the warning
`collection_write_failed`: its device is listed in `failed-devices.txt`, and the
exit code does not change. `--continue`
stays the run's own: without it a rejected statement ends the device, its later
commands are not attempted, and the file is kept; with it the file is replaced,
the rejection in its block. *Why:* an operator's ad hoc capture is one file per
device in a directory of their choosing, in the shape a collection already
has; the filters exist to quiet a nightly diff, while a run's file says what the
device said; one success rule for every collection. *Not taken:* applying
`crun-filters` (a `run --cd` into the `crun` tree then differs from the next
`crun` by the dropped lines, accepted); `--cd` turning `--continue` on, as
`crun` does; writing a failed device's partial output.

**A run's collection leaves the run's job folder as it was.** A `run` or
`command` with `--cd` writes the folder it writes without one, `output.NAME.txt`
included under `output.files.output-txt` (a `crun` writes none); `summary.json`
and the jsonl summary document carry the `collection` block (the directory,
`replace`, `keep`, each device's file and outcome) for every collection; under
`--nof` the collection is written and no folder (`artifacts=none`); `--nof
--detach` stays refused. *Why:* a kept collection file is the previous one, so
the folder's text file, with its header and error line, is the one place that
says what happened this time. *Not taken:* turning `output.NAME.txt` off as a
`crun` does.

**`--cd` gives `run` and `command` the file alone; the rest of a collection is
`crun`'s.** `crun.after` runs after a `crun` alone, never after a `run` or
`command` with `--cd`, whatever the directory (a file a run wrote into the
`crun` tree reaches the next `crun`'s commit); the watch screen's MODE is the
operator's word (`run`, `cmd`, `crun`, `exercise` first as before) and the audit
names are unchanged; `crun-commands` and `crun-filters` stay `crun`'s, so `run
--cd` and `command --cd` still need a command. The plan says which word asked:
the collection block carries `word` (`crun`, `run`, or `command`; execution plan
schema 10), any other value `execution_plan_invalid`, and no older plan or
daemon is accepted; MODE and the filters' validator read it, and the client
runs the hook for the `crun` word alone. *Why:* the daemon
receives every job as a `run`, and the code had taken a collection for a
`crun`; the hook is a site's nightly commit or mail, not an operator's capture.
*Not taken:* the hook for every collection; MODE `crun` for any collection.

**Every collection directory is resolved, made, and checked as a `crun`'s.**
The client resolves `--cd=PATH` before planning (`~` expanded and a relative
path made absolute against its working directory at the load, as for every
path-valued key, `config_working_directory_unavailable` when the directory
cannot be read; `auto` the collection tree on every word),
`cli_option_value_missing` for a bare `--cd`; the directory is checked once
before any device, a missing one made with its missing parents at
`crun.directory-mode`, and one that is not a folder, cannot take a new file, or
has the sticky bit and another owner is `crun_directory_not_writable`; files
take `crun.file-mode` and, under setgid, the directory's group. The `crun.*`
keys and the `crun_directory_*` codes keep their names and document every
collection; `--cd` is `crun.directory` as a flag-origin value on every word, so
a site that locks the key refuses `run --cd` and `command --cd` as it refuses
`crun --cd`. Through the daemon the path means what it means to the client,
since the service account's daemon unit carries no file-system sandbox. *Why:*
one rule for one kind of directory. *Not taken:* `collection.*` keys and
`collection_directory_*` codes (every site's configuration broken for a name).

**`--fs=SUFFIX` appends a literal suffix to each collection file's name; on
`run` and `command` it implies `--cd=.`.** The value is appended as written to
the device's file name (`r1` and `--fs=.cfg` give `r1.cfg`, its temporary
`.r1.cfg.JOBID`) and to nothing else: not the directory, the job folder, or
`output.NAME.txt`. It is written with `=` alone; bare or empty (`--fs=`, which
the parser cannot tell from bare) it is `cli_option_value_missing`, as `--cd`
is, and holding `/`, NUL, or a control character it is `crun_suffix_invalid`,
checked before planning and when a stream line is read. On `run` and `command`,
`--fs` without `--cd` is `--cd=.`, the client's working directory made absolute
before planning (and a stream's working directory at `--go`); on `crun`, `--fs`
alone takes `crun.directory`. The directory messages say "the working
directory, implied by `--fs`" when it was. The plan's collection block carries
`suffix` beside `word` (schema 10), validated alike (`execution_plan_invalid`,
`output.collection.suffix`); the collision check, the summary's
`devices[].file`, the hook's standard input, and the dry run's `collection:`
line carry the suffixed name. The stale-temporary sweep removes only `.FILE.`
followed by a job ID's form, `FILE` the suffixed name; two concurrent runs over
one file can still sweep each other's temporary, the swept device
`collection_write_failed`. *Why:* a suffix an editor or a diff tool recognises;
an operator who asks for suffixed files with no directory wants them here; a
scheduled `crun` must stay in the site's tree. *Not taken:* a configuration
key; a template; the suffix on `output.NAME.txt`; refusing `.` and `..` (a
suffix follows a name); a length bound; `crun_suffix_unpaired`; `--fs` implying
`--cd=.` on `crun`.

**The command list per platform lives on the platform table.** `crun-commands`
is a string array beside `paging-commands`, with built-in lists for the
platforms that have a configuration; a `crun` that names no command takes each
device's platform list, so `karvi crun --all` is the whole nightly invocation.
*Why:* the platform table is the one place a platform is described. *Not
taken:* a list under `[crun]` keyed by platform; a per-device inventory column.

**A server's collection is a portable list, its blocks both streams.** `linux`
and `linux_shell` carry a built-in `crun-commands`: `cat /etc/os-release`,
`uname -snrm`, `ip -br address`, `ip route show table all`, and `systemctl
list-unit-files --state=enabled --no-pager --no-legend`, the version first and
the configuration last, each portable, answered without root, and stable while
nothing changes; there is no built-in `crun-filters`. Under exec a block is the
`! COMMAND` marker, then stdout, then stderr; a non-zero exit leaves its error
text in the block and the file is replaced, as a rejected statement's is, the
exit status staying in the record. A command that needs root is a list entry
`--sudo TEXT`, its block's marker `! --sudo TEXT`: the entries are read as a
commands file's lines, `--sleep` and `--sudo` the statements and a trailing `\r`
one more Enter (`--literal` sends every entry as written), a malformed one
refused naming the platform and the entry. Distribution-specific state (the
package list, the firewall rules) is a site's alias list. *Why:* with no list,
`crun --all` over a fleet with servers refused every server at planning; two
collections of the list seconds apart were identical, and the hostname
(`uname -n`), the IPv6 and local routing tables (`table all`), and the enabled
units are what an operator diffs; one list must serve every distribution, and a
server without systemd answers `systemctl` with an error block, as a model that
lacks a command does. *Not taken:* no built-in list; root-only commands in it;
package lists; `/etc/hosts` and `/etc/resolv.conf`; the exit status in the file.

**Replacement needs the directory's write bit only; the directory is checked
once.** An operator replaces a file another wrote whatever its mode, because
the write is a new temporary and one rename; the directory must be a real
directory the runner can create files in, and a sticky bit the runner does not
own is refused once before any device (`crun_directory_not_writable`, naming
mode 2770 or 2775). Files take `crun.file-mode` (default `0660`) and the
directory's group under setgid. *Why:* under the sticky bit every rename over
another operator's file would fail one device at a time. *Not taken:* chowning
the file; tolerating the sticky bit.

**The client runs one hook after the collection.** `crun.after` names a site
executable run once when the summary is written, in the collection directory,
with the replaced files' names on stdin and the counts in its environment,
bounded by `crun.after-timeout`; two example hooks ship (a git commit and a
diff mail). An interrupt that comes before the hook starts runs none, with no
warning and no audit event, on either path: an interrupted follow through the
daemon has no summary to hand it, and an interrupted in-process `crun`, which
keeps its summary, starts none as well. The hook has the operator's shell
environment without the device credentials `NETUSER`, `NETPASS`, `NETENABLE`,
and `NETSUDO`. *Why:* the client has the
operator's shell environment (git identity, mail transport) while the daemon
has the user manager's; git and mail are a site's choices; a device password
the hook has no use for would reach every process it starts. *Not taken:* a
built-in `crun.git`; the daemon running the hook; mail sent by karvi; the
allow-list filter of ssh and the daemon, which drops the shell environment the
client runs the hook for; after an interrupt before the hook starts, a warning
that it did not start (the in-process path speaking where the daemon's is
silent) or the hook run anyway (against the operator's Ctrl-C, which a second
could not stop).

**A hook's process group is gone when the client returns.** The hook leads a
process group of its own. At `crun.after-timeout`, or at the invocation's
interrupt, the client sends the group SIGTERM, SIGKILL to what is left of it
five seconds later, and returns once the group is gone, giving up five seconds
after the SIGKILL on a process in uninterruptible sleep; a hook that exits by
itself is not followed, what it leaves in its group being its own. *Why:* the
documents said the group was killed, but the kill reached the hook's shell
alone, and a child that ignored SIGTERM outlived `crun` ([`docs/EXAMPLES.md`,
chapter 62](EXAMPLES.md#62-the-releases-0310-and-0311-2026-10-16)). *Not
taken:* SIGKILL at once, which leaves a hook no time to clean up (git's lock);
a wait without a cap, which a process in uninterruptible sleep would hang;
ending the group of a hook that exits by itself, which may start what is meant
to outlive it.

**The schedule is the scheduler's.** A packaged systemd timer and a cron line
under `flock` run `crun --all --no-daemon`; karvi holds no directory lock and
has no schedule key. *Why:* systemd never starts a service while the previous
instance is active, and a directory lock in karvi would refuse the overlap a
site wants (an operator's `crun --target X` beside the nightly `--all`). *Not
taken:* `crun --every DURATION` under the daemon.

## 12. Display and help

**Templates and roles.** Headers and footers are templates per mode
(`display.command.header`, `display.run.footer`, and the rest), enabled by
default, suppressed by `--quiet` or an empty template, and every literal in
them takes the `label` role; the defaults begin with `! ` so a reader and a
filter tell karvi's lines from the device's as the text file's `!` lines are
told. Twelve colour roles under a dark and a light theme, `display.theme`
`auto` resolved by the terminal, `karvi config colors` showing each role in its
colour under both themes. *Why:* one display mechanism rather than parallel
banner switches; a site that wants another mark writes its templates. *Not
taken:* a header option of its own beside `--quiet`; a key for the prefix.

**Every run ends with the footer; jsonl ends with the summary document.** Text
mode ends with `display.run.footer` on every run path, rendered from the job's
summary, with no result line on standard error; `--format jsonl` ends with the
summary document as the stream's last line, so a script reads one stream, the
records then the summary. A run with a collection (`crun`, or `run` or
`command` with `--cd`) adds one line after the footer, the template
`display.collection.footer` (default `! collection=<collection>
replace=<replace> keep=<keep>`, `<collection>` the absolute collection
directory), in the footer's roles, written by the footer's renderer to standard
output directly after it on every text path (`--no-daemon`, the daemon follow,
`job follow`, a finished job's replay), and under json and jsonl never, as the
footer is not (the jsonl summary document and `summary.json` carry the
collection block); `--quiet` or an empty template suppresses it. *Why:* a run
through the daemon ended with a plain stderr line while a `command` ended in
the footer's colours; values belong on stdout in the chosen format; `crun`'s
plain result line repeated the footer's exit and folder and could be neither
styled nor set; on the footer's stream the line cannot part from it. *Not
taken:* the result line beside the footer; a plain counts line on standard
error under json and jsonl (the unstyled line replaced); a `<collection>`
placeholder in the run footer (empty for every run without one).

**`--gather` shows a run's text display gathered at the job's end.** The key
`display.run.gather` (false by default), beside `display.run.echo`, gathers the
text display of `run`, its stream's lines, and `crun`, in process and through
the daemon, and of `job follow`, through the daemon or from the job's folder;
`command` gathers under its own key, `display.command.gather`, as
`display.command.echo` mirrors `display.run.echo`, and `job follow` shows every
job, a command's too, by the `display.run` keys; `login` never gathers.
`--gather` sets the word's key true for the invocation in the options layer,
and `--gather=false` sets it false, turning a site's true off, as `--order`
sets `dispatch.order`: a site's lock on the key refuses either form
(`config_lock_violation`, exit 3), and `--set` beats it. Each display reads the
key, as it reads `display.run.header` and the borders, from the configuration
of the invocation showing it: the in-process run's, the daemon follow's (the
submitting client's), and `job follow`'s (the follower's own), so
`job follow --gather` gathers a job run without it, and a command's job,
followed, gathers by `display.run.gather`, the two displays alike where a site
sets the two keys alike and always under `--gather` on both. The plan holds no
field for it: its configuration block, every key's value set and default, holds
the value the run used, as for every key (`TestDraftCarriesNoCopyOfAKey`). The
key shapes the text display alone: under `--format jsonl` or `json` the format
is written, under `--live` the live view, and under `--detach` or
`--follow=false` nothing is shown and nothing is read back. The option is
refused, `gather_option_conflict` (exit 4), beside what leaves the gathered
display nowhere to show it, in this order: `--format jsonl` or `json`,
`--echo`, `--detach`, and `--follow=false`, each as far as the word has it
(`command` has neither of the last two; `job follow` has `--format` and
`--echo` alone); and beside what leaves it nothing to read back (below). Beside
`--live` it is `live_option_conflict`: `--live`'s check is the first of the
display checks after the `--border` and `--noborder` pair, so
`--live --gather --nof` names `--live`, the mode chosen. `--dry-run` and
`--exercise` take it, a rehearsal of the real line, nothing gathered and the
text report unchanged, and every other refusal applies rehearsed as without
them. On a stream's lines it is an option line as any other ([section
2](#2-the-command-line): a one-word `--g` is never it), judged when `--go` runs
the job through `run`'s handler. `--gather=false` and the key set true are
never refused beside any of these. *Why:* across a fleet most answers are
alike, and the text display shows each under its own device's header, so the
few that differ are found by reading them all; a key, so that a site can make
gathering its default, and an option that sets it as `--order` sets its key, so
that `--gather=false` turns a site's true off (an option ORed with its key, as
`--echo` is, could not); the key shapes the text display alone, so a site's
true never breaks a script's `--format jsonl`; `command` gathers so that a test
on one device before the fleet shows the fleet run's shape, under its own key
so that a site gathering its runs keeps a single device's full header; each
display read by the invocation showing it, so the follower chooses how a job is
shown; a gathered JSON has no reader (a script groups by `output_sha256`), and
`--detach` and `--follow=false` show nothing (`job follow --gather` shows the
job later). *Not taken:* a valued option (`--display gather|lines`); gathering
by default (the live display is what an operator watching a change wants); a
plan field copying the key, or one holding the decided value (derived from the
plan's format and configuration block); one key for `run` and `command` (always
alike, but a run's key ruling `command`); `gather_option_conflict` beside
`--live` (two codes for one conflict across the two options); the option
refused beside `--dry-run` and `--exercise` as `--live` is (its reasons are its
own: a serial run displayed in the client's process), or as beside
`--follow=false` (a real run's display discarded, where a rehearsal promises
the same line run for real) ([`docs/EXAMPLES.md`, chapter
106](EXAMPLES.md#106-gathered-output-folded-names-and-line-mode-2026-11-08)).

**A gathered block is one requested command, and a group the devices whose
records answered it alike.** A block per requested command, identified across
devices by its text, its privilege (a `--sudo` command apart from the same text
without), and its occurrence in the device's list (the first `show clock`, the
second), so that `--cf DIR` lists giving `show version` at index 1 on one
device and 2 on another give one block; the blocks in the order the commands
first appear in the plan. Session-init records are setup, hidden as the text
display hides them: a succeeded, stopped, or not-attempted one is not shown,
and a failed one, which the text display shows with its cause (where the
failure ends the device, its requested records are
`not_attempted_session_init_failure` without one), is gathered as a requested
record is, in a block of its own ahead of the requested ones (setup runs first
on every device), identified by its profile, its command, and its index in the
profile. In a block the devices answered alike when their records have the same
status, error code (where there is one), and `output_sha256`, and on the exec
channel the same `exit_status`, `exit_signal`, and `stderr_sha256`. Left out:
the header's values (name, address, platform, user, backend, transport), the
prompt, the timings, the notices (a host-key notice is first contact, not the
answer), and the error message (it names the device's address and port). The
bytes are the device's, with no drop list and no white-space rule, the
record's digest being the key, and the device's `| include`
or `| exclude` is the filter, so a real `show clock`, which differs every
second, is a group per device, as a raw `show version` is until `| include`
keeps the lines alike. One exception, a refused command: in a block, groups of
status `device_error` and one error code, on the shell channel, are one group
when their outputs are equal once each line that holds blanks and one `^`, and
nothing else, is read as a bare `^`. The group shows the answer of the largest
of them, the first by record on a tie, its caret where that device wrote it.
The groups are compared at the job's end, each one's answer read back and
checked, and only where two or more have the error code; an answer over 64 KiB
is not compared. The records, their digests, and the job's files are unchanged.
*Why:* text and occurrence line up per-device lists by
what was asked, where a position would not, and keep a before-and-after
`show clock` two blocks; the digest the job records already says whether two
answers are the same, so the client reads no answer while the job runs; a
failed setup command is the cause of its device's not-attempted records, which
carry none; a device counts the caret's column from the start of its prompt, so
one mistyped command gave a group for each length of host name; an answer that
succeeded can hold such a line as data, and an exec channel has no prompt to
count from. *Not taken:* by position (splits per-device lists); by text alone
(merges a before-and-after `show clock`); after `crun-filters`, or with white
space ignored (the client would read and hash every output; the device's filter
or a post-processing does it); notices in the key; every session-init record
shown (the text display hides a succeeded one); the cause in the not-attempted
group's line (another record's); the caret's line left out (a line the device
wrote would be missing); the caret moved under the command in the block's
marker (bytes no device sent).

**A block opens with its marker, then each group under its header, the
succeeded groups first.** A block's first line is the collection file's marker,
`! COMMAND`, a root command's `! --sudo COMMAND`, a failed session-init
command's `! session_init=PROFILE: COMMAND`, its words in the label colour and
the profile and the command in the value colour, each by `termtext.Visible`.
Each group follows under its header, the template `display.gather.header`
(default `! <targets> (<count>)`,
`<targets>` the group's devices folded into one `--tl` value, `<count>` how
many), styled by role as `display.run.header` is, the names in the target
colour, one line however long (the fold, below); an empty template leaves the
groups apart by the border alone. In a block the succeeded groups come first,
the largest first, then the others, the largest first, a tie by the first name
in natural order. A succeeded group shows its first device's answer (stdout
then stderr on the exec channel, under `output.ansi` as the text display's); a
group that failed shows its answer first when it has one, then, in the error
colour, the text display's failure line without what the header and the
marker name (`target=`, and for a session-init command
`session_init=PROFILE command=i/n`), `karvi: status=S error=CODE`, with
`: MESSAGE` when the group is one device (for several the messages stay in
`errors.jsonl` and each device's `output.NAME.txt`); a group whose record
carries no error (a command not sent) is `karvi: status=S`. The run's border (a
blank line by default) comes between groups and between blocks, `--border`
dashes as wide as the header before it (with no header,
`display.run.dynamic-border-length`, a `command`'s
`display.command.dynamic-border-length`; never wider than the terminal),
`--noborder` none, a last border only where the mode's `last-border` asks; the
footer follows the last group, a `crun`'s collection line after it, and
`command`'s exit and error report are unchanged. Left out: each device's
header, the ICMP gate's line and its `--debug` lines (a skipped device is a
failed group, `icmp_unreachable`), and the echo line: `--echo` is refused
beside `--gather`, and an echo asked for otherwise, by `display.run.echo`
(`display.command.echo`) or by `--echo` beside the key alone, is not applied.
Kept as on the text display: the lines on standard error, the host-key lines
and the warnings among them. Under `--quiet` no marker, header, border, or
footer, the answers and the failure lines kept. The job's files are unchanged.
*Why:* the marker is the collection file's, one form for a command's block
wherever karvi writes one; the header a template as karvi's other lines are,
its names a value an operator gives back to `--tl`; a failed group's output is
in its key, so it is every device's in the group (a refusal's caret may stand in
another column), and where the message is
generic ("device reported a command error") the output is the device's
explanation (`% Invalid input detected at '^' marker.`); a failure message
names its device's address and port, so a group of several shows none. *Not
taken:* `! command: TEXT` (a second form for the marker); the command in each
group header; groups in the plan order of their first device; the first
device's message on a group of several; a failed group's output in its line's
message (device text over lines); the output for `device_error` alone (a rule
by status, not by output).

**The gathered display prints at the job's end, each group's answer read back
from the job's `commands.jsonl`; the client holds no output while it waits.**
While the job runs no block is printed, and the client holds, per group, its
key and the line of its first device's record in `commands.jsonl` (the follow's
`sequence`), and per device its name. When every record is in, it finds the
groups' lines in one pass and reads each back in block order, an answer
streamed as the text display streams a spooled one: none over 64 KiB held
whole, no copy written, the free-space check unchanged, and an answer the
follow stream left out (`follow_output_omitted`) shown whole. In process the
file is the one the store holds open, checked at its creation as the store's own
(`store.CommandsReader()`), never opened by name, where a member of a group's
0770 job folder may put another entry; the blocks are written once every record
is in it, before the store's close, where the text display has shown its last
record, so the job's own failures found after (the store's close,
`output.max-job-bytes`, a full disk) follow the blocks as they follow the text
display's records, the summary's output bytes count the blocks, and a read-back
failure decides the exit before the summary, scoreboard, and audit end are
written. The follow paths open it by name with the folder follow's checks
(`openChecked`: a regular file, no link followed or FIFO waited on, mode 0640
or stricter, the operator's own or, from the shared tree, standing in its
group). Each line read back must be the record the job's stream carried (its
sequence, device, command, and answer), and each answer must match its
record's digest before any of its group is written: a short one is checked as
its line is read, a long one, streamed from the file in pieces (from about
64 KiB), is read through once for the check and then streamed, that pass
checked again at its end. A file that cannot be read, or a line that is not that
record, is `run_output_records_unreadable` (exit 111, the two records
stacked), an answer that does not match its digest
`run_output_digest_mismatch` (exit 111, the record's digest and the one read
stacked), a line that does not decode `run_output_record_decode_failed` (exit
111): the blocks written stand, no footer follows, and the error is on
standard error in the error colour. On the follow paths (`run` and `crun`
through the daemon, `job follow` through the daemon or from the folder) the
job is unaffected and its summary keeps its exit: the line before the error is
`job ID ended exit=N; artifacts DIR`, `karvi job follow --gather ID` shows the
job again once the file reads, and a `crun`'s `crun.after` runs, told the
invocation's exit (`KARVI_EXIT=111`), as under `--no-daemon`. In process (`run`
and `crun` under `--no-daemon`, and `command`) the display is the job's own, as
a footer that cannot be written is: exit 111, in the summary, the scoreboard,
and the audit's end. *Why:* the job's file already holds every answer, so the
client neither holds them (2,500 configurations of 100 KB are 250 MB, and no
input may size memory) nor copies them; in process the file is the store's own,
and a name in a group's folder any member's; at the footer, a job whose own
failure came after its records would show nothing and then its error; a failure
is a hard stop, and a followed job has ended by then, so the line says so; the
display groups devices by the digest and shows one device's bytes for the
group, so it shows no answer before checking it against the digest, a long
one read twice. *Not taken:* each distinct answer in memory; a client spool of the
first answers (a second copy on disk, a new free-space term); blocks printed
as each completes; a new code for a file that cannot be read; a long answer
checked only as its one pass ends, its bytes already written; the job's exit
with a warning; the footer after the error.

**`--gather` needs the job's `commands.jsonl`; whether a job kept one is judged
by its `summary.json`.** `--gather` is refused, `gather_option_conflict`,
beside `--nof` before the configuration is read, and after the read where the
configuration keeps no `commands.jsonl` (`output.SkippedFiles`, the one rule
for a job's files), on `run`, `crun`, a stream's lines, and `command`,
rehearsed or not, before a credential is asked for or a daemon reached:
`--gather and output.persist-command = false at SOURCE are mutually exclusive`,
or the same of `output.files.commands-jsonl`, the key named with where it was
set (a file's line, a `KARVI__` variable, `--set[N]`); under `--exercise` the
exercise's own refusal of `output.persist-command = false`
(`run_mode_conflict`) comes first. The first ends `; --of` only where `--of`
would take effect, the key false from a file or a `KARVI__` variable and not
locked: after a `--set` of the key, which beats `--of`, or under a site's lock,
which refuses it (exit 3), the message names the key and its source alone, and
`output.files.commands-jsonl` takes no hint (`--of` does not set it); the
`--exercise` refusal's hint follows the same rule (`ofRemedy`).
`job follow --gather` of a job that kept none is refused when the follow learns
it, before any record, warning, or footer: one line on standard error, nothing
on standard output, exit 4, `gather_option_conflict: --gather needs the job's
commands.jsonl; job ID kept none (output.files.commands-jsonl was false)`,
`(output.persist-command was false)` for a job without a folder, with no
"continues in the daemon" line before it, the job untouched and a running one
continuing in the daemon; through the daemon the code ends the follow at once,
never retried. It answers `--gather` as given: the key set true by a file or
`--set`, and `--gather=false`, show such a job as before, the not-kept warning
and the job's end; the follower's own `output.*` keys play no part. Whether a
job kept the file is judged on every follow path by the folder follow's rule,
from the job's `summary.json`: no folder, none (`output.persist-command` was
false); a summary naming no `commands_jsonl`, none
(`output.files.commands-jsonl` was false); one naming it, kept, and a file gone
since is `run_output_records_unreadable`, the gone file named: through the
daemon at the read-back at the end; from the folder at the follow's own open
when it starts, or at the read-back when the file goes after. From the folder
it is judged at the first readable summary; through the daemon once, at the
follow's first start, from the folder the start names, the one judgement
deciding the refusal and the gathering. The summary is read there only where
the display gathers (`run` and `crun` through the daemon too, never under
`--format jsonl` or `json`), or under `job follow --gather` for its refusal
whatever the key; one that cannot be read is `run_output_records_unreadable`
(one that does not decode `run_output_record_decode_failed`), the follow ended
and the job unaffected.
The key set true where no `commands.jsonl` is kept (`--nof`,
`output.files.commands-jsonl = false`) shows the text display, unrefused.
*Why:* the answers are read back from the file at the end; a failure is a hard
stop, so a `--gather` that cannot gather is refused, never shown otherwise; a
hint pointing at a remedy that fails (`--of` after a `--set` gives the same
line again) is worse than none; the command line is refused, not a follow lost;
the summary records what the job kept, where a file's absence does not (a lost
file and one never written alike). *Not taken:* `; --of` every time (it can
point at a remedy that fails); no hint (it loses the common case, a site's file
turning the job files off); today's display with a warning under
`job follow --gather`; the follow's "continues in the daemon" line first; the
file's presence at the name (`os.Lstat`: a removed file, or a folder the
follower cannot search, blamed on a key that was true, and the key alone
showing the text display unsaid).

**While a gathered display waits, one line on a terminal's standard error
counts the devices: `gather: done=N/M fail=F`.** It is drawn when the display
starts, `gather: done=0/M fail=0`: in process before the devices start, after
the admission warnings; through the daemon (`run`, `crun`, `job follow`) when
the follow's start comes, after the receipt's warnings (`job follow`: the
start's); on `job follow` from the folder when it opens `commands.jsonl`. It is
rewritten in place as each device ends, its words in the label colour and its
counts in the value colour, as the footer's; any line written to standard error
after it (a host-key line, a warning, a debug line, the follow's own) erases it
first and draws it again after, so nothing is written after a half line; it is
erased before the blocks print, at an interrupt, and at an error. It is shown
when standard error is itself a terminal, judged as the colour policy judges
that stream (`DisplayDestination`), whatever standard output is and never by
whether colour is on: `karvi run … > out.txt` shows it, `2> err.log` none,
`--nocolor` at a terminal a plain one, `display.color = always` into a pipe
colours the pipe and writes no line there; `--quiet` none. It is drawn only
where it renders, checked before each draw: karvi's process group the
terminal's foreground group (`tcgetpgrp`) and the terminal wider than the line;
otherwise the draw is skipped and the counts kept, so the line comes back at
the next record, or the next line on standard error, once the job is in the
foreground or the terminal wide enough, and a terminal that cannot say (not the
controlling terminal) is drawn on. `N` and `F` are `job list`'s DONE and FAIL
counted from the records the renderer is given: a device is done when its last
record comes (the requested record whose index is the command count) and failed
when one of its requested records is not `success` (a cancelled device among
them; a session-init profile failing under `continue` leaves its device a
success, one under `fail-device` makes its requested records not attempted),
and a device dispatch never started (a halt, a wave gate, a cancel or a
shutdown before its start) is neither, as `job list` counts the devices
dispatch ran. `M` is the plan's targets where the client holds the plan (in
process; `run` and `crun` through the daemon, the submitting client's) and, on
`job follow`, the devices the job's `summary.json` names. Every gathered
display at a terminal shows it, `command`'s too: `gather: done=0/1 fail=0`
through its one device's wait. *Why:* the gathered display shows nothing until
the job's end, and the line says it is held back, not hung; standard error is
the stream it is drawn on, so `> out.txt` still shows the wait and `2> err.log`
takes no line; drawn as the display starts, because a device is done at its
last record and a one-command `command`'s first record is its end; the records
give the counts on every path; a backgrounded job's draw would write over the
shell's line or, under `tostop`, stop the job, and at exactly the terminal's
width the clear to the line's end erases its last character on xterm-class
terminals, so the line is drawn where it renders, as `wget` and `pv` draw
theirs, one column spare. *Not taken:* the line judged by standard output (a
line written into `2> err.log`); both streams at a terminal (none for
`> out.txt`, where a long wait shows nothing at all); the line drawn at the
first record; the scoreboard file, `job list`'s own source (a ticker and file
reads on every follow path for what the records give); a total in the follow's
start (an IPC schema change, a daemon change for one number); no total
(`done=N fail=F`: how far along a run is unknown); the line drawn whatever the
job's place; a line cut to the width (a cut count reads wrong); the clear
written before the text (a terminal that wraps at once leaves a row behind); no
line for `command` (a case by activity, and `command` and `job follow` of its
job two different waits).

**A Ctrl-C stops the gathered display at once, on every path.** The progress
line is erased first. While the job runs nothing gathered is printed: through
the daemon the follow ends as it does without gathering, the job continuing,
and its line names `run "karvi job follow --gather ID" again` where the display
was gathering and the option would take effect, the key not locked, on `run`
and `crun` and on `job follow`'s own interrupt; under a site's lock on
`display.run.gather` the line stays plain (a locked true gathers a plain
follow, and the lock refuses the option, exit 3), as does
`job cancel --follow`'s, which shows no display. In process the Ctrl-C cancels
the job as it does without gathering, its end written (summary, scoreboard,
audit), no blocks, and the footer the in-process display writes
(`! exit=113 elapsed=… artifacts=DIR`). During the read-back the display stops
between groups and between a streamed answer's pieces, what is written standing
and a cut line ended with its line break: through the daemon the job has ended,
so the line `job ID ended exit=N; artifacts DIR`, then `cancelled: the display
of job ID was interrupted`, exit 113, no footer, and no `crun.after` (an
interrupt before the hook starts runs none, [section
11](#11-the-collection-run)); in process the job's end goes on, exit 113, the
footer after. `karvi job follow --gather ID` shows the job whole later. A job
cancelled from elsewhere (`karvi job cancel`, a daemon's job alone) ends with
its `cancel` groups, then the cancelled line: the follow ends at the job's
terminal, and the display watches the follower's own interrupt; in process the
job's context is the invocation's, ended by its signals alone. *Why:* the wait
is what a Ctrl-C answers, so it never waits on a read-back, however large the
answer or slow the reader; a follow's interrupt never cancels a daemon's job;
the line names the one command that shows what the gathered display held back,
where that command works. *Not taken:* the in-process blocks kept after a
Ctrl-C (a partial view, its read-back unstoppable); a first Ctrl-C cancelling
the job and a second stopping the display (one key, two meanings); the
read-back finished without the footer (the wait is the problem); every display
option repeated in the line (`--echo`, the borders, `--prefix`: those displays
were shown live, nothing lost); the line unchanged (a gathered run never told
the one command that shows what it missed).

**A group's header folds its devices' names into one `--tl` value that selects
exactly them (`matching.Condense`).** `edge1`, `edge2`, `router01` to
`router04`, and `router10` are `edge[1-2],router[01-04,10]`, which
`karvi run --tl` selects again (under `--i`, from the inventory alone). Names
alike but for their runs of ASCII digits, a shape (`pod#-sw#`), fold on the run
that gives the fewest items, the last run on a tie (`pod1-sw1,pod2-sw1` is
`pod[1-2]-sw1`); a name of no other's shape, or with no digits, is its own
item. A range is the grammar's: consecutive numbers written at the start's
width make one item (`[01-04]`, `[9-10]`, `[099-100]`), and a number written at
another width is an item of its own (`[08,9]`, `[1,01,001]`), as karvi's
expansion pads a range to its lower bound's width and takes a list item as
written; a run of one number is written bare. Items are joined by `,` with no
space, in natural order of the first name each covers, the order
`--order sorted` dispatches in (`natural.Compare`): character by character,
a run of digits by value (`router2` before `router10`, then the fewer digits
first, `edge1` before `edge01`), any other character lowercase, a name that
is the start of another first, names alike but for case as written
(`austin1,Boston[1-2],dallas1`; `core1,EDGE-CORE1,edge[1-2]`, `-` before
`1`); names alike but for case are never folded together
(`Austin-rtr1,austin-rtr2`). Every name folds the same way, an address too
(`192.0.2.[1-3,10]`, `2001:db8::[1-2]`). A name may hold the grammar's
characters, so a backslash goes before each of `\ * ? [ ] , ^ $`
and white space, before a `!` that begins an item, and before an item that is
`-`: an ordinary name is unchanged, and every value reads back as exactly its
devices (the round trip, every fold expanding back to its names,
`TestCondenseReadsBackAsOneTl`). The header is never cut: one line however
long, the terminal wrapping it, rendered once per group with no layout at the
terminal's width, and the rendered-line limit (`display_line_too_long`, 256
KiB, the styled renderer's, colour on or off) counts what the template adds,
never the first `<targets>` value (a second counts), the template itself
bounded at load (`display_template_too_long`); `<targets>` is empty outside the
group header, and line mode's gathered names have no template and no limit.
*Why:* a header the operator can give back to `--tl`, to run the group again or
the odd device alone; one rule for names and addresses; the names are the job's
own, so a limit on them would refuse or cut a large group's header (6,000
unalike names of up to 12 characters are 77,271 bytes), and a cut header no
longer selects its devices. *Not taken:* the last run alone; two runs at once
(`pod[1-2]-sw[1-2]`, later if long headers show the need); a space after the
comma; addresses unfolded; a header cut at the terminal's width with `+N`
(`job list`'s way); a higher limit (a cut at a larger size); the display
refused; names written as they are (`lab*[1-2]` also selects `labx1`), or such
names left out of the fold; case as written in the order
(`Boston[1-2],austin1,dallas1`); the text between digits compared whole
(`core1,edge[1-2],EDGE-CORE1`); the fold in `job list`'s TARGET column and on
the watch screen (later); the names `Fold` (the package's `FoldKey` is case
folding), `Collapse`, `Compact`, and `Pack`.

**Line mode writes every line of the display as `NAME: line`.** `--prefix` and
the key `display.run.prefix` (false by default), `command`'s
`display.command.prefix`, reach the paths `--gather` reaches and are set and
read as its keys are (no plan field). Without the gathered display the records
stream as written, nothing held, an answer prefixed as it streams and never
held whole: every line of a record begins with its device's name and `: `, the
answer (stdout then stderr on the exec channel), the `--echo` line when one is
asked for, the follow's notice in the answer's place, and the failure and
not-attempted lines without the `target=` the name repeats, a not-attempted
line keeping `command=i/n` (`router09: karvi: status=connection_error
error=...`); an empty line is `NAME: `, and an empty answer prints nothing. No
device header, no border, and no ICMP gate's line nor its `--debug` lines
(`karvi: ping(N) error: ...`, `karvi: ICMP packet loss ...`), as in the
gathered display: a skipped device shows by its failure line
(`NAME: karvi: status=icmp_unreachable ...`), and its record keeps the ping
report. Gathered, each line of a group begins with the group's folded names
(`edge[1-2],router[01-04,10]: line`, clubak -bL's form), a group of one with
its name as the fold writes it: no group header, no border, the block's marker
unprefixed (none under `--quiet`), the progress line unchanged. One fixed form,
no template: the name, `: `, then the line. karvi's own lines begin with `! `
(the marker, and by the default templates the footer and a `crun`'s collection
line after it), and the footer stays the last line. At a terminal the name is
in the target colour, `: ` in the label colour, a failure line in the error
colour, and the device's output uncoloured; nothing is coloured into a file.
The option is refused, `prefix_option_conflict` (exit 4), beside what line mode
cannot take, in this order: `--format jsonl` or `json`, `--border`,
`--noborder`, `--detach`, and `--follow=false`, as far as the word has each
(`job follow` the first three); beside `--live` it is `live_option_conflict`.
Line mode needs no file, so `--prefix` is taken beside `--nof` and a
configuration that keeps no `commands.jsonl` (a gathered display falling back
there shows line mode streamed), beside `--echo` (its line prefixed), and
beside `--dry-run` and `--exercise`. The key set true is never refused: beside
`--border` it draws none, and under `--format jsonl` or `json` and under
`--live` it has no effect. A reader splits a line at its first `: `, not its
first colon: a device's name holds no white space (the plan refuses it), and an
IPv6 address holds colons. *Why:* `grep` and `sort` read a fleet's answers by
device, in the one form pdsh and clush write; the ICMP gate's line left out
with the header, one rule for it across the two displays, a skipped device
shown by its failure line. *Not taken:* `--lines`, `--label`, `-L`; a template;
the device header kept; the marker prefixed; a mark on standard error's lines;
the ICMP gate's `! ` line kept and its `--debug` lines prefixed (the round-trip
times shown, but two rules for one line across the two displays).

**The helper's help is karvi's layout, coloured without configuration.**
`internal/helplayout` holds the one help layout (the title tag in the label
colour, headings in bold, option words in the accent colour, a Usage line's
action word in the success colour), which karvi, `karvi-prune`, and
`karvi-audit` use; karvi decides its colour from `display.*` as before, and
`karvi-audit` colours its help as its table (below). `karvi-prune -h` and
`--help` print to standard output, exit 0: a title line, `Usage:` with the
synopsis wrapped at 79, and `Options:` with each flag in the synopsis's order,
its placeholder in a 31-column field and its usage string beside it, the default
after; a usage error prints its message and the text on standard error, exit
2. The helper reads no configuration, so its colour is the defaults' (on when
the stream is a terminal, the dark theme's roles) and a site's `display.*` does
not reach it. *Why:* one look across karvi's executables; the helper's
no-configuration rule stands. *Not taken:* Go's `PrintDefaults` form; a colour
flag on the helper; reading `display.*` in the helper.

**An option's values are explained in its own entry.** A help text has two line
shapes for an option: an entry, its words then the description at column 33
(or under them when the words are too long), and prose; no line separates words
by two or more spaces anywhere but at that column, and a test holds every help
text to it. `--ssh-host-key-policy` has one shared entry (`hostKeyPolicyHelp`)
in `login`, `command`, and `run`, naming `ssh.host-key-policy` and the three
modes with the default, where `login` alone had a "Host-key modes:" section in a
12-column field and the other two said nothing. *Why:* the policy is one key
for the three words; a line in a shape the layout does not know is prose to the
terminal (no accent colour) and to the man page (three modes run into one
paragraph). *Not taken:* the section kept in the entry shape (the modes read as
options, and `command` and `run` still say nothing); a second column width in
the classifier.

**`run`'s Dispatch options each have an entry.** `--dispatch`, `--workers`,
`--start-width`, `--max-width`, the two halts, the two wave gates, and
`--wave-delay` each have an entry at the column saying what the option does, its
key, and what 0 means (the widths at 0 from the host's CPUs, the halts and gates
off, the delay none). The percent halt is stated as built: against the devices
ended so far, checked as each ends, so a first device's failure halts at any N.
What a duration's units are, the auto widths' formulas with their values by CPU
count, and how the ceiling compares with the host's cap
`dispatch.server-max-inflight` are placed with the man pages' hand-written
sections. *Why:* the block listed eight options with no word of what they do,
their keys' registry entries give ranges alone, and [SCALE.md](SCALE.md), which
explains them, is not installed. *Not taken:* the compact lines with a pointer
to [SCALE.md](SCALE.md); changing the percent rule in a help change.

**`NO_COLOR` turns colour off under `auto`, on every path.** `display.color` is
`auto` (the default), `always`, or `never`; under `auto`, colour is on at a
terminal unless `NO_COLOR` is set and not empty. The rule is
`display.ColorEnabled`'s, so the help, a run's display on both paths, `config
colors`, the watch screen, `karvi-prune -h` (whose mode is `auto` alone), and
`karvi-audit` (whose colour, a terminal's and a pipe's, is no one's explicit
choice, so that `NO_COLOR` turns it off as `--nocolor` does) follow it; `always`
and `never` are explicit choices `NO_COLOR` does not override, watch's `--color`
among them, and a regular file is plain under every mode (below). *Why:* the
convention (no-color.org) asks a program that colours by default to honour a
non-empty `NO_COLOR` and lets a configuration or a per-invocation option
override it; the watch screen alone read it, beating even its own `--color
always`, and every other path ignored it. *Not taken:* `NO_COLOR` over `always`;
`NO_COLOR` as a configuration layer setting `display.color = "never"` (locks,
and an order above the files); a karvi variable of its own.

**Every warning line in the warning colour.** A `warning: …` line on standard
error, a load's warnings and every other, is written by one function
(`jobexec.WriteWarning`) in the invocation's read's style for the stream it goes
to: the whole line in the `warning` role's colour and bold, as the `!` warning
lines are, when colour is on by `display.ColorEnabled`'s rule, and plain on a
pipe under `auto`, in a file, under `never`, `NO_COLOR`, or a `nocolor` theme
(`--nocolor`); the words
never change. A recorded login's child writes to its wrapper's terminal through
a writer that names that terminal, so the display's colour and width questions
are the terminal's; the transcript stays the device's bytes. *Why:* the `!`
lines took the colour and the `warning:` lines did not, so one kind of line had
two looks, and the recorded child's `!` lines were plain at the terminal that
showed them coloured in a plain login. *Not taken:* the word `warning:` alone
coloured; the load's warnings alone; the colour decided by `output.ansi` (it
governs device output's escapes) ([`docs/EXAMPLES.md`, chapter 52, issue
5](EXAMPLES.md#52-one-read-of-the-configuration-per-invocation-2026-10-10)).

**A daemon's job loses no warning.** The job has no standard error, so the
daemon's log gets each of its warnings when it comes. The client gets those from
before the first device with the receipt, or with the refusal, and those of the
devices with the outcome: the first ten, and a line with the count of the rest.
*Why:* a crun whose file could not be saved ended with exit 0 and no reason; a
job refused after a warning showed the refusal alone; and one cause, such as a
disk with no free inode, gives a warning for each device, so what the daemon
holds and sends has a bound. *Not taken:* every one sent to the client, as in
process (a wide failure fills the screen).

**A refusal in the error colour, a dropped line in the warning colour.** Every
refusal that ends an invocation, the code and its message, is written bold in
the `error` role's colour, as a device's failure line is, and a line a stream
drops and goes on from (its three `dropped:` lines, `standard input is the
stream; --cf - is not accepted`, and `nothing to send`) bold in the `warning`
role's colour, by the methods every refusal goes through (`reportError`,
`usageError`, `printResultError`, `refuse`, `dropped`) under the display's rule.
Until the invocation's one read they take the built-in settings under the
command line's own display options, so `karvi --nocolor run --bogus` and a
configuration that does not load are plain. Each of these lines, and each
warning, shows as text each character that does not show as itself (`\x1b`,
`\u200b`), so the terminal acts on none. Two spaces begin each line that karvi
stacks under the first; a line break without them is in a value, and shows as
`\n`. The first line is the heading over the values below it. Where the lines
are of one kind (OpenSSH's own for a failed login, the `--cf` folders of a
`commands_file_missing` that names more than one), all of them stand below the
line of the code. A device's failure line follows these rules too, in every text
display, but each line break in its message starts a line. When OpenSSH's text
has more than one line, a device's banner first, all of them stand below the
code. The job's files keep the message as it came. *Why:* a configuration
warning and a device's failure were coloured while a refusal at planning, the
line an operator most needs to see, was in none; a name in a target file, or a
file's name under `--tfr`, can be another person's; a banner's line at the
margin reads as karvi's own. *Not taken:* the credential helper's refusals
coloured alone; a role of its own for refusals (the error role means failed);
refusals left plain; the configuration's display keys read for a refusal of the
command line (a second read); each refusal left to clean the names it shows (the
next one forgets); an error that marks its own line breaks (the mark is lost
where the error becomes text, in the daemon's answer and the records); a
device's message given its form where the error is made (the records would
change).

**A file is written plain, and `--nocolor` turns colour off for one
invocation.** `display.ColorEnabled(mode, theme, to)` decides every line karvi
colours by where it goes (`display.Destination`: a terminal, a regular file, or
elsewhere, a pipe): `auto` colours a terminal unless `NO_COLOR` is set,
`always` a terminal and a pipe, `never` nothing, and a regular file nothing
under any mode. `--nocolor`, a global option before the command word alone,
sets `display.theme = "nocolor"` for the invocation in the options layer, as
`--ansi` sets `output.ansi`: `config show` names it the value's source, `--set`
outranks it, `watch`'s own `--theme` outranks it for the screen, and a site that
locks `display.theme` refuses it (`config_lock_violation`, exit 3). *Why:*
escapes written into a log are read with an editor; `| less -R` keeps its
colour under `always`; an option that sets a key belongs to the options layer.
*Not taken:* `--nocolor` after the command word too (a second place for one
global switch); `--nocolor` above `--set` and a lock; a pipe plain under
`always`; `always` colouring a file ([`docs/EXAMPLES.md`, chapter 56, issue
19](EXAMPLES.md#56-the-credential-helper-2026-10-11)).

**Debug output shows each command once and never a payload.** Debug never
contains passwords, tokens, or device output; it shows each command sent
exactly once, from the plan and never from the device's echo, with a marked
secret redacted. *Why:* operators need to see what was sent while the stream
stays payload-free.

**`--live` shows the session's bytes as they are read, in place of the text
display.** `command`, and `run` and `crun` with `--no-daemon`, given `--live`
write every byte the transport reads from the device to standard output as it
is read (`Session.pump` for both SSH transports, an exec session's settle
loop, telnet's read loop, through `platform.Live`): each device's header when
its session opens, the banner and the setup included, then the footer. A
record leaves karvi's own lines alone (a failed command, a command not sent),
on a line of their own; the records, the job's files, and the audit are
unchanged, and the plan does not carry the option, so its digest is the same.
A run is serial and follows each device in turn: `dispatch.default` is set to
`serial` from `--live` in the lock-aware layer when the configuration says
another mode, a site's lock on the key refusing it as it refuses `--ds`.
Refused beside it (`live_option_conflict`): the display's own options
(`--format jsonl|json`, `--echo`, `--border`, `--noborder`, `--gather`,
`--prefix`); on a run, `--dispatch parallel` or `wave`, the key set so by
`--set`, and a run with no display in the client's process (no `--no-daemon`,
`--dry-run`, `--exercise`, `--follow=false`). The transport hands the view each
secret before writing it, and the view writes its exact value `<removed>`,
found across a read's edge (`platform.SecretFilter`); escape sequences follow
`output.ansi`; an exec command is shown at the prompt `--echo` shows. *Why:*
the text display renders each record once its command completes, so a long
command showed nothing until its end and the setup never; one device at a time
keeps one session's bytes on the screen; display only keeps every record, file,
and digest the same with or without it. *Not taken:* the device's bytes in
`--debug`, which carries no device output; the echo line printed when a command
is sent, which names the command and shows nothing more until it completes; the
bytes beside the text display (each twice); the bytes through the daemon (an
IPC frame of their own, in [`ROADMAP.md`](../ROADMAP.md#later)); `serial` set
whatever the configuration says (a site's lock on `serial` would refuse it).

## 13. The watch screen

**A diffed frame on the alternate screen, karvi's own.** `karvi watch` renders
a frame in memory, diffs it against what the terminal shows, and rewrites only
the changed lines in one write; raw mode makes Ctrl-C a key; no terminal
library is vendored. *Why:* a full rewrite each second flickers; a line is the
unit a scoreboard change moves; quitting must restore the shell.

**The scoreboard names the work, never the command text.** A snapshot carries
the mode, each target's state, the invocation's inputs, the command count and
file name, the collection's counts, the metrics, and whether the daemon ran it.
*Why:* the directory is readable by the whole group while a job's folder is its
operator's; the statements are read in the folder.

**A character that does not show as itself is shown as text.** The rule is Go's
`strconv.IsPrint`, in one function, `termtext.Visible`: a control character
(`\x1b`, `\n`), one that sets the direction of the text (`\u202e`), one that
shows nothing (`\u200b`) and a space that is not the plain one (`\u00a0`) are
written as Go writes them in a quoted string. Every value of a header or a
footer goes through it; the site's own text, in a template or in the timestamp's
pattern, stays as it is written. So a device has one name in every display: its
header, the `--gather` header, the name before each line under `--prefix`,
karvi's lines about a failure or a command not sent, a host-key line, the
password question, `watch` and `job list`. The lines that repeat a command go
through it whole: the `--echo` line, the first line of a `--gather` block, and
the one that `--live` writes for an exec channel. Each is one line; a line break
in the command shows as `\n`. `--live` removes the secrets from its line first,
by their exact bytes. What karvi sends, a device's output, the records, the
job's files and the JSON forms keep the text as it is. *Why:* with a U+202E in
it, a command of a `--cf` file read as a comment in the dry run; a command
pasted from a web page can hold a U+200B or a U+00A0, which a device can refuse
and the dry run did not show; a second device named `rtr1` with a U+200B in it
looked like `rtr1`. *Cost:* the U+00A0 of a French text, the U+200D in an emoji
of two parts and the U+200C of a Persian word show as text too; a `--gather`
header with such a name, copied, does not select that device; a server's command
of several lines is one long line under `--echo`. *Not taken:* the characters
that set the direction alone, which leaves a pasted U+200B hidden; a refusal of
a name that holds such a character, which would refuse a Persian name.

**What another member wrote reaches the terminal as text.** `watch` reads a
`*.json` entry of the scoreboards only when it is a regular file, through one
descriptor that follows no link and waits on no FIFO, and at most 64 MiB of it,
a larger file being a `?` row; a link, a FIFO, or a folder is passed by. Every
string from a snapshot or a file's name, on the screen, in the pane, and in
`--format table`, and every cell of `job list`, is shown by the rule above
(`\x1b`, `\u009b`), as `karvi-audit` shows its cells. *Why:* the scoreboards and
a shared jobs tree are the group's, so one member's file reaches every
colleague's screen: a FIFO would hang it, a link to `/dev/zero` or a sparse file
would grow it without bound, and an escape in a target's name would rewrite the
terminal or set its clipboard.

**`watch` names a job's operator by its scoreboard's owner.** The OPERATOR
column, the `/` filter, the sort and the detail pane take it from the file
system, by the function `job list` uses (`osutil.Owners`), and show the UID where
the user database names none. The name in the file is shown by `--format json`
alone, which prints each snapshot as written. *Why:* every member writes in the
shared folder, so a file could name another person. *Not taken:* a mark on a
file whose name and owner differ.

**Running rows above a rule, finished below it newest first, two lines that
never leave.** Nine columns; running rows pinned between the heading's line and
the rule; only the finished rows scroll; a stale running row is flagged and
muted; the table shrinks column by column as the terminal narrows. Enter opens
a detail pane in the lower third following the selection, which is a job ID
and so survives reorders. *Why:* the running rows always on screen are the
deconfliction the screen exists for; sorting had scrolled the rule off and the
running rows with it.

**The `/` filter is words over five fields; `s` cycles the sort in the header's
order; `S` reverses.** Each term is a case-insensitive substring that must
occur in one of operator, job ID, target, mode, or status; a trailing space
changes nothing. `--filter` and `--sort` are the script forms, refused with
`--format json`. *Why:* one substring matched as typed made `cmd ` hide every
row; the cycle should follow the displayed field order and `S` names the
direction. *Not taken:* field prefixes; a regular expression; a persistent
filter key.

**`job list`'s table is the screen's cells without ACTV, fitted to the
terminal.** The headings, cells, and status colours are `watch`'s, from the same
code; TIME is the job's duration, its start being its ID; MODE the kind;
OPERATOR always. TARGET takes what the other columns leave at the terminal's
width, each name whole while it fits and the rest counted as `+N`; to a pipe or
a file nothing is cut. The rows stand in job-ID order, newest first. An
unfinished job shows `u` in DONE and FAIL (`u/2`) in the warning colour, TIME
blank, and a folder without a summary `u` in MODE and `u/u`; a folder or a day
folder that cannot be read is the screen's invalid row, `?`, its path, or `…`
where the path does not fit. An empty list prints `(no jobs)`; `--format json`
prints an array of the summaries' fields with `path` and `operator` (`{username,
uid}`). *Why:* the screen's words and code, a line that fits its terminal, and
every cell from the summary alone, none naming a count not known. *Not taken:*
the screen's table as it is (it wraps at 80); the end with its date (19 cells);
the order of the start instants (every summary read for an order the ID gives);
a name cut; the running rows above a rule (a folder's unfinished job may be days
dead); the scoreboard's live counts (a second read, gone once pruned); `0/2`,
`?`, or `-` for counts not known (none done claimed, the flag column's mark, a
file not read); the heading alone or nothing for an empty list.

**`karvi-audit`'s table: fixed widths, no TIME.** The columns stand at fixed
widths, one space between them: JOB-ID 16 (a job's or a login's ID), OPERATOR
18, MODE 5 (the kind, `login` among them), EVENT 7, OUTCOME 16, DEVICE 30, then
COMMAND. A cell longer than its column is cut with `…`. At a terminal the line
is cut with `…` so that its last cell stays free, COMMAND cut or not shown at
all; to a pipe or a file nothing cuts it. OPERATOR and DEVICE, heading and
cells, are centred while the width holds the column whole, an odd cell to the
right, and at the column's left when the width cuts into it, so DEVICE is whole
from 99 columns. OPERATOR is `OPERATOR/LOGINUSER` when the event names a login
user, `/LOGINUSER` kept whole and the operator's part cut first. In every cell,
each character that does not show as itself is written as Go writes it in a
quoted string (`\t`, `\n`, `\x1b`, `\u009b`, `\u200b`). *Why:* the job ID holds
the job's start to the second; one rule for every mode, a table read whole or
followed, its first line at once and its memory flat, which widths measured over
the rows cannot give (thirty days' 359,728 rows held before the first line);
OUTCOME at 16 tells the two `not_attempted_*` words apart; DEVICE at 30 shows
the extended hostnames of switches, routers, and servers whole; on a jump box
where operators `sudo` to a shared account the person is the part a review looks
for; a newline in a statement would start a row with no columns, and any local
user can write an entry the trail's terms match, so an escape in any field would
act on the auditor's terminal. *Not taken:* TIME (19 cells); widths measured
over every row, as `job list`'s; a longer cell whole, pushing the rest of its
row; two cells between columns; OUTCOME at 10; DEVICE at 20, which cut them;
`OPERATOR(LOGINUSER)`; the pair cut at its end; the control characters removed.

**`karvi-audit`'s colours go to a terminal and through a pipe, never into a
file.** The headings in the label role, OPERATOR in the accent role, DEVICE in
the target role (bold), and OUTCOME by its word: the success role for
`success`, `complete`, and `exercise`; the warning role for work not done or
cut short, `cancel`, `halt`, `incomplete`, and a command's `not_attempted_*`,
`not_started_*`, and `incomplete_*`; the error role for every other word. The
roles are the dark theme's, as the reader reads no configuration; `--nocolor`
and `NO_COLOR` turn the colour off. *Why:* the roles and the words' colours are
`watch`'s and `job list`'s; a statement not sent is not the failure, which a row
before it in the same job carries in red; a reader of the trail pages it
(`karvi-audit | less -R`), so a pipe keeps the colour, and a file never holds
it. *Not taken:* the colour at a terminal alone (`display.color = auto`'s rule,
the pager plain); `not_attempted_*` red (one failure shown as many); OPERATOR
plain.

## 14. Storage: roots, shared trees, transcripts, and retention

**The private root is the operator's, by username, where the site provisioned
it.** `basedir = "auto"` resolves `/opt/karvi/users/<username>`, then
`/var/lib/karvi/users/<username>`, then `~/.local/share/karvi`; an existing
leaf is taken as it is, a present `users` directory has the leaf created in it
at `0750`, a present but wrong `users` directory hard-fails with no
fall-through, and `users` itself is created only by `sudo karvi setup shared`
or the administrator. The socket and state subtrees are `0700`; the daemon's
socket and state are one operator's. *Why:* a site keeps every operator's
private state under its backups and quotas with one root step and none per
operator; an operator's state is never split between a home fallback and a
root provisioned later. *Not taken:* creating `users` from an operator's run; a
uid leaf; a shared `basedir`; a legacy `~/karvi` candidate.

**The shared trees are the default when they exist.** `sharedroot` (`auto`
consults `/opt/karvi/shared` then `/var/lib/karvi/shared`) holds the three
trees `jobs`, `crun`, and `transcripts`; with the corresponding setting at
`auto` the first root holding a usable tree is the default, a tree that exists
but cannot be used is refused naming the two ways out, and an explicit setting
never asks. `sudo karvi setup shared` creates the layout in the site's group
with the setgid bit and repairs what it made. The plan carries the resolved
root so the daemon writes where the client decided. *Why:* a team keeps one job
tree so an operator reads another's job with the same `job follow` and a lead
finds the shift's work in one place, `job list`; an operator outside the group
is told, not diverted to a private tree. *Not taken:* a silent fall back; a
`[shared]` table; moving a site's old trees.

**The scratch root is the site's; an operator makes only its own folder
in it.** `sudo karvi setup shared` makes `/dev/shm/karvi` and its
`scoreboards` at 3770 and its `capacity` and `capacity/devices` at 2770 in
the operators' group, root's, and writes `/etc/tmpfiles.d/karvi.conf` from
the same list of places, so the boot makes them again on the emptied tmpfs
(`devices` among them, so no operator's first run after a boot owns it). An operator's process
never creates a missing parent: it makes its own `<username>` folder
(0700) inside an existing root, and a missing `scoreboards` or `capacity`
folder inside an existing parent with a setgid parent's bits. A root
that is absent gives the private places under `basedir` without a word;
a folder that exists but is closed to the operator, or one absent that
the operator cannot make in the root, gives them with one warning
naming it. The capacity ledger's files take its root's group modes
(2770 gives 0660), another user's process is a live lease holder, and a
ledger that cannot be read is an error. *Why:* the first operator's run
had created the root at 0700 and closed it to every other, whose
scoreboards and leases fell silently to private places, so the team's
watch showed one operator and the host's cap held per operator; under a
root made right, the ledger's private files refused the second operator's
every device, and the reaper, reading EPERM as death, took every other
operator's live lease; a boot empties `/dev/shm`, so a one-time setup
alone would last until the next. *Not taken:* creating the root from an
operator's run with a group mode (the group is the site's word, given to
setup); a warning on a host without the root (nothing the site made is
wrong there); a packaged tmpfiles file with a fixed group (the site's group
is setup's `--group`); the sticky bit on `capacity` (a member could not
replace a ledger another wrote); a suite-wide rule that an explicit path is
never created (the suites point these keys at folders of their work
directory, whose parent exists).

**No operator's run makes a place `setup shared` makes.** The scratch root,
`/opt/karvi` and `/var/lib/karvi`, their `users` and `shared`, and the trees
under `shared` are the site's, whether a path reaches them by `auto` or
explicitly; inside those that exist an operator's run makes only its own
folders. An explicit path that would need one made is refused before any
device is contacted (`shared_directory_absent`, naming `sudo karvi setup
shared` and the key). One guard, where the scratch, spool, and private chains
make their directories, finds the missing components. *Why:* an explicit
`tempdir`, `spooldir`, or control-path root under an absent `/dev/shm/karvi`
made it at 0700, the operator's, closed to every other until root repaired
it; only the scoreboards and the ledger refused to make a missing parent.
*Not taken:* guarding the scratch root alone (a writable `/opt` would repeat
it); a fallback for such an explicit path (an explicit value replaces its
chain).

**One rule for `~` and a relative path.** In every place key and every file key,
`~` and `~/…` are the operator's home from the password database, `~user` is
refused, and a relative path is taken from the invoking client's working
directory and made absolute. *Why:* a path names one place whichever key holds
it, and a rule per key reads one path several ways: `~` as `$HOME` in one and as
the home in another, a relative path taken from the home, `~` kept as written
without a word, a value that is not absolute failing. *Not taken:* refusing a
relative path (`--cd ./out` uses one); a path relative to the file that sets it
(a `--set` has no file).

**The scoreboards are one place, read where they are written.** `scoreboards`
(`auto`: `/dev/shm/karvi/scoreboards` where the scratch root exists, else
`<basedir>/state/scoreboards`) is where every activity writes its file;
`sessions.shared-capacity-root` takes `auto` by the same shape. `karvi watch`
makes nothing and reads every place of the chain that exists, the shared folder
and the operator's private fallback, one row per job. *Why:* the key is named by
the word the writers, the folders, and `karvi-prune --scoreboards` use, and
takes `auto`, a chain, where a literal path names one place; a `watch` that made
the private root would create state by reading, and one that read one place
would, with the shared folder closed, miss the operator's own jobs written to
the fallback. *Not taken:* `watch` reading the first usable place alone, or the
fallback alone (it loses the team's view).

**Login transcripts record the device stream only.** `--record` writes
`<device>-<HHMMSS>.log` and its metadata side by side in a day folder of
`transcript.root`, exclusively created and bumped together on collision, and
`--record=PATH` into PATH under the device's name (the next entry); the
transcript holds what
the device returned and never operator keystrokes, so a password typed at a
non-echoing prompt is not written. `transcript.format` values other than text
are refused rather than silently falling back. The terminal names the file
before the session and again as its last line, a failed session included,
with one display template each (`display.record.header`,
`display.record.footer`) whose defaults match, `! transcript=<transcript>`,
rendered and colored as every header and footer.
*Why:* the operator declined recording the input stream; a JSON document is
valid only when complete; the header scrolls away in a long session, and
the operator leaving it wants the path where it ends.

**`--record=PATH` records into the operator's folder under the device's
name.** PATH is the folder itself, with no day folder, created with its
parents when absent (`--record=.` is the working directory). A session's
names are `<device>.log` and `<device>.meta.jsonl`; when either is taken both
take the session's start, `<device>-<YYMMDD>-<HHMMSS>`; when either of those
is taken too the login is refused with `transcript_name_taken`, the taken
names stacked, and nothing is written. Each name is created exclusively, so a
file of the operator's in PATH is never changed. A bare `--record` keeps
`transcript.root`'s day folder and `<device>-<HHMMSS>`. *Why:* an operator who
names a folder means that folder, and the device's name is the one looked
for; the day folder serves `karvi-prune`, which walks the transcript trees
alone, and a shared tree holding many sessions a day; a folder without day
folders spans days, so the second name carries the date: with the time
alone, Monday's `router1-184652.log` would refuse a Tuesday session started
at 18:46:52. *Not taken:* the configured layout under PATH (the day folder
and the time in every name, where the operator named the place);
`<device>-<HHMMSS>` as the second name; the session ID as the second name
(never taken, and longer); `.1`, `.2` after the second name (the operator
chose the refusal).

**Terminal text is rendered as the terminal showed it.** One renderer turns a
terminal's bytes into text, for a login's transcript and for the shell's output
and prompts in `command` and `run` on every platform. It holds the line being
written as rows of the terminal's width: text wraps at the width, a carriage
return goes to the row's start, a newline ends the line on its last row and
moves down a row otherwise, a backspace and the cursor's left, right, and column
moves stay in the row, cursor up and down move between the line's rows, erase
in line, erase below, insert character, and delete character apply, the screen
cleared discards the unfinished line (the editor redraws it), and any other
cursor positioning ends the line; a finished line is written whole, its rows
joined. Every other sequence and control is dropped, tabs kept. A transcript is
rendered at the session's end, in the rewrite that removes `script(1)`'s marker
lines and before its digest, its widths taken from `script(1)`'s advanced
timing log (the starting columns and each resize), written into the scratch
and removed after; no raw copy is kept. A timing log that cannot be read leaves
the transcript rendered at the columns the session started with and no resize,
under the notice `transcript_timing_unreadable`. A session killed before its end
keeps its raw bytes and leaves its timing log in the scratch, as it leaves its
`ssh` configuration there, for the next activity's sweep. The limits: a key the
far end does not echo cannot appear,
a full-screen program comes out as its text in the order drawn, and a device
that shows a long line as a scrolled window records the window (runbook row
D16 records IOS XE's). *Why:* the echo of a line editor's keys is backspaces,
erases, cursor moves, and reprinted tails, so deleting the controls records
commands never sent (`echo helo` corrected by two backspaces became `echo
helolo`); bash edits a line longer than the terminal by moving between its
rows, which only the width explains; colours and window titles are no part of
a record. *Not taken:* deleting the sequences; a line model without the width
(it garbled an insert into a wrapped line and doubled the prompt at Ctrl-L); the
operator's keystrokes recorded to rebuild each command (`script --log-in`
writes a password typed at a prompt that does not echo); a raw copy beside the
transcript; a switch to turn rendering off; `TERM=dumb` asked of the server; a
terminal-emulator library.

**The shell's output is rendered at no width.** In `command` and `run` the
renderer reads the shell's stream with no width: nothing wraps, cursor up and
down and an insert do nothing, and cursor right and a column move stop at the
line's end or its 4096th column, whichever is further. Both transports keep
asking the far end for a pty of no size, as `ssh -tt` does from a pipe. *Why:*
karvi writes each command whole, so the far end echoes it as plain text
whatever width it assumes (over a sizeless pty this host's `stty size` read
`0 0`, bash took 80 columns, and a 100-character command came back as one line
with no control inside it); width changes the text only when the far end moves
between a line's wrapped rows, which is interactive editing, a recorded
login's case, whose width the timing log gives; a row without an end gives a
move or an insert nothing to stop at, so nine bytes would open 65,535 cells.
*Not taken:* rendering at 80 (a device set to another width would be read at
the wrong one); asking the far end for 80 or a large width (it changes
what devices print, wide tables and IOS XE's `terminal width`); the width of
karvi's own terminal (a daemon's job has none).

**A record keeps the spaces the far end wrote; a transcript trims every
trailing blank.** The renderer tells a space the far end wrote from a cell
nothing was written to or an erase blanked. A finished line of the shell's
output in a record ends at the last cell written, so a space the device wrote
stays; a finished line of a transcript ends at its last non-blank character.
The unfinished line, where prompts and `--expect` declarations are matched,
keeps its written spaces in both (`Save? [yes/no]: ` as the device wrote it).
*Why:* a record is the device's data, and a configuration's trailing space (an
IOS XE description or banner line) is content a backup must keep, as records
kept it before rendering; a transcript is what the operator saw, and a line
editor that erases with `\b \b` writes spaces nobody sees (executed: `printf
'desc \n'` and `printf 'abc\b \b\n'` give `desc ` and `ab ` under the first
rule, `desc` and `ab` under the second). *Not taken:* one rule for both
(trimming loses a configured space; keeping leaves the erase idiom's spaces in
IOS XE transcripts); recognising the erase idiom (it would misread a device
that writes a backspace and then a space).

**Retention is a helper of its own, walking `YYMMDD` day folders under both
roots.** `karvi-prune` reads no configuration; its eight flags carry the
settings' names (`--basedir`, `--sharedroot`, `--scoreboards`, `--days`,
`--minfree`, `--dry-run`, `--verbose`, `--format text|jsonl`). It walks `jobs`,
`transcripts`, and `state/scoreboards` under every private root of the
invoking operator's that exists (the site's `users/<user>` and the home's), or
as root each site user root, and `jobs`, `transcripts`, and the scoreboards in
the shared places, never `crun`, making nothing;
ownership decides (a run removes what the invoking user owns and passes the
rest by; root removes everything eligible); a removal that fails is one line
and the run goes on; a root that cannot be read is a `failed kind=tree` line and
exit 1, and a folder below it that cannot be read a `skipped` line, the walk
going on; `--days` is one to 999, counted in calendar days, and any other value
a usage error (exit 2); the free-space floor is judged per filesystem. Empty day
folders older than the age are removed by their name's date; an orphan folder
whose summary is not final and a stale non-terminal scoreboard retire by age
alone, never under pressure. The six final statuses are one list. *Why:* the helper
had matched a day-folder layout no writer used, so nothing it walked was ever
pruned; a colleague's folder in a shared tree would otherwise stop a daily run
at the first failure; a tree left unread is work a timer's exit must report; an
age past the arithmetic's range put the cutoff in the future and removed
running jobs; three shapes stood forever. *Not taken:* a `karvi prune`
word; pruning by group membership; touching `crun`.

**The site's unit's writable paths carry the dash and name what the command
touches.** `ReadWritePaths` entries are `-`-prefixed so an absent path does not
fail the unit, and the line names the roots, shared trees, and scoreboard
directory its command walks; a site that gives the unit another path adds it to
the line. *Why:* the shipped line failed every unit on a host lacking one of its
paths; a place the helper walks that is not on the line is a failed line per
item, daily.

**The user units carry no file-system sandbox.** `karvi-prune.service` and
`karvi-crun.service` run with the operator's own view of the files, as the
client does: no `PrivateTmp`, `ProtectSystem`, `ProtectHome`, or
`ReadWritePaths`; `NoNewPrivileges`, the umask, and the limits stay. The service
account's daemon template, a system unit, sets none either, its daemon writing
where its clients read; confinement is the site's prune unit's. *Why:* a user
manager makes a mount namespace only inside an unprivileged user namespace, and
on a host that restricts those (Ubuntu's
`kernel.apparmor_restrict_unprivileged_userns = 1`) AppArmor denies it
`CAP_SYS_ADMIN` and systemd starts the unit unsandboxed without a word; where
the sandbox did apply, a `/tmp` path the client named landed in the daemon's
private `/tmp` and a home path was refused, so one path meant two places. *Not
taken:* keeping the lines and stating the limit (the behaviour differing by
host); a system unit per operator (`User=`), where the divergence stays; an
AppArmor profile granting the executor a user namespace (the host's restriction
weakened for every user manager); `PrivateUsers=`, which asks for the very
namespace denied.

## 15. Configuration and errors

**The registry is the source; everything else is generated.** Every fixed key is
a row of the configuration registry with its kind, default, lock eligibility,
environment name, documentation, and range; `configs/reference.toml`,
`schema/config-schema.json`, and the key table are generated from it and
compared byte for byte by the verifiers. Layers apply in order: files, the
`KARVI__` environment, flags, `--set`. Locks may be declared only by the
auto-discovered global configuration. *Why:* the registry is the operator's view
of what karvi reads, and a row nothing reads misleads.

**An alias is stored as the value it stands for.** One table in the registry
holds a key's other words, `dispatch.order`'s `name` for `sorted`, and
the read stores the value from every layer, so `config show`, the digest, and
every record carry one word for one meaning. *Why:* `name` was kept as written,
one behaviour under two digests.

**The reference configuration is rendered table by table, and it loads.**
`configs/reference.toml` and `karvi config generate` give the top-level keys
first, with no table, then each table once, in the order of its first row in
the registry, with all its rows in registry order, each key under its
documentation. A test loads the rendered reference and holds that every
registry key is read from it, from its own line, at its default. The registry's
rows are written by hand in `configschema/registry_data.go`, and its header
says so. *Why:* the renderer opened a table whenever the table changed in row
order, so `[dispatch]`, `[output]`, and `[display.run]`, whose rows lie apart,
were opened more than once and TOML refused the file, and the top-level keys
after `[config]` were read as `config.basedir` and the rest; the reference had
not loaded since the public tree began, and `generated-clean` compared it with
the generator alone. *Not taken:* reordering the registry (the next row splits
a table again); dotted keys without tables; a suite running `config validate`
on the generated file.

**One example configuration.** `examples/config.toml` is karvi's one example,
with the inventory, credentials, and targets it names beside it; `configs/`
holds the generated reference and the development overlay. A section is active
where its value is karvi's default or the example set needs it, and commented
where it is a shape a site adds; what a guide holds stays in the guide. Every
pointer, `reference.toml`'s, `config generate`'s, and the guides', names it.
*Why:* a second example beside it drifts from karvi (a stale comment, a policy
missing a backend the set uses), and the set's own dry run can stop planning
under it. *Not taken:* a second example pointing at the first; everything active
(a copied example would change what every IOS XE device is sent); the CSV's
rules repeated in the file.

**Every documented range is enforced by one loop.** A row carries `Min`,
`Max`, and `ZeroDisables`; one loop applies them to every bounded row after
the type check, refusing as `config_value_out_of_range` in the row's words.
*Why:* nine of ten out-of-range durations loaded as valid and the readers
disagreed on what an unbounded value meant. *Not taken:* hand-written rules
beside the loop.

**An option that stands for a key is that key's override.** Every command-line
option that stands for one configuration key is applied as an override of the
key in the lock-aware options layer of the invocation's read, so the key's type,
range, cross-key checks, and lock apply to it as to `--set`: `--order`,
`--blind-wait`, `--ssh-host-key-policy`, `--ssh-known-hosts-file`, `--ping` and
`--noping`, `--4` and `--6`, `--of` and `--nof`, `--cd`, `--credenv` and
`--credcsv` (`creds.source`), and `run`'s Dispatch options with them:
`--dispatch` and `--dp`, `--dw`, `--ds` (`dispatch.default`),
`--workers` (`dispatch.parallel-workers`), `--start-width` and `--max-width`
(`dispatch.wave-start-width`, `dispatch.wave-max-width`), the two halts and the
two wave gates (`dispatch.halt-on-error-*`, `dispatch.wave-gate-error-*`), and
`--wave-delay` (`dispatch.wave-gate-timed-delay`). A locked key refuses its
option (`config_lock_violation`), an out-of-range value is the key's own error,
and the planner reads the keys alone. `--address-authority` is not one: it names
a device's authority, above the inventory row, and
`name.default-address-authority` is the default beneath both. *Why:* an option
handed to the planner beside the configuration would pass a site's lock on any
of the nine lock-eligible keys (`--max-width 64` planned under a lock of 8;
`--wave-delay 5m` under a lock of `0s`), and a value the key refuses would be
clamped without a word or reach the plan's validation. *Not taken:* the command
line checking each range itself (a second copy of the registry's ranges, the
locks still passed); clamping with a notice; `--dispatch` outside the rule.

**A locked key takes its macros from the global configuration.** A locked
key's value takes no macro whose winning definition comes from a layer below
the global configuration (the user's file, `--config`, `--set`); such a value
is `config_lock_violation`, naming the macro, where it was set, and the lock.
`%operator%`, built in, is no layer's, so a locked key takes it. *Why:* the
lock is checked on the key written, so a lower layer's macro changed a locked
value without writing the key. *Not taken:* every macro a locked key takes
locked itself (no layer could then set it for an unlocked key).

**A value an option sets is sourced to that option.** The flag layer carries
each value with the option that set it, so a message and `config show` name the
option by its long name where they named `command-line`: `… for
execution.blind-wait at --blind-wait`, `source: --ipv4`; `--fs` implying
`--cd=.` is `--fs`, `--dp`, `--dw`, and `--ds` are `--dispatch` (the parser
hands the option stood for), and `--continue-device-on-error`, which writes
`execution.halt-device-on-command-error`, names itself. An error is reported
against the key whose value failed: an unknown zone is `timezone`'s, at its
source (`--timezone`, a file's line, the environment), where the timestamp
formatter's check had reported it against `display.timestamp`. *Why:* one
source, `command-line`, stood for 21 options, so a lock's refusal of
`--continue-device-on-error` named a key the operator never typed and nothing
they did; `--set` and the files already named themselves. *Not taken:* a second
map of option names beside the values; each message in the option's own words
(the range and the lock are the key's); both sides of a cross-key check; `--dp`
naming itself.

**Every invocation says its load's warnings, once.** A load's warnings (an
`@include?` file missing, a `KARVI__` variable ignored under
`config.reject-unknown-env = false`) are said at the invocation's one read (a
stream's at its start), through the sink the command line gives it: `warning:
…` lines on standard error, in the warning colour at a terminal, under any
format and under `--quiet`, changing no exit status.
`config validate` keeps its report (`warnings: N`, the JSON array) on standard
output. A recorded login's wrapper says them and its child does not; `daemon
serve` logs its own load's as `level=WARN msg="configuration warning"` lines in
`daemon.log` at its start; `--help` and tab completion say nothing. *Why:* a
`run` or `command` alone said them, so an override karvi ignored went unsaid by
every other command, the daemon's own load included. *Not taken:* printing at
each load (a warning said three times); one print per command placed by hand
(the pattern that left ten commands silent); `--quiet` suppressing them; a
machine format carrying them in its document ([`docs/EXAMPLES.md`, chapter
51](EXAMPLES.md#51-every-invocation-says-its-configurations-warnings-2026-10-10);
the one read, [chapter
52](EXAMPLES.md#52-one-read-of-the-configuration-per-invocation-2026-10-10)).

**One read of the configuration per invocation.** Each process an invocation
starts reads its configuration once, the files, the environment, and all of
its options together (`app.ReadConfig`), and every stage of the process takes
that snapshot (`CommonOptions.Config` and `Operator`): one digest in every
record and audit event of the invocation, a `crun`'s hook the one its job's
configuration named. A `stream` reads its files and environment once as it
starts (`configload.Read`), refused there when they do not load, and makes each
job's snapshot from that reading with the job's option lines and its `--set`;
an edit reaches the next stream, or the jobs after a `--restart`, which reads
again as the start does, not the next job. A recorded login's wrapper
and child read once each; `daemon serve` reads at its start, and a job through
a daemon runs under its client's read, carried in the plan. The read sits after
every refusal that needs no configuration (the options' forms and conflicts,
the commands file and its declarations, a job ID's form) and before the target
files and every stage, so a mistake on the command line is said first, with
`--tf` or without. The daemon's runtime is resolved once from the read; the dry
run's report gives the read as `client_config_ns`. A load finds a key through
an index built once (`configschema.Lookup`). *Why:* a run through a daemon
loaded three times and `crun` four, under different sets of options, and the
hook read the configuration after its job had ended, so an edit during the job
ran another hook under another digest; and each lookup copied the whole
registry, 98% of a load's allocation. *Not taken:* the hook alone given the
run's snapshot (the habit kept); a stream reading once per job (one invocation
under two configurations); the recorded login's wrapper handing its read to the
child (a channel for a window of milliseconds) ([`docs/EXAMPLES.md`, chapter
52](EXAMPLES.md#52-one-read-of-the-configuration-per-invocation-2026-10-10)).

**Every distinct error cause has its own stable code, and the registry is
enforced.** Two causes never share a code, a code is never reused, a retired
code stays with a named successor, and a fallback code is registered as
unclassified. `internal/errorcodes` holds every code with kind, status,
category, exit, and cause; [`docs/ERROR-CODES.md`](ERROR-CODES.md) is generated
from it; a test parses every Go file and fails when a code is emitted but not
registered or registered but not emitted; another fails on a new uncoded error.
Process exits come from the registry. *Why:* the catalogue and the source had
drifted, and nothing prevented two causes sharing a code; a table generated from
one registry cannot drift from behaviour. *Not taken:* a hand-maintained table.

**A message names its subject, the fault, and the fix, in few words.** An
error or warning message karvi writes for the operator does not repeat its
code, which leads the line; names its subject by its value (the key, the path,
the device); keeps no word that adds nothing; leaves the reason and the
background to the code's description in
[`docs/ERROR-CODES.md`](ERROR-CODES.md); puts a remedy last, after `; `, as
the operator would type it; leaves its quoting as it was; and stacks values to
compare one over the other on lines of their own, two spaces in. The review of
every message applies it longest first, a list ranked from the source's
literals ([EXAMPLES, chapter
69](EXAMPLES.md#69-the-six-longest-messages-shorter-2026-10-18)). *Why:* a
refusal is read at a terminal in the middle of work, and a message of 250
characters over three lines hides the value it names; the description says the
reason once, for every occurrence. *Not taken:* the causes kept in the message
beside the description; a remedy written as prose.

**Schema counters are independent and never reused.** Each serialized
contract (configuration, command record, scoreboard, audit, job, daemon IPC,
registry, execution plan, credential package, plan report) keeps its own
counter below 100 until 1.0, when every counter resets to 100; `karvi version`
reports the configuration's, the registry's, the command record's, the
scoreboard's, the audit's, the job's, and the daemon IPC's. *Why:* released
daemons are identified by IPC schema, so reusing a low number would collide
with a released protocol.

**A counter is written once.** Each schema's counter is a constant of the
package that owns the schema, and `karvi version` reads it there. A schema
file's `schema_version` holds it too, since JSON cannot read Go, and the tests
that check karvi's records against the file fail where the two differ. Nothing
else names it: a schema file's title and `$id` carry no number, the living
documents point at `karvi version`, and the verifiers pin none,
`verify-shipped.sh` comparing the shipped executable's counters with
`release/release-manifest.json`, the release's one record of them. History,
the CHANGELOG, EXAMPLES, and a release's evidence, keeps the numbers it
recorded. *Why:* every copy that nothing checked drifted: four schema files'
titles, the audit's man page, and README's and BUILD-HOWTO's lists.

**The release's number is written once**, in `VERSION` at the tree's root. The
root package `karvi` embeds the file at compile time and `buildinfo.Version`
reads it there, so `go build`, `go test`, and `make build` report the same
number; the scripts read the file; and the verifiers check the executable's
version and the manifest's against it, naming none. A release changes
`VERSION`, the CHANGELOG, and `CHECKSUMS.sha256`. *Why:* the number was moved
by hand in five places at each release, one of them read by nothing.

## 16. Build, verification, and release

**One shape of the source, one build, vendored.** The native transport is
compiled into every executable with no build tag; `vendor/` is part of the
tree so a build host needs no network; `make build` from the vendored tree is
the release. *Why:* a tag-gated preview shape rotted unless something compiled
it and once shipped the wrong executable.

**Verification runs the battery once per bytes.** The release verifier builds
from source and runs the tests, the race detector, and every suite; the bundle
verifier checks the shipped executables as bytes (checksums, counters,
transports, help, an unknown key) and then the same battery from the vendored
tree. The suites are one list, run in lanes beside the Go runs; each keeps
its own work directory, socket, and scoreboards, off the host's shared
places. *Why:* the proof that two trees hold the same bytes is stronger than
running the same tests on both; the list cannot drift between verifiers.

**A release is a source bundle and a Debian package, with one checksum file,
`SHA256SUMS`, and its signature.** The bundle is packaged twice for byte
reproducibility and verified from its own archive with its own verifier. The
release tools build the package twice from the verified bundle, to the same
bytes, and check it with `scripts/check-deb.sh`. The release tree is clean at
the tag: nothing untracked or ignored except `bin/`, and no empty directory.
`bin/` holds exactly the files and links that `make build tools-build` writes.
The tools refuse otherwise. The tag is `karvi-vX.Y.Z` and `main` moves only to
a tagged commit. *Why:* the bundle is packaged from the tree as it stands;
every release is installed as new from its package or its bundle. The
archive's own verification is the claim a site repeats. The package built from
that archive shows that the published bundle yields the published package.
*Not taken:* a cumulative patch beside the bundle (no site built from one, and
the diff between two tags is one command).

**A release's changes stand under three topics and its numbers in a table.** A
CHANGELOG block files each entry under New features, Bugs fixed, or Breaking
changes, the three always there and "None." under one with no entry, and under
Other notes, when there is one, a change that reaches no site: the suites' and
the tests' own, and the build's tooling. A fix to what ships or a site runs
(karvi, its helpers, the package, the bundle and its verifiers, the man pages)
is a bug fixed. No paragraph sums the block up, no entry is marked "Breaking:",
no block calls the release minor, and none repeats the daemon's drain after an
upgrade, the same at every release: the headings sort the entries, the version
number tells a patch from a minor or a major release, and a change to the drain
is itself an entry. The numbers stand in a table, a row per value, the previous
release's beside this one's: Go, each module `go.mod` requires, each schema
counter, and the lines of Go and of the other programs outside `vendor/`. The
CHANGELOG's table holds what moved and the two counts, then "Every other value
is X's."; the release notes and `release/BUILD-RESULT.md`, written fresh at
each release, hold every row, a moved version or counter bold and the counts
never, and the notes take the same three topics, Other notes when there is one,
then the table and the assets. A module one release lacks is "—" there, in the
release that adds or drops it alone. `tools/release-numbers` prints both
tables, this release's values from the working tree and the previous release's
from its tag, and `-check` compares the CHANGELOG's block, BUILD-RESULT's
table, the manifest's numbers, and the notes draft's table with them before the
release's second commit; a difference stops the release. *Why:* a lead that
carried the numbers in its sentences buried what the release does among values
a reader compares, each typed at the release and checked by nothing but the
manifest's counters; a row reads a move across, and a table printed from the
owners and checked cannot drift. *Not taken:* the moved values alone in every
document (the full set then shown nowhere, `karvi version` reporting only some
of the counters); the previous release's column read from its manifest (it
lacks the metrics and inventory counters and the Other count); the tool writing
the tables into the documents between markers (a tool editing prose, where the
check makes a wrong paste loud); the past blocks rewritten (they stay as
published).

**Suites and tests keep off the host.** Every suite sets its trust store,
base directory, spool directory, scoreboard directory, and `sharedroot none`
under its own work directory; every test binary that reaches the shared-tree
resolver isolates it, with a scratch root of its own made under `/tmp`, never
`TMPDIR`, so a socket in it stays within the path limit at the release's
145-byte `TMPDIR`; a must-not-appear check stops the script. A suite looks
for, and ends, only processes it started: by a PID or process group it
recorded, or by a pattern holding its own work directory, never by a pattern
another process on the host can match. *Why:* fifteen scripts once enrolled
into the operator's real trust store, and a verifier run left job folders in a
site's shared tree; a root under `TMPDIR` failed twenty socket tests at the
0.26.0 release; a check matching `sleep 20` across the host failed the 0.31.0
bundle's verifier, and its `pkill` ended every match.

**A build is stamped with its version and its commit.** `make build` stamps
the commit `git describe --always --dirty` names in a git checkout's root
(`.git` there), and `development` elsewhere: the one default, which `COMMIT`
on the command line or in the environment outranks, and `make html`'s footers
take the same. A release passes `COMMIT=source-release-vVERSION`, and `make
build tools-build COMMIT=source-release-v$(cat VERSION)` reproduces its bytes. No build
time is stamped. `verify-shipped.sh` and `verify-release.sh` check that `karvi
version` names a build of 20 characters, and `verify-release.sh` tests the
package's `karvi-sysutil`, template unit, and maintainer scripts as root in an
Ubuntu container under Docker (`scripts/sysutil-smoke-test.sh`). *Why:* the
build time was the one value a rebuild had to be told from outside the tree;
nothing compared it; a dev build's said 1970 and made every build another; a
release without its Go build ID, whose daemon would refuse to start, is found
in seconds. *Not taken:* the dates derived from the CHANGELOG's heading or the
commit; the release's commit derived from the heading (a modified tree would
claim the release); the tag's name (the bundle has no `.git`).

**A man page is roff written by hand, its SYNOPSIS and OPTIONS generated.**
`packaging/man/karvi-prune.8` and `packaging/man/karvi-audit.1` are each one
committed file; between the comment lines `.\" BEGIN GENERATED SYNOPSIS:
tools/mangen from internal/prune; edit there` (`internal/auditview` for the
reader) and `.\" END GENERATED SYNOPSIS`, and the same pair for OPTIONS,
`tools/mangen` writes the synopsis from the executable's `flagspec.Spec`, a
flag spelled as the help spells it (by its one letter where it has one, `...`
after a repeatable one), and one entry per flag from its flag set (both
spellings, the placeholder, the usage string, and the default, roff escaped:
`-` as `\-`, `\` as `\e`, a leading `.` or `'` behind `\&`) and leaves every
other byte as it was, refusing a page with a pair missing, doubled, or out of
order. `make
generate` rewrites it in place; `make generated-clean` and the bundle verifier
regenerate into a temporary file and compare. A Go test runs `groff -man -ww
-z` on the page and fails on a warning, skipping without groff; the debian
rules install `karvi-prune.8` to `/usr/share/man/man8/` and `karvi-audit.1` to
`/usr/share/man/man1/`, gzipped by `dh_compress`. *Why:*
the flags are defined once and the page cannot drift from them, as the
registry's reference cannot; the prose is not in any definition. *Not taken:*
a `.8.in` template beside a generated `.8`; a Markdown-to-roff converter (a
vendored dependency, left to the HTML documents); generating the whole page.

**The helper's value names and flag order are defined once.** `internal/prune`'s
`flagspec.Spec` holds each flag's completion words, whether it takes a path,
and, for a value that is neither, its name (`days` `N`, `minfree` `PERCENT`);
the placeholder is the words joined with `|` and `|PATH`, or the name, none for
a switch; and its `Order` is the synopsis's order. The synopsis (`Usage`, its
line pinned by a test), `-h` (`Help`, double dash, the placeholder, the usage
string, an unquoted default; in place of Go's `PrintDefaults`), the man page's
OPTIONS, and Tab all read them, through `internal/flagspec`; tests hold the
order and the table to the defined flags. *Why:* a synopsis written by hand and
Go's `-h` drawn from the flag set say different things (`auto|PATH`, `N`, and
`PERCENT` against `string`, `int`, and `float` with one dash), and a page
generated from the flag set alone would say the latter. *Not taken:* Go's
backquoted value names in the usage strings; parsing the hand-written synopsis;
alphabetical order.

**The page is the terminal reference; the guide stays the guide.**
`karvi-prune.8` states in full what an operator needs at the shell: NAME,
SYNOPSIS, DESCRIPTION (what goes and never goes, no configuration read, the
ownership rule, a failure as a line), OPTIONS, WHAT GOES (the six kinds and the
pressure floor), WHERE IT LOOKS (as an operator and as root), OUTPUT (the event
words, the kept reasons, the summary, jsonl), EXIT STATUS, FILES, EXAMPLES, and
SEE ALSO; [`docs/PRUNE.md`](PRUNE.md) keeps the same facts with the reasons and
the schedules, and says the page restates the rules, the report, and the exits,
so a change to the helper changes both. No test holds the page to the helper's
words, which are literals with no list. *Why:* an installed host has the page
and not the guide; GitHub renders the guide and not the page. *Not taken:* the
page pointing to the guide for the rules; the guide pointing to the page; a list
of the helper's words for a test.

**A man page names no version and no date.** The header is `.TH KARVI-PRUNE 8 ""
"karvi"` (and `.TH KARVI 1 "" "karvi"`, `.TH KARVI-ASKPASS 1 "" "karvi"` after
it): the date empty, the source `karvi`, groff supplying the manual's name; no
hand, generator, or install step writes either, and the installed package and
`karvi version` identify the release. *Why:* a version in a living page is
wrong from the day after its release until it is edited. *Not taken:* the
version and date edited at each release; a build step stamping them (no
release date exists in the packaging until it has a `debian/changelog`).

**karvi's manual is a page per help text.** The parser table's help texts are
the page set: `karvi.1` from the top help (the command words, the global
options, the abbreviation rule) and `karvi-WORD.1` from each command word's
help (`karvi-login.1`, `karvi-command.1`, `karvi-run.1`, `karvi-crun.1`,
`karvi-stream.1`, `karvi-daemon.1`, `karvi-job.1`, `karvi-config.1`,
`karvi-ssh.1`, `karvi-setup.1`, `karvi-watch.1`, `karvi-version.1`), all in
section 1, each the terminal reference for its word; an alias has no page.
`man karvi WORD` reaches a word's page through man-db's joining of the words,
as `man karvi-WORD` does.
*Why:* each help text is one page, so a page is the unit the help already has
and a new word without a page is found; one page would print the target-input,
platform, and transport blocks that `login`, `command`, `run`, and `crun` share
once per word, or need a structure the help texts do not have. *Not taken:* one
page for every word; pages for the large words alone with the small ones in
`karvi.1`; `karvi-setup` in section 8 (it is a word of `/usr/bin/karvi`, where
`karvi-prune` is a program of its own run by root's timer); a page per alias.

**A word's page generates its SYNOPSIS and DESCRIPTION from its help text.**
Each of karvi's pages has two generated regions, both from the one help text
its word prints: the SYNOPSIS, the Usage lines one invocation to a line with
their action words in bold (the words the terminal layout colours), the rest as
written; and the DESCRIPTION, the help's body after the Usage block laid out by
the help's own line classes (`internal/helplayout`: a heading as a subsection,
an entry as a tagged paragraph with its option words in bold and its
description refilled, a prose run as a paragraph), the words byte for byte and
the line breaks groff's. The top help's title line is NAME's, written by hand,
as is everything outside the two regions. *Why:* six of the twelve help texts
(config, daemon, job, setup, version, watch) have no option entries and carry
their options in the Usage lines and the prose, and the others hold rules in
prose between their entries (the GLOB syntax, the `\r` rule), so the help is the
unit, not its entries; one classifier serves the terminal and the page, so they
cannot read a line differently. *Not taken:* an OPTIONS region from the entries
alone (empty on six pages, the prose rules lost); generating the whole page; a
hand-written DESCRIPTION with OPTIONS generated on the pages with entries alone.

**The generator reaches the help through one accessor and one renderer.**
`internal/cli` exports `HelpPages()`, the parser table's help texts in its order
as `{Word, Text}`: the top help first (Word empty), then each visible top-level
word with its `help()` (a subcommand shares its word's text), the constants
staying unexported, so the table is the page set. `internal/helplayout` renders
a help text to roff (`Roff`: the SYNOPSIS and DESCRIPTION bodies) with the
classifier its terminal layout uses, and holds the one roff escape (`\` as `\e`,
`-` as `\-`, a leading `.` or `'` behind `\&`), which the prune regions use too.
`tools/mangen` works from a page table, each page with its path, its marker
source, and its regions: `karvi-prune.8` from `internal/prune` as before,
`karvi-audit.1` from `internal/auditview`, and
`karvi.1` and `karvi-WORD.1` from `HelpPages()` with the markers `.\" BEGIN
GENERATED SYNOPSIS: tools/mangen from internal/cli; edit there` and
`DESCRIPTION`; a word without its page file is refused, naming the file; `-dir
DIR` writes every generated page into DIR for `make generated-clean` and the
bundle verifier to compare, and without it the pages are rewritten in place.
`karvi-askpass.1` is outside the table. *Why:* the help texts and the classifier
are unexported, and a new word becomes a new page with no list to keep by hand.
*Not taken:* exporting the twelve constants (a list in the generator kept by
hand); the generator as a test inside `internal/cli` (a test that changes the
tree); reading a built executable's `--help` (a build first, and the terminal
layout and the configuration's colour between the text and the page); prune's
page rebuilt from its help text (a page already agreed).

**`karvi.1` states what the words share; a word's page adds only what its help
does not state.** `karvi.1` writes by hand, around its generated regions, an
opening paragraph and CONFIGURATION (the global files `/etc/karvi/config.toml`
then `/opt/karvi/config.toml`, the only place locks are declared; `--config`,
`KARVI__SECTION__KEY`, and `--set`; `config show --explain`), VALUES (DURATION:
a number and its unit, `h`, `m`, `s`, `ms`, `us`, `ns`, such as `500ms`, `45s`,
or `5m`, the parts combinable, `1h30m`, a bare number or `d` refused, each key's
range applying; N: a whole number whose 0 each option defines), ENVIRONMENT,
FILES, EXIT STATUS, and SEE ALSO. The top help gains one sentence: an option
that names a configuration key sets it through the lock-aware layer, and a lock
refuses it; the key-backed entries name their key in parentheses. Each word's
page has NAME, its two generated regions, the hand sections whose facts its help
does not state, and SEE ALSO naming `karvi(1)`, to which it refers for the exit
statuses; it restates the facts of its guide's section, and that section says
so, as [`docs/PRUNE.md`](PRUNE.md) does. `karvi-run.1` has a DISPATCH section:
the modes, the auto start width `min(64, max(16, 4*CPUs))` and ceiling `min(256,
max(32, 8*CPUs))` with their values on 4, 8, and 32 logical CPUs (16 to 32, 32
to 64, 64 to 256), the ceiling's formula being the host's cap
`dispatch.server-max-inflight` at 0 (one wave job at its ceiling can fill the
cap alone; workers past it wait for a lease), the halts as built and the gates,
and the delay; `karvi-crun.1` refers to it. The per-word sections, drafted
against the build with their claims executed: run DISPATCH, OUTPUT, REHEARSAL,
EXAMPLES; command OUTPUT, EXAMPLES; crun COLLECTION, EXAMPLES; login
TRANSCRIPTS, HOST KEYS; stream and job EXAMPLES; daemon, config, setup, and
watch FILES; version nothing more. *Why:* six options in four words take a
duration through one parser rule; the configuration's files, layers, locks,
environment, and exit statuses are the same for every word and stated in no
help; an installed host has the pages and not the guides. *Not taken:* the
shared sections on every word's page; the duration's form in each DURATION
entry; tables of widths in the help; the word pages pointing to the guides;
pages for the guides' other material (the spool, the shared trees in full, the
error codes).

**Each exit status is defined once, with its meaning.** `internal/exitcode`
holds the statuses as one ordered list of code, name, and a one-line meaning;
`ExitName` reads it, and a test holds every constant to exactly one entry.
`karvi.1`'s EXIT STATUS is a third generated region, one entry per status (the
number, the name the records and the audit carry, the meaning), with the choice
of exit written by hand above it: configuration loading exits 2, or 3 for a
lock, whatever the cause; a `run` exits 101 when any device failed or did not
start, even every device; another word takes its first failure's status (107 to
110); and when more than one applies, 111, then 106, 113, 114, 102, 103,
104, 105. `tools/errorcodegen` writes the same list as the "Exit statuses"
section of [`docs/ERROR-CODES.md`](ERROR-CODES.md), before the code tables.
*Why:* the 24 statuses had names and no meaning anywhere, while the error
registry said which code sets which exit, so an operator holding an exit had no
page to read it in. *Not taken:* the meanings written by hand in the page; the
precedence generated (it is `determineExit`'s code, and the paragraph is checked
by execution); renaming `ExitPartialFailure` for a run in which every device
failed (the names are in the records; the meaning says one or more).

**A helper without flags has a page written by hand alone.**
`packaging/man/karvi-askpass.1` (`.TH KARVI-ASKPASS 1 "" "karvi"`, `.nh`, `AD
l`) states what the helper is, that `ssh` runs it and an operator does not, how
karvi finds it, its environment, its security, its exits, and its socket; no
region is generated, and `tools/mangen` does not read it. The groff lint covers
every page in `packaging/man/`, and the debian rules install it to
`/usr/share/man/man1/`. The executable is unchanged: started without its
environment it prints nothing and exits 2, as OpenSSH needs of a helper. *Why:*
an administrator who meets the executable learns from the page what it is. *Not
taken:* a `--help` on the helper.

**The documentation cross-references by relative links.** The documentation is
every Markdown file the tree tracks outside `vendor/` (the root's, `docs/`,
`examples/README.md`, and `release/`). A document named in another's prose is
a relative link, its code span the link's text
(`` [`docs/OPERATIONS.md`](OPERATIONS.md) `` from `docs/`); a name with a
section (a quoted heading, "section N", "§N") links to that heading, the
qualifier inside the link; a numbered section or chapter of a document links
to its heading. The anchor is the heading's id as GitHub derives it. Left as
text: names in fenced code, a document naming itself without a section, a
manual page's section, and what the tree does not hold (the archived
specification and records). *Why:* a reader follows a reference where it is
made, on GitHub and in the HTML alike, and one form serves both. *Not taken:*
links added by the converter alone (GitHub's reader would not have them);
every key and error code linked to its entry (a wider pass, not made).

**The documents' prose wraps at 80 columns.** A paragraph or list item is
wrapped to 80, its list indentation kept, a link's target never broken, and no
line begun with a word Markdown would read as a block's opening. Code, tables,
HTML, and headings are not wrapped, and a link longer than the line stands on
its own. ERROR-CODES' prose is wrapped in its generator. *Why:* the documents
are read in a terminal and an editor as well as rendered, and a rewrap must
leave the rendering as it was. *Not taken:* a gate on the width.

**The documentation as HTML is a build product beside the tree.**
`tools/md-to-html` (`make html`) converts every Markdown file of the tree with
goldmark, vendored for the tool alone, in GitHub's dialect; no executable
contains it. Its table names each document once with its group and a line, and
it refuses a tree whose Markdown files are not the table's. The output is the
tree's parent's `html/` (`HTMLDIR`), never the tree: a page per document at the
tree's path with `.html`, `index.html` (the README's image and opening
paragraph, then the documents by group), `images/` as the tree's, and one
stylesheet. The latest release's site is published on GitHub Pages,
<https://robert-patrick-texas.github.io/karvi/>, from the branch `gh-pages`,
which holds the site `make html` builds at the release's tag and `.nojekyll`
alone: `release-tools/pages.sh` commits it there at each release, and Pages
serves the branch as it is. *Why:* the documents read in a browser on any host,
and the package can install them; a site's readers have the released bundle, so
the published site is the release's. *Not taken:* pandoc (not a Go build
dependency); a converter written here; the HTML committed to the tree's
branches; the README as the index; a GitHub Actions workflow building the site
(a file on `main`, which moves only at a release, and Go on GitHub's runners);
the development line's site published (features the release has not).

**Headings take GitHub's ids, from their rendered text.** The converter sets
each heading's id itself: the text as it reads, lowercased, every character but
a letter, digit, mark, hyphen, underscore, or space removed, each space a
hyphen, a repeat numbered as GitHub numbers it. A test pins the rule to the ids
GitHub's API gave a table of awkward headings. *Why:* a link written for GitHub
reaches the same heading in the HTML; goldmark's own ids, made from the source
line, turn an underscore into a hyphen.

**The site is relative and needs nothing outside itself.** Every link and image
between its files is a relative path, a document's link names its page (`.md`
made `.html`), the tree's image is a file of the site, and no document page
loads a script, a font, or anything from the network. Every directory below the
root holds an `index.html` that sends the browser to the parent's `index.html`
(a refresh and one line of script, both relative) over a blank body marked
`noindex`. The parent's page and not the bare directory, so a copy opened from
the disk reaches a page too. The left column holds the groups and every
document, the current page's sections under it; a narrow screen folds the same
links into "Documents" above the page. Under the name the column links the
repository on GitHub, the one link out of the site, which a copy read offline
does without. *Why:* the directory can be copied anywhere and read offline, a
server shows a reader of a directory a page, never a listing or an error, and
a reader of the published site reaches the source, the releases, and the
issues in one step. *Not taken:* syntax highlighting (a second module);
a stylesheet in every page; a search box.

**The site is replaced whole, and only when it is the tool's.** The tool writes
the site beside `html/`, checks it there, and renames it into place, the old
one renamed aside and removed; `html/` is replaced when it is missing, empty, or
carries the tool's `.md-to-html` file, and any other directory, a symbolic
link, or a failed build or check leaves it as it was. *Why:* `html/` is always
one whole build, and a directory the tool did not make is never removed; what
it removes is made again by `make html`.

**Every link of the site resolves, or nothing is published.** Before the swap
the tool reads every page it wrote, the index and the column included: a
relative link must name a file of the site and its anchor an id on that page;
an absolute path or another scheme is refused; http, https, and mailto are not
fetched; an id given twice is reported. The same conversion runs in `go test`,
so a document edit that breaks a link fails the tests. *Why:* a reader never
meets a dead link, and the tool's own rewriting is checked with the documents.
*Not taken:* a check of the Markdown alone; fetching external links.

**The licence is one document, `LICENSE.md`.** The MIT text is the tree's
`LICENSE.md`, its first line the heading `# MIT License` that titles its page,
the rest the text unchanged; README's License section links to it and
[`NOTICE.md`](../NOTICE.md) names it. *Why:* the site carries the licence like
any document, GitHub reads `LICENSE.md` as the repository's licence, and one
copy cannot drift from another. *Not taken:* a plain-text `LICENSE` beside it;
a converter exception for a file without a heading.

**One document indexes every place karvi uses.** [`docs/FILES.md`](FILES.md)
lists each directory and file karvi reads or writes, in shared and in
individual mode, with its mode, owner, group, writer, and purpose, and states
how each place is chosen: the shared candidate first, a missing one passed by,
an unusable one refused for the private root and the trees and passed by with a
warning for the scratch root's folders. Its modes and owners are a run's, on a
host with two operators, and change with the code that makes them. *Why:* an
operator looks a path up; the guides explain how to operate and named the
places piecemeal. *Not taken:* a section of the operations guide; the table
written from the code alone, which cannot show inherited setgid bits or which
writer owns a rewritten file.

## 17. What this document is not

It is not the operator's how ([`docs/OPERATIONS.md`](OPERATIONS.md) and the
guides), not the structure ([`docs/ARCHITECTURE.md`](ARCHITECTURE.md)), and not
the record of what changed when ([`CHANGELOG.md`](../CHANGELOG.md)). The
requirement identifiers, decision numbers, and worked sessions behind these
entries are in the operator's private archive; a reader who needs a rule's
evidence finds it in the code and its tests, which are the reference.
