# karvi worked examples

Each chapter records one design session as it was executed against the tree:
what it gains, the rule that was settled, the executed example, what was not
taken, and what it leaves for later. A decision the session settles is also an
entry in [`docs/DESIGN.md`](DESIGN.md), which states the settled decisions of
the whole program. The chapters written before the tree was prepared for public
release are kept, with the decision records they cite, in the operator's private
archive; this file starts where that preparation stands.

## 1. The public-repository preparation (2026-09-30)

The tree was built as a private effort from a specification and a series of
decision records, with a worked-examples document that recorded every design
session and a hand-off for every session of work. To publish it, the operator
chose to keep that past whole in a private archive and to carry forward only
what a reader of the code needs: the program, its tests, the operator guides,
and one document that says why karvi does what it does.

**What it gains.** A public reader meets a tree that stands on its own. No
document points at a specification that is not there, no comment cites a
decision record a reader cannot open, and no hand-off written for the next
session of a private effort sits under `docs/`. The history that was the
effort's own is kept, privately and whole, with a bare mirror of the
repository as it stood before each step, so nothing is lost and nothing
irrelevant is published.

**The steps, in order.**

1. **The cumulative patch stream retired.** Every release had shipped a
   source patch beside its bundle, qualified by re-applying it to the
   previous release's bundle. No site built from a patch, every release was
   installed as new, and between two public tags the diff is one `git diff`;
   the release tools ship the bundle, its checksum, and an aggregate
   checksum file, and refuse a release tree that holds anything git does not
   track (the one thing the patch's check had proved).
2. **The specification frozen and archived.** The specification, its earlier
   revisions, the removed-content log, the traceability and status documents
   that mapped the tree to it, and the tool that checked them left the tree;
   the code and its tests are the reference for what karvi does.
3. **The hand-offs archived.** Every session hand-off and the start prompt,
   written for one operator and one assistant.
4. **The design distilled.** [`docs/DESIGN.md`](DESIGN.md): the settled
   decisions in present tense, each as the rule, the reason, and the
   alternatives not taken, organised by area, drawn from the seventeen decision
   records and the worked-examples chapters through parallel extraction of the
   settled rules and a check of the doubtful ones against the code.
5. **The citations swept.** Every pointer at the archived documents, the
   specification's identifiers, the records' sections, the release gates,
   the session dates, and the hand-offs removed from the living tree, about
   1,200 sites in 392 files, facts kept, release identifiers kept, code and
   every compared string unchanged; verified by the full battery on a lab
   build.
6. **The records archived.** The seventeen decision records, the
   worked-examples document of thirty-four chapters, and the release-gate
   list left the tree, their archive copies checked byte for byte first;
   this file begins.

**The rules from here.** Archive first, then remove: a bare mirror of the
repository is refreshed after every commit, and a file about to leave the tree
is copied into the archive before its removal. A removal is recorded in the
chapter that makes it, with the commit before, and the archive's git history
holds the bytes; there is no running removal log in the tree. The specification
is frozen: no revision follows it, no requirement number is minted, and a design
decision is an entry in [`docs/DESIGN.md`](DESIGN.md) with its worked example
here. Verification is proportionate to what a change touches: grep checks for
documents, gofmt and vet and build for comments, `go test ./...` for code, and
the full battery of tests and suites at the boundary of a body of work or for a
change of behaviour.

**Executed.** The check that the archive holds what leaves, then the
removal, then the pointer sweep over what remains:

```text
$ for f in docs/ADR-*.md; do cmp -s "$f" "$ARCHIVE/docs-decisions/$(basename $f)" || echo "DIFFERS $f"; done
$ cmp docs/EXAMPLES.md "$ARCHIVE/EXAMPLES.md" && cmp docs/NEXT-RELEASE-GATES.md "$ARCHIVE/NEXT-RELEASE-GATES.md" && echo identical
identical
$ git rm -q docs/ADR-*.md docs/EXAMPLES.md docs/NEXT-RELEASE-GATES.md
$ git grep -cE 'EXAMPLES|ADR-0[0-9]{3}|NEXT-RELEASE-GATES' -- . ':!vendor' ':!CHANGELOG.md' ':!NEXT-RELEASE-NOTES.md' ':!release/' ':!BUILD-RESULT.md' ':!release-manifest.json' ':!docs/EXAMPLES.md' | wc -l
0
```

**Not taken.** Carrying the decision records frozen under `docs/` (14,000
lines of past pointing into an archive the reader cannot open). Carrying the
old worked-examples document (its chapters cite the records, the
specification, and commit hashes that a fresh history will not hold). A
public hand-off convention. Rewriting the git history in place (the archive
holds it; the public tree starts fresh at the next step).

**Roadmap.** The resets: the changelog from the current release with one
paragraph for what came before; the release notes replaced by a roadmap of
the open items; CONTRIBUTING for an outside contributor; NOTICE with the
vendored licences; SECURITY with a reporting section; the module path and
the package maintainer; the personal paths and names in what remains. Then
the fresh history and the first public release.

## 2. The resets: the changelog and the roadmap (2026-09-30)

The two documents that carried the effort's history as living text were
reset: the changelog to the current release, and the release notes to a
roadmap of what is open.

**What it gains.** A public reader of [CHANGELOG.md](../CHANGELOG.md) finds what
the release they install contains and what the tree in front of them changes,
not twenty-eight releases of a private line described against a specification
they cannot open; a reader of [ROADMAP.md](../ROADMAP.md) finds what is not
built yet in the order it will be taken up, not 2,400 lines of items, most of
them done, numbered by a session's bookkeeping.

**The changelog.** The top block is "Unreleased" and says what the
preparation changed in the tree (the patch stream retired, the specification
and records archived, the pointers swept, three messages reworded, the
retired codes' era labels) and that no executable's behaviour changed. The
0.23.0 block is kept as the release shipped it, with its citations removed
and its sentences about the patch dropped, since the patch it announced is
retired. One closing section says that releases 0.1.0 to 0.22.0 were made
before the tree was prepared for public release, that their changelog is in
the operator's private archive, and that every release is installed as new.
The archive holds the changelog as it was.

**The roadmap.** [ROADMAP.md](../ROADMAP.md) replaces the release notes. Its
["Next"](../ROADMAP.md#next) list is the operator's order: the man page, the
documentation as HTML, the package's contents, build numbers. Its
["Later"](../ROADMAP.md#later) list is every roadmap item of the notes that is
still open, stated as a design question with the relationships the notes had
recorded: macro files, job files, the credential items, the digest review, a
no-algorithm-lists setting, sealed packages, crash recovery, a follow from the
live edge, filter field prefixes. The device-qualification track keeps its four
steps. Items the notes still listed as roadmap but which were built since (the
configuration review, the shorter job ID, the spool and memory budget) are not
carried. The release rules that were the notes' preamble are either
[DESIGN.md](DESIGN.md)'s (the release's artifacts, the clean-tree gate, breaking
changes accepted) or the project's process (commit on the operator's word, `dev`
and `main`), which CONTRIBUTING takes up at its reset.

**Found on the way.** Two bullets of OPERATIONS still said a run through the
daemon writes `commands.jsonl` and `summary.json` whatever their keys say,
and that the daemon's configuration decides a daemon job's files. Both ended
when records began to travel over the socket and the plan began to carry the
invocation's switches and root; the bullets now state the rule as built, and
point at the not-kept notice and the orphan rule.

**Executed.** Class: documentation, so the pointer sweep:

```text
$ git grep -n 'NEXT-RELEASE-NOTES' -- . ':!vendor' ':!release/' ':!BUILD-RESULT.md' ':!release-manifest.json' ':!docs/EXAMPLES.md' | wc -l
0
$ grep -c '^## ' CHANGELOG.md ROADMAP.md docs/EXAMPLES.md
CHANGELOG.md:3
ROADMAP.md:3
docs/EXAMPLES.md:2
```

**Not taken.** Keeping the whole changelog with its citations swept (the
sweep would have been the work of the whole line for releases nobody
outside can install). Carrying the notes' done items as history (the
changelog and the archive hold them). A roadmap with dates or numbers (the
order is the commitment).

**Roadmap.** CONTRIBUTING for an outside contributor; NOTICE with the six
vendored licences; SECURITY with a reporting section; the module path and
the package maintainer; the personal paths in what remains; the fresh
history.

## 3. The resets: the module path, the package metadata, NOTICE, SECURITY, and CONTRIBUTING (2026-09-30)

The tree's identity for a public host, and the four documents a public
reader opens first, brought to the state the publication needs.

**What it gains.** `go install` and `go get` resolve the module path against
the repository that will exist; the debian control names a maintainer who
answers and the page the package comes from; NOTICE says what third-party
code ships in the tree and under which licence, where it had said there was
none; SECURITY says how to report a vulnerability, which is what a host reads
a file of that name for; CONTRIBUTING tells an outside contributor how to
build, test, and change the program, where before it presumed the archived
process.

**The module path.** `github.com/robert-patrick-texas/karvi`, the operator's
account, in place of an organisation that does not exist: `go.mod`, the
Makefile's module variable that stamps the build identity, every import in
306 Go files, the debian control's homepage and the copyright file's source,
and the nine hand-written schemas' `$id` URLs, which now name a page under
that account (`https://robert-patrick-texas.github.io/karvi/schema/...`).
The change is a text substitution and nothing else: gofmt found no import
block to reorder, the generators produced the same files, and the tests
pass.

**The package metadata.** Maintainer `Robert Patrick <rob-karvi@rpatrick.com>`
in place of the placeholder; the homepage the GitHub page.

**NOTICE.** karvi under MIT; the five vendored modules with their licences
and licence paths (scrapligo and creack/pty under MIT, gotextfsm under
Apache 2.0, x/crypto and x/sys under BSD 3-Clause); yaml.v3 named as a
requirement of the module graph that is not vendored, since no karvi package
imports it; the OpenSSH sentence kept. The file had said the bundle has no
third-party dependencies, a sentence from before the native transport was
vendored.

**SECURITY.** A first section, "Reporting a vulnerability": privately by
mail, what to include, what not to include, and what happens; the security
model follows under its existing headings.

**CONTRIBUTING.** Rewritten for an outside contributor: what karvi is and
where the why and the how are; the principles a change must keep and the
four things never added without a recorded decision; building and testing
(the make targets, the suites under `KARVI`, the two verifiers, verification
by class); writing code (documentation, tests, the design entry and the
chapter, the error-code and configuration registries, the script rules);
branches and releases (`dev` and `main`, the release's artifacts, breaking
changes accepted before 1.0, the roadmap).

**Executed.** Class: code (the import paths and the generators' inputs), so
gofmt, build, vet, generate and generated-clean, and `go test ./...`:

```text
$ gofmt -l $(git ls-files '*.go' | grep -v '^vendor/') | wc -l
0
$ go build ./... && go vet ./... && make generate && make generated-clean && echo ok
ok
$ go test ./... | grep -v '^ok'; echo exit $?          # 06:39:41 to 06:40:36 UTC
exit 0
$ git grep -l 'karvi-project' -- . ':!vendor' ':!release/' | wc -l; git grep -l 'maintainers@example.invalid' -- . ':!vendor' ':!release/' ':!docs/EXAMPLES.md' | wc -l
0
0
```

**Not taken.** An organisation on GitHub for the module path (a second
account to keep for one repository). Renaming the schemas' `$id` files to
match today's counters (`daemon-ipc-v7.json` names schema 10, `scoreboard-v2`
schema 3; the identifiers are stable names, and a rename is a contract
change to make on its own). A vulnerability-disclosure timeline in SECURITY
(a promise the project cannot yet keep; the section says what happens).

**Roadmap.** The personal paths and names in what remains; the fresh
history; the first public release.

## 4. The personal data and the release records (2026-09-30)

The last sweep before the fresh history: what in the living tree named the
operator, his host, or his home, and the records of the release made from
the private history.

**What it gains.** A public tree names no person but the maintainer, no host
but example hosts, and no path but example paths; and it carries no record of
a release that the public history did not make.

**What was found.** A survey for the operator's home directory, his name,
his account, and this host's name over the living tree found two things. The
watch screen's test fixtures used his surname as an operator name in the
sample scoreboard and this host's name as the producer, and two suites used
`svc.<surname>` as a device username; they now use `quinlan`, `ops.example`,
and `svc.quinlan`. The name was chosen to sort where the old one did among
the fixture's four operators (`lee`, `netops`, `quinlan`, `sanchez`) and to
be seven letters, so the frame assertions on column layout and the sort test
hold unchanged; the prompt test types the name letter by letter and its typed
prefixes moved with it. The word `netops` stays: it is the fixture operator
in many packages, the fake device's default user, and the shipped default of
`security.shared-group`, a team name by shape and the program's own default,
not a person.

**The release records.** `release/` (the build result, the release status, the
downloads index, the scrapligo evidence, the manifest, and fourteen evidence
logs), [`BUILD-RESULT.md`](../release/BUILD-RESULT.md), and
`release-manifest.json` described the v0.23.0 release as executed from the
private history, naming the lab directory, the operator's home, and the retired
patch. They are in the archive under `release-v0.23.0/` and out of the tree; the
next release writes them anew, and the release tool that writes the evidence now
creates its directory first. The two documents that pointed a reader at them
(the build guide's "review the release boundary" step, the qualification
document's replay sentence) read without them.

**Executed.** Class: code (test fixtures) and scripts (two suites' executed
username), so the package's tests and the two suites on a lab build:

```text
$ git grep -n 'patrick\|16k\.net' -- . ':!vendor' | grep -v 'robert-patrick-texas\|rob-karvi@rpatrick\|Robert Patrick <' | wc -l
0
$ go test ./internal/watchui/...
ok  	github.com/robert-patrick-texas/karvi/internal/watchui	0.078s
$ ./scripts/v070-smoke-test.sh | tail -1; ./scripts/v090-smoke-test.sh | tail -1
v0.7.0 command-session, display-color, and debug smoke: pass
v0.9.0 family-preference, border, and error-echo smoke: pass
```

**Found on the way.** A blind substitution of the surname also rewrote the
new module path inside the same test files' imports (`robert-patrick-texas`
holds the surname); the package failed to build until the imports were
restored. A name that is also a path component is substituted by whole word.

**Not taken.** Renaming `netops` (a team name, and the program's default
group). Keeping the release records with their paths scrubbed (records of a
release the public history did not make). A `release/` placeholder (git
holds no empty directory; the tool creates it).

**Roadmap.** The fresh history: an orphan root commit from this tree under
the maintainer's identity, `main` as the default branch with `dev` for work,
the tag at the first public release, and the archive's mirror refreshed a
last time from the old history before it is left behind.

## 5. The fresh history (2026-09-30)

The public repository begins here: one root commit holding the prepared tree,
and no history before it. The private line, 467 commits from the first
sketch to this tree, is kept whole in the operator's archive as a bare
mirror, refreshed a last time from the commit this tree was exported from.

**What it gains.** A public reader clones a history whose every commit is
one they can read: no commit message names a hand-off, a specification
revision, or a decision record; no hash cited anywhere in the tree points at
a commit the repository does not hold; the author identity is the
maintainer's public one. The archive keeps the way back to any earlier state,
privately, for the one person who may need it.

**The rule.** The tree is exported from the private line's last commit with
`git archive` (the tracked files, nothing else: the built executables under
`bin/` were never tracked and stay out, now by a `.gitignore` of one line),
into a directory named `karvi`, plainly, since a public repository's checkout
carries no version in its name. A new repository is initialised there with
`main` as its default branch, the maintainer's identity set locally, every
file added, and one commit made; `dev` is branched from it for work, and
`main` moves only at a release, as before. The release tools beside the tree
learn the new root once; nothing else about a release changes, and the first
release from this history takes the number 0.24.0 when its sequence assigns
it (the changelog's "Unreleased" block is that release's).

**What is not carried.** The old history's tags (`karvi-v0.9.1` to
`karvi-v0.23.0`) name commits the public repository does not have and are not
recreated; a release before 0.24.0 exists only as an archived bundle. The old
working tree stays where it was until the operator removes it; the release
tools point at the new one.

**Executed.**

```text
$ git -C karvi-v0.23.0 rev-list --count HEAD; git -C karvi-v0.23.0 ls-files | wc -l
467
727
$ git -C karvi-v0.23.0 archive HEAD | tar -x -C karvi && printf '/bin/\n' > karvi/.gitignore
$ cd karvi && git init -q -b main && git config user.name 'Robert Patrick' && git config user.email 'rob-karvi@rpatrick.com'
$ git add -A && git commit -q -m 'karvi: the public source tree' && git branch dev
$ git log --oneline | wc -l; git ls-files | wc -l; git status --short | wc -l
1
728
0
$ go build ./... && make generated-clean && echo ok
ok
```

**Not taken.** Rewriting the old history in place with a filter (every cited
hash would move and the past would still be there, only edited). Recreating
the old tags in the new repository (they would point at nothing). Carrying
`bin/` (a release's executables are built by the release, and a checkout's
`bin/` is the operator's own build). A version in the directory's name.

**Roadmap.** The repository on GitHub under the maintainer's account, `main`
protected, `dev` for work; the first public release, 0.24.0, by the release
sequence: the baseline on a clean clone, the number, the documents, the
evidence, the tag, the bundle as the release's asset. Then the roadmap's
first item, the man page.

## 6. The first public release, 0.24.0 (2026-09-30)

The release sequence run for the first time from the public history: the
fresh tree's first tag, and its bundle the GitHub release's asset.

**What it gains.** A site installs karvi from a published artifact whose
source, evidence, and executables it can verify against a public tag, and
the release records under `release/` describe a release the public history
made. The tree's `bin/` holds released executables again, so the suites'
default is the release and a lab build lives elsewhere.

**The sequence, as run**, twenty-two minutes ten seconds from the
baseline's start to the artifacts' end, every commit on the operator's
"proceed":

| Step | Wall (UTC) | Result |
|---|---|---|
| the baseline on a clean clone of `dev` at `7018f3f` | 07:33:53 to 07:39:43 | gofmt, make, the release verifier, exit 0 each; the tree after it as at v0.23.0 |
| the number in its eight places; the release-identity build | 07:40 | no removed-key row awaited the number; `bin/` was empty, so nothing was protected |
| the compatibility example | 07:41 | the released v0.23.0 executable, its bytes checked against the old tree's `CHECKSUMS.sha256`, started its daemon; this client read `compatible: false` on the version alone, its run was refused with `daemon_incompatible` (exit 112) before any job, the jobs tree stayed empty, the client's `daemon stop` ended it |
| 1/3 | 07:41 | `89b8abf` |
| the core evidence | 07:42 to 07:43:52 | 727 named tests across 75 packages, vet 0, both socket lengths 0 |
| the documents | 07:45 | `453d45b` (2/3) |
| the remaining evidence | 07:45:34 to 07:51:08 | the shipped checks exit 0, the release verifier exit 0, the checksums unchanged by its rebuild; the replay skipped, no release differing in daemon IPC schema |
| 3/3, the tag, `main` | 07:51 | `99607bd`, `karvi-v0.24.0`, `main` at the tag |
| the artifacts | 07:51:50 to 07:56:03 | the bundle reproducible byte for byte and verified from its own archive with its own verifier; the aggregate lists the bundle |
| the push and the GitHub release | 07:58 | `dev`, `main`, and the tag pushed; release `karvi-v0.24.0` with the bundle, its checksum, and the aggregate as assets; the asset downloaded back matches |

**What the release settled.** The records are `release/` alone: the build
result, the artifact index, the scrapligo evidence, the manifest, and
`evidence/`; no copies at the root, and no status document (the old one
was 689 lines of status against a gates document that is archived). The
manifest keeps the identity, the counters, the build, the statistics, the
executables, the upgrade recovery, and the qualification rows, and loses
the specification block, the record list, the pointers at the status and
gates documents, and the patch and baseline fields, since none of those
exist. The compatibility example's log is in `evidence/` as well as beside
the tree, because a public reader cannot open the directory beside the
tree; the baseline logs stay beside it, since the after-check names the
operator's home. The named-test count fell from 731 to 727 and the package
count from 76 to 75: the removed traceability tool's package. The stale
sentences settled at the documents step: a traceability check named in
the build guide and the qualification document, a `v1.4.1` grep, daemon
IPC 9 and registry 17 in two places, the build identity's date (2026-09-20
in three documents, 2026-09-23 in the fourth) to this release's, the bundle
name and install paths, the runbook's directory, and a patch mention in
BUILDING.

**Executed.** The example's turning points and the published asset:

```text
$ grep -E 'client_version|^compatible|^exit=112|^daemon_incompatible' release/evidence/ipc-schema-compat.log | cut -c1-96
client_version: 0.24.0
compatible: false
exit=112
daemon_incompatible: running daemon version 0.23.0 uses IPC schema 10; karvi 0.24.0 uses schema 10,
$ sha256sum -c karvi-v0.24.0-artifacts.sha256
karvi-v0.24.0-source-linux-amd64.tar.gz: OK
$ curl -sL https://github.com/robert-patrick-texas/karvi/releases/download/karvi-v0.24.0/karvi-v0.24.0-source-linux-amd64.tar.gz | sha256sum | cut -c1-16; cut -c1-16 karvi-v0.24.0-source-linux-amd64.tar.gz.sha256
3d2c17339b1fd830
3d2c17339b1fd830
```

**Found on the way.** The example script's first form built the client's
argument list with `eval`, which split the quoted command into two words
(`cli_command_text_mixed`) and left the credential variables unexported
(`credential_prompt_unavailable`); the script now uses two shell functions
and exports them. That failed run also showed that a run refused at
credential resolution leaves the job directory it reserved before the
draft, where the daemon-incompatible refusal leaves none; noted, not
changed. `gh release create --verify-tag` must run inside the repository.

**Not taken.** A status document. Root copies of the build result and the
manifest. The baseline logs in the tree. Recreating the old tags in the
public repository. A pre-release flag on the GitHub release. Protecting
`main`, which stays on the operator's word.

**Roadmap.** The man page, the roadmap's first item; `main` protected
when the operator chooses; the old tree removed when he chooses.

## 7. Stream mode reviewed: the draft's two parts, `--clear`, and line editing (2026-09-30)

A review of the stream reader after the release, on the operator's request,
and the fixes agreed one by one; then line editing at a terminal.

**What it gains.** A command typed the way `run` takes it (`--cmd show
clock`) is sent once, where it had been re-sent by every later job of the
session without a message; the reader refuses what it cannot serve in
every spelling; a stream that fails to read says so instead of ending as
if complete; and an operator at a terminal edits a line before sending it
and recalls the lines before.

**The review.** Four flaws executed and confirmed, in the order of their
weight: a `--cmd`, `--command`, or `--cf` line landed among the options,
which `--go` keeps, so every later job re-sent it; `--tf=-` and `--cf=-`
passed the check written for the spaced form and reached the run, which
then read the stream's own standard input; a read error or a line over the
scanner's buffer ended the stream silently with exit 0, the lines behind it
never read; and `--go` on an empty draft turned the parser's refusal into
the stream's exit though no job ran. Smaller: a Ctrl-C with lines already
read raced them, a command line kept its trailing blanks, a parse error at
`--go` named no line, the reader goroutine outlives the loop.

**The rules settled.** The draft has two parts, the targets and options
that stay and the commands that are the job's, and an option line's word
is resolved through run's own table, so the command option and its
aliases, the commands file, and the three declarations belong to the
commands, an abbreviation or an `=` spelling means what it means on a
command line, and an `=` value runs to the end of the line (the old reader
split `--command=show version` at the space). `--clear` empties the
commands and keeps the rest, what `--go` does without sending; `--reset`
empties everything. `--go` and `--sendit` with nothing to send print a
notice and run nothing, so the exit stays the last job's. `--cf`, `--tf`,
and `--tfr` may not name `-` in any spelling. A read failure or a line over
1 MiB ends the stream with `stream_input_read_failed` (exit 1) naming the
line: the operator asked whether a generic error with detail would serve;
the program's rule is one registered code per failure path with the detail
in the message, and a code costs one registry row, so the rule held.

**Line editing.** The operator asked whether an operator at a terminal
could edit a line, with Ctrl-A and Ctrl-E among the keys. Three answers
were weighed: the terminal's own cooked mode already gives backspace,
Ctrl-U, and Ctrl-W, and nothing more; `rlwrap` gives GNU readline around
the unchanged program, at no cost to the tree; `golang.org/x/term` gives
the key set named, the arrows, and per-session history, at the cost of a
vendored module. The operator chose x/term. The design: the terminal
reader is used when standard input is a terminal and the controlling
terminal opens for the echo, the scanner otherwise; the terminal is in raw
mode for one line's read alone, through the tree's existing raw-mode
helper, and back in its own mode for every message and every job, so a
job's display and its Ctrl-C are as they were; Ctrl-C and Ctrl-D at the
line end the stream as the input's end does. Vendoring x/term v0.23.0,
already in the module cache, brought `golang.org/x/sys` into `vendor/`
(its unix, windows, and plan9 packages, about 9 MB in the tree), and `go
mod tidy` corrected two things beside it: `golang.org/x/crypto` was a
direct import marked indirect, and `gopkg.in/yaml.v3` was a requirement
nothing needed; NOTICE and the build guide follow.

**Executed.** The two parts on a lab build, then the editor through a
pseudo-terminal, where `sion`, Ctrl-A, `show ver`, Ctrl-E, Enter must plan
the same job as the plain line, and two up arrows recall it:

```text
$ printf -- '--target 192.0.2.1\n--dry-run\n--cmd show clock\n--go\n--command=show version\n--go\nshow ip route\n--clear\n--go\n--end\n' | karvi --quiet stream 2>&1 | grep -E 'commands|stream line'
commands: 1 (command_plan_digest 96920875…a51a2e6)
commands: 1 (command_plan_digest af8efe9a…a20989e)
stream line 9: nothing to send
$ printf -- '--tf=-\n--cf -\n--tfr -\n--cf=-\n' | karvi stream
stream line 1: standard input is the stream; --tf - is not accepted
stream line 2: standard input is the stream; --cf - is not accepted
stream line 3: standard input is the stream; --tfr - is not accepted
stream line 4: standard input is the stream; --cf - is not accepted
$ (printf -- '--target 192.0.2.1\n'; head -c 1100000 /dev/zero | tr '\0' 'x'; printf '\nshow clock\n--go\n') | karvi stream; echo "exit=$?"
stream_input_read_failed: stream line 2 is longer than the 1048576-byte limit
exit=1
$ printf -- '--target 192.0.2.1\n--dry-run\nsion\x01show ver\x05\n--go\n\x1b[A\x1b[A\n--go\n--end\n' | script -qfc "karvi stream" /dev/null | grep -E 'commands:|stream line'
commands: 1 (command_plan_digest af8efe9a…a20989e)
commands: 1 (command_plan_digest af8efe9a…a20989e)
$ printf -- '--target 192.0.2.1\n--dry-run\nshow clock\n\\r\nshow version\n--go\n--end\n' | karvi --quiet stream 2>&1 | grep commands
commands: 3 (command_plan_digest b8f7b353…571aa45)
$ printf -- '--target 192.0.2.1\n--dry-run\nshow clock\n\\r\nshow version\n--go\n--end\n' | script -qfc "karvi --quiet stream" /dev/null | grep commands
commands: 3 (command_plan_digest b8f7b353…571aa45)
```

The last two lines answer the operator's question: a line of `\r` is two
printable characters that stay in the command text and send a blank line
as before, by pipe or by editor, while the translation touches one control
byte, the Enter, which the editor consumes; three commands and one digest
by both paths.

**Found on the way.** The first pseudo-terminal run merged every line into
one and waited: script(1) fed the whole input while the terminal was still
in its own mode, which turns Enter into `\n`, and x/term's editor takes
`\r` alone as Enter. An operator meets the same thing by typing ahead
during a job. A reader in front of the editor now translates `\n` to `\r`,
and the test feeds one line each way. The first recall example read the
last line, `--go`, as history should; the record uses two up arrows.

**Not taken.** A prompt (one constant, when wanted). Raw mode held across
a job (its Ctrl-C would become a byte to read, as the watch screen reads
it). GNU readline (not reachable without cgo; `rlwrap` stays an operator's
choice). A generic error for the read failure. Echo on standard output (a
redirected `karvi stream > out` would hide what is typed).

**Roadmap.** The man page, the roadmap's first item; `main` protected and
the old tree removed when the operator chooses.

## 8. The release 0.25.0, and the old tree removed (2026-09-30)

The second release of the day, on the operator's word, carrying [chapter
7](#7-stream-mode-reviewed-the-drafts-two-parts---clear-and-line-editing-2026-09-30)'s
stream work; and the private line's working tree removed from the host, its
archive checked first.

**What it gains.** A site installs the stream fixes and the line editor
from a published artifact the same day they were made, and the host
carries one working tree, the public one, with the private line reachable
only through its archive.

**The old tree.** Before its removal the rule was applied: the archive's
bare mirror holds the same twenty-eight refs at the same objects as the
tree (`for-each-ref` on both, diffed empty), the tree was clean at
`3f9b608`, and its only untracked content was `bin/`, the released v0.23.0
executables that the v0.23.0 bundle beside the tree holds (its checksum
verified, eight `bin/` entries listed). Then `rm -rf`. The compatibility
example no longer needs it: the released previous executable is the
public tree's own `bin/`, checked against `CHECKSUMS.sha256` and copied
out before the rebuild.

**The sequence, as run**, nineteen minutes twenty-two seconds from the
baseline's start to the artifacts' end:

| Step | Wall (UTC) | Result |
|---|---|---|
| the baseline on a clean clone of `dev` at `dcc7a61` | 09:44:00 to 09:49:52 | gofmt, make, the release verifier, exit 0 each |
| the number in its eight places; the release-identity build | 09:51 | the changelog's Unreleased block became the release's, under a lead paragraph |
| the compatibility example | 09:51 | the released v0.24.0 executable from `bin/` started its daemon; this client read `compatible: false` on the version alone, its run was refused with `daemon_incompatible` (exit 112) before any job, the client's `daemon stop` ended it |
| 1/3 | 09:51 | `efa04c6` |
| the core evidence | 09:51 to 09:52:27 | 730 named tests across 75 packages, vet 0, both socket lengths 0 |
| the documents | 09:52 | `4af15ff` (2/3): `release/` from the v0.24.0 pattern by a generator reading the counts from the core log; the manifest lists the vendored modules |
| the remaining evidence | 09:52:56 to 09:58:26 | the shipped checks exit 0, the release verifier exit 0, the checksums unchanged; the replay skipped |
| 3/3, the tag, `main` | 09:59 | `74df534`, `karvi-v0.25.0`, `main` at the tag |
| the artifacts | 09:59:03 to 10:03:22 | the bundle reproducible and verified from its own archive; 12,655,199 bytes, 1.3 MB more than v0.24.0's for the vendored x/term and x/sys |
| the push and the GitHub release | 10:04 | `dev`, `main`, and the tag pushed; release `karvi-v0.25.0` with the three assets, marked latest; the asset downloaded back matches |

**Executed.** The archive check and the published state:

```text
$ diff <(git --git-dir=$A/karvi-v0.23.0.git for-each-ref --format='%(refname) %(objectname)' | sed 's#refs/heads/##') <(git -C $OLD for-each-ref --format='%(refname) %(objectname)' | sed 's#refs/heads/##') && echo identical
identical
$ git -C $OLD status --short --ignored
!! bin/
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease)"'
latest: karvi-v0.25.0 draft=false prerelease=false
$ curl -sL .../karvi-v0.25.0-source-linux-amd64.tar.gz | sha256sum | cut -c1-16; cut -c1-16 karvi-v0.25.0-source-linux-amd64.tar.gz.sha256
702cee0bc0023080
702cee0bc0023080
```

**Found on the way.** Two releases in one UTC day share a build time
(`2026-09-30T00:00:00Z`); the build identity still differs by its commit
string, and the checksums differ. `gh release view` has no `isLatest`
field; the latest release is read from the releases API.

**Not taken.** A patch number for a release whose only behaviour change
is stream mode's (the version line's rule is minor for a behaviour
change). Keeping the old tree for the compatibility example (the public
tree's `bin/` serves it).

**Roadmap.** The man page, the roadmap's first item; `main` protected when
the operator chooses.

## 9. The scratch root shared: the capacity ledger, the root's creation, and `setup shared` (2026-10-03)

The first of five objectives the operator set after the release 0.25.0
(the credential prompt's line editing, the `--record` footer, `--cd` for
`run` and `command`, and `--fs` follow): scratch directories under
`/dev/shm/karvi` made with the group and modes that let every member of
the operators' group work there, and a helper that makes them again at
every boot.

**What it gains.** On a host the site prepared, every operator's
scoreboards reach the one watch screen and every operator's sessions count
against the one host-wide cap, where the second operator's devices had
failed, or had fallen silently to private places; a reboot keeps the
layout; and on a host the site did not prepare, an operator's run no
longer claims the scratch root for itself.

**The review.** What existed: `setup shared` made the trees under
`/opt/karvi` and nothing on `/dev/shm`; `packaging/tmpfiles.d/karvi.conf`
existed, named by no document, installed by nothing, its group fixed and
its `capacity` line carrying the sticky bit. Executed with the lab's
second account `netops.test` in the operators' group, three faults
showed, then two more under the first fixes:

1. the first operator's run created `/dev/shm/karvi` at 0700 (the scratch
   chain and the control path made the missing parent with the leaf);
2. the capacity ledger made its lock and ledger files 0600 and `devices`
   0700 whatever its root, so under a root made right (2770 in the group)
   the second operator's every device failed with
   `capacity_admission_failed: open …/server.lock: permission denied`;
3. the tmpfiles line's sticky bit on `capacity` would refuse a member's
   rename over a ledger another wrote;
4. the ledger's reaper read the signal check's EPERM, the answer for
   another user's live process, as death, so each operator removed every
   other's leases and filled the cap alone;
5. a ledger the operator could not read was taken as empty, and the write
   after it would have replaced another operator's leases.

**The rules settled.** The ledger's directories and files take its root's
group modes under a setgid root (2770 gives 0660), the operator's own
files left private being widened at their next use; another user's
process is alive; an unreadable ledger is an error; a shared root present
but closed to the operator is said once (`capacity_root_unusable`) and the
private root taken. The operator agreed that a missing shared directory
means the private place without a warning and one that exists but cannot
be used means the private place with one. The rule was then refined before
it was recorded, since the suites point `watch.directory` and the capacity
root at folders of their work directories that nothing makes beforehand:
an operator's process never creates a missing parent, and makes a
directory only inside a parent that exists, so it never creates the
scratch root, makes its own `<username>` folder in it, and makes a
missing `scoreboards` or `capacity` folder with a setgid parent's bits.
`setup shared` makes the root and its two folders and writes the tmpfiles
rule from the same list of places, in the group it is given.

**The sections, as committed.** A (`a14bae0`) the ledger; B (`fd5acf3`)
no operator creates the scratch root; C (`db157e1`) setup and the boot
rule; D the documents and this chapter.

**Executed.** The ledger, operator A as `netops` and B as `netops.test`
sharing one 2770 root with a host cap of one session (A holds `show
slow`, four seconds; B starts a second later):

```text
released v0.25.0:  B  karvi: target=fake status=connection_error error=capacity_admission_failed: open cap/server.lock: permission denied
                      ! exit=101 elapsed=51ms
lab, A's 0600 files:  B  warning: shared capacity root unavailable (capacity_root_unusable: cap/devices: permission denied; a shared capacity root needs mode 2770 in the operators' group …); using private fallback t/b/state/capacity
lab, together:        B  ! exit=0 elapsed=4.31s   (B done +5.37s, A done +4.72s: B waited for A's lease)
lab without EPERM:    B  ! exit=0 elapsed=677ms   (B done +1.73s, A done +4.76s: A's live lease reaped)
```

The scratch root, with the scratch, socket, scoreboard, and capacity keys
at their defaults:

```text
$ karvi run ...            # released v0.25.0, no /dev/shm/karvi before
drwx------ netops:netops /dev/shm/karvi
drwxrwx--- netops:netops /dev/shm/karvi/scoreboards
drwx------ netops:netops /dev/shm/karvi/capacity
drwx------ netops:netops /dev/shm/karvi/netops
$ karvi run ...            # the lab build, no /dev/shm/karvi before
! exit=0 elapsed=715ms
ls: cannot access '/dev/shm/karvi': No such file or directory
$ karvi run ...            # B, scoreboards remade 0700 by A
warning: shared scoreboard directory unavailable (/dev/shm/karvi/scoreboards: permission denied); using private fallback t/b/state/scoreboards
```

`setup shared` in a private mount namespace (`sudo unshare --mount`, a
tmpfs over `/opt`, `/dev/shm`, and `/etc/tmpfiles.d`), so the host was
not touched; then the boot rule, then both operators:

```text
$ sudo karvi setup shared
created  /opt/karvi/shared  group netops  mode 2770
created  /opt/karvi/shared/jobs  group netops  mode 2770
created  /opt/karvi/shared/crun  group netops  mode 2770
created  /opt/karvi/shared/transcripts  group netops  mode 2770
created  /opt/karvi/users  group netops  mode 1770
created  /dev/shm/karvi  group netops  mode 3770
created  /dev/shm/karvi/scoreboards  group netops  mode 3770
created  /dev/shm/karvi/capacity  group netops  mode 2770
created  /etc/tmpfiles.d/karvi.conf  mode 0644
$ rm -rf /dev/shm/karvi; systemd-tmpfiles --create /etc/tmpfiles.d/karvi.conf
drwxrws--T root:netops /dev/shm/karvi
drwxrws--- root:netops /dev/shm/karvi/capacity
drwxrws--T root:netops /dev/shm/karvi/scoreboards
$ karvi watch --format table      # B, after a run by A and one by B
  JOB-ID            TIME      STATUS      OPERATOR     MODE        DONE   FAIL  ACTV  TARGET
  261003-024044-00  02:40:44  completed   netops.test  run         1/1       0     0  fake
  261003-024043-00  02:40:44  completed   netops       run         1/1       0     0  fake
$ sudo karvi setup shared         # over the root a v0.25.0 run left
repaired /dev/shm/karvi  group netops  mode 3770  (was group netops mode 0700)
repaired /dev/shm/karvi/scoreboards  group netops  mode 3770  (was group netops mode 0750)
repaired /dev/shm/karvi/capacity  group netops  mode 2770  (was group netops mode 0700)
created  /etc/tmpfiles.d/karvi.conf  mode 0644
```

**Found on the way.** The Go tests reached the host's `/dev/shm/karvi`
(the `cli` and `daemon` packages created it with a capacity ledger and a
socket folder), and one daemon test passed only because of it: without
it, its askpass socket under Go's long test directory passed the socket
path limit (`bind: invalid argument`). The test isolation now gives each
test binary a short scratch root and a capacity root of its own, and the
`cli` package's re-executed daemon removes what its isolation made. The
setup help still described a mismatched directory as left alone, though
setup had repaired it for some time. A repaired scratch root keeps the
owner who made it until the boot rule makes it root's; noted, not changed.

**Not taken.** The root created from an operator's run with a group mode
(the group is the site's word, given to setup). A warning on a host
without the root. A packaged tmpfiles file installed with a fixed group.
The sticky bit on `capacity`. Never creating an explicit path's folder
(the suites' parents exist; the rule is about parents). Chowning a
repaired scratch root to root at setup.

**Roadmap.** The credential prompt's line editing and Ctrl-C, then the
`--record` footer, then `--cd` and `--fs` for `run` and `command` (one
design, one execution-plan schema change), then the man page.

## 10. The credential prompts: line editing, Ctrl-C, and the stream reader (2026-10-03)

The second of the five objectives: the username and password prompts edit
as a stream line does, and Ctrl-C at either returns to the shell.

**What it gains.** An operator who mistypes a username fixes it with the
keys a terminal offers everywhere else, Ctrl-H and the Delete key
included, where those had gone into the username as bytes and failed the
login; an operator who presses Ctrl-C at a prompt has the shell back at
once, in a stream too, where karvi had held the key until the input ended;
and a Ctrl-C during a stream's job stops the job's follow, as it does for
`run`, where it had been lost.

**The review.** The prompt read the terminal in its own mode with echo off
for a password: Backspace as DEL worked there, but Ctrl-H, the Delete
key, and the arrows went into the answer as bytes; and the interrupt was
caught by the process's signal context while the read went on, so Ctrl-C
did nothing until the input ended, then gave `credential_prompt_unavailable`
(`EOF`).

**The rules settled.** The operator agreed: Ctrl-D on an empty prompt
keeps `credential_prompt_unavailable`; no job can run without the
credential, so an empty answer or Ctrl-C ends karvi. The prompt reads
through one line editor with stream mode (`internal/termline`, x/term in
raw mode for one line's read), the Delete key as a forward delete and
Ctrl-C told apart from Ctrl-D, one editor on the controlling terminal for
the process so a password typed ahead is read. Ctrl-C is the new
`credential_prompt_interrupted` (exit 113, the registry's cancelled exit);
since raw mode takes the key from the terminal's signal, it is given back
to the process as the interrupt, and the run stops as at any other moment.
An empty answer is the field's missing code at once
(`credential_username_missing`, `credential_password_missing`,
`credential_enable_missing`), so a password is not asked after an empty
username. A prompt that failed is not asked again for the targets
resolving beside the first.

**Found on the way.** The first stream example lost the Ctrl-C typed at
the prompt: the stream's reader read the next line while each job ran,
holding the terminal in raw mode through the job, so its editor took the
prompt's keys and a job's Ctrl-C as a key. Chapter 7's rule, raw mode for
one line's read alone, had not held since the reader was written; the
released executable shows it (below). The reader now reads a line when
the loop asks for it; a test counts the lines read at each job's start
(3 and 5, where the old loop had read all 6 before the first job).

**Executed.** Through `script(1)` against the fake device (user `abd`,
password `xy`), no credential in the environment; the keys arrive 1.5
seconds after the start:

```text
                         released v0.25.0                             lab
Ctrl-H: abc^Hd           user=abc^Hd, exit 110                        user=abd, the login succeeds
Delete: abdd ← ← Delete  user=abdd[D[D[3~, exit 110                   user=abd
Ctrl-C at the username   karvi-exit=6 after 14.5s (the input's end)  karvi-exit=113 after 1.50s
Ctrl-C at the password                                                karvi-exit=113 after 2.50s
an empty username                                                     credential_username_missing, no password prompt, exit 6
Ctrl-D at the username                                                credential_prompt_unavailable (the username prompt was ended by Ctrl-D or the terminal's end), exit 6
abd⏎xy⏎ in one write                                                  both read; show clock runs, exit 0
```

```text
$ karvi stream        # --target fake, "show clockx" ← Delete, --go, then Ctrl-C at the prompt
show clock
Username for fake:
credential_prompt_interrupted: client planning: 1 of 1 targets failed credential resolution: name:fake (interrupted at the username prompt policy=default)
karvi-exit=113 after 5.51s
$ karvi stream        # show slow, --go, Ctrl-C two seconds into the job, then --end; released v0.25.0
! fake [127.0.0.1] platform=cisco_iosxe user=abd backend=builtin-env-fallback transport=native
slow output
! exit=0 elapsed=4.66s
karvi-exit=0 after 7.23s
$ karvi stream        # the same, lab
^Cinterrupted: job 261003-071933-00 continues in the daemon; …
cancelled: the follow of job 261003-071933-00 was interrupted; the job continues
karvi-exit=113 after 4.50s
```

**Not taken.** Asking again after an empty answer. A generic code for the
ways a prompt ends. Ctrl-D as an interrupt. A flag set by the reader
rather than a count of Ctrl-C keys (a key typed ahead would be charged to
the wrong read). Raw mode held across a job, as before.

**Roadmap.** The `--record` footer, then `--cd` and `--fs` for `run` and
`command`, then the man page.

## 11. The `--record` footer (2026-10-03)

The third of the five objectives: a recorded login names its transcript
when the session ends, as its header did when it began.

**What it gains.** An operator leaving a long recorded session reads where
it was kept on the last line, where the header had scrolled away; and the
two lines read as karvi's other headers and footers do, in their style and
colors, set and silenced the same way.

**The rule.** The first form printed a plain `Login transcript saved to
PATH` after the plain header `Recording login transcript to PATH`. The
operator asked whether the footer matched the header exactly, prefixed
with `! ` and colored like the other headers and footers; it did not, and
neither line followed the display. The rule agreed: the two lines are
display templates, `display.record.header` before the session and
`display.record.footer` after its last output (the marker lines stripped,
the metadata's end record written), with one default,
`! transcript=<transcript>`, rendered by the display's formatter in the
login header's roles, on standard error, never into the transcript; a
failed session is named too, `--quiet` suppresses both, an empty template
prints nothing, and a template that does not render refuses the login
before a transcript is claimed. The registry moves from 22 to 23 and the
K03 draft's golden digest, which covers the configuration digest, is
re-pinned.

**Executed.** A recorded login with `display.color=always` against a fake
`ssh` that prints a prompt and exits: the two record lines are the same
bytes, in the roles of the login's header (`label` for the literals,
`value` for the path):

```text
^[[34m! transcript=^[[0m^[[37mstate/transcripts/261003/router01-075320.log^[[0m
^[[34m! ^[[0m^[[1;33mrouter01^[[0m^[[34m [^[[0m^[[1;35m127.0.0.1^[[0m^[[34m] platform=^[[0m^[[37mgeneric^[[0m …
router01#
^[[34m! transcript=^[[0m^[[37mstate/transcripts/261003/router01-075320.log^[[0m
```

The transcript suite asserts the header first and the footer last, a
session failing with 255 named, `--quiet` naming nothing, and an unknown
placeholder refused with no transcript made; the released v0.25.0 fails
it at the header:

```text
$ KARVI=lab/bin/karvi ./scripts/transcript-smoke-test.sh
transcript smoke: pass
$ sh -x ./scripts/transcript-smoke-test.sh    # the released v0.25.0
+ [ Recording login transcript to …/transcript-device-075355.log = ! transcript=…/transcript-device-075355.log ]
```

**Not taken.** Two different texts for the two lines (the operator asked
for one); the lines outside the display's templates (they could not be
styled, silenced, or set as the others are); naming the metadata file
beside the transcript (they sit side by side).

**Roadmap.** `--cd` and `--fs` for `run` and `command`, then the man page.

## 12. `--cd` and `--fs` for `run` and `command` (2026-10-03)

The fourth and fifth of the five objectives, taken together as one design
and one execution-plan schema change: `--cd=PATH` on `run` and `command`,
writing one file per device in the collection's shape, and `--fs=PATTERN`,
a suffix on that file's name.

**What it gains.** An operator's ad hoc capture, `karvi run --site X --cmd
'show run' --cd=.`, lands as one clean file per device in a directory of
their choosing, in the shape a `crun` writes, where the output reached only
`output.NAME.txt` inside a job folder under a header; with `--fs=.cfg` the
files carry a suffix an editor or a diff tool recognises. It waits on
nothing outside the tree: the daemon receives every job as a `run` and took
any plan with a collection for a `crun`, so the plan must say which word
asked for it (execution plan schema 9 to 10).

**The review.** Against the tree at `ddb1a82`, a lab build of the four
executables, the fake `r1` and `dead`, an alias of `cisco_iosxe` on port 1:

```text
$ cd crun; karvi crun --no-daemon --target r1 --target dead --cmd 'show clock' --cmd 'show version' --cd=.
crun 261003-085053-00 exit=ExitPartialFailure(101) artifacts=… collection=/tmp/nd.8Nm1/crun replaced=1 kept=1
$ cat r1                       # the uptime line dropped by cisco_iosxe's crun-filters
! show clock
*10:00:00.000 UTC Tue Sep 15 2026

! show version
Cisco IOS XE Software, Version 17.09.04a
$ karvi run --no-daemon --target r1 --cmd 'show clock' --cd=.
cli_option_unknown: unknown option --cd in run                      (exit 4)
$ karvi command --cd=. r1 'show clock'
cli_option_unknown: unknown option --cd in command                  (exit 4)
$ karvi command r1 'show clock' --cd=.      # after the device, it is command text
"command":"show clock --cd=."  → device_command_error, exit 107
$ karvi crun … --fs=.cfg
cli_option_unknown: unknown option --fs in crun                     (exit 4)
```

A rejected statement in a `run`, as the records have it; `crun` turns
`--continue` on, so the second line is a `crun`'s:

```text
run --cmd 'show bogus' --cmd 'show clock'             device_error, not_attempted_prior_command_failure
run --continue --cmd 'show bogus' --cmd 'show clock'  device_error, succeeded
```

**The rules settled.** The operator had agreed before the session that
`--fs` is the option alone, with no configuration key. Then, one issue at a
time:

1. *What a run's file holds and when it is replaced.* The operator agreed:
   the collection's shape exactly (a `! COMMAND` marker before each
   requested command's block, a blank line before every marker but the
   first, nothing else), named as a `crun` names it, a collision refused at
   planning (`output_file_name_collision`), written as the hidden temporary
   `.NAME.JOBID` and renamed at the device's last record; no `crun-filters`,
   so `run --cmd 'show version' --cd=.` keeps `r1 uptime is 1 day` where a
   `crun` drops it; replaced only when every record succeeded or is a
   statement the device rejected, the previous file untouched otherwise
   (connection, login, timeout, not attempted, halt, cancel, interrupt, a
   block that cannot be written); and `--continue` the run's own, so without
   it a rejected statement keeps the previous file and with it the file is
   replaced with the rejection in its block. Not taken: the filters (a `run
   --cd` into the `crun` tree then differs from the next `crun` by the
   dropped lines, accepted); `--cd` turning `--continue` on; a failed
   device's partial output.
2. *The job folder, `--nof`, and the report.* Executed: a `crun`'s folder
   has no `output.NAME.txt`, a `run`'s has; `crun --nof` collects with
   `artifacts=none`; the result line is a plain line beside the colored
   footer:

   ```text
   ^[[34m! exit=^[[0m^[[37m0^[[0m^[[34m elapsed=^[[0m^[[37m705ms^[[0m^[[34m artifacts=^[[0m^[[37m…/261003-090625-00^[[0m
   crun 261003-090625-00 exit=ExitSuccess(0) artifacts=…/261003-090625-00 collection=/tmp/nd.8Nm1/crun replaced=1 kept=0
   ```

   The operator agreed: the run's folder stays as it is without `--cd`,
   `output.NAME.txt` included (a kept file is the previous one, so the folder's
   text file is the one place that says what happened this time); `summary.json`
   and the jsonl summary document carry the `collection` block for `run` and
   `command` as for `crun`; `--nof --cd` collects with no folder. The operator
   then asked whether the result line was prefixed with `! ` and colored; it was
   neither, the gap [chapter 11](#11-the---record-footer-2026-10-03) closed for
   the record lines, and the rule was amended the same way: the line becomes the
   template `display.collection.footer`, default `! collection=<collection>
   replaced=<replaced> kept=<kept>`, `<collection>` the absolute collection
   directory (`--cd=.` from `/tmp/nd.8Nm1/crun` gives
   `collection=/tmp/nd.8Nm1/crun`), in the footer's roles, after the footer on
   every text path, never under jsonl (the summary document carries the block),
   `--quiet` or an empty template suppressing it; the exit, the folder, and the
   word, which the footer already says, leave it. `crun`'s plain result line
   goes with it (breaking, accepted); the registry moves from 23 to 24. Not
   taken: the plain line kept beside the footer; a `<collection>` placeholder in
   the run footer.

   Corrected when section A was begun: the rule had put the line on
   standard error, but the footer is on standard output, on the
   in-process and the daemon path alike (`2>/dev/null` kept the header,
   the output, and the footer; `2>&1 >/dev/null` kept `crun`'s plain
   line), and under `--format json` the footer is not printed either,
   which the rule had not considered. The operator agreed: the line is
   written by the footer's renderer to standard output directly after it,
   under text alone, never under json or jsonl, accepting that a `crun`
   under json or jsonl prints the counts nowhere but its summary. Not
   taken: a plain counts line on standard error under json and jsonl.
3. *What stays `crun`'s.* Executed: the watch screen showed MODE `crun`
   for every plan with a collection, since the daemon receives every job as
   a `run`, and `RunCollectionHook` ran for any result with a collection
   summary. The operator agreed: no `crun.after` for `run` or `command`,
   whatever the directory (a run's file in the `crun` tree reaches the next
   `crun`'s commit); MODE the operator's word, the audit names unchanged;
   `crun-commands` and `crun-filters` `crun`'s alone, so `run --cd` still
   needs a command; the plan's collection block carries `word` (`crun`,
   `run`, `command`) at execution plan schema 10, which MODE and the hook
   read. Not taken: the hook for every collection; MODE `crun` for any.
4. *Stream mode.* The operator asked whether `stream`, a loop handing each
   draft to `run`, gains the options. It does by construction: the reader
   resolves an option line through `run`'s table and executes `run`'s
   handler. Agreed: `--cd` and `--fs` are lines of the part that stays,
   kept by `--go` and `--clear`, removed by `--reset`, the last value
   winning; `--cd=.` is the stream's working directory; a later job to a
   device replaces the earlier job's file, and `--fs` keeps them apart
   (`--fs=.ver`, `show version`, `--go`, `--fs=.run`, `show
   running-config`, `--go` leaves `r1.ver` and `r1.run`).
5. *The directory, the modes, the keys, and the codes.* Executed:
   `--cd=…/new/deep` made both missing folders at 0770. The operator
   agreed: `--cd` resolved by the client as `crun.directory` is (`~`,
   relative to the working directory, `auto` the collection tree), checked
   once before any device with `crun.directory-mode` for what it makes,
   `crun.file-mode` for the files, `crun_directory_unavailable` and
   `crun_directory_not_writable` as for a `crun`; the `crun.*` keys and
   codes keep their names and document every collection. Not taken:
   renaming them `collection.*` and `collection_directory_*`.

   *Found on the way.* The hand-off had a known limit: under the packaged
   user unit a home directory is hidden, so `--cd=.` from a home through
   the daemon fails. Run under `systemd-run --user -p PrivateTmp=yes -p
   ProtectSystem=strict -p ProtectHome=read-only`, the lab daemon wrote
   `--cd=/tmp/…` and a folder in the home as if unsandboxed, in the
   client's own mount namespace (`mnt:[4026531841]` for both), on a host
   with `kernel.apparmor_restrict_unprivileged_userns = 1`. The limit is
   recorded for a sandbox that applies (a home refused loudly, a `/tmp`
   path landing in the daemon's private `/tmp` silently), and the unit's
   sandbox on such hosts went to the roadmap. The probe's folder in the
   home was removed at once.
6. *`=` in every mode.* Checking the stream rule as restated, two of its
   claims failed: a value check made by the handler is reported at `--go`
   without the line's number and stays in the draft, repeated at every
   `--go` until `--reset`
   (`--halt-on-error-percent 200` twice, then a dry run); and a stream line
   `--of PATH` sent the path to the device as command text at every job.
   On the command line the same:

   ```text
   $ karvi run --no-daemon --target r1 --of /tmp/nd.8Nm1/x --cmd 'show clock'
     sent: "/tmp/nd.8Nm1/x --cmd show clock"    → device_command_error, exit 101
   $ karvi command --of /tmp/nd.8Nm1/x r1 show clock
     dns_nxdomain: … name:/tmp/nd.8nm1/x
   $ karvi login --record /tmp/nd.8Nm1/y r1
     dns_nxdomain: lookup /tmp/nd.8nm1/y …
     ! transcript=…/transcripts/261003/_tmp_nd.8nm1_y-094125.log
   ```

   The first proposal gave the stream's spaced text to the option as its
   value. The operator asked instead for `=` in every mode: `--of` alone a
   switch, `--of=PATH` the switch and the root, never `--of PATH`. Agreed:
   an `=`-only option refuses a detached value with the new
   `cli_option_value_detached` (`--of takes its PATH with =:
   --of=/tmp/nd.8Nm1/x`), on a stream line any text after a space, on the
   command line a word of a path's form after a bare `--of` or `--record`;
   other words keep their position's meaning, so `--of out` still reaches
   the device and the documents say `--of=out`. The earlier entry refusing
   a slash heuristic stands, since the form decides a refusal and never a
   meaning (the proposal did not cite that entry; it was found when this
   item was recorded). In a stream the value checks of `--cd` and `--fs`
   run when the line is read, a bad line dropped with its number (`--fs`'s
   need of `--cd`, first left for `--go`, was withdrawn at item 7). Built
   first, as its own section A0.
7. *`--fs`.* Executed: the stale-temporary sweep's glob `.NAME.*` matched a
   concurrent `--fs=.cfg` run's temporary (`.r1.cfg.261003-094501-00`
   under `ls -A .r1.*`). Agreed: `--fs=SUFFIX` (the operator chose
   `SUFFIX` over `PATTERN`), a literal suffix on each device's file name
   and on nothing else, `=` alone, `crun_suffix_invalid` for an empty value
   or one holding `/`, NUL, or a control character (a newline would break
   the hook's one name per line); `suffix` in the plan's collection block;
   the suffixed name in the collision check, the summary, the hook's input,
   and the dry run; the sweep tightened to `.FILE.` and a job ID's form.
   The operator asked whether `crun --fs` renames the directory: it does
   not, the suffix goes on the files inside it. The operator then asked for
   a smart default: `--fs` without `--cd` is `--cd=.`, where the first
   proposal had refused it (`crun_suffix_unpaired`, withdrawn). Checked
   against the earlier items, one conflict: `crun` always has a directory,
   and `--cd=.` implied there would move a scheduled `crun --all
   --fs=.cfg` out of the site's tree into the scheduler's working
   directory; so the default is the word's own, `crun.directory` for
   `crun`, the working directory for `run` and `command`. The directory
   messages say "the working directory, implied by `--fs`" when it was.
   Not taken: a key; a template; the suffix on `output.NAME.txt`; refusing
   `.` and `..` (a suffix follows a name); a length bound; `--cd=.` implied
   on `crun`.

**Executed.** Section A0, the lab build against the fake `r1`:

```text
$ karvi run --no-daemon --target r1 --of /tmp/nd.8Nm1/x --cmd 'show clock'
cli_option_value_detached: --of takes its PATH with =: --of=/tmp/nd.8Nm1/x       (exit 4)
$ karvi command --of .. r1 show clock
cli_option_value_detached: --of takes its PATH with =: --of=..
$ karvi login --record /tmp/nd.8Nm1/y r1
cli_option_value_detached: --record takes its PATH with =: --record=/tmp/nd.8Nm1/y
$ karvi crun --all --cd /tmp/nd.8Nm1/c
cli_option_value_detached: --cd takes its PATH with =: --cd=/tmp/nd.8Nm1/c
$ karvi command --of r1 show clock                    # the switch, then the device
! exit=0 elapsed=900ms artifacts=/tmp/nd.8Nm1/base/jobs/261003/261003-101849-00
$ printf -- '--target r1\n--no-daemon\n--of /tmp/nd.8Nm1/x\n--of=/tmp/nd.8Nm1/of\nshow clock\n--go\n--end\n' | karvi stream
stream line 3 dropped: cli_option_value_detached: --of takes its PATH with =: --of=/tmp/nd.8Nm1/x
! r1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
! exit=0 elapsed=666ms artifacts=/tmp/nd.8Nm1/of/261003/261003-101850-00
```

No `x`, `y`, or `c` was made. A Go test of the transcript wrapper had
written `login --record DIR --platform cisco_iosx r1`, the detached form;
it now writes `--record=DIR`, which is what it meant.

Section A, `--cd` on `run` and `command`, the lab build against the fake
`r1` and `dead`, with `old r1` and `old dead` in the directory before:

```text
$ cd cap; karvi run --no-daemon --target r1 --target dead --cmd 'show clock' --cmd 'show version' --cd=.
…
! exit=101 elapsed=900ms artifacts=/tmp/nd.8Nm1/base/jobs/261003/261003-103623-00
! collection=/tmp/nd.8Nm1/cap replaced=1 kept=1
$ cat r1                                   # unfiltered: the uptime line kept
! show clock
*10:00:00.000 UTC Tue Sep 15 2026

! show version
Cisco IOS XE Software, Version 17.09.04a
fake-iosxe uptime is 1 day
$ cat dead
old dead
$ ls …/261003-103623-00                    # the run's folder, output.NAME.txt kept
commands.jsonl commands.txt errors.jsonl failed-devices.txt manifest.json metrics.json output.dead.txt output.r1.txt summary.json
$ karvi run --no-daemon --target r1 --cmd 'show bogus' --cmd 'show clock' --cd=.
! collection=/tmp/nd.8Nm1/cap replaced=0 kept=1
$ karvi run --no-daemon --continue --target r1 --cmd 'show bogus' --cmd 'show clock' --cd=.
! collection=/tmp/nd.8Nm1/cap replaced=1 kept=0      # r1: "! show bogus", the rejection, "! show clock", the clock
$ karvi command --nof --cd=../cmdcap r1 show clock
! exit=0 elapsed=815ms artifacts=none
! collection=/tmp/nd.8Nm1/cmdcap replaced=1 kept=0
$ karvi run --target r1 --cmd 'show clock' --cd=.          # through the daemon
! exit=0 elapsed=669ms artifacts=…/261003-103639-00
! collection=/tmp/nd.8Nm1/cap replaced=1 kept=0
$ karvi job follow 261003-103640-00                         # a detached run's
! exit=0 elapsed=672ms artifacts=…/261003-103640-00
! collection=/tmp/nd.8Nm1/cap replaced=1 kept=0
$ karvi crun --no-daemon --format jsonl … 2>&1 >/dev/null   # nothing on stderr
$ printf -- '--target r1\n--no-daemon\n--cd\n--cd=.\nshow clock\n--go\n--end\n' | karvi stream
stream line 3 dropped: cli_option_value_missing: --cd takes its PATH with =: --cd=PATH (the next word may be a device)
…
! collection=/tmp/nd.8Nm1/cap replaced=1 kept=0
$ karvi --set display.color=always run … --cd=. | tail -2 | cat -v
^[[34m! exit=^[[0m^[[37m0^[[0m^[[34m elapsed=^[[0m^[[37m682ms^[[0m^[[34m artifacts=^[[0m^[[37m…^[[0m
^[[34m! collection=^[[0m^[[37m/tmp/nd.8Nm1/cap^[[0m^[[34m replaced=^[[0m^[[37m1^[[0m^[[34m kept=^[[0m^[[37m0^[[0m
$ karvi watch --format table
  JOB-ID            TIME      STATUS      OPERATOR  MODE        DONE   FAIL  ACTV  TARGET
  261003-103642-00  10:36:42  completed   netops    crun        1/1       0     0  r1
  261003-103639-00  10:36:40  completed   netops    run         1/1       0     0  r1
  261003-103631-00  10:36:32  completed   netops    cmd         1/1       0     0  r1
```

The native suite's S33 had asserted `crun`'s plain line on standard error
under jsonl; it now reads the counts from the stream's summary document,
and the new S34 asserts the run's file, folder, kept device, rejected
statement both ways, the line after the footer on both paths, and that
only a `crun` runs the hook. The packaged cron script and timer run
`crun --format jsonl`, so their mail carries the summary document's
counts where it carried the plain line.

One consequence surfaced while building, and the operator agreed to it:
`--cd` is `crun.directory` as a flag-origin value on every word, as
`--of=PATH` is `output.root`, so a site that locks `crun.directory`
refuses `run --cd` and `command --cd` as it refuses `crun --cd`.

Section B, `--fs`, the lab build:

```text
$ cd fs; karvi run --no-daemon --target r1 --cmd 'show clock' --fs=.cfg     # --cd=. implied
! exit=0 elapsed=719ms artifacts=…/261003-111101-00
! collection=/tmp/nd.8Nm1/fs replaced=1 kept=0
$ karvi command --fs=.txt r1 show version
! collection=/tmp/nd.8Nm1/fs replaced=1 kept=0
$ ls -A
r1.cfg r1.txt
$ karvi crun --no-daemon --target r1 --cmd 'show clock' --fs=.cfg          # crun.directory kept
! collection=/tmp/nd.8Nm1/base/crun replaced=1 kept=0                     # base/crun/r1.cfg
$ karvi run --dry-run --no-daemon --target r1 --cmd 'show clock' --fs=.cfg | grep collection
collection: /tmp/nd.8Nm1/fs (file mode 0660, suffix .cfg)
$ karvi run --no-daemon --target r1 --cmd 'show clock' --fs=a/b
crun_suffix_invalid: --fs="a/b" holds /; the suffix is appended as written to each collection file's name, so it is not empty and holds no /, NUL, or control character      (exit 4)
$ cd ro; karvi run --no-daemon --target r1 --cmd 'show clock' --fs=.cfg      # ro is 0500
crun_directory_not_writable: /tmp/nd.8Nm1/ro is not writable by the operator: … (the working directory, implied by --fs)      (exit 9)
$ ls -A                                    # two stale temporaries, then run --fs=.cfg
.r1.261003-000000-00 .r1.cfg.261003-000000-00 r1.cfg r1.txt
.r1.261003-000000-00 r1.cfg r1.txt                                        # only r1.cfg's swept
$ printf -- '--target r1\n--no-daemon\n--fs=.ver\nshow version\n--go\n--fs=.clk\nshow clock\n--go\n--end\n' | karvi stream
… r1.clk r1.ver beside the others
```

One point of the agreed rule changed in the build, and the operator
accepted it as built: `--fs=` with nothing after the sign is
`cli_option_value_missing`, as `--cd=` is, rather than
`crun_suffix_invalid`, since the parser gives a bare `--fs` and `--fs=`
the same empty value; `crun_suffix_invalid` covers `/`, NUL, and control
characters. The sweep compares names as strings, never as a
glob, since a suffix may hold a glob's metacharacters (`--fs='[x]*'` is
tested). The unused `output.CollectionLabel`, the plain line's tail, is
removed.

**The sections, as committed.** The design (`55f2f03`, the DESIGN entries
and this chapter's items 1 to 7); A0 (`efef847`) an `=`-only option
refuses a detached value; A (`7f17885`) `--cd` on `run` and `command`, the
plan's word at schema 10, the collection line a display template; B
(`a2ed6e4`) `--fs=SUFFIX` and the sweep by job ID; C the documents read
against the build (the `job follow` help and four comments still named a
result line; the DESIGN entries now name `--fs` among the `=`-only
options and say the client, not the plan, gates the hook) and this
chapter's close. Batteries: the seventeen suites on lab builds after A
(14:40:51 to 14:44:10 UTC) and after B (15:13:12 to 15:16:31 UTC), pass;
`go test ./...`, vet, gofmt, and `make generated-clean` at each section.

**Not taken.** The filters on a run's file; `--cd` turning `--continue`
on; a failed device's partial output; turning a run's `output.NAME.txt`
off; the hook for every collection; MODE `crun` for any collection; the
`collection.*` keys and `collection_directory_*` codes; a plain counts
line on standard error under json and jsonl; the spaced value on a stream
line; refusing every word after a bare switch; a configuration key, a
template, or a length bound for the suffix; `--fs` implying `--cd=.` on
`crun`; a lock on `crun.directory` that binds `crun` alone.

**Roadmap.** The man page next (`karvi-prune.8`, then `karvi.1` and
`karvi-askpass.1`); the packaged user unit's sandbox on hosts where it
does not apply went to the roadmap as its own item. At the next release
(0.26.0 expected): the registry is 24 and the execution plan 10, and the
two `crun.*` codes' and keys' documentation names every collection.

## 13. The man page: `karvi-prune.8` (2026-10-03)

The roadmap's first item, after objectives 4 and 5: a manual page
installed with the distribution packages, `karvi-prune.8` first.

**What it gains.** On a host with the package, `man karvi-prune` gives an
operator the flags, what goes, the report, and the exits offline, beside
the one command they run under `sudo`, where that reference lived in
[`docs/PRUNE.md`](PRUNE.md) in the source tree alone and the package installs no
document. It waits on nothing outside the tree: groff is on the build
host, and the package needs one install line.

**The review.** A throwaway generator over `prune.DefineFlags` rendered an
OPTIONS section that `groff -man -ww` passed without a warning, and showed
the one gap: Go's flag package names the values `string`, `int`, and
`float`, where the synopsis says `auto|PATH`, `N`, and `PERCENT`.

```text
OPTIONS
       --basedir string
              The private root whose jobs and transcripts trees are pruned:
              auto (the operator's own, as karvi resolves it) or a path. Default: auto.
       --days int
              The retention age in days, one or more. Default: 31.
```

**The rules settled.**

1. *How the page is made.* The operator agreed: one committed file,
   `packaging/man/karvi-prune.8`, roff by hand, its OPTIONS section
   between two comment markers rewritten by `tools/mangen` from the flag
   set (escaped, every other byte kept, a missing or doubled marker
   refused); `make generate` in place, `make generated-clean` and the
   bundle verifier by comparison; a Go test running `groff -man -ww -z`,
   skipping without groff; one install line in the debian rules,
   `dh_compress` gzipping. Not taken: a `.8.in` template; a
   Markdown-to-roff converter; generating the whole page.
2. *The value names in one place.* The helper named each flag's value in
   four places that disagreed: the synopsis constant (`auto|PATH`, `N`,
   `PERCENT`), `-h` through Go's `PrintDefaults` (`-basedir string`,
   `-days int`, `-minfree float`), the throwaway page (the same), and the
   completion table (words and a path, no names). The operator agreed: the
   completion table gains a name for a value that is neither words nor a
   path, `FlagOrder` keeps the synopsis's order, and the synopsis, `-h`
   (double dash, placeholder, unquoted default), the page's OPTIONS, and Tab
   read them; tests hold them to the defined flags. Not taken: backquoted
   value names in the usage strings; parsing the synopsis; alphabetical
   order.
3. *The hand-written sections.* The package installs no documents yet, and the
   units' `Documentation=` lines name a [`PRUNE.md`](PRUNE.md) an installed host
   does not have. The operator agreed: the page is the terminal reference, NAME
   to SEE ALSO, stating the rules, the report, and the exits in full;
   [PRUNE.md](PRUNE.md) stays the guide with the reasons and the schedules and
   says that the page restates them; the SYNOPSIS is a second generated region
   (amending item 1's "the only generated part"), from `prune.Usage()`. Not
   taken: either document pointing to the other for the rules; a list of the
   helper's words for a test.
4. *The header.* Executed: `.TH KARVI-PRUNE 8 "" "karvi"` gives the footer
   `karvi … KARVI-PRUNE(8)` with a blank centre, and a version and a date
   fill it; groff passes both. The operator agreed: no version or date in
   any page, the package and `karvi version` naming the release. Not taken:
   editing them at each release; stamping them at the build (the packaging
   has no `debian/changelog` to take a date from).

**Executed.** Section M1, the value names, the lab build:

```text
$ karvi-prune -h
usage: karvi-prune [--basedir auto|PATH] [--sharedroot auto|none|PATH] [--scoreboards PATH] [--days N] [--minfree PERCENT] [--dry-run] [--verbose] [--format text|jsonl]
  --basedir auto|PATH
        the private root whose jobs and transcripts trees are pruned: auto (the operator's own, as karvi resolves it) or a path (default auto)
  …
  --days N
        the retention age in days, one or more (default 31)
  --minfree PERCENT
        the free-space floor in percent, under which the oldest eligible items go before their age; 0 turns pressure off (default 5)
  --dry-run
        report what would go and remove nothing
  …
$ karvi-prune --days 0
karvi-prune: --days takes one or more, not 0          (exit 2)
$ karvi-prune __complete 2 --days ''                  # a number: nothing offered, as before
```

The synopsis built from the order and the placeholders is the former
constant byte for byte (a test pins it); the completion suite passes
unchanged.

5. *The helper's help in karvi's shape.* The operator asked whether
   `karvi-prune -h` and `--help` print as karvi's help does, in its layout
   and colours. They did not: one lowercase `usage:` line, each
   description on its own line unwrapped (one 150 columns), no colour, on
   standard error, where karvi's help has a bold `Usage:` heading, option
   words in a 31-column field in the accent colour, descriptions wrapped at
   79, colour from `display.*`, on standard output. Agreed: the layout
   moves into `internal/helplayout` for both executables, karvi's output
   unchanged by a byte; the helper's text has karvi's shape, built from
   the flag definition; `-h` to standard output, a usage error with the
   text to standard error; the colour decided without configuration (the
   defaults: on at a terminal, the dark theme's roles). Not taken: a colour
   flag; reading `display.*` in the helper. Built as section M1b, after M1.

Section M1b, the helper's help in karvi's shape, the lab build:

```text
$ script -qfec "karvi-prune --help" /dev/null | cat -v | head -9
karvi-prune ^[[34m- remove finished karvi work older than the retention age^[[0m
^[[1mUsage:^[[0m
  karvi-prune [--basedir auto|PATH] [--sharedroot auto|none|PATH]
              [--scoreboards PATH] [--days N] [--minfree PERCENT] [--dry-run]
              [--verbose] [--format text|jsonl]
^[[1mOptions:^[[0m
  ^[[36m--basedir auto|PATH^[[0m            The private root whose jobs and transcripts
                                 trees are pruned: auto (the operator's own, as
$ karvi-prune -h | grep -c $'\x1b'           # a pipe: plain
0
$ karvi-prune --bogus >/dev/null              # exit 2, the help on stderr
flag provided but not defined: -bogus
karvi-prune - remove finished karvi work older than the retention age
$ karvi-prune --days 0
karvi-prune: --days takes one or more, not 0
karvi-prune - remove finished karvi work older than the retention age
```

Before the layout moved, every karvi help text (the top and 29 command
paths, colour on and off, 60 outputs) was captured from the build at
`b50d227`; after the move, `diff -r` found them identical. The unknown
flag's line is the flag package's own, `flag provided but not defined:
-bogus`, as before.

Section M2, the page, the lab:

```text
$ go run ./tools/mangen; groff -man -Tutf8 -ww -z packaging/man/karvi-prune.8      # no warning
$ man -l packaging/man/karvi-prune.8
KARVI-PRUNE(8)              System Manager's Manual              KARVI-PRUNE(8)
NAME
       karvi-prune - remove finished karvi work older than the retention age
SYNOPSIS
       karvi-prune [--basedir auto|PATH] [--sharedroot auto|none|PATH]
       [--scoreboards PATH] [--days N] [--minfree PERCENT] [--dry-run]
       [--verbose] [--format text|jsonl]
…
OPTIONS
       --basedir auto|PATH
              The private root whose jobs and transcripts trees are pruned:
              auto (the operator's own, as karvi resolves it) or a path.
              Default: auto.
…
karvi                                                             KARVI-PRUNE(8)
$ install -D -m 0644 packaging/man/karvi-prune.8 ROOT/usr/share/man/man8/karvi-prune.8; gzip -9n …   # the rules' line, then dh_compress
$ man -M ROOT/usr/share/man karvi-prune                                                              # found, the same page
```

The first rendering hyphenated paths and options across lines
(`De‐fault`, `~/.lo‐cal`, `--ver‐bose`) and stretched lines to the margin;
the page sets `.nh`, and `.ds AD l` with `.ad l`, since groff's man macros
restore the adjustment at every paragraph from `AD`.

*Found on the way.* `make generated-clean` ran its comparisons as one shell line
without `set -e`, so its exit was the last `cmp`'s alone: with
`configs/reference.toml` made stale it printed the difference and exited 0, and
only [`docs/ERROR-CODES.md`](ERROR-CODES.md), compared last, could fail it. With
`set -e` a stale reference, error-code table, or generated page line each exits
2; a hand-written line of the page is kept by the generator and is not
staleness. The bundle verifier runs under `set -eu` and was not affected.

**The sections, as committed.** M1 (`b50d227`) the value names and the order
defined once, with the design records; M1b (`ec019b4`) the helper's help in
karvi's layout, the layout shared; M2 `tools/mangen`, the page, `make generate`
and `generated-clean` (with `set -e`), the bundle verifier, the groff lint, the
install line, the notes in [PRUNE.md](PRUNE.md) and OPERATIONS, and this
chapter. Battery: the seventeen suites on a lab build after M2 (16:59:22 to
17:02:46 UTC), pass; `go test ./...`, vet, gofmt, and `make generated-clean` at
each section.

**Not taken.** A `.8.in` template; a Markdown-to-roff converter;
generating the whole page; Go's backquoted value names; alphabetical
order; the page or the guide pointing to the other for the rules; a
version or a date in `.TH`; a colour flag on the helper; reading
`display.*` in the helper.

**Roadmap.** `karvi.1` in the same form, its option sections from the
help constants, in the next session; `karvi-askpass.1` followed in this
one (item 6 below).

6. *`karvi-askpass.1`.* The operator asked for a simple page for the
   askpass helper, `karvi.1` left for the next session. Executed: run by
   hand, with or without `--help`, the helper prints nothing and exits 2.
   Agreed: a page written by hand alone (NAME, SYNOPSIS, DESCRIPTION,
   ENVIRONMENT, SECURITY, EXIT STATUS, FILES, SEE ALSO), the helper taking
   no flags so no region is generated; the groff lint over every page in
   `packaging/man/`; one install line to `man1`; the executable unchanged.
   Not taken: a `--help` on the helper. Built in one section:

   ```text
   $ man -l packaging/man/karvi-askpass.1
   KARVI-ASKPASS(1)            General Commands Manual           KARVI-ASKPASS(1)
   NAME
          karvi-askpass - deliver one credential field from karvi to OpenSSH
   SYNOPSIS
          karvi-askpass [PROMPT]

          ssh(1) runs it for karvi; an operator does not.
   …
   EXIT STATUS
          0      The answer was written.
          2      The socket or the token is not set.
   …
   $ man -M ROOT/usr/share/man -w karvi-askpass karvi-prune     # after the rules' lines and gzip
   ROOT/usr/share/man/man1/karvi-askpass.1.gz
   ROOT/usr/share/man/man8/karvi-prune.8.gz
   ```

   The page's claims were read against `internal/askpass` and the system
   transport: one broker per session open, one accepted connection, a
   five-minute wait and a ten-second exchange, a five-second dial; the lint
   was shown to fail on a page with an undefined macro.

## 14. The man page: `karvi.1` (2026-10-03)

The roadmap's first item, in the form `karvi-prune.8` set: roff by hand,
the generated regions written by `tools/mangen`, no version or date, the
install in the debian rules.

**What it gains.** On a host with the package, `man karvi` answered "No
manual entry"; the page gives the command words, the global options, each
word's options as `--help` prints them, and the prose that lived in
README and OPERATIONS alone, which the package does not install. It waits
on nothing outside the tree.

**The review.** Against the tree at `9e144cd`, a lab build of the four
executables:

```text
help outputs (the top and 11 words)   803 lines; 401 repeat a line printed elsewhere
                                      (the target-input, platform, and transport blocks
                                      of login, command, run, crun); crun's target
                                      inputs are run's byte for byte
option entries                        login 22, command 38, run 47, crun 47
the smallest                          version 5 lines, config 11, job 19, daemon 21
```

man-db 2.12 joins the words, on a throwaway tree holding `karvi.1`,
`karvi-run.1`, and `karvi-setup.8`:

```text
$ man -w karvi run          → man1/karvi-run.1
$ man -w karvi crun         → man1/karvi.1, then "No manual entry for crun"   (exit 16)
$ man -w karvi setup        → man8/karvi-setup.8
```

For scale, rendered at 80 columns: `ssh(1)` 1056 lines, `git(1)` 1541,
`systemctl(1)` 2263.

**The rules settled.**

1. *One page or a page per word.* The operator agreed: a page per help
   text of the parser table, `karvi.1` from the top help and
   `karvi-WORD.1` from each word's (login, command, run, crun, stream,
   daemon, job, config, setup, watch, version), all in section 1, each the
   terminal reference for its word, `man karvi WORD` reaching it through
   man-db; no page for an alias; the cost twelve files, some thin. Not
   taken: one page (the shared blocks once per word, or a structure the
   help texts do not have); pages for the four large words alone; section
   8 for `karvi-setup`; a page per alias.
2. *The generated regions.* Executed: the twelve help texts classified by
   `helplayout`'s line classes; config, daemon, job, setup, version, and
   watch have no option entry (their options are in the Usage lines and the
   prose), and the others hold rules in prose between their entries. A
   throwaway converter over the captured texts (the Usage lines as the
   SYNOPSIS; the rest as the DESCRIPTION, headings as `.SS`, entries as
   `.TP` with the words bold, prose as paragraphs) gave twelve pages that
   `groff -man -ww -z` passed without a warning:

   ```text
   SYNOPSIS
          karvi run [target inputs] [options] <device command words...>
   …
   DESCRIPTION
      Target inputs (at least one; command-line order is kept, the first
          occurrence of a name keeps its position, names are lowercase)
          --target NAME, --host, --t
                 Repeatable inventory or direct target, or glob
   …
   rendered lines before any hand section: top 83, login 123, command 200,
   run 230, crun 247, stream 49, setup 50, watch 34, daemon 31, job 30,
   config 21, version 13
   ```

   The operator agreed: two generated regions per page, both from the
   word's help text, the SYNOPSIS (the Usage lines, the action words bold)
   and the DESCRIPTION (the rest, laid out by the help's own line classes,
   the words byte for byte); NAME and every other line by hand; `run`'s
   adapter status (`scrapligo 1.4.2 compiled in`) on the page as in the
   help. Not taken: an OPTIONS region from the entries alone (empty on six
   pages, the prose rules lost); the whole page generated; a hand
   DESCRIPTION with OPTIONS generated where there are entries.

   Found by the converter, two help defects a page would inherit, taken
   each as its own issue: `login`'s "Host-key modes" lines and `run`'s
   Dispatch options without a description.
3. *`login`'s Host-key modes.* Executed: the section's three lines are the
   only lines of any help text with a gap anywhere but the description
   column, so the terminal shows them as prose (no accent colour) and the
   converter ran them into one paragraph; `--ssh-host-key-policy` has no
   description in `login`, `command`, or `run`, though the registry calls
   `ssh.host-key-policy` the unified policy of the three. The operator
   agreed: one shared entry, `hostKeyPolicyHelp`, in the three texts
   (`crun` through `run`'s), naming the key and the modes with the default,
   the section removed; a test failing on a help line with a gap anywhere
   but the column; the 60 help outputs captured before and after, only
   `login`, `command`, `run`, and `crun` changing. Through the converter:

   ```text
   --ssh-host-key-policy accept-new|secure|insecure
          The host-key policy (ssh.host-key-policy): accept-new accepts
          and persists a new key and rejects a changed one (the default);
          secure requires a matching pre-enrolled key before access;
          insecure accepts unknown or changed keys with prominent warnings
   ```

   Not taken: the section rewritten at the column in `login` alone; a
   second column width in the classifier.
4. *`run`'s Dispatch options.* The block listed eight options without a
   description (`--start-width N --max-width N --halt-on-error-count N` on
   one line), and their keys' registry entries give ranges alone.
   Executed on the fake `r1` and an unreachable `d1`, `--no-daemon --nof
   --cmd 'show clock'`:

   ```text
   --tl 'd1 r1 r2 r3 r4 r5' --halt-on-error-percent 50          (serial)
      d1 connection_error; r1..r5 not_started_halt                       exit 103
   --tl 'r1 r2 d1 r3 r4 r5' --halt-on-error-percent 50
      no halt (1 failed of 3 ended)                                      exit 101
   --tl 'r1 r2 d1 r3 r4 r5' --dp --workers 2 --halt-on-error-count 1
      d1 connection_error; r3, in flight, finished; r4 r5 not_started_halt
   --tl 'd1 r1 …' --dw --start-width 1 --max-width 1 --wave-gate-error-count 1
      the wave of 4 ran out; r4 r5 not_started_wave_gate                 exit 104
   --wave-delay 30        cli_option_value_invalid: --wave-delay takes a duration such as 30s or 5m, not "30"
   --wave-delay 1d        the same; 1.5s, 500ms, 2m, 1h30m, 100us planned
   ```

   The operator agreed to an entry per option, its key, and what 0 means,
   the percent halt described as built, and asked for more: what unit a
   `--wave-delay` duration is in, with three values; the auto formulas of
   the start and the ceiling, with the widths on 4, 8, and 32 logical CPUs;
   and how they compare with the host's maximum. Read in the code: the cap
   `dispatch.server-max-inflight` at 0 is `min(256, max(32, 8*CPUs))` over
   the effective CPUs, the ceiling's own formula. The draft:

   ```text
     --start-width N                A wave job's first width, and its floor
                                    (dispatch.wave-start-width; 0 is
                                    min(64, max(16, 4*CPUs)), CPUs the host's
                                    logical CPUs)
     --max-width N                  A wave job's widest wave
                                    (dispatch.wave-max-width; 0 is
                                    min(256, max(32, 8*CPUs)))
   …
     --wave-delay DURATION          A pause between waves
                                    (dispatch.wave-gate-timed-delay; 0s none): a
                                    number and its unit, h, m, s, ms, us, or ns,
                                    such as 500ms, 45s, or 5m, the parts
                                    combinable (1m30s); a bare number is refused
     At auto the wave widths follow the host's logical CPUs: with 4 a wave job
     starts at 16 devices and widens to at most 32; with 8, from 32 to 64; with
     32 or more, from 64 to 256. The ceiling's formula is also the host's cap,
     dispatch.server-max-inflight at 0 (32, 64, and 256 on those hosts): the
     device sessions in flight at once across every job and operator on the
     host. One wave job at its ceiling can fill the cap alone; beside other
     jobs its workers past the cap wait for a lease before they connect, so a
     ceiling above the cap adds workers and no sessions.
   ```

   The operator then set the additions aside until the hand-written
   sections are consolidated (item 7): the help keeps the entries first
   proposed, each option's key and what 0 means (the widths at 0 "from the
   host's CPUs", the delay "0s none"), and the draft above is the material
   for that item. Not taken: a pointer to [SCALE.md](SCALE.md) in place of the
   entries; changing the percent rule in a help change.

   Found while checking the words, taken as its own issue: the options do
   not hold the keys' ranges. `--wave-delay 2h` is planned where `--set
   dispatch.wave-gate-timed-delay=2h` is `config_value_out_of_range`
   (`0s..1h`); `--wave-delay -1s` reaches `execution_plan_invalid`;
   `--max-width 600` runs at 512 where `--set dispatch.wave-max-width=600`
   is `config_dispatch_wave_max_exceeds_absolute`; `--start-width 100
   --max-width 10` starts at 10 without a word.
5. *How `tools/mangen` reaches `internal/cli`.* Executed: a probe test
   added through `go test -overlay` (the tree untouched) walked
   `commandTable`: the top help and the eleven visible top-level words, 192
   to 11094 bytes, every subcommand of daemon, job, config, and setup
   sharing its word's text, the hidden `help` no page; exactly the twelve
   pages of item 1. `internal/cli` has no init function, and importing it
   takes `tools/mangen` from 14 of the module's packages to 59;
   `helplayout` exports `Style` and `Layout` alone. The operator agreed:
   `cli.HelpPages()` returns the twelve as `{Word, Text}` in the table's
   order; `helplayout.Roff` renders a help text's SYNOPSIS and DESCRIPTION
   with the terminal layout's classifier and holds the one roff escape,
   which prune's regions use too; `tools/mangen` works from a page table
   (path, marker source, regions), a word without its page refused, `-dir
   DIR` writing every generated page for `generated-clean` and the
   verifier. Not taken: the twelve constants exported; the generator as a
   test inside `internal/cli`; a built executable's `--help` as the
   source; prune's page rebuilt from its help text.
6. *The options and their keys' ranges and locks.* Executed: a global
   `/opt/karvi/config.toml` placed only inside `sudo unshare --mount` (a
   tmpfs over `/opt`; the host has no `/opt/karvi`), locking
   `dispatch.wave-max-width = 8` and `dispatch.wave-gate-timed-delay =
   "0s"`, the operator's runs:

   ```text
   --set dispatch.wave-max-width=64        config_lock_violation: … declared at /opt/karvi/config.toml:5
   --max-width 64                          planned: dispatch: wave start-width=16 max-width=64
   --set dispatch.wave-gate-timed-delay=5m config_lock_violation: … declared at /opt/karvi/config.toml:6
   --wave-delay 5m                         planned: "wave_gate_timed_delay_ns": 300000000000
   ```

   and an option already in the lock-aware layer:

   ```text
   --blind-wait 20m     config_value_out_of_range: … must be 0s..10m for execution.blind-wait at command-line
   ```

   The nine Dispatch options went to the planner beside the configuration,
   so a lock was passed and the ranges were clamped or left to the plan's
   validation (item 4's findings). The operator agreed: every option that
   stands for one key is that key's override in the lock-aware layer, the
   Dispatch options and `--dispatch` with its shortcuts among them; a lock
   refuses the option; the planner reads the keys alone; the two command
   line dispatch codes retired to `config_value_out_of_range` (their exit
   moving from usage to configuration, breaking, accepted);
   `--address-authority` outside the rule, a device's authority above its
   row. Not taken: the command line checking the ranges itself; clamping
   with a notice; `--dispatch` outside the rule. Found, for later: an
   override's error names its source `command-line` and not the option.
7. *The hand-written sections.* Executed and read: `internal/exitcode`
   defines 24 exit statuses with names alone, and no document says what
   each means (ERROR-CODES maps codes to exits); six options in four words
   take a DURATION (`--blind-wait`, `--wave-delay`, `daemon --after` and
   `--start-timeout`, `watch --refresh` and `--stale-after`) through one
   parser rule; karvi reads `/etc/karvi/config.toml` then
   `/opt/karvi/config.toml` (the only place for locks), `KARVI__SECTION__KEY`,
   `NETUSER`, `NETPASS`, `NETENABLE`, `NO_COLOR`, `TERM`, `COLORFGBG`, and
   `HOME`, none of them in a help text; README and OPERATIONS hold the
   per-word material, and the package installs neither. The operator
   agreed: `karvi.1` states once what the words share (CONFIGURATION,
   VALUES with DURATION and N, ENVIRONMENT, FILES, EXIT STATUS); the top
   help gains the sentence on key-backed options; each word's page writes
   only what its help does not state, ends with SEE ALSO naming `karvi(1)`,
   and restates its guide's section, which says so; `karvi-run.1`'s
   DISPATCH carries item 4's set-aside material (the auto widths and their
   values on 4, 8, and 32 logical CPUs, the cap, the halts and gates as
   built, the delay); the per-word sections drafted against the build.
   Not taken: the shared sections on every page; the duration's form in
   each DURATION entry; width tables in the help; pointers to the guides
   in place of the facts; pages for the guides' other material.
8. *The EXIT STATUS.* Executed:

   ```text
   $ karvi command --nof d1 show clock            exit 110   (the device's cause)
   $ karvi run --no-daemon --nof --tl d1 --cmd …  exit 101   (every device failed; a run is 101 still)
   $ karvi run --bogus                            exit 4
   ```

   and read: the 24 statuses have constants and names (the names in the
   records and the audit) and no meaning; the registry's codes set 2 (151
   codes), 4 (65), 6 (62), 112 (42, everything between the client and the
   daemon), and the rest; `determineExit` takes 111, then 106, 113, 114,
   102, 103, 104, 105, then 0, then 101 for a `run`, then another word's
   first failure with an exit. The operator agreed: `internal/exitcode`
   defines each status once with its name and a one-line meaning, a test
   holding the constants to it; `karvi.1`'s EXIT STATUS a third generated
   region from it, the choice of exit by hand above; `tools/errorcodegen`
   writing the same list into ERROR-CODES. Not taken: the meanings by hand
   in the page; the precedence generated; renaming `ExitPartialFailure`.

**Executed.** Section H, the help changes (items 3 and 4; item 7's sentence
moved to section K, where it becomes true for the Dispatch options). The
shape test, `helplayout.Irregular` over every help text, run through an
overlay against the committed `help.go`, failed on the three Host-key mode
lines and also on `  --dispatch serial|parallel|wave  --workers N` in `run`
and `crun`, which the review's scan had passed over (it skipped lines
beginning with a dash); both are gone in H. The 60 help outputs captured
from the lab build before and after: `login`, `command`, `run`, and `crun`
differ, under both colours, and nothing else:

```text
$ diff before/login.never after/login.never
65a66,72
>                                  The host-key policy (ssh.host-key-policy):
>                                  accept-new accepts and persists a new key and
…
85,89d91
< Host-key modes:
<   accept-new  Accept and persist a new key; reject a changed key (default)
…
$ grep -- --wave-delay after/run.always | cat -v
  ^[[36m--wave-delay DURATION^[[0m          A pause between waves
```

Section K, the Dispatch options as their keys' overrides (item 6), with
item 7's sentence in the top help. Under a global file placed inside
`sudo unshare --mount` as in item 6, the lab build:

```text
== locked: wave-max-width = 8, wave-gate-timed-delay = 0s
--dw --max-width 64       config_lock_violation: … lock "dispatch.wave-max-width" declared at /opt/karvi/config.toml   exit 3
--dw --wave-delay 5m      config_lock_violation: … lock "dispatch.wave-gate-timed-delay" …                             exit 3
--dw --max-width 8        config_lock_violation (an equal value too, as --set dispatch.default=serial is)              exit 3
== locked: default = serial
--dp, --dispatch=wave, --ds                         config_lock_violation: … lock "dispatch.default" …                exit 3
```

and without a lock:

```text
--dw --wave-delay 2h                      config_value_out_of_range: … must be 0s..1h        exit 2
--dw --wave-delay -1s                     config_duration_negative                           exit 2
--dw --max-width 600                      config_dispatch_wave_max_exceeds_absolute          exit 2
--dw --start-width 100 --max-width 10     config_dispatch_wave_max_below_start               exit 2
--halt-on-error-percent 101               config_value_out_of_range: … must be 0..100        exit 2
--set dispatch.wave-max-width=20 … --dw --max-width 64    dispatch: wave start-width=16 max-width=20
KARVI__DISPATCH__HALT_ON_ERROR_COUNT=1, --tl d1,r1        exit 102; with --halt-on-error-count 0, exit 101
a stream: --workers -1, show clock, --go   config_value_out_of_range, the next job run at --workers 1
```

The flag layer took Go `int` values as `config_type_error`; the new
configuration test found it before the lab did, and the command line
writes the integer keys as `int64`. `--halt-on-error-count 0` now turns a
configured halt off, where a 0 had fallen back to the configuration. A
lock refuses an option whose value equals the locked one, as it refuses
`--set` with it. The two command-line dispatch codes are retired at
v0.26.0, the expected next minor, as the registry's new rows are. Battery:
the seventeen suites on a lab build after K (19:13:59 to 19:17:23 UTC),
pass; `go test ./...`, vet, gofmt, and `make generated-clean`.

Section E, the exit statuses (item 8). The meanings were checked against
each status's codes in the registry before they were written, and three
drafts widened: 4 covers a file the command line names
(`commands_file_unreadable`), 5 a target file, an unknown platform, and an
empty selection as well as the inventory, 9 an action that needs root or
is not allowed (`setup_requires_root`, `telnet_not_allowed`). The test
parses `exitcode.go` for its constants and holds `Statuses` to them; run
against a copy without 114's entry it fails (`23 statuses, 24
constants`). `errorcodes.Validate` refuses a code whose exit is not
defined. [`docs/ERROR-CODES.md`](ERROR-CODES.md) opens with the table:

```text
| 101 | `ExitPartialFailure` | A run in which one or more devices failed or did not start, no halt or gate applying. |
| 102 | `ExitHaltErrorCount` | A run stopped starting devices at its failure count (dispatch.halt-on-error-count). |
…
```

`karvi.1`'s EXIT STATUS region is section G's, with the page table.
`go test ./...`, vet, gofmt, and `make generated-clean`.

Section G, the accessor, the renderer, the page table, and the twelve
frames. `Layout`'s line analysis moved into `analyze`, which `Roff` reads
too; the 60 help outputs and `karvi-prune -h` on a pipe and at a terminal,
captured before and after, are identical. `tools/mangen` takes `-src` and
`-dir` in place of `-input` and `-output`; `karvi-prune.8` regenerates byte
for byte, its markers now built from each region's source. The frames are
NAME, the marker pairs, and SEE ALSO, `.TH KARVI-RUN 1 "" "karvi"` as
prune's. Every page passes `groff -man -ww -z`. Rendered:

```text
$ man -l packaging/man/karvi.1
SYNOPSIS
       karvi [global-options] <command> [options] [payload]
DESCRIPTION
   Commands
       login  Open one interactive SSH session
       command, cmd
              Run commands on one device
…
EXIT STATUS
       0      ExitSuccess: Every device succeeded, or the command did what it
              was asked.
…
$ man -l packaging/man/karvi-watch.1        # a Usage line continued
SYNOPSIS
       karvi watch [--format tui|table|json] [--theme auto|dark|light|nocolor]
       [--color auto|always|never] [--refresh DURATION] [--stale-after
       DURATION] [--filter TEXT] [--sort KEY] [--once] [--help]
$ man -l packaging/man/karvi-setup.1
SYNOPSIS
       sudo karvi setup shared [--group NAME] [--mode 2770|2775]
       sudo karvi setup tab
```

The rules' lines into a simulated package root, gzipped:

```text
$ install -D -m 0644 -t ROOT/usr/share/man/man1 packaging/man/*.1      # thirteen pages
$ man -M ROOT/usr/share/man -w karvi run        → man1/karvi-run.1.gz
$ man -M ROOT/usr/share/man -w karvi setup      → man1/karvi-setup.1.gz
$ man -M ROOT/usr/share/man -w karvi-prune      → man8/karvi-prune.8.gz
```

`make generated-clean` with one generated line of `karvi-config.1`
edited: `packaging/man/karvi-config.1 … differ: byte 861, line 24`, exit
2; restored, exit 0. Tests: the page table and a missing page refused by
name (`karvi-watch.1 does not exist`); `Roff` over a text of every shape;
`HelpPages` against the table, every subcommand sharing its word's text.
`go test ./...`, vet, gofmt, and `make generated-clean`.

Section P, the hand-written sections, part 1: `karvi.1`. An opening
paragraph before the generated DESCRIPTION; CONFIGURATION, VALUES,
ENVIRONMENT, and FILES; the choice of exit above the generated list. Each
claim was read in the code and executed on the lab build:

```text
--config file, then KARVI__DISPATCH__ORDER=shuffle      value "shuffle", overridden: <builtin>, k2.toml:2
KARVI__… shuffle, run --order sorted                      dispatch: … order=sorted
KARVI__… shuffle, --set dispatch.order=random, --order sorted   order=random
KARVI__SPOOLDIR=…/sp                                      source: KARVI__SPOOLDIR
KARVI__BOGUS_KEY=1                                        config_unknown_environment
--config DIR (a.toml inside)                              source: …/cdir/a.toml:2
config show --explain dispatch.wave-gate-timed-delay      validation: 0–1h. lock: none
command --nof nosuchdevice.invalid show clock             exit 7
run --tl nosuchdevice.invalid,r1                          dns_nxdomain, exit 7 (planning refuses the set)
```

The layers are the defaults, the first existing global file (the only
place for locks), the operator's `~/.config/karvi/config.toml` unless the
global file sets `config.allow-user-layer = false`, each `--config` root (a
file, or a directory of `.toml` files), the environment, the options, and
`--set`; the home is the password database's. The private root is
`/opt/karvi/users/USER`, then `/var/lib/karvi/users/USER` where the site
made `users`, else `~/.local/share/karvi`; the trust store's `auto` is
`~/.local/share/karvi/known_hosts`. The first draft said `login` and
`command` exit 107 to 110; an unresolvable name exits 7 before the device,
so the paragraph says that any word exits with an earlier stage's status.

*Found, for later.* `NO_COLOR` is read by the watch screen alone: at a
terminal under `display.color = "auto"`, `NO_COLOR=1 karvi --help` prints
in colour. The page states it as built.

Part 2: `karvi-run.1` (DISPATCH, OUTPUT, REHEARSAL, EXAMPLES),
`karvi-crun.1` (COLLECTION, EXAMPLES), and `karvi-command.1` (OUTPUT,
EXAMPLES). DISPATCH carries item 4's set-aside material: the widths at 0
with their formulas and their values on 4, 8, and 32 logical CPUs, the cap
and how the ceiling compares with it, and the delay as a DURATION of at
most `1h`. Executed on the lab build:

```text
run --no-daemon --tl d1,r1 --cmd 'show clock'      exit 101; the folder's eight kinds of file
run --nof --tf DIR/failed-devices.txt --cf DIR/commands.txt   d1 alone; artifacts=none
run --tl r1 --cmd 'show clock' --dry-run           address, credential binding, transport, port,
                                                   "commands: 1 (command_plan_digest …)", dispatch line;
                                                   no daemon started
run --tl r1 --cmd 'show clock' --exercise          status: exercised, exit 0, exercise.json kept
run --tl r1,r2 --cmd 'show clock' --detach         exit 0, job_id and artifact_dir; job follow renders, exit 0
run --tl r1 --cmd 'show slow', SIGINT at 1.2s      client exit 113; the job completed, exit 0
run --tl r1,r2 --cmd 'show running-config' --fs=.cfg   r1.cfg, r2.cfg, "Building configuration..." kept
crun --no-daemon --tl r1,d1 --cd=. --fs=.cfg, crun.after a script
                                                   exit 101; replaced=1 kept=1; d1.cfg the old file;
                                                   the platform's list, the byte count and uptime dropped,
                                                   "Last configuration change" kept; commands.cisco_iosxe.txt,
                                                   no output.NAME.txt; the hook in the directory, r1.cfg on
                                                   stdin, KARVI_CRUN_*, KARVI_EXIT=101, KARVI_JOB_*
command --nof r1 --echo --cmd 'show clock'         "r1#show clock" before the block
cmd --nof r1 --cmd 'copy running-config startup-config' --expect 'Destination filename='
                                                   [OK], exit 0
```

The first draft said the dry run lists each device's commands; it lists
their count and digest, and the page says so. OPERATIONS "Rehearsal,
detach, and follow", "Dispatch", "The job's output files", and "The
collection run", SCALE "Related", and COLLECTION's related documents say
that the pages restate them.

Part 3: the remaining eight pages. `karvi-login.1` TRANSCRIPTS and HOST
KEYS; `karvi-stream.1` and `karvi-job.1` EXAMPLES; `karvi-daemon.1`,
`karvi-config.1`, `karvi-setup.1`, and `karvi-watch.1` FILES;
`karvi-version.1` nothing more. Executed on the lab build:

```text
login --record=DIR r1, driven under script     ! transcript=DIR/261003/r1-161737.log before and after;
                                               the .log and .meta.jsonl at 0640, folders 0750;
                                               no "Script started" line left
the trust store after accept-new               [r1]:38933 ssh-ed25519 …, mode 0600
ssh-keyscan -p PORT 127.0.0.1 | sed "s/^[^ ]* /[r1]:PORT /"   the line accept-new wrote
command r1 with another key for [r1]:PORT      host_key_changed, exit 109
--set ssh.host-key-policy=secure, command --address 127.0.0.1 newdev
                                               host_key_not_enrolled, exit 109; nothing enrolled
stream: --target r1, show clock, --go          one job; --quiet stream <file: the output alone
job follow JOB --format jsonl | tail -n 1      the summary document
job cancel JOB --reason '…' --follow           exit 113; "reason": "wrong change window"
config generate | config generate --minimal    199 key lines | 20 lines; to a file 0600, again
                                               config_generate_destination_unavailable, --force writes
daemon start --set daemon.shutdown-idle-timer=1m   msg="stopping: idle" idle=1m58s
                                               key=daemon.shutdown-idle-timer; the socket removed
sudo unshare --mount (tmpfs over /opt, /dev/shm, /etc/tmpfiles.d,
/etc/bash_completion.d): setup shared --group netops; setup tab
                                               /opt/karvi 755, shared and its three trees 2770,
                                               users 1770, /dev/shm/karvi 3770, scoreboards 3770,
                                               capacity 2770, the two files 644
--set watch.directory=/dev/shm/karvi/scoreboards, no scratch root
                                               the scoreboard in BASEDIR/state/scoreboards;
                                               watch --format table shows it; nothing on /dev/shm
```

The first draft of `karvi-setup.1` gave the mode to the three trees alone
and not to `shared` or the scratch root; both are stated now. LOGIN-
TRANSCRIPTS, SSH-HOST-KEY-POLICY, and OPERATIONS "The daemon's idle exit",
"The watch screen", and "Tab completion" say that the pages restate them.

*Found, for later.* (1) A login to the fake ended with `exit` exits 110
(`ExitConnectionFailure`): the fake closes the channel without an exit
status, OpenSSH reports a closed connection, and the login's classifier
takes it as a connection failure; whether an IOS XE device does the same is
a question for the device-qualification track, and the page states no exit
for a login. (2) The full reference configuration does not load: `config
validate` on `config generate`'s output, and on `configs/reference.toml`,
is `config_toml_syntax … table redefined: dispatch`, the renderer starting
`[dispatch]` again where the registry's dispatch rows are interrupted
(`platform-resolution` among them); the released v0.25.0 executable
generates the same.

**The sections, as committed.** The design records (`19b0119`); H
(`da8d049`) the host-key policy and the Dispatch options in the help, the
shape test; K (`c8fbac5`) the Dispatch options as their keys' overrides,
the top help's sentence; E (`599b6f6`) the exit statuses defined once; G
(`166fcd4`) `HelpPages`, `helplayout.Roff`, the page table, the twelve
frames, the install line; P in three parts (`3fa8bde` `karvi.1`, `2059f95`
run, crun, and command, `aa21556` the rest); and the close: README's
documents, the roadmap, and the changelog. Battery: the seventeen suites
on lab builds after K (19:13:59 to 19:17:23 UTC) and at the close
(20:31:10 to 20:34:29), pass; `go test ./...`, vet, gofmt, and `make
generated-clean` at each section.

**Not taken.** One page for every word; pages for the large words alone; section
8 for `karvi-setup`; a page per alias; an OPTIONS region from the entries alone;
the whole page generated; the twelve constants exported; the generator as a test
inside `internal/cli`; a built executable's `--help` as the source; the Host-key
modes kept as a section; a second column width; a pointer to
[SCALE.md](SCALE.md) in place of the Dispatch entries; the command line checking
the keys' ranges itself; clamping with a notice; the shared sections on every
page; the duration's form in each entry; the meanings of the exits written by
hand; the precedence generated.

**Roadmap.** `karvi.1` leaves Next; the reference configuration's doubled
`[dispatch]` table (found in part 3) enters it first. Found and left for
their own issues: `NO_COLOR` read by the watch screen alone; an override's
error naming `command-line` and not the option; a login to the fake ended
with `exit` reporting 110.

## 15. The reference configuration that does not load (2026-10-03)

The roadmap's first item, found while `karvi-config.1` was written ([chapter
14](#14-the-man-page-karvi1-2026-10-03), part 3): `karvi config generate` writes
a file `karvi config validate` refuses.

**What it gains.** A site's documented starting point is `karvi config
generate`, the full reference with every key, its default, and its
comment; it was refused at its first load. It waits on nothing outside the
tree.

**The review.** Against the tree at `3dca45c`, a lab build:

```text
$ karvi config validate configs/reference.toml        (config generate's output, the same bytes)
config_toml_syntax: … TOML line 244 column 1: table redefined: dispatch
the committed reference at 010a963 (the public root), karvi-v0.24.0, karvi-v0.25.0: the same refusal
config generate --minimal, configs/example.toml: load, warnings 0
```

`RenderReference` opened a `[table]` whenever the table changed in the
registry's row order. Two faults follow: the tables whose rows lie apart
are opened more than once (`[dispatch]` twice, `[output]` four times,
`[display.run]` twice), which TOML refuses; and the six top-level keys
(`basedir`, `sharedroot`, `tempdir`, `spooldir`, `freecheck`, `timezone`)
come after `[config]`, silently, until the first fault is gone:

```text
[config] … basedir = "/srv/karvi"   →  config_unknown_key: … config.basedir
```

No test loaded the reference; `generated-clean` compares it with the
generator alone. `configschema/registry_data.go`'s first line said "Code
generated from the fixed-key table by tools/configgen; DO NOT EDIT", where
its rows are written by hand (`7f17885` and before).

A renderer grouping the rows by table, run through `go test -overlay` (the
tree untouched):

```text
config validate grouped.toml                          warnings: 0   (37 tables, none twice; [config] at line 47)
config show --format json, loaded vs defaults alone   177 keys, equal
config show --explain basedir                         source: grouped.toml:6
                      dispatch.shuffle-key            source: grouped.toml:219
                      display.run.border              source: grouped.toml:488
```

**The rule settled.** The operator agreed: the reference is rendered table
by table, the top-level keys first and each table once, in the order of
its first row, with all its rows in registry order; a test in `configload`
loads it and holds every registry key read from its own line at its
default; `configs/reference.toml` regenerated (keys move, no value
changes); the registry's header says the rows are written by hand. Not
taken: reordering the registry (the next row added splits a table again);
dotted keys with no tables; a suite running `config validate` on the
generated file. Built as one section.

**Executed.** The renderer groups the rows (the overlay's code, now in
`internal/configload/render.go`); `configs/reference.toml` regenerated is
the overlay's output byte for byte, its lines the former ones sorted, less
five table headers and their five blank lines (42 headers to 37); the
schema is unchanged. The new test, run through an overlay against the
committed renderer, fails as the review did (`the reference does not
load: … TOML line 244`). On the lab build:

```text
$ karvi config generate site.toml; karvi config validate site.toml
warnings: 0
$ sed -i 's|^basedir = "auto"|basedir = "/srv/karvi"|' site.toml
$ karvi --config site.toml config show --explain basedir
value:      "/srv/karvi"
source:     site.toml:6
```

`go test ./...`, vet, gofmt, `make generated-clean`, and the k03 suite
(the one suite that runs `config generate`), pass. The roadmap's first
item leaves Next.


## 16. `NO_COLOR` (2026-10-03)

Found while `karvi.1`'s ENVIRONMENT was written ([chapter
14](#14-the-man-page-karvi1-2026-10-03), part 1): the watch screen alone reads
`NO_COLOR`.

**What it gains.** `NO_COLOR` is the common convention (no-color.org) by
which a terminal user turns colour off in every program at once; an
operator who set it got plain output from the watch screen and colour from
everything else. It waits on nothing outside the tree.

**The review.** Against the tree at `aded4f3`, a lab build, at a terminal
(`script`, the live screen at 40×120), `display.color` at its default
`auto`, colour sequences counted:

```text
                                   no NO_COLOR   NO_COLOR=1   NO_COLOR=1 + color always
karvi --help                            27            27              27
run --no-daemon / through the daemon     2 / 2         2 / 2           2 / 2
config colors                           24            24              24
karvi-prune --help                      11            11               –
watch (live screen)                     74             0               0   (--color always)
```

Every colour decision is `display.ColorEnabled(mode, theme, terminal)`,
which read no `NO_COLOR`; `watch_command.go` set the theme to `nocolor`
when it was set, which beat an explicit `--color always`. The convention
asks a program that colours by default to honour a non-empty `NO_COLOR`,
and lets a configuration or a per-invocation option override it.

**The rule settled.** The operator agreed: under `display.color = "auto"`,
a non-empty `NO_COLOR` turns colour off, in `display.ColorEnabled`, so
every path follows, `karvi-prune -h` (mode `auto` alone, still reading no
configuration) among them; `always` and `never` are explicit choices it
does not override, watch's `--color always` among them, its own override
removed; the `display.color` row's documentation, DISPLAY-CONFIGURATION,
and `karvi.1`'s ENVIRONMENT say so; a test of `ColorEnabled` per mode with
and without `NO_COLOR`; the matrix again after the change. `config colors`
under `NO_COLOR` shows each role's escape as text and no colour;
`--set display.color=always` shows them. Not taken: `NO_COLOR` over
`always`; `NO_COLOR` as a configuration layer; a variable of karvi's own.
Built as one section.

**Executed.** The rule in `display.ColorEnabled`; watch's own override
removed; the `display.color` row's documentation (the reference and the
schema regenerated); DISPLAY-CONFIGURATION states the rule, which its
`config colors` paragraph had called "the rule above" with no rule above;
`karvi.1`'s ENVIRONMENT entry. The matrix on the new build:

```text
                                   no NO_COLOR   NO_COLOR=1   NO_COLOR=1 + color always
karvi --help                            27             0              27
run --no-daemon / through the daemon     2 / 2         0 / 0           2 / 2
config colors                           24             0              24
karvi-prune --help                      11             0               –
watch (live screen)                    109             0             109   (--color always)
NO_COLOR= (empty), --help               27
```

The test of `ColorEnabled` covers each mode with and without `NO_COLOR`;
`go test ./...` passes with `NO_COLOR=1` in the environment as well, so no
test depends on the host's setting. Battery: the seventeen suites on a lab
build (21:03:02 to 21:06:20 UTC), pass; vet, gofmt, and `make
generated-clean`.


## 17. An override's error names its option (2026-10-03)

Found while section K was built ([chapter
14](#14-the-man-page-karvi1-2026-10-03), item 6): an option's value refused by
its key's range or lock is reported `at command-line`.

**What it gains.** An operator whose option is refused learns which option
it was. It waits on nothing outside the tree.

**The review.** Against the tree at `4eb961c`, a lab build:

```text
run … --blind-wait 20m           … must be 0s..10m for execution.blind-wait at command-line
run … --dw --wave-delay 2h       … must be 0s..1h for dispatch.wave-gate-timed-delay at command-line
run … --dp --workers 5000        … must be 0..4096 for dispatch.parallel-workers at command-line
--ipv4 config show --explain name.address-family-preference      source: command-line
under a global lock (sudo unshare --mount, a tmpfs over /opt):
run … --blind-wait 9s                  write blocked by lock "execution.blind-wait" … at command-line
run … --continue-device-on-error       write blocked by lock "execution.halt-device-on-command-error"
                                       … for execution.halt-device-on-command-error at command-line
--timezone Mars/Olympus …        display_timezone_invalid: … for display.timestamp at <builtin>
```

The flag layer recorded one source, `command-line`, for the 21 options
that set a key (`root.go`, `work_commands.go`, `activity.go`), where
`--set` names itself (`--set[2]`) and a file its line. The timezone is
checked inside the timestamp formatter's check, and its failure was
reported against `display.timestamp` and that key's source.

**The rule settled.** The operator agreed: the flag layer carries each
value with its option, named by its long name (`--fs` implying `--cd=.`
is `--fs`; `--dp` is `--dispatch`; `--continue-device-on-error` names
itself), in every message and in `config show`; an unknown zone is
reported against `timezone` at its source; tests for an option's source,
a lock's refusal, `--continue-device-on-error`, and `--timezone`. Not
taken: a second map of option names; each message in the option's words;
both sides of a cross-key check; `--dp` naming itself. Built as one
section.

**Executed.** `configload.FlagValue` carries each value with its option, and
the cli layer's writers go through one helper, `setKey`, with the option's
long name (`longName`); `--continue-device-on-error`'s write moved from
`prepareConfig` (which loses its parameter) to the command line,
`continueOptions`, where the operator's option and the `crun` word are told
apart: a `crun` under a lock of `execution.halt-device-on-command-error`
names `crun`, as it never typed the option. The zone's failure is the
`timezone` key's. On the lab build:

```text
run … --blind-wait 20m           … must be 0s..10m for execution.blind-wait at --blind-wait
run … --dw --wave-delay 2h       … must be 0s..1h for dispatch.wave-gate-timed-delay at --wave-delay
run … --dp --workers 5000        … must be 0..4096 for dispatch.parallel-workers at --workers
--timezone Mars/Olympus …        display_timezone_invalid: … for timezone at --timezone
KARVI__TIMEZONE=Mars/Olympus     … for timezone at KARVI__TIMEZONE
timezone = "Mars/Olympus" in a file   … for timezone at …/tz.toml:1
--ipv4 config show --explain name.address-family-preference      source: --ipv4
under the global lock:
run … --blind-wait 9s                  … for execution.blind-wait at --blind-wait
run … --continue-device-on-error       … for execution.halt-device-on-command-error at --continue-device-on-error
crun …                                 … for execution.halt-device-on-command-error at crun
```

Tests: an option's source in the snapshot, a range error, a lock's
refusal, and the zone (`configload`); the global options,
`--continue-device-on-error`, `crun`, a run without the option, and every
Dispatch option by its long name, `--dw` as `--dispatch` (`cli`). Battery:
the seventeen suites on a lab build (21:27:14 to 21:30:36 UTC), pass;
`go test ./...`, vet, gofmt, and `make generated-clean`.


## 18. How a login ends (2026-10-03)

Found while `karvi-login.1` was written ([chapter
14](#14-the-man-page-karvi1-2026-10-03), part 3): a login to the fake ended with
`exit` exits 110.

**What it gains.** A login the operator ended normally is not recorded as
a failure in its exit, its transcript's metadata, its audit record, and
the watch screen. It waits on one fact outside the tree: whether IOS XE
sends an exit status when a session ends with `exit`.

**The review.** Against the tree at `f275725`, a lab build, the fake, and
OpenSSH 9.6p1:

```text
ssh (plain) … then exit                    "Connection to 127.0.0.1 closed."   SSH_EXIT=255
karvi --debug login r1 … then exit         system SSH interactive session failed code=ssh_process_failed
                                           ssh_process_failed: exit status 255          KARVI_EXIT=110
ssh -E log -o LogLevel=VERBOSE:
  1 exit typed                    255   Authenticated to …; Transferred: sent 2364, received 1516 bytes
  2 the device's process killed   255   Authenticated to …; Transferred: sent 2316, received 1396 bytes
  3 nothing listening             255   connect to host 127.0.0.1 port 1: Connection refused
```

The fake sends no exit status when the session ends; OpenSSH treats a
channel closed so as 255; the login's classifier maps an unexplained 255
to `ExitConnectionFailure`. A device closing the session on `exit` and a
device dying mid-session are the same to the client, OpenSSH's own
verbose log included; only a failure before authentication differs. The
interactive login runs `ssh` at `LogLevel ERROR`, and the runbook had no
login row.

**The rule settled.** The operator agreed: a login's normal end is
qualified on the devices first. Row D15 (by hand) records plain `ssh`'s
exit after `exit` and `karvi login`'s, with the transcript's
classification. If the device sends a status, the fake learns to send one
and karvi is unchanged; if it closes without one, an interactive login
that authenticated and ended with the device closing the session is a
completed session, exit 0, with the notice `login_closed_without_status`,
"authenticated" read from OpenSSH's log (`-E` at `VERBOSE`), a device dying
mid-session ending 0 too; no code change now. Not taken: deciding without
the device; every 255 a success; the fake changed now.

**Executed.** The runbook's D15 (the steps, the evidence `D15/`, the account's
row in [section 1](DEVICE-QUALIFICATION-RUNBOOK.md#1-what-the-run-needs)), the
qualification matrix's session line, and the roadmap's device-qualification item
5 with the rule; DESIGN's entry in [section
5](DESIGN.md#5-transports-and-the-device-session). The operator then asked that
the instructions carry every point of the review: D15 now keeps OpenSSH's own
log at `VERBOSE` in a file (the lines the rule reads), karvi's debug stream in
`karvi.err`, a scratch trust store, the reading of each file, the fake's figures
for comparison, the line for `results.tsv`, and both laboratory devices. Its
steps, executed against the fake under `script`:

```text
ssh -tt -E ./ssh-verbose.log -o LogLevel=VERBOSE … ; exit     ssh.exit 255
ssh-verbose.log        Authenticated to 127.0.0.1 …; Transferred: sent 3380, received 2756 bytes
karvi --debug login --record=./transcripts … 2>karvi.err      karvi.exit 110, the session usable at the terminal
karvi.err              code=ssh_process_failed; ssh_process_failed: exit status 255
transcripts/…meta.jsonl  "exit_classification":"ExitConnectionFailure"
```

## 19. `errors.jsonl` (2026-10-03)

The operator's word: the job folder's file of device and command failure
details is `errors.jsonl`, where it was `failures.jsonl`, in the code,
the documentation, and the manual pages.

**What it gains.** The file's name says what an operator opens it for:
the errors of the job, device and command alike. Nothing waits on it.

**The rule.** One name per file, carried by everything shaped after it:
the file `errors.jsonl`, its switch `output.files.errors-jsonl`
(`KARVI__OUTPUT__FILES__ERRORS_JSONL`, `Since` 0.26.0), the execution
plan's `output.files.errors_jsonl`, the summary's `paths.errors_jsonl`,
and the Go names (`ErrorsJSONL`). The lists ordered by name take the new
name's place (before `failed-devices`). The old key is refused from every
layer with `config_key_removed`, as every removed key is, its hint naming
the new one. The registry stays 24 and the plan schema 10: both are
unreleased since v0.25.0 (registry 22, plan 9), so the rename rides on
their numbers; the plan's pinned digests moved. Not taken: the old key
kept as an alias (no backwards compatibility); the key left as
`failures-jsonl` beside a file named `errors.jsonl` (each key is shaped
like its file's name); a plan schema bump for an unreleased number. Left
as they were: the specification in the archive and the v0.24.0 release
evidence (`release/evidence/default-config.toml`), which record their
releases.

**Executed.** Against a lab build of the tree, the fake, and the
unreachable `dead`:

```text
$ karvi run --no-daemon --target r1 --target dead --cmd 'show bogus' --cmd 'show clock'   # exit 101
$ ls …/261003-182508-00
commands.jsonl commands.txt errors.jsonl failed-devices.txt manifest.json metrics.json output.dead.txt output.r1.txt summary.json
$ jq -c '{device: .device.name, command, status, code: .error.code}' errors.jsonl
{"device":"r1","command":"show bogus","status":"device_error","code":"device_command_error"}
{"device":"r1","command":"show clock","status":"not_attempted_prior_command_failure","code":null}
{"device":"dead","command":"show bogus","status":"connection_error","code":"native_session_open_failed"}
{"device":"dead","command":"show clock","status":"not_attempted_prior_command_failure","code":null}
$ jq -c '.paths | keys' summary.json
["commands_jsonl","commands_txt","errors_jsonl","failed_devices","manifest","metrics","summary"]
$ karvi --set output.files.errors-jsonl=false run --no-daemon --target r1 --cmd 'show bogus'   # no errors.jsonl
commands.jsonl commands.txt failed-devices.txt manifest.json metrics.json output.r1.txt summary.json
$ karvi --set output.files.failures-jsonl=false config show                                  # exit 2
config_key_removed: removed in v0.26.0; the file is errors.jsonl now; its switch is output.files.errors-jsonl for output.files.failures-jsonl at --set[2]
```

The environment variable and a file's `[output.files] failures-jsonl` are
refused the same way, at `KARVI__OUTPUT__FILES__FAILURES_JSONL` and at the
file's line. Changed: `internal/output` (the file and the store's handle),
`executionplan`, `internal/planner`, `internal/jobexec`, the registry row and
the removed-key table, the plan schema, the generated reference and
configuration schema, the native and k03 suites, OPERATIONS, DESIGN,
ARCHITECTURE, the runbook, `karvi-run.1`, and [chapter
12](#12---cd-and---fs-for-run-and-command-2026-10-03)'s listing.

## 20. The documentation as HTML: the converter and the links (2026-10-03)

The roadmap's Next item 1, on the operator's word: a script that converts
the documentation to HTML with an index and a left column of links, the
output a build product.

**What it gains.** The documents read in a browser on any host, a site's
intranet or a laptop without GitHub or a Markdown viewer. The package's
contents (Next 2) wait on it, to install the Markdown or the HTML under
`/usr/share/doc/karvi`. It waits on nothing.

**The review.** Against the tree at `f456a0f`: 32 tracked Markdown files
outside `vendor/` (seven at the root, 21 in `docs/`, `examples/README.md`,
three in `release/`), 323 headings, about 1,100 table lines, raw HTML only in
the README's banner `<img>` and ERROR-CODES' generated comment, and no
Markdown link at all: a document cited another as a code span,
`` `docs/OPERATIONS.md` `` (166 times), 25 of them with a section (a quoted
heading, "section N", "§N"), beside a few bare names in prose. The host has
pandoc and no Python Markdown; no vendored module converts Markdown.
goldmark v1.8.6 with its GitHub extension, in a scratch module, converted
all 28 root and `docs/` documents:

```text
CREDENTIAL-CSV.md   tables=11  rows=87   (10 by a grep for separators: one table is indented in a list item)
SCALE.md            tables=8   rows=51   (7 by the grep: the CPU band's table is in a list item)
ERROR-CODES.md      tables=6   rows=713
…                   no paragraph begins with "|", no "**" left unrendered
```

**The converter, agreed.** goldmark vendored (MIT, pure Go, no
dependencies of its own, about 13,700 lines), used by a command under
`tools/` alone, never by a shipped executable. Not taken: pandoc (not a Go
build dependency, its output varies by version); a hand-written converter
(tables in list items, fenced code in lists); the HTML committed. A module
nothing imports is dropped by `go mod tidy`, so goldmark enters with the
converter's section.

**The scope, agreed.** Every tracked Markdown file; `vendor/`'s five are the
modules' own and stay out.

**The links, agreed.** The operator asked that the span references become proper
links and that the documentation cross-reference where it applies. The rule
([DESIGN section 16](DESIGN.md#16-build-verification-and-release)): a reference
to a document is a relative link with the span as its text; a name with a
section links to that heading's GitHub id, the qualifier inside the link; a
numbered section or chapter links to its heading; fenced code, a document naming
itself, a manual section (`karvi-setup` in section 8), and the archive
(`REMOVED-LOG.md`) stay text. Not taken: links added by the converter alone;
every key and error code linked to its entry.

**Executed.** A script turned 112 paragraphs' references into links (a span may
cross a line, so it worked by paragraph), then 38 numbered references by
hand-checked list: each a document's own (COLLECTION's, CREDENTIAL-CSV's,
EXAMPLES' chapters) or another's (OPERATIONS' table of CREDENTIAL-CSV sections,
ARCHITECTURE's "section 11", DOWNLOADS' "§10" of BUILD-HOWTO, [chapter
18](#18-how-a-login-ends-2026-10-03)'s DESIGN "section 5" and runbook "section
1"). A check resolves every relative link to a tracked file and every anchor to
a heading id:

```text
214 relative links, 0 unresolved
README.md with #upgrade made #upgrades, docs/SCALE.md made SCALES.md:
BAD anchor README.md docs/OPERATIONS.md#upgrades
BAD file README.md docs/SCALE.md
214 relative links, 2 unresolved
```

A section named in quotes after its document's link was a second form the
first pass had not taken (SCALE's `docs/OPERATIONS.md` ("The job's output
files", "The spool directory", …)): 12 more, each linked to its heading,
ROADMAP's "Next" and "Later" among them.

**The width.** The links had lengthened lines past the width the documents
keep (DESIGN's 99th percentile is 80 columns, OPERATIONS' 79): prose lines
over 80, outside code, tables, and HTML, were 70 in 15 files before and 213
in 30 after. On the operator's word, every paragraph and list item holding a
line over 80 is rewrapped to 80, those from before the links included: the
list item's indentation kept, a link's target never broken, no line begun
with a word Markdown would read as a list marker, heading, or quote, and a
paragraph with a hard break or a code span holding two spaces left (none
was). ERROR-CODES' one long line is rewrapped in its generator
(`internal/errorcodes`). pandoc rendered every file before and after the
rewrap; the two are equal with whitespace collapsed, and a wrap made to open
a list in a copy is told:

```text
rewrapped units: 183, then 7 after the quoted titles
render check: 31 files equal; SCALE.md with "\n- the" made: differs
prose lines over 80: 70 before the links, 213 after, 8 now
relative links: 229, 0 unresolved
```

The eight are four headings (chapters 3, 7, 9, and 10 here; a heading is
one line, and its words are its anchor) and four lines that are one link
longer than the line (chapter 7's anchor, and three document links at
their indentation). The checks become the converter's own in its section,
the links against the ids the HTML carries.

**The converter's first decisions, agreed.** With the links pushed
(`5027666`), GitHub's Markdown API (`POST /markdown`, mode `markdown`)
rendered the 32 documents: its 304 heading ids equal the rule the links
were made by, every one. goldmark's own ids differ in 6, an underscore
made a hyphen (`31-cisco_iosxe-…`, chapter 16's `16-no_color-2026-10-03`),
so the converter gives the headings GitHub's ids itself, pinned by a table
of awkward headings with the ids the API gave. The command is
`tools/md-to-html`; its output is the tree's parent's `html/`
(`/home/neteng/karvi/html` beside the tree `/home/neteng/karvi/karvi`),
never the tree; the pages mirror the tree (`html/docs/OPERATIONS.html`), so
a relative link means the same in both with `.md` made `.html`; images go to
`html/images/`; the main page is an index of its own, not the README, and
carries the README's image.

**The image.** It was a 2,498,962-byte PNG (1733 × 907) on GitHub's
attachment storage alone. A page that fetches it from there breaks offline
and asks GitHub at every reading, so its bytes are in the tree:
`images/karvi-viking-fleet-command.png`, as GitHub served them, mirrored to
`html/images/`, and the README's `src` is that relative path, which GitHub
renders the same. The source bundle packages the tree, so it carries the
image (the v0.25.0 bundle was 12,655,199 bytes). Not taken: fetching it at
build time (the network); the remote URL kept in the HTML; re-encoding the
artwork; `docs/images/`, whose paths would be rewritten on the way out.

**The rest, agreed.** The index's content (the image, the name, the README's
opening paragraph, the 32 documents in six groups with a line each from a
table in the tool, which refuses a tree whose Markdown files are not its
own); the page (the left column with every document and the current page's
sections, folded above the page on a narrow screen, one stylesheet, system
fonts, a dark set, no script, the README's `<img>` let through, a `#` link
on each heading, a footer naming the source and the commit); the
replacement (built and checked beside `html/`, then renamed into place;
only a missing, empty, or marked `html/` is replaced); the check (every
link of the written pages, the index and the column included, a file of
the site and an id on its page, in `go test` too). The operator added:
every link and image relative, so the directory can be copied anywhere,
`index.html` the way into the documents and `images/`, and an `index.html`
in `images/` so a server lists no files.

**Executed.** goldmark v1.8.6 vendored (`vendor/github.com/yuin`, 12,840
lines; `go list -deps ./cmd/...` names none of it); `tools/md-to-html`
built, then `make html`:

```text
md-to-html: 34 pages and 3 other files in ../html
the heading ids of 32 pages against the 304 GitHub's API gave: 0 files differ
a second run: html/ a new directory (inode 2384004 to 2384047), a stale page gone,
  no html.new-* or html.old-* beside it
HTMLDIR=…/foreign (a file of its own, no marker):
  md-to-html: …/foreign holds files and was not made by md-to-html (no
  .md-to-html); it is not replaced: move it away or name another -out
```

Its tests pin the ids to GitHub's for 17 headings (underscores, code
spans, emphasis, a link, accents, a tab, three repeats and a "Repeated 1");
show the check reporting a missing anchor, a missing page, a missing image,
an absolute path, a file URL, a link out of the site, a link to a Markdown
file, a missing same-page anchor, and a repeated id; and show the
replacement refusing a foreign directory and a symbolic link, using an
empty one at 0755, and leaving the site as it was after a failed check. Made
to fail, they did: the id rule with an underscore made a hyphen
(`` "16. `NO_COLOR` (2026-10-03)": id "16-no-color-2026-10-03", GitHub's
"16-no_color-2026-10-03" ``), and SCALE's link to OPERATIONS' "Retention"
broken (`docs/SCALE.html: href "OPERATIONS.html#retentions" names no
heading of docs/OPERATIONS.html`). The roadmap's item is closed; the
package's contents (now its Next item 1) choose between the Markdown and
this HTML.

**Every directory a page.** The operator then asked that each directory of
the site below its root hold a minimal `index.html` sending the browser to
the parent, by a refresh and a short script in the head, with a blank body
for a crawler, so no server lists a directory and no browser shows an
error; `images/`' page, which had linked back, became the same. The target
is the parent's `index.html`, not the bare directory: a copy opened from
the disk (`file://`) sent to `../` shows the browser's own listing of it.
The page is also `noindex`. The tool makes one for every directory its
files fall in (a deeper one climbs a level at a time), refuses to put one
over a document's page named `index.html`, and its check reads the
refresh's target as a link. The index's footer link to `images/`, now a
way back to the index, was removed; the index shows the image.

```text
md-to-html: 37 pages and 3 other files in ../html
docs/, examples/, release/, images/: the same index.html, byte for byte:
  <meta http-equiv="refresh" content="0; url=../index.html">
  <meta name="robots" content="noindex">
  <script>location.replace("../index.html");</script>
  <body><p>&nbsp;</p></body>
```

## 21. The release 0.26.0, and `LICENSE.md` (2026-10-04)

The third public release, on the operator's word, carrying chapters 9 to 20;
before it, the licence made a document of the site. The release date is the
build identity's UTC date: the session ran on the evening of 2026-10-03 in the
operator's zone and past midnight in UTC.

**What it gains.** A site installs the shared scratch root, the prompts' line
editing, `--cd` and `--fs`, the manual pages, and the rest of chapters 9 to 20
from a published artifact, with the documentation and its licence readable as
HTML beside the tree.

**The licence, as done.** The operator asked for `LICENSE.md` in the HTML and a
link to it from README's License section. `LICENSE` was renamed `LICENSE.md`,
not copied: two copies of one text would drift, and GitHub reads
`LICENSE.md` as the licence as it read `LICENSE`. The converter titles a page
from its first top-level heading, so the text's first line, `MIT License`,
became `# MIT License`; the rest is the text unchanged. Its row in
`tools/md-to-html/docs.go` is in "The project", README's line is ``MIT. See
[`LICENSE.md`](LICENSE.md).``, and `NOTICE` names it. Nothing else named the
file: the debian `copyright` carries the text itself, and no release tool
copies it.

**The sequence, as run**, 51 minutes 31 seconds from the baseline's start to
the artifacts' end, about 27 of them the stop for the operator's review:

| Step | Wall (UTC) | Result |
|---|---|---|
| the baseline on a clean clone of `dev` at `3ab5a74` | 00:28:36 to 00:34:51 | gofmt, make, the release verifier, exit 0 each |
| the number in its eight places; the release-identity build | 00:35 | `BUILD_TIME=2026-10-04T00:00:00Z` given to every tool; the changelog's Unreleased block became the release's, under a lead paragraph naming what a site has to change |
| the compatibility example | 00:35:35 | the released v0.25.0 executable, copied out of `bin/` and checked against `CHECKSUMS.sha256` before the rebuild, started its daemon; this client read `compatible: false` on the version alone, its run was refused with `daemon_incompatible` (exit 112) before any job, the client's `daemon stop` ended it |
| 1/3 | 00:35:42 | `ee089d5` |
| the core evidence | 00:35:46 to 00:38:35 | 783 named tests across 79 packages, vet 0; the socket tests at a 25-byte `TMPDIR` exit 0, at 145 bytes **exit 1**: the release stopped for the operator |
| the fix, on the operator's word | 01:06 | `d4b89d1`, below |
| the core evidence again | to 01:08:01 | the same counts, both socket lengths exit 0 |
| the documents | 01:09:16 | `f1f1b6b` (2/3): `release/` from the v0.25.0 pattern; README's counter line, stale since registry 24 |
| the remaining evidence | 01:09:20 to 01:15:15 | the shipped checks exit 0, the release verifier exit 0, the checksums unchanged by its rebuild; the replay skipped |
| 3/3, the tag, `main` | 01:15:31 | `72bf32d`, `karvi-v0.26.0`, `main` at the tag |
| the artifacts | 01:15:34 to 01:20:07 | the bundle reproducible byte for byte and verified from its own archive; 15,449,238 bytes, 2.8 MB more than v0.25.0's for goldmark's vendored tree and `images/` |
| the push and the GitHub release | 01:33 | `dev`, `main` (a fast-forward from `39b2831`, the README image commit), and the tag pushed; release `karvi-v0.26.0` with the three assets, marked latest; the asset downloaded back matches |

**The socket-length failure.** Four `internal/cli` tests and sixteen
`internal/daemon` tests failed at the 145-byte `TMPDIR` with
`askpass_start_failed` (`listen unix …/askpass-….sock: bind: invalid argument`)
for a socket under `/tmp/yyy…/karvi-test-scratch-N/netops/`, its path past the
kernel's limit. [Chapter
9](#9-the-scratch-root-shared-the-capacity-ledger-the-roots-creation-and-setup-shared-2026-10-03)
(`fd5acf3`) had given each test binary a scratch root of its own, made by
`os.MkdirTemp("", …)` and so under `TMPDIR`, where the tests had used the host's
`/dev/shm/karvi`; its comment called the root short, which a long `TMPDIR` makes
false. The executables were not touched by it: their `tempdir` chain
(`/dev/shm/karvi/<user>`, `<basedir>/tmp`, `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`) never reads `TMPDIR`. The release stopped at the
finding, as the operator had asked of any error; a trial on the tree, then
reverted, showed the four socket packages passing at 145 bytes with the root
made under `/tmp`, and on his word that change was committed between 1/3 and
2/3. The executables and `CHECKSUMS.sha256` did not move, since the package is a
test helper.

**Executed.** The finding, the trial, and the published state:

```text
$ grep -E '^\[TMPDIR|^exit=' socket-tmpdir-qualification.log    # before d4b89d1
[TMPDIR length 25]
exit=0
[TMPDIR length 145]
exit=1
$ TMPDIR=$d go test -count=1 -mod=vendor ./internal/askpass ./internal/cli ./internal/ipc ./internal/daemon    # ${#d} = 145, the root under /tmp
ok  	github.com/robert-patrick-texas/karvi/internal/askpass	0.008s
ok  	github.com/robert-patrick-texas/karvi/internal/cli	13.947s
ok  	github.com/robert-patrick-texas/karvi/internal/ipc	0.056s
ok  	github.com/robert-patrick-texas/karvi/internal/daemon	26.073s
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease)"'
latest: karvi-v0.26.0 draft=false prerelease=false
$ curl -sL .../karvi-v0.26.0-source-linux-amd64.tar.gz | sha256sum | cut -c1-16; cut -c1-16 karvi-v0.26.0-source-linux-amd64.tar.gz.sha256
83408fcf77d2531b
83408fcf77d2531b
$ gh api repos/robert-patrick-texas/karvi/license --jq '"\(.path) \(.license.spdx_id)"'
LICENSE.md MIT
```

**Found on the way.** The compatibility example's script, rewritten from
[chapter 6](#6-the-first-public-release-0240-2026-09-30)'s shape, first ran
without making the base directory, and every command answered
`base_directory_unavailable` (exit 9); the script now makes it at 0700 before
the daemon starts. README's counter line still read registry 22 and plan 9 after
both had moved; the 2/3 sweep settled it, as it settles the release documents.
The suites' count is still seventeen.

**Not taken.** A copy of the licence beside `LICENSE`. A patch number for the
socket fix, or rebuilding 1/3 to put the fix before it: the fix is a test
helper's, the executables did not change, and the history shows where it was
found. Making the long-`TMPDIR` run optional: it is the evidence that every
Unix socket the tests open stays within the limit.

**Roadmap.** The package's contents, the roadmap's first item.

## 22. `docs/FILES.md`: every directory and file, shared and individual (2026-10-04)

The operator asked what `server.json` and `server.lock` under
`/dev/shm/karvi/capacity` are, whether there is one pair for the host or one
per operator, and what their permissions should be; then for one document
listing every directory and file karvi uses in shared and in individual mode,
with mode, owner, and group, and how karvi chooses the mode, or advice if such
a document already existed.

**What it gains.** An operator or an administrator looks up any path karvi
made, or should have made, in one place, and tells from a host's directories
which mode each place is in, without reading the code or six guides.

**The review.** The facts were spread: the shared trees, the scratch root, and
the private roots in [`docs/OPERATIONS.md`](OPERATIONS.md); the job's files
and the spool there too; the sockets and the state modes in
[`docs/ARCHITECTURE.md`](ARCHITECTURE.md); the storage layout in
[`docs/SCALE.md`](SCALE.md); the credential files' rules in
[`docs/CREDENTIAL-CSV.md`](CREDENTIAL-CSV.md); and a FILES list of nine
entries in `karvi.1`. None gave a file's owner and group, and none stated the
selection as one rule. A new document under "Reference", beside
[`docs/ERROR-CODES.md`](ERROR-CODES.md), was the answer, linked from README
and from OPERATIONS' shared trees.

**The rule, as the document states it.** There is no shared switch: each place
is chosen at each activity, its shared candidate first. A missing candidate is
passed by silently; one present but unusable is refused for the private root
and the three trees (the site made them for the operator, and a fall-through
would split the work), and passed by with one warning for the scratch root's
`scoreboards` and `capacity`. The spool, the trust store, and the daemon's
sockets are never shared. The operator's home is the password database's, not
`$HOME`.

**Executed.** The modes were taken from runs, not from the code: a lab build
of the four executables under `/var/tmp/nd.thgz` and one script as root in a
private mount namespace (`sudo -n unshare --mount --propagation private`),
with a tmpfs over `/opt`, `/dev/shm`, `/tmp`, `/etc/tmpfiles.d`, and
`/etc/bash_completion.d`. Each mode ran a `command`, a daemon `run`, a `crun`,
a `login --record`, and a system-transport `run` held three seconds, listed
during it; shared mode followed `karvi setup shared --group netops`, and the
second operator, `netops.test` (in the group `netops`), ran a job and a
collection after the first. The ledger after both:

```text
-rw-rw---- netops:netops 0 /dev/shm/karvi/capacity/server.lock
-rw-rw---- netops.test:netops 3 /dev/shm/karvi/capacity/server.json
drwxr-x--- netops:netops 140 /opt/karvi/users/netops
drwxr-x--- netops.test:netops.test 140 /opt/karvi/users/netops.test
drwx--S--- netops.test:netops 60 /dev/shm/karvi/netops.test
drwx--S--- netops.test:netops 40 /dev/shm/karvi/netops.test/sockets
```

One pair for the host, both `0660` in the operators' group: `server.json` is
rewritten through a temporary file and renamed, so it takes the last writer as
its owner, while `server.lock` is never replaced and keeps its creator. An
operator's private root under `users` is in the operator's primary group (the
`users` directory has the sticky bit, not setgid), and the operator's scratch
folder inherits the setgid bit and the operators' group from
`/dev/shm/karvi`.

**Found on the way.** Three things:

1. **The lab reached the real homes.** The first run set `HOME` to a lab
   directory; karvi takes the home from the password database, so the
   individual-mode activities made `/home/neteng/.local/share/karvi` (jobs, a
   trust store, the daemon's log) and the shared-mode trust store made
   `/home/neteng.test/.local`, neither of which existed before (their birth
   times were the run's). Both were listed and copied into the lab directory;
   the removal was refused by the session's permission check and left to the
   operator, who removed them. The later runs mounted a tmpfs over
   `/home/neteng/.local/share` and `/home/neteng.test` inside the namespace,
   so the defaults acted as they do and nothing reached the disk; a lab that
   needs the default places must cover the account's real home, since `HOME`
   moves nothing.
2. **`ssh.control-path-root` has no use.** Its directory is made at every
   activity and stays empty: the system transport runs `ssh` with
   `ControlMaster no` and `ControlPath none`, and the factory's `ControlRoot`
   field is read by nothing.
3. **`logging.file` and `logging.level` have no use.** Both are validated, and
   `logging.file-required` requires a path, but nothing opens the file or reads
   the level.

The document states both as they are (`docs/FILES.md`, a section removed with
the keys in chapter 39); what to do with them waits on the operator's word.

**Not taken.** A section of OPERATIONS in place of a document: the guide
explains how to operate, and an index of paths is looked up, not read. Modes
written from the code alone: the inherited setgid bits, the ledger's owners,
and the private root's group are what the kernel and the order of the writers
make, and only a run shows them. A longer FILES section in `karvi.1`: the man
page names the places, and the document holds the table.

**Roadmap.** The two settings with no use, removed or given their use, one
issue at a time.

## 23. The trust store under `basedir` (2026-10-04)

The operator asked whether the trust store is always the `known_hosts` file,
whether it is always made under the home in both modes, and what it takes to
put it in the operator's directory under `/opt/karvi/users` on a shared host;
then for the design of the first remedy offered, `auto` preferring
`<basedir>/known_hosts`.

**What it gains.** In shared mode an operator's private state already lives
under `/opt/karvi/users/<user>`: the daemon's sockets, state, and log, and the
fallbacks of the scoreboards and the ledger. The trust store was the one piece
left in the home. Under `basedir` the site sees, backs up, and for the `secure`
policy provisions every operator's store where it keeps the operators' roots,
and the home holds nothing of karvi's but the configuration. It waits on
nothing.

**The answers, as found.** The store is one file in OpenSSH's format, the only
one either transport trusts: the system transport's `ssh` configuration sets
`UserKnownHostsFile` to it and `GlobalKnownHostsFile` to `/dev/null`, and the
native handshake checks the same file; under `insecure` nothing is trusted and
the store is read only to warn of a change. Under `auto` it was
`~/.local/share/karvi/known_hosts` in both modes, `basedir` notwithstanding,
and it is made only under `accept-new` (at the first SSH activity), never
under `secure` (absent is `host_key_not_enrolled`) or `insecure`. A per-user
path took each operator's own setting, since `~` and a relative path resolve
against the home and the key has no `<user>` placeholder, and one store for
every operator is refused by the owner checks. Executed in a private mount
namespace after `setup shared`, the home under a tmpfs:

```text
[1] KARVI__SSH__KNOWN_HOSTS_FILE in the operator's environment; a daemon run
exit=0
drwxr-x--- netops:netops /opt/karvi/users/netops
-rw------- netops:netops /opt/karvi/users/netops/known_hosts
the home's karvi folder:
[2] one store for every operator in the shared tree (root's, 0660)
host_key_directory_owner: command failed for name:fake
```

and, before any setting, chapter 22's shared-mode run had left the second
operator's store alone in the home while its `basedir` was
`/opt/karvi/users/netops.test`.

**Issue 1, the rule, agreed.** Under `ssh.known-hosts-file = "auto"` the trust
store is `<basedir>/known_hosts`, `basedir` resolved as for every activity:
`/opt/karvi/users/<user>` or `/var/lib/karvi/users/<user>` where the site made
`users`, else `~/.local/share/karvi`, or an explicit `basedir` as given. An
explicit `ssh.known-hosts-file` is unchanged, `~` still the home. In
individual mode the file is the same as before. The directory rule stands
(operator-owned, not writable by group or others): `users/<user>` at 0750 and
the XDG root at 0750 pass, and a site-made `basedir` writable by its group is
refused for the store as it was when named explicitly. The execution policy
records the configured word, not the path, so no plan, digest, or schema
moves. `hostkey.Resolve` takes `basedir` for `auto`, the home only for `~`;
its callers (the two transports, login, the exercise) pass it.

**Issue 2, a store left in the home, settled by the operator.** Nothing is
done about it: no refusal, no move, no fallback. The operator removes the
earlier stores on the production host, installs the release, and lets
`accept-new` enroll the devices afresh, which this stage accepts; breaking
changes are not a cost until the operator says so.

**Issue 3, finding the path, agreed.** `karvi config show --explain basedir`
and `karvi config show --explain ssh.known-hosts-file` each add `resolved:
PATH`, the path the next activity would use, found by the same rule without
creating anything (the `basedir` resolver makes the folder it picks, and the
store's resolver creates the file under `accept-new`, so each gets a twin that
only names the path, the candidates shared). The view had nothing to show:

```text
$ karvi config show --explain basedir
key:        basedir
value:      "auto"
source:     <builtin>
default:    "auto"
...
```

The enrollment recipe of
[`docs/SSH-HOST-KEY-POLICY.md`](SSH-HOST-KEY-POLICY.md) takes its path from
the line:

```bash
STORE=$(karvi config show --explain ssh.known-hosts-file | sed -n 's/^resolved: *//p')
```

Limited to the two keys; the same line for every other place key (`tempdir`,
`spooldir`, the three trees, the scoreboards, the ledger, the daemon's socket)
is a roadmap item, so that an operator reads from the host itself each place
[`docs/FILES.md`](FILES.md) describes.

**Not taken.** A `<user>` placeholder in `ssh.known-hosts-file`, set once in
the global file: it would leave each site to write the rule `basedir` already
applies. A new command word for paths. The rule repeated in shell in each
site's scripts. A refusal, a move, or a fallback for a store an earlier
release left in the home (issue 2).

**Built**, each section committed on the operator's word: the design
(`c17548b`); the code (`8923c02`): `osutil.chooseBaseDir` holds the private
root's rule, read-only, with `ResolveBaseDir` making what it picks and
`BaseDirPath` only naming it; `hostkey.Resolve` takes `basedir` and
`hostkey.StorePath` names the store; the two transports, login, and the
exercise pass `basedir`; `Snapshot.Explain` takes a `Resolver` from the cli
layer, which answers for the two keys alone; the registry's text follows;
`host_key_trust_store_candidates_exhausted` is retired at v0.27.0, one
candidate being left; the documents and the suites (`61472e7`): the host-key
guide's table of places and its recipe on the `resolved:` line, SECURITY's
and BUILD-HOWTO's own outdated recipes replaced by a pointer to it, the two
manual pages, `scripts/lib/host.sh`'s `host_own_store` and
`host_store_digest` in place of four copies of the guard, and the host-key
suite's first run under a real `auto`.

**Executed.** On a lab build in a private mount namespace, the home under a
tmpfs, individual mode first and then after `setup shared`:

```text
== individual: before any activity
resolved:   /home/neteng/.local/share/karvi
resolved:   /home/neteng/.local/share/karvi/known_hosts
  ls: cannot access '/home/neteng/.local/share/karvi': No such file or directory
run exit=0
  -rw------- netops:netops /home/neteng/.local/share/karvi/known_hosts
== shared: before any activity
resolved:   /opt/karvi/users/netops
resolved:   /opt/karvi/users/netops/known_hosts
  ls: cannot access '/opt/karvi/users/netops': No such file or directory
run exit=0
  -rw------- netops:netops /opt/karvi/users/netops/known_hosts
== an explicit path
resolved:   /home/neteng/kh
```

The `resolved:` lines named both places before either existed, and `config
show` made nothing; in shared mode the store was made under `users`, the
individual phase's store in the home left as it was (issue 2). Verification:
gofmt, vet, every Go test, `make generated-clean`, the groff lint, and the
seventeen suites on the lab build (16:17:18 to 16:20:41 UTC), the released
`bin/` unchanged.

**Found on the way.** SECURITY and BUILD-HOWTO each kept an enrollment recipe
of their own that hashed the host field and wrote the address there, where the
guide requires the device's identity; one recipe is left. The guide had
stated the store's directory as `0700` while the code's rule is "not writable
by group or others" (the private root is `0750`). The exercise, described as
local and read-only, calls the host-key resolution that creates a missing
store under `accept-new`, as it did before; noted, not changed. A namespace
script's `kill %1` does nothing in `sh`, which has no job control, so the
fakes outlived the runs until stopped by their process IDs.

## 24. Jobs across Linux servers (2026-10-04)

The operator asked for the design of running jobs across generic Linux
servers, with an option to run each command over an SSH control path (one
connection, a non-interactive exec channel per command) in place of an
interactive login; then, during the session, for the removal of terminal
control characters from `login --record` transcripts, as the Linux shell's
colours must leave a recorded output.

**What it gains.** A command's own verdict: under exec each command returns
an exit status, with stdout and stderr apart, which no failure pattern can
match on a server's free text. Clean output, with no prompt to find, no echo to
remove, and nothing of the terminal or the login shell's start files. One
authentication for many commands. A use for `ssh.control-path-root`, which the
roadmap holds open ([`ROADMAP.md`](../ROADMAP.md), "Control sockets for the
system transport"). And the server fleet gets what the network fleet has (the
plan, the daemon, the records, `errors.jsonl`, the ledger, `watch`, `crun`)
without a second tool. It waits on nothing outside the tree: this host's
OpenSSH serves the executed examples, and the suites need a fake that answers
exec requests, built here. It needs the operator's facts about the servers:
how they authenticate, whether `sudo` is needed, and which shells they run.

**Executed: today.** A lab build under `/tmp/nd.7MvZ` (`basedir`, the trust
store, the spool, the scratch, the scoreboards, and the ledger all under it),
`karvi command 127.0.0.1 --platform linux` against this host's OpenSSH with
four commands. Over the system transport, with `ssh.pubkey-authentication =
true` (off by default), the operator's key logged in and the run exited 0 with
every record `succeeded`:

```text
'command': 'ls /nonexistent', 'status': 'succeeded',
'output': "\x1b[?2004l/usr/bin/ls: cannot access '/nonexistent': No such file or directory\n
           \x1b[?2004h\x1b]0;netops@nms: ~\x07\x1b[01;32mnetops@nms\x1b[00m:\x1b[01;34m~\x1b[00m$\n"
'command': 'false',           'status': 'succeeded'
'command': 'echo status=$?',  'output': '...status=1\n...'
```

Three faults: a failed command is a success (`linux` has no failure patterns,
and the shell hides the exit status); the output keeps bash's bracketed-paste
switches, the window title, and the coloured prompt, the trailing prompt left
in because the bytes carry colours the matched prompt does not, and the
`prompt` fields keep the title; the login shell's aliases apply (`/usr/bin/ls`
in the message). Over `scrapligo-v1` the same run is `authentication_failed`,
exit 108: the adapter offers password and keyboard-interactive alone, and this
host, like most servers, has `passwordauthentication no`, so `run`'s default
transport cannot reach a key-only server.

**Executed: one master, an exec channel per command,** plain OpenSSH with the
lab's trust store:

```text
[uname -s]        exit=0 stdout=Linux| stderr=
[ls /nonexistent] exit=2 stdout= stderr=ls: cannot access '/nonexistent': No such file or directory|
[false]           exit=1 stdout= stderr=
Master running (pid=645286)    -> -O exit, socket gone
```

This host's `sshd` has `MaxSessions 10`, the default: one connection carries at
most ten channels at once, and `linux`'s session cap is also 10.

**The issues, in the order proposed.**

1. Scope: one platform or one per distribution, and the fleet's facts.
2. Terminal text: the transcripts and the shell's output rendered as the
   terminal showed them (inserted at the operator's word; it and the shell
   mode's own output share one renderer, so they are one issue).
3. Where exec lives: a platform property, a transport, or a per-run option,
   and what selects it per device.
4. The record of an exec command: the exit status, stderr, the code of a
   non-zero exit, the device-error policy, the prompt fields.
5. Key authentication on both transports, and what the credential backends
   supply then.
6. The connection beneath exec: OpenSSH's ControlMaster (the sockets' place,
   the sweep, `ControlPersist`, the `~` bug) or the native transport's own
   channels over one connection; for one job or across jobs.
7. Privilege: `sudo` in place of `enable`.
8. What exec keeps of the shell model: blind sends, `--expect`, paging,
   session-init, exit commands, timeouts, cancel, the output limit, the spool.
9. `crun` for servers: collection commands and filters.
10. The fake and the parity run.
11. The daemon, the ledger (`MaxSessions` against the session cap), `watch`.

**Issue 1, agreed.** One built-in `linux` platform, no definition per
distribution; a class of servers that needs other collection commands, caps,
or ports is a `[platform.NAME]` alias with `driver = "linux"`, as `c9300` is
for IOS XE. The fleet's facts (authentication, `sudo`, shells) are still to
come from the operator and are taken where issues 5 and 7 need them.

**Executed: a recorded login.** `karvi login 127.0.0.1 --platform linux
--record`, driven through a pseudo-terminal: a coloured `ls`, a word corrected
with two backspaces, `exit`. The transcript, shown by `cat -v`:

```text
^[[?2004h^[]0;netops@nms: ~^G^[[01;32mnetops@nms^[[00m:^[[01;34m~^[[00m$ ls --color=auto -d /etc /bin^M
^[[?2004l^M^[[0m^[[01;36m/bin^[[0m  ^[[01;34m/etc^[[0m^M
^[[?2004h^[]0;netops@nms: ~^G^[[01;32mnetops@nms^[[00m:^[[01;34m~^[[00m$ echo helo^H^[[K^H^[[Klo^M
^[[?2004l^Mhelo^M
```

Every line ends in a carriage return, and the line editor's corrections are
backspaces and erase-to-end sequences. Deleting the sequences and the control
characters records a command never sent:

```text
netops@nms:~$ echo helolo
```

A prototype that applies them as the terminal does (a carriage return to the
line's start, a backspace one column left, erase to the end of the line, the
cursor moved within the line; every other sequence and control dropped, tabs
kept) gives what the operator saw:

```text
netops@nms:~$ ls --color=auto -d /etc /bin
/bin  /etc
netops@nms:~$ echo helo
helo
netops@nms:~$ exit
logout
```

The tree holds two partial removers and no renderer: `devsession`'s prompt
matcher removes CSI sequences alone (why the `prompt` fields keep the window
title), and `display.StripANSI` removes CSI and OSC for karvi's own colours;
neither applies a backspace, an erase, or a carriage return. The transcript is
rewritten once at the session's end (`transcript.StripScriptMarkers`, then its
SHA-256 for the metadata).

**Executed: the editing keys.** The operator asked whether the rendering
accounts for Ctrl-A and Ctrl-E, Home and End, and the like. The transcript
never holds the keys, only the far end's echo of them, so the question is what
the remote editor sends. A recorded login at 80 columns, each edit ending in an
`echo` whose output proves the command sent:

| Keys | The line model | The width-aware renderer |
|---|---|---|
| Ctrl-A, Ctrl-E, Home, End, the arrows, Delete | right | right |
| Ctrl-K, Ctrl-U, Ctrl-W, history (Up), Ctrl-R | right | right |
| a 95-character line typed through | right | right |
| Ctrl-A and an insert in a line wrapped past 80 | garbled: bash moved up a row (`ESC[A`) | `echo X` and 90 `b`, as its output |
| Ctrl-L, at an empty prompt and inside a typed line | the prompt doubled | `echo cleared` |
| a wrapped line: an insert, Delete, Ctrl-E | | `echo YZ`, 84 `c`, `!`, as its output |

A line longer than the terminal wraps with no control at all, so the width is
needed. `script(1)`'s advanced timing log (`-T FILE -m advanced`, util-linux
2.39 here) records it, with each resize between the output's byte counts:

```text
H 0.000000 COLUMNS 80
O 1.010129 4
S 0.300926 SIGWINCH ROWS=30 COLS=132
O 0.702328 5
```

**Issue 2, agreed.** One renderer of terminal text. It holds the line being
written as rows of the terminal's width: text wraps at the width, a carriage
return goes to the row's start, a newline ends the line on its last row and
moves down a row otherwise, a backspace and the cursor's left, right, and
column moves stay in the row, cursor up and down move between the line's rows,
erase in line, erase below, insert character, and delete character apply, the
screen cleared discards the unfinished line, and any other cursor positioning
ends the line; a finished line is written whole. Every other sequence and
control is dropped, tabs kept. A transcript is rendered at the session's end,
in the rewrite that removes the marker lines and before its digest, its widths
from the timing log, written into the scratch and removed after; no raw copy
is kept, and a session killed before its end keeps its raw bytes. The shell's
output and prompts in `command` and `run` are rendered by the same function on
every platform; the width each transport asks of the far end is checked when
built. The limits are stated in the guide: a key the far end does not echo
cannot appear, a full-screen program is its text in the order drawn, and a
device showing a long line as a scrolled window records the window. The fake
has no line editor, so IOS XE's editing is a laboratory question: a new
runbook row, D16, records it on the ISR and the Catalyst.

**Not taken.** Deleting the sequences (`echo helolo`). A line model without
the width. The operator's keystrokes recorded to rebuild each command
(`script --log-in`), which would write a password typed at a prompt that does
not echo. A raw copy beside the transcript, a switch to turn rendering off,
`TERM=dumb` asked of the server, and a terminal-emulator library.

**Executed: what selects behaviour per device.** The platform definition
already had a field for connection reuse, `control-master`, accepted,
validated (`config_platform_control_master_not_boolean`), and read by
nothing: the system transport always passes `ControlMaster=no`, and
ARCHITECTURE's sentence that a platform's `control-master = true` turns reuse
on is stale. The fake refuses every exec request (it records it and replies
false). A dry run over an inventory of a `linux` server, an alias of it, and an
IOS XE router shows the plan settling each target before any contact:

```text
- name:srv1: planned
  intended: ping=disabled transport=native port=22 platform=linux
- name:app1: planned
  intended: ping=disabled transport=native port=22 platform=appliance
- name:rtr1: planned
  intended: ping=disabled transport=system port=22 platform=cisco_iosxe
```

**Issue 3, agreed.** A platform field, `channel = "shell" | "exec"`: what
karvi asks of the SSH session channel. Built-in `linux` is `exec`, every other
built-in `shell`. Any `[platform.NAME]` table may set either word on any
driver, unchecked: the operator decides what a vendor's later releases accept
(an alias of `arista_eos` or `cisco_iosxr` with `channel = "exec"`), and a
device that refuses the channel fails with `ssh_session_channel_refused`. An
eighth built-in, `linux_shell`, is `linux` with `channel = "shell"`, its base
driver `linux`: an inventory row names it for a server whose security refuses
exec, so one job runs IOS XE devices, `linux` servers, and `linux_shell`
servers together, with no table. A definition that leaves `channel` unset is
`shell`, the case of a custom platform that inherits from no built-in. The
channel is resolved per target at planning, carried in the plan and the
manifest, and shown on the dry run's `intended:` line; no option sets it for
one run. A target over telnet whose platform says `exec` is refused at
planning, naming both (telnet has no exec). `login` stays interactive, `crun`
follows the platform, and `control-master` is removed with its error code.
NETCONF, which the word leaves room for, went to the roadmap at the operator's
word ([`ROADMAP.md`](../ROADMAP.md), "NETCONF").

**Not taken.** Exec as a transport or an implementation ID; a per-run
`--exec`; an admission list for `exec`; `session` as the field's name; a
boolean; `linux_shell` shipped as an alias in a configuration file.

**Executed: what an exec returns.** Through one OpenSSH master and over
x/crypto (the native transport's library), from a probe built outside the
tree:

| Command | OpenSSH through a master | x/crypto |
|---|---|---|
| `echo warn >&2; echo data` | 0, stderr `warn` | 0, stderr `warn` |
| `kill -TERM $$` | 255, as its own failures | status 143, signal `TERM` |
| `exit 300` | 44 | 44 |
| `cat`, no stdin | 0 (end of input) | 0 (end of input) |
| `echo one; echo two >&2; echo three` | stdout `one three`, stderr `two` | |

The order between the two streams is lost, and OpenSSH's client reports a
remote signal as it reports its own failures (held for issue 6). Today's
device error, against the fake, for comparison: `status: device_error`, `code:
device_command_error`, category `device`, exit 107, and in the text file:

```text
Router#show bogus
% Invalid input detected at '^' marker.
! device_command_error: device reported a command error
! not sent: show version
```

**Issue 4, agreed.** Every record carries `channel`; an exec record adds
`exit_status`, `exit_signal`, and `stderr` with its size and digest, spooled
as `output` is, null on a shell record (record schema 3); exec output is kept
as the program wrote it. Exit 0 is `succeeded` whatever stderr holds; a
non-zero exit is `device_error` with `command_exit_nonzero`, a signal
`command_exit_signal`, a channel closed without a status
`command_exit_missing`, all `device`, exit 107. The failure patterns apply to
both streams after the status. The device-error policy is unchanged. The
record's prompt fields are empty with `prompt_source` `none`; the echo and
the text file show the inferred prompt, stdout, stderr, and a `!` line:

```text
srv1$ ls /nonexistent
ls: cannot access '/nonexistent': No such file or directory
! command_exit_nonzero: exited 2
```

A second spool per command reaches the record's write path, so the build is
measured at width (N=32) before it is committed.

**Not taken.** stderr folded into `output`; a pty under exec; a non-zero exit
as a success with a notice; a new status; accepted exit codes per command.

**The fleet's facts, from the operator.** The production fleet needs four
ways to authenticate: (1) the operator's own `~/.ssh/id_*` keys and no
password; (2) a username and a password, as for routers and switches; (3) a
key file mapped to one or more servers through a credential profile; (4) a key
and a password. (5) A key's passphrase is later work. Authentication stays as
flexible as for routers, with servers mapped to credential backends the same
way. The fallbacks: by default `NETUSER`, `NETPASS`, and `NETENABLE` serve no
Linux server; an option lets `NETUSER` and `NETPASS` serve them, with
`NETENABLE` as the `sudo` password when `NETSUDO` is not set; with no other
credential, the operator's username and `~/.ssh/id_*` keys are tried; and
where `sudo` needs a password, `NETSUDO` is tried. The first build is (1),
with `sudo` needing no password, as on this host (`sudo -n true` succeeds);
the rest follow. A credential helper executable (a script whose `export
NAME="value"` lines set karvi's credential environment) went to the roadmap
at the operator's word ([`ROADMAP.md`](../ROADMAP.md), "A credential helper
executable").

**Executed: credentials today.** A policy map rule `platform = "linux"` sent
`srv1` to a `servers` policy; `app1`, an alias with `driver = "linux"`, fell
to `default` (a rule matches the platform's name), and `platform = "app*"`
took it. The `env` backend fills `%s` with the operator's login name, case
kept: `SRV_netops_USER` answered for `srv1` and `SRV_SRV1_USER` did not, while
`examples/config.toml` said the device's name upper-cased; with one of its
variables set it answers, and a password it lacks is
`credential_password_missing`, no later source asked. The documents now
describe it as the code does ([`docs/OPERATIONS.md`, "The environment
backend"](OPERATIONS.md#the-environment-backend)).

**Issue 5 is split.** 5a is the shape of the four ways; 5b the first build,
the operator's keys.

**Issue 5a, agreed.** Servers take policies and backends as routers do. A
credential is a username with a password, a key, or both: the operator's keys
(1), a password (2), a key file a credential CSV row names in a new `keyfile`
column, its selectors assigning the key to one server or many (3), or a key
and a password, the key first and the password on partial success (4). A key
is a reference to its file, never its bytes: the plan, the package, and the
records carry its path and SHA-256 fingerprint, the connecting process reads
the file, and a `keyfile` passes the credential file checks. A key with a
passphrase is skipped with a notice. After the backends comes the platform's
`fallback`, an ordered list of `netvars`, `keys`, and `prompt`: the network
built-ins and `generic` `["netvars", "prompt"]` (today's), `linux` and
`linux_shell` `["keys"]`, an unset field `["netvars", "prompt"]`; the
operator's option is `[platform.linux] fallback = ["netvars", "keys"]`. For a
Linux server the enable field is the `sudo` password (`NETSUDO`, issue 7).
`ssh.pubkey-authentication` is removed: a credential with a key offers it, one
without offers none.

**Not taken.** A key's bytes in the credential package; two booleans in place
of `fallback`; the map matching base drivers; `ssh-agent` in the first build.

**Executed: the operator's keys.** OpenSSH's own default list (`ssh -G`):
`id_rsa`, `id_ecdsa`, `id_ecdsa_sk`, `id_ed25519`, `id_ed25519_sk`,
`id_xmss`, `id_dsa`. Lab keys beside the operator's one key, parsed with
x/crypto:

```text
keys/id_ed25519_enc: passphrase missing; public key from the file: SHA256:J6jEX/+bLIGrueLrn0QT8vdI/Uf87BZlHivwoEE2K5M
keys/id_rsa: ssh-rsa SHA256:tjK81d8rLOzNBc6td9LK3Rj+jI5BtTCmnvrCaaxo3Bc
/home/neteng/.ssh/id_ed25519: ssh-ed25519 SHA256:gqWb9XUFl9LR7ILFQuaLvkS1Esy9lHfYs8O1LZE8eDY
```

`ssh` given only named keys (`IdentitiesOnly=yes`, `IdentityAgent=none`, the
password methods off, batch mode) logged in with the operator's key and
refused an unknown one with `Permission denied (publickey,keyboard-interactive)`
and no prompt. A passphrase key the server does not accept is never opened,
so no passphrase is asked; one it accepts would ask the askpass helper, whose
classifier knows a password and refuses a passphrase (not executed: it would
need a key in the operator's `authorized_keys`). With two keys named,
OpenSSH's log at `DEBUG1` shows each offer and the key accepted:

```text
debug1: Offering public key: /tmp/nd.7MvZ/keys/id_rsa RSA SHA256:tjK81d8r… explicit
debug1: Offering public key: /home/neteng/.ssh/id_ed25519 ED25519 SHA256:gqWb9XUF… explicit
debug1: Server accepts key: /home/neteng/.ssh/id_ed25519 ED25519 SHA256:gqWb9XUF… explicit
Authenticated to 127.0.0.1 ([127.0.0.1]:22) using "publickey".
```

The server allows six attempts (`MaxAuthTries 6`), each key offered one.

**Issue 5b, agreed, as amended by the operator.** `ssh.identities` names the
operator's keys in order, by default `~/.ssh/id_ed25519`, `~/.ssh/id_ecdsa`,
`~/.ssh/id_rsa` (the operator's priority, strength and speed first), lockable
by a site. Each file present is judged at planning (the operator's own, no
group or other access, no passphrase, no hardware-backed key) and skipped with
`operator_key_skipped` when it fails; none left is
`credential_operator_keys_missing`. The credential is the operator's login name
and the keys' paths (`builtin-operator-keys`), the dry run showing each
fingerprint. The operator asked what a fingerprint comparison at the
connection would gain: nothing (whoever can replace the file holds the account,
and a key rotated during a long job would fail every remaining device), so
there is none; the connecting process reads the files as they are, and the
record names the key that authenticated, from OpenSSH's `DEBUG1` log or the
native adapter's signers. The system transport sets `IdentitiesOnly yes`,
`IdentityAgent none`, an `IdentityFile` per key, and no password methods
without a password; the native adapter offers signers. `sudo -n …` is written
by the operator until issue 7.

**Not taken.** A glob over `id_*`; bare file names; the order in the code; the
operator's own `~/.ssh/config`; `ssh-agent` first; the fingerprint comparison
(`credential_key_changed`).

**Executed: the connection beneath exec.** Ten `true` commands to this host:

| Way | Time, connection included | Authentications | A remote signal |
|---|---|---|---|
| a fresh `ssh` per command | 3,909 ms | 10 | 255; the client's `DEBUG1` log shows `rtype exit-signal` |
| one ControlMaster, an `ssh` client per command | 408 ms | 1 | 255; the client logs nothing, the master's log shows `exit-signal` (its channel numbers repeat) |
| one x/crypto connection, a channel per command | 211 ms | 1 | status 143, signal `TERM` |

A command's own `exit 255` logs `rtype exit-status` and `Exit status 255`; a
failure of `ssh` logs neither. OpenSSH names no signal, even at `DEBUG3`. A
first try showed empty logs: OpenSSH takes the first value of an option, and
an earlier `LogLevel=ERROR` on the same command line won.

**Issue 6, agreed.** One connection per exec device for its command list, a
channel per command in order, closed at the device's end; no `ControlPersist`
and no reuse across jobs, since a reused master would run a later job under the
earlier job's authentication. On `scrapligo-v1`, a session per command on
karvi's connection. On `system`, a ControlMaster per device session as karvi's
own child, an `ssh -S` client per command, `ssh -O exit` at the end; its socket
in `ssh.control-path-root` under a 16-hex-character name, a root too long for
the 108-byte limit refused at planning, dead sockets swept at the daemon's
start and at admission, the `~` bug fixed. On 255 the master's `DEBUG1` log
decides between the command's own 255, a signal (`exit_signal` `unnamed`), and
a connection failure. The roadmap's control-socket item is decided by this and
goes when built.

**Not taken.** A fresh `ssh` per command; masters kept across jobs; exec on
`scrapligo-v1` alone; OpenSSH's `%C` name.

**Executed: `sudo` without a terminal.** On this host `netops` has `(ALL)
NOPASSWD: ALL`. An account whose `sudo` asks was made for the test alone, as
root in a private mount namespace: a tmpfs at `/mnt` holding a copy of
`/etc/shadow` with a lab password hash for `netops.test` and a copy of
`/etc/sudoers` with one line for it, each bind-mounted over the original, and
a tmpfs over `/run/sudo`; nothing outlived the namespace.

| Case | Result |
|---|---|
| `sudo -n id -u`, no password needed (`netops`, over exec) | `0`, exit 0 |
| `sudo -n id -u`, a password needed (`netops.test`) | `sudo: a password is required`, exit 1 |
| `sudo -S -p "karvi-7f3a:" id -u`, nothing on stdin | `karvi-7f3a:`, `no password was provided`, exit 1 |
| the same with the right password on stdin | `karvi-7f3a:`, then `0`, exit 0 |
| `printf SECRET \| sudo -S -p "karvi-7f3a:" cat`, no password needed (over exec) | `SECRET-PASSWORD`: `sudo` asked nothing and the command read it |

**Issue 7, agreed.** The first build adds nothing: the operator writes `sudo
-n`, and a refused one is `command_exit_nonzero` with `sudo`'s message in
stderr. Later, with the password credentials: `--sudo` attaches to its
`--cmd`; the command runs under `sudo -S -p` with a random prompt; the
password is written once, only after that prompt appears on stderr; the prompt
is removed from the record; a second prompt is `privilege_failed`; the
password is the enable field, then `NETSUDO`, then `NETENABLE` under
`netvars`, and with none the command runs under `sudo -n`. The shell channel
keeps `--expect`.

**Not taken.** A password written blindly; rewriting a `sudo` the operator
wrote; a pty for the prompt; `SUDO_ASKPASS`.

**Executed: a command given up at its deadline.** Over x/crypto, a channel
running `sleep 31` closed after a second left the command running on the
server; a channel running `sleep 32` sent a `KILL` signal request first, and
the command was gone; the connection then served `echo still-usable`. Over a
ControlMaster, the `ssh` client running `sleep 47` killed after a second left
the command running, and the master served the next command; OpenSSH's client
cannot send a signal request. (The first probe's `pgrep -f` also listed the
calling shell, whose command line held the pattern; the second ran from a
script file. The leftover commands were ended.)

**Issue 8, agreed.** Under exec there is no first prompt (ready at
authentication or at the master's `-O check`, within the login's bound), and
no privilege step, paging, or exit commands. Session-init runs, a command per
channel, nothing carrying; no state carries between commands. Blind sends,
`\r` endings, `--blind-return`, and `--expect` are refused at planning for
exec targets; `--literal` is accepted. A command timeout: `scrapligo-v1` asks
for `KILL` and closes the channel, `system` kills its client with the notice
`remote_command_not_stopped`; it falls under the device-error policy, the
connection being usable. The device timeout, keepalives, and cancel are
unchanged; the output limit counts both streams, each spooled on its own.
`--sudo` reaches `linux_shell` as `sudo -p` without `-S`, the terminal's echo
off for the password.

**Not taken.** The declarations dropped silently; a timeout ending the device
under every setting; a pty to hang up a command; a remote watchdog.

**Executed: a server's collection.** Today, over the shell, `karvi crun
--target srv1 --cmd 'uname -r' --cmd 'cat /etc/missing' --cmd 'ip -br link
show lo'` replaced the file, and every block carried the shell's sequences and
prompt:

```text
! uname -r
^[[?2004l6.8.0-146-generic
^[[?2004h^[]0;netops@nms: ~^G^[[01;32mnetops@nms^[[00m:^[[01;34m~^[[00m$
```

A candidate list run twice over exec, a few seconds apart, without root: every
command exited 0, and only `uptime`, added as the control, differed. At the
operator's word `/etc/hosts` and `/etc/resolv.conf` left the list, `ip route`
became `ip route show table all` (the IPv6 routes and the `local` table, 18
lines here), and `uname -srm` became `uname -snrm` for the hostname (`Linux
nms.example.net 6.8.0-146-generic x86_64`); the amended list's two collections were
identical.

**Issue 9, agreed.** `linux` and `linux_shell` collect `cat /etc/os-release`,
`uname -snrm`, `ip -br address`, `ip route show table all`, and `systemctl
list-unit-files --state=enabled --no-pager --no-legend`, with no built-in drop
list. Under exec a block is stdout then stderr; a non-zero exit leaves its error
text and the file is replaced, the status kept in the record. Root's commands
are `sudo -n` in a site's list until `--sudo`.
[`docs/COLLECTION.md`](COLLECTION.md) gains `linux` in its two tables and a
section on servers.

**Not taken.** No built-in list; root-only commands; package lists; the two
`/etc` files; the exit status in the file.

**Executed: the fixtures' ground.** The fake is one x/crypto server whose
IOS XE persona answers a fixed table and refuses every exec request; fifteen
files outside `vendor/` name it. The vendored x/crypto (v0.26.0) has the
server's `PartialSuccessError`, so a key-then-password login can be tested
without a real server. The two transcripts captured in this chapter carry this
host's public IPv4 and IPv6 addresses in the login banner.

**Issue 10, agreed.** One fake, renamed `karvi-fake-device`
(`internal/fakedevice`) in a section of its own, with a Linux persona: an exec
table (the collection list, `fail N`, `both`, `big`, `bigerr`, `slow`, `signal
TERM`, `nostatus`, `sudo -n id -u`, exit 127 for an unknown command), key and
password logins and later both, and a shell for `linux_shell` with bash's
decorations under an option; it records exec lines, pty requests, channels, and
signal requests. The renderer's tests are byte fixtures, the captured
transcripts with documentation addresses and names. The parity run covers exec
on the four combinations with `exit_signal`'s difference pinned, and a
`linux_shell` row. The suites use the fake alone; a server's evidence is the
build's runs against this host's OpenSSH and new runbook rows for a production
server.

**Not taken.** A second fake; the `iosxe` name kept; the suites against the
host's `sshd`; the transcripts as captured; `exit_signal` excluded.

**Executed: a master whose parent dies.** A shell started a master (`ssh -M
-N`, not backgrounded by `-f`) and was killed with `SIGKILL`:

```text
parent 689402, master 689404, socket: /tmp/nd.7MvZ/o.sock
after SIGKILL of the parent: the master is still running, ppid 1
the orphaned master still serves
after SIGTERM of the master: the socket is gone
```

**Issue 11, agreed.** The ledger is unchanged: an exec device session is one
connection and one lease each against the host's and the device's caps,
`linux`'s staying 10; `MaxSessions` is never reached. The daemon (for `run`)
and the client (for `command`) start each master with a death signal from a
goroutine holding its OS thread; the sweep takes a socket left regardless. The
daemon checks the plan's exec rules; the execution plan's schema moves to 11
and the record's to 3. `watch` gains no column, its bytes counting both
streams; the audit names the key that authenticated; `metrics.json` is as it
is.

**Not taken.** A lease per channel; masters left to end with their parent; a
`watch` column.

**The design is complete.** Eleven issues settled, each a DESIGN entry and a
section of this chapter; the chapter stays open until the work is built, in
sections committed one at a time on the operator's word, and closes with the
build's own executed runs.

**During the build: the shell's width.** The renderer needs a width, and the
design said the width each transport asks of the far end would be checked when
built. Both ask for none: `scrapligo-v1` requests a pty of 0 by 0, as `ssh -tt`
does from a pipe. Executed, `ssh -tt` from a pipe to this host:

```text
stty size          ->  0 0
echo $COLUMNS      ->  80
echo rrrr…(100 r)  ->  ...$ echo rrrrrrrrrr…(100 r)^M     one line, no control inside it
```

**Agreed.** The shell's stream in `command` and `run` is rendered at no width
(nothing wraps; cursor up and down do nothing), and the transports keep asking
for no size: a command written whole comes back as plain text whatever width
the far end assumes, and the width matters only to interactive editing, a
recorded login's, whose timing log gives it.

**Not taken.** Rendering at 80; asking the far end for a width (it changes
what devices print); the width of karvi's own terminal.

**During the build: blanks at a line's end.** The renderer as built for
transcripts trims every trailing blank. Over the shell today, and in a recorded
login through the renderer:

```text
printf 'desc \n'      -> record: '\x1b[?2004ldesc \n\x1b[?2004h\x1b]0;netops@nms: ~\x07…$\n'
printf 'abc\b \b\n'   -> record: '\x1b[?2004labc\x08 \x08\n\x1b[?2004h…$\n'
transcript:  desc
             ab
```

Keeping the spaces the far end wrote gives `desc ` and `ab `: the configured
space kept, and the erase idiom's space left. Trimming gives `desc` and `ab`.

**Agreed.** One renderer with one option for a finished line's end: the shell's
output in a record keeps the spaces the far end wrote (a record is the device's
data), a transcript trims every trailing blank (what the operator saw). The
unfinished line, where prompts and declarations are matched, keeps its written
spaces in both.

**Not taken.** One rule for both; recognising the erase idiom.

**During the build: the channel before exec.** The platform's `channel`
arrives with the plan's schema 11, and the exec channel is built later, on
`scrapligo-v1` and then on `system`. Executed, a dry run over this lab's
inventory, with an alias `appliance` (`driver = "linux"`, `channel =
"exec"`):

```text
- name:srv1: planned
  intended: ping=disabled transport=native port=22 platform=linux channel=shell
- name:bast1: planned
  intended: ping=disabled transport=native port=22 platform=linux_shell channel=shell
channel_exec_unavailable: client planning: app1: platform appliance asks for an exec channel, which the scrapligo-v1 transport does not have yet; …
channel_exec_over_telnet: client planning: app1: platform appliance asks for an exec channel and the transport is telnet, which has none; …
```

**Agreed.** Built-in `linux` stays `shell` until exec is built on both
transports; until then a target whose platform says `exec` is refused at
planning with `channel_exec_unavailable`, and the daemon's plan check refuses
it too, so no exec target runs on a shell. The refusal is lifted per
transport as each is built, and the code goes with the last; never released,
it is deleted, not retired.

**Not taken.** `linux` exec from the start (every `linux` target without a
way to run until exec is built); an exec target falling back to the shell (a
record that looks like exec's without an exit status).

**During the build: the credentials' first build.** The platform's
`fallback`, `ssh.identities`, and `builtin-operator-keys`, before the
transports offer the keys. Executed, a dry run over a `linux` server, a
`linux_shell` server, and an IOS XE router with `NETUSER` and `NETPASS` set,
`ssh.identities` naming a lab key with a passphrase, a lab key at `0644`, the
operator's key, and an absent `~/.ssh/id_rsa`:

```text
warning: operator_key_skipped: operator key /tmp/nd.MlEH/keys/id_locked skipped: protected by a passphrase
warning: operator_key_skipped: operator key /tmp/nd.MlEH/keys/id_open skipped: mode 0644, not 0600 or 0400
- name:srv1: planned
  credential: bound 20261005T055915.472140-0400-2zmnvah6w9h7jap1d0fr (policy=default backend=builtin-operator-keys user=netops; value not displayed)
  key: /home/neteng/.ssh/id_ed25519 SHA256:gqWb9XUFl9LR7ILFQuaLvkS1Esy9lHfYs8O1LZE8eDY
  intended: ping=disabled transport=native port=22 platform=linux channel=shell
  finding: warning operator_key_skipped operator key /tmp/nd.MlEH/keys/id_locked skipped: protected by a passphrase
  finding: warning operator_key_skipped operator key /tmp/nd.MlEH/keys/id_open skipped: mode 0644, not 0600 or 0400
- name:rtr1: planned
  credential: bound 20261005T055915.472167-0400-04p54axrp4qwdw373htr (policy=default backend=builtin-env-fallback user=netuser; value not displayed)
```

`linux_shell` bound to the same grant as `srv1`. With only the two lab keys
and `id_rsa` listed, `credential_operator_keys_missing`, exit 6, listing each
file and what was found. Under `[platform.linux] fallback = ["netvars",
"keys"]` the server took `NETUSER`; with `NETUSER` alone it took the keys. A
live run over `scrapligo-v1` failed at the handshake ("the credential has no
password") with both notices on the first record and the key's path and
fingerprint in the manifest, as expected until the transports offer keys.

**Agreed.** Six points the build met: `netvars` fills the empty fields and
ends the walk only when they make a whole credential, a following `prompt`
fills the rest, a following `keys` replaces them, and when nothing ends the
walk the failure is the last source's that found something; a backend's
credential needs a password (it holds no key until `keyfile`), and
`config_ssh_auth_mechanisms_disabled` is retired, both password methods off
being a key-only site; a skipped key is also a warning line once at planning;
telnet passes `keys` over (`credential_password_missing`); the key files are
parsed in `internal/adapters/sshkey`, keeping x/crypto out of the credential
code. The operator also settled the system transport's `Include ~/.ssh/config`
for 5b: kept, and the key OpenSSH reports from its log is the one recorded,
since OpenSSH adds the included file's `IdentityFile` lines after karvi's
even under `IdentitiesOnly`.

**Not taken.** A partial `netvars` failing at once; keys over telnet; the
mechanisms check as "a password method must remain"; key parsing in the
credential code; the `Include` left out for a credential with keys.

**During the build: the method, not the key.** DESIGN had the record name the
key that authenticated, from OpenSSH's `DEBUG1` log written with `-E` into the
scratch. Executed, with a key this host refuses:

```text
-E e.log at DEBUG1:   exit 255, stderr: []      (empty)
  e.log:  netops@127.0.0.1: Permission denied (publickey,keyboard-interactive).
today, INFO, no -E:   netops@127.0.0.1: Permission denied (publickey,keyboard-interactive).
```

`-E` moves OpenSSH's errors off the stderr the system transport classifies and
the terminal `login` shows. On that stderr `DEBUG1` names the key
(`debug1: Server accepts key: /home/neteng/.ssh/id_ed25519 ED25519
SHA256:gqWb9XUF…`, 65 lines and 4.5 KB a session, none for keepalives), and
`VERBOSE` names only the method:

```text
Authenticated to 127.0.0.1 ([127.0.0.1]:22) using "publickey".
Connection to 127.0.0.1 closed.
Transferred: sent 3776, received 4776 bytes, in 0.8 seconds
```

**Agreed.** No `-E` file. The record names the method, `credential.auth`
(`publickey`, `keyboard-interactive`, or `password`), not the key: the system
transport's command sessions run at `VERBOSE`, the `Authenticated to …` line
taken from the stderr and kept from the diagnostics; the native adapter notes
the last of its callbacks called. Both transports try `publickey`, then
`keyboard-interactive`, then `password`, the last two answered with the
password, since some Linux servers allow keyboard-interactive and refuse
password. `login` stays at `ERROR` and names no method. Every
`command_completed` audit event names the method with the device username and
the backend, repeated per command as the policy and the transport are. The key
that authenticated went to the roadmap ([`ROADMAP.md`](../ROADMAP.md), "The
key that authenticated"). Executed after the build, over both transports to
this host, each record's `credential.auth` is `publickey`, and the audit:

```text
1 {"auth": "publickey", "backend": "builtin-operator-keys", "device_username": "netops", "selected_address": "127.0.0.1"}
2 {"auth": "publickey", "backend": "builtin-operator-keys", "device_username": "netops", "selected_address": "127.0.0.1"}
```

**Not taken.** `-E` into the scratch; the key in the first build; the method
as counts in `summary.json` or the job's closing audit event; the method on the
device's first audit event alone; `login` at `VERBOSE`, which would print the
closing lines on the operator's terminal.

**During the build: the fake's Linux persona.** The persona as built, run
from plain OpenSSH through one ControlMaster (`ssh -M -S`, the master at
`DEBUG1` with `-E`), a client per command:

```text
uname -snrm      exit 0    stdout "Linux fake 6.8.0-0-generic x86_64"
both             exit 0    stdout "to stdout"   stderr "to stderr"
fail 3           exit 3    stderr "failing with 3"
signal TERM      exit 255
nostatus         exit 255
sudo -n id -u    exit 0    stdout "0"
ls /nonexistent  exit 127  stderr "sh: 1: ls: not found"
slow, the client killed after 1s: exit 255; the next command served
fake:   left running: "slow"   connections=1 sessions=0   channels=9
master: rtype exit-status for six, rtype exit-signal for signal TERM, none for nostatus
```

One connection carried nine channels; the killed client left `slow` running,
as it left `sleep 47` on this host; and the master's log tells a signal from
a channel closed without a status, the ground of the system transport's 255
decision. Over x/crypto, a `KILL` signal request ended `slow` (status 137,
signal `KILL`) and the connection served the next command. `karvi command`
over `linux_shell` to the shell persona, plain and with bash's decorations,
recorded the same three outputs on both transports, `credential.auth`
`publickey`.

**Agreed.** Three points DESIGN left open: the shell's `exit` writes `logout`
and sends status 0, as a login shell does (the IOS XE persona still closes
without one); a command the shell does not know is bash's `-bash: NAME:
command not found`, while the exec table keeps `sh`'s; the options are
`-sudo-asks` (`sudo -n` refused) and `-decorations` (bash's bracketed paste,
title, and colours). The fake's stderr adds `signal: NAME`, `left running:
"LINE"`, and a closing `channels=N,…` line, the `connections=` line unchanged.

**Not taken.** The shell ending without a status as the IOS XE persona does;
one not-found message for the shell and exec; the channel counts on the
`connections=` line, which the suites match whole.

**During the build: the record's exec fields.** Record schema 3 came first,
before any transport runs exec: every record carries `channel`, a shell
record's exec fields null. Executed, a lab build's `karvi command` over the
fake's shell persona:

```text
{'schema_version': 3, 'command': 'uname -snrm', 'channel': 'shell', 'exit_status': None,
 'exit_signal': None, 'stderr': None, 'stderr_encoding': None, 'stderr_bytes': None,
 'stderr_sha256': None, 'prompt_source': 'observed'}
```

The record's line, which streamed one field from its spool, streams two: an
exec record whose stdout and stderr are each spooled, a large string, or a
small one, in every combination, writes the bytes of `json.Marshal` of the
whole record, compact and indented, and a stderr spool that changed is
`output_spool_mismatch`. At N=32 against the previous commit's build,
`commands.jsonl` grew 4.3 KB (the null fields) and the daemon's peak stayed
level (system 84 and 74 MB, `scrapligo-v1` 164 and 151 MB, noise).

**Agreed.** `stderr` carries `stderr_encoding` (`utf-8` or `base64`), since a
program's stderr can hold bytes that are not UTF-8, as its output can. On an
exec record a null `stderr` says the command did not run (its channel never
opened), an empty one that it ran and wrote nothing there; the text file and
the echo show `! not sent:` by it. The daemon IPC schema stays 10: the follow
frame carries the record as it is.

**Not taken.** stderr always UTF-8 with bytes replaced; a separate `ran`
field; the IPC schema moved with the record's.

**During the build: exec on `scrapligo-v1`.** A platform alias `fexec`
(`driver = "linux"`, `channel = "exec"`) over the native transport, against
this host's OpenSSH by the operator's key, `execution.command-timeout = 2s`,
`--continue-device-on-error`:

```text
hx$ id -un                   netops                         exit 0
hx$ echo out; echo err >&2   stdout out, stderr err         exit 0
hx$ ls /nonexistent          ls: cannot access ...          command_exit_nonzero: exited 2
hx$ kill -TERM $$                                           command_exit_signal: ended by signal TERM
hx$ sudo -n id -u            0                              exit 0
hx$ sleep 32                                                command_timeout; nothing left on the server
hx$ exit 300                                                command_exit_nonzero: exited 44
```

Every record's `credential.auth` was `publickey`. Against the fake's Linux
persona one connection carried a channel per command and no pty; `nostatus`
was `command_exit_missing`; at a 1-second timeout the fake recorded `signal:
KILL` for `slow` and nothing left running, and the next command ran; in the
same `run`, a `linux_shell` target's timeout ended its session as the shell's
rule says. An `--expect` or a trailing `\r` on an exec target stopped at
planning, exit 4; `--literal` passed; `--transport system` is still
`channel_exec_unavailable`. (A first probe for the killed `sleep` matched the
calling shell's own command line; the probe from a script showed it gone.)

**Agreed.** Four points the build met: at the output limit the command is
stopped as at a timeout, the record `output_limit_exceeded` with the first
limit bytes across both streams, the connection serving the next command; a
device that refuses the exec request is `ssh_session_channel_refused` as one
that refuses the channel, and the session ends; a channel closed without a
status is `command_exit_missing` only when the connection answers a keepalive
request within 5 seconds, a lost one keeping the session's codes; the
declarations' refusal is `channel_exec_declaration_refused`, a usage error,
from the client and the daemon's plan check alike.

**Not taken.** The limit ending the session as on a shell; a refused exec
request as a command's failure on a usable session; a missing status always
`command_exit_missing`; the daemon refusing the plan as
`execution_plan_invalid`.

**During the build: exec on `system`, its four points.** Before the build,
plain OpenSSH through one master against the fake's Linux persona, one client
per command (`/tmp/nd.MlEH/s8`). The master's own lines name the method that
authenticated, `Authenticated to 127.0.0.1 ([127.0.0.1]:45853) using
"publickey".` A master killed outright left its socket, and a client given it
logged `Control socket connect(…): Connection refused`, then connected and
authenticated by itself and exited 0 (the fake counted `connections=2`); with
`ProxyCommand=false` the same client exited 255 and the device saw nothing. On
255 with neither `rtype` line:

| Case | Client | The master's `DEBUG1` lines | The master after |
|---|---|---|---|
| `nostatus` | 255 | no `rtype` | answers `-O check` |
| the fake killed under `slow` | 255 | `Exit status -1`; `Connection to 127.0.0.1 closed by remote host.` on its stderr, not in an `-E` file | its socket already gone |
| an exec request refused (the IOS XE persona) | 255, stderr empty | `channel 2: chan_read_failed for istate 3` | answers `-O check` |

At `DEBUG3` the refusal shows as `mux request: exec`: OpenSSH queues `exec
request failed` to the client's stderr and loses it when the channel closes.
DESIGN had the master write its log with `-E` at `DEBUG1` into the scratch; the
operator asked whether the file and the level were needed, since 5c settled
the shell at `VERBOSE` with no file. With the master's stderr read and no
`-E`, every line the file held arrived, and the `closed by remote host` line
too. With the master at `VERBOSE`, `signal TERM`, `nostatus`, and `fail 255`
all exited 255 with no line between them; at `DEBUG1` each differs (`rtype
exit-signal`, none, `rtype exit-status`), and about 3 KB at the login and seven
lines a command follow.

**Agreed.** The master at `DEBUG1` with no `-E` file: karvi reads its stderr,
takes the method from its `Authenticated to …` line, each command's `rtype`
line, and the refusal line, passes OpenSSH's other lines to the bounded
diagnostics, and drops every other `debug1:` line. A client runs at `LogLevel
QUIET` with `ProxyCommand false`, reaching the device only through the master,
its stderr the command's alone. On 255 with neither `rtype` line, decided once
the master has written the command's `free: client-session` line, a master that
answers `-O check` is `command_exit_missing`, as `scrapligo-v1` decides by its
keepalive; `chan_read_failed for istate 3` is a refused exec request,
`ssh_session_channel_refused` with the session ending, as on `scrapligo-v1`, and
without it the case is `command_exit_missing`; a master gone is the session's
failure, its code from the diagnostics. A root longer than 73 bytes (107 less
`/`, the 16-character name, and OpenSSH's 17-character binding suffix) is
`control_path_root_too_long` at planning; a swept socket is logged
`control_socket_abandoned_removed`; a command stopped on `system` carries the
notice `remote_command_not_stopped`. The `~` in `ssh.control-path-root` was
`basedir`'s grandparent (`~/c8` under a lab `basedir` made `/tmp/nd.MlEH/c8`,
and under the default would make `~/.local/c8`), and becomes the home.

**Not taken.** `-E` files for the master and the clients; the master at
`VERBOSE`; a 255 with neither line always a connection failure; a refused exec
request always `command_exit_missing`.

**Executed after 8a, the socket's place.** OpenSSH served a master whose
socket was a 16-character name under a root of 73 bytes, and under 74 refused
it at the bind: `unix_listener: path "…/0123456789abcdef.gx9Z6FBLD6UnSCOE" too
long for Unix domain socket`. karvi with a 74-byte `ssh.control-path-root` and
the exec alias over `system` stopped at planning, exit 2:

```text
control_path_root_too_long: the control-path root /tmp/nd.MlEH/s8/rrrr…r is 74 bytes; a control socket's path must fit OpenSSH's 108-byte limit with its 16-character name and 17-character binding suffix, so the root may be at most 73 bytes; set ssh.control-path-root to a shorter directory
```

A `linux_shell` target under the same root ran, and at 73 bytes the exec
target reached `channel_exec_unavailable`, as 8b lifts. With a dead socket of
karvi's name, one of another name, and a live one in the root, a `command`'s
admission removed the dead one alone (`control_socket_abandoned_removed: removed
the abandoned control socket …/0123456789abcdef` under `--debug`), and a `run`'s
daemon logged the same at its start in `daemon.log`. In a private mount
namespace with a tmpfs over the home, `~/c8` was `/tmp/nd.MlEH/c8` with the
previous build and the home's `c8` with this one. The daemon's sweep first
resolved the private root, and the daemon tests that start a bare server made
`~/.local/share/karvi`; it now reads the places without making them
(`BaseDirPath`, `ControlPathRootPlace`), a root not yet made holding no socket.

**Executed after 8b, exec on `system`.** The alias `fexec` over `system`
against the fake, `execution.command-timeout = 2s`,
`--continue-device-on-error`:

```text
uname -snrm      succeeded                        exit 0
both             stdout "to stdout", stderr "to stderr"   exit 0
fail 3           command_exit_nonzero: exited 3
fail 255         command_exit_nonzero: exited 255
signal TERM      command_exit_signal: ended by signal unnamed
nostatus         command_exit_missing: closed without an exit status
slow             command_timeout, notice remote_command_not_stopped
ls /nonexistent  command_exit_nonzero: exited 127
fake:   connections=1 sessions=0   channels=8   left running: "slow"
```

Every record's `credential.auth` was `publickey`, read from the master's
lines. Against this host's OpenSSH as `hx`, the table of `scrapligo-v1`'s run
above gave the same records but for `kill -TERM $$`, `exit_signal`
`unnamed`, and `sleep 32`, given up at 2 seconds with the notice and found
still running under pid 1 (then ended). The same commands over both
transports to the fake differed in `exit_signal` (`unnamed` and `TERM`) and
the system transport's notice alone. With `karvi command` killed outright
under `slow`, its master ended with it (the death signal) and removed its
socket; with the daemon killed under a `run`'s `slow`, the same. The master
not ready within the login's bound is `command_session_prompt_timeout`, the
shell's code, its cause now naming the master's `-O check`. Lifting the
refusal for `system` left `channel_exec_unavailable` unused, and the code,
never released, is deleted. The roadmap's control-socket item, built, is
removed, and `docs/FILES.md` names the control sockets.

The run at width gained `CHANNEL=exec` (`scripts/output-scale-run.sh`: the
fake's Linux persona answering `big`, the same 5,256,000 bytes, a key of the
run's own as the operator's keys). At N=32, two rounds alternating with the
previous commit's build, the daemon's peak: exec on `system` 75 and 69 MB (the
previous build refuses it), exec on `scrapligo-v1` 95 and 80 MB before, 76
and 93 after; the shell on `system` 84 and 80 before, 83 and 75 after, on
`scrapligo-v1` 154 and 159 before, 130 and 172 after: level, the spread the
runs' own.

**Executed after 8c, built-in `linux` on exec.** The chapter's first run
again, `karvi command srv1` (built-in `linux`) to this host with `id -un`, a
line to each stream, and `ls /nonexistent`, over both transports: `netops`,
`out`, `err`, then `ls: cannot access '/nonexistent': No such file or
directory` and `command_exit_nonzero: exited 2`, exit 107, where the shell had
recorded `succeeded` with bash's sequences and the login shell's
`/usr/bin/ls`. The dry run reads `platform=linux channel=exec`, while
`linux_shell` and IOS XE keep `channel=shell`.

**Executed after section 9, a server's collection.** `karvi crun --target
srv1` (built-in `linux`, this host) and `--target bast1` (`linux_shell`) with
no command each wrote the five blocks, `! cat /etc/os-release` to `! systemctl
list-unit-files --state=enabled --no-pager --no-legend`, and the two files
differed in one line: `ip -br address` pads its columns, exec keeps the
trailing blanks, and the shell's last line before a prompt loses them, the old
rule. A site's list with `cat /etc/missing` replaced the file, its block `cat:
/etc/missing: No such file or directory`, the run exit 101; against the fake,
a list with `signal TERM` kept the previous file (`replaced=0 kept=1`). The
guide's alias example, `[platform.debian]` with `dpkg-query` and `sudo -n nft
list ruleset` added, collected both on this host. A daemon started with
another configuration answered the alias's device `platform_unknown`: the
daemon resolves the definition from its own configuration; with the daemon
stopped, the client's started one served it. `crun_platform_commands_missing`
no longer names `linux`, and `docs/COLLECTION.md` gains the servers' list in
its two tables and section 2.1.

**During the build: the parity run over exec.** Before the suite's cases, the
lab build at `9ca3808` against the fake's Linux persona (a login by key), each
case over `command` and `run` on both transports, compared by
`tools/paritycheck` as it stood:

| Case | The four streams | `paritycheck` |
|---|---|---|
| `uname -snrm`, `both`, `fail 3`, `signal TERM`, `nostatus`, `slow`, `ls /nonexistent`, `sudo -n id -u`, under continue | succeeded twice, `command_exit_nonzero`, `command_exit_signal`, `command_exit_missing`, `command_timeout`, `command_exit_nonzero` (127), succeeded; exit 107 and 101; one connection, 8 channels | record 3's `exit_signal` and message (`unnamed`, `TERM`); record 5's notice `remote_command_not_stopped` on `system` alone |
| `big`, `bigerr` under a 2,000-byte limit, then `uname -snrm` | `output_limit_exceeded` twice, 2,000 bytes on the one stream each, then succeeded; exit 111 | the same notice on records 0 and 1 on `system` |
| both streams past a 4 KB spool threshold | 219,000 bytes on each, succeeded | equal |
| `sudo -n id -u` refused (`-sudo-asks`), under halt | `command_exit_nonzero`, `sudo`'s message in `stderr` | equal |
| `linux_shell` over the shell persona, plain and with bash's decorations | every command succeeded, the outputs alike with and without the decorations, one pty | equal |
| an alias of `cisco_iosxe` with `channel = "exec"` (the IOS XE persona refuses every exec request) | `ssh_session_channel_refused`, then not attempted; exit 110 | record 0: `system` `stderr` `""` with its encoding, count, and digest, `prompt_source` `none`, `prompt_observed` false; `scrapligo-v1` all null |

The last row is a defect: a refused exec request never ran, and the rule is
that a null `stderr` says so. `scrapligo-v1` learns of the refusal when it
starts the channel; `system` learns of it when the client exits and the master
has written its sign, after the session had filled the exec fields.

**Agreed.** A connection error of `ssh_session_channel_refused` at the end of a
command leaves the record as a refused start leaves it, with no exec fields; a
connection lost under a command keeps what it settled. A difference by design
is pinned: `paritycheck -pin N.PATH=TRANSPORT:JSON;TRANSPORT:JSON` names the
record's position from 0, a path and everything under it, and the value each
transport (the record's own `transport`, `system` or `native`) must hold
there, JSON or `absent`; the path is checked in every stream and left out of
the comparison across them. The suite gains `PIN` and `CHANNELS` (the exec
channels on the one connection, and no shell) as per-case settings, and the
cases S35a to S35f: the eight commands with `exit_signal`, its message, and
the notice pinned; the limit with the notice pinned; the two spools; `sudo`
refused; `linux_shell` with bash's decorations; the refused exec request.

**Not taken.** The notice or `exit_signal` excluded; pins keyed by the
implementation's name, which the record does not carry; the refusal of
`--expect` on an exec target as a parity case (it stops at planning, exit 4,
with no record); a plain `linux_shell` row beside the decorated one.

**Executed after 10a, the parity run.** S35a to S35f pass on the tree's build,
each four streams equal with the pins held; the `9ca3808` build fails S35f on
record 0's six fields above. The pins are tested on their own: a wrong value,
a transport the pin does not name, and a pin past the records are each a
finding, and a `;` inside a value does not end it.

**During the build: the runbook rows for a production server.** This host's
OpenSSH stood in for the server, the lab build against it by the operator's
key, with no backend: plain `ssh -v` read `OpenSSH_9.6p1`, `publickey,
keyboard-interactive` offered, `using "publickey"`; `command` and `run
--no-daemon` on both transports gave four equal streams (`uname -snrm`, a line
to each stream, `ls /nonexistent` as `command_exit_nonzero` with its message
in `stderr`, exit 107 and 101); `sleep 32` at a 2-second timeout was
`command_timeout` on both and the connection served the next command, the
notice on `system`, whose `sleep` was found running under pid 1 and ended,
`scrapligo-v1` leaving none; three collections over both transports were
byte-identical; `linux_shell` recorded every command `succeeded` with the
prompt `netops@nms:~$`, the stderr line in the output, and `ls`'s failure as
a success under the login shell's alias (`/usr/bin/ls`). The section's
commands, run as written against this host, passed every row twice.

**Agreed.** Section 9 of
[`docs/DEVICE-QUALIFICATION-RUNBOOK.md`](DEVICE-QUALIFICATION-RUNBOOK.md#9-a-production-server),
"A production server", rows L1 to L6 by hand, each one line in `results.tsv`:
the server's SSH and `sshd -T` (observe), the exec records on four streams,
`sudo -n` (observe), a command given up and what it left, the collection, and
`linux_shell` (observe). The trust store, the private root, and the
configuration are under the evidence directory's `work/`; the scratch and the
control sockets are in a short directory from `mktemp`, since a socket's path
is bounded and an evidence path under a home may pass 73 bytes, removed at the
end; what L4 left is found and ended through karvi, `pkill -u` limited to the
operator's own `sleep 32`.

**Not taken.** The rows in `scripts/device-qualification.sh`, whose rows send
IOS XE commands; the section placed before the existing ones (their anchors
are linked); rows labelled S, as the parity suite's cases are; the sockets
under the evidence path.

**Executed after section 10.** The executor's `device command complete`
debug line printed the result's `prompt_source`, which an exec command leaves
empty, while its record says `none`, set after the line's value was taken. It
prints the record's now. `karvi --debug command srv1 --cmd 'id -un'` to this
host, over both transports alike:

```text
98dae16:     device command complete target="srv1" index=1 status=succeeded error_code="" output_bytes=7 prompt_source=""
this build:  device command complete target="srv1" index=1 status=succeeded error_code="" output_bytes=7 prompt_source="none"
```

`bast1` over the shell reads `observed`, as before. `karvi version` still
reported command record schema 2 and registry schema 24, though `2cccab0` and
`20ae678` had moved them to 3 and 25: its counters are constants in
`internal/buildinfo`, and nothing tied them to the packages that own the
schemas. They read 3 and 25, both verifiers expect them, and a test ties each
counter to its owner (`records` for the command record, the scoreboard, the
audit, and the job; `configschema` for the configuration and the registry;
the daemon IPC's own test in `internal/ipc` already did). Against the old
constants the test fails on those two. README's counters for the tree read
registry 25 and execution plan 11.

At N=32 against `98dae16`'s build, alternating, the daemon's peak in MB:

| Channel and transport | `98dae16` | This build |
|---|---|---|
| exec on `system` | 70, 62, 71, 77 | 73, 72, 71, 77 |
| exec on `scrapligo-v1` | 78, 65, 76, 70 | 98, 78, 76, 80 |
| the shell on `system` | 90, 85 | 69, 76 |
| the shell on `scrapligo-v1` | 156, 194 | 149, 183 |

Exec read higher on this build in the first two rounds, so two more ran, exec
alone with this build first: level. The spread is the runs' own (8b's exec on
`scrapligo-v1` spanned 76 to 95), and the change, one argument of a debug line,
cannot move memory. Every run passed its accounting: 32 records succeeded, every
output 5,256,000 bytes, the spool empty after. Verification: gofmt, vet, every
Go test, `make generated-clean`, and the seventeen suites on the lab build
(22:36:10 to 22:39:50 UTC), the canary's scan finding nothing, the released
`bin/` unchanged.

**Built**, each section committed on the operator's word: the design
(`ae1d059` to `461fcb1`, with `bc80916` the `env` backend as the code reads
it); the fake renamed (`7092ee1`); terminal text rendered as the terminal
showed it (`e875c22`, `3a01fc7`, `76d9136`, and the decisions `343910b`,
`f4e4bfa`, `1874675`); the platform's `channel`, `linux_shell`, and the plan's
schema 11 (`20ae678`); the platform's fallback and the operator's keys
(`e4d82f9`, `b31dcf7`, `fc8585a`) and the method that authenticated
(`f53ccb9`); the fake's Linux persona (`e222067`); record schema 3
(`2cccab0`); exec on `scrapligo-v1` (`d6400c1`), the control socket's place
(`202a992`), and exec on `system` (`585c841`); built-in `linux` on exec
(`05664da`); a server's collection (`9ca3808`); the parity run over exec
(`0075248`); the runbook's rows for a production server (`4086ba7`); the
documents (`6f89387`, `b9c32b8`) and CHANGELOG (`98dae16`); and section 10's
last part, the debug line, the counters, and this close.

**Found on the way.** The qualification script's `statuses()` took every
`"status"` in a stream, the job summary's `recovery.status` among them, so D7
j1 failed on both transports; it reads the records alone (`897390f`). A
refused exec request on `system` recorded an empty `stderr` where it never
ran (10a). `karvi version`'s two counters, above.

## 25. Stream mode: one dash or two, quotes, and the commands that stay (2026-10-05)

The operator asked what it would take for `--command` and its variations
(`-command`, `--cmd`, `-cmd`, `-c`) to mark a command in stream mode, since
operators are in the habit of marking commands that way, while a line with no
dash stays a command; then how stream mode handles quotes (`--cmd "show
clock"`); then for a command given in option form to stay across jobs, with
directives that purge the commands and the targets, and `--exit` beside
`--end` and `--quit`.

**What it gains.** A line typed in a stream means what the same words mean on
a `run` command line, one dash or two and quotes alike, so an operator's
habits carry over instead of reaching a device as a command. A standing list
of commands across jobs (a `--cmd show clock` sent with every batch), and a
way to drop the commands or the targets that stay without retyping the rest.
It waits on nothing outside the tree.

**Executed: the dash today.** A dry run of the lab build at `97942ce` piped
into `karvi stream` (target `srv1`, built-in `linux`, this host), one line per
spelling; the plan's commands:

```text
id -un              -> "id -un"
--cmd uname -s      -> "uname -s"
--command hostname  -> "hostname"
--c date            -> "date"
-c whoami           -> "-c whoami"         sent as written
-cmd pwd            -> "-cmd pwd"          sent as written
-command uptime     -> "-command uptime"   sent as written
-go                 -> "-go"               a command, not the directive
```

On `run`'s command line one dash and two are the same: the parser strips
either before resolving the word. The stream's reader tested for `--` alone
before handing a line to that parser, so a one-dash line was a command.

**Issue 1, agreed.** A line beginning with a dash and one more character is
an option line, one dash or two alike, as on `run`'s command line, the
directives among them (`-go`, `-clear`, `-end`); a line with no leading dash
is a command, and so is `-` alone, which the command line does not take as an
option either. A command that begins with a dash goes as `--cmd`'s value
(`--cmd -v`, `--cmd=-v`).

**Not taken.** The one-dash spelling for the command options alone (an
operator with the habit types `-target` and `-go` too).

**Executed: quotes today.** The same dry run:

| Line | What the plan held |
|---|---|
| `--cmd "show clock"` | `"show clock"`, quotes included |
| `--cmd 'show clock'` | `'show clock'` |
| `--cmd="show clock"` | `"show clock"` |
| `"show clock"` | `"show clock"` |
| `echo "a  b"` | `echo "a  b"` |
| `--target "srv1"` | a second target named `"srv1"`: `dns_nxdomain`, `1 of 2 targets failed address resolution`, exit 7 |

karvi parses no quotes: on a command line the shell removes them, and a
stream line has no shell before it. The option word is cut from its value at
the first space or `=`, and the rest of the line is the value, so a value
with spaces needs no quotes; but an operator used to the command line types
them.

**Issue 2, agreed.** On an option line, a value wholly wrapped in one pair of
quotes, double or single, with no other of that quote inside, loses them as a
shell would remove them; nothing inside is read, no escapes. Every other value
is sent as written: `--cmd echo "a b"` keeps its quotes, an unmatched `"` stays,
`--cmd '"x"'` sends `"x"`, and `--cmd ""` is an empty command, as `run --cmd ""`
is on a command line. A bare line is the device's text and keeps its quotes.

**Not taken.** Shell-style word splitting, which would take the quotes from
the middle of a value (`echo "a  b"` would become `echo a b`) and bring
backslash rules; `"a" "b"` read as one wrapped pair.

**During the build: a line that swallows the commands after it.** The first
test of the dash rule found `- foo` accepted into the draft's options, and
`-typo` behind it. `run` takes freeform command text: the first argument not
spelled as an option begins it, and every argument after it joins it. A stream
line that leaves such an argument among the options passes the parser's check,
since freeform text is valid to `run`, and every command line after it joins
that text. The same shapes on `97942ce`, before any change, with `--dry-run`
set first:

```text
-- foo           -> "commands":["foo --cmd id"]
--no-daemon yes  -> "commands":["yes --cmd id"]
```

Without `--dry-run`, the job would have sent the one line `yes --cmd id` to
every target. The one-dash rule would have added `- foo` to the shapes.

**Agreed.** A line whose check leaves the parse freeform (text no option on
the line takes) is dropped with its number as `cli_positional_unexpected`, the
draft standing: `- foo`, `-- foo`, `--` alone, and a flag given text after a
space alike. The rule stays as Issue 1 states it; the guard is one check of
what the parser already reports, whatever the line's shape.

**Not taken.** `- foo` and `-- foo` as commands, the command line's own
reading of `-` and `--`, which would send quietly a line that is almost
certainly a typo.

**Issue 3, agreed: the commands that stay.** A command given in option form
(`--cmd` and its aliases in any spelling, `--cf`) belongs to the part of the
draft that stays, beside the targets and options; `--go`, `--sendit`, and
`--clear` remove only the commands given as bare lines. The draft's commands
are entries, one command each with the declarations after it and a mark for
whether it stays: the commands run in the order typed, a kept one keeping its
place and a new line following it; a declaration stays or clears with its
command, and one typed after a `--go` attaches to the last command left,
which may be a kept one; a kept `--cf` is read by each job, as each `run`
reads it. With any kept command, `--go` always has something to send; the
notice is printed only when no command of either kind is left. This reverses
chapter 7's rule, under which a `--cmd` line was cleared like a bare line
(it had stayed among the options by accident, re-sent by every job); here
staying is the operator's choice, made by the spelling.

**Issue 4, agreed: the purges and `--exit`.** Removing a kept command needs a
directive that leaves the targets, which `--reset` does not. The operator
named two, each taken by prefix from the shortest that names it alone:
`--purge-commands` (from `--purge-c`) empties every command, kept and bare,
with its declarations; `--purge-targets` (from `--purge-t`) removes every
target input run's table marks (`--target` with its aliases, `--tl`, `--tf`,
`--tfr`, `--site`, `--device-group`, `--all`, `--select-platform`, which
narrows the targets and is part of choosing them) and keeps the other
options. `--purge` and `--purge-` name both and are dropped as
`cli_option_ambiguous`. The other directives stay exact words, so `--c` keeps
meaning `--cmd`. A `--go` with no target left fails as `run` does with no
target input. `--exit` leaves, as `--end` and `--quit` do.

**Not taken.** One `--purge` for every command (the operator's two words keep
the targets' purge apart); `--purge` taken as either; every command cleared by
`--go`.

**Executed after the build.** The lab build against this host, a real
session, `--no-daemon`:

```text
--target srv1 / --no-daemon / --cmd id -un / echo "a  b" / --go
    netops, a  b                                   exit=0
-c 'uname -s' / --sendit
    netops, Linux                                  exit=0   (id -un kept; echo sent once)
--purge-c / printf 'once\n' / --go
    once                                           exit=0
--purge-t / -c true / --go
    inventory_positive_selector_missing: run requires a target input: …
--purge
    stream line 14 dropped: cli_option_ambiguous: --purge is ambiguous in stream: --purge-commands, --purge-targets
--target srv1 / --go
    (true)                                         exit=0
--exit
    the stream's exit 0; the --go after it never read
```

The same input to the `97942ce` build sent `-c 'uname -s'` and `-c true` to the
host as commands (`bash: - : invalid option`, `command_exit_nonzero`, exit 101),
refused `--purge-c`, `--purge-t`, `--purge`, and `--exit` as unknown options,
and read the `--go` after `--exit` (nothing to send). A dry run on the lab
build: `-c id -un`, `-command uname -s`, `--cmd "hostname"`, `--cmd='echo "a
b"'`, and a bare `echo "c  d"` gave `id -un`, `uname -s`, `hostname`, `echo "a
b"`, and `echo "c  d"`; `- foo` and `--no-daemon yes` were dropped with their
numbers; `-go` sent and `--go` after it found nothing to send. `--cmd -v` and
`--cmd=-v` both sent `-v`, and `--target 'srv1'` named `srv1`. Verification:
gofmt, vet, every Go test (the stream tests for each spelling, quote case,
purge, and the swallowing shapes), `make generated-clean` with `karvi-stream.1`
regenerated, and the seventeen suites on the lab build (00:08:23 to 00:12:07
UTC), the released `bin/` unchanged.

**Found on the way.** `stream`'s help gave `--tl "router1 router2"` as an
example and README `--tl "r1 r2"`: before the quote rule both carried the
quotes into the list. On `run`'s command line, a bare `-` begins freeform text
by `run`'s rule, so in `run --target srv1 - --cmd id --dry-run` the dry run
is part of the command text and the job runs; a lab probe sent `- --cmd id
--dry-run …` to this host that way (bash refused it). Noted, not changed: it
is `run`'s documented freeform rule.

**Built** in one section on the operator's word: `internal/cli/stream.go`
(the dash rule, `streamUnquote`, the freeform guard, the draft's entries with
their roles and the kept mark, the purges by prefix, `--exit`), its tests,
`stream`'s help and `karvi-stream.1`, DESIGN's stream entry, OPERATIONS' and
README's stream sections, and CHANGELOG.

## 26. The invocation's bounds on the daemon's path (2026-10-05)

The operator asked how best to raise the output byte limit for one command or
device session, and the timeout for one command along with any overall session
bound, with two cases from the fleet: a `show tech` on IOS XE or Nexus, over a
gigabyte streamed by one command for thirty minutes or more, and a `copy` of an
image to an IOS XE router, thirty minutes or more of one command printing `!`
now and then or nothing. Today's answer is a job-wide `--set` of
`execution.command-timeout` or `output.max-command-bytes`; before any
per-command form, the session found that such a `--set` did not reach a `run`
through the daemon.

**What it gains.** A job bounded as its invocation said on every path: a
`--set`, or a client configuration that differs from the daemon's, means the
same through the daemon as in process, and the per-command declarations that
follow have one path to build on. It waits on nothing outside the tree.

**Executed: the daemon's path today.** The lab build at `1ea54c4`, the lab
configuration's `execution.command-timeout = 2s`, this host as `srv1`:

| Case | Through a daemon already running | `--no-daemon` |
|---|---|---|
| `--set execution.command-timeout=10s`, `sleep 4` | `command_timeout` | succeeded |
| `--set output.max-command-bytes=2048`, 5,000 bytes | succeeded, 5,000 bytes | `output_limit_exceeded` at 2,048 |
| `--set execution.device-timeout=1s`, `sleep 2` | `command_timeout` at the configured 2s | `device_timeout` |
| `--set execution.halt-device-on-command-error=false`, a failure then `echo` | the second `not_attempted_prior_command_failure` | the second succeeded |

A daemon started by an invocation with `--set
execution.command-timeout=10s` kept it: a later plain run's `sleep 4`
succeeded under the configured 2s. The plan already carried
`output.max_command_bytes`, and the store read the plan's `max_job_bytes`;
the transports and the free-space check read the command limit from the
configuration the job ran under, the daemon's on that path. The executor took
the halt rule from its configuration as well, the plan's
`continue_device_on_error` holding only `--continue-device-on-error`.

**The operator's rule.** The daemon is the operator's own, launched by the
operator: it should accept whatever settings the client sends for a job, and
refuse a job only where a setting cannot be honoured, as it does today. A job
under the client's whole configuration is a larger change, every reader on the
job path taking a configuration built per job and a rule for the keys that
belong to the daemon's process, so it went to the roadmap
([`ROADMAP.md`](../ROADMAP.md), "A job under its client's configuration"), and
this section fixes the values the plan carried and nothing read, and the
timeouts that drifted.

**Agreed.** The plan's `execution` block carries
`execution.command-timeout`, `execution.device-timeout`,
`execution.prompt-timeout`, `execution.enable-timeout`, and
`telnet.read-timeout`; the transports and the free-space check read
`output.max_command_bytes`; `continue_device_on_error` is
`--continue-device-on-error` or the halt key set false. The executor and the
transports read them from the plan on every path, through one
`platform.Timeouts` value on each transport's factory, a field left zero
(`login`, a transport's own test) falling back to the configuration. The
daemon's plan check refuses only what no session can run: a timeout at or
below zero, a negative device timeout; the client's load has checked the
ranges, so the daemon repeats none. The plan schema stays 11, unreleased; the
pinned digests moved with the block alone (each recomputed with the
`execution` member removed matched its old pin).

**Not taken.** The client's whole configuration in this section; range
constants in the plan with a test tying them to the registry; the daemon's
connect, handshake, and keepalive settings in the plan (the transport's and
the site's); a plan schema bump.

**Executed after the build.** The same cases, each on a plain daemon started
first and with `--no-daemon`:

| Case | `1ea54c4`, daemon | `1ea54c4`, `--no-daemon` | This build, daemon | This build, `--no-daemon` |
|---|---|---|---|---|
| command timeout 10s, `sleep 4` | `command_timeout` | succeeded | succeeded | succeeded |
| command limit 2,048, 5,000 bytes | succeeded, 5,000 | `output_limit_exceeded`, 2,048 | `output_limit_exceeded`, 2,048 | `output_limit_exceeded`, 2,048 |
| device timeout 1s, `sleep 2` | `command_timeout` | `device_timeout` | `device_timeout` | `device_timeout` |
| halt false, a failure then `echo` | not attempted | succeeded | succeeded | succeeded |

At N=32 against `1ea54c4`'s build, alternating, the daemon's peak in MB:

| Channel and transport | `1ea54c4` | This build |
|---|---|---|
| exec on `system` | 65, 67, 72, 80 | 71, 71, 69, 60 |
| exec on `scrapligo-v1` | 88, 88, 81, 85 | 100, 72, 77, 94 |
| the shell on `system` | 88, 85 | 74, 79 |
| the shell on `scrapligo-v1` | 149, 168 | 166, 139 |

Exec on `system` read higher on this build in the first two rounds, so two more
ran, exec alone with this build first, and there the previous build read higher
in both: the spread is the runs' own. Every run passed its accounting.

Verification: gofmt, vet, every Go test (the plan's vectors for each refused
value, the draft carrying set and default values and the halt key, the executor
obeying the plan's 10s over a configured 1s), `make generated-clean`, and the
seventeen suites on the lab build (01:10:50 to 01:14:34 UTC), the released
`bin/` unchanged.

**Found on the way.** `docs/TIMEOUTS.md` said that only two duration ranges were
enforced; every range in its table is refused at load
(`config_value_out_of_range`), and `execution.device-timeout`'s maximum is
`168h`, the table's `7d` being no duration karvi reads
(`config_duration_error`). The per-command timeout and byte limit, the
operator's next item, build on the plan's block; a `show tech` past the 1 GiB
ceiling of `output.max-command-bytes` is a separate decision (how a record holds
output of several GiB), and until it is taken the device's own redirect to its
flash, then a `copy` off it, is the tool.

## 27. A command's own timeout and byte limit (2026-10-05)

The operator's question of chapter 26, built on its fix: the bound for one
command, a `copy` of an image to an IOS XE router that runs thirty minutes or
more with `!` now and then or nothing, and a `show tech` streaming more than a
gigabyte for as long. Chapter 26 made a job's bounds the invocation's on every
path; this chapter designs the bounds of one command within the job. The build
is the next session's.

**What it gains.** One command gets the bound it needs while the rest of the
job keeps the site's: the `copy` 45 minutes, the `show` commands around it
their 120 seconds, so a hung `show` still fails fast. The plan is the one
path to the daemon since chapter 26. It waits on nothing outside the tree; a
`show tech` past 1 GiB waits on its own decision, how a record holds output of
several GiB.

**Executed: the ground.** On the lab build at `36b553a` against this host:

- run's option table has `--timezone` and `--max-width`, so `--time` and
  `--max` would be ambiguous prefixes; `--timeout` and `--timeo`, `--maxbytes`
  and `--maxb` resolve alone. No size parser with units exists: every byte
  key takes whole bytes.
- `--expect` on a `linux` target is `channel_exec_declaration_refused` (it
  answers a terminal, which an exec channel has none of).
- Today's messages name the value that applied: `command timed out after 2s;
  the command was stopped and its channel closed` (exec), `command timed out
  after 2s while waiting for a returning prompt; the session is closed`
  (shell), `command output exceeded 2048 bytes across stdout and stderr (5000
  observed); the command was stopped`.
- A job folder's `manifest.json` holds the plan, `blind_wait_ns`, the
  profiles' `command_timeout_ns`, and the `execution` block among it.
- Over telnet a command is read under one deadline, the smaller of its timeout
  and `telnet.read-timeout` (60s by default), not reset by output
  (`readUntil` sets one read deadline): telnet's read timeout caps every
  command whole, where `docs/TIMEOUTS.md` said "each read".

**Issue 1, agreed.** `--timeout DURATION` and `--maxbytes BYTES`, declarations
on the `--cmd` before them as `--expect` and `--blind` are, at most one of
each per command, in the forms and ranges of `execution.command-timeout` (1s
to 12h) and `output.max-command-bytes` (whole bytes, 1 KiB to 1 GiB), checked
when parsed. Before any command, or with `--cf`, they are refused as the
declarations are today; they belong to the requested commands, not a
session-init profile's (which has its own `command-timeout`) or a `crun`'s
platform lists; they are accepted on an exec channel. In stream mode they
attach like `--expect`, staying with a kept command. The copy reads:

```text
karvi command rtr1 --cmd 'copy scp://host/image.bin bootflash:' --expect 'Destination filename.*\?=' --timeout 45m
```

**Not taken.** Size suffixes (`512MiB`) on `--maxbytes` while the key takes
whole bytes (suffixes for keys and options together would be their own item);
one combined option (`--limits 45m,2GiB`); the names `--command-timeout` and
`--max-command-bytes`, the keys' own, against the short-word rule.

**Issue 2, agreed.** `--timeout` replaces `execution.command-timeout` for its
command on the shell and on exec, expiring as today's `command_timeout` with
the same rule for the rest of the list. With `--expect` it is the one
deadline across every prompt and answer, never reset; keepalives still end a
dead peer. On a blind command (`--blind`, `--blind-return`) it is refused when
parsed (`timeout_with_blind`): the blind wait is that command's own, and its
success is the prompt's absence. Above a set `execution.device-timeout` it is
refused at planning (`timeout_over_device_timeout`), naming both values and
`--set execution.device-timeout=…`; at the default 0 there is no ceiling, and
a list whose total passes a set ceiling still ends `device_timeout` while it
runs. Over telnet it replaces `telnet.read-timeout` too for its command.

**Not taken.** `--timeout` as a blind command's wait; the device deadline
growing by a declared command's excess (a site's ceiling made advisory);
refusing a list whose timeouts sum past the ceiling (most lists finish far
sooner); telnet's cap left in force under a declaration.

**Issue 3, agreed.** `--maxbytes` replaces `output.max-command-bytes` for its
command, a smaller value allowed; reaching it is today's
`output_limit_exceeded` with the first BYTES kept, the shell's session ended,
the exec channel's command stopped and its connection serving the next, both
streams counted together. Above `output.max-job-bytes` it is refused at
planning (`maxbytes_over_job_limit`), naming both values and the `--set` that
raises the job limit, as the configuration refuses a command limit above the
job's (`config_output_max_job_below_max_command`). The free-space check's
spool term is the job's width × the largest command limit in the job, every
device in flight possibly sending the large one, and the narrowing rule
applies unchanged (`spool_width_narrowed`, `output_preflight_space`). Memory
is unaffected (output past `output.spool-threshold-bytes` spools); the record
is today's, the output whole in a `commands.jsonl` line and a text block, both
counted against the job limit. The ceiling stays 1 GiB.

**Not taken.** The check counting each device's own list (exact, and per
device); a declared limit raising the job limit unseen; `--maxbytes` above 1
GiB before the record decision.

**Issue 4, agreed.** The plan carries `timeouts_ns` and `max_bytes`, each
empty or one entry per command with 0 the job's value, as `blind_returns`
does, under `plan_digest` and in the manifest; the plan schema stays 11
(unreleased); the daemon's plan check refuses only a length that does not
match the commands or a negative entry, the ranges, the blind conflict, the
device ceiling, and the job limit being the client's at parse and planning.
The executor gives each command its timeout as it does now and a byte limit on
`platform.Command`, which each transport takes over the session's. A
timeout's or a limit's message names its source: `command timed out after 45m
(--timeout)`, `… after 2s (execution.command-timeout)`, `command output
exceeded 1048576 bytes (--maxbytes) across stdout and stderr …`. The `device
command start` debug line carries `timeout=` and `maxbytes=`. The documents:
the help and the manual pages of `run` and `command`, TIMEOUTS (the
declaration's row, the telnet cap), OPERATIONS (the `copy` and `show tech`
cases, the device's redirect to its flash for output past 1 GiB), DESIGN,
CHANGELOG, and this chapter's executed runs.

**Not taken.** A record field for each command's bounds (the message and the
manifest carry them); one list of objects in the plan in place of two lists.

**The design is complete.** Four issues settled, recorded in DESIGN ("A
command's own timeout and byte limit, declared"; "Declarations attach
backwards" names the two), and `docs/TIMEOUTS.md`'s telnet row corrected to
what the code does. The build followed in three sections, each committed on
the operator's word: parse and plan (`8f9266e`), execution (`8e862ba`), and
the documents with these runs.

**Executed after the build.** The lab build of `8e862ba`'s tree against this
host, the lab configuration's `execution.command-timeout = 2s`; `srv1` is
`linux` (exec), `bast1` `linux_shell` (the shell). The refusals, each exit 4
before any device:

| Invocation | Code and message |
|---|---|
| `--cmd 'sleep 1' --timeout 13h` | `cli_option_value_invalid: --timeout takes 1s..12h, the range of execution.command-timeout, not 13h` |
| `--cmd 'sleep 1' --maxbytes 512` | `cli_option_value_invalid: --maxbytes takes 1024..1073741824, the range of output.max-command-bytes, not 512` |
| `--maxbytes 1MiB` | `cli_option_value_invalid: --maxbytes takes an integer, not "1MiB"` |
| `--timeout 45m --cmd 'sleep 1'` | `declaration_before_command` |
| `run --cf FILE --timeout 45m` | `declaration_with_commands_file` |
| `--cmd 'sleep 1' --timeout 5m --timeout 10m` | `declaration_repeated: command 1 is given --timeout more than once` |
| `--cmd reload --blind --timeout 5m`, and `--cmd 'clear counters\r' --timeout 5m` | `timeout_with_blind` |
| `--set execution.device-timeout=30m … --timeout 45m` | `timeout_over_device_timeout: command 1: --timeout 45m0s is above execution.device-timeout 30m0s, …; lower the --timeout or raise the ceiling with --set execution.device-timeout=45m0s` |
| `--set output.max-command-bytes=1024 --set output.max-job-bytes=4096 … --maxbytes 8192` | `maxbytes_over_job_limit`, naming `--set output.max-job-bytes=8192` |
| `run … --max 2048` | `cli_option_ambiguous: --max is ambiguous in run: --max-width, --maxbytes` |

The copy's shape, a command printing `!` once a second for four seconds, then
`echo after`:

| Target | 2s configured | `--timeout 10s` |
|---|---|---|
| `srv1` (exec) | `command timed out after 2s (execution.command-timeout); the command was stopped and its channel closed`, 2 bytes kept | both succeeded |
| `bast1` (shell) | `command timed out after 2s (execution.command-timeout) while waiting for a returning prompt; the session is closed`, 3 bytes kept | both succeeded |

The output does not extend the deadline. On both transports and both
channels, `--cmd 'sleep 3' --timeout 10s --cmd 'sleep 3'` succeeded the first
and timed out the second `(execution.command-timeout)`; `--timeout 1s` timed
out `(--timeout)`; a 5,000-byte response under `--maxbytes 2048` kept 2,048
bytes, `command output exceeded 2048 bytes (--maxbytes) across stdout and
stderr, 5000 observed; the command was stopped` on exec and `… before the
prompt returned, 4039 observed; the session is closed` on the shell, the next
command not attempted under the halt rule; without the declaration the same
response succeeded. Through a daemon, `run --target srv1 --target bast1 --cmd
'sleep 3' --timeout 5s --cmd 'seq 1000' --maxbytes 1024
--continue-device-on-error` succeeded the sleeps under the configured 2s and
cut `seq 1000` at 1,024 bytes on both channels. The manifest held the lists as
written (`"timeouts_ns":[0,30000000000],"max_bytes":[4096,0]` for a run
declaring the second command's timeout and the first's limit), on `command`,
`run --no-daemon`, the daemon, and in stream mode, where a kept `--cmd` kept
its `--timeout` into the next job and a bare line's `--maxbytes` went with its
job alone. `--debug` shows `device command start … timeout=45m0s
maxbytes=67108864` and `… timeout=2s maxbytes=4096`. Telnet has no fake in the
lab; its unit test covers the declared timeout over a 300ms read cap, the cap
under a configured timeout, the limit, and the device deadline.

At N=32 against `8f9266e`'s build, alternating, the daemon's peak in MB:

| Channel and transport | `8f9266e` | This build |
|---|---|---|
| exec on `system` | 72, 69 | 67, 74 |
| exec on `scrapligo-v1` | 88, 79 | 80, 68 |
| the shell on `system` | 78, 71 | 78, 77 |
| the shell on `scrapligo-v1` | 178, 190 | 156, 135 |

Every run passed its accounting; the differences are the runs' own spread.

Verification: gofmt, vet, every Go test (the parser's ranges, placement,
repeats, and blind conflicts; the plan's vectors and the largest limit; the
planning refusals; the sessions' limits smaller and larger than the job's and
their messages; telnet's cap, limit, and device deadline; the executor end to
end), `make generated-clean`, the four plan digests (each, recomputed with the
two members stripped, matched its old pin), and the seventeen suites on the
lab build (02:44:20 to 02:48:03 UTC), the released `bin/` unchanged.

**Found on the way.**

- `--time` is not ambiguous after the mode: `--timezone` is a global option,
  taken before the mode alone, so `run … --time 5m` is `--timeout`. `--max`
  is ambiguous in `run` (`--max-width`), as the ground above said, and is
  `--maxbytes` in `command`.
- Over telnet a read cut by `execution.device-timeout` was recorded
  `command_timeout` with the socket's `i/o timeout` as its message, where the
  rule is that the earlier deadline names the code; it is `device_timeout`
  now, and a telnet timeout reads `command timed out after …` with its source.
- Every limit message carries its observed count after a comma (`…, 5000
  observed`), so the source in parentheses stands alone; the spool suite's
  parse follows.
- `docs/TIMEOUTS.md` said a timed-out command's record has no output; it holds
  what settled by the cut, as the spool suite checks. The registry row of
  `execution.device-timeout` still said `1s–7d`; it says `168h`.
- In stream mode a declaration line before any command is dropped as
  `cli_command_text_missing` (the probe has no command), as `--expect` is;
  left as it is.
- A shell response whose last line has no newline shares that line with the
  prompt, and the line leaves with it (`fold`'s last line; the previous build
  alike): the prompt rule, unchanged.

## 28. The resolved path of every place key (2026-10-06)

The roadmap item "The resolved path of every place key", widened by the
operator to directory paths and files generally: `config show --explain`
names, on a `resolved:` line, the path the next activity would use for each
key whose value is a place, as chapter 23 did for `basedir` and
`ssh.known-hosts-file`.

**What it gains.** An operator or an administrator reads each place
[`docs/FILES.md`](FILES.md) describes from the host itself, by the rule that
applies there (shared or individual mode, a closed shared folder, an explicit
setting), where today each chain is rebuilt by hand from the tables, and a
site's scripts take a path from the line instead of repeating a chain in
shell, as the enrollment recipe does since chapter 23. It waits on nothing,
but for `logging.file`, which has no use and waits on its own decision.

**Executed: the ground.** On a lab build of `2cdc5cc` in a private mount
namespace, tmpfs over `/tmp`, `/dev/shm`, `/opt`, `/etc/tmpfiles.d`, and the
home's `.local/share`, a configuration setting only the inventory and
`accept-new`, so every place key at its default. In each mode each key's
`--explain`, then one `command` and one daemon `run` against this host over
`system`, then what existed. Individual mode, before any activity:

```text
  basedir                        "auto"                       -> /home/neteng/.local/share/karvi
  ssh.known-hosts-file           "auto"                       -> /home/neteng/.local/share/karvi/known_hosts
  output.root                    "auto"                       (no line)
  tempdir                        "auto"                       (no line)
  spooldir                       "auto"                       (no line)
  ssh.control-path-root          "auto"                       (no line)
  watch.directory                "/dev/shm/karvi/scoreboards" (no line)
  sessions.shared-capacity-root  "/dev/shm/karvi/capacity"    (no line)
  daemon.socket                  "auto"                       (no line)
```

The activities then took `<basedir>/jobs`, `<basedir>/tmp`,
`<basedir>/socket/ssh`, `<basedir>/state/scoreboards`,
`<basedir>/state/capacity`, `<basedir>/socket/daemon.sock`, and
`/tmp/karvi-1000`. After `setup shared` the lines were the same but for
`basedir` (`/opt/karvi/users/netops`) and the store, while the places moved:
`/opt/karvi/shared/jobs/261005`, `/dev/shm/karvi/netops`,
`/dev/shm/karvi/netops/sockets`, `/dev/shm/karvi/scoreboards`,
`/dev/shm/karvi/capacity`, the daemon's socket under `users/netops`; the
spool stayed `/tmp/karvi-1000`. Nothing in the view told the two modes apart,
and for the two keys whose default is a literal path the value named the
shared place while the activity used the private fallback.

**Issue 1, which keys, agreed.** `config show --explain` prints `resolved:
PATH` for every key whose value is a place karvi writes or reads: `basedir`
and `ssh.known-hosts-file` as now; the directories karvi writes,
`output.root`, `transcript.root`, `crun.directory`, `tempdir`, `spooldir`,
`ssh.control-path-root`, `watch.directory`,
`sessions.shared-capacity-root`, and `daemon.socket`; and, when the value is
set, the files karvi writes or reads, `audit.file`, `inventory-source.N.path`,
and the credential backends' `path`, `ca-file`, `client-cert-file`, and
`client-key-file`, each the absolute path the activity opens. An explicit
value has the line too, the path as the activity takes it; an empty value has
none. No line for `sharedroot` (each tree asks the roots on its own, so it has
no one answer, and the trees' lines give it), for `logging.file` (no use; its
decision), for `crun.after` (an executable to run, not a place), or for the
fixed files under `basedir` (not keys; the `basedir` line places them). Not
taken: the roadmap's eight alone, which would leave out the control sockets
[`docs/FILES.md`](FILES.md) lists beside them and the files; a line for every
key.

**Action, the operator's: `watch.directory` and the scoreboards should
match.** Revisited as its own issue of this chapter: the place `karvi watch`
reads against the place the activities write (the writer falls back when the
shared folder is closed, the reader only when it is absent, and `watch` makes
the private root to find its fallback), and the names and the default (the
key `watch.directory`, the place FILES calls the scoreboards, `karvi-prune
--scoreboards`, a literal default where the other places say `auto`).

**Issue 2, finding a chain without creating anything, agreed.** The chains
decide by acting: `tempdir` and `spooldir` make each candidate and write a
probe file in it, the three trees write a probe file in the shared tree, and
the scoreboards and the ledger make their folder in an existing parent.
Executed in the namespace after `setup shared`, a judgement by permissions
alone (`test -w` and `test -x`, `access(2)`) against where a `command` then
went:

```text
== case 1: the scratch root present, the operator's folder absent
  exists, writable  /dev/shm/karvi
  absent            /dev/shm/karvi/netops
  command exit=0
  exists, writable  /dev/shm/karvi/netops           <- taken, as judged
== case 2: the operator's scratch folder closed (0500)
  exists, closed    /dev/shm/karvi/netops
  exists, writable  /opt/karvi/users/netops
  absent            /opt/karvi/users/netops/tmp
  command exit=0
  exists, writable  /opt/karvi/users/netops/tmp     <- passed to the next, as judged
== case 3: the shared jobs tree closed to the operator (root's, 0755)
  exists, closed    /opt/karvi/shared/jobs
  command exit=9
  output_directory_not_writable: the shared jobs tree /opt/karvi/shared/jobs exists and the operator cannot create files in it (...)
== case 4: /tmp out of inodes, the spool folder there and open
  free inodes on /tmp: 0
  exists, writable  /tmp/karvi-1000
  a probe file: mktemp: ... No space left on device
  command exit=0
  exists, writable  /var/tmp/karvi-1000             <- passed by; permissions alone said /tmp/karvi-1000
```

The rule: nothing is written; each candidate is judged as the activity judges
it. One that exists must be a real directory, not a link, that the operator
can write and search (`access(2)`), the private places (the control sockets)
with their owner and mode checked too, and one on a filesystem that counts
inodes and has none free is passed by as the probe passes it. One that is
absent is the folder the activity would make, where the activity's own rule
lets it: for the scratch and spool chains (`MkdirAll`) the nearest existing
ancestor a writable real directory; for the scoreboards and the ledger the
parent itself present and writable, an absent parent giving the private
fallback as now. Each chain has one chooser that reads the file system, as
`chooseBaseDir` is the private root's, called by the activity's maker and by
the twin `--explain` uses; the maker keeps its creation and its probe, the
activity's real test unchanged. What only a write shows, a network
filesystem's refusal on the server or a quota per user, can still differ;
[`docs/FILES.md`](FILES.md) says the line is judged by permissions and free
inodes. Not taken: the probe file from `--explain` (it leaves nothing, but it
writes in the shared trees and moves their times, and chapter 23's precedent
creates nothing); the first candidate alone (wrong in cases 2 and 4); the
activities judging by `access(2)` too (the two agree by a weaker test).

**Issue 3, a candidate passed by or refused, agreed.** A chain ends three
ways, executed in the namespace after `setup shared`. Refused: with
`/opt/karvi/users` at 0777 and no folder for the operator, the `command`
exited 9 with `private_directory_not_writable: /opt/karvi/users is writable
by everyone (mode 0777); …`, and the view already printed the same code and
message, `config show` exiting 0:

```text
  resolved:   error: private_directory_not_writable: /opt/karvi/users is writable by everyone (mode 0777); ...
```

Passed by with a warning: with the scoreboards and the ledger closed to the
operator the `command` warned `shared capacity root unavailable
(capacity_root_unusable: …); using private fallback
/opt/karvi/users/netops/state/capacity` and `shared scoreboard directory
unavailable (/dev/shm/karvi/scoreboards: permission denied); using private
fallback /opt/karvi/users/netops/state/scoreboards`, while the view showed
`value: "/dev/shm/karvi/scoreboards"` and no line. Passed by in silence:
issue 2's cases 2 and 4, the scratch and the spool moved and nothing said why.

The rule: a candidate taken is `resolved:   PATH`, as now. A refusal is
`resolved:   error: CODE: message`, the code and message the activity refuses
with, as `basedir`'s is; `config show` exits 0, a view, and a script reading
the line tests for `error:`. A candidate passed by is `resolved:   PATH`, the
one taken, followed by one `passed:` line for each earlier candidate that
exists and was passed by, with its reason: the activity's own words where it
warns, else issue 2's judgement (`not writable by the operator`, `not a real
directory`, `no free inodes`). An absent candidate is not listed: absence is a
host's ordinary state, and the activity passes it in silence too. For the
scoreboards above:

```text
value:      "/dev/shm/karvi/scoreboards"
resolved:   /opt/karvi/users/netops/state/scoreboards
passed:     /dev/shm/karvi/scoreboards: not writable by the operator
```

It answers issue 1's finding too: a literal default's value names a place the
activity does not use, and the lines under it say so. Not taken: the reason on
the `resolved:` line (the enrollment recipe's `sed -n 's/^resolved: *//p'`
would no longer give a path); every candidate listed, the absent ones too;
an exit other than 0 for a refusal (`--explain` without a key prints every
key, and one refused place would fail the view); a warning on standard error
from the view.

**Issue 4, whose configuration, settled by the operator.** Executed in the
namespace: a daemon started under the lab configuration, every place at its
default, then a client setting `tempdir`, `spooldir`, and `output.root` to
lab folders, once through that daemon and once in process:

```text
== a run through that daemon with the same three settings
  run exit=0
  ls: cannot access '/mnt/lab/s28/t4': No such file or directory     <- tempdir ignored
  ls: cannot access '/mnt/lab/s28/sp4': No such file or directory    <- spooldir ignored
  /mnt/lab/s28/o4                                                    <- output.root honoured
== the same settings, in process (command)
  /mnt/lab/s28/o4
  /mnt/lab/s28/sp4
  /mnt/lab/s28/t4
```

The plan carries the trees the client resolved; the daemon resolves
`tempdir`, `spooldir`, `ssh.control-path-root`, `watch.directory`, and
`sessions.shared-capacity-root` from the configuration it started with.
`basedir` and `daemon.socket` choose the daemon the client reaches, so they
agree by construction. The rule: `config show --explain` resolves every line
from the configuration the invocation loads (the site's and the operator's
files, `--config`, `KARVI__`, `--set`), as the next activity in process would
use it, and never consults a running daemon. A daemon started under another
configuration keeps its own places for those five keys until the operator
restarts it: the operator checks a new configuration's places with
`--explain`, then restarts the daemon. [`docs/FILES.md`](FILES.md) and the
view's help say so in one sentence; nothing warns or refuses. The roadmap item
"A job under its client's configuration" gains the places: a job's
directories and files resolved as its client resolved them, which holds while
the client and the daemon share the host, the request travelling over the
operator's Unix socket; the ledger's place moves from the process's side to
the job's, the in-flight limit staying the process's. Not taken: the five
keys carried in the plan now (the roadmap item's work, done once for every
key); `--explain` asking the daemon; a warning when the client's places and
the daemon's differ.

**Issue 5, `~` and a relative path, agreed.** Executed in the namespace, the
account's home (`/home/neteng`, the password database's) a tmpfs holding only
a copy of the key, `HOME` a lab folder `h`, the working directory a lab
folder `wd`, each place key set to `~/NAME` and then to a relative `rNAME`
for one `command` in process, `daemon.socket` for a daemon `run`:

| Key | `~/NAME` went to | relative `rNAME` went to |
|---|---|---|
| `tempdir`, `spooldir`, `output.root`, `ssh.control-path-root` | the account's home | the working directory |
| `ssh.known-hosts-file` | the account's home | the account's home |
| `audit.file` | `$HOME` (`h/auditf`) | the working directory |
| `watch.directory`, `sessions.shared-capacity-root` | nowhere: the parent `~` absent, the private fallback taken in silence | the working directory |
| `daemon.socket` | a folder named `~` in the working directory, then exit 112, `ipc_result_malformed: daemon validation: credential_channel.socket must be an absolute path` | `d.sock` in the working directory, then the same |

Four rules, and one key that no value but an absolute path works for; the
files of issue 1 (the inventory, the credentials) already take `~` from the
password database and a relative path from the working directory. The rule,
one function for every place key and every file key of issue 1: `~` and
`~/…` are the operator's home from the password database, `~user` refused
(`path_other_user_home_unsupported`); a relative path is taken from the
invoking client's working directory and made absolute (a daemon a client
started resolves from that client's, issue 4's concern of the operator's);
the `resolved:` line prints the result, the `value:` line what the operator
wrote. It changes `audit.file` (no `$HOME`), a relative trust store (the
working directory, not the home), `watch.directory` and the ledger's root
(`~` honoured), and `daemon.socket` (`~` and a relative path made absolute,
no exit 112). Not taken: refusing a relative path (`--cd ./out` and the
trees' documented rule use it); a path relative to the configuration file
that sets it (a `--set` or `KARVI__` value has no file; includes keep their
own rule); the trust store's relative path left under the home (two rules
again); `$HOME` anywhere.

**Issue 6, the scoreboards, the operator's action, agreed.** Executed in the
namespace, individual mode and then after `setup shared` with
`/dev/shm/karvi/scoreboards` closed to the operator (root's, 0755), each
scoreboard aged three days and `karvi-prune --days 1 --dry-run --verbose`:

```text
== individual: watch before any activity
  watch| (no retained activities)
  /home/neteng/.local/share/karvi                          <- watch made the private root
== individual: a command, then watch and prune
  board: /home/neteng/.local/share/karvi/state/scoreboards/261006-003336-00.json
  watch|   261006-003336-00  00:33:37  completed   netops    cmd   1/1   0   0  srv1
  prune| walk kind=scoreboard path=/dev/shm/karvi/scoreboards    <- the board aged 3 days, --days 1: not walked
== shared, the scoreboards closed to the operator: a command, then watch and prune
  warning: shared scoreboard directory unavailable (/dev/shm/karvi/scoreboards: permission denied); using private fallback /opt/karvi/users/netops/state/scoreboards
  board: /opt/karvi/users/netops/state/scoreboards/261006-003337-00.json
  watch| (no retained activities)                            <- the operator's own job is invisible
  prune| walk kind=scoreboard path=/dev/shm/karvi/scoreboards
```

`karvi watch`, a view, made the private root (it calls `ResolveBaseDir`);
it read the fallback only when the shared folder was absent, so with the
folder closed the operator's own job, written to the fallback, was not on the
screen; `karvi-prune` walks `--scoreboards` alone, so the fallback is never
pruned, on every host without the scratch root. And the names did not match:
the place is the scoreboards in [`docs/FILES.md`](FILES.md), in
`karvi-prune --scoreboards`, and in `<basedir>/state/scoreboards`, while the
key, which every activity writes by and `watch` only reads, was
`watch.directory`, its default a literal path where the other places say
`auto`.

The rule, in three parts. (a) `watch.directory` becomes the top-level key
`scoreboards` (`KARVI__SCOREBOARDS`) beside `tempdir` and `spooldir`, default
`auto`: `/dev/shm/karvi/scoreboards` where the site's scratch root
`/dev/shm/karvi` exists (the folder made in it, with the root's bits, when
missing), else `<basedir>/state/scoreboards`; a folder present but closed is
passed by with its warning and its `passed:` line (issue 3). An operator's
run never makes `/dev/shm/karvi`: that is `setup shared`'s, and a root an
operator made would close it to the others and take root to repair. An
explicit path replaces the chain, used or refused, as every other place key's
is. `sessions.shared-capacity-root` keeps its name and takes `auto` by the
same shape, `/dev/shm/karvi/capacity` where the scratch root exists, else
`<basedir>/state/capacity`. `[watch]` keeps the viewer's own settings. A
breaking change: the registry's counter moves, the suites' settings follow, no
migration. (b) `karvi watch` makes nothing (`BaseDirPath`) and reads every
place of the chain that exists, the shared folder where it is readable and
the operator's private fallback where it holds files, one row per job, so the
team's jobs and the operator's own both show; under an explicit `scoreboards`
it reads that folder. (c) `karvi-prune` walks, beside `--scoreboards`,
`state/scoreboards` under each private root it walks (the operator's own, or
as root each site user root), its ownership rule unchanged. Not taken: the
key kept and the mismatch documented; `watch` reading only the first usable
place (today's defect in the closed case) or only the private fallback (it
loses the team's view the operator can still read); `karvi-prune` reading the
configuration (DESIGN keeps it free of one).

(d), agreed: no operator's run makes a place `setup shared` makes, whichever
key's path passes through it. Executed in the namespace with no scratch root,
an explicit value under it:

```text
== tempdir=/dev/shm/karvi/x, no scratch root
  command exit=0
  drwx------ netops:netops /dev/shm/karvi
== spooldir=/dev/shm/karvi/x, no scratch root          (the same)
== ssh.control-path-root=/dev/shm/karvi/x, no scratch root   (the same)
== watch.directory=/dev/shm/karvi/x, no scratch root
  stat: cannot statx '/dev/shm/karvi': No such file or directory
```

`MkdirAll` made the scratch root at 0700, the operator's, closed to every
other: what releases before 0.26.0 left and `setup shared` has to repair. The
rule: the scratch root `/dev/shm/karvi`, `/opt/karvi` and `/var/lib/karvi`,
their `users` and `shared`, and the trees under `shared` are made by `setup
shared` alone, whether a path reaches them by `auto` or explicitly. Inside
those that exist an operator's run makes its own folders, as now: its
`<username>` folder and `sockets` in the scratch root, a missing `scoreboards`
or `capacity` with the root's bits, its folder under `users`, the day and job
folders in the trees. An explicit path that would need one made is refused
before any device is contacted, with the registered `shared_directory_absent`,
naming the place, `sudo karvi setup shared`, and the key to set elsewhere;
`--explain` prints the refusal (issue 3). One guard in the one place that
makes the scratch, spool, and private chains' directories finds the missing
components and refuses a setup place among them; it covers all of them, so no
host's permissions are relied on (an operator reaches only `/dev/shm/karvi`
where `/opt` and `/var/lib` are root's). With every key at its default nothing
is refused: in individual mode every place is under `~/.local/share/karvi`,
the home the password database names, but the spool, `/tmp/karvi-<uid>`
(then `/var/tmp/karvi-<uid>`), which must cost disk and is never shared.
Not taken: guarding the scratch root alone (a writable `/opt` would repeat
it); the root made in the operators' group by an operator's run (the group is
the site's word, given to `setup`); such an explicit path passed by to a
fallback (an explicit value replaces its chain).

(e), agreed: `karvi-prune` run by an operator walks every place the
operator's runs could have written. Executed in the namespace:

```text
== a fresh host: prune before any activity
  prune| walk kind=activity path=/home/neteng/.local/share/karvi/jobs
  prune| walk kind=scoreboard path=/dev/shm/karvi/scoreboards
  /home/neteng/.local/share/karvi                     <- prune made the private root
== after setup shared (the home's job from before still there), prune as the operator
  prune| walk kind=activity path=/opt/karvi/users/netops/jobs
  prune| walk kind=activity path=/opt/karvi/shared/jobs
  prune| walk kind=transcript path=/opt/karvi/users/netops/transcripts
  prune| walk kind=transcript path=/opt/karvi/shared/transcripts
  prune| walk kind=scoreboard path=/dev/shm/karvi/scoreboards
                                                      <- ~/.local/share/karvi not walked
```

It walked the one private root the chain picks, made when missing, so after
`setup shared` the jobs an operator left under the home in individual mode
were never pruned; root's run walked the same. The rule: an operator's run
walks, where each exists and making nothing, the shared trees under
`sharedroot` and the shared scoreboards, as now, and every private root of the
operator's, the site's `users/<user>` under `/opt/karvi` and `/var/lib/karvi`
and the home's `~/.local/share/karvi`, each one's `jobs`, `transcripts`, and
`state/scoreboards`; it removes only what the operator owns, as now;
`--basedir PATH` replaces the private roots with that one. Root's run is
unchanged, the site's `users` roots and the shared trees, with their
`state/scoreboards` by (c); an operator's home is the operator's own run's.
A unit running it as an operator carries the home's root on its
`ReadWritePaths` line. Not taken: the one root the chain picks (today's gap);
root walking every home the password database names (a root job reaching into
the homes, where each operator's own timer covers them).

**Issue 7, every place at once, agreed.** Executed on the lab build:

```text
== every key
1595                          <- lines
177                           <- keys
== two keys
cli_positional_unexpected: config show accepts at most 1 positional argument(s), got ["basedir" "tempdir"]
== a recipe over the whole view, as the lines are today
basedir                  /tmp/nd.MlEH/s28/pb7
ssh.known-hosts-file     /tmp/nd.MlEH/s28/pb7/known_hosts
== a prefix
key: ssh
error: not found
```

The rule: `config show --explain KEY [KEY…]` (and `config show KEY [KEY…]`,
which implies `--explain`) renders each key named, in the order given, an
unknown one `error: not found` among the others, so a script takes the few
places it needs from one load of the configuration. The whole table is a
recipe, not an option: [`docs/FILES.md`](FILES.md), "A quick look at a
host", gives

```bash
karvi config show --explain | awk '/^key:/{k=$2} /^(resolved|passed):/{print k": "$0}'
```

one line per place and per candidate passed by, read from the host, nothing
created, beside the `stat` recipe for the modes; the help and the manual page
say the view takes several keys and that `resolved:` and `passed:` follow
their key. Not taken: a `--places` option or a new command word (chapter 23's
not-taken, and the recipe gives the table with no surface to keep in step with
issue 1's list); a prefix or a pattern (`ssh` is an unknown key and says so,
and a prefix would mix every other key under it); the view without a key
printing only the keys with a line (it changes the full view for every other
use).

**The design closed.** The build follows in sections, each committed on the
operator's word.

**Executed after the build.** The lab build of the tree after section 4
(`7da2d8f`'s content) in a private mount namespace, as for the design: in each
case the view's lines (FILES' recipe, or the keys named), then one `command`
against this host, then where it went:

| Case | The view | The activity |
|---|---|---|
| individual, before any activity | every place under `~/.local/share/karvi`, the spool `/tmp/karvi-1000`; the private root not made | took each, as named |
| after `setup shared`, before the operator's first activity | `/opt/karvi/users/netops`, the shared trees, `/dev/shm/karvi/netops` and its `sockets`, `/dev/shm/karvi/scoreboards` and `capacity` | took each, as named |
| the operator's scratch folder closed (0500) | `tempdir` at `/opt/karvi/users/netops/tmp`, `passed: /dev/shm/karvi/netops: not writable by the operator` | took `users/netops/tmp` |
| the shared jobs tree closed (root's, 0755) | `resolved: error: output_directory_not_writable: …` | exit 9, the same code and message |
| the scoreboards and the ledger closed | the private folders, each with its `passed:` line | the private folders, each with its warning; `watch` showed the operator's jobs |
| `/tmp` out of inodes, the spool folder there and open | `/var/tmp/karvi-1000`, `passed: /tmp/karvi-1000: no free inodes` | took `/var/tmp/karvi-1000` |
| `tempdir=/dev/shm/karvi/x`, no scratch root | `resolved: error: shared_directory_absent: /dev/shm/karvi is absent, …`; `config show` exit 0 | exit 9, the same refusal; nothing made |
| `users` at 0777, no folder for the operator | `basedir`, the store, and `tempdir` each `error: private_directory_not_writable: …` | exit 9, the same message |
| `config show basedir ssh spooldir` | three blocks, `key: ssh` / `error: not found` between | |

Issue 5's run on the build (every key at `~/NAME`, then at `rNAME`, `HOME`
elsewhere): every place, the audit file, the scoreboards, and the ledger
included, went under the account's home, then under the working directory;
`daemon.socket` at `~/d.sock` and at `d.sock` started the daemon on
`/home/neteng/d.sock` and on the working directory's, each `run` exit 0, where
the `2cdc5cc` build had exited 112. Issue 6(d)'s, with `/opt` writable by
everyone so nothing but the guard stood in the way: `tempdir`, `spooldir`,
`ssh.control-path-root`, the trust store, and `audit.file` under an absent
`/dev/shm/karvi`, `output.root` under an absent `/opt/karvi`, and
`daemon.socket` under the scratch root, each exit 9 with
`shared_directory_absent` naming its key and nothing made, where the earlier
build had made each root at 0700, the operator's (`transcript.root` is not read
by a `command`). Issue 6's: `karvi watch` before any activity made nothing;
with `/dev/shm/karvi/scoreboards` closed it showed the operator's job written
to the fallback, where it had shown none. Issue 6(e)'s: on a fresh host
`karvi-prune --verbose` walked only the shared scoreboards and made nothing;
after `setup shared`, with the home's job from before,

```text
walk kind=activity path=/opt/karvi/users/netops/jobs
walk kind=activity path=/home/neteng/.local/share/karvi/jobs
walk kind=activity path=/opt/karvi/shared/jobs
walk kind=transcript path=/opt/karvi/users/netops/transcripts
walk kind=transcript path=/home/neteng/.local/share/karvi/transcripts
walk kind=transcript path=/opt/karvi/shared/transcripts
walk kind=scoreboard path=/opt/karvi/users/netops/state/scoreboards
walk kind=scoreboard path=/home/neteng/.local/share/karvi/state/scoreboards
walk kind=scoreboard path=/dev/shm/karvi/scoreboards
```

and root's run walked the site's root, the shared trees, the site root's
`state/scoreboards`, and the shared scoreboards. Verification at each section:
gofmt, vet, every Go test (each twin against what its maker then takes:
absent, closed, explicit, the guard, no free inodes), `make generated-clean`,
the full battery on the section's lab build, and the run at width N=32 against
the previous commit's build after sections 2 and 3, within the noise; the
released `bin/` unchanged.

**Found on the way.** An explicit `ssh.known-hosts-file` under an absent setup
place was refused once per device, the message lost behind `command failed for
name:srv1`; the store's path is now checked at the job's admission with the
scratch and the spool. The ledger never judged its root's own permissions: its
twin, judging by `access(2)`, named the private folder for a root closed to
the operator while `capacity.New` took the root; `ensureRoot` now checks it.
`config show` still took one positional (the parse table's `maxPos: 1`), found
by the first run of several keys. `configs/example.toml` and
`development.toml` set both scratch folders to `~/.local/share/karvi/…`, which
the scoreboards and the ledger had ignored; both settings are removed, `auto`
giving the same private folders. `configload.ResolvePath` and
`systemssh.expandHome` were read by nothing and are removed.

**Built** in four sections on the operator's word: `8fa4c8f` the places'
rules (one path function, the guard, each chain's chooser and twin), `0da4268`
the scoreboards (the key, the `auto` defaults, `watch`'s reading,
`karvi-prune`'s walk, the suites and packaging), `7da2d8f` the view (the
`passed:` lines, every place key, several keys, the help), and the documents:
FILES, OPERATIONS, SCALE, PRUNE, SSH-HOST-KEY-POLICY, `karvi.1`,
`karvi-prune.8`, `karvi-watch.1`, ROADMAP (the item removed), and CHANGELOG.
The chapter is closed.

**Found after the close.** Before the release: the `scoreboards` row carried
no `Since`, so the registry gave it the default `0.2.0` where `ssh.identities`,
new in the same release, says `0.27.0`; and `watch.directory` had no row among
the removed keys, so a configuration setting it met `config_unknown_key` (from
the environment `config_unknown_environment`) where a removed key meets
`config_key_removed` with what replaces it. The row says `Since: "0.27.0"`, and
the key is refused from a file, the environment, and `--set` alike:

```text
config_key_removed: removed in v0.27.0; the scoreboards' folder is the top-level key scoreboards now for watch.directory at --set[3]
```

Registry 26 stays: `Since` is a field of the rows the counter already covers.

## 29. The release 0.27.0 (2026-10-06)

The fourth public release, on the operator's word, carrying chapters 22 to 28;
before the number, the two gaps chapter 28 left in the registry and the
removed keys, closed as a section of their own. The sequence is
[chapter 21](#21-the-release-0260-and-licensemd-2026-10-04)'s, with the same
tools.

**What it gains.** A site installs the Linux servers over the exec channel, the
output as the terminal showed it, a command's own bounds and the daemon's runs
bounded as their invocations said, the stream-mode fixes, and every place
resolved by one rule and named by `config show --explain`, from a published
artifact; and a configuration that still sets `watch.directory` is told what
replaces it.

**Before the number.** The `scoreboards` row carried no `Since`, so the
registry gave it the default `0.2.0`, and `watch.directory` had no row among
the removed keys, so a configuration setting it met `config_unknown_key` (from
the environment `config_unknown_environment`) where `ssh.pubkey-authentication`
meets `config_key_removed` with what replaces it. `afd12df` gives the row
`Since: "0.27.0"` and the key its row, refused from a file, the environment,
and `--set` alike; registry 26 stays, `Since` being a field of the rows the
counter covers. The full battery passed on its lab build, the canary 0 hits.

**The sequence, as run**, 46 minutes 21 seconds from the baseline's start to
the artifacts' end, the stops for the operator's word included:

| Step | Wall (UTC) | Result |
|---|---|---|
| the baseline on a clean clone of `dev` at `afd12df` | 12:32:12 to 12:39:10 | gofmt, make, the release verifier, exit 0 each |
| the number in its eight places; the release-identity build | 12:52:20 | `BUILD_TIME=2026-10-06T00:00:00Z` given to every tool; the changelog's Unreleased block became the release's, under a lead paragraph naming what a site has to change |
| the compatibility example | 12:52:40 | the released v0.26.0 executable, copied out of `bin/` and checked against `CHECKSUMS.sha256` before the rebuild, started its daemon; this client read `compatible: false` on the version alone, its run was refused with `daemon_incompatible` (exit 112) before any job, the client's `daemon stop` ended it |
| 1/3 | 12:55:14 | `60ee9a9` |
| the core evidence | 12:55:19 to 12:57:22 | 875 named tests across 83 packages, vet 0, both socket lengths exit 0 |
| the documents | 13:05:40 | `6b9dcb4` (2/3): `release/` from the v0.26.0 pattern; BUILD-HOWTO's registry line, stale since 0.26.0 |
| the remaining evidence | 13:05:44 to 13:12:15 | the shipped checks exit 0, the release verifier exit 0, the checksums unchanged by its rebuild; the replay skipped |
| 3/3, the tag, `main` | 13:13:17 | `8250167`, `karvi-v0.27.0`, `main` fast-forwarded from `72bf32d` |
| the artifacts | 13:13:27 to 13:18:33 | the bundle reproducible byte for byte and verified from its own archive; 15,760,203 bytes, 0.3 MB more than v0.26.0's |
| the push and the GitHub release | 13:21:27 | `dev`, `main`, and the tag pushed; release `karvi-v0.27.0` with the three assets, marked latest; the asset downloaded back matches |

**Executed.** The section's refusal, the example's turning points, and the
published state:

```text
$ karvi --set 'watch.directory="/tmp/x"' config show basedir    # afd12df's lab build
config_key_removed: removed in v0.27.0; the scoreboards' folder is the top-level key scoreboards now for watch.directory at --set[3]
$ grep -E 'client_version|^compatible|^exit=112|^daemon_incompatible' release/evidence/ipc-schema-compat.log | cut -c1-96
client_version: 0.27.0
compatible: false
exit=112
daemon_incompatible: running daemon version 0.26.0 uses IPC schema 10; karvi 0.27.0 uses schema 10,
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease)"'
latest: karvi-v0.27.0 draft=false prerelease=false
$ curl -sL .../karvi-v0.27.0-source-linux-amd64.tar.gz | sha256sum | cut -c1-16; cut -c1-16 karvi-v0.27.0-source-linux-amd64.tar.gz.sha256
b724a3b5149e3acd
b724a3b5149e3acd
```

**Found on the way.** The credential package moved from 1 to 2 with the
operator's keys, a counter the hand-off's list did not name; the lead
paragraph, the build result, and the manifest carry it, read from the source
at both tags. BUILD-HOWTO's §8 still named registry 22, stale since 0.26.0's
24; the 2/3 sweep set it to 26. The scrapligo evidence said the parity suite
ran against the fake IOS XE device; since S35a to S35f it runs the Linux
persona as well, and the sentence names both. The compatibility example's
script and the 2/3 generator of chapter 21 had not been kept; the script was
rewritten and is kept beside the tree with this release's logs. Its rehearsal,
with a lab build still numbered 0.26.0 as the client, found that such a build
passes the daemon's version check against the released 0.26.0 daemon and is
refused one step later, by the daemon's header check (`job_header_invalid:
schema_version: 11 is not the supported version 10`, exit 112); a release's
number makes the pair `compatible: false` before that.

**Not taken.** The plan schema in the daemon's compatibility check: only a
development build shares a released version, and the header check refuses its
job before anything runs. A patch release for the removed-key row: it rides
with the number it names.

**Roadmap.** The outline's items, the scratch sweep first; the package's
contents, the roadmap's first item.

## 30. The scratch sweep (2026-10-06)

The outline's item "the scratch sweep": what a session killed outright leaves
in the scratch, where [`docs/DESIGN.md`](DESIGN.md) says that nothing sweeps
it.

**What it gains.** In individual mode the scratch is `<basedir>/tmp`, on disk,
so what each killed session leaves stays across reboots and grows with every
kill; in shared mode it is `/dev/shm/karvi/<user>`, memory until the next boot.
The files are small and hold no secret (the `ssh` configuration is a kilobyte
of paths and algorithms; the askpass socket is dead; the timing log grows with
the session's output), so the gain is a scratch that stays bounded and the
DESIGN gap closed. The cases found a larger one, issue 2. It waits on nothing.

**Executed: the ground.** On a lab build of `afd12df`, every place under a lab
folder, against this host's OpenSSH by the operator's key: a `command` over
`system` running `sleep 30`, killed with `SIGKILL`, on the shell channel
(`bast1`, `linux_shell`) and on the exec channel (`srv1`, `linux`); a `run`
whose daemon was killed so; and a recorded login whose karvi was killed so.

| Case | Left in the scratch | Left running |
|---|---|---|
| `command`, shell channel, the client killed | `karvi-ssh-*.conf` | its `ssh`, its parent now init, holding the remote login shell two minutes later |
| `command`, exec channel, the client killed | `karvi-ssh-*.conf` | nothing here: the master's death signal ended it and its socket; the remote `sleep` ran on (`remote_command_not_stopped`) |
| `run`, shell channel, the daemon killed | `karvi-ssh-*.conf` | its `ssh`, as in the first case |
| `login --record`, karvi killed | `karvi-ssh-*.conf`, `karvi-script-*.timing`, `askpass-*.sock` | nothing once the terminal closed; the transcript kept raw, as documented |

**Issue 1, the sweep's rule, agreed.** Each scratch file karvi makes carries
its maker's pid in its name, `karvi-ssh-<pid>-*.conf` and
`karvi-script-<pid>-*.timing`, where `CreateTemp`'s random suffix alone named no
owner; such a file is swept by the spool's rule (`output.SweepSpools`): the name
karvi makes, owned by the operator, its pid not alive as a karvi executable.
The askpass socket is swept by the control sockets' rule: the name karvi makes,
owned by the operator, and refusing a connection ([chapter
33](#33-the-askpass-socket-named-by-its-makers-pid-2026-10-07) replaced it by
the maker's pid: the probe took a live broker's one connection). The sweep runs
where those two run, at the daemon's start and at every admission, and at a
login's start, which has no admission, over the scratch the invocation resolves;
anything else in the folder is not karvi's and is not touched. Not taken: a
sweep by age (a recorded login runs for hours); `karvi-prune` (it reads no
configuration, cannot judge an owner alive, and would reach the scratch only by
a walk of its own); every candidate of the chain (the other sweeps take the
place resolved).

**Issue 2, a session's processes end with karvi, agreed.** The ground's first
and third cases left more than files: on the shell channel the system
transport's `ssh` has no death signal, where the exec masters have one, so when
its parent died its standard input reached EOF, which on a pty does not end the
remote shell, and the device's session was held: a vty on a router until its
exec-timeout, on a server without `TMOUT` for good. A plain `login` killed with
its terminal still open left its `ssh` the terminal's foreground job (`S+`),
its parent init, competing with the shell until the terminal closed. The
in-process transports have no such case; their connection ends with the
process. A trial in a scratch worktree started the shell channel's `ssh` as
the exec master is started, then ran the cases again:

| Case | `afd12df` | The trial |
|---|---|---|
| `command`, shell channel, the client killed | `ssh` under init, the remote shell held after two minutes | `ssh` ended at once; no session from 127.0.0.1 left |
| `run`, shell channel, the daemon killed | the same | `ssh` ended at once; no session left |

The rule: every OpenSSH or `script(1)` process karvi starts for a device
session ends when its parent dies: the shell channel's `ssh`, the interactive
`ssh` of a login, and a recorded login's `script(1)`, which ends its own child
on `SIGTERM`. Each is started as the exec master is, `Pdeathsig: SIGTERM`, by
one goroutine that holds its OS thread for the process's life, since the
signal follows the thread that started the child. A killed karvi ends the
device's session as a closed connection does; the remote shell takes its
hangup, so a shell command, unlike an exec one, does not run on. The DESIGN
entry for the masters widens to every session process. The killed sessions
also left an `askpass-*.sock` each, the broker started for every system
session under keys too; issue 1's rule takes them. Not taken: a sweep of
orphaned `ssh` processes at the next start (the session held until karvi next
runs, and another process judged by its command line); `ServerAlive` (the
device answers it, so a live abandoned session never ends); the login left to
the terminal's hangup (a killed karvi under an open terminal leaves an `ssh`
fighting the shell).

**Found on the way: a lost exit status on the system transport's exec
channel.** The full battery on section 2's lab build failed in the parity
suite: S35a's `ls /nonexistent` over `system` was `command_exit_missing`,
"closed without an exit status", where every other stream had exit 127. Run
again and again, the parity suite's S35 cases failed so on that build in the
battery, in one run of the suite alone (S35b), and in 2 of 35 loops; on the
build before it in none of 35 loops and two batteries; and on the released
0.27.0 executables in 1 of 20 loops, S35a's first record, `uname -snrm`, over
`run`: a command that exits 0. Forty runs of S35a's commands per build outside
the suite lost nothing. Every failure is one family: over `system`, on whichever
record, the command's status or signal is lost. karvi says so only when the
command's `ssh -S` client exits 255 or by a signal and the master's lines show
no status for its channel, so the race is in that client's exit or in the
lines' attribution to the command (the settle wait included); it is not the
sweep's, which in the suite finds an empty scratch at admission and touches
neither the client nor the master. Section 2 was committed on the operator's
word after a battery that passed, and the race is an item of its own, taken up
after this effort. Its cause was the fake device's, not karvi's: [chapter
32](#32-the-lost-exit-status-found-in-the-fake-device-2026-10-07).

**Executed after the build.** Each kill case on a lab build of `afd12df` and on
the build of section 1, each from no session (`who` counts the sessions from
127.0.0.1):

| Case | `afd12df` | Section 1 |
|---|---|---|
| `command`, shell channel, the client killed | `ssh` running, the session held | `ssh` ended, no session |
| `run`, shell channel, the daemon killed | `ssh` running, the session held | `ssh` ended, no session |
| `login`, karvi killed, the terminal open | `ssh` running, the session held | `ssh` ended, no session |
| `login --record`, karvi killed, the terminal open | `script(1)` running, the session held | `script(1)` ended, no session |
| `command`, exec channel, the client killed | the master ended, its socket removed, the remote `sleep` running on | the same |

Then on the build of section 2, with a file under an earlier release's name,
`karvi-ssh-1234567.conf`, in the scratch throughout:

| Left by | Swept by | Removed |
|---|---|---|
| a `command` killed on the shell channel | the next `command`'s admission | its `karvi-ssh-<pid>-*.conf` and `askpass-*.sock`, each a `--debug` line `scratch_abandoned_removed: …` |
| the same | the daemon's start | the same two, each a `daemon.log` line `code=scratch_abandoned_removed path=…` |
| the same | a login's start | its configuration |
| a `login --record` killed | the next login's start | its `karvi-script-<pid>-*.timing`, configuration, and socket |
| a `command` still running | another `command`'s admission | nothing |

The earlier release's file was left in every case. Verification at each
section: gofmt, vet, every Go test (`osutil.StartTied`'s, which kills a parent
and fails with the signal removed; the sweep's names, its kept and removed
entries, and the daemon's half), `make generated-clean`, and the full battery
on the section's lab build, run again for section 2 after the race above; the
record and read paths untouched, so no run at width.

**Built** in three sections on the operator's word: `ea88a24` the session
processes tied to karvi (`osutil.StartTied`, the shell channel's `ssh`, a
login's `ssh`, a recorded login's `script(1)`, the exec master), `295e445` the
sweep (the names by pid, `osutil.SweepScratch`, the shared `KarviAlive`,
`ownedBy`, and `socketAbandoned`), and the documents: DESIGN (one entry for
both, the masters' and the transcripts' entries pointing at it), FILES,
OPERATIONS, COMMAND-TROUBLESHOOTING ("A karvi killed outright"),
TRANSPORT-DRIVER-ARCHITECTURE, and CHANGELOG. Chapter 31 was made between the
first two. The chapter is closed.

## 31. `command` over the native transport by default (2026-10-06)

On the operator's word, while [chapter 30](#30-the-scratch-sweep-2026-10-06) was
being built: `command` runs over the native transport unless asked otherwise,
as `run` does, and `login` stays on `system`.

**What it gains.** One transport by default for every non-interactive activity,
the one the parity suite proves against `system`, without an OpenSSH process,
a generated configuration, or an askpass socket per device; `login` keeps
OpenSSH, which attaches the operator's terminal. It waits on nothing: every
build carries `scrapligo-v1`, and since chapter 24 it runs the exec channel and
the operator's keys as `system` does.

**Executed.** On lab builds of `ea88a24` and of the change, a `command` to
`bast1` (`linux_shell`) and to `srv1` (`linux`) on this host, each with no
transport named, then the two ways back to OpenSSH, then a login:

| Case | `ea88a24` | The change |
|---|---|---|
| `command bast1`, `command srv1` | `transport=system`, exit 0 | `transport=native`, exit 0 |
| `command bast1 --transport system` | `transport=system` | `transport=system` |
| `--set 'ssh.command.transport="system"'` | `transport=system` | `transport=system` |
| `login bast1` | `transport=system` | `transport=system` |

**The rule.** `ssh.command.transport = "default"` resolves to `native`, as
`run`'s does; `login`'s resolves to `system`. The key and its default value are
unchanged, so the registry stays 26, and the precedence is as before: the
command line's `--transport`, an inventory row's transport or its source's
default, the mode's key, then the mode's default. A breaking change, in the
changelog; README, the quick start, the transports guide, and the architecture
note say so, and the example configuration's `[ssh.command]`, which spells out
each mode's default, says `native`.

**Found on the way.** The full battery on the change's build stopped twice in
its third lane: the suites that map `system` to a fake `ssh` script and run
`command` with no transport named had relied on `command` meaning `system`, and
the first of them exited 108 at its first `command` without a word, under `set
-e`. Eleven such suites, ten on their command lines and `v080` in its
configuration file, now set `ssh.command.transport = "system"` beside the fake;
`halt` and `transcript` run no `command`, and the device-qualification script
names the transport on every call. The third run passed.

**Not taken.** A new key or a new selector value (the mode's default is what
`default` already names). `login` on the native transport: its interactive
session attaches the terminal to OpenSSH, and the help says a login requires a
system-compatible slot.

## 32. The lost exit status, found in the fake device (2026-10-07)

The race [chapter 30](#30-the-scratch-sweep-2026-10-06) found on the way: over
`system`, on whichever record of the parity suite's S35 cases, a command's
status or signal lost, `command_exit_missing` where the other streams had the
real one. The operator asked for its cause from a failing run with the
evidence kept, before any design.

**What it gains.** A parity suite and a battery that no longer fail at random,
and the knowledge that karvi's exec channel was right: each failure recorded a
channel that did close without a status. It waits on nothing.

**The evidence.** A lab copy of `5f4b71d` logged, with times, every line of the
master's stderr, each `ssh -S` client's start and exit and what the settle wait
returned, and each client's own DEBUG3 log through `-E`, which leaves its stderr
the command's; the suite's copy kept a failing run's work directory and each
combination's `fake.err`. S35 in a loop:

| Series | The lab build | Failed |
|---|---|---|
| `cl` | karvi's lines and the clients' logs | 1 of 21 |
| `d2` | and the master at DEBUG2 | 1 of 12 |
| `d3` | and the fake logging each step of its exec end | 7 of 7 |
| `sf` | `d3`'s, the status sent before the end of output | 0 of 20 |

In `cl`'s failure (S35c over `run`, `both`) the master made channel 2, sent the
command, and freed the channel with no `client_input_channel_req` line between:
it never received a status, so the lines' attribution was not at fault. The
client's log ends `read header failed: Broken pipe`, `Control master terminated
unexpectedly`, its exit 255. In `d2`'s (S35b over `run`, `uname -snrm`, its
output in the record) the master's DEBUG2 lines read `rcvd eof`, `send close
for remote id 0`, `rcvd close`, and no status. In `d3` the fake's own lines
said why:

```text
race: 07:17:29.140823 "uname -snrm" eof sent: <nil>
race: 07:17:29.140993 "uname -snrm" exit-status not sent: EOF
```

**The cause.** The client is started with `-n`, so the channel's side toward
the device is at its end from the start; when the device's end of output
arrives and the output is written, the master closes the channel at once. The
fake sent its output, its end of output, and then the status, each a write of
its own. When the master's close came between the last two, x/crypto answered
it with its own close and marked the channel closed, and the status write
failed with `io.EOF`. The native transport never closes a channel before the
device does, so its streams kept the status; the released executables are
affected only through the fake the suite builds.

**A real server.** This host's `sshd` through the same master and client:
`uname -snrm` and `ls /nonexistent` read `rcvd eof`, the status, `rcvd close`,
the three together. A command that closes its output a second before it ends
(`exec >/dev/null 2>&1 </dev/null; sleep 1; exit 3`) made the gap real: the
master sent its close at the end of output, and `sshd` still sent the status
after it, which the master took; the client exited 3, and 255 with the signal
for `kill -TERM $$`.

**The rule.** The fake's exec end sends the status or the signal before its end
of output, then closes; the comment says why it differs from `sshd`'s order,
and the fake's entry in [`DESIGN.md`](DESIGN.md) holds the rule. On the tree
with the change, S35 in a loop: 0 of 80.

**Not taken.** A fake that holds its close back for the status, as `sshd` does:
x/crypto answers a close itself. A change to karvi's exec channel: it reported
what happened. The evidence is kept beside the tree
(`release-design-evidence/race-2026-10-07`).

**For later.** A real server that behaves as the fake did (the end of output,
then the status, and nothing after a close) would lose the status over `system`
and be recorded `command_exit_missing`, rightly; whether karvi guards against
one, for instance by keeping the client's input open so that the master never
closes first, is an issue of its own.

## 33. The askpass socket named by its maker's pid (2026-10-07)

Found while [chapter
32](#32-the-lost-exit-status-found-in-the-fake-device-2026-10-07) was verified:
the full battery's canary suite failed at `r3`, two `run` clients of one
operator at once through one daemon, each with its own password; one exited
101, "did not authenticate with its own password". The operator asked for its
cause from a failing run with the evidence kept.

**What it gains.** Jobs of one operator that overlap over `system` with a
password authenticate again: in the daemon, or a `run --no-daemon` beside
another job, since they share the scratch. The defect came with the scratch
sweep ([chapter 30](#30-the-scratch-sweep-2026-10-06)) and never shipped. It
waits on nothing.

**The evidence.** The canary suite, `r3` failing:

| Executables | Failed |
|---|---|
| the released 0.27.0 | 0 of 15 |
| `5f4b71d` | 5 of 15 |
| `46859c9`, `ea88a24`, `2029987` | 0 of 10 each |
| `295e445`, the sweep | 2 of 10 |

A copy of the suite kept a failing run's work directory. Job a's record read
`ssh_process_failed`, "exit status 91", the fake `ssh`'s exit when its
`$SSH_ASKPASS` fails; job b was admitted at 41.784 and job a failed by 41.794;
no `scratch_abandoned_removed` line anywhere. A lab test with no suite, a
broker started and the scratch swept before the helper's request:

```text
sweep=false removed=[] socket after: <nil>; the helper's request: secret: login-secret
sweep=true removed=[] socket after: stat …/askpass-89714561b2f7725f.sock: no such file or directory; the helper's request: dial: … connect: no such file or directory
```

**The cause.** The sweep judged an askpass socket by connecting to it and
closing: one that refused was abandoned. The broker serves one connection: it
took the sweep's as its one, failed to read a request from it, closed, and
removed its socket, so the job's helper found none. The sweep removed nothing
and logged nothing, since the socket had answered.

**The rule.** The broker's socket is `askpass-<pid>-<16 hex>.sock`
(`osutil.AskpassSocketName`), named by its maker's pid as the scratch's files
are, and `SweepScratch` removes one whose pid is not alive as a karvi
executable; it connects to no socket. In the daemon the maker is the daemon,
so every job's broker stays. A socket under 0.27.0's name is not touched.
`socketAbandoned` stays with its one user, the control sockets' sweep. The
changelog's entry for the sweep, `FILES.md`'s row, and the sweep's entry in
[`DESIGN.md`](DESIGN.md) say so; `TestSweepScratchConnectsToNoSocket` holds a
live and a dead pid's socket listening and fails if either is connected to.

**Executed.** On a lab build of the change, the canary suite 0 of 20, and the
full battery passed. A karvi killed outright while its fake `ssh` waited
before asking for the password, then the next run:

```text
karvi pid 281855
srw------- askpass-281855-aa00721117be68e6.sock
after kill -9:
srw------- tmp/askpass-281855-aa00721117be68e6.sock
second run exit 0
DEBUG scratch_abandoned_removed: removed the abandoned scratch file …/state/tmp/askpass-281855-aa00721117be68e6.sock
DEBUG scratch_abandoned_removed: removed the abandoned scratch file …/state/tmp/karvi-ssh-281855-4194296846.conf
askpass sockets left: 0
```

The control sockets' probe on this host's OpenSSH master: three connections
made and closed, then `-O check` answered (`Master running`), and a command
ran with its exit 4. A master serves many clients, so that sweep keeps its
probe.

**Found on the way.** One executor test kept its scratch under `t.TempDir()`,
whose path holds the test's name; with the pid the socket's path passed 107
bytes and the broker failed to start (`askpass_start_failed`). Its harness
takes `testsocket.Dir`, as the others do, whose base is now at most 56 bytes
for a name of 37 (an askpass socket under a seven-digit pid). Under this
session's umask 0002 the smoke suite's work directory was made 0775 and karvi
refused the trust store in it (`host_key_directory_permission`); fifteen of the
suites make their work directory by the umask.

**Not taken.** A broker that waits past a connection that sends nothing: its
one-use rule changed, and a probe still races the helper. No sweep of askpass
sockets: a killed karvi's would stay. A guard for a 0.27.0 socket's name: no
migration. The evidence is kept beside the tree
(`release-design-evidence/r3-sweep-2026-10-07`).

**For later.** The scratch has no check that an askpass socket's path fits, as
`ssh.control-path-root` has (`control_path_root_too_long`): a long `tempdir`
fails at the broker's start. The suites' work directories by the umask.

## 34. A `.jsonl` stream's records read by one function (2026-10-07)

The outline's item: the qualification script's `first_code()` and the suites'
greps on `"status"` to `scripts/lib/json.sh`, one tested function.

**What it gains.** One reader for the command records of a `.jsonl` stream in
place of about seventeen text matches in nine scripts and the qualification
script's two helpers. A match like `grep -c '"status":"succeeded"'` holds for
one layout only, the failure `json.sh`'s own header records from the day the
`.json` files were indented; `first_code()` took the first `"code"` anywhere in
the stream, which could be a notice's. It waits on nothing.

**The rule.** `jsonl_records FILE PATH...` prints one line per command record
(a line holding `record_id`; the job summary and any other line are skipped),
the values at the PATHs tab-separated in the order given. A path is
`json_get`'s, the two sharing one walk (`JSON_PY_WALK`); an absent value is
empty; the values `*` matches are joined by commas; a string holding a tab or a
newline prints as JSON writes it, quoted, so a record stays one line and its
fields stay apart. A line that is not JSON, or a file that cannot be read,
exits 2. The assertion stays the script's, on that output:

| Site | Before | After |
|---|---|---|
| counts of a status (halt, hostkey, canary, v0100, the qualification's D8) | `grep -c '"status":"x"'` | `jsonl_records F status \| grep -cx x` |
| an error code (hostkey) | `grep -c '"code":"host_key_changed"'` | `jsonl_records F error.code \| grep -cx host_key_changed` |
| a notice (native S26) | `grep -q '"code":"platform_unknown_fallback"'` | the first record's `notices.*.code` |
| address with status and decision (canary p1) | two greps on one line | `jsonl_records F selected_address status ping.decision`, one `grep -qx` per row |
| status with bytes (the scale run) | one pattern in both orders | `jsonl_records F status output_bytes \| grep -cx` |
| `statuses()` | a loop of `json_has` and `json_get` | `jsonl_records "$1" status \| paste -sd, -` |
| `first_code()` | the first `"code"` anywhere | `jsonl_records "$1" error.code \| grep -m1 .`, the first record's error |
| the daemon status report (canary d1, v0100 d2) | `grep '"status": "running"'` | `json_is F daemons.0.status running` |

Two assertions became stronger: the halt suite's three statuses in their order,
and the smoke suite's two records both succeeded. `CONTRIBUTING.md`'s JSON rule
names the function, and the qualification runbook's `python3` row lists the
script's reads.

**Tab, not comma.** The operator asked whether a comma could separate the
fields. Read from the kept canary streams of [chapter
33](#33-the-askpass-socket-named-by-its-makers-pid-2026-10-07): of their
sixteen records' string values two held a comma and none a tab, an object or
array value prints as compact JSON full of commas, and `*` already joins by
comma:

```text
$ jsonl_records r3a.out status error
connection_error	{"code":"ssh_process_failed","category":"connection","message":"exit status 91",…}
```

The same reading showed a value with a newline breaking a record across lines
(`output`, `canary device output` and the line after it), hence the quoting.
A script writes an expected line with `printf '%s\t%s'`.

**Executed.** On a lab build of the tree, under umask 022: `json-test.sh` 51
cases; the halt, host-key, smoke, canary, and v0100 suites, the parity suite's
S26, and the scale run at N=8 passed; the qualification script with `FAKE=1
CONCURRENCY=2` passed (70 pass, 8 observe, 4 skip), its D7 reading
`host_key_not_enrolled` and `host_key_changed` through `first_code` on both
transports and its D8 `4 records succeeded` on each. A copy of the halt and
host-key suites with a wrong expectation failed where it should:

```text
+ [ succeeded,authentication_error,not_started_halt = succeeded,not_started_halt,authentication_error ]
+ grep -cx host_key_unknown
+ [ 0 -eq 1 ]
```

**Not taken.** `first_code`, `statuses`, and a counter as three functions: one
reader and the shell's own tools cover them. `json_get` taking a whole
`.jsonl`: it reads one document by design, and a stream wants the records'
filter. A comma, or another printable separator: values hold commas, spaces,
and the `|` of a command line.

## 35. The qualification script's scratch in its short directory (2026-10-07)

The outline's item: the qualification script's default evidence path. Run with
`FAKE=1` from the tree, every `system` row had failed `askpass_start_failed`,
and the lab runs since have set `EVIDENCE` to a short path.

**What it gains.** The script runs from where the operator stands, the tree or
a home, with the evidence where it was made, and no `EVIDENCE` needed for a
socket's sake. It waits on nothing.

**The cause.** The evidence directory is
`$PWD/karvi-qualification-<device>-<stamp>`, and karvi's base directory is under
its `work/`; the scratch, `<basedir>/tmp` by default, is where the askpass
broker makes its socket, and a Unix socket's path holds 107 bytes. The daemon's
socket was already in a short directory of the script's own (`SOCKDIR`, from
`mktemp`) for the same reason. Since [chapter
33](#33-the-askpass-socket-named-by-its-makers-pid-2026-10-07) the socket's name
carries the maker's pid, up to seven bytes more, so a run from a directory as
short as a home overflowed too. `FAKE=1 ROWS=D1` from lab directories of the
tree's length (24 bytes) and of `/home/neteng`'s (12):

```text
D1 command.system exit: fail (exit 1, expected 107: askpass_start_failed: command failed for name:fake-iosxe)
askpass_start_failed: listen unix /tmp/nd.OWme/karvi-qualification-fake-iosxe-20261007T164808Z/work/base/tmp/askpass-330093-a9ca6fab80ce94ac.sock: bind: invalid argument
```

The second path is 111 bytes; with the earlier name it was 105 and fitted.

**The rule.** The default evidence path stays. The script's configuration names
`tempdir = "$SOCKDIR/tmp"`: the scratch joins the daemon's socket in the short
directory, removed at exit, and its comment says both. Nothing in the scratch
is evidence. `control-path-root` is not moved: the script's rows open no exec
channel, and the runbook's production-server rows make a short directory of
their own.

**Executed.** With the change, `FAKE=1 ROWS=D1` from both directories passed
(`command.system` exit 107, parity 3 records equal in 4 streams), and the full
`FAKE=1` run from the tree's length passed (70 pass, 8 observe, 4 skip), no
`askpass_start_failed`, no short directory left.

**Not taken.** A default evidence path under `/tmp`: evidence is to outlast the
run and be found where it was made, and a reboot empties `/tmp`. A shorter
directory name: a deeper working directory overflows still. karvi refusing a
scratch too long for its socket with a plain code: the outline's item of its
own, which names the failure but does not remove it.

## 36. A recorded login's own lines at the first column (2026-10-07)

The operator's report: `login --record` with `--debug` showed a lot of
whitespace inserted into the display, tabs or spaces, that shifted the
information. The operator asked for it to be looked at.

**What it gains.** A recorded login's screen that reads as an unrecorded
one's: karvi's lines, each at the first column. It waits on nothing.

**The evidence.** A lab build of `4e6d78a`, `login --record --debug` to this
host's OpenSSH under an 80 by 24 pseudo-terminal, every byte the terminal
received kept and the screen drawn from them:

```text
|13:23:56 2026-10-07 DEBUG activity=login config_digest=eff2d2fae74cd0674d9d46140
|b86e33563668493fd737578f1d60d5d6d9f7667 config_sources=""
|                                                         13:23:56 2026-10-07 DEB
|UG login transport selector="system" implementation="system" kind=system
|                                                                        13:23:56
| 2026-10-07 DEBUG login target set candidates=1 selected="127.0.0.1" dispatch_or
```

Every line of karvi's between the two `! transcript=` lines ended in a line
feed alone, where the device's ended `\r\n`. Without `--debug` the login's
header showed it too, its wrapped row starting at the last column (a lone `t`,
then `ransport=system`). An unrecorded `login --debug` ended every line `\r\n`,
and the two `! transcript=` lines, written by the wrapper before `script(1)`
starts and after it ends, were right.

**The cause.** The recorded child writes karvi's lines (the header, a warning,
the ping line, a final error, every `DEBUG` line) to the wrapper's real stderr,
passed as descriptor 3, so that they stay out of the transcript. `script(1)`
holds that terminal raw for the child's whole life, output processing off, so a
line feed moves down a row and keeps the column. OpenSSH's own stderr reaches
the terminal through karvi's pipe, and OpenSSH ends its lines `\r\n` itself.

**The rule, agreed.** Where the recorded child takes descriptor 3 and it is a
terminal, each line feed not after a carriage return is written after one
(`osutil.RawTerminalLines`); a descriptor that is not a terminal, a stderr
redirected to a file, keeps its bytes. One writer at the one place the child
takes its stderr covers every line karvi writes there.
`TestRawTerminalLinesEndsEachLineAtTheFirstColumn` holds the bytes, a carriage
return ending one write counted for the next; the transcript suite's new row
runs a recorded login under `--debug` and asserts the header and every `DEBUG`
line end `\r`, and that none is in the transcript.

**Executed.** On a lab build of the change, the same login drew its twelve
`DEBUG` lines and the header's wrapped row at the first column, and its
transcript held no `DEBUG` line. The transcript suite failed on the
released source's build at the new row and passed on the change's; the full
battery passed. The evidence is kept beside the tree
(`release-design-evidence/record-staircase-2026-10-07`).

**Not taken.** Output processing turned back on under `script(1)`: it changes
the mode of a terminal `script(1)` owns, and the device's bytes it relays. A
carriage return in each of karvi's line writers (the debug logger, `warning`,
the header and ping writers): one rule in many places. The wrapper copying a
pipe to its stderr with the translation: the copy runs behind the child, and the
footer would wait on its draining.

## 37. The first contact said alike over both transports (2026-10-07)

The outline's item: `scrapligo-v1` prints a warning when it enrolls a host's
key at a first contact, and `system` prints nothing.

**What it gains.** Under `accept-new` a first contact is the one moment karvi
trusts a key nobody checked; every transport and every path saying so alike,
where today one transport says it, on one path. It waits on nothing.

**The evidence.** A lab build of `001f12a`, this host's OpenSSH, the lab's
trust store emptied before each run:

| Path | `scrapligo-v1` | `system` |
|---|---|---|
| `command`, in the client | `warning: accepted and stored new SSH host key for 127.0.0.1 in …/known_hosts (ssh-ed25519 SHA256:4C8c…)` | nothing |
| `run --no-daemon` | the same warning | nothing |
| `run` through the daemon | nothing: not on the client, in the records, `daemon.log`, or the audit | nothing |
| `login` | (a login takes `system`) | nothing |

Both transports stored the same line, and neither record carried a notice. The
native adapter's warning ends in the job's `warn`, which writes to the job's
standard error, `io.Discard` in the daemon. OpenSSH writes `Warning:
Permanently added '127.0.0.1' (ED25519) to the list of known hosts.` at
`LogLevel INFO` and above and nothing at `ERROR`: the exec master (`DEBUG1`) and
the shell's command session (`VERBOSE`) receive it and keep it only among the
failure diagnostics, which drop it; a login runs at `ERROR`.

**Issue 1, where it is said, agreed.** The enrollment is a record notice,
`host_key_enrolled`, on the device's first record over both transports, its
message naming the trust store and the fingerprint. The client prints it on
standard error as the `warning:` line the native transport prints today, taken
from the record rather than the adapter's callback, so the same line shows in
the client and through the daemon, and `commands.jsonl` keeps it for whoever
reads the job later; `icmp_packet_loss` rides a device's first record so.
`--quiet` leaves it shown, as warnings are. Amended with issue 2 and by the
operator after issue 4: the line is `! ssh accepted new host key for 127.0.0.1
(ED25519)`, the device and the key type, alike on both transports, in the
client, through the daemon, and in a login; the notice's message is the same
text without the `! `, its details the key type. It goes to standard error, not
with the headers on standard output, so a redirected output holds the device's;
it takes the display's `warning` colour when colour is on; and `--quiet`, which
suppresses the display's `!` lines, leaves it shown: a key trusted unchecked is
not narration. *Not taken:* the job's standard error carried
out of the daemon (a warning outside the record is lost to the
job's later reader); a line under `--debug` alone (a trusted key is not routine
narration).

**Issue 2, how `system` learns of it, agreed as amended.** Four first contacts
at once to this host, the store empty, the sessions overlapping: over
`system`, ten rounds, the store got one line in nine and two identical lines in
one, two masters each writing; plain OpenSSH, four clients at once, three
rounds, one client said `Permanently added` each round, OpenSSH saying it only
when it writes. A comparison of the store before and after the session would
have had all four jobs report the one enrollment. The notice marks the job
whose session wrote the key: over `system` karvi takes OpenSSH's `Warning:
Permanently added '<host>' (<TYPE>) to the list of known hosts.` out of the
standard error it reads line by line, as it takes `Authenticated to …`, in the
exec master and the shell's command session alike; over `scrapligo-v1`
`Enroll` reports whether it wrote, and the notice follows only then, where
`Verify` warns today even when another job wrote the same key under the lock
meanwhile. Two jobs that both write both report it. The operator's amendment:
no fingerprint. The key is in the trust store, which the operator reads when
the key's detail matters, so karvi reads nothing from the store for the notice
and takes no `Server host key:` line. *Not taken:* the store compared before
and after (every overlapping job reports one enrollment); karvi enrolling the
key itself before OpenSSH connects (a second connection, and a key trusted by
a check OpenSSH did not make).

**Issue 3, how a login says it, agreed as amended.** A login runs OpenSSH at
`LogLevel ERROR`, where it writes nothing of a first contact. At `INFO` it
writes the enrollment line, a server's pre-authentication banner (hidden at
`ERROR`: a lab `sshd` on its own port with a `Banner`), and `Connection to …
closed.` at every end, `closed by remote host` before it when the device ends
the session; after authentication it writes to standard error only at the end. A
login now runs OpenSSH at `INFO`, set on its own command line (`-o
LogLevel=INFO`) as the exec master and the command session set theirs, the
generated configuration staying at `ERROR`; `-vvv` from `SSH-TROUBLE.md`'s
wrapper still wins (69 `debug3` lines either way). karvi reads its standard
error line by line from the pipe it already holds: the `Permanently added` line
becomes karvi's `host_key_enrolled` warning, `Connection to … closed.` is
dropped (the footer marks the end), and every other line (the banner, OpenSSH's
warnings and errors, `closed by remote host`) is shown when `ssh.login.stderr`
is true, the default, and not when false, a failure's text still reaching the
operator in karvi's failure line from the diagnostics. The operator's
amendments: a switch, shown by default, since the staff who write a banner
acknowledge it daily; no file to act on; and the switch is OpenSSH's standard
error, not the banner. *Not taken:* `LogLevel VERBOSE` for an exact boundary at
`Authenticated to …` (it adds `Transferred:` lines and whatever a server's
`VERBOSE` carries); `-E` to a file or a FIFO (OpenSSH's log lines apart from the
banner, but a file, and the last `-E` wins over the one `SSH-TROUBLE.md`'s
wrapper sets); staying at `ERROR` and comparing the store before and after (the
warning after the session, and issue 2's finding).

**Issue 4, the audit, agreed.** The audit, which outlives the job folder,
recorded nothing of a first contact. The enrollment goes into the `details` of
the event already written for the device, `host_key_enrolled: "ED25519"`: the
`command_completed` event of the record carrying the notice, and a login's
`login.completed` or `login.errored`. No event name and no audit schema
change: `details` is an open map. *Not taken:* an event `host_key.enrolled` of
its own (a name no consumer knows, outside the device's events).

**S1, the notice, native, the display, the audit.** `hostkey.Enroll` and
`Verify` say whether this call stored the key; `hostkey.TypeLabel` gives
OpenSSH's label of a key type and `hostkey.EnrolledMessage` the one message.
`platform.OpenRequest.HostKeyEnrolled` carries the label from the transport
to the executor, called from the handshake, so a session that stores the key
and then fails to authenticate, which returns no driver, still says so; the
executor puts the notice on the device's first record, the failure record
included, and `command_completed`'s `details` take it from the record. The
renderer writes the line to the client's standard error before the record, in
the client and on a followed job, in every format; a job's directory shown
again does not repeat it. Executed on a lab build, native, the trust store
emptied before each: `command`, `run --no-daemon`, `run` through the daemon,
`--quiet`, and `--format jsonl` each showed `! ssh accepted new host key for
127.0.0.1 (ED25519)` once on standard error, and the audit's first
`command_completed` of each job named `ED25519`, the second none.

**Found at width.** The scale run at N=32, where every identity is enrolled
and every first record carries the notice, put the client's peak at 49 to 56
MB against 41 to 44 on `001f12a`: the jsonl follow decoded each 5 MB line
naming the notice into a whole record. Decoded for its notices alone, the
output skipped, three runs each read 43 to 45 MB on both builds, the daemon's
peak varying as much within a build as between them, and one 51 MB response
read the same on both (the daemon about 26 MB, the client about 17).

**S2, `system`'s exec and command sessions.** One matcher, `enrolledLabel`,
takes OpenSSH's `Warning: Permanently added '<host>' (<TYPE>) to the list of
known hosts.` out of the standard error karvi already reads line by line: the
exec master's lines (`DEBUG1`) and the command session's (`VERBOSE`), beside
`Authenticated to …`, and passes the label to
`platform.OpenRequest.HostKeyEnrolled`; the line no longer reaches the
diagnostics. Executed against this host's OpenSSH on a lab build, the store
emptied before each: `command` to `linux` (the exec master) and to `linux_shell`
(the command session), and `run` to each through the daemon, each showed `! ssh
accepted new host key for 127.0.0.1 (ED25519)` and the audit's first
`command_completed` named `ED25519`; with the key known, nothing. Four first
contacts at once, five rounds: one job said it each round, one line stored. The
host-key suite's new row drives the fake `ssh`'s enrollment line through a
`run`: the line on standard error under `--quiet`, the notice on the first
record alone, the audit's details; it fails on `001f12a`'s build at the line.
The parity suite's streams each start from an emptied store, so every first
record now carries the notice on both transports: S35b's pin of record 0's
notices adds it, S14d and S14e (one transport enrolls, the other reads under
`secure`) pin it to the enrolling transport, and S31's big record holds it
before the follow stream's `follow_output_omitted`, the file's record the
enrollment alone.

**Found by the parity suite: `insecure`.** S14c runs under `insecure` with
another key stored, and `system` reported an enrollment native did not.
`insecure` gives OpenSSH `StrictHostKeyChecking no` and `UserKnownHostsFile
/dev/null`, and OpenSSH then says `Permanently added` of a key it writes to
`/dev/null` (executed with plain `ssh`). The line is an enrollment under
`accept-new` alone, the one policy that stores a key; under the others it is
still kept out of the diagnostics and said nowhere.

**Width.** At N=32 over `system`'s exec channels the daemon's peak averaged 75
MB over ten runs against 70 MB on `001f12a`, and as much with S1 alone, which
adds no work to a `system` session. Two builds of `001f12a` read 74 and 79 MB,
one of them ranging 66 to 86: batches move the peak by about 10 MB, so the
difference is noise. The client's peak was level, 41 to 46 MB, and a 5.26 MB
line decoded for its notices allocates 18 KB.

**Removed: the generated file's digest.** The `system` driver hashed the OpenSSH
configuration it writes for each session (`Driver.ConfigDigest`), and nothing
read it; found when issue 3 was argued from it. The operator's rule: a digest
without a reader is not kept.

**Issue 5, `insecure`'s warnings through the daemon.** The operator asked
whether the policies hold as he states them: `accept-new` accepts a new key
and refuses a different one; `secure` refuses an unknown or a different key;
`insecure` proceeds and warns when a key different from the stored one is
presented; announcing a new key is acceptable under `accept-new` and
`insecure`. Each policy, the store holding another key or none, both
transports, in the client (`command`) and through the daemon (`run`): the
first three held on every path; under `insecure` the client printed the
policy warning and the mismatch warning, and through the daemon there was
nothing, exit 0, no warning, no notice in the record, nothing in the audit.
`insecure`'s three warnings (the policy's, every connection; the mismatch;
a comparison that could not complete) went to the job's standard error,
which the daemon discards, as the native enrollment warning had. *What it
gains:* the mismatch said on every path. It waits on nothing: S1's route
from the daemon to the client.

**Issue 5a, the mismatch, agreed.** Under `insecure` a key different from the
stored one is the notice `host_key_mismatch_accepted` on the device's first
record, the failure record included, over both transports, carried as
`host_key_enrolled` is; the client prints `! ssh host key for 127.0.0.1
differs from the trust store, accepted under insecure` on standard error,
under `--quiet` too, in the warning colour. The notice's details and the
audit's `details` keep the enrolled and presented fingerprints: under
`insecure` the presented key is stored nowhere, so they are its only record
(issue 2's amendment rested on the key being in the store). The request
carries one callback for the transports' host-key notices in place of
`HostKeyEnrolled` alone. A comparison that could not complete is said too, the
notice `host_key_not_compared` and `! ssh host key for 127.0.0.1 not compared
with the trust store: <reason>`: over `system` under `insecure` the trust
store given to OpenSSH is `/dev/null`, so a stored device's key is compared by
an `ssh-keyscan` beside the connection, and when it fails (not installed, past
its five seconds, the device refusing the extra connection as a router with
few vty lines may, no usable key) the session goes on uncompared. Executed
without `ssh-keyscan` on the path, another key stored: exit 0, the command
ran, and the warning `insecure host-key comparison for 127.0.0.1 could not
complete: dependency_ssh_keyscan_unavailable …`; unsaid, it reads as no
mismatch. Native compares in its own handshake and has no such case. *Not
taken:* the job's standard error carried out of the daemon (issue 1's reason).
`insecure` need not announce a new key (the operator). *For later:* the exec
master's `Server host key:` line at `DEBUG1` would let an exec device be
compared without the second connection; the command session and the login do
not receive it.

**Issue 5b, the policy warning, agreed as amended.** It is documented for
every connection and dropped through the daemon the same way, and one line per
device is noise on a run of a thousand: it is said once per job. The premise
that the client knows the policy at planning did not hold: a daemon keeps the
configuration it started with, and its policy governs its jobs (the manifest
holds "the daemon's execution policy"). A daemon started under `accept-new`
ran a `run --ssh-host-key-policy insecure` under `accept-new`, refused
`host_key_changed`; one started under `insecure` ran a plain `run` under
`insecure`, exit 0, nothing said. So the process that holds the job's policy
says it, under `insecure`: the daemon at the job's admission, as admission
warnings, which ride its receipt to the client as `spool_width_narrowed`
does; the client at the same point for its own jobs; a login once before its
session. Two lines on standard error, under `--quiet` too, both in the
warning colour, the second's two spaces marking it a continuation (the
operator's wording, 66 and 65 columns):

```text
! ssh host-key policy insecure: unknown and changed keys accepted;
!  connecting to devices with wrong keys and MITM attacks allowed
```

Both transports' warning at every connection goes; the manifest's
`policy.ssh_host_key_policy` and every audit event's `policy` keep the record.
*Not taken:* the client saying it from its own configuration (wrong both
ways); a notice on every first record (the same line a thousand times).

**Issue 5c, a requested policy the daemon overrides, deferred.** A daemon's
execution policy (`ssh.host-key-policy`, `ssh.known-hosts-file`,
`ssh.halt-run-on-host-key-mismatch`, `security.allow-telnet`) governs its jobs
whatever the client resolves, and the client is not told; the first `run`
starts the daemon with its own options, so one `insecure` run left later runs
under `insecure` until the daemon exited. The proposal was a refusal,
`daemon_policy_differs`, from the policy carried in the daemon's status. The
operator's ruling: the operator sets the policy, a site that forbids
`insecure` locks the key, and a restart of the daemon changes it; the override
ends with the ROADMAP's "A job under its client's configuration", which runs a
job under every key its client resolves, so a refusal now would be undone then.
Until then, with 5a and 5b, the dangerous direction is seen (a daemon under
`insecure` says so at every job's admission, and a mismatch on the device's
first record), the other fails safe (a refused key); `ssh.known-hosts-file`,
the halt, and the Telnet allowance stay silent. The ROADMAP item names the
four.

**5a and 5b, built.** `hostkey.Verify` returns a `Verdict`, the key stored
or, under `insecure`, a `KeyMismatch` with both fingerprints, and warns no
more; `hostkey.CompareInsecure` replaces `WarnInsecureSystem` for `system`,
a mismatch or the reason it could not compare. One request callback,
`platform.OpenRequest.HostKeyNotice`, carries the transports' three findings
in place of `HostKeyEnrolled`, and `executor.HostKeyNotices` makes the
records' notices, a login taking the same for its terminal. The job's
admission adds `host_key_policy_insecure: …` to the admission warnings under
`insecure`, its own policy being the daemon's for a daemon's job, and one
function writes them, the two lines for that code and `warning: …` for any
other, in the client, from the receipt, and at a follow's start. The
transports' `Warn` fields and the executor's had no reader left and are
removed. Executed on a lab build, `insecure`, the store holding another key or
none, both transports, in the client and through the daemon: every path
printed the two lines once per job, and with another key the mismatch line,
the audit's first `command_completed` naming both keys; a login printed them
before its header; a `run` through the daemon with no `ssh-keyscan` on its
path printed the not-compared line with the reason. The parity suite's S14c
expects the new line, and the host-key suite's `insecure` row asserts the
three lines under `--quiet` and the audit's two fingerprints. The mismatch
line for `127.0.0.1` is 82 columns.

**The lines, reviewed by the operator.** Measured at a short and a longer
device name, the mismatch line ran to 82 and 96 columns and the not-compared
line past 150 with the reason in full. The operator's texts, each the
notice's message after `! `, the device's name in the `target` colour (as the
headers draw it) and the rest in the `warning` colour, the mismatch in the
`error` colour:

```text
! ssh accepted new host-key 127.0.0.1 (ED25519)
! ssh host-key mismatch 127.0.0.1 proceeding at risk
! ssh host-key 127.0.0.1 not compared: ssh-keyscan timed out
```

The reason on the terminal is a short cause from a fixed set, `ssh-keyscan not
installed`, `ssh-keyscan timed out`, `ssh-keyscan failed`, `no usable key`,
`trust store unreadable`; the notice's details keep the cause and the whole
reason, and the audit's `details` the reason. `ssh-keyscan` reports a
timeout and a refusal alike (exit 1, no output, nothing on standard error,
against a listener that never answered and a closed port), so a scan that
ends without a key at or past its bound is the timeout. The policy's two
lines stay as agreed, in the `warning` colour.

Built so: `hostkey`'s `Phrase` holds a line's words around the device's name
(`EnrolledPhrase`, `MismatchPhrase`, `NotComparedPhrase`), a notice's message
is its `Text`, and a client draws the name apart; `CompareInsecure` returns a
`NotCompared` with the cause and the reason. Executed on a lab build with
colour forced: a first contact through the daemon drew `! ssh accepted new
host-key ` and ` (ED25519)` bold orange (`ESC[1;38;5;208m`) around
`127.0.0.1` bold yellow (`ESC[1;33m`); an `insecure` mismatch drew the
policy's two lines orange and `! ssh host-key mismatch ` and ` proceeding at
risk` bold red (`ESC[1;31m`) around the yellow name; a `run` through the
daemon without `ssh-keyscan` printed `! ssh host-key 127.0.0.1 not compared:
ssh-keyscan not installed`, the audit's `details` holding the whole reason.

**S3, found: a device's banner in the failure text.** S3 was built as issue 3
first agreed it, the login at `-o LogLevel=INFO`, its standard error read line
by line, the key `ssh.login.stderr`. On a lab build against the lab's `sshd`
with a `Banner`, a first contact showed karvi's line and then the banner, and
`false` hid the banner. A failed login showed it twice: at `INFO` the banner
reached the diagnostics as well as the screen, and karvi's failure line began
with it:

```text
0f12827: authentication_failed: netops@127.0.0.1: Permission denied (publickey).
INFO:    authentication_failed: AUTHORIZED ACCESS ONLY (lab banner)
         netops@127.0.0.1: Permission denied (publickey).
```

A session the device ended (`closed by remote host`, exit 110 on both builds)
carried it the same way. It is older than S3: on `0f12827`, `command
--transport system` with a refused key printed `error=authentication_failed:
AUTHORIZED ACCESS ONLY (lab banner)` and then OpenSSH's line. OpenSSH writes a
server's pre-authentication banner on its standard error at `INFO` and above;
the shell's command session runs at `VERBOSE` and the exec master at `DEBUG1`,
so both have always received it among their diagnostics, which the
classification of a failure reads by substring.

**Issue 6, a device's banner in the failure text, agreed.** On this host every
line OpenSSH writes ends in `\r\n` (`Permanently added`, `Permission denied`,
`closed by remote host`, `closed`), and the lab banner's line in a bare `\n`,
the server's own line end; a `ProxyCommand`'s own lines end in `\n` too (`nc:
connect to … failed: Connection refused`). Proposed: the diagnostics keep only
OpenSSH's `\r\n` lines. The operator ran `ssh -o LogLevel=INFO DEVICE exit`
through `cat -A` on three production devices: an Aruba CX 6300 switch and a
Linux server end their banners' lines in `\n`, a Cisco IOS XE 4451-X router in
`\r\n`, with a blank `\r\n` line before the banner. No byte tells a Cisco
banner from OpenSSH's text, and IOS XE is most of the fleet; none of the three
banners holds a phrase the classification matches, so there the harm is the
failure text, 25 lines of a legal notice in every failed or device-ended
login's line. The operator asked whether hiding the banner, unless under
debug, settles it: it does not, as long as the login runs at `INFO`, since
what is not shown is still in the diagnostics. The ruling: the login stays at
`ERROR`, where OpenSSH writes no banner (issue 3, amended below), so its
failure line is as on `0f12827`. `command` and `run` over `system` keep the
older exposure, recorded in the ROADMAP ("A device's banner kept out of
`system`'s failure text"): the command session and the exec master cannot
leave `VERBOSE` and `DEBUG1`, and the fix waits on an exact separator; the
native transport drops a banner and is their default. *Not taken:* the byte
rule (a Cisco banner's `\r\n`); `INFO` with the banner hidden (it stays in the
diagnostics); `-E` to a FIFO, OpenSSH's log apart from the banner exactly (the
operator ruled it out in issue 3, and it takes `SSH-TROUBLE.md`'s trace).

**Issue 3, amended: the login at `ERROR`, the trust store read.** The login
stays at OpenSSH's `LogLevel ERROR`, as on `0f12827`: no banner, OpenSSH's
errors on the terminal as before, no `ssh.login.stderr` (the registry stays
26). Under `accept-new` karvi learns of a first contact from the trust store:
it reads the device's entry, under its host-key identity, before the session;
when there is none, once more at the session's first askpass request, and
says `! ssh accepted new host-key DEVICE (TYPE)` if the key is there, TYPE the
stored key's. OpenSSH stores the key in its host-key check during key
exchange, before user authentication: executed with plain `ssh` under
`accept-new`, an empty store, and a forced askpass that copied the store when
called, the store held the key at the prompt, so the read is definitive. A
login that asks nothing (by keys alone) or fails is read once more at the
session's end, and the line said then. The operator asked whether karvi could
hang waiting for a store that is never updated, or was updated first by
another login: nothing watches the store or waits on karvi's lock; each read
is one read of the file, and a store never updated is a read that finds no
key. An earlier draft read the store until the key appeared, the session
ended, or a bound passed; the operator's question, why not stop at the
password prompt, gave the exact point instead. The cost: a login whose first
contact overlaps another's within key exchange, the other's key stored after
this login's first read and before its key exchange, says the line although
its own OpenSSH stored nothing (issue 2's finding, narrowed to one device in
about a second). *Not taken:* `INFO` with OpenSSH's standard error sorted
(issue 6); a store watch bounded by time (the prompt is an exact point).

**S3, built.** `askpass.Start` takes a `requested` callback, called when a
request bearing the token arrives, before it is answered. `Driver.Interactive`
takes `firstContact`: nil unless `accept-new` and a store without the
device's key; else a read, done once, from the broker's request or after the
session, whichever is first, that passes the stored key's label to the
request's `HostKeyNotice` as `host_key_enrolled`. The login keeps the notices
it prints, and its `login.completed` or `login.errored` event's `details` take
them through `executor.AuditDetails`, the function a `command_completed`
event's take its record's through, beside `diagnostic`. `safeDiagnostic` no
longer passes over `Permanently added`, which every reader takes out first and
a login at `ERROR` never receives. Executed on a lab build: a first contact by
keys (no prompt) said the line after the session's `logout`, and
`login.completed` named `ED25519`; with the key known, nothing; a first
contact by password to a lab `sshd` that offers the password method and cannot
verify it said the line after the header, before OpenSSH's `Permission denied
(publickey,password).`, and `login.errored` named the key, the failure line as
on `0f12827`; a session the device ended said it at the end, its failure line
`ssh_process_failed: Connection to 127.0.0.1 closed by remote host.` as on
`0f12827`. The transcript suite's row stores the key from a fake `ssh` in the
store the generated configuration names, with and without an askpass request:
the line before the device's output with the prompt and after it without,
once each, nothing with the key known, and the audit's `details`; it fails on
`0f12827`'s build at the line.

**S4, the documents.** `SSH-HOST-KEY-POLICY.md`'s `accept-new` says the first
contact as built, on each path and in a login, where it had the native
adapter print a warning naming the fingerprint; `karvi-login(1)`'s HOST KEYS,
which restates the policies, the same, and `insecure`'s lines in place of "a
warning". DESIGN section 6 takes two entries: what a policy accepts unchecked
is said on every path, and a login learns of a first contact from the trust
store. `host_key_enrolled`'s row in `ERROR-CODES.md` adds the login.
`SSH-TROUBLE.md`'s wrapper paragraph adds that a command's first contact goes
into the trace with `credential.auth`, and a login's is still said. The
Cisco IOS XE qualification's host-key items and the runbook's D7 rows expect
the lines as built, not a warning at every connection.

**Found: D7 f looked for the old wording.** The qualification script's D7 f
grepped standard error for `SSH host key mismatch for DEVICE`, the wording
issue 5 replaced, so from `0f12827` the row failed on every build; no suite
runs the script. It now looks for `! ssh host-key mismatch DEVICE proceeding
at risk`, and D7 a for the first-contact line on the first run and none on
the repeat. `FAKE=1 ROWS=D7` against the fake IOS XE device: 56 passed, both
transports.

**Closed.** A first contact is said alike on both transports, in the client,
through the daemon, and in a login, and `insecure`'s acceptances are said on
every path; each is in the device's first record and the audit. The full
battery passed on S3's build, which S4 changes in no code but the registry's
text. Left for later: the exec master's `Server host key:` line, which would
let an exec device under `insecure` be compared without `ssh-keyscan`'s
second connection (issue 5a); a requested policy the daemon overrides (5c, in
the ROADMAP's "A job under its client's configuration"); and a device's
banner in `system`'s failure text (issue 6, in the ROADMAP). The evidence
is kept beside the tree
(`release-design-evidence/hostkey-first-contact-2026-10-07`).

## 38. The audit's schema version set where its line is written (2026-10-08)

The outline's item: the audit records' `SchemaVersion: 1` is a literal in the
writers, where the other records take their schema's constant.

**What it gains.** An audit line whose `schema_version` follows the audit
schema's constant, so the next change to the audit's shape cannot leave its
lines saying 1. It waits on nothing.

**The evidence.** The tree at `8dfcab7` copied, `records.AuditSchemaVersion`
and `buildinfo.AuditSchema` moved to 2, and built: `karvi version` said
`audit_schema: 2`, and a `command` wrote `command.started`,
`command_completed`, and `command.completed` each with `schema_version` 1.
Four writers set `SchemaVersion: 1` (the executor's `command_completed`, the
login's events, `jobexec`'s activity events, `crun.after`), and the sink,
`audit.Sink.WriteAudit`, the one implementation of `records.AuditSink` and
the one place a line is written, filled a zero with a literal 1.

**What it solves, asked.** The operator asked what problem it solves: none
seen today. Every line says 1 and the constant is 1; nothing in karvi reads
an audit line's `schema_version`, no document names it, and the audit's
version has not moved since the public tree began. It is a trap for whoever
next changes the audit's shape: the constant moved, `karvi version` says 2,
and the lines still say 1 to a consumer telling them apart by the field.

**What else is related, asked.** The version names a shape, so the shape was
read. `schema/audit.schema.json` publishes "audit record schema 1", and
nothing in the tree reads it. Five lab sessions on `456ea6f`'s code (a
`command`, one refused, a `run`, a login, one refused) against it:

| Field | Written |
|---|---|
| `outcome` | the schema's enum is `success`, `failure`, `denied`, `started`, `completed`, `incomplete`, `informational`; `command_completed` writes the record's status (`succeeded`, `authentication_error`), `command.completed` and `login.errored` `errored`, and `crun.after` `succeeded` or `failed` |
| `process` | `command_completed` `{"pid": 0}`; the activity events executable, host, pid, version; the login host, pid, version |
| `source` | `command_completed` `{}`; the others `{"client": "karvi"}` |
| `device` | `command_completed` `canonical_name`, the login `name`, the activity events none |

Proposed: item 5 widened to one shape, true to a schema a test checks against
real lines. *The operator's ruling:* fix the `pid` 0 and stamp the version,
the shape left as it is.

**Built.** `audit.Sink.WriteAudit` sets every record's `SchemaVersion` to
`records.AuditSchemaVersion` before it writes, and the four writers leave the
field out; `command_completed`'s `process.pid` is `os.Getpid()`, the process
that wrote it, as the job's other events name it, where it was 0.
`TestSinkStampsTheSchemaVersion` writes records holding 0 and another version
and reads the constant back from each line; it fails on `8dfcab7`'s sink.
`TestCommandCompletedProcess` writes a `command_completed` through a file
sink and reads the process's id and the version. Executed on a lab build: a
`command` and a `run` through the daemon wrote every line `schema_version` 1,
and each `command_completed` the pid of the job's other events, the client's
for the `command`, the daemon's for the `run`.

**Not taken.** Each writer setting the constant (four places and the fill to
keep right); a check refusing a record whose version differs (it guards a
value no writer sets now); the audit's shape made one (the operator's
ruling). The evidence is kept beside the tree
(`release-design-evidence/audit-schema-literal-2026-10-08`).

## 39. The logging keys and the package's contents (2026-10-08)

The outline's item: the ROADMAP's first Next entry, the package's contents,
with the decision on `logging.file`. Two decisions, taken as two issues, the
logging keys first: whether the package carries anything for a log follows
from them.

**What it gains.** A configuration that does what it says, where a site can
set a log file and get none; a package that installs what a site needs to run
karvi as the documents describe, where it installs the executables and the
manual pages alone and the units name documents nothing installs. It waits on
nothing.

**Issue 1, the logging keys, the evidence.** A lab build of `13a7ee2`,
`command --platform linux 127.0.0.1 true` with `logging.file` a lab path,
`logging.level = "debug"`, and `logging.file-required = true`: exit 0, and no
file. `logging.file-required = true` alone is refused,
`config_logging_file_required_missing`. In the tree `logging.level` is read
only by the registry's table of allowed values, and the other two only by that
one rule; `docs/FILES.md` section 5 said so (chapter 22). The daemon's log is
`<basedir>/logs/daemon.log`, the audit's journald and `audit.file`, and each
invocation's narration its standard error.

**Issue 1, agreed.** The three keys are removed, the operator's rule for a
value nothing reads: a file, an environment variable, or `--set` naming one is
refused with `config_key_removed` and the hint every unread key's removal
carries, as `logging.journald`'s was; the rule and its code
`config_logging_file_required_missing` go with them, `docs/FILES.md`'s section
5, and `logging.file` among DESIGN's places without a resolved line. The
registry moves from 26 to 27 (both verifiers; the K03 draft's digest
re-pinned). *Not taken:* `logging.file` given something to write (the daemon's
log, the audit, and each invocation's standard error each have their place,
and no reader has asked for one file of them).

**Issue 1, built.** Executed on a lab build: `--set logging.file=…`,
`KARVI__LOGGING__LEVEL=debug`, and a file's `[logging]` table were each refused,
`config_key_removed: removed in v0.28.0; the key was read by nothing and has no
replacement; remove it from the configuration for logging.X at SOURCE`; a
plain `command` ran; `karvi version` said `config_registry_schema: 27`.
`TestRemovedKeysRefused` covers each entry of the removed keys' table.

**Issue 2, the package's contents, the evidence.** The package installs the
three executables and the manual pages, and the documents name places nothing
installs, two of them for the same files: `docs/COLLECTION.md` copies the
units from `/usr/share/doc/karvi/packaging/systemd/user/`, and it and
`docs/PRUNE.md` run the cron scripts from `/usr/share/karvi/cron/`; the user
units' `Documentation=` lines name `~/.local/share/doc/karvi/*.md`, the system
unit's `/usr/share/doc/karvi/PRUNE.md`; a dozen other places name the files by
their path in the tree, `packaging/…`. The ROADMAP called the control file's
maintainer and homepage placeholders, and both are set. Taken in three parts:
where the files go (2a), whether a script installs them (2b), and the
documents' and units' paths (2c).

**Built to read it.** With debhelper installed by the operator, the tree at
`af9dab4` copied out, `packaging/debian` moved to `debian/` (where
`dpkg-buildpackage` reads it), and a lab `debian/changelog` written (the tree
has none, and the build needs one), `dpkg-buildpackage -us -uc -b -d` built
the package (`-d`: the control's `golang-1.26-go` is not installed; this host
builds with Go 1.27.1, `go.mod` says 1.26.0); the rules' `make test` ran. The
`.deb` held `/usr/bin/karvi`, `karvi-askpass`, `karvi-prune`, the manual pages
gzipped, and debhelper's `changelog.gz` and `copyright`: nothing else. The
same rules installing `docs/*.md` under `/usr/share/doc/karvi/docs` got 22 of
the 23 documents as `NAME.md.gz` (`dh_compress` gzips what is over 4 KB in
`/usr/share/doc`; `QUICKSTART.md` stayed), which breaks every relative link
and a unit's `file:` path; with `override_dh_compress` running `dh_compress
-X.md` all 23 stayed plain and the manual pages were still gzipped.

**Issue 2a, where the files go, agreed.** Nothing is installed active, under
`/etc` or `/usr/lib/systemd`: each file is a site's choice, the tmpfiles rule
names the group `netops`, the sysctl sets the host's open-file ceiling, the
timers are per operator. `/usr/share/doc/karvi/` holds `README.md`, `CHANGELOG.md`,
`LICENSE.md`, `docs/*.md` under `docs/`, and `examples/`, in the tree's layout
so every relative link between the documents holds; the rules keep `.md` out
of `dh_compress`. `/usr/share/karvi/` holds `packaging/`'s `systemd/`,
`cron/`, `crun/`, `sysctl/`, and `tmpfiles.d/` as they are, with
`reference.toml` and `schema/`. *Not taken:* the HTML `make html` writes (a
step at build for a reader the Markdown serves; it can follow); `docs/`
flattened into `/usr/share/doc/karvi` (the README's `docs/…` links break).
Found for the package's build: the tree has no `debian/changelog`, and its
debian directory sits at `packaging/debian`.

**Issue 2b, an install script, agreed: none.** The ROADMAP had a script under
`/usr/share/karvi` install the material for a site that opts in. What a site
turns on for the host karvi already installs: `sudo karvi setup shared` writes
`/etc/tmpfiles.d/karvi.conf` for the site's group, and `sudo karvi setup tab`
the bash completion. The rest is a choice a script would take as options: the
units and timers per operator or for the site, systemd or cron; the sysctl's
open-file ceiling; the `crun` hooks, examples to adapt. Each is one copy from
`/usr/share/karvi`, given in its guide. The packaged `tmpfiles.d/karvi.conf`
stays as the rule for the group `netops`, as OPERATIONS describes it. *Not
taken:* a shell script (code whose work is `cp`, with an option for each
choice); a `karvi setup` word per piece (it can follow a site's asking).

**Issue 2c, the documents' and units' paths, agreed.** Where a document tells
a site to use a file, it names the installed path, `/usr/share/karvi/…` for
the material and `/usr/share/doc/karvi/…` for the documents; where it
describes the source tree, `packaging/…` stays. The user units'
`Documentation=` lines name `file:/usr/share/doc/karvi/docs/X.md`, the system
`karvi-prune.service`'s `…/docs/PRUNE.md`; `docs/COLLECTION.md`'s `cp` takes
the units from `/usr/share/karvi/systemd/user/`, and it, `docs/PRUNE.md`,
`docs/OPERATIONS.md`, the README's collection paragraph, and `karvi-crun(1)`
name `/usr/share/karvi/…`; `docs/FILES.md` section 4's table gains the two
directories and its paragraph says where the material is; the debian rules
install it as 2a has it, `.md` out of `dh_compress`; the ROADMAP's first Next
entry goes, its placeholder sentence with it. The README's source layout, the
manual pages' sources in `docs/PRUNE.md` and DESIGN, and the release's
`BUILD-RESULT.md` keep the tree's paths; the cron scripts' comments already
name `/usr/share/karvi/cron/…`, and their `docs/X.md` read the same under
`/usr/share/doc/karvi/`. Found in the builds, for after it: the sysctl example
(2d), and building the package from the tree (2e).

**Issue 2d, the sysctl example, agreed: removed.**
`packaging/sysctl/90-karvi.conf` held one line, `fs.file-max = 2097152`, an "example host-wide ceiling for
large maintenance servers", unchanged since the public tree began. On this
host (kernel 7.0, systemd 259) no sysctl file sets `fs.file-max` and the
kernel's default is the maximum, 9223372036854775807: installed, the example
lowers the ceiling to about two million. karvi's bound is per process: it
raises its soft open-file limit to the hard one, warning when it cannot, and
the packaged daemon unit sets `LimitNOFILE=131072`. No document named the
file but `docs/FILES.md`'s "the sysctl example". It leaves the tree, 2a's
`/usr/share/karvi/` list, and the sentences that name it; 2a and 2b above
name it as it stood. *Not taken:* a corrected value (the ceiling is the
host's, and the kernel's default is the maximum); a document for it (it
would document lowering a limit).

**Issue 2e, the package a delivered artifact, agreed.** No release has shipped
a package: a release is its source bundle (the vendored source, the evidence,
the qualified executables of one build) and checksums, and BUILD-HOWTO's §10
installs by copying `bin/`'s three executables to
`/usr/local/lib/karvi/<name>-vX.Y.Z` with symlinks in `/usr/local/bin`.
Nothing in BUILD-HOWTO, the Makefile, the scripts, or `release/` built or
named a `.deb`; the debian rules build the executables a second time; and the
tree could not build it (no `debian/changelog`, the directory at
`packaging/debian`, `Build-Depends: golang-1.26-go` where BUILD-HOWTO's §2
installs Go from upstream). 2a and 2c describe a package install, so a site
installing by §10 would be sent to directories it does not have. The
operator's ruling: the package is delivered, built by one documented step and
published with each release beside the bundle; BUILD-HOWTO's §10 offers it,
and a §10 install finds the same material in the bundle's `packaging/` and
`docs/`. `golang-1.26-go` is referenced no more; where a Go version is named,
it is 1.27, now mainstream. The parts that follow, one at a time: where the
debian directory lives, the changelog, `Build-Depends`, and which executables
the package carries. *Not taken:* the package left unbuilt (2a and 2c would
describe what nobody receives).

**Issue 2e, part 1, where the package is built, agreed.** In the lab builds
`dpkg-buildpackage` began with `dh clean`, which ran `make clean`, and that
target removes `bin/`'s executables (the released ones in this tree, the
qualified ones in a bundle); it wrote `debian/karvi/`, `debian/files`, the
substvars, and `debian/.debhelper/` into the source, and the `.deb`,
`.buildinfo`, and `.changes` into the source's parent. The debian directory
stays at `packaging/debian`, beside the units and the manual pages, and `make
deb` builds a staged copy: the tree as it stands, a git checkout or an
extracted bundle, copied with `bin/` as part 4 decides into a fresh build
directory, `packaging/debian` moved to `debian/` there, `dpkg-buildpackage -us
-uc -b` run, the `.deb` copied to `dist/` (ignored by git), and the build
directory removed. *Not taken:* `debian/` at the root built in place (the
usual layout, but `dh clean` removes `bin/` unless the rules override it, and
the build's files land in the tree and its parent).

**Issue 2e, part 2, the package's changelog, agreed.** A release's number is
assigned in eight places in one commit (`60ee9a9`, "the number assigned
(release 1/3)"), where CHANGELOG.md's block is dated: at a release's tag its
first heading is `## 0.27.0 - 2026-10-06`, on the dev line `## Unreleased`.
`make deb` writes `debian/changelog` into its staged copy, and none is kept in
the tree: one entry, its version `VERSION` when CHANGELOG.md's first heading is
`## VERSION - DATE` and `VERSION+dev` when it is `## Unreleased` (after the
release and before the next, so a dev package never passes for the release);
dated the heading's date at 00:00 UTC, so a release's package repeats, or the
build's time for `+dev`; the maintainer the control file's; the text one line
pointing to `/usr/share/doc/karvi/CHANGELOG.md`. A heading naming another
version than `VERSION` is refused. *Not taken:* a kept `debian/changelog` (a
ninth place for each number); the dev line refused (no package to try before
a release).

**Issue 2e, part 3, `Build-Depends` and the Go named, agreed.** This host's
archive has no `golang-1.27-go`, and its `golang-go` offers 1.26; the Go that
builds karvi is upstream's 1.27.1 in `/usr/local/go`, as BUILD-HOWTO's §2
installs it, so a Go build dependency is met by no package and the lab built
with `-d`. The control file's `Build-Depends` is `debhelper-compat (= 13)`
alone: the toolchain is §2's, on `PATH`, and `go.mod` states the minimum. The
operator's ruling on the version applies to the other references: `go.mod`'s
`go 1.27.0`, BUILDING.md's "Go 1.27 or later", BUILD-QUALIFICATION's "Go
1.27+". *Not taken:* `golang-go (>= 2:1.27)` (no archive here meets it, and
every build would skip the check); `go 1.26.0` kept (a minimum the ruling
retired).

**Issue 2e, part 4, the executables the package carries, agreed.** The lab
package's `karvi`, built by the rules' `make build`, said `commit:
development` and `build_time: 1970-01-01T00:00:00Z`, the Makefile's defaults;
the released `bin/karvi` says `source-release-v0.27.0` and `2026-10-06`, its
sha256 the one `CHECKSUMS.sha256` lists. The package carries `bin/`'s
executables as they are; the rules build and test nothing (the qualified build
was tested by the release verifier). `make deb` checks `bin/` against
`CHECKSUMS.sha256`: under a release's heading the three must match, so the
package holds the published executables; under `## Unreleased` they must not,
since matching would be the release's executables labelled `+dev`, and it
names `make build` as the step before. `dh_strip` and `dh_dwz` do nothing: the
executables are built `-s -w`, and a further strip would change the bytes the
sums promise. *Not taken:* the rules' `make build` given `COMMIT` and
`BUILD_TIME` (a second, untested build of a release beside the qualified
one); `bin/` taken unchecked (whatever sits there would be packaged).

**Issue 2, built.** The debian rules install as 2a has it and build, test,
clean, and strip nothing; `dh_compress` leaves `.md` alone; the control's
`Build-Depends` is `debhelper-compat (= 13)`. `scripts/build-deb.sh`, run by
`make deb`, reads `VERSION` and CHANGELOG.md's first heading, checks `bin/`
against `CHECKSUMS.sha256` as part 4 has it, copies the tree without `.git`
and `dist/` to a fresh directory, moves `packaging/debian` to `debian/` there,
writes the changelog, runs `dpkg-buildpackage -us -uc -b`, and copies the
package to `dist/`. `packaging/sysctl/` is removed (archived first). The units'
`Documentation=` lines, COLLECTION, PRUNE, OPERATIONS, the README, and
`karvi crun --help` (so `karvi-crun(1)`) name `/usr/share/karvi/…`;
`docs/FILES.md`'s §4.7 lists the two directories; BUILD-HOWTO gains §4.3,
`make deb`, and §10 offers the package before the copy and symlinks; the
ROADMAP's first Next entry is gone; `go.mod` says `go 1.27.0` (`vendor/` and
`go.sum` unchanged), BUILDING and BUILD-QUALIFICATION Go 1.27.

**Found in the build: links to documents 2a left out.** The first package
held `README.md`, `CHANGELOG.md`, `LICENSE.md`, `docs/`, and `examples/`, and
its documents linked to `BUILD-HOWTO.md`, `BUILDING.md`, `ROADMAP.md`, and
`release/BUILD-RESULT.md`, which it did not hold. To keep 2a's own rule, that
every relative link holds, the package installs every top-level document and
`release/`'s records; 277 relative links in the installed documents resolve.

**Executed.** In the tree, where `bin/` holds the released executables and
CHANGELOG.md is headed `## Unreleased`, `make deb` refused, naming `make
build`, and made nothing. A copy with its own build of the tree gave
`karvi_0.27.0+dev_amd64.deb`: the three executables byte-identical to `bin/`,
the 23 guides plain, each unit's `Documentation=` file in the package, the
cron scripts executable, the changelog `karvi (0.27.0+dev)`. A copy headed
`## 0.27.0 - 2026-10-06` with the released `bin/` gave `karvi_0.27.0_amd64.deb`
twice, byte-identical, its executables the sums `CHECKSUMS.sha256` lists; with
one dev executable in `bin/` it refused, and under a heading naming 0.26.0 it
refused. The evidence is kept beside the tree
(`release-design-evidence/package-and-logging-2026-10-08`).

## 40. The scratch bounded for the askpass socket (2026-10-08)

The outline's item: nothing checks that the askpass broker's socket,
`<tempdir>/askpass-<pid>-<16 hex>.sock`, fits a Unix socket's path.

**What it gains.** A `tempdir` too long for the socket refused once, before
any device, naming the length, where the job is admitted and every device over
`system` fails with `bind: invalid argument`, which names none. It waits on
nothing.

**The evidence.** A lab build of `cf24c10`, this host's OpenSSH, `command
--transport system --platform linux 127.0.0.1 'echo ok'` with `tempdir` an
existing 0700 directory of a given length:

| `tempdir` | Result |
|---|---|
| 60 and 70 bytes | ran, exit 0 |
| 71, 72, 73, 75, 80 bytes | exit 1, `status=connection_error error=askpass_start_failed: listen unix …/askpass-713590-b8ff19963b319986.sock: bind: invalid argument` |
| 71, `run` through the daemon | exit 101, the same failure on each device |
| 71, `login` | exit 1, the same text after the header |
| `auto`, no `/dev/shm/karvi`, a 67-byte `basedir` | the chain took `<basedir>/tmp` (71 bytes); every `system` device failed, exit 1; native ran |

The socket's name is 30 bytes and the pid's digits, and a path socket holds at
most 107 bytes. The runs' pids had six digits, so 70 + 1 + 36 = 107 passed;
this host's `pid_max` is 4194304, and at a seven-digit pid the 70-byte
directory fails too. Every `system` session starts a broker, whatever its
credentials, and so does every login; native binds nothing in the scratch.
`auto`'s chain takes a candidate whatever its length.

**Issue 1, the bound and where it is checked, agreed.** The bound is a
constant beside `MaxControlPathRoot`, 107 − 1 − 37 = 69 bytes, 37 the longest
name: `askpass-`, a seven-digit pid (Linux's `PID_MAX_LIMIT`, 4194304), `-`, 16
hex, `.sock`. An explicit `tempdir` longer is refused where the scratch is
resolved, `tempdir_too_long` (config, exit 2), naming the path, its length,
and the bound, as `control_path_root_too_long` reads: at every job's
admission, in the client or the daemon under the configuration that governs
the job, and at a login's start, each before any device. A native-only job is
refused too, as an unwritable `tempdir` is today: admission resolves the
scratch for every job. `tempdir`'s registry text and `ERROR-CODES.md` state
the bound. *Not taken:* a check at planning in the client, as the control-path
root has (the client's configuration is not the daemon's, chapter 37's 5c);
refusing only where a target runs over `system` (admission resolves the
scratch for every job); a shorter name (the pid is the sweep's, the 16 hex
guard a collision, and any name leaves a bound); the bound judged by the
running pid's length (the 70-byte failure at a seven-digit pid); an abstract
socket (no path, but no 0600 file, the token its only guard).

**Issue 2, `auto`'s chain, agreed.** Today `config show --explain` resolves
`tempdir` to the 71-byte `<basedir>/tmp` without a word. The scratch's chain
carries issue 1's bound: a candidate longer than 69 bytes is passed by and the
chain moves on, the job not refused. Only `<basedir>/tmp` can be, under a
`basedir` over 65 bytes: `/dev/shm/karvi/<username>` is at most 47 bytes with a
32-byte name, `/tmp/karvi-<uid>` and `/var/tmp/karvi-<uid>` about 20. `config
show --explain` lists it on its `passed:` line with the reason, present or
not: a chain lists only a present candidate passed by, absence being a host's
ordinary state, and a length is not the host's state but why the chain moved.
At the job it is silent, as a candidate passed by is, the scratch landing in
`/tmp/karvi-<uid>`, as private. The spool's chain binds no socket and takes no
bound. No candidate fitting is the chain's refusal,
`scratch_directory_unavailable`, unreachable by length alone. *Not taken:*
refusing `auto` under a long `basedir` (`auto` finds a place that works, and a
later candidate does); a warning at every job (the place is as private, and the
operator chose none).

**Found: the daemon's socket.** `daemon.socket` has no length check either:
under a 100-byte `basedir` a `run` waited out the daemon's start and exited
112, `daemon_start_failed: … context deadline exceeded`, the cause,
`daemon_serve_failed: listen unix …/daemon.sock: bind: invalid argument`, in
`daemon.log` alone. The operator's ruling: to the ROADMAP ("The daemon's
socket path bounded").

**Built.** `osutil.MaxScratchDir` is 69, beside `AskpassSocketName`; the
scratch's chain carries it, `place` naming a longer candidate on its `passed:`
list, present or not, and `make` skipping it; an explicit `tempdir` longer is
`tempdir_too_long` (config, exit 2) from both, before anything is made. Every
caller already resolves through them: a job's admission, a login's start, a
recorded login's timing log, and the daemon's sweep at its start, which logs
the code. `TestScratchBoundedForTheAskpassSocket` binds the longest name under
69 bytes and fails to bind one byte more, and drives the chain and the
explicit path at the bound and one over, under a short directory of its own so
that the maker never reaches the host's `/tmp/karvi-<uid>`.

**Executed.** On a lab build, the same commands: a 69-byte `tempdir` ran; a
70-byte one was refused, exit 2, before any device and leaving no job
directory, alike over native, through the daemon (`tempdir_too_long: daemon
validation: …`), and in a login:

```text
tempdir_too_long: the scratch directory /tmp/nd.OoUn/item7/vvv…v is 70 bytes;
an askpass socket's path must fit 107 bytes with its name of up to 37, so the
directory may be at most 69 bytes; set tempdir to a shorter directory
```

Under the 67-byte `basedir` with `auto`, the `system` command ran in
`/tmp/karvi-1000`, and `config show --explain` read:

```text
resolved:   /tmp/karvi-1000
passed:     /tmp/nd.OoUn/item7/byyy…y/tmp: 71 bytes, longer than the askpass socket allows (69)
```

**Closed.** The full battery passed on the lab build. The daemon's socket waits
in the ROADMAP. The evidence is kept beside the tree
(`release-design-evidence/askpass-socket-length-2026-10-08`).

## 41. The suites' work directories made 0700 (2026-10-08)

The outline's item: under the operator's umask 0002 suites fail, karvi
refusing the trust store in their work directory.

**What it gains.** The battery under the operator's own umask (0002 here, the
default for a user-private group), without the `umask 022` every battery
command has carried, and a suite run by its shebang as it is; the work
directories, which hold the fake's secret digest, the trust store, and the
state tree, not writable by the group. It waits on nothing.

**The evidence.** Each of the 17 suites alone against a lab build of
`790ac63`:

| Run | Result |
|---|---|
| umask 022, `FORCE_COLOR=3` | all 17 passed |
| umask 0002, `FORCE_COLOR` unset | 10 failed: `smoke`, `halt`, `hostkey`, `transcript`, `display`, `v060`, `v061`, `v070`, `v080`, `v090` (exit 109 or 1) |
| umask 0002, the twelve pid-named work directories made by `mktemp -d` (a copy of the tree) | all 12 passed |

`FORCE_COLOR` reaches no suite since `json-test.sh` was made immune
(`0554f7d`). Twelve suites name their work directory
`${TMPDIR:-/tmp}/karvi-NAME-$$` and never make it themselves: `install -d -m
700 "$BASE" …` makes it as a parent, at the umask's mode, 0775 under 0002, and
`host_trust_store "$TMP"` puts the trust store in it, which karvi refuses:
`host_key_directory_permission: known_hosts=…/known_hosts: directory mode is
0775; group or others may write it; expected 0700 or 0750`. The native and
spool suites passed, their stores in `$TMP/store`, made 0700; the other five
make theirs by `mktemp -d`, 0700. Chapter 33 counted fifteen; the tree then
held these twelve, and `output-scale-run.sh`, pid-named too, makes its own
0700. karvi said the refusal, under `--quiet` too, on its standard error and
in the result line; the suites redirect it into their work directory under
`set -e`, die with karvi's status, and their cleanup removes the files, so
most ended with no line.

**Asked: the trust store in shared mode.** The operator asked whether karvi
takes the store under `/opt/karvi/users/<user>` at 0770 or 0750. The rule is
that the store's directory is not writable by its group or others: 0700 and
0750 pass, 0770 and 0775 are refused. The operator's first activity makes the
private root 0750, so the store under `auto` passes as built. Executed with
`basedir` an existing directory: at 0750 the store was enrolled, 0600; at 0770
exit 109, `host_key_directory_permission`. The message's "expected 0700 or
0750" names two of the modes the rule accepts (0755 passes too).

**Issue 1, how a suite makes its work directory, agreed.** Every suite makes
it by `TMP=$(mktemp -d "${TMPDIR:-/tmp}/karvi-NAME-XXXXXX")`: 0700 whatever the
umask, unique without the pid, and named, so a leftover traces to its suite.
The twelve pid-named suites change, and the five bare `mktemp -d` take the same
template, one form for all seventeen; nothing reads the pid in those names,
and the `SECRET` of the smoke and halt suites keeps its `$$`. The battery runs
under the host's umask, `FORCE_COLOR` as it is. *Not taken:* `umask 077` or
`022` set in the suites or by `run_suites` (karvi would run at a umask not the
operator's, and a suite by its shebang would still depend on its caller); a
function in `scripts/lib/host.sh` that makes the directory and places the
store (it would run in `$(…)`, a subshell that cannot export the store's
variable, and the work is one `mktemp`).

**Found: a suite's failure says nothing.** The operator's ruling: to the
ROADMAP ("A suite's failure that names its call").

**Built and executed.** The seventeen suites make their work directory by the
template, each named for its suite. ShellCheck gives the same findings before
and after. The battery, `run_suites` against a lab build of `790ac63`, passed
under the shell's own umask 0002 with `FORCE_COLOR=3`, no prefix; a first run
was set aside, since the tree was changed while it ran (a suite starting then
reads the old script), and repeated with the tree unchanged throughout.

**The refusal's wording, on the operator's word.** The message no longer names
two modes the rule accepts among others: `host_key_directory_permission:
known_hosts=…/known_hosts: directory mode is 0770; group or others must not
write it`, executed on a lab build (exit 109), and the code's description
says the same. The policy test checks the wording at each refused mode.

**Closed.** The battery runs under the operator's umask and colour settings as
they are. The evidence is kept beside the tree
(`release-design-evidence/suite-work-dirs-2026-10-08`).

## 42. The example configurations in the package (2026-10-08)

The point raised after chapter 39: `configs/` holds files the package does not
install, and documents name them.

**What it gains.** A packaged install that holds what its own documents name:
`reference.toml` and `config generate`'s output send the reader to
`configs/example.toml`, as COLLECTION and CREDENTIAL-CSV do, and five guides
name `configs/reference.toml`, none of them under `/usr/share/doc/karvi`. It
waits on nothing.

**The evidence.** `configs/` holds five files:

| File | What it is | Packaged |
|---|---|---|
| `reference.toml` | generated, every key with its default | `/usr/share/karvi/reference.toml` |
| `example.toml` | a commented example of the dynamic sections: session-init and its map, `[ssh-algorithms-profile]` and its map, platform aliases and resolution, `crun`, three credential backends; its inventory `examples/inventory.csv`, relative to the working directory | no |
| `development.toml` | a local evaluation overlay, validated by BUILD-HOWTO §6 and `verify-shipped.sh` | no |
| `ssh-legacy.conf`, `ssh-ancient.conf` | inert OpenSSH `Host` snippets adding `ssh-rsa`, SHA-1 key exchange, and CBC ciphers | no |

`examples/config.toml`, a separate file, is the curated site configuration of
the example set, packaged under `/usr/share/doc/karvi/examples/`.

**Issue 1, where `configs/` goes, agreed.** The operator asked whether
`/usr/share/karvi/configs` or another path. `configs/` is installed as
`/usr/share/doc/karvi/configs/`, by chapter 39's 2a, the documents and examples
under `/usr/share/doc/karvi` in the tree's layout, so that every `configs/…` a
document names resolves under `/usr/share/doc/karvi/` as `docs/X.md` does:
`example.toml` and `development.toml` as files, and `reference.toml` a link to
`/usr/share/karvi/reference.toml`, one copy under both names. `example.toml`'s
`examples/inventory.csv` resolves from `/usr/share/doc/karvi`, the source root
its header asks for, and the pointers in `reference.toml`, `config generate`'s
output, and the guides read as they are. *Not taken:*
`/usr/share/karvi/configs/` (`/usr/share/karvi` holds material a site copies
into place, the example's relative inventory would not resolve, and the
documents' `configs/` names would not resolve beside them); `example.toml`
merged into `examples/config.toml` (one example, but a documentation change of
its own, which can follow).

**Issue 2, the two OpenSSH snippets, agreed: removed.**
`configs/ssh-legacy.conf` and `ssh-ancient.conf` are relics of
`ssh.legacy-hosts`, removed in v0.12.0; nothing in the tree names them, and they
reach none of karvi's sessions. Executed with `ssh -G` on a configuration shaped
like karvi's, its four algorithm lists first and the snippet included after, as
`ssh.include-user-config` places the operator's file: the ciphers and key
exchange were karvi's exactly, the snippet's `aes128-cbc` and
`diffie-hellman-group-exchange-sha1` appearing only with the snippet read alone.
A legacy device is reached by `[ssh-algorithms-profile.NAME]` and
`[[ssh-algorithms-map]]`, which `example.toml` shows, the configuration the
record of the exception. They are archived and removed, the operator's rule for
what nothing reads. *Not taken:* packaged with a note that karvi ignores them
(two files whose purpose would be to say not to use them).

**Built.** The debian rules install `configs/example.toml` and
`development.toml` under `/usr/share/doc/karvi/configs/`, and `karvi.links`
makes `reference.toml` there a link to `/usr/share/karvi/reference.toml`; the
two snippets are archived (`archive-2026-10-08/untracked/configs/`) and
removed. FILES' table of the package and the CHANGELOG say so.

**Found in the build: `example.toml` gzipped.** The first lab package held
`configs/example.toml.gz`: `dh_compress` gzips a file over 4 KB under
`/usr/share/doc` (10,146 bytes), and leaves `examples/` alone, which is why
`examples/config.toml` (4,836 bytes) had stayed plain. The rules' `dh_compress
-X.md` takes `-X.toml` as well.

**Executed.** `make deb` in a copy of the tree with its own `make build`: the
package holds `/usr/share/doc/karvi/configs/development.toml` and
`example.toml`, plain, and `reference.toml -> ../../../karvi/reference.toml`;
its other contents are as before. Extracted, from its `usr/share/doc/karvi`,
the packaged `karvi config validate` passed `configs/example.toml`,
`development.toml`, and `reference.toml` through the link, and `config show
--explain` resolved `example.toml`'s inventory to
`…/usr/share/doc/karvi/examples/inventory.csv`. The evidence is kept beside the
tree (`release-design-evidence/example-configs-2026-10-08`).

## 43. The release with the Debian package (2026-10-08)

The point raised after chapter 39: the release steps build no package, while
BUILD-HOWTO's §10 offers it as the install.

**What it gains.** A site installs karvi by `dpkg -i` from a published,
checksummed artifact: the executables, the manual pages, the documents, and
the material chapters 39 and 42 laid out. It waits on nothing.

**The evidence.** Rehearsed in clones of `dev`, never the tree:

| Rehearsal | Result |
|---|---|
| (A) a clone made a 0.28.0: `VERSION`, the dated heading, `make build checksums` under the release identity; the bundle, extracted, and `make deb` there twice | `karvi_0.28.0_amd64.deb`, the same bytes twice, its three executables the bundle's `CHECKSUMS.sha256`; the extraction gained no `dist/` |
| (B) a clone of `dev`: `make build checksums`, as `baseline.sh` runs them, then `make deb` | refused, `bin/ holds the executables CHECKSUMS.sha256 lists for 0.27.0`, of the dev build itself; a rebuild with another `BUILD_TIME` passed, `0.27.0+dev` |

`package-source-bundle.sh` excludes only `.git`, and `artifacts.sh`'s
clean-tree gate reads `git status`, which ignores `dist/`: a package built in
the tree would ship in the next bundle. Taken in four issues: where the release
builds the package, how it is published, `make deb`'s rule on the dev line
that (B) shows refusing a dev build, and whether the baseline and the release
verifier build one.

**Issue 1, where the release builds the package, agreed.** `artifacts.sh`
gains a step after [2], where the bundle is extracted and its own verifier
passes: `make deb` in that extraction twice, into the work directory
(`DIST=$W/deb1`, `$W/deb2`), the two the same bytes, `make deb` itself checking
that the bundle's `bin/` is the qualified build `CHECKSUMS.sha256` lists under
the release's heading; the package copied beside the bundle in the tools'
parent as `karvi_X.Y.Z_amd64.deb`, Debian's naming. Built from the bundle, the
published bundle is shown to yield the published package, as BUILD-HOWTO §4.3
says it does; nothing is written in the tree, so no `dist/` reaches a later
bundle; the tag, the clean-tree gate, and the bundle's reproducibility stay as
they are. *Not taken:* `make deb` in the tagged tree (its `dist/`, ignored by
git, would ship in the next bundle); built in `evidence-rest.sh` before the tag
(the package would precede its commit's tag); a signed package (unsigned,
`-us -uc`, and checksummed as the bundle is; a signed apt repository is a later
question).

**Issue 2, how it is published and installed, agreed.** Executed in a
throwaway `ubuntu:24.04` container, the rehearsal's packages mounted read-only:
`dpkg -i` failed on the bare image, `karvi depends on openssh-client; however:
Package openssh-client is not installed.`; `apt-get install
./karvi_0.28.0_amd64.deb` resolved it and installed, exit 0; the image's dpkg
excludes `/usr/share/doc/*` and `/usr/share/man/*`, so `/usr/share/doc/karvi`
held `changelog.gz` and `copyright` alone and no manual page was installed,
while the 24 files under `/usr/share/karvi` were; `apt` installing the older
`+dev` package refused without `--allow-downgrades` (exit 100) and took it
with, and `dpkg -i` went forward again with the dependency present. The
release's assets gain `karvi_X.Y.Z_amd64.deb` and its `.sha256`, made as the
bundle's is, and the aggregate `karvi-vX.Y.Z-artifacts.sha256` lists both
artifacts, five assets where there were three; DOWNLOADS lists the package and
what it installs; BUILD-HOWTO §10 downloads it, checks it with `sha256sum -c`,
installs it by `sudo apt install ./karvi_X.Y.Z_amd64.deb` where it showed
`dpkg -i`, rolls back by `sudo apt install --allow-downgrades
./karvi_<older>_amd64.deb`, and says in one sentence that a minimized image
installs no documents or manual pages, only the executables and
`/usr/share/karvi`, the documents being in the bundle and the repository. `gh
release create` and the check of the assets downloaded back stay manual steps
of the sequence, the check taking the package's sum beside the bundle's. *Not
taken:* the documents moved out of `/usr/share/doc` to survive minimization
(the image's exclusion is its administrator's choice, `unminimize` restores
them, and Debian puts documents there); `dpkg -i` kept (it fails without
`openssh-client`); the aggregate alone for the package (the bundle has its own
`.sha256`, one form for both).

**Issue 3, `make deb`'s rule on the dev line, agreed.** Chapter 39's part 4
took `bin/` matching `CHECKSUMS.sha256` for the release's build, which holds
only while the file is the release's: `make build` on `dev` is deterministic
(`COMMIT=development`, `BUILD_TIME` 1970), so after `make checksums`, which
`baseline.sh` and the verifier's last step run, a dev build matches, and (B)
was refused as the release's. The executables say what they are, `version
--format json`'s `commit`: `source-release-v0.27.0` for the released `bin/`,
`source-release-v0.28.0` for the rehearsal's release build, `development` for
`make build`, the git hash for the release verifier's, `790ac63-lab` for a lab
build. Under `## Unreleased` `build-deb.sh` reads that `commit` through
`scripts/lib/json.sh`'s `json_get` and refuses only `source-release-v<VERSION>`,
a released build that would be labelled `+dev`; any other is `VERSION+dev`,
whatever `CHECKSUMS.sha256` holds. Under the release's heading the rule stays:
`bin/` the executables `CHECKSUMS.sha256` lists. The refusal names the identity
it read, and BUILD-HOWTO §4.3's dev-line sentence says the same. *Not taken:*
the `CHECKSUMS.sha256` committed at `HEAD` through git (a dev tree need not be
a checkout, and the identity is what a package's reader sees); the dev-line
check dropped (the released `bin/` in this tree, under `## Unreleased`, would
be a `0.27.0+dev` package of 0.27.0's bytes); the text form's `commit:` line
(the JSON is the contract, `json_get` the scripts' one reader).

**Issue 4, the release verifier builds and checks the package, agreed.**
`verify-release.sh` runs `make deb` into a temporary `DIST` after the suites,
before its closing `make checksums`, and removes it, leaving nothing in the
tree: at the baseline the build's identity is the git hash, so issue 3 makes it
`VERSION+dev`; in the release's evidence, under the release's heading, the
verifier's rebuild is the `CHECKSUMS.sha256` written before it, so the package
is the release's. One checker, `scripts/check-deb.sh PACKAGE TREE`, run by the
verifier and by `artifacts.sh`'s step on the release's package: the three
executables are `bin/`'s bytes; every document and example configuration the
rules install from the tree is in the package under its own name, uncompressed
(it would have caught `example.toml.gz`); each unit's `Documentation=file:`
target is in the package; `configs/reference.toml` reaches
`/usr/share/karvi/reference.toml`. BUILD-HOWTO §1 lists `dpkg-dev` and
`debhelper` for a release builder, and the verifier fails without them rather
than skip what it checks. *Not taken:* `baseline.sh` building it too (it runs
the verifier); `verify-bundle.sh` building it (issue 1 builds it from the
bundle at the tag); every relative link in the installed documents checked
(the documents' own link check holds in the tree, and the checker's list says
each is installed under its name).

**Issue 5, lintian with the two deliberate findings overridden, agreed.**
Lintian 2.129.0 on the rehearsal's package: `E: statically-linked-binary` for
`usr/bin/karvi`, `karvi-askpass`, and `karvi-prune`, and `W:
script-not-executable` for the two `usr/share/karvi/crun/*.example` hooks.
`scripts/check-deb.sh` runs `lintian --fail-on error,warning`, so an error or
warning not overridden fails the verifier and the release's step. The package
carries `packaging/debian/karvi.lintian-overrides`, installed by debhelper as
`/usr/share/lintian/overrides/karvi`, each with its reason: the static
executables are built with `CGO_ENABLED=0` by design, so one qualified build
runs on any amd64 host whatever its C library; the hook examples are inert
until a site copies one without `.example` at mode 0755 (COLLECTION §5).
Informational tags do not fail: the one shown, `extra-license-file`, is
`LICENSE.md` among the documents, which link to it. BUILD-HOWTO §1 lists
`lintian` for a release builder. Executed: the rehearsal's bundle with the
overrides gave a package holding them, and `lintian --fail-on error,warning`
exited 0 with nothing printed. *Not taken:* the hook examples installed 0755
(an executable under `/usr/share` invites running it in place, and the
`.example` suffix with 0644 says copy it first); no lintian (Debian's own
checker, seconds); informational tags failing too (`extra-license-file` is
deliberate, and informational tags move between lintian releases more than
errors do).

**S1, the tree, built.** `build-deb.sh` takes issue 3's rule: under `##
Unreleased` it reads `bin/karvi-linux-amd64`'s `commit` by `json_get` and
refuses `source-release-vVERSION`, naming it (`bin/ holds the released 0.27.0
executables (commit source-release-v0.27.0); build the dev line first: make
build`, the tree's own `bin/`). `scripts/check-deb.sh PACKAGE TREE` makes issue
4's checks and issue 5's `lintian --fail-on error,warning`;
`packaging/debian/karvi.lintian-overrides` holds the five overrides with their
reasons; `verify-release.sh` builds the tree's package into a temporary `DIST`
after the suites and before `make checksums`, checks it, and removes it.
BUILD-HOWTO §1 installs `dpkg-dev`, `debhelper`, and `lintian`, §4.3 states the
identity rule, `DIST`, and the checker, and §10 installs the published package
by `apt` with its checksum, the rollback, and the minimized image; FILES lists
the overrides file. Executed in copies of the tree with their own builds: a
dev package passed `check-deb.sh`; with `dh_compress -X.md` alone it failed,
`usr/share/doc/karvi/configs/example.toml is missing or differs from
configs/example.toml`; without the overrides it failed on lintian's three
errors and two warnings; a copy given the release's identity under `##
Unreleased` was refused by name; the same copy headed `## 0.28.0 - 2026-10-08`
with its checksums, bundled and extracted, gave `karvi_0.28.0_amd64.deb`, which
passed against the extraction, and the extraction gained no `dist/`. S2, the
release tools' artifact step (issues 1 and 2), lies outside the tree, in
`release-tools/`.

**S1, verified.** What `baseline.sh` runs, `make build checksums tools-build
generated-clean` and `verify-release.sh`, on a copy of the working tree with
its `.git`, under the shell's umask 0002: the first run failed in the spool
suite's S9, `output_preflight_space`, before the package step, since `/tmp`, a
4.9 GB tmpfs, held a 1.4 GB lab where S9 needs about 3.2 GB free; with the lab
trimmed, the second passed (13:54:51 to 14:01:11 UTC), its new step building
`karvi_0.27.0+dev_amd64.deb` and `check-deb.sh` passing on it, the copy
gaining no `dist/` and no temporary directory left.

**S2, the release tools' artifact step, issue 1: the step stops on a failure,
agreed.** Rehearsed in a clone of `dev` outside the tree and `/tmp`, made a
0.28.0 with its number in six of its seven files and the changelog's heading,
`verify-shipped.sh` left at 0.27.0 as a place missed, the release-identity
build, a commit, and a local tag `karvi-v0.28.0`, the tools copied beside it so
that `OUT` and `ROOT` resolve into the rehearsal: the tools' `artifacts.sh`,
under `set -u` alone, printed `archive verify-bundle exit 1`, wrote the
aggregate, said `done`, and exited 0; `[1]`'s `cmp … && echo` would have gone on
as well had the two bundles differed. `artifacts.sh` now runs under
`set -euo pipefail` and stops at the first failed check with exit 1, naming its
step on standard error: `[1]` the bundle packaged twice differing, `[2]`
`verify-bundle.sh` failing in the extraction (the log's last lines shown), and
the package step, either `make deb` failing, the two packages differing, or
`check-deb.sh` failing. The package and the aggregate are written only after
every check before them passed, and an earlier run's package and aggregate are
removed at the start, so the aggregate with `done` and exit 0 is the sign the
artifacts may be published; the bundle `[1]` wrote stays for the rerun to
replace. *Not taken:* the bundle removed on a failure (the aggregate's absence
already says so); the new step alone made strict (the run shows the same gap in
`[1]` and `[2]`). On that failure `bundle-verify.log` was empty:
`verify-shipped.sh`'s `[ "$(cat VERSION)" = "0.27.0" ]` fails under `set -e`
without a word, the gap of the [ROADMAP](../ROADMAP.md#later)'s "A suite's
failure that names its call", where it is noted.

**S2, built and rehearsed.** `release-tools/artifacts.sh` (outside the tree,
archived first in `archive-2026-10-08/untracked/release-tools-before-s2/`) gains
`[3]`: in the verified extraction, `DIST=$W/deb1 make deb` and
`DIST=$W/deb2 make deb`, the two compared, `./scripts/check-deb.sh` on the first
against the extraction, the package copied beside the bundle as
`karvi_X.Y.Z_amd64.deb` with its `.sha256` written as the bundle's; `[4]`, the
aggregate, lists both. The rehearsal's tag made whole, its eighth place given
0.28.0, the run passed in 5 minutes 23 seconds (14:59:58 to 15:05:21 UTC): the
bundle reproducible, `verify-bundle.sh` exit 0 in its extraction,
`karvi_0.28.0_amd64.deb` the same bytes twice (5,712,762), `check-deb.sh`
passed, `sha256sum -c` of the aggregate and of the package's `.sha256` OK, the
package's three executables the bundle's `CHECKSUMS.sha256`, and the extraction
gained no `dist/`. With a stand-in `lintian` first on `PATH` printing one error,
the run stopped at `[3]`,
`artifacts: [3] check-deb.sh failed on karvi_0.28.0_amd64.deb`, exit 1,
lintian's line shown, and no package, `.sha256`, or aggregate was left beside
the bundle. The [release gates](BUILD-QUALIFICATION.md#release-gates) state
the step's rule beside the clean-tree gate.

## 44. The release 0.28.0 (2026-10-08)

The fifth public release, on the operator's word and number, carrying chapters
37 to 43 and the first with the Debian package; before the number, the tests'
scratch made short whatever `TMPDIR` is, as a section of its own. The sequence
is [chapter 29](#29-the-release-0270-2026-10-06)'s, with the artifact step of
chapter 43's S2.

**What it gains.** A site installs karvi by `apt install` from a published,
checksummed package built from the published bundle, with the documents and the
material chapters 39 and 42 laid out; and every change since 0.27.0, `command`
over the native transport by default, the session processes ending with karvi,
the scratch swept and bounded, a first contact and `insecure` said on every
path, from a published artifact.

**Before the number.** The first 1/3 (`f906f8b`, kept as
`archive/rel-0.28.0-1of3-first` in the archive's mirror) was followed by the
core evidence, whose socket-length run exited 1 at both `TMPDIR` lengths, where
0.27.0's had passed. The whole tree at both lengths named five tests, all of
item 7's bound meeting `t.TempDir()`, which lies under `TMPDIR` and appends the
test's name: `TestServerSweepsScratchAtStart`'s explicit `tempdir` was 68 to 70
bytes under the 25-byte `TMPDIR`, so it failed by chance, and the sweep rightly
left a `tempdir` too long alone; `TestScratchRootNeverCreated`'s and
`TestScratchPlaceNamesWhatTheMakerTakes`'s `<basedir>/tmp` were 74 to 87 bytes,
the latter 64 to 66 under plain `/tmp`, three bytes from the bound; at 145 bytes
`TestPlaceResolver` and `TestResolveSpoolDir` as well. Under the long `TMPDIR`
`auto` passed `<basedir>/tmp` by and fell through to the host's
`/tmp/karvi-<uid>`, and the maker's call in `TestScratchRootNeverCreated` made
`/tmp/karvi-1000` on the host, empty, 0700; it was removed. The product was
right; the tests were not. Builds on this host with the default `TMPDIR` had not
fallen through: the baseline and the core run left no `/tmp/karvi-1000`.

**The rule, agreed.** No test's scratch, nor a `basedir` whose `tmp` is the
scratch's `auto` candidate, derives from `TMPDIR`: each takes its directory from
one helper, `testdir.Short(t)` in the new leaf package `internal/testdir`, a
directory under `/tmp` removed at the test's end, which `osutil`'s own tests can
import where `osutiltest`, importing `osutil`, cannot; so `auto` takes
`<basedir>/tmp` at any `TMPDIR` length, and `/tmp/karvi-<uid>` is reached only
when no other candidate fits, never by a build on this host. The five tests take
it, and `systemssh`'s command-session test, which wrote the same
`os.MkdirTemp("/tmp", …)` inline, takes it too. Both verifiers' list of the
host's places (`scripts/lib/host.sh`) gains whether `/tmp/karvi-<uid>` and
`/var/tmp/karvi-<uid>` exist, by existence alone, since the operator's own
daemon keeps its spool in the first: a run that makes either fails the verifier.
*Not taken:* `auto`'s `/tmp` and `/var/tmp` candidates made a variable the tests
redirect, as `SpoolRoots` is (with short directories no test reaches them, and
the product stays as it is); the 145-byte run dropped (a release gate).
Executed: the whole tree at `TMPDIR` lengths 25 and 145 and at the default
passed, 61 packages, neither directory made; `host_shared_unchanged` failed
naming `/tmp/karvi-1000` when it appeared between the two lists. The first 1/3
was reset, `dev` taking the fix on `bb5b68f`, and the baseline ran again before
the number.

**The sequence, as run**, from the first baseline's start at 15:36:37 to the
published check at 18:42, the fix before the number and the stops for the
operator's word included:

| Step | Wall (UTC) | Result |
|---|---|---|
| the baseline on a clean clone of `dev` at `bb5b68f` | 15:36:37 to 15:43:23 | gofmt, make, the release verifier with its package step, exit 0 each |
| the first 1/3, the core evidence | 15:45:21, 15:45:28 to 15:47:19 | `f906f8b`; 902 named tests, vet 0; the socket-length run exit 1 at both lengths |
| before the number | to 17:48:19 | the first 1/3 archived and reset; `71b00a2`, the tests' short scratch and the host check |
| the baseline again, at `71b00a2` | 17:48:27 to 17:54:49 | exit 0 each; neither host scratch directory made |
| the number, the compatibility example, 1/3 | 17:55:54, 17:56:05 | `ec3e7da`, the first 1/3's bytes; the released v0.27.0 daemon `compatible: false`, the run refused with `daemon_incompatible` (exit 112) before any job |
| the core evidence | 17:56:10 to 17:57:59 | 902 named tests across 84 packages, vet 0, both socket lengths exit 0 |
| the documents | 17:59:03 | `a9f80eb` (2/3): `release/` from the v0.27.0 pattern, five assets; README's Go 1.26, stale |
| the remaining evidence | 17:59:18 to 18:05:44 | the shipped checks exit 0, the release verifier exit 0 with the release's package checked, the checksums unchanged by its rebuild; the replay skipped |
| 3/3, the tag, `main` | 18:06:25 | `53984e7`, `karvi-v0.28.0`, `main` fast-forwarded from `8250167` |
| the artifacts | 18:06:33 to 18:11:47 | the bundle and the package each reproducible byte for byte; the bundle verified from its own archive, the package checked against its extraction; 15,862,053 and 5,715,154 bytes |
| the package installed in a throwaway `ubuntu:24.04` | 18:13 | `apt install` exit 0 with `openssh-client`; the installed executables `CHECKSUMS.sha256`'s |
| the push and the GitHub release | 18:41:44 | `dev`, `main`, and the tag pushed; release `karvi-v0.28.0` with the five assets, marked latest; the assets downloaded back match |

**Executed.** The published state:

```text
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.28.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.28.0-artifacts.sha256    # the assets downloaded back
karvi-v0.28.0-source-linux-amd64.tar.gz: OK
karvi_0.28.0_amd64.deb: OK
```

**Found on the way.** README still named Go 1.26 for the full build, stale since
`go.mod` named 1.27.0; the 2/3 sweep set it to 1.27. The module metadata's
`DefaultGODEBUG` line, Go 1.26's compatibility settings, is gone from the
executables with `go.mod`'s `go 1.27.0`, so `go-version-m.txt` moved in 3/3
where 0.27.0's had not. The first 1/3's branch, kept in the tree while the fix
went in, was deleted after the release: the archive's mirror and patch keep the
commit.

**Not taken.** A patch release of 0.27.0 for the tests' scratch: the defect is
in tests and the verifiers, not in a shipped executable, and it rides with the
number it was found at.

**Roadmap.** ROADMAP's Next was build numbers in the version, then the
packaged user unit's sandbox; after the release the operator moved build
numbers to Later, so Next is the user unit's sandbox, and added to Later the
three items recorded only in chapters 32, 37, and 42: a server that closes
before its exit status, `insecure`'s comparison from the exec master's own
line, and one example configuration; and moved "A job under its client's
configuration" from Later to Next, after the sandbox, so that the daemon runs
each job with the settings active at its client.

## 45. The user units without a sandbox (2026-10-08)

ROADMAP's first Next item: on an Ubuntu host a user unit given `PrivateTmp=yes`,
`ProtectSystem=strict`, and `ProtectHome=read-only` ran in the client's mount
namespace ([chapter 12](#12---cd-and---fs-for-run-and-command-2026-10-03),
"Found on the way"). The question was what the three packaged user units get,
what the documents promise, and what the units become.

**What it gains.** The units and the documents stop promising a confinement the
host does not give, and a daemon's files land where the operator expects on
every host; the next item, a job under its client's configuration, may rely on
a path meaning the same to the daemon as to the client. It waits on nothing.

**The evidence.** On this host, Ubuntu 26.04.1, systemd 259, kernel 7.0.0,
`kernel.apparmor_restrict_unprivileged_userns = 1`; a probe shell, then the lab
daemon (`b4c5f88-lab`, every place under `/dev/shm/kl`, outside `/tmp`,
`/var/tmp`, and the home) under `karvi-daemon.service`'s `[Service]` lines:

| Case | Mount namespace | `/` and the home | `/tmp` |
|---|---|---|---|
| user manager, the three options | the client's | writable | the host's |
| the same with `PrivateUsers=yes` or `=self` | the client's | writable | the host's |
| system manager, `User=netops`, the same options | its own | read-only | private |

The kernel's audit names the cause at each start under the user manager:

```text
apparmor="AUDIT" operation="userns_create" info="Userns create - transitioning profile"
  profile="unconfined" ... execpath="/usr/lib/systemd/systemd-executor"
apparmor="DENIED" operation="capable" profile="unprivileged_userns" ... capname="sys_admin"
```

The executor's user namespace is moved to the restricting profile, which denies
the capability a mount namespace needs; systemd starts the unit anyway and the
user journal says nothing (systemd.exec(5): sandboxing is "gracefully turned
off" where the mechanism is unavailable). `PrivateUsers=` asks for the very
namespace denied. The denial comes before the unit's command, so
`karvi-prune.service` and `karvi-crun.service` get the daemon's result. Where
the sandbox applied, the system unit, chapter 12's limit ran as predicted:

```text
$ k.sh run --target 127.0.0.1 --platform linux --cmd 'echo ok' --cd=/tmp/kl-D
! collection=/tmp/kl-D replaced=1 kept=0          exit 0
  in the client's /tmp: ls: cannot access '/tmp/kl-D': No such file or directory
  in the daemon's /tmp: 127-0-0-1
$ k.sh run ... --cd=/home/neteng/kl-probe-D
crun_directory_not_writable: daemon validation: mkdir /home/neteng/kl-probe-D:
  read-only file system; a shared collection directory needs mode 2770 or 2775
  (group write and search, setgid, no sticky bit)  exit 9
```

**Issue 1, what the user units are, agreed.** The three user units carry no
file-system sandbox: no `PrivateTmp`, `ProtectSystem`, `ProtectHome`, or
`ReadWritePaths`; `NoNewPrivileges`, the umask, and the limits stay. A user unit
runs with the operator's own view of the files, as the client does, and writes
wherever the operator may; confinement is the system units', and the site's
`karvi-prune.service` keeps its sandbox, which applies there. The daemon's
drop-in example (`karvi-daemon.service.d/crun.conf.example`), whose only content
was a `ReadWritePaths` line, is removed with its install line, and OPERATIONS,
COLLECTION, PRUNE, FILES, and DESIGN say the rule in place of the drop-in and
the limit. The cost, stated: on a host where the sandbox would apply, a
compromised daemon may write where the operator may, the home's startup files
included. *Not taken:* keeping the lines and stating the limit (the behaviour
differing by host, and the `/tmp` divergence exactly where the sandbox works);
a system unit per operator with `User=` (the sandbox applies, the divergence
and the client's own launch stay); an AppArmor profile granting the executor a
user namespace (the host's restriction weakened for every user manager);
`PrivateUsers=`.

**Found on the way.** `crun_directory_not_writable` misstates its cause, with
no read-only mount involved. Executed with the released 0.28.0, `--no-daemon`:

```text
--cd=/usr/kl-x      cannot create /usr/kl-x: mkdir /usr/kl-x: permission denied;
                    a shared collection directory needs mode 2770 or 2775 (…)
--cd=…/afile        (a regular file) …/afile exists and is not a folder;
                    a shared collection directory needs mode 2770 or 2775 (…)
--cd=…/afile/sub    (sub absent, its parent a file) …/afile/sub exists and is
                    not a folder; a shared collection directory needs …
```

`EnsureCollectionDirectory` appends the shared directory's mode hint to every
failure, where it fits only a present directory the operator cannot create
files in and the sticky case; and `EnsureOutputDirectory` names the path given
to `mkdir` as the one that is not a folder, where a parent is. The operator
agreed to fix both in a section of their own after this chapter's commit,
before the next item.

The evidence, with the probe and the scripts, is in
`release-design-evidence/user-unit-sandbox-2026-10-08/`; the lab was removed.

## 46. The collection directory's refusal names its cause (2026-10-08)

Found in [chapter 45](#45-the-user-units-without-a-sandbox-2026-10-08):
`crun_directory_not_writable` misstated its cause with no read-only mount
involved; fixed in a section of its own before the next item, on the operator's
word.

**What it gains.** An operator whose `--cd` or `crun.directory` is refused reads
the cause, and the shared directory's mode only where the mode is the remedy.
It waits on nothing.

**The rule, agreed.** Two defects, both in `internal/osutil/paths.go`:

1. `EnsureCollectionDirectory` appended the shape a shared directory needs
   (mode 2770 or 2775) to every failure. It is appended now only where the
   shape is the remedy: a present real directory refused by permission (the
   operator cannot create files in it) and the sticky case; any other cause is
   named alone, the code unchanged.
2. `mkdirs` stopped at an `lstat` that failed with `ENOTDIR` and returned that
   error, so `EnsureOutputDirectory` named the path given to it as the one
   that "exists and is not a folder" when a folder above it was the file. The
   walk now goes up past `ENOTDIR` and names the component that is a file; the
   job, transcript, and collection trees all take it.

The registry's description of the code and OPERATIONS's shared-directory
paragraph say which causes carry the shape; `docs/ERROR-CODES.md` is
regenerated.

**Executed**, a lab build of the tree with the change, `--no-daemon`, every
place under a short lab directory:

```text
--cd=/usr/kl-x            cannot create /usr/kl-x: mkdir /usr/kl-x: permission denied
--cd=…/afile              …/afile exists and is not a folder
--cd=…/afile/sub          …/afile exists and is not a folder
--cd=…/locked (0500)      …/locked is not writable by the operator: open
                          …/locked/.karvi-write-…: permission denied; a shared
                          collection directory needs mode 2770 or 2775 (…)
--cd=…/locked/crun        cannot create …/locked/crun: mkdir …: permission denied
```

each `crun_directory_not_writable`, exit 9. The tests state each cause and
whether the shape appears; against the code before the change,
`TestEnsureOutputDirectory` and `TestEnsureCollectionDirectory` fail on the
file above the path and on the shape after a file.

## 47. A job under its client's configuration (2026-10-08)

ROADMAP's first Next item: the daemon runs every job under the configuration it
loaded at its own start, the first launcher's `--config` and `--set`, its
environment and working directory, while the plan carries a handful of keys in
its `execution`, `output`, `ping`, and `dispatch` blocks.

**What it gains.** Every job runs under the configuration its invocation
resolved, through a daemon or not: a later client's `--set`, `--config`,
environment, and working directory reach its own job; the execution policy's
silent override, deferred in [chapter
37](#37-the-first-contact-said-alike-over-both-transports-2026-10-07)'s issue
5c, ends; a job records one configuration digest where it records two (the
plan's the client's, the manifest's and the audit's the daemon's); and the
checks made twice, the control-path root's length, the Telnet gate, the
transport and platform tables, the timeouts' fallback, give one answer. It
waits on nothing since [chapter 45](#45-the-user-units-without-a-sandbox-2026-10-08)
gave the daemon the client's view of the files.

**The evidence.** A lab build of `cf1a0f7`, every place under a short lab
directory, this host's OpenSSH on 127.0.0.1:

```text
$ karvi --set ssh.known-hosts-file=kh1/known_hosts run … --cmd 'echo one'
daemon started …   ! ssh accepted new host-key 127.0.0.1 (ED25519)
$ karvi --set ssh.known-hosts-file=kh2/known_hosts run … --cmd 'echo two'
two                                    (no first contact: the daemon used kh1)
$ karvi --set ssh.known-hosts-file=kh2/known_hosts config show ssh.known-hosts-file
value: "/dev/shm/kl/kh2/known_hosts"   source: --set[7]
  kh1: 1 line; kh2: absent
$ karvi --set ssh.known-hosts-file=kh2/known_hosts run --no-daemon … 'echo three'
! ssh accepted new host-key 127.0.0.1 (ED25519)    kh2: 1 line
```

The job takes `Config: s.Config`, the daemon's snapshot (`daemon/prepare.go`);
the client launches the daemon with `--config`, `--set`, `--quiet`, `--debug`,
`--timezone`, and `--ansi` alone (`cli/daemon_command.go`'s `globalArgs`), so a
command's own flags (`--ssh-host-key-policy`, the dispatch options, `--ping`)
never reach it, and the daemon's working directory is its first launcher's.
About eighty keys the job reads come from the daemon. A resolved configuration
is about 8.7 KB as JSON (`config show --format json`); a frame is bounded at
8 MiB by default.

**Issue 1, what the client sends, agreed.** The client sends its resolved
values, the key and value set its digest covers, never its inputs; the daemon
builds the job's configuration from them and reads none of its own for the job.
configload keeps a path as written and its readers resolve it against the
process's working directory, so the client makes every path-valued key absolute
(its `~` and its working directory) before sending; `auto` stays `auto`, which
the daemon resolves by the same chain for the same user on the same host, now
seeing the same files, so it is the place `config show --explain` names to the
client. The ROADMAP's "resolved as the client resolved them" narrows to this:
the client resolves what depends on itself, `auto` stays the chain's. *Not
taken:* the inputs (files read again by the daemon, perhaps changed, in an
environment not the client's); the `auto` chains' outcomes sent as well (a
choice of the moment frozen, for no gain on one host).

**Issue 2, the keys that belong to the process, agreed.** Executed with one
daemon started by the first run:

```text
$ karvi --set audit.file=au/a1.jsonl run … 'echo one'      daemon started …/base/socket/daemon.sock
$ karvi --set audit.file=au/a2.jsonl run … 'echo two'
  a1.jsonl: 6 audit lines   (a2 absent: the second job's audit went to a1)
$ karvi --set basedir=base2 --set audit.file=au/a2.jsonl run … 'echo three'
  daemon started …/base2/socket/daemon.sock   a2.jsonl: 3 lines   daemons: 2
```

The daemon's own configuration keeps what exists because there is a daemon
process: the seven `daemon.*` keys (`socket`, `max-ipc-frame-bytes`,
`max-accepted-jobs`, `shutdown-idle-timer`, `shutdown-grace-seconds`,
`forced-grace-seconds`, and `start-timeout`, the last read by the client that
launches or stops one); its own `basedir` for its socket, `state/daemon.json`,
and `logs/daemon.log`; and the sweeps it runs once at its start. Everything a
job reads is the job's: the `audit.*` keys (a job's events go to the sink its
client names, as `--no-daemon` does; `cancel_requested`, about a job, goes to
that job's sink, and the daemon opens no sink of its own);
`dispatch.server-max-inflight` and `sessions.shared-capacity-root`, the host's
cap and the operators' shared ledger, which a `--no-daemon` job already applies
from its own client, a site wanting one value locking the key in the global
file every client loads; and the job's `basedir`, for its state tree and the
`auto` scratch candidate, which agrees with the daemon's while `daemon.socket`
is `auto`, since another `basedir` reaches another daemon. *Not taken:* the
audit and capacity keys kept the daemon's as host-wide (the daemon path
differing from `--no-daemon` for one invocation, the inconsistency the item
removes); a job refused for a `basedir` other than the daemon's (reachable only
with an explicit socket, and nothing breaks).

**Issue 3, where it travels and how the job records it, agreed for now.** The
plan carries the configuration as a `configuration` block of issue 1's values,
covered by `plan_digest`, so it travels in the draft at `prepare_job` and in the
final plan at `commit_job`, and prepare's own checks (the DNS timeout, the
execution policy, the readiness line's policy digest) take the job's
configuration too. `sources.config_digest` becomes the digest of that block,
computed as configload computes it (sha256 of `CanonicalJSON`); the daemon
rebuilds the configuration from the block, recomputes the digest, and refuses a
plan whose two differ as invalid; the audit's `policy.config_digest`, the debug
line, and the manifest name that one digest where today they name the daemon's.
The record is the manifest, which already holds the whole plan, so every value
the job ran under (about 8.7 KB beside a manifest of about 8 KB). Which file or
`--set` set a key is not carried: that is the client's `config show --explain`.
Paths are made absolute in configload at load, so the client's `config show`
prints the path and the digest the job records; a relative path already meant
the working directory, so no reader's place changes. *Not taken:* the
configuration beside the plan in the commit request (outside `plan_digest`, and
absent from the draft); the digest alone (a job's folder could not say what it
ran under); absolute paths made only for sending (`config show` and the job
disagreeing on the digest whenever a path is relative). The operator is not
sure a digest is needed here; the issue stands for now, and the digests are the
question of ROADMAP's "A review of every digest".

**Issue 4, the per-key carriage and the daemon's launch, agreed.** A plan field
that copies a key's value leaves the plan, and the daemon and the in-process
path read the key from the job's configuration: the `execution` block, the
`ping` block (the probe count a constant), `blind_wait_ns`, `output`'s
`max_command_bytes`, `max_job_bytes`, `persist`, `files`, `crop_to_dot`, and
`collection.file_mode`, and `dispatch`'s halt and gate counts, percentages, and
delay; `crun`'s rule that it writes no `output.NAME.txt` is applied where
`files` is read, from the word. What the client decided or computed for the job
stays: the targets and commands, each target's transport, port, and channel,
the reserved `output.root`, the resolved `collection.directory`, the word and
the suffix, `format`, `follow`, and `dispatch`'s mode, widths (with their
CPU-derived defaults), order, and shuffle key. The options the client already
writes to keys through its lock-aware flag layer (`--ping`,
`--ssh-host-key-policy`, `--ssh-known-hosts-file`, `--order`, the dispatch
options) reach the daemon with the configuration; `--continue-device-on-error`
becomes one of them, a flag-origin `execution.halt-device-on-command-error =
false`, `crun` the word that implies it, so a lock on the key refuses the
option as it refuses `--ping`; `--echo`, `--border`, and `--noborder` stay in
the plan, display choices with no key that `job follow` takes as well. The
client launches a daemon as today, `--config`, `--set`, and the `KARVI__*`
environment included, since they may place `basedir` or set a `daemon.*` key;
the daemon reads only the process's keys from them. The manifest's `policy`
block ("the daemon's own SSH and Telnet policy at acceptance", written and never
read) and the readiness line's `policy_digest` (printed by `--exercise` alone)
are removed: the first becomes a copy of four keys in the plan, the second a
digest of the job's own keys and no fact of the daemon. *Not taken:* the blocks
kept beside the configuration (two sources for one value); keys for `--echo`
and the borders; a daemon launched without `--set` (a `basedir` placed by
`--set` would put the daemon where its client does not look).

**Issue 5, the request's size, agreed.** Measured on the lab: a resolved
configuration of the built-in defaults is 8,768 bytes as JSON, 11,332 with the
shipped `configs/example.toml`; a one-target plan 2,853 bytes compact, of which
the target 831; that job's `manifest.json` 8,314. A request is one frame,
bounded on each side by its own `daemon.max-ipc-frame-bytes` (8 MiB by default,
64 KiB to 64 MiB): at the default about 10,000 targets fit and the
configuration costs the room of about 14; at the minimum about 75 fit, about 62
with it. The configuration rides inside that bound, with no bound or key of its
own; a plan too large fails as today, `ipc_frame_too_large` when the client
writes the frame; the plan still travels twice, issue 3 needing the draft's
configuration at prepare. Each job's manifest gains about 9 to 11 KB, about
1 MB a day for a `crun` every 15 minutes and 31 MB per operator at the 31-day
retention. In a shared job tree the manifest is 0640, so the tree's group reads
the job's configuration: paths, backend names, environment variable names,
platform tables, macros, and no secret, since no key holds one (none marked
sensitive; the credential backends name variables and files, never values).
*Not taken:* the configuration trimmed to the keys a job reads (a list kept
beside the registry, and the digest no longer `config show`'s); a bound of its
own; a compressed request (the frame stays readable JSON, for some 10 KB).

**Issue 6, locks, agreed.** Executed in a private mount namespace where a tmpfs
over `/opt` held a global file existing nowhere else, karvi run as the
operator:

```text
/opt/karvi/config.toml:  [ssh] host-key-policy = "secure"   [config-lock] "ssh.host-key-policy" = true
$ karvi config show ssh.host-key-policy
value: "secure"   source: /opt/karvi/config.toml:2
$ karvi run --ssh-host-key-policy insecure --target 127.0.0.1 …
config_lock_violation: write blocked by lock "ssh.host-key-policy" declared at /opt/karvi/config.toml:4 … at --ssh-host-key-policy     exit 3
$ karvi --set ssh.host-key-policy=insecure run --no-daemon …
config_lock_violation: … at --set[9]     exit 3
  (no daemon socket: refused before any daemon was reached)
```

The client's load enforces the locks, as for every invocation today; the
daemon takes the configuration it receives and checks it against no global file
of its own; the configuration block carries values, not lock declarations. The
client and its daemon are one operator, so what a client could send that
operator could run with `--no-daemon`: a lock guards a site against a mistaken
setting, not one process of an operator against another. The daemon's global
file is the one it read at its start, so a re-check would judge a fresh client
by a stale reading in either direction; and the stale case of today ends, a
daemon started before a site added a lock no longer running jobs under the
value it loaded. *Not taken:* the daemon re-checking locked keys against its own
global file; the lock declarations carried for the record (`config show
--explain` names them). *Found on the way:* `config show` prints `reload:
next-job` for every key, the registry stamping it on all, while the daemon never
reloads; under the item it becomes true of every job key, and the process's
keys take effect at the daemon's next start. The stamp is corrected in the
build.

**Issue 7, the schema numbers, agreed.** Each counter against what issues 1 to
6 change:

| Counter | Today | Change | Moves |
|---|---|---|---|
| execution plan | 11 | the `configuration` block added; the `execution` and `ping` blocks, `blind_wait_ns`, `output`'s copied fields, `collection.file_mode`, and `dispatch`'s halt and gate fields removed | 12 |
| daemon IPC | 10 | `prepare_job` and `commit_job` carry the plan at 12; the readiness `policy_digest` removed | 11 |
| job | 2 | the manifest's `policy` block removed | 3 |
| plan report | 1 | `daemons[].execution_policy_digest` removed | 2 |
| registry | 27 | no key or table field changes; the process's keys change `reload_class` in `schema/config-schema.json` | 28 |
| configuration | 6 | the file's format unchanged | no |
| audit | 1 | `policy.config_digest` in its place, naming the job's configuration | no |

The other counters (command record 3, scoreboard 3, credential package 2,
metrics 1, inventory 1) are untouched. The registry moves because the artifact
it numbers changes under it, and its rule's comment widens to a key's reload
class; the audit stays, its field in place and the change said in CHANGELOG. A
running 0.28.0 daemon is `compatible: false` by its version, and now by its
schema too. The release that carries the item resumes the lifecycle replay,
`release-tools/common.sh`'s `PRIOR_*` values set to v0.28.0 after the tools are
archived. *Not taken:* the registry left at 27 (the artifact changed under an
unchanged number); the audit counter moved (no field changes).

**The build, agreed.** In sections, each committed on the operator's word: S1,
path-valued keys made absolute at load and the process's keys' reload class
(registry 28); S2, the plan's `configuration` block (plan 12, IPC 11) and the
daemon handing the job the configuration built from it, the behaviour change,
with this chapter's first example run again; S3, the plan's copied fields
removed and `--continue-device-on-error` a flag-origin key write; S4, the
daemon reading only the process's keys, `cancel_requested` in the job's sink,
the manifest's `policy` block (job 3) and the readiness `policy_digest` (plan
report 2) removed; S5, the documents and the close.

**S1, how configload knows a path, agreed.** Executed on a lab build of
`aa71bf8` from a working directory `w`, configload keeping every value as
written and each reader resolving it against its own working directory:

```text
$ karvi --set crun.directory=rel config show --explain crun.directory
value:      "rel"                       resolved:   …/w/rel
$ karvi config show ssh.identities
value:      ["~/.ssh/id_ed25519", "~/.ssh/id_ecdsa", "~/.ssh/id_rsa"]   source: <builtin>
$ karvi --set audit.file=auto config show --explain audit.file
value:      "auto"                      resolved:   …/w/auto
$ karvi --set basedir=none config show --explain basedir
value:      "none"                      resolved:   …/w/none
$ karvi --set sharedroot=rel config show --explain sharedroot
value:      "rel"                       (no resolved line)
$ karvi --set ssh.transports.system=bin/ssh config show --explain ssh.transports.system
transport_system_executable_unavailable: … stat …/b/bin/ssh: no such file or directory
```

Only the CLI's `placeResolver` knew which keys are paths, and it missed
`sharedroot` and `ssh.identities`. The registry now marks them, and both read
the mark: a fixed entry's `place`, set on the thirteen string keys `basedir`,
`sharedroot`, `tempdir`, `spooldir`, `scoreboards`, `ssh.known-hosts-file`,
`ssh.control-path-root`, `sessions.shared-capacity-root`, `daemon.socket`,
`output.root`, `crun.directory`, `transcript.root`, and `audit.file`, and on the
list `ssh.identities`; a dynamic table's `places`, naming its path fields,
`inventory-source.N.path` and `credential-backend.X.path`, `ca-file`,
`client-cert-file`, and `client-key-file`; and a marked key's `words`, the
values that are not paths, `auto` for the eleven other keys whose default is
`auto`, `auto` and `none` for `sharedroot`, none for the others, an empty value
being unset for every key. Words are per key because a word shared by all would
keep `basedir=none` and `audit.file=auto`, paths today, as written for a daemon
to resolve against its own directory. At the end of the load, after the macros
and the validation and before the digest, a marked value neither empty nor one
of its key's words has `~` expanded from the load's home and is made absolute
against the working directory; validation still judges the value as written (a
shared credential file's absolute path, `ssh.identities`' absolute or `~/`
form), and a `~user` or a `~` with the home unknown fails at the load under its
own code, naming the key and its source. `config show` prints the absolute path
from the layer that set it, the built-in `ssh.identities` with the home
expanded, `--explain`'s `resolved:` line for an explicit path equals the value,
and the digest covers the absolute paths; no reader's place changes. *Not
taken:* a `path` kind (every switch on the kind changed for a string parsed like
any other); `auto` and `none` as words of every key; `sharedroot` and
`ssh.identities` left unmarked (a daemon in another directory reading another
`sharedroot`). *Found on the way:* `ssh.transports.*` is an executable
specification, not a path, a relative one with a separator taken from karvi's
own directory; a bare `ssh.transports.system = "ssh"` is found on the daemon's
`PATH`, its first launcher's environment, an input the client does not send,
which this item does not close.

**S1, the working directory's refusal, agreed.** Executed from a working
directory removed, the build before S1 and the step as first built:

```text
== before
--set crun.directory=rel config show crun.directory   exit 0, "rel"
--set crun.directory=rel crun --no-daemon …           crun_directory_unavailable: getwd: no such file or directory   exit 2
--set output.root=jobs run --no-daemon …               output_root_unavailable: getwd: no such file or directory      exit 9
run --no-daemon --fs=.txt …                            crun_directory_unavailable: getwd: … (the working directory, implied by --fs)
== the step as first built
each of the four                                       path_other_user_home_unsupported: getwd: … for crun.directory at --set[10]   exit 2
```

The refusal moves to the load, for every command and `config show` too, naming
the key and the option that set it; it takes a code of its own,
`config_working_directory_unavailable` (config, exit 2: a configured relative
path cannot be made absolute, the working directory unreadable).
`crun_directory_unavailable`, whose two causes (`~` without a home, a relative
path from an unreadable working directory) now fail at the load, is retired
for it: the draft's fallback is `crun_directory_not_writable`, the code
`resolveTree` gives the collection tree, and `impliedDirectory` checks that one
alone, the load's refusal naming `--fs` as its source. `output_root_unavailable`
stays, a fallback `reserve.go` and `jobdir.go` share. *Not taken:*
`path_other_user_home_unsupported` widened (one code for two causes);
`crun_directory_unavailable` kept for the refusal (a collection's code for any
path key).

**S1, the reload class, agreed.** Executed on the lab, the idle check on a
minute ticker, so a 1m timer stops a daemon at its second tick:

```text
$ karvi --set daemon.shutdown-idle-timer=10m daemon start
$ karvi --set daemon.shutdown-idle-timer=1m run … 'echo one'
  150 s idle later: status: running
$ karvi --set daemon.shutdown-idle-timer=1m run … 'echo one'           (no daemon running)
  daemon started …   the daemon's command line: … --set daemon.shutdown-idle-timer=1m daemon serve
  150 s idle later: daemon_unreachable …   daemon.log: "stopping: idle" idle=1m59s value=1m0s
$ KARVI__DAEMON__SHUTDOWN_IDLE_TIMER=1m karvi run … 'echo two'       (no daemon running)
  150 s idle later: daemon_unreachable …   daemon.log: "stopping: idle" idle=1m59s value=1m0s
```

A daemon's settings are the launching invocation's, by `--config`, `--set`,
`KARVI__*`, or the files, for its life; a later client's value reaches it only
by a restart, while `config show --explain` printed `reload: next-job` for
every key. Two classes: `daemon-start`, a running daemon keeping the value it
started with and a later one applying at its next start, for
`daemon.max-accepted-jobs`, `daemon.shutdown-idle-timer`, and
`daemon.shutdown-grace-seconds`, read by the daemon alone, and
`daemon.max-ipc-frame-bytes` and `daemon.forced-grace-seconds`, read by every
client for its own side too (its frame bound, `daemon stop`'s wait), the class
naming the daemon's side; and `next-job`, the default, read by the invocation
that sets the key or, from S2, by the job it submits, `daemon.start-timeout`
(read by the client that launches or stops a daemon), `daemon.socket`, and
`basedir` among them, the next invocation reaching or starting the daemon at
the new place (issue 2's `basedir=base2`). `daemon.socket`'s text states the
edge: an explicit socket with another `basedir` reaches the same daemon, its
own state and log under the `basedir` it started with. The five rows carry the
class, `Entries()` filling `next-job` where a row says nothing; `--explain`'s
`reload:` line and `schema/config-schema.json` carry it; the registry moves to
28, its rule's comment widened to a key's path mark and reload class. Within
`dev`, `next-job` runs ahead of the code until S2; the artifact ships in the
release that carries S2 to S4. *Not taken:* a class of their own for
`daemon.socket` and `basedir` (the next invocation takes the new value, the
daemon it reaches differs); a third class, `next-invocation`, for the
client-only keys (no reader acts on the difference). *Raised, not taken here:*
a client could compare its `daemon.*` values with a running daemon's and say
where they differ, the daemon reporting its values in the status reply; an item
of its own if wanted.

**S2, the job under its client's configuration.** *What it gains:* the behaviour
change itself, a later client's `--set`, `--config`, environment, and working
directory reaching its own job. *It waits on* S1. The daemon reads its own
configuration on the job path in three places, `resolver.PrepareDaemonWith` at
prepare (the DNS timeout and family), `jobexec.Policy`, and the job's `Config`
at commit; everything downstream reads the job's.

**S2.1, the block's form and its check, agreed.** `config show --format json`
prints the resolved values as an object:

```text
$ karvi config show --format json
{ "config_schema_version": 6, "digest": "3fae7423…", "sources": null,
  "values": { "audit.enabled": true, "audit.file": "/dev/shm/kl/base/audit.jsonl", … } }
```

The plan's `configuration` is that `values` object, `{key: value}`, covered by
`plan_digest`; `sources.config_digest` stays the client's digest, since S1 that
of these values. The block decodes with numbers as written, an integer literal
an int64 and any other a float64, and `configload.FromValues` builds the job's
configuration from it, the fixed keys normalized by their registry kind, its
digest computed as the load computes it (sha256 of `CanonicalJSON`), with no
sources, warnings, or locks. `Validate` refuses a missing or empty block at both
stages (`execution_plan_invalid: configuration: is empty`); the daemon builds
the configuration at prepare from the draft and at commit from the final plan,
through one helper, and refuses a digest other than `sources.config_digest` as
`execution_plan_invalid`. *Not taken:* the `[{key, value}]` list (the digest's
encoding, not the configuration's form); the check inside `Validate` (the public
plan package depending on the loader); the block decoded as a plain map (every
integer a float64, the dynamic tables' readers switching on int64).

**S2.2, the in-process job's configuration, agreed.** Beyond the values, the
in-process job reads its snapshot's warnings and sources
(`jobexec/activity.go`); with `warn.toml` (`reject-unknown-env = false`) and
`KARVI__NOPE=1`:

```text
$ karvi --config warn.toml --debug run --no-daemon … 'echo x'
  warning: ignored unknown environment variable KARVI__NOPE
  activity=run activity_id=261008-234450-00 config_digest=b7408e16… config_sources="/dev/shm/kl/cfg/warn.toml"
$ karvi --config warn.toml --debug run … 'echo x'          (through a daemon)
  (neither line: the daemon's job writes to io.Discard)
```

No reader on the job path uses the locks or the provenance. The `--no-daemon`
job keeps the client's loaded snapshot: the block is written from its values,
so it runs under the block's values and digest, and what the snapshot adds, its
warnings and sources, belongs to the load, its own invocation's. A test pins the
two as one configuration: a loaded snapshot, the built-in defaults and
`configs/example.toml`, to the plan's block, through JSON, through
`FromValues`, its values deep-equal and its digest equal. *Not taken:* the
in-process job rebuilt from the block too (one path, the warnings and the debug
line's sources dropped or moved, for a configuration that is the block's
source).

**S2.3, the load's warnings on the daemon path, agreed.** Executed with
`warn.toml` and `KARVI__NOPE=1`:

```text
run --no-daemon …              warning: ignored unknown environment variable KARVI__NOPE
run … (through a daemon)       nothing
config show basedir            nothing
config validate                warnings: 1        (counted, not said)
```

The load's two warnings ("optional include missing", "ignored unknown
environment variable") were printed by the in-process job alone. The client of
the daemon path prints its load's warnings itself, after its load and before it
drafts, the same `warning: …` lines on its standard error; the in-process job
keeps its line, so a `run` or `command` says the same through a daemon or not;
the daemon's job, its configuration from the block, has none. *Not taken in
S2:* every invocation printing its load's warnings once at the load (`login`,
`inspect`, `config show`, `job follow`, the daemon's own load into
`daemon.log`, and `--quiet` reached), an item of its own if wanted.

**S2, built.** The plan's `configuration` block (plan 12, IPC 11), the daemon
building the job's configuration from it at prepare and at commit, the client
of the daemon path printing its load's warnings. The chapter's first example,
run again on a lab build of each section, one daemon started by the first run,
from a working directory under the lab:

```text
== S1's build
$ karvi --set ssh.known-hosts-file=kh1/known_hosts run … 'echo 1'
  daemon started …   ! ssh accepted new host-key 127.0.0.1 (ED25519)
$ karvi --set ssh.known-hosts-file=kh2/known_hosts run … 'echo 2'
  kh1: 1 line; kh2: 0 lines
  the second client's config digest ba07b1403fb7; the second job's audit policy.config_digest 0b8c37d4000c
== S2's build
$ karvi --set ssh.known-hosts-file=kh1/known_hosts run … 'echo 1'
  daemon started …   ! ssh accepted new host-key 127.0.0.1 (ED25519)
$ karvi --set ssh.known-hosts-file=kh2/known_hosts run … 'echo 2'
  ! ssh accepted new host-key 127.0.0.1 (ED25519)
  kh1: 1 line; kh2: 1 line
  the second client's config digest ce99d906890c; the second job's audit policy.config_digest ce99d906890c
```

and `KARVI__NOPE=1` with `warn.toml` through a daemon now prints `warning:
ignored unknown environment variable KARVI__NOPE`. *Found in the build:* the
round trip of the block showed that the load keeps an integer literal of a
number key as an int64, and JSON cannot carry an integral value's float type,
so `FromValues` keeps an integral number an int64, which `Snapshot.Float`
reads as the load's float64, and refuses a fraction on an integer key; the
loader's path rule is its own (`absolutePath`, a test holding it equal to
`osutil.ResolvePath`), since the loader importing `osutil` closed an import
cycle through `records`; the exercise's test of a platform the daemon's
configuration lacked now shows the client's table reaching the daemon's
exercise, the target ready, and whether the executor's and the exercise's
`platform_unknown` backstop stays, its case gone, is S3's question with the
other checks made twice; `scripts/daemon-upgrade-smoke-test.sh` reads the
executable's version and IPC schema in place of 0.28.0 and 10.

**S3, the per-key carriage removed.** *What it gains:* one source for every
value a job reads, the plan carrying only what the client decided or computed
for the job, so `config show`, the plan, and the job cannot disagree on a key.
*It waits on* S2. Mapped: the `execution` block (the executor and the
transports), the `ping` block (the job, the exercise, the executor, the plan
report), `blind_wait_ns`, `output`'s two byte limits, `persist`, `files`, and
`crop_to_dot` (the store, the executor, the Telnet factory, the draft's
file-name check), `collection.file_mode`, and `dispatch`'s halt and gate
values with `continue_device_on_error` leave the plan with their rules in
`Validate`, the keys' registry ranges guarding the values; plan 12 is
unreleased, so no number moves, and the reports keep their shapes, fed from
the configuration. *Found:* `--continue-device-on-error` and the `crun` word
already write `execution.halt-device-on-command-error = false` as flag-origin
values (`continueOptions`); what goes is the duplicate, the plan's field and
the option's `ContinueDeviceOnError`.

**S3.1, the checks made twice, agreed.** With one configuration each pair gives
one answer, and the second can fire only on a plan whose own block does not
support its targets, which no client of this version writes. Executed on S2's
build, `security.allow-telnet` false:

```text
$ karvi run --no-daemon --transport telnet --target 127.0.0.1 …
  telnet_not_allowed: device 127.0.0.1 selects Telnet but security.allow-telnet is false   exit 9
$ karvi run --transport telnet --target 127.0.0.1 …
  telnet_not_allowed: client planning: device 127.0.0.1 selects Telnet …   exit 9   (no daemon started)
$ karvi run --exercise --transport telnet --target 127.0.0.1 …
  telnet_not_allowed: client planning: …   exit 9
```

The executor's platform lookup and the exercise's finding (`platform_unknown`)
and the Telnet transport's refusal in `Open` stay as they are, their comments
naming the case they now cover, a plan this client did not write: the platform
check sits on a lookup the executor needs anyway, and the Telnet one is the
transport's own refusal at the point of use, whoever calls it (`login` is SSH
alone). The control-path root is checked for length by the client and resolved
by the job where it is used, no second check. *Not taken:* removing them (the
executor reaching a device with no definition, the transport opening whatever
its caller asks).

**S3, built.** The copied fields left the plan and their rules `Validate`; the
job, the exercise, the executor, the plan report, and the transports read the
keys of the job's configuration (`platform.Timeouts` and `Pick` removed with
the factories' `Timeouts`); `output.SkippedFiles` is the one rule of the eight
file switches, `--nof`, and `crun`'s `output.NAME.txt`, read by the planner and
the job; `jobexec.IntendedPing` is the plan report's and the exercise's gate;
the option field `ContinueDeviceOnError` went, `continueOptions` writing the
key; `CollectionFileModes` and `BlindWaitMax` lost their last reader and were
removed. Executed on S2's build and S3's, through a daemon, a `crun` and a
second client setting `execution.command-timeout=2s`:

```text
== S2's build
  job files: commands.jsonl commands.txt errors.jsonl failed-devices.txt manifest.json metrics.json summary.json
  collection: 640 cd/127-0-0-1
  plan keys: … blind_wait_ns … dispatch execution … output ping …
  output: collection crop_to_dot dynamic_border echo files follow format max_command_bytes max_job_bytes no_border persist root
  dispatch: continue_device_on_error dispatch_order halt_error_count … wave_gate_timed_delay_ns width
  second client, command-timeout 2s, 'sleep 4': exit 101 command_timeout
== S3's build
  job files: (the same)   collection: 640 cd/127-0-0-1
  plan keys: … configuration dispatch expectations … output plan_digest …
  output: collection dynamic_border echo follow format no_border root
  dispatch: dispatch_order max_width mode start_width width
  second client, command-timeout 2s, 'sleep 4': exit 101 command_timeout
```

The behaviour is the same and the plan carries no copy of a key. The tests that
stated a removed split went with it (the plan's command timeout against the
configuration's); the device-deadline test forces its passed deadline on the
job's configuration through `FromValues`, as it forced it on the plan's block.

**S4, the daemon keeps only the process.** *What it gains:* the daemon holds
only what exists because there is a daemon process, and every record of a job
lands where its client said, the cancel record among them; the manifest's
`policy` block (a copy of four keys now in the block) and the readiness
`policy_digest` (a digest of the job's keys, no fact of the daemon's) go. *It
waits on* S2 and S3. Mapped: the daemon's own configuration feeds the seven
`daemon.*` keys, its `basedir` (socket, state, log), and the start sweeps (its
`spooldir`, `tempdir`, and control-path root), which stay as issue 2 agreed;
besides them it opened its own audit sink, solely for `cancel_requested`, and
`jobexec.Policy` fed the manifest's block and the readiness digest.

**S4.1, the cancel record's sink, agreed.** Executed on S3's build, a daemon
started by a client whose `audit.file` is `a1.jsonl`, a second client's detached
job with `a2.jsonl`, cancelled by that client:

```text
$ karvi --set audit.file=a2.jsonl job cancel 261009-013912-00
  cancel requested: job 261009-013912-00; …
  a1.jsonl: 1 line of the job;  events: run.cancel_requested
  a2.jsonl: 3 lines of the job; events: run.started command_completed run.completed
```

The record goes through a sink opened from the job's configuration, the one
built from the block, at the first cancel request, and closed once written: the
sink definition the job writes through, so the record lands beside the job's
others; it is written once, by the request that cancelled, and a sink that
cannot be opened is a warning in `daemon.log` as before. The daemon opens no
sink of its own. Two sinks on one file are safe: the file sink appends one line
per write, and journald takes each record whole. *Not taken:* the job's open
sink handed to the daemon's job entry (a lifetime shared between the job and
the cancel handler, for one record); the job writing the record when its
context ends with the cancel cause (the record's time and order moving to when
the job notices).

**S4, built.** The cancel record goes through a sink from the job's
configuration and the daemon opens none of its own; the manifest's `policy`
block, `records.ExecutionPolicy`, and `jobexec.Policy` are removed (job 3, the
manifest and the summary), the manifest's builder losing its only error; the
readiness `execution_policy_digest` is removed from the daemon row and from
`--exercise`'s line (plan report 2); the daemon's own configuration is read for
the grace keys, its `basedir`, and the start sweeps alone. Executed on S3's
build and S4's:

```text
== S3's build    a1.jsonl (the daemon's launcher): run.cancel_requested
                 a2.jsonl (the job's client):      run.started command_completed run.completed
== S4's build    a1.jsonl: nothing of the job
                 a2.jsonl: run.started run.cancel_requested command_completed run.completed
== S3's build    daemon local: running pid=… ipc_schema=11 policy_digest=0e118e09…46f1e30 socket=…
                 manifest schema 2 keys: … operator plan policy schema_version selection
== S4's build    daemon local: running pid=… ipc_schema=11 socket=…
                 manifest schema 3 keys: … operator plan schema_version selection
```

A test puts the cancel record in a client's file other than the daemon's and
fails on the daemon's own sink. README's counter line names the tree's
counters once.

**S5, the documents and the close.** DESIGN states the rule in one entry, "A
job runs under its client's configuration", in place of the entry that carried
the timeouts, the byte limit, and the halt rule in the plan, and corrects the
entries that gave the daemon's configuration as a reason (the session-init
table, the place view, the scratch's check, the idle exit, the manifest, the
ICMP gate, the output files); OPERATIONS gains "The daemon and the job's
configuration" with the chapter's first example and the reload class, and its
idle exit names the executable and the `daemon.*` settings; ARCHITECTURE,
FILES, TIMEOUTS, SSH-HOST-KEY-POLICY, `karvi-config(1)` (from its help text),
and `karvi-daemon(1)`'s FILES say the same; CHANGELOG's `## Unreleased` gains
four entries, the behaviour change and the schemas first; ROADMAP's Next 1 is
removed, Next now empty for the operator to choose from Later. The counters
moved: registry 28, execution plan 12, daemon IPC 11, job 3, plan report 2;
the configuration, command record, credential package, scoreboard, audit,
metrics, and inventory counters are 0.28.0's. Raised in the build and not
taken, for the operator to place: every invocation printing its load's warnings
(S2.3); a client comparing its `daemon.*` values with a running daemon's (S1's
reload class); `ssh.transports.system` found on the daemon's `PATH`, its first
launcher's environment (S1). The release's tools (`release/`,
`scripts/verify-shipped.sh`, `scripts/verify-release.sh`, BUILD-HOWTO §8)
still name 0.28.0's counters and move with the release, archived first.

**After the close, the operator's word.** `dev` pushed. The first two points
raised in the build go to the end of ROADMAP's Later: every invocation saying
its configuration's warnings, and a client told when a running daemon's
`daemon.*` settings differ from its own. The third is not an item:
`ssh.transports.system` found on the daemon's `PATH` needs no change, since a
site that needs one OpenSSH for every job sets the key to an absolute path, by
`--set` or the configuration, which the job's configuration carries.

## 48. The release 0.29.0 (2026-10-09)

The sixth public release, on the operator's word and number, carrying chapters
45 to 47; the first since 0.20.0 to move the daemon IPC schema, so the lifecycle
replay resumes, with v0.28.0 as its prior. The sequence is [chapter
44](#44-the-release-0280-2026-10-08)'s, with a fix to the replay before the
number.

**What it gains.** A site runs every job under the configuration its own
invocation resolved, through a daemon or not, from a published, checksummed
bundle and package; and the user units without a sandbox, and the collection
directory's refusal naming its cause, from a published artifact.

**Before the number.** The release tools were archived first
(`~/karvi/backup/archive-2026-10-09`: a mirror of the tree at `118649d` and the
five tools as they were), then `common.sh` took v0.28.0 as the replay's prior
(`PRIOR_VERSION` and the bundle's checksum, which `verify_prior_bundle`
confirmed). The replay, rehearsed with a lab build of `dev` (IPC 11) against
the released v0.28.0 executable (IPC 10), passed all five steps, and left
`/tmp/karvi-1000` on the host, empty, 0700, made at the old daemon's first
start:

```text
$ KARVI=/dev/shm/kl/bin/karvi-linux-amd64 ./scripts/daemon-lifecycle-replay.sh …/karvi-v0.28.0/bin/karvi-linux-amd64
old executable: karvi 0.28.0; daemon_ipc_schema: 10
new executable: karvi 0.28.0; daemon_ipc_schema: 11
…
daemon lifecycle replay: pass (old schema 10, new schema 11)
$ ls -d /tmp/karvi-*
/tmp/karvi-1000
$ karvi-v0.28.0 --set basedir=… config show spooldir
value:      "auto"
resolved:   /tmp/karvi-1000
```

The script gave the older daemon `basedir` and `scoreboards` alone, its comment
holding that the prior release did not know `sharedroot`, `spooldir`, or
`platform-resolution.default`; 0.28.0 knows all three, so its start resolved
`spooldir = auto` to the host's candidate and consulted the host's shared
root. The verifiers do not run the replay, so their host check could not see
it. *Made under the release's word, reported before the push:* both
executables take one argument list, every tree and the spool under the
replay's base; rehearsed again, exit 0 and no host place made. The directory,
the replay's own, was removed. The release verifier and the shipped-bytes
verifier still checked 0.28.0's counters (IPC 10, job 2, registry 27, as
chapter 47 left them for the release), so the baseline on `dev` would have
failed; they took the tree's (11, 3, 28) in the same commit, `18c2fbd`, with
CHANGELOG's entry for the replay. *Not taken:* the older daemon's keys kept
apart for a prior that does not know them (every prior from v0.28.0 does, and
the replay's prior only moves forward).

**The sequence, as run**, from the archive at 11:26 to the published check at
12:12, the stop for the operator's word before the push included:

| Step | Wall (UTC) | Result |
|---|---|---|
| the tools archived, `common.sh`'s prior, the replay rehearsed | 11:26:32 to 11:28:14 | the first rehearsal made `/tmp/karvi-1000`; `18c2fbd`, the replay's one argument list and the verifiers' counters |
| the baseline on a clean clone of `dev` at `18c2fbd` | 11:28:21 to 11:35:27 | gofmt, make, the release verifier with its package step, exit 0 each |
| the number, the compatibility example, 1/3 | 11:35:57, 11:36:04 | `903bddf`; the released v0.28.0 daemon `compatible: false` by version and IPC schema (10 against 11), the run refused with `daemon_incompatible` (exit 112) before any job |
| the core evidence | 11:36:09 to 11:38:05 | 912 named tests across 84 packages, vet 0, both socket lengths exit 0 |
| the documents | 11:39:18 | `e5d8b7e` (2/3): `release/` from the v0.28.0 pattern, five assets; BUILD-HOWTO §8 at IPC 11 and registry 28 |
| the remaining evidence | 11:39:23 to 11:46:09 | the shipped checks exit 0, the release verifier exit 0 with the release's package checked, the checksums unchanged by its rebuild; the replay against v0.28.0, pass |
| 3/3, the tag, `main` | 11:46:28 | `19c21d3`, `karvi-v0.29.0`, `main` fast-forwarded from `53984e7` |
| the artifacts | 11:46:37 to 11:51:55 | the bundle and the package each reproducible byte for byte; the bundle verified from its own archive, the package checked against its extraction; 15,885,494 and 5,729,946 bytes |
| the package installed in a throwaway `ubuntu:24.04` | 11:52 | `apt install` exit 0 with `openssh-client`; the installed executables `CHECKSUMS.sha256`'s; 23 files under `/usr/share/karvi`, 0.28.0's 24 less the daemon's drop-in example |
| the push and the GitHub release | 12:12:03 | `dev`, `main`, and the tag pushed; release `karvi-v0.29.0` with the five assets, marked latest; the assets downloaded back match |

**Executed.** The replay in the release's evidence
(`release/evidence/v0280-to-v0290-lifecycle.log`) and the published state:

```text
[3] daemon stop with no option (the old daemon reports no active job)
    daemon stopped (version=0.28.0 ipc_schema=10; client_schema=11)
[4] daemon restart replaces the old daemon with a compatible one
    stopped incompatible daemon version=0.28.0 ipc_schema=10
    daemon restarted
daemon lifecycle replay: pass (old schema 10, new schema 11)
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.29.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.29.0-artifacts.sha256    # the assets downloaded back
karvi-v0.29.0-source-linux-amd64.tar.gz: OK
karvi_0.29.0_amd64.deb: OK
```

**Found on the way.** BUILD-RESULT's last line still named build numbers as the
roadmap's first item, stale since the operator moved them to Later after
0.28.0; the 2/3 sweep dropped it. The manifest's lifecycle-compatible schemas
gain 11 (`MinLifecycleSchema` to `ipc.SchemaVersion`).
`crun_directory_unavailable`'s retirement, recorded as v0.29.0 in chapter 47's
S1, needed no change at the number. The module graph and `go-version-m.txt`
are 0.28.0's.

**Roadmap.** Unchanged by the release; after it the operator moved "The
daemon's socket path bounded" from Later to Next, so that the client refuses a
`daemon.socket` too long for a path socket before it starts a daemon that
cannot listen.

## 49. The daemon's socket path bounded (2026-10-10)

ROADMAP's first Next item: `daemon.socket`, by default
`<basedir>/socket/daemon.sock`, has no length check, found in [chapter
40](#40-the-scratch-bounded-for-the-askpass-socket-2026-10-08).

**What it gains.** A `daemon.socket` too long for a path socket refused at
once, naming the socket and its length, before anything is made, where a `run`
waits out `daemon.start-timeout` and exits 112 with `context deadline
exceeded`, the cause in `daemon.log` alone. It waits on nothing.

**The evidence.** A lab build of `5ec02b2`, every place under a short lab
directory, `run --transport native --platform linux --t 127.0.0.1 'echo ok'`,
the daemon started by the run, under a `basedir` of a given length:

| `basedir` | Result |
|---|---|
| 60 and 83 bytes | ran, exit 0 |
| 84 and 88 bytes | exit 112 after 5.1 s, `daemon.log`: `listen unix …/socket/credentials.sock: bind: invalid argument`, `daemon.sock` bound first |
| 89 bytes | the same, on `…/socket/daemon.sock` |
| 84, `daemon start` | exit 112, the same text |
| 84 and 89, `daemon status` | exit 110, `daemon_unreachable … connect: no such file or directory`, and `… invalid argument` |
| explicit `daemon.socket`, `<91-byte directory>/d` (93 bytes) | exit 112; `credentials.sock` beside it did not bind |

The daemon binds two path sockets in `daemon.socket`'s directory, the socket and
the credential channel's beside it, and the credential channel's longer name
failed first. At 89 bytes the state tree's six directories were made before the
failure, and `config show daemon.socket --explain` resolved the 108-byte path
without a word.

**Issue 1, the bound and where it is checked, agreed.** Both of the daemon's
sockets fit 107 bytes: the socket's path at most 107, and its directory at most
107 − 1 − 6 = 100 bytes, so that the credential channel's socket fits beside
it. The two sockets are renamed, on the operator's word, `d.sock` and
`c.sock`, so that under `auto`, `<basedir>/socket/d.sock`, the bound is a
`basedir` of at most 93 bytes. The bound is a constant beside
`MaxControlPathRoot` and `MaxScratchDir`, the credential socket's name moving
to `osutil` as `AskpassSocketName` lives there. A socket past it is
`daemon_socket_too_long` (config, exit 2), naming the socket that does not
fit, its length, and the bound, as `tempdir_too_long` reads. It is refused in
`osutil.DaemonSocket`, the one resolver every caller takes: `run` and `crun`
before the probe and the launch, `daemon start`, `status`, `stop`, `restart`,
and `serve`, `job`, `follow`, `inspect`, and `config show --explain` on its
`resolved:` line. `ResolveDaemonRuntime` resolves the socket before the state
tree, so the refusal makes nothing. `daemon.socket`'s registry text and
`ERROR-CODES.md` state the bound. *Not taken:* the check at the daemon's start
alone (`status` and `stop` cannot reach a socket too long either; one
resolver, one answer); the check in `daemon serve` alone (the client still
waits out the start); an abstract socket (no 0600 file, the token its only
guard, as chapter 40 held).

**Issue 2, `auto` under a long `basedir`, agreed.** Under `auto`, a `basedir`
over 93 bytes is `daemon_socket_too_long`, with no fallback: the message names
`basedir` as the cause and its remedies, a shorter `basedir` or an explicit
`daemon.socket`; an explicit path's refusal names a shorter `daemon.socket`.
*Not taken:* a chain like the scratch's (under `auto` the socket is the
`basedir`'s daemon, "another `basedir` reaches or starts another daemon", and
a shorter place passed to would be shared by every long `basedir`; the scratch
has no such identity); `basedir` itself bounded at 93 (a long `basedir` with a
short explicit socket works, and so do native jobs under it). The control-path
root's `auto`, `<basedir>/socket/ssh`, bounds `basedir` at 62 for the system
transport, at planning, unchanged. *Not handled, on the operator's word:* a
daemon of an earlier release still running on an upgraded host, listening on
the old name while the new client starts another; no production host runs
one.

**Issue 3, the socket directory, agreed.** An explicit `daemon.socket` let the
operator name the file while the daemon put the credential channel's socket
beside it under a fixed name. On the lab build, `daemon.socket` naming that
name failed after the wait with `bind: address already in use`, and of two
daemons with explicit sockets in one directory the second failed after the
wait, `daemon_already_running` at the first's credential socket.
`daemon.socket` is replaced by `daemon.sockets`, the daemon's socket
directory, as `scoreboards` is a directory: `auto` is `<basedir>/socket`, an
explicit path a private directory, and the daemon binds `d.sock` and `c.sock`
in it, both names fixed. Two `basedir`s naming one directory reach one daemon,
as an explicit place already meant, the second client finding `d.sock` live.
Issue 1's bound becomes one number, the directory at most 100 bytes, the
path's own check gone; issue 2's stands, `basedir` at most 93 under `auto`,
past it `daemon_socket_too_long` naming `basedir` or a shorter
`daemon.sockets`. *Not taken:* the file key kept with `c.sock` refused as its
name (two daemons in one directory still meet on `c.sock`); the credential
socket's name derived from the daemon's, as `<name>.c` (no collision, but the
bound then hangs on the operator's name). *Found:* `removeStaleSocket` takes a
`uid` it never reads; the build removes it.

**Considered, not taken: `<basedir>/tmp` for the sockets.** The operator asked
whether the daemon's sockets and the control sockets should share
`<basedir>/tmp` with the scratch. It gains 3 bytes (`basedir` at most 96 for
the daemon, 65 for the control sockets) and one directory fewer, and no names
meet, each sweep matching its own. It was kept as `<basedir>/socket`: the
scratch's `auto` is a chain and the daemon's directory is not (issue 2), so the
two would share the place only where the chain stops there, not under the
site's scratch root nor under a `basedir` over 65; one directory would carry
two rules for a length too long, passed by and refused; and the sockets live as
long as the daemon in a directory whose name invites clearing, after which the
next client finds no `d.sock` and starts a second daemon on the `basedir`.

**Built.** `osutil.DaemonSockets` resolves `daemon.sockets`, beside
`DaemonSocketName` (`d.sock`), `CredentialSocketName` (`c.sock`, moved from the
daemon), and `MaxDaemonSocketDir`, 100; a longer directory is
`daemon_socket_too_long` (config, exit 2), its remedy under `auto` a `basedir`
of at most 93 or a shorter `daemon.sockets`, and for an explicit directory a
shorter `daemon.sockets`. `ResolveDaemonRuntime` resolves it before the state
tree. `daemon.socket` is refused as removed in v0.30.0, its hint naming
`daemon.sockets`; the configuration registry moves from 28 to 29, the
verifiers with it, and the K03 draft is re-pinned, the key and the
configuration digest alone moving. `removeStaleSocket`'s unread `uid` is gone.
`TestDaemonSocketsBounded` binds both names under a 100-byte directory, fails
to bind one byte more, and drives the resolver at the bound and one over,
explicit and under `auto`. The scripts take the new names; the lifecycle
replay gives the older daemon `daemon.socket` at the new client's `d.sock`, a
prior knowing only the file key.

**Executed.** On a lab build, every place under a short lab directory, the
same `run` as the evidence's:

| Case | Result |
|---|---|
| `basedir` 93, `auto` | ran, exit 0; `c.sock` and `d.sock` in `<basedir>/socket` |
| `basedir` 94 | exit 2 in 0.03 s, nothing made under the `basedir` |
| `basedir` 94: `daemon start`, `status`, `stop` | exit 2 each, the same text |
| explicit directory of 100 bytes, of 101 | ran, exit 0; exit 2, the directory not made |
| `--set daemon.socket=…` | exit 2, `config_key_removed` |
| two `basedir`s naming one directory | the second's run reached the first's daemon at once, its job under its own `basedir` |
| the lifecycle replay against the released v0.28.0 | pass, no host place made |

```text
daemon_socket_too_long: the daemon's socket directory /dev/shm/kd/xyy…yz/socket
is 101 bytes; the daemon binds d.sock and c.sock there, each path within 107
bytes, so the directory may be at most 100 bytes; daemon.sockets is auto,
<basedir>/socket: set basedir to a directory of at most 93 bytes, or
daemon.sockets to a shorter directory
$ karvi config show daemon.sockets --explain    # the same basedir
resolved:   error: daemon_socket_too_long: the daemon's socket directory …
$ karvi --set 'daemon.socket="/dev/shm/kd/sd/d.sock"' daemon status
config_key_removed: removed in v0.30.0; daemon.sockets names the daemon's
socket directory, where it binds d.sock and c.sock for daemon.socket at
--set[10]
```

`go test ./...` passed, and the socket packages under a 25- and a 145-byte
`TMPDIR`. The evidence is kept beside the tree
(`release-design-evidence/daemon-socket-length-2026-10-10`).

**Closed.** The full battery passed on a lab build of `0bda08d`, leaving no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. The ROADMAP's Next is empty; the
operator chooses the next item from Later.

## 50. One example configuration (2026-10-10)

A Later item the operator chose: `configs/example.toml`, which the package
installs under `/usr/share/doc/karvi/configs/` and `config generate`'s output
names, and `examples/config.toml`, the curated site configuration, are two
examples of one thing ([chapter
42](#42-the-example-configurations-in-the-package-2026-10-08)).

**What it gains.** One example configuration to keep current, where two
already disagree in what a reader would copy. It waits on nothing.

**The evidence.** A lab build of `906f438`, every place under a short lab
directory, from the tree's root. Both files pass `config validate`; their
effective configurations differ in nearly everything a site sets:

| | `configs/example.toml` | `examples/config.toml` |
|---|---|---|
| transports, `run`, `login`, `command` | `system`, default, default, under a comment on "the bundled preview executable" and "an official native build" | `native`, `system`, `native` |
| the policy's sequence | `["operator-env"]` | `["site-creds", "operator-env"]` |
| the backends | env, user `.cloginrc`, shared `.cloginrc` | csv, user `.cloginrc`, env |
| `audit` | journald not required, `audit.file` set | the default |
| `dispatch.default` | `serial`, the default | `parallel` |
| only here | session-init and its map, `[crun]`, `[platform-resolution]`, `crun-filters`; commented, `[ssh-algorithms-profile]` and its map, `[platform.generic]` | `ssh.host-key-policy`, `[display]`, `[output]` |

The README's dry run, `run --dry-run --tf examples/targets.txt --cf
examples/commands.txt` with `NETUSER` and `NETPASS` set, exits 6 under
`configs/example.toml`, `credkeyref_unresolved`: `examples/inventory.csv` pins
`core-01` to `break-glass`, and the file has no csv backend to answer. Under
`examples/config.toml`, with its credential file copied into the lab at 0600,
the four targets plan, exit 0.

**Issue 1, which survives, agreed.** `examples/config.toml` is karvi's one
example configuration, its name and place kept; `configs/example.toml` is
archived and removed, its content merged into it, and `configs/` keeps the
generated reference and the development overlay. It is the file its set is
built around (the README, the inventory, and the `cloginrc` name it), it plans
that set where the other cannot, it is packaged with the set under
`/usr/share/doc/karvi/examples/`, and its comments explain each line for a
site. *Not taken:* `configs/example.toml` keeping its name (`configs/` holds
reference material, and the inventory, credentials, and targets it would name
are in `examples/`); both kept, one pointing at the other (two to keep current,
already apart); a new name such as `examples/site.toml` (every pointer moves for
nothing).

**Issue 2, what moves in, agreed.** In the one example a section is active
where its value is karvi's default or the example set needs it, and commented
where it is a shape a site adds; what is stale, or held by a guide, is dropped.
`[platform-resolution]` and `[crun]` come in active, their values karvi's
defaults key by key. Commented: the shared `.cloginrc` backend with its scope's
rules; `c9300`'s `crun-filters` (an array replaces the built-in list whole);
`[platform.generic]`'s start statements; session-init, as a real use, an
`iosxe-wide` profile mapped to `cisco_iosxe` and a catch-all of no commands, in
place of the active `default` of none that only filled the map's catch-all;
`[ssh-algorithms-profile]` and its map beside `[ssh]`; and `[audit]` without
journald, at the end. Dropped: `[ssh.run] transport = "system"` and its stale
comment, and the credential CSV's long comment with its commented backends
(`docs/CREDENTIAL-CSV.md` holds the rules). The draft, 206 lines, validated
with `examples/config.toml`'s own digest, `config show` equal line for line;
the README's dry run planned its four targets; and with every commented block
made active the file validated too. *Not taken:* everything active (a copied
example would send `terminal width 511` to every IOS XE device, replace the
alias's drop list, and turn journald off); everything commented, the defaults
too (the file shows defaults as active tables, `[dispatch]` and `[output]`);
the CSV's rules kept in the file (a second copy of the guide).

**Issue 3, the pointers, agreed.** Every pointer names `examples/config.toml`,
which resolves from the source root and from `/usr/share/doc/karvi` alike:
`reference.toml`'s two lines (from `render.go`), `config generate`'s starter,
COLLECTION's list of related material, and CREDENTIAL-CSV's opening, which names
the example's backend and `examples/credentials.csv`, the file. The package
stops installing `configs/example.toml`, and `check-deb.sh` compares
`development.toml` alone; `verify-shipped.sh` validates the one example, and the
plan's round-trip test loads it (run in a copy of the tree with the merged
draft: it passed; the session-init tables it loses are carried by the daemon's
and the renderer's own session-init tests). The README's row names the commented
shapes. *Not taken:* a link at `/usr/share/doc/karvi/configs/example.toml` to
the survivor (a second name for a path nothing names); `reference.toml`'s lines
left general (naming the file is plainer, and it resolves).

**Built.** `configs/example.toml` was archived
(`~/karvi/backup/archive-2026-10-10`: a mirror at `906f438` and the file) and
removed; `examples/config.toml` is the merged draft. `render.go` (and the
regenerated `reference.toml`), `config generate`'s starter, COLLECTION,
CREDENTIAL-CSV, `verify-shipped.sh`, the round-trip test, the debian rules,
and `check-deb.sh` name the one example; the README's row names its commented
shapes; FILES' table of the package, DESIGN, and the CHANGELOG say so, and the
ROADMAP's item is gone. *Found in the build:* the HTML site carries no example
file, so a relative link to `../examples/config.toml` names no file of the site
(`TestTreeConverts` failed three); no document links to a file that is not a
document, and COLLECTION's and CREDENTIAL-CSV's pointers are code spans, as the
old one was.

**Executed.** `make deb` in a copy of the tree with its own `make build`:
`check-deb` passed, and `/usr/share/doc/karvi/configs/` holds `development.toml`
and the reference link, `examples/` the set, `config.toml` plain. From the
extracted package's `usr/share/doc/karvi`, the packaged `karvi config validate
examples/config.toml` passed and `config show --explain` resolved its inventory
to `…/usr/share/doc/karvi/examples/inventory.csv`; the packaged `reference.toml`
and `config generate --minimal` name `examples/config.toml`.

**Closed.** `go test ./...` passed, and the full battery on a lab build of the
tree, leaving no `/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. The evidence is
kept beside the tree (`release-design-evidence/one-example-config-2026-10-10`).

## 51. Every invocation says its configuration's warnings (2026-10-10)

A Later item the operator chose: the load's two warnings ("optional include
missing", "ignored unknown environment variable") are printed by a `run` or
`command` and only counted by `config validate`, the rest saying nothing
([chapter 47](#47-a-job-under-its-clients-configuration-2026-10-08), S2.3).

**What it gains.** An operator learns of a missing optional include, or of a
`KARVI__` variable karvi ignores, from whatever command they run, where today
only a job says it; a misspelled override is a value the operator believes set
and is not. It waits on nothing.

**The evidence.** A lab build of `9626937`, every place under a short lab
directory, a configuration holding `@include?` of an absent file and `[config]
reject-unknown-env = false`, and `KARVI__NOPE=1` in the environment; the
target this host's OpenSSH over `native`. The `warning:` lines each invocation
wrote:

| Invocation | Said |
|---|---|
| `run`, through a daemon or `--no-daemon`, `--quiet` or `--format json` too; `run --exercise`, `--detach`; `command`; `crun` | both, on standard error |
| `stream` | both for each job it executes, four lines for two `--go` |
| `run --dry-run`, either path | nothing |
| `login` (`system`, under `script(1)`) | nothing |
| `config show`, `show --explain`, `colors` | nothing |
| `config validate` | `warnings: 2`, counted |
| `job follow`, `job cancel`, `watch` | nothing |
| `daemon start`, `status`, `stop`, `restart` | nothing |
| the daemon's own load, `serve` under the same configuration and environment | nothing; `daemon.log` holds no `WARN` line |

An invocation may load its configuration more than once (counted as the opens
of the configuration file under `strace -f`): `config show`, `command`, and
`run --no-daemon` once; a `run` through a daemon, `run --dry-run`, and `job
follow` three times; `crun` and `run --tf` four. The two printers sit at one
load each, the in-process job's and the daemon path's client in
`draftClient`.

**Issue 1, who says them and how often, agreed.** The warnings are said at the
load, by one function, once per process. The command line hands its standard
error to the process's reporter at `Main`; `prepareConfig` and the command
line's own loads (`config show`, `validate`, `colors`, `watch`) give it their
snapshot, and it writes `warning: …` for each warning it has not yet written in
the process. A `run` through a daemon, three loads, says each once; a `stream`
says each at its first job and not again, and a warning first raised at a later
job's load is said then. The in-process job's loop (`jobexec/activity.go`) and
`draftClient`'s `loadWarnings` are removed. Two loads say nothing: `--help`'s,
which only chooses the help's colours, and tab completion's, whose output is the
shell's and whose standard error would land in the operator's command line.
*Not taken:* one load per invocation, its snapshot passed down (it moves every
caller of `prepareConfig` for a gain this item does not need; a ROADMAP item of
its own); printing at each load (a `run` through a daemon would say each
warning three times); one print per command placed by hand (today's pattern,
which left ten commands silent).

**Issue 2, `--quiet`, `config validate`, and the machine formats, agreed.** A
load's warnings are `warning: …` lines on standard error in every invocation,
whatever the format and under `--quiet` too, and they change no exit status, as
the host-key warnings are said under `--quiet` ([`docs/DESIGN.md`, section
6](DESIGN.md#6-host-keys-and-ssh-algorithms)). `config validate` says the lines
through issue 1's reporter and keeps its report on standard output as it is,
`warnings: N` in text and the array in JSON: standard output is the validation's
result, which a script reads, and the count matches the lines said beside it.
*Not taken:* `--quiet` suppressing them (an override karvi ignores is what a
quiet script most needs to hear); a machine format carrying them in its document
(a new kind of line in `run --format json`'s stream for a value of the load, not
of the job); `config validate`'s count replaced by the lines on standard output
(a result scripts read changed, and the lines said twice).

**Issue 3, the daemon's own load, agreed.** `daemon serve` is launched with the
client's `--config` and `--set` and every `KARVI__` variable, so its one load
raises the client's warnings; its standard output and error are
`logs/daemon.log`, `slog` text lines, or the journal of a service unit that
runs it in the foreground. Serve writes its load's warnings into its log once,
at its start, one line each, `level=WARN msg="configuration warning"
warning="optional include missing: …"`, through issue 1's reporter with the
logger as its sink. A daemon a client launched has them said twice, on the
operator's terminal by the client's load and in the log by its own, two
readers of two loads; a daemon a unit started has no client, and the log is
the one place they are said; `daemon restart` starts a serve that logs them
again. The job the daemon runs takes its configuration from the plan's block,
which has none. *Not taken:* plain `warning: …` lines in `daemon.log` (the one
line not in `slog`'s form, missed by a reader filtering on `level=WARN`); the
two warnings given registered codes, carried as `code=` as the other `WARN`
lines are (the client's lines carry none either, a question for both sides);
serve silent since its client said them (a daemon a unit started has no
client).

**Issue 4, the recorded login's two processes, agreed.** A `login --record` is
two processes: the wrapper, which loads the configuration twice and runs
`script(1)`, and the child under it, which loads it twice more (four opens of
the configuration file under `strace -f`). Under issue 1's rule each would say
the warnings, twice for one command. The wrapper says them, and the child,
marked by the variable the wrapper sets for it, mutes the reporter: the
wrapper's load is the invocation's first, on the operator's terminal before
`script(1)` holds it raw, and a wrapper that refuses afterwards (a
`transcript.format` the operator meant to override with a misspelled
`KARVI__…`) says them beside its refusal, where the child never runs. The
session's own warnings (the platform's fallback, the host-key lines) stay the
child's, as the wrapper leaves them today. *Not taken:* the child saying them
and the wrapper muted (lost whenever the wrapper refuses before the child);
both saying them.

**Built.** `app.LoadWarnings` is the reporter: made in `Main` with the client's
sink, a `warning: …` line on standard error, and carried in the global options
and `CommonOptions` (never serialized), it says each warning of a snapshot not
yet said. `prepareConfig` gives it every load of the activities, `job`, and
`daemon`; `config show`, `validate`, `colors`, and `watch` give it theirs. The
in-process job's loop and `draftClient`'s `loadWarnings` are gone. `Main` makes
none for a login run under the recorder's variable; `daemon serve` makes its
own with its logger as the sink. `TestLoadWarningsSaidOncePerInvocation`,
`TestLoadWarningsRecordedLogin`, and `TestLoadWarningsDaemonServeLog` hold the
rule through `Main` (each failed on the tree before the build, said nothing);
`TestLoadWarningsSayEachOnce` holds the reporter's.

**Executed.** The evidence's invocations on a lab build of the tree, the same
configuration and variable:

| Invocation | Said |
|---|---|
| every `config`, `run`, `command`, `crun`, `job`, `daemon`, `watch`, and `login` invocation of the evidence | both, once each, on standard error; none on standard output |
| `stream`, two jobs | both, once |
| `login --record` under `script(1)` | both, once, by the wrapper |
| `version`, `--help`, `config generate` | nothing |
| `daemon.log` after `daemon start` and `daemon restart` | two `configuration warning` lines at each start |

```text
$ KARVI__NOPE=1 karvi --config warn.toml config show basedir
warning: optional include missing: /dev/shm/kw/warn.toml:1 -> /dev/shm/kw/absent.toml
warning: ignored unknown environment variable KARVI__NOPE
key:        basedir
…
$ head -2 base/logs/daemon.log
time=… level=WARN msg="configuration warning" warning="optional include missing: /dev/shm/kw/warn.toml:1 -> /dev/shm/kw/absent.toml"
time=… level=WARN msg="configuration warning" warning="ignored unknown environment variable KARVI__NOPE"
```

DESIGN's section 15 states the rule, OPERATIONS shows the daemon's line, and
the ROADMAP's item is gone. The evidence is kept beside the tree
(`release-design-evidence/load-warnings-2026-10-10`).

**Closed.** `go test ./...` passed, and the full battery on a lab build of the
tree, leaving no `/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. The ROADMAP's
Next is empty; the operator chooses the next item from Later.

## 52. One read of the configuration per invocation (2026-10-10)

The ROADMAP's Next item, the operator's request: an invocation may load its
configuration more than once, each load reading the files and the environment
again ([chapter
51](#51-every-invocation-says-its-configurations-warnings-2026-10-10)).

**The evidence.** A lab build of `94c94f5`, every place under a short lab
directory, a configuration holding `[dispatch] parallel-workers = 4`; the
target this host's OpenSSH over `native`. The loads of each invocation, counted
as the opens of the configuration file under `strace -f`, the daemon started
outside the trace:

| Loads | Invocation |
|---|---|
| 1 | `config show`, `config validate`, `command`, `run --no-daemon`, `daemon status`, `daemon stop`, `job cancel`, `watch` |
| 2 | `crun --no-daemon`, `run --no-daemon --tf`, `run --dry-run --no-daemon` |
| 3 | `run`, `run --detach`, `run --dry-run`, `job follow`; `daemon restart`, two in the client and one in the serve it starts |
| 4 | `crun`, `run --tf` |
| 1 per job | `stream` |

A `crun`'s hook is read by a load after its job has ended. The configuration
names `hookA.sh` as `crun.after` and is rewritten to name `hookB.sh` one second
into a job of `sleep 3; echo x`; on either path:

```text
$ cat hook.log
hook B ran
```

and the audit holds two configurations for the one invocation:

| Event | `policy.config_digest` |
|---|---|
| `run.started`, `run.completed` (and the job's manifest) | `ba23d86c…` |
| `crun.after.succeeded`, its `path` `hookB.sh` | `0a8969fc…` |

One load (`configload.Load` under a benchmark in a copy of the tree) costs 11.8
ms and 16.5 MB of allocation. 98% of the allocation and about half the time is
`configschema.Lookup`, which copied the whole registry, 174 rows, for each key
it looked up, and the loader looks up each key at least twice.

**What it gains.** A `crun`'s hook is the one its job's configuration names, and
every record and audit event of an invocation carries one configuration. The
invocation's configuration is one snapshot read with all of its options, where
the `--tf` load takes the run's options without the run's own keys and the
launcher's load the global options alone (no effect found, and nothing holding
it). And the loads' cost, which lies in the registry's lookup more than in the
reading. It waits on nothing.

**Two sections, agreed.** A, the registry finds a key through an index; B, the
command line loads the configuration once and hands the snapshot to every stage,
the hook taking the job's. *Not taken:* the hook alone given the run's snapshot
(it mends the defect and keeps the habit that made it, each stage loading for
itself).

**Section A, the registry's lookup through an index, agreed.** The registry
finds a fixed key through one map from path to row, built from `Entries()` at
the first lookup and only read after. `Lookup` returns the row `Entries()` gives
the key, its enum values and words its own as before, so a caller altering them
alters nothing else; `Place` takes the fixed row from the same index. The
registry's data, its version (29), the schema artifact, and every generated
document are unchanged. *Not taken:* the index's rows returned without the
copies (no allocation, and a caller's change to a slice reaching every later
lookup); an index built at the package's start (built by `version` and
completion too, which look up nothing); an index for the whole-registry walks
(`validateRanges`, `EnvironmentIndex`, the render), each once per load and 3 to
4% of one.

**Built.** `configschema/registry.go`: `entryIndex`, a `sync.OnceValue`, behind
`Lookup` and `Place`. `TestLookupThroughIndex` holds the rule: every row looked
up equal to its `Entries()` row, an altered row's slices not reaching the next
lookup, and at most two allocations for a lookup of any key (43 on the tree
before the build).

**Executed.** A lab build of the tree beside one of `94c94f5`; CPU (user and
system) per run, the mean of twenty:

| | `94c94f5` | the tree |
|---|---|---|
| one load (the benchmark) | 11.8 ms, 16.5 MB, 16,934 allocations | 0.91 ms, 301 KB, 1,218 allocations |
| `version`, the process alone | 10.3 ms | 9.9 ms |
| `config show basedir`, one load | 34.5 ms | 12.0 ms |
| `run --dry-run --no-daemon`, two loads | 58.8 ms | 14.6 ms |

`config validate`, `config show`, and `config show --explain` print the same
bytes from both builds. The evidence is kept beside the tree
(`release-design-evidence/one-read-2026-10-10`).

**Section B, one read per invocation.** Its issues, one at a time: what one
invocation is and where its read sits; the shape every caller of
`prepareConfig` takes in place of the options it loads from; the options that
set a key for one invocation; the hook; at the operator's word, the colour of a
warning line; and, found in the build, the dry run's timing of the read.

**Issue 1, what one invocation is and where its read sits, agreed.** On the lab
build of `94c94f5`, a configuration holding an unknown key, a `--tf` decides
which refusal an invocation gives:

| Invocation under the broken configuration | Refusal |
|---|---|
| `run --dry-run --exercise …` | `run_mode_conflict`, exit 4 |
| the same with `--tf t.txt` | `config_unknown_key`, exit 2 |
| `run --cf absent.txt`, and `command` alike | `commands_file_unreadable`, exit 4 |
| the same with `--tf t.txt` | `config_unknown_key`, exit 2 |
| `run --cmd 'echo x' --blind --timeout 5s` | `timeout_with_blind`, exit 4 |
| the same with `--tf t.txt` | `config_unknown_key`, exit 2 |
| `job follow not-an-id` | `config_unknown_key`, exit 2 |

Under a good configuration, `job cancel not-an-id` says `daemon_unreachable`
(110) with no daemon and `job_request_malformed` (112) with one. A `stream`
reads every line under the broken configuration and refuses at each `--go`, the
same line twice for two jobs, exit 2; and its configuration edited between two
jobs (`parallel-workers` 4, then 8) gives the second job the edit, two digests
(`d9e00405…`, `951ad492…`) in one stream. The target files take the
configuration for two keys alone, `targets.empty-source` (what a source yielding
no names means) and `targets.recursion-max-depth` (how deep `--tfr` walks),
under one load for any number of `--tf` and `--tfr`; a `--target` reads nothing.

Each process an invocation starts reads its configuration once, the files, the
environment, and all of the invocation's options together, and every stage of
the process takes that snapshot. A `stream` reads it once as it starts, before
its first line, and every job it executes takes that read with the job's own
option lines over it (issue 3); an edit reaches the next stream, not the next
job, the operator ending the stream and starting another, and a stream whose
configuration does not load is refused once at its start, exit 2, before a line
is read. A recorded login's wrapper and its child read once each, two reads for
the command where they made four: the child's audit is the login's one record of
a digest, and the wrapper's read places the transcript. `daemon serve` reads
once at its start, an invocation of its own; a job through a daemon runs under
its client's read, carried in the plan ([chapter
47](#47-a-job-under-its-clients-configuration-2026-10-08)), and a `crun`'s hook
under the same read; `--help` and completion keep their one read each. The read
sits after every refusal that needs no configuration (the options' forms and
conflicts, the commands file and its declarations, a job ID's form) and before
the first thing that needs it: the target files and every stage. A mistake on
the command line is said before one in the configuration, with `--tf` or
without, and `job follow` and `job cancel` refuse a malformed ID with
`job_request_malformed` (112), a daemon running or not. A stream's option to
read the configuration again, which the operator may add later, is outside this
item. *Not taken:* one read per job in a stream (today's: one invocation under
two configurations); a stream's read at its first `--go` (its moment hanging on
when the operator sends, a broken configuration found after a draft is
composed); the recorded login's wrapper handing its read to the child (a channel
between two processes for a window of milliseconds, where only the child records
a digest); the read where each command's first load sits today (a `--tf` run's
configuration refusal still before its command line's); one read in `Main`
before every command's own checks (one place in the code, and every mistake on
the command line said after one in the configuration); a `--tf` file read
before the configuration and judged after it (`--tfr` needs its depth to walk,
so one kind of input in two places).

**Issue 2, the shape, agreed.** `prepareConfig(common)` is called at thirteen
places in eight files, and through `ResolveDaemonRuntime`, each making the
snapshot and the operator again from `CommonOptions`' `ConfigRoots`, `Sets`,
and `ConfigFlags`; `jobexec.Request`, `daemon.Server`, and `DaemonRuntime`
already carry the pair, `Config` and `Operator`. A `run` resolves the daemon's
runtime and `ensureDaemon` resolves it again from the global options alone, and
`job follow` and `job cancel --follow` resolve it once more in the follow.
Nothing serializes the options types, so their `json` tags are unread, and two
comments say they cross to the daemon, which receives the plan. A configuration
failure's line is the same on every path but `run --dry-run`'s, which says
`config_unknown_key: client planning: unknown configuration key …`.

`CommonOptions` carries the read, `Config` and `Operator`, in place of the
three fields it was read from, beside `Quiet`, `Debug`, and `DebugShowSecret`;
every function keeps its signature and takes `common.Config` and
`common.Operator` where it called `prepareConfig`, and `prepareConfig` and
`LoadConfig` go. One function makes the read, `app.ReadConfig`, doing what
`prepareConfig` did (the operator from the password database, the load, its
warnings said, the transports checked, a failure coded `config_load_failed`,
exit 2, or 3 for a lock violation), called by the command line at issue 1's
place. The daemon's runtime is resolved once per invocation from the read, and
`ensureDaemon`, `FollowJobRendering`, and `FollowJobToTerminal` take it
resolved; the daemon is launched with the global options alone, as it is. The
read takes the warnings' sink (the client's `warning:` lines, `daemon serve`'s
logger, none for a recorded login's child); the reporter's memory of what it
said goes, with its lock, `CommonOptions.Warnings`, and its own test, and
chapter 51's rule holds by the one read. Its tests through `Main` stay and hold
the one read too, since a second read in a process would say each warning
twice; the build adds `job follow` of a finished job's folder, three reads
today and no daemon needed. The tags go, and the comments say what the types
are, the invocation's options and its read, used in this process. `run
--dry-run`'s failure loses `client planning:`, as every other path reads.
*Not taken:* `cfg` and `operator` as parameters beside `CommonOptions` (the
pair in every signature `CommonOptions` already reaches); a type for the read
beside `CommonOptions` (two values passed together wherever one goes); the
three fields kept beside the read (a caller could read again, the habit this
item ends); the reporter's memory kept as a safeguard (it hides the second
read the warning lines show).

**Issue 3, the options that set a key for one invocation, agreed.** The global
options `--timezone`, `--ansi`, and `--ipv4` or `--ipv6` (these two after the
command word too), and the command's `--ssh-host-key-policy`,
`--ssh-known-hosts-file`, `--order`, the nine dispatch options, `--ping` or
`--noping`, `--blind-wait`, `--nof` or `--of[=PATH]`,
`--continue-device-on-error`, `--cd` and `--fs`, and the `crun` word, each set
a key. They are a layer of their own, after the files and the environment and
before `--set`, refused by a lock in the global file naming the option
(`config_lock_violation`, exit 3):

```text
$ karvi run --dry-run --order sorted …
dispatch: serial width=1 order=sorted
$ karvi --set dispatch.order="shuffle" run --dry-run --order sorted …
dispatch: serial width=1 order=shuffle
```

They are gathered in two steps, the global options and those through `--ping`
by `inv.common()`, the rest by `run` and `command` after `targetInputs`' load. A
stream's option lines are each job's: two `--dry-run` jobs, the first given
`--order sorted --dispatch parallel --workers 2`, say `dispatch: parallel
width=2 order=sorted` and then `dispatch: serial width=1 order=default`. A load
takes the built-in defaults, the files with their includes and locks, and the
environment, where its two warnings arise, then the options, `--set`, the
macros, the validation, the places, and the digest.

The options keep their meaning: the read's options layer, between the
environment and `--set`, refused by a lock naming the option, each its own
source; precedence, wording, and codes are unchanged. All of an invocation's
key-setting options are gathered in one place before its read, so the one
snapshot holds every one of them. `configload` loads in two steps: the reading
(the defaults, the files with their includes and locks, the environment, the
warnings arising there) and the snapshot made from a reading with an options
layer and `--set` (the macros, the validation, the places, the digest). A
one-shot invocation does both once, in `app.ReadConfig`. A stream reads once at
its start and makes its own snapshot there from its global options, refused
there when the configuration does not load or validate (issue 1); each job's
snapshot is made from the same reading with the job's option lines and the
stream's `--set`, no file or variable read again, its digest that of a `run`
with those options. A job whose option a lock refuses is refused, exit 3, and
the stream goes on, as it does; a snapshot raises no warnings, so a stream says
them once, at its reading. Found while reading: `Snapshot.LoadedAt`, written at
every load and read by nothing, and `Snapshot.EffectiveCPU`, neither written
nor read, are removed. *Not taken:* the options applied over a finished
snapshot as a change (the lock check, `--set`'s precedence, the macros, the
validation, and the digest each done a second way); a stream's job reading the
files again for its options (issue 1's one read); a stream's key-setting lines
refused, or taken once for the whole stream (a stream line is a `run` option,
and a job's `--order` or `--workers` its own); the options turned into fields
the stages read beside the configuration (the plan's configuration block
carries them to the daemon as keys, and the lock and the sources would lose
them).

**Issue 4, the hook, agreed.** `RunCollectionHook` loads the configuration again
after the job has ended for `crun.after`, `crun.after-timeout`, and the audit's
place, after `ExecuteRunLocal` and after `RunViaDaemon` alike: the evidence's
edit ran `hookB.sh`, its event carrying `0a8969fc…` beside the job's
`ba23d86c…`. In-process the job runs under the client's snapshot; through a
daemon the plan carries its values and the daemon makes the snapshot with
`FromValues`, and the digest, from `CanonicalJSON`, covers the keys and values
alone, so both paths' manifests carried `ba23d86c…` for one configuration. The
hook runs under the invocation's one read: `RunCollectionHook` takes the path,
the timeout, and the audit's place from `common.Config` and `common.Operator`,
the snapshot the job was planned under, so the hook is the one the job's
configuration names and its event carries the digest of the job's manifest and
`run.*` events, on either path; an edit during the job reaches the next
invocation. The hook's own load failure, the warning `crun_after_failed: the
configuration could not be loaded for crun.after: …`, has no load left to fail
and goes; `crun_after_failed` keeps its other causes, and ERROR-CODES, which
names only those, is unchanged. A detached `crun`, a `run` given `--cd`, and a
stream's job run no hook, as they do. *Not taken:* the hook reading the
configuration again at its end (today's; an edit during the job changes the
hook); the hook's path and timeout carried in the plan or the summary for the
client to read back (the client holds the read the plan was made from, and the
daemon never runs the hook).

**Issue 5, a warning line in the warning colour, agreed.** The operator's word:
a warning on the terminal takes the warning colour when colour is not off. A run
at a terminal under `script(1)`, both load warnings raised and
`--ssh-host-key-policy insecure`, its standard error under `cat -v`:

```text
warning: optional include missing: /dev/shm/k1/warn.toml:1 -> /dev/shm/k1/absent.toml
warning: ignored unknown environment variable KARVI__NOPE
^[[1;38;5;208m! ssh host-key policy insecure: unknown and changed keys accepted;^[[0m
^[[1;38;5;208m!  connecting to devices with wrong keys and MITM attacks allowed^[[0m
```

The `!` lines take the warning role's colour, bold; the `warning:` lines are
plain, and under `display.color=never` all four are. About twenty places write a
plain `warning: …` line: `app.warning` and its callers, `targetInputs`, the
recorded login's wrapper, the in-process job in `jobexec`, and
`AdmissionWarningLines`.

Every `warning: …` line on the operator's standard error takes the `warning`
role's colour (`display.colors.warning`), the whole line and bold as the `!`
lines, when colour is on by the display's one rule: `display.color` `auto` at a
terminal unless `NO_COLOR` is set, `always` anywhere, `never` and a `nocolor`
theme nowhere. Under `auto` a pipe or a file takes the plain line, and the words
never change, so `2>&1 | grep warning:` reads as before. One function writes a
warning line, taking the stream and the invocation's read, in place of
`app.warning`, the command line's and `jobexec`'s own `warning:` writers, and
`AdmissionWarningLines`' plain line; a load's warnings take the colour of the
snapshot they came from, and a load that fails says none, as it does. The `!`
lines, `daemon serve`'s log lines (`slog` text, never coloured), and `--quiet`'s
keeping of warnings are unchanged; a recorded login's child writes through the
descriptor to the wrapper's terminal and takes that terminal's colour. A test
through `Main` holds the rule: the warning escape on each line under
`display.color=always`, none under `never` or under `auto` off a terminal.
*Not taken:* the word `warning:` alone coloured (the `!` lines colour the line);
the load's warnings alone coloured (one kind of line in two looks); the colour
decided by `output.ansi` (it governs the escapes of device output, and the `!`
lines do not read it).

**Issue 6, the dry run's timing of the read, agreed.** Found in the build: the
plan report times each client stage, and `run --dry-run --no-daemon --format
json` on the lab build of `94c94f5` says `"client_config_ns": 16113100,
"client_inventory_ns": 188055, "client_dns_ns": 1097872, "client_credential_ns":
366476, …, "total_ns": 39491822`. `client_config_ns` times the load in
`draftClient`, and `total_ns` runs from `InspectRun`'s start, which took both of
the dry run's loads; the schema requires the field, an integer or null, null
saying the stage did not run. With the read in the command line before
`InspectRun`, the first would time nothing and the second leave the read out.
The command line notes the time before its read and hands `InspectRun` that
start and the read's duration: `client_config_ns` is the read's own time, and
`total_ns` runs from the read's start, so it covers all the dry run did. The
plan report's schema and the field's meaning are unchanged, and the two values
reach the one call that reads them. *Not taken:* `client_config_ns` null (null
says the stage did not run, and the read ran); `client_config_ns` removed, the
plan report's schema 2 to 3 (the read is the client's time before its plan,
which the report would hide); the read's time carried in `CommonOptions` (every
stage carrying a value the dry run alone reads).

**Built.** Section B in four sections, each its own commit. S1 (`bdc1c25`):
`configload.Read` reads the defaults, the files with their includes and locks,
and the environment, and a `Reading`'s `Snapshot` makes a snapshot under an
invocation's options and `--set` on its own copy of the values; `Load` is the
two, and `Snapshot.LoadedAt` and `EffectiveCPU` are gone. S2 (`345573a`):
`app.ReadConfig`, and `CommonOptions` carrying `Config` and `Operator`;
`prepareConfig` and `LoadConfig` gone; the command line gathers every
key-setting option and reads once at issue 1's place, a job ID checked by
`app.CheckJobID` before it; the daemon's runtime resolved once and handed to
`ensureDaemon` and the follow; the hook under the read, its load-failure warning
gone; `InspectRun` given the read's timing (issue 6); the options types' tags
gone. S3 (`2933fe1`): `app.ReadConfigFiles` and a `ConfigReading`'s
`Snapshot`; a stream reads at its start and hands the reading to its jobs
through the global options; the reporter's memory, its lock, and its own test
gone, the read saying the warnings through a sink. S4 (`9607015`):
`jobexec.WriteWarning` and `WarningText` write every warning line; the writer
`RawTerminalLines` makes names the terminal it writes to, and `DisplayTerminal`
and `DisplayTerminalWidth` look through it, the operator's refinement at the
build, so a recorded login's child is its wrapper's terminal for colour and
width, the transcript the device's bytes as it was. The tests:
`TestReadingSnapshots`, `TestOneReadRefusalOrder`, `TestOneReadDryRunTiming`,
`TestCollectionHookUnderTheRead`, `TestOneReadStream`, `TestWarningLineColour`,
`TestWarningText`, and `TestDisplayTerminalSeesThroughAWriterNamingItsTerminal`;
chapter 51's tests through `Main`, a `job follow` of a finished folder added,
hold the one read. Each section's new tests failed on a tree without it.

**Executed.** The evidence's scripts on lab builds of `94c94f5` and of each
section:

| Invocation | `94c94f5` | the tree |
|---|---|---|
| loads: a `run` through a daemon, `run --dry-run`, `job follow` | 3 | 1 |
| loads: `crun`, `run --tf` | 4 | 1 |
| loads: a stream of two jobs | 2 | 1 |
| loads: `login --record`, the wrapper and the child | 2 and 2 | 1 and 1 |
| issue 1's rows with `--tf`, under a broken configuration | `config_unknown_key`, exit 2 | their usage refusal, exit 4 |
| `job cancel not-an-id`, no daemon | `daemon_unreachable`, 110 | `job_request_malformed`, 112 |
| `crun.after` edited during its job, either path | `hook B ran`, two digests | `hook A ran`, `ba23d86c…` in every event |
| a stream's configuration edited between two jobs | `parallel-workers` 4, then 8 | 4 and 4, one digest |
| a stream under a broken configuration | refused at each `--go` | refused once, before a line is read |
| the dry run's failure line | `client planning:` before the cause | the cause, as every path |
| a load's warning line at a terminal | plain | the warning colour, bold |
| a recorded login's `!` host-key line | plain | coloured, the transcript holding no escape |

The full battery passed on the lab builds of S2, S3, and S4, leaving no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. DESIGN's sections 12 and 15,
DISPLAY-CONFIGURATION, OPERATIONS, and the CHANGELOG state the rules, and the
ROADMAP's item is gone. The evidence is kept beside the tree
(`release-design-evidence/one-read-2026-10-10`).

**Closed.** `go test ./...` passed at every section and the full battery on a
lab build of the finished code (S5 changes documents alone). The ROADMAP's Next
is empty; the operator chooses the next item from Later.

## 53. A stream's restart (2026-10-10)

The ROADMAP's Next item 1, the operator's request: a stream directive,
`--restart`, that empties the draft, its commands and its targets, and starts
the stream again under the options its command line gave, the configuration
read again. A stream reads its configuration once, as it starts ([chapter
52](#52-one-read-of-the-configuration-per-invocation-2026-10-10)), where a
stream's option to read it again was left for the operator's word.

**The order.** The operator set the ROADMAP's Next as five items (`06d7881`):
this restart; a setting under which karvi defines no SSH algorithm lists; an
explicit `env:NAME` cell for the credential CSV; a credential helper
executable; build numbers in the version. The restart works in the code chapter
52 rebuilt, and gives a question the helper asks, when a stream runs it, a place
to answer: a stream's start, which a restart begins again. The setting touches
nothing else. The two credential items go together, the cell before the helper,
so that the cell's code for an unset variable is defined once and the helper's
values reach it later. The helper's first part is the Credentials item's one
environment-indirection helper, moved into it: the env, Redis, and Vault
backends read the process environment themselves, each with its own copy of the
rule `envindirect` holds for the CSV, and the `NET*` fallback reads it through
the credential input, so the helper's values need one lookup to reach every
reader. Build numbers go last, beside the next release: they alone change the
release tools, which only a release exercises whole. *Not taken:* build numbers
first (a lab build already carries its commit and its build time to the second,
and the release tools would change ahead of the release that tests them); the
helper before the cell (the cell's unset variable defined after an environment
the helper changes).

**The evidence.** A lab build of `06d7881`, every place under a short lab
directory, a configuration `c.toml` holding `[dispatch] parallel-workers = 4`;
the target this host's OpenSSH over `native`. A `--restart` line is no directive
today:

```text
$ printf -- '--no-daemon\n--restart\n--end\n' | karvi --config c.toml stream
stream line 2 dropped: cli_option_unknown: unknown option --restart in run
```

A stream whose configuration is edited to `parallel-workers = 8` between two
jobs, `--reset` and the draft typed again before the second, then a new stream
with the same draft:

| Job | `config_digest` | `parallel-workers` |
|---|---|---|
| the stream's first | `d9e00405…` | 4 |
| its second, after the edit and `--reset` | `d9e00405…` | 4 |
| a new stream's | `951ad492…` | 8 |

A stream's command line takes the global options alone (`--config`, `--set`,
`--quiet`, `--timezone`, `--ansi`, `--ipv4` or `--ipv6`). Its reading holds the
files with their includes and locks, the environment, `--set`, and the operator
from the password database, and each job's snapshot is made from that reading
with the global options' keys and the job's option lines.

**What it gains.** An edit to the configuration taken without leaving the
stream, where today the stream ends and another starts, its draft typed again.
A stream may then hold jobs under two configurations, but at a line the
operator typed, where chapter 52 refused one read per job, an invocation under
two configurations that no line marked. It waits on nothing: it builds on
chapter 52's reading, which the stream keeps and hands to its jobs.

**Its issues, one at a time:** what `--restart` does and where its read sits; a
reading that fails; what else starts again (the line count, the last exit, the
terminal's recalled lines, the opening line).

**Issue 1, what `--restart` does and where its read sits, agreed.** `--restart`
is a directive, a whole line, one dash or two as every directive, the word whole
(a prefix names nothing). It empties the draft, its commands and its targets, as
`--reset` does, and reads the configuration again as the stream read it at its
start: the files with their includes and locks, the environment, and the
operator from the password database, under the stream's command-line options
and `--set`, its snapshot validated. The new reading is every later job's, and
its warnings are said as at the start. A running process's environment does not
change, so a restart takes the files' edits. The read sits at the directive's
line, before the next line is read. A job through a daemon after the restart
runs under the new reading its plan carries ([chapter
47](#47-a-job-under-its-clients-configuration-2026-10-08)), the daemon's own
`daemon.*` values unchanged until the daemon itself restarts, as for a new
stream. *Not taken:* `--reset` reading again (a directive's meaning changed);
the draft kept across the read (the operator's rule: a restart is the stream as
it starts); the read at the next `--go` (chapter 52's reason for the read at the
start: a broken edit found after a draft is composed); the process executed
again with its own arguments (the lines a pipe's reader has buffered lost, and a
terminal's recalled lines); a prefix (`--re` names two directives).

**Issue 2, a reading that fails, agreed.** On the lab build, a stream's start
under a configuration that does not load, and a stream whose input fails after
a job:

```text
$ printf -- '--no-daemon\n--t 127.0.0.1\necho x\n--go\n' | karvi --config bad.toml stream
config_unknown_key: unknown configuration key for dispatch.parallel-workerz at /dev/shm/k1/bad.toml:2
exit 2
$ … a job (exit 0), then a line over the 1 MiB limit
stream_input_read_failed: stream line 7 is longer than the 1048576-byte limit
exit 1
```

A configuration that does not load refuses the stream before a line is read,
exit 2 (3 for a lock violation), and a stream that fails on its way ends with
the failure's exit, not the last job's. A `--restart` whose reading fails ends
the stream as its start would have refused it: the failure's code and exit, 2
or 3 for a lock violation, its line saying `stream line N:` before the cause as
a refused job's line does. No job runs under a configuration the operator did
not intend; at a terminal the draft is empty either way. *Not taken:* the stream
going on under the reading it had, the failure said (a piped stream's later
lines running jobs on devices under a configuration the operator meant to
replace, a line on standard error the only sign); the stream going on with no
reading, each `--go` refused until a restart reads (chapter 52's refusal at
every `--go` again).

**Found on the way, agreed: a type or enum error said twice.** The second
configuration of issue 2's evidence, and one with an unknown `dispatch.order`,
under `config validate`:

```text
config_type_error: dispatch.parallel-workers expects integer for dispatch.parallel-workers at /dev/shm/k1/bad2.toml:2: dispatch.parallel-workers expects integer
config_enum_value_invalid: dispatch.order must be one of default, sorted, name, shuffle, random for dispatch.order at /dev/shm/k1/bad3.toml:2: dispatch.order must be one of default, sorted, name, shuffle, random
```

`configschema.ValidateScalar` puts the key in its text, and the loader passes
that error as both the message and the cause of a configuration error, which
adds the key and the cause itself; the text has read so since the public tree
began (`010a963`). A failed restart says these lines, so this chapter's build
mends them. Each says its fault once, in the form of the other configuration
errors (`must be a string for KEY at SOURCE`): `config_type_error: must be an
integer for dispatch.parallel-workers at …/bad2.toml:2` and
`config_enum_value_invalid: must be one of default, sorted, name, shuffle,
random for dispatch.order at …/bad3.toml:2`. The codes and exits are unchanged.

**Issue 3, what else starts again, agreed.** On the lab build, a stream through
a pipe whose job fails, then `--reset`, a bad line, and `--end`; and one at a
terminal (`script(1)`) given `--t 127.0.0.1`, `--reset`, the up arrow twice,
Enter, and `--end`:

```text
dns_nxdomain: 1 of 1 targets failed address resolution: name:nosuchhost.invalid (…)
stream line 8 dropped: cli_option_unknown: unknown option --bogus in run
exit 7

stream: one run option (--target NAME) or one command per line; --go sends, --clear drops the commands, --reset clears, --end quits
--t 127.0.0.1
--reset
--reset^[[7D--t 127.0.0.1
--end
```

Through `--reset` the line count goes on, the last exit stays, and the up arrow
recalls the lines typed before it, the line editor's and outside the stream's
loop. A restart starts the draft and the reading again, and nothing else. The
line count goes on, a line's number its line in the input; the last exit stays,
the stream's exit the last executed job's, before the restart or after, since a
restart executes nothing; the recalled lines stay, the quickest way to compose
the draft again under the new reading. At a terminal the opening line is said
again, as at the start (not under `--quiet`, never on a pipe), after the new
reading's warnings, marking the boundary between the two readings. The stream's
help names the directive; the opening line's words are unchanged. *Not taken:*
the count from 1 again (a file's line named by a number not its own); the exit
to 0 again (a failure before a restart hidden from a script); the recalled
lines cleared (the draft's lines lost, and a hook into the editor); a line of
its own, `stream: restarted` (the opening line says the stream starts).

**Built.** `internal/cli/stream.go`: `--restart` among the directives;
`readStreamConfig`, the stream's read at its start and at each restart, a
restart's failure after its line; `streamLoop` takes the restart beside the
job's execution, empties the draft, and returns the failure's exit when the
reading fails; at a terminal the opening line is said again after a restart's
read. The stream's help and its man page, the README, OPERATIONS, and DESIGN
(the stream's directives, an entry for the restart, and section 15's one read)
name the directive. The found item: `configschema.ValidateScalar` says the fault
alone (`must be an integer`), `EnumValueError` loses its `Path`, which nothing
read after, and the loader passes no cause. The tests: `TestStreamLoopRestart`
(the draft emptied, one dash as two, `--restar` dropped, the restart named by
its line, the line count and the last exit through it, a failure's exit),
`TestStreamRestartReadsAgain` through `Main` (an edit taken, the warning said
at each read, a failure's line and exit), and `TestScalarFaultSaidOnce`; each
failed on the tree without the change.

**Executed.** A lab build of the tree, every place under the lab directory as
before. A job, `parallel-workers` edited to 8, `--restart`, the draft again, a
job; the same through the daemon; the configuration broken before the
`--restart`; and issue 3's failing job, `--restart` in place of `--reset`:

| Stream | Result |
|---|---|
| the edit, `--restart` | `d9e00405…` (4), then `951ad492…` (8) |
| the same through the daemon | `d9e00405…` (4), then `951ad492…` (8) |
| the configuration broken, `--restart` | `stream line 7: config_unknown_key: unknown configuration key for dispatch.parallel-workerz at /dev/shm/k1/c.toml:2`, exit 2, no later job |
| a failing job, `--restart`, a bad line | `stream line 8 dropped: …`, exit 7 |

At a terminal under a configuration whose optional include is missing, `--t
127.0.0.1`, `--restart`, the up arrow twice, Enter, `--end`, under `cat -v`:

```text
^[[1;38;5;208mwarning: optional include missing: /dev/shm/k1/w.toml:1 -> /dev/shm/k1/absent.toml^[[0m
stream: one run option (--target NAME) or one command per line; --go sends, --clear drops the commands, --reset clears, --end quits
--t 127.0.0.1
--restart
^[[1;38;5;208mwarning: optional include missing: /dev/shm/k1/w.toml:1 -> /dev/shm/k1/absent.toml^[[0m
stream: one run option (--target NAME) or one command per line; --go sends, --clear drops the commands, --reset clears, --end quits
--restart^[[9D--t 127.0.0.1
--end
```

Under `--quiet` the warning is said at each read and the opening line at
neither. `config validate` under issue 2's two configurations:

```text
config_type_error: must be an integer for dispatch.parallel-workers at /dev/shm/k1/bad2.toml:2
config_enum_value_invalid: must be one of default, sorted, name, shuffle, random for dispatch.order at /dev/shm/k1/bad3.toml:2
```

The full battery passed on the lab build, all 17 suites, leaving no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. The evidence is kept beside the
tree (`release-design-evidence/stream-restart-2026-10-10`).

**Closed.** `go test ./...` and the full battery passed on the finished code;
the ROADMAP's item is gone, and its Next is the setting under which karvi
defines no SSH algorithm lists.

## 54. The transports' own SSH algorithm lists (2026-10-10)

The ROADMAP's Next item 1: a setting under which karvi defines no SSH algorithm
lists, so both transports keep their own defaults.

**The evidence.** The lab build of chapter 53, the target this host's OpenSSH
10.2p1. karvi offers its four lists over both transports, `ssh-ed25519` first
for host keys, `mlkem768x25519-sha256` for key exchange,
`aes256-gcm@openssh.com` for ciphers, `hmac-sha2-512-etm@openssh.com` for MACs:
native's dial line drops what x/crypto v0.26.0 does not implement (the two
hybrid key exchanges, group 18, `aes256-cbc`), the system transport's generated
configuration (kept by a wrapper named as `ssh.transports.system`) drops what
`ssh -Q` does not name, and both narrow the host-key list to the stored
`ssh-ed25519`. Each transport's own defaults, OpenSSH's from `ssh -G -F none`
and x/crypto's from its source, each name through `sshalgorithms.Classify`:

| | OpenSSH 10.2p1 | x/crypto v0.26.0 |
|---|---|---|
| refused by karvi | certificate and `sk-` host-key algorithms; `umac-64-etm@openssh.com`, `umac-64@openssh.com` | certificate host-key algorithms, `ssh-dss`; `hmac-sha1-96` |
| allowed only in a profile | `aes128-gcm@openssh.com`, `aes128-ctr`, `aes192-ctr`; `umac-128-etm@openssh.com`, `umac-128@openssh.com` | `aes128-gcm@openssh.com`, `aes128-ctr`, `aes192-ctr` |
| unknown to karvi | `sntrup761x25519-sha512`, `hmac-sha1-etm@openssh.com` | none |
| first offered | the certificates, then `ssh-ed25519`; `mlkem768x25519-sha256`; `chacha20-poly1305@openssh.com`; `umac-64-etm@openssh.com` | the certificates, then ECDSA, RSA, `ssh-dss`, and `ssh-ed25519` last; `curve25519-sha256`, no group 16 or 18; `aes128-gcm@openssh.com`; `hmac-sha2-256-etm@openssh.com` |

This host's sshd negotiates the same under karvi's generated configuration and
under `-F none` (`sntrup761x25519-sha512@openssh.com`, `ssh-ed25519`,
`aes256-gcm@openssh.com`): its own lists decide here. The system transport runs
OpenSSH with `-F` and its generated file, so OpenSSH's defaults are its compiled
ones, never `/etc/ssh/ssh_config`'s; an included `~/.ssh/config`
(`ssh.include-user-config`) is read after karvi's lines, and OpenSSH takes the
first value it reads, so its algorithm lines never win today.

**What it gains.** The system transport following OpenSSH's own choices as
OpenSSH changes them, where karvi's lists lag (OpenSSH 10.2 offers
`sntrup761x25519-sha512`, a name karvi does not know); an included
`~/.ssh/config` able to set the lists; and a device that `ssh` reaches and karvi
does not compared without karvi's lists. It costs most over native, whose
defaults are x/crypto v0.26.0's: weaker than karvi's lists, `ssh-dss` and
`hmac-sha1-96` among them, no group 16 or 18 key exchange, ECDSA before Ed25519.
It waits on nothing.

**Its issues, one at a time:** what the setting is and what it turns off; the
host-key list, whose narrowing to the stored key types must stay; the names
karvi refuses or allows only in a profile that the defaults offer; the profiles
and the map under the setting; what the debug stream and a negotiation failure
say was offered; the four list keys set beside the setting.

**Issue 1, what the setting is, agreed.** A key, `ssh-algorithms.source`:
`"karvi"`, the default, is today's lists; `"transport"` writes no algorithm line
into the generated OpenSSH configuration and leaves native's lists unset, so
OpenSSH takes its compiled defaults or what an included `~/.ssh/config` sets,
and x/crypto its own. It is lock-eligible as the other `ssh-algorithms` keys,
and the configuration registry, which moves once per release and moved to 29
in this one, takes it at 29. The host-key list is issue
2's, and whether a profile may choose the setting per device issue 4's. *Not
taken:* a boolean (`ssh-algorithms.define = false`; a word names where the lists
come from); the system transport alone (the operator's item names both);
`/etc/ssh/ssh_config` read under the setting (a change to what the generated
file is, a question of its own); `"none"` (read as offering nothing).

**Issue 1, the alias, agreed.** The operator asked for `default` or `auto` to be
considered as an alias for `"karvi"`. The registry's one alias today,
`dispatch.order`'s `name` for `sorted`, on the lab build:

```text
--set dispatch.order="sorted"  config show: "sorted"  config_digest cde45279…
--set dispatch.order="name"    config show: "name"    config_digest d261bd8a…
```

The plan records `sorted` for both, but the snapshot keeps the spelling, so one
behaviour shows two values and has two digests. `"auto"` is accepted as an alias
of `"karvi"`, and the read stores the value as `"karvi"`, so `config show`, the
digest, and every record say `karvi` whichever is written; `auto` is karvi's
word for its own choice (`basedir`, `spooldir`, `daemon.sockets`,
`ssh.known-hosts-file`). One alias table holds the aliases and the read applies
it, and `dispatch.order`'s `name` joins it, stored as `sorted`, a configuration
writing `name` taking `sorted`'s digest. *Not taken:* `"default"` (on this key
it reads as the defaults, which are what `"transport"` means); an alias kept as
written (one behaviour under two digests, as `name` has been).

**Issue 2, the host-key list, agreed.** On the lab build, this host holding
ED25519, ECDSA, and RSA keys and the store its ED25519, a host-key list with
ECDSA before Ed25519, x/crypto's own order:

| Case | native | system |
|---|---|---|
| accept-new, ED25519 stored | narrowed to `ssh-ed25519`, connects | narrowed, connects |
| insecure, no narrowing | ECDSA presented: `! ssh host-key mismatch 127.0.0.1 proceeding at risk` | compared by its scan, no mismatch |
| a first contact, ECDSA first | stores `ecdsa-sha2-nistp256` | stores `ecdsa-sha2-nistp256` |
| a first contact, karvi's list | stores `ssh-ed25519` | stores `ssh-ed25519` |

Without the narrowing, a device presenting another of its keys is refused as
`host_key_changed` under accept-new and secure; the order of the list decides
which key a first contact stores; and x/crypto v0.26.0 does not export its list,
so native could narrow its own only through a copy of it. Under `"transport"`
the host-key list stays karvi's, `ssh-algorithms.host-key` narrowed to the
stored key types as today, over both transports; `"transport"` governs the key
exchange, cipher, and MAC lists. The host-key list is part of karvi's host-key
policy over its own trust store, and what a first contact stores depends on
neither the transport nor the setting. *Not taken:* the transport's own
host-key order narrowed by the store (a first contact storing ECDSA over native
and Ed25519 over the system transport, `ssh-dss` among x/crypto's names, and a
copy of x/crypto's list to narrow); no host-key line for the system transport
(OpenSSH puts the known types first, as `-F none` negotiated `ssh-ed25519`, but
as a preference, so a device without the stored type meets OpenSSH's own
handling in place of karvi's `host_key_changed`).

A device without an Ed25519 key, at the operator's question: a user-run sshd on
127.0.0.1:2222 holding one host key, and the fake device's legacy mode on 2223,
karvi's list, alike over both transports:

| Device | First contact | The next connection offers | Then |
|---|---|---|---|
| an RSA key alone | `! ssh accepted new host-key 127.0.0.1 (RSA)`, `ssh-rsa` stored | `rsa-sha2-512,rsa-sha2-256,ssh-rsa` | connects |
| an ECDSA P-256 key alone | `ecdsa-sha2-nistp256` stored | `ecdsa-sha2-nistp256` | connects |
| the legacy RSA key signing only with SHA-1 (`ssh-rsa`) | `ssh-rsa` stored | the RSA algorithms | connects |
| the RSA device re-keyed to Ed25519 alone | | the RSA algorithms | `host_key_changed`, exit 109: "the device offers no key of the enrolled types (offered: ssh-ed25519)" |

A device answers with the first algorithm of karvi's list it serves, so a device
without Ed25519 is stored by its ECDSA or RSA key and verified against it every
time; one that later adds an Ed25519 key is still reached with the stored key,
the offer narrowed to its type, until the operator replaces the entry; one that
drops the stored type is refused, the stored fingerprint and the device's offer
named. OpenSSH 10.2's own host-key list holds no `ssh-rsa` (`ssh -G` ends at
`rsa-sha2-256`), so under it a device signing only with SHA-1, as older IOS
images do, would fail over the system transport; karvi's list keeps it.

**Issue 3, the names karvi refuses or allows only in a profile, agreed.** The
host-key list being karvi's (issue 2), the question is the key exchange, cipher,
and MAC lists, whose defaults hold OpenSSH 10.2's `umac-64-etm@openssh.com` and
`umac-64@openssh.com` and x/crypto v0.26.0's `hmac-sha1-96`, which karvi
refuses, and both transports' `aes128-gcm@openssh.com`, `aes128-ctr`, and
`aes192-ctr` and OpenSSH's UMAC-128, which karvi allows only in a profile;
`security.require-fips` polices no algorithm and is recorded in the audit
alone. A user-run sshd on 127.0.0.1:2222 offering only `aes128-ctr` and
`umac-64-etm@openssh.com`:

```text
karvi, native: ssh_algorithm_negotiation_failed: no cipher algorithm in common: karvi offered aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr; the device offered aes128-ctr
karvi, system: ssh_algorithm_negotiation_failed: … the device offered aes128-ctr
ssh -F none:   cipher: aes128-ctr MAC: umac-64-etm@openssh.com … connects
```

and no profile reaches it, since one appending `umac-64-etm@openssh.com` is
refused (`config_ssh_algorithm_forbidden`). Under `"transport"` the transports'
key exchange, cipher, and MAC defaults are taken whole, the names karvi refuses
or allows only in a profile among them:
karvi's rules govern the lists karvi and the operator write, and the setting
gives those lists to the judgement of the transports' maintainers, as each
OpenSSH release and each x/crypto version holds it. Over the system transport
the device above connects as `ssh` does; over native it still fails, x/crypto
implementing no UMAC, a limit of the transport said plainly. A site that needs
karvi's refusals keeps `"karvi"`, and its security owners can lock the key in
the global file. *Not taken:* the defaults filtered by karvi's refusals (over
the system transport a line in OpenSSH's removal form, `MACs
-umac-64-etm@openssh.com,…`, karvi writing lines and policy still; over native a
copy of x/crypto's lists, which v0.26.0 does not export, karvi defining them
again); `"transport"` refused while a default holds a refused name (OpenSSH 10.2
and x/crypto v0.26.0 both do, so the setting could never be used).

**Issue 4, the profiles and the map, agreed.** A `[[ssh-algorithms-map]]` rule
matches a device by name, site, group, address prefix, or platform and selects
a `[ssh-algorithms-profile.NAME]`, which replaces a list (`kex = […]`) or
appends to karvi's global one (`kex-append = […]`); a rule matching every
device is refused, fleet-wide lists belonging in `[ssh-algorithms]`. On the lab
build, a rule `platform = "linux"` selecting a profile that appends
`diffie-hellman-group1-sha1`:

```text
== platform linux     profile=servers  kex=…,diffie-hellman-group1-sha1
== platform generic   profile=global   kex=…,diffie-hellman-group14-sha1
```

Under `"transport"` a profile's key exchange, cipher, and MAC forms have no
list both transports share to append to: OpenSSH has `+name` for its defaults,
x/crypto v0.26.0's cannot be extended without a copy. A profile may set
`source` itself, `"karvi"` (alias `"auto"`) or `"transport"`, and a device's
source is its profile's when the profile sets one, else `ssh-algorithms.source`.
A device under `"karvi"` takes karvi's lists with the profile applied, as today;
one under `"transport"` takes the transport's key exchange, cipher, and MAC
lists, its profile still able to set the host-key list, which is karvi's
(issue 2). A profile whose key exchange, cipher, or MAC forms would go unread
under its device's source is refused at load, a new code naming the profile and
saying to set `source = "karvi"` in it. A profile setting only `source` sets
something, so it is not `config_ssh_algorithms_profile_empty`; the catch-all
refusal stays, a fleet-wide choice being `ssh-algorithms.source`. A fleet on
karvi's lists gives its Linux servers OpenSSH's defaults by a rule `platform =
"linux"` selecting a profile with `source = "transport"`; a fleet on the
transports' defaults keeps old routers on karvi's lists by a profile with
`source = "karvi"` and `kex-append = ["diffie-hellman-group1-sha1"]`. *Not
taken:* a profile's lists applied against karvi's global ones under
`"transport"` without a field (the device leaving the transport's defaults
unsaid, an append adding to a list the reader cannot see); each list's source
chosen apart (an append meaning OpenSSH's defaults and the names over the system
transport, karvi's lists and the names over native); profiles ignored under
`"transport"` (the old routers without an answer, and an unread table, which is
refused elsewhere).

**Issue 5, what is said of the lists offered, agreed.** The debug stream's
device line says karvi's four lists, native's dial line what it offers, and a
negotiation failure `karvi offered X; the device offered Y`; under
`"transport"` karvi offers no key exchange, cipher, or MAC list of its own. A
user-run sshd on 127.0.0.1:2222 offering only `aes256-cbc`:

```text
karvi, native:  ssh_algorithm_negotiation_failed: no cipher algorithm in common: karvi offered aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr; the device offered aes256-cbc
karvi, system:  connects (karvi's list holds aes256-cbc)
ssh -F none:    Unable to negotiate with 127.0.0.1 port 2222: no matching cipher found. Their offer: aes256-cbc
ssh -G over the generated file without its four algorithm lines:
                ciphers chacha20-poly1305@openssh.com,aes128-gcm@openssh.com,aes256-gcm@openssh.com,aes128-ctr,aes192-ctr,aes256-ctr
```

x/crypto's own error carries its offer (`client offered: [...]`, its
`ssh/common.go`), and `ssh -G` prints OpenSSH's effective lists, an included
`~/.ssh/config`'s among them. The example shows a cost of `"transport"` too: a
device offering only CBC, which karvi reaches over the system transport today,
fails under OpenSSH's defaults, plainly, and a profile with `source = "karvi"`
reaches it again. The device line always says `source=karvi` or
`source=transport`, and under `"transport"` the host-key list alone, as native's
dial line does. A negotiation failure under `"transport"` names the transport
and its own offer: `native offered …` from x/crypto's error, `system offered …`
from one `ssh -G` with the session's own arguments, run only when a session
fails; the device's offer follows as today. *Not taken:* `karvi offered` kept
(false); "the transport's defaults" without the list (the message's point is
the comparison); `ssh -G` for every session (a process per device for a debug
line).

**Issue 6, the four list keys under `"transport"`, agreed.** The four keys stay
valid and keep their meaning: `ssh-algorithms.host-key` is every device's
host-key list (issue 2), and `kex`, `ciphers`, and `macs` are the lists of every
device whose source is `"karvi"` by its profile; nothing is refused or warned
when no device reads them. A profile can say whose lists it holds, so its unread
forms are refused (issue 4); a global list cannot, being karvi's, and a site's
global file sets these lists, locked or not, so refusing them would make `--set
ssh-algorithms.source="transport"` unusable wherever one does, the comparison
with `ssh` among the uses lost. Under issue 4, a site whose profiles append
lists without `source` has that flip refused until each says `source =
"karvi"`, once. *Not taken:* the keys refused when no device reads them (the
setting unusable wherever a site's file sets lists); a warning at every load
(the setting is deliberate, and the device line says the source).

**Built.** In three sections. S1, the configuration: `ssh-algorithms.source`
in the registry, `karvi` its default; a profile's `source` field; one alias
table, `configschema.Canonical`, applied by the loader's one setter for every
layer, `dispatch.order`'s `name` and the two `auto`s in it, and the inventory's
own `CanonicalOrder`, which the read made unreachable, gone;
`sshalgorithms.CheckProfile` takes the global source and refuses a profile's
unread lists with `config_ssh_algorithms_profile_lists_unread`, a profile
setting only `source` no longer empty; the k03 golden draft re-pinned, its
configuration block's new value and digest alone moved. S2, the transports:
`sshalgorithms.Select` gives the device's source, and under `"transport"` lists
holding the host-key list alone, a list not held being the transport's own;
`Offer`, `Describe`, the generated OpenSSH configuration, and native's
`ClientConfig` pass over the lists not held; one `Selection.Describe` for the
executor's and `login`'s debug lines, where each wrote its own;
`NegotiationFailed` names the offerer, native's from x/crypto's error, the
system transport's from `effectiveAlgorithms`, one `ssh -G` with the session's
arguments when a negotiation fails. S3, the documents: DESIGN's sections 6 and
15, SSH-TRANSPORTS, SSH-HOST-KEY-POLICY, SSH-TROUBLE (the setting as the
comparison with `ssh`), `examples/config.toml`'s commented `source`, and the
CHANGELOG. The tests: `TestCanonical`, `TestAliasStoredAsItsValue` (a file, the
environment, and `--set`, one digest), the source rows of
`TestSSHAlgorithmsValidation` and its valid configuration under `"transport"`,
`TestCheckProfileSource`, `TestSelectSource`,
`TestGeneratedConfigUnderTheTransportsSource`, `TestEffectiveAlgorithms`, the
system transport's failure under `"transport"`, and three of native's dial
cases against the fake device (the legacy device and one offering only
`hmac-sha1-96` reached under the transport's lists, one offering only
`aes128-cbc` refused with `native offered …`). S2's tests failed on the tree
of S1, native's with `ssh_algorithms_unavailable` for the key exchange list it
did not hold.

**Executed.** A lab build of the finished code, the target this host's OpenSSH
and the user-run sshd on 127.0.0.1:2222:

| Case | Result |
|---|---|
| `--set ssh-algorithms.source="auto"`, `--set dispatch.order="name"` | `config show` says `"karvi"` and `"sorted"`; the dry run's digest `dade5543…` for `name` and `sorted` alike |
| `"transport"`, this host, either transport | `device ssh algorithms … profile=global source=transport host-key=ssh-ed25519,…`; reached |
| the same, the generated configuration | one algorithm line, `HostKeyAlgorithms ssh-ed25519` |
| the same, a first contact | `! ssh accepted new host-key 127.0.0.1 (ED25519)`, either transport |
| `"transport"`, an sshd offering only `aes256-cbc` | `no cipher algorithm in common: native offered aes128-gcm@openssh.com,…,aes256-ctr; the device offered aes256-cbc`, and `system offered chacha20-poly1305@openssh.com,…,aes256-ctr` |
| `"transport"`, an sshd offering only `aes128-ctr` and `umac-64-etm@openssh.com` | over native `no MAC algorithm in common: native offered hmac-sha2-256-etm@openssh.com,…,hmac-sha1-96; the device offered umac-64-etm@openssh.com`; over the system transport reached |
| a rule `platform = "linux"` selecting a profile `source = "transport"` | `profile=servers rule=ssh-algorithms-map.0 source=transport` for a Linux target, `profile=global source=karvi` for a generic one |
| issue 4's legacy profile under `--set ssh-algorithms.source="transport"` | `config_ssh_algorithms_profile_lists_unread: kex-append is read only under source "karvi", and ssh-algorithms.source is "transport": …`, exit 2 |

The full battery passed on the lab build, all 17 suites, leaving no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. The evidence is kept beside the
tree (`release-design-evidence/ssh-default-algorithms-2026-10-10`).

**Closed.** `go test ./...` passed at every section and the full battery on the
lab build of the finished code (S3 changes documents alone). The ROADMAP's item
is gone, and its Next is the explicit `env:NAME` cell for the credential CSV.

**Issue 5, amended at the operator's question, agreed.** As built, `ssh -G`
runs once for each session whose negotiation fails on a list OpenSSH chose, so
a run of a thousand devices each failing so starts a thousand. Under
`"transport"` karvi writes no key exchange, cipher, or MAC line into any
device's generated configuration, so within one job `ssh -G` gives every device
the same lists, an included `~/.ssh/config` with algorithm settings under a
`Host` other than `*` the one source of a difference. `ssh -G` runs at most
once per job and OpenSSH binary: the first such failure runs it, and every later
one in the job takes its lists. A job is an invocation's run in-process and one
job in the daemon, so an edited `~/.ssh/config` or an upgraded OpenSSH reaches
the next job; a `login` has one session. Under an included `~/.ssh/config`
setting algorithms per `Host`, a later failure names the first failing device's
lists, a known limit. *Not taken:* once per process, as `ssh -Q` is cached (in
the daemon its whole lifetime, an upgrade or an edit not reaching later jobs);
the list left out of the message (issue 5's comparison).

**S4 built, the amendment.** `systemssh.EffectiveLists`, one per job on the
executor, is given to each of the job's system factories: the first negotiation
failure on a list OpenSSH chose runs `ssh -G` for its binary, and every later
one takes its lists; `login`'s factory has none, its one session evaluating
once. An `ssh -G` that gives nothing is named as the transport's own list
(`system offered its own list`). `TestEffectiveListsOncePerJob`, through the
session's failure path: two devices of one job start one `ssh -G`, another job
its own, and two failures without a job's cache two.

**Executed.** A run of two inventory devices, both 127.0.0.1:2222, under
`"transport"` against the sshd offering only `aes256-cbc`, OpenSSH named through
a wrapper logging its calls: both devices fail with `system offered
chacha20-poly1305@openssh.com,…,aes256-ctr`, and `ssh -G` was started twice by
the build before S4 and once by S4's. The full battery passed on the lab build
of S4, all 17 suites, leaving no `/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`.

## 55. An explicit `env:NAME` cell (2026-10-10)

The ROADMAP's Next item 1: a credential CSV cell that names an environment
variable explicitly, needs no flag, and fails with its own code when the
variable is unset, where a cell naming an unset variable under the indirection
flags stays a literal ([`docs/CREDENTIAL-CSV.md`, section
6](CREDENTIAL-CSV.md#6-secrets-in-the-environment-instead-of-the-file)).

**The evidence.** A lab build of `35a0e55`, every place under a short lab
directory; the target the fake device on 127.0.0.1:2223, accepting `netops` and
`S3cret`. A credential CSV whose catch-all row's password cell is
`NETPASS_NYC`, under `env-indirection.password = true`:

```text
NETPASS_NYC=S3cret exported   exit 0
NETPASS_NYC unset             authentication_failed: SSH authentication failed for netops at 127.0.0.1:2223: …   exit 108
the dry run, unset            "status": "bound", matched_on the row's line 2, exit 0
```

The name is sent as the password, and nothing names the variable. Two inventory
devices, one whose row's password is blank:

```text
credential_password_missing: 1 of 2 targets failed credential resolution: name:bad (password is required for the selected authentication policy policy=default backend=site-creds)
exit 6
```

One device's credential failure refuses the job at planning, before any
connection, and the dry run says the same. Resolution runs in the client planner
alone: the daemon receives sealed grants and never reads a credential CSV.

**What it gains.** A file that names variables fails before any device is
reached when one is unset, where today the name is sent as the password: failed
logins, on some devices lockouts, and nothing naming the cause. It needs no
flag. It defines the code for an unset variable and the lookup that the
credential helper's values, the ROADMAP's next item, will reach. It waits on
nothing.

**Its issues, one at a time:** the cell's form; the CSV's three
`env-indirection` flags beside it; the code, when it is said, and what it names;
the lookup, the door the helper's values will come through; and, found on the
way, a field source nothing reads, keys a backend's type never reads, and a
backend type with no driver.

**Issue 1, the cell's form, agreed.** On the lab build, the bare word `Xray` in
each result column, the fake device expecting it in that field, the field's
flag off and on, and a variable `Xray` unset and set to `other`:

| Cell | Flag off, unset | Flag off, set | Flag on, unset | Flag on, set |
|---|---|---|---|---|
| `username` | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `other` sent, exit 108 |
| `password` | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `other` sent, exit 108 |
| `enable_password` | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `Xray` sent, exit 0 | `other` sent, exit 107 |

A password `env:Secret1`, the cell holding it as written, logs in with the flag
off and on. A cell of the three result columns, `username`, `password`, and
`enable_password`, whose text with its surrounding white space trimmed begins
with `env:`, the prefix's case ignored, is a reference to the variable its rest
names, with the field's flag or without it; a plain cell stays as the table
shows. The name is a portable variable name, `[A-Za-z_][A-Za-z0-9_]*`, its case
kept, checked for every row when the file loads: anything else after the prefix
(nothing, a hyphen, a space) is `credential_csv_row_invalid`, naming the line
and the column and never the cell, since a file's form is checked whole
([`docs/CREDENTIAL-CSV.md`, section
4](CREDENTIAL-CSV.md#4-how-a-row-is-chosen)). The variable is read for the
selected row alone, at planning: a set variable gives its value, an unset one an
error that refuses the run (issue 3). A value that begins with `env:` has no
escape: it goes into a variable, and the cell names the variable. *Not taken:*
an escape (`env::text`, a second rule for what a variable already carries);
`${NAME}` (read as an expansion inside a value, which karvi does not do); a
reference only when the rest is a valid name, else a literal (`env:NETPASS-NYC`
sent as a password, the hazard this item removes); the prefix in lower case
alone (`ENV:NETPASS` sent as a literal, the hazard again); a selector or
`credkey` cell (they choose the row).

**Issue 2, the CSV's three `env-indirection` flags, agreed.** Under a field's
flag a plain cell that names a set variable is replaced by its value, and one
that names no set variable is sent as written (issue 1's table, its last two
columns); the flags' reason was a file mixing names and real passwords, which
`env:NAME` gives cell by cell, an unset variable failing. A `csv` backend takes
no `env-indirection` key: `env-indirection.username`, `.password`, or
`.enable-password` on one is refused at load,
`config_credential_backend_key_unsupported` (exit 2), its message saying that a
cell names a variable as `env:NAME`. A cell of the three result columns is a
literal, sent as written whatever variables are set, or `env:NAME`, the
variable's value or an error; a formula reading a `csv` backend takes its row by
the same rule. A file used under the flags writes its names as `env:NAME`. The
env, Redis, and Vault backends keep their flags, the credential helper's to
fold. *Not taken:* the flags kept beside the cell (a file under two rules, the
hazard kept for every plain cell under a flag); the flags kept with an unset
name failing (every plain cell of the column a name, no literal beside one,
which `env:` says per cell); the flags ignored on a `csv` backend (a file under
them sending each name as a password, nothing said).

**Issue 3, the code, when it is said, and what it names, agreed.** On the lab
build, a variable set and empty under each field's flag today: the username cell
gives `credential_incomplete` and the password cell
`credential_password_missing`, at planning, exit 6; the enable cell reaches the
device with no enable secret, `privilege_failed`, exit 107. A failure at
planning leaves no job directory and no audit event, and is said on standard
error. A new code, `credential_env_missing`, category credential, exit 6, named
as the other missing fields are and not after the CSV, so that the credential
helper's other readers can say it. It is said when a device's selected row is
resolved, at planning in the client, before any connection: the job is refused,
every device it stops listed, and the dry run says the same. It stops the
device, which never moves on to a later row, a later backend, `NETUSER` and
`NETPASS`, or the prompt (section 4). A variable of a row no device took is not
read, and `config validate`, which never opens the file, says nothing. A
variable set and empty is missing too: an `env:` cell asks for a value, and an
empty one comes from `export NETPASS=` or a failed substitution. The message
names the backend, the file, the line, the column, and the variable, the `env:`
prefix marking the cell as a reference: `VAR1 is not set`, or `VAR1 is empty`:

```text
credential_env_missing: 1 of 2 targets failed credential resolution: name:bad (credential backend site-creds: /dev/shm/k1/creds.csv:3 password: VAR1 is not set policy=default backend=site-creds)
```

A password written before this rule that begins with `env:` and a valid name has
that rest printed once, on standard error, a cost the operator accepted. A cell
whose rest is not a valid name is no reference, and issue 1's refusal names its
line and column alone. *Not taken:* one code per backend
(`credential_csv_env_unset`, another code for each later reader); an empty
variable as set (a blank enable secret reaching the device, the failure naming
the field and not the cell); the line and column without the name (the
operator's remedy one look away, the name being a reference's); every row's
variables checked at load (a run on one site's devices needing every site's
variables exported).

**At the operator's questions, blank cells, `NET*`, and keys.** On the lab
build, every combination of blank and filled result cells in one row, the fake
device asking for the enable secret, and this host's OpenSSH as a Linux target
holding the operator's key:

| Row (`username`, `password`, `enable_password`) | Result |
|---|---|
| all filled | exit 0 |
| the enable cell blank | `privilege_failed` at the device, exit 107; `credential_enable_missing` at planning under `requires-enable = true`; exit 0 on a device that starts privileged |
| the password cell blank, whatever else | `credential_password_missing` at planning, exit 6 |
| the username cell blank | the operator's own name, from the password database through the backend's `transform` (`USER` beside it unread) |
| all blank | `credential_csv_row_invalid` at load, exit 6 |
| a blank cell, its `NET*` variable exported | as without it: `NETUSER`, `NETPASS`, and `NETENABLE` unread |
| no row matching, `NET*` exported | the platform's fallback, `builtin-env-fallback` |
| a Linux target, the password cell blank | `credential_password_missing`, exit 6, the operator's key never reached |
| a Linux target, a wrong password | `authentication_failed`, exit 108, no key offered |
| a Linux target, no row matching | the fallback's `keys`, `builtin-operator-keys`, `auth` `publickey` |

`NET*` is read by the platform's fallback alone, after every backend of the
policy has not answered, for a CSV when no row matches; a cell reads it as
`env:NETPASS`. A row holds no key, so it needs a password; a key is the
fallback's `keys` word (the `linux` built-ins'), and a device takes it only when
no backend answers for it. The `env:` cell changes none of this: it decides
where a filled cell's value comes from. Found: `[credential-transform.NAME]` is
documented nowhere but its one error code.

**Issue 4, the lookup, agreed.** In the tree, the `NET*` fallback reads the
environment through the resolver's input provider, `TTYInput`'s `os.LookupEnv`,
set by the planner; the CSV reads `os.LookupEnv` itself, `envindirect`
defaulting to it when the backend's own lookup is unset, which nothing in
production sets; the env, Redis, and Vault backends call `os.LookupEnv`
themselves. Every implementation of the provider's lookup, two in production and
four in tests, ignores its context and returns no error. The credential helper's
values are held as secrets and never put into the process environment a child
such as `ssh` inherits, so a reader of the process environment cannot see them:
the door is karvi's own lookup. The resolver's one lookup is its input
provider's, the one the `NET*` fallback reads, and it reaches every backend on
`credentials.ResolveRequest`, a function from a name to its value and whether it
is set, set where the resolver builds a request, a formula's source taking the
same request. The CSV's `env:` cell reads it; the backend's own lookup and
`envindirect`'s default to `os.LookupEnv` go, and a request without a lookup
reads no variable. Today the provider reads the process environment, so nothing
changes for the operator: `env:VAR1` finds what the shell exported. The helper,
later, adds its values behind the provider, and every reader finds them there;
the env, Redis, and Vault backends move onto the same lookup then. The
provider's lookup takes a name and gives the value and whether it is set, its
context and error gone with the fallback's unreachable error branch: the helper
runs as a step before resolution, and the lookup reads what it left.
`envindirect` holds the `env:` rule, the cell recognised, the name's grammar
checked at load, and the lookup and `credential_env_missing` at resolution; its
flag function, with no caller once the CSV takes no flags, goes. *Not taken:*
the CSV reading `os.LookupEnv` (the helper's values out of its reach, the cell
and the fallback reading through two doors); the helper's values put into the
process environment (every child, `ssh` among them, inheriting them); a lookup
given to each backend when it is built (the backends are built before the
planner sets the provider, and one built without it reads nothing, or the
process environment unseen); the provider itself on the request (a backend able
to prompt); the context and error kept for the helper (it runs before
resolution, not inside a lookup).

**Issue 5, found: a field source nothing reads, agreed.** Each backend attaches
to its credential a note per field saying where the value came from (the CSV
`creds.csv:3 password`, or `env:NETPASS_NYC` under the flag; the env backend the
variable; `.cloginrc` its file, line, and pattern; the fallback
`builtin-env-fallback`), and the ROADMAP asked what it says for an `env:` cell.
Nothing reads it: no manifest, grant, command record, audit event, or dry run
carries it, and in the code it is written in 23 places in 8 files and read by
one test of the CSV backend; its `Transform` part is never set.
`credentials.FieldSource`, the credential's `FieldSources`, every backend's
construction of it, `envindirect.Source`, and the documents' sentences about it
go. Where an `env:` cell's value came from is said already: `matched_on` names
the file and the line, the cell at that line says `env:NAME`, and an unset or
empty variable names itself (issue 3). Found beside it and removed with it: the
resolver's `finalize` takes a `promptable` parameter it never reads (`_ =
promptable`), since the public tree began, its five callers passing `true` or
`false` for nothing. *Not taken:* a reader given to it (the dry run or each
record saying where each field came from, which the row says and `matched_on`
names); the field kept for the credential helper (an unread value waits for no
reader; if the helper's design needs one, it brings the reader and the field
together).

**Issue 6, found: keys a backend's type never reads, agreed.** On the lab build
`config validate` accepts any credential-backend key on any type: a Redis
backend with Vault's `mount`, a formula with a `path`, an env backend with
`address`, a Vault backend with Redis's `tls`, a `cloginrc` backend with
`env-indirection.password`, a `csv` backend with `token-env`, each `valid:
true`, exit 0. The registry admits every type's keys on every type, and the load
refuses by type only `scope` and `required` on a type that is not a file's
(`config_credential_backend_scope_unsupported`) and the CSV's reader keys on
another type (`config_credential_backend_key_unsupported`). A key its type
ignores is a setting the operator takes to be in force that is not. What each
type reads, from the code that builds it, beside `type` and `transform`, which
every type reads:

| Type | Its keys |
|---|---|
| `env` | `username-var-template`, `password-var-template`, `enable-var-template`, `env-indirection.*` |
| `cloginrc` | `scope`, `path`, `required` |
| `csv` | `scope`, `path`, `required`, `mode`, `delimiter`, `mappings.<field>`, `mandatory-fields` |
| `redis` | `address`, `database`, `key-template`, `tls`, `ca-file`, `client-cert-file`, `client-key-file`, `auth-username-env`, `auth-password-env`, `connect-timeout`, `env-indirection.*` |
| `vault` | `address`, `namespace`, `mount`, `path-template`, `token-env`, `ca-file`, `client-cert-file`, `client-key-file`, `connect-timeout`, `username-field`, `password-field`, `enable-field`, `env-indirection.*` |
| `formula` | `username-template`, `password-source` |
| `sqlite` | none (issue 7) |

The list is held per type beside the registry, and any other key on a table of
that type is refused at load, `config_credential_backend_key_unsupported` (exit
2), naming the types that take it: `address applies to the redis and vault
backend types only for credential-backend.e.address at …`. The two partial
checks are cases of the one rule, issue 2's refusal among them with its hint,
and `config_credential_backend_scope_unsupported` folds into the one code:
`scope` on a Redis backend is a key its type does not take. The ROADMAP's
Credentials item held it as policing every backend type's keys by type. *Not
taken:* a warning (the setting not in force left in the file); the CSV's flags
alone refused (every other type keeping the gap); the scope code kept (two codes
for one rule).

**Issue 7, found: the `sqlite` type, which has no driver, agreed.** On the lab
build a `sqlite` backend with its six keys (`table`, `operator-column`,
`username-column`, `password-column`, `enable-column`, `busy-timeout`) is
`valid: true`, and a run reaching it fails at planning,
`sqlite_backend_unavailable` ("the current portable build has no SQLite
driver"), exit 6: the resolver builds a placeholder that answers that failure,
and no code reads the keys. An unregistered key on a backend table is refused,
`config_unknown_key`, before the table's type is checked. The type is removed
from the code: `type = "sqlite"` is refused at load as any unknown type is,
`config_credential_backend_type_unsupported` (exit 2); the six keys leave the
registry and are refused as removed on any backend table, as `daemon.socket` is
([chapter 49](#49-the-daemons-socket-path-bounded-2026-10-10)),
`config_key_removed`, removed in v0.30.0, one hint saying that the `sqlite` type
had no driver and is removed and that nothing read the key; the placeholder,
`sqlite_backend_unavailable`, and its rows in the error codes go. A SQLite store
may come back as a ROADMAP item, holding device or operator data or both, with
its own type, keys, and driver. *Not taken:* the type kept with no keys (a
backend that validates and can never answer); the keys left unregistered without
a removed row (a refusal naming the key and nothing of why); a driver now (the
later store, designed with its own keys).

**Built.** In three sections. S1 (`7608e50`), the configuration: one key list
per backend type in the registry, the allow-list their union; a key the table's
type does not read refused at load, `config_credential_backend_key_unsupported`
naming the types that read it, a `csv` backend's `env-indirection` keys with the
reason that a cell names a variable as `env:NAME`;
`config_credential_backend_scope_unsupported` retired into it; `type = "sqlite"`
refused as unsupported and its six keys as removed in the release after v0.29.0
(`nextRelease`, `daemon.socket`'s too), the resolver's placeholder and
`sqlite_backend_unavailable` gone. S2 (`3a395bf`), the credential path:
`envindirect.Reference`, a cell's reference and its name, and `Read`, the
variable's value or why there is none; the CSV keeping a reference's name in
place of a value when the file loads, a name that is no variable name
`credential_csv_row_invalid`, and reading the variable when a device selects the
row, through `ResolveRequest.LookupEnv`, an unset or empty one
`credential_env_missing`; the provider's lookup a name to a value and whether it
is set, the resolver's `lookupEnv` the one door of the request and of the `NET*`
fallback, the provider's unused context and error and the fallback's
unreachable branch gone; `credentials.FieldSource`, `Credential.FieldSources`,
and `finalize`'s `promptable` removed, the env, Redis, and Vault backends'
copies of the old rule returning the value alone. S3, the documents:
CREDENTIAL-CSV (section 6 rewritten on the cell; sections 2, 3, 4, 7, 10, and
11), OPERATIONS (the credential transforms, which no document described, and the
`env` backend's `%s` after its transform), DESIGN (three entries, the verbatim
cells amended), ARCHITECTURE, `examples/credentials.csv` (the `nyc` row's
password from `NETPASS_NYC`) and `examples/config.toml` (a commented transform),
the ROADMAP, and the CHANGELOG. The tests: `TestBackendKeysByType` and the
removed keys' `sqlite` case (S1); `TestEnvReference`, the four `env:` cases of
`TestLoadFailures`, `TestEnvCellReadsTheResolversLookup`, `TestReference`, and
`TestRead` (S2); each failed on the tree before its section.

**Executed.** Lab builds of S1 and S2, the fake device on 127.0.0.1:2223:

| Case | Result |
|---|---|
| `env:NETPASS_NYC`, exported | reached, exit 0 |
| the same, unset | `credential_env_missing: … creds.csv:2 password: NETPASS_NYC is not set …`, exit 6, no job directory |
| the same, exported empty | `NETPASS_NYC is empty`, exit 6 |
| ` ENV:NETPASS_NYC ` | reached, exit 0 |
| `env:NETPASS-NYC` | `credential_csv_row_invalid: … creds.csv:2: column password: env: is not followed by a variable name (…)`, exit 6 |
| `env:NETPASS`, the fallback's variable | reached, exit 0 |
| the enable cell `env:KEN`, unset | `enable_password: KEN is not set`, exit 6 |
| the plain cell `NETPASS_NYC`, exported | the literal sent, `authentication_failed`, exit 108 |
| `env:Secret1`, the accepted cost | `Secret1 is not set`, exit 6 |
| two devices, the second's variable unset | `1 of 2 targets failed credential resolution: name:bad (… creds1.csv:3 password: BAD_PASS is not set …)`, exit 6, the first not reached |
| the first alone, the second's variable unset | reached, exit 0 |
| through the daemon, and the dry run, unset | the same code at client planning, exit 6 |
| a formula over a row `env:FORMULA_U,env:FORMULA_P`, `FORMULA_U` unset | `username: FORMULA_U is not set … backend=shaped`, exit 6, though the formula drops the username |
| a `csv` backend with `env-indirection.password` | `config_credential_backend_key_unsupported: a csv backend takes no env-indirection key: a cell names a variable as env:NAME …`, exit 2 |
| a Redis backend with `mount`; a formula with `path` | `mount applies to the vault backend type only`; `path applies to the cloginrc and csv backend types only`; exit 2 |
| `type = "sqlite"`; with its keys | `config_credential_backend_type_unsupported`; `config_key_removed: removed in v0.30.0; the sqlite credential backend type had no driver and is removed; nothing read the key …`; exit 2 |
| `transform = "adm"`, its `operator` adding `-adm`, a blank `username` cell | `user=netops-adm`, in the run and the dry run |
| `[credential-transform.default]` lowercasing and adding `-adm`, `NETUSER=NetOps` | `user=netops-adm backend=builtin-env-fallback` |

The full battery passed on the lab build of S2, all 17 suites, leaving no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`. Found on the way, both before this
chapter: a run through the daemon refused at client planning leaves an empty
job directory, which the daemon made for the job (a ROADMAP line); and
`config validate` says `valid: true` for a backend whose `transform` names no
table, which every run then refuses, `credential_transform_unknown`, exit 2
(issue 8, below). The evidence is kept beside the tree
(`release-design-evidence/env-cell-2026-10-10`).

**Closed.** `go test ./...` passed at every section, and the full battery on the
lab build of S2 (S3 changes the documents and the examples alone;
`examples/config.toml` validates and `examples/credentials.csv` loads on that
build). The ROADMAP's item is gone, and its Next is the credential helper, whose
first part moves the env, Redis, and Vault backends onto the one lookup. The
removed keys' v0.30.0 and the codes' retirement in it are the next release's
number, to be checked when the release is given its number.

**Issue 8, found: transforms checked at load, agreed.** On the lab build of S2,
`config validate` says `valid: true` for every transform a run cannot use, and
the run refuses it at planning: a backend's `transform` naming no table
(`credential_transform_unknown`), an unknown operation
(`transform_operation_unknown`), `add-suffix` with no `suffix`
(`transform_suffix_empty`), an operation that is not a table
(`credential_transform_operation_not_table`), each exit 2, and an inventory
source's `name-transform` naming no table (`inventory_name_transform_unknown`,
exit 5). The run builds every transform table, so a bad operation in a
`[credential-transform.spare]` no backend names stops every run alike. `config
validate` builds every `[credential-transform.NAME]` and `[name-transform.NAME]`
table with the builder the run uses, a bad operation refused with the run's own
code, naming the key and its place, whether or not anything names the table. A
credential backend's `transform` names a defined table or `default`, else
`credential_transform_unknown`, exit 2; an inventory source's `name-transform`
alike, `name_transform_profile_unknown` (exit 2), a code nothing raised, its
description updated. A row's `name_transform` cell is data and is still checked
when the inventory loads, `inventory_name_transform_unknown` (exit 5). *Not
taken:* the reference alone checked (a bad operation, in a table nothing names
too, still stopping every run); the run building only the tables named (a typo
hidden until the day the table is used); a warning. Found beside it:
`name.default-transform` is read by nothing, every device carrying `default` as
its name transform when its own is blank (`inventory/model.go`), so
`name.default-transform = "nope"` passes validation and every run.

**Issue 9, found: `name.default-transform`, read by nothing, agreed.** On the
lab build of S2, a direct target `edge-01` with no address, its DNS lookup
naming the name after its transform: `[name-transform.default]` adding
`.lab.invalid` looks up `edge-01.lab.invalid`; the same operations in
`[name-transform.lab]` under `name.default-transform = "lab"` look up `edge-01`;
`name.default-transform = "nope"` validates and changes nothing. Its one reader,
`internal/resolver/plan.go`, runs for a device whose name transform is blank,
and none is: a direct target carries `default`, and an inventory device's
`Validate` sets `default` for a blank one. The key leaves the registry and is
refused as removed in v0.30.0, `config_key_removed`, from a file, the
environment (`KARVI__NAME__DEFAULT_TRANSFORM`), and `--set`, its hint that a
device whose row and source name no transform takes `[name-transform.default]`,
the table to define to change the default; the reader goes, and
`name_transform_profile_unknown` names an inventory source's `name-transform`
alone. *Not taken:* the key made to work (two ways to name one default, the key
naming a table where the `default` table is the default already); the key kept
with a warning.

**S4 built, issues 8 and 9.** `transform.Names` and `transform.Credentials`, the
one builder of the named tables, in the operations' own package, a list that
does not build a `TableError` naming its key; config validate builds both and
checks each credential backend's `transform` and each inventory source's
`name-transform` against them, and the run's three copies (the credential
resolver's, the address step's, the inventory loader's) are gone for it. The
two kinds' lists alike: a list that is no array refused, a name transform's as
the inventory loader did and a credential transform's, which the resolver read
as no operation, under `credential_transform_operations_not_array`, new; an
operation that is no inline table refused; the tables built in name order, so
two bad tables always name the same one. `name.default-transform` left the
registry for the removed keys (v0.30.0), and its reader in `resolver.Transform`
with it, a device's transform the step cannot find there
`inventory_name_transform_unknown`, the row's code;
`name_transform_profile_unknown` is the source's and
`inventory_name_transform_unknown` the row's. The k03 golden draft re-pinned,
the configuration block's removed value and its digest alone moved;
`removed.go`'s header rewrapped. The tests: `TestTables` and
`TestTransformsCheckedAtLoad` (eleven refusals and five configurations that
load), each failing on the tree of S3, and `TestRemovedKeysRefused`, which takes
the new row from the table.

**Executed.** A lab build of S4:

| Case | `config validate`, and a run alike |
|---|---|
| a backend's `transform = "nope"` | `credential_transform_unknown: no [credential-transform.nope] table is defined for credential-backend.site-creds.transform at …/t.toml:5`, exit 2 |
| an unknown operation, in a used table or one nothing names | `transform_operation_unknown: operation 1 has unknown op "bogus" for credential-transform.spare.username at …`, exit 2 |
| `add-suffix` with no `suffix` | `transform_suffix_empty: operation 1: suffix must be nonempty for credential-transform.adm.operator at …`, exit 2 |
| an operation that is not a table | `credential_transform_operation_not_table: operation 1 is not an inline table for credential-transform.adm.operator at …`, exit 2 |
| `operator = "add-suffix"`, no array | `credential_transform_operations_not_array: … for credential-transform.adm.operator at …`, exit 2, where the build of S2 planned the device as `user=netops` |
| a name transform's unknown operation | `transform_operation_unknown: … for name-transform.default.operations at …`, exit 2 |
| an inventory source's `name-transform = "nope"` | `name_transform_profile_unknown: no [name-transform.nope] table is defined for inventory-source.0.name-transform at …/n.toml:6`, exit 2, where a run said exit 5 |
| `name.default-transform`, from a file, the environment, `--set` | `config_key_removed: removed in v0.30.0; a device whose row and source name no name transform takes [name-transform.default]; define that table to change the default for name.default-transform at …`, exit 2 |
| `transform = "default"` and no table; a defined table; `[name-transform.default]` adding `.lab.invalid` | valid; the run as before, `edge-01.lab.invalid` looked up |
| the documents' examples: both sites, `transform = "adm"`, the fallback under `[credential-transform.default]` | as on the build of S2 |

The full battery on the lab build of S4, run from a copy of the tree: lanes 1
and 2 passed, and lane 3 through `completion-smoke`, where
`daemon-upgrade-smoke-test` stopped with `schema-2 fixture did not start`. The
suite gives `go run ./tools/daemon-fixture` two seconds to bind its socket, and
its first run after S4 recompiled the packages S4 changed (2.4 seconds on the
first run in the tree, 0.18 warm). The three suites lane 3 had not run, the
upgrade suite, `canary-smoke-test`, and `spool-smoke-test`, then passed on the
same build, so every suite passed, the pass lines those of S2's battery, and no
`/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>` was left. The change after the
build is a comment's place in `validate.go` and the documents.

## 56. The credential helper (2026-10-11)

The ROADMAP's Next item 1: a configured executable whose output sets values for
karvi's own use, which every credential reader finds through the resolver's one
lookup ([chapter 55](#55-an-explicit-envname-cell-2026-10-10), issue 4). Its
first part moves the env, Redis, and Vault backends' reads of the environment
onto that lookup.

**The evidence.** A lab build of `9b722da`, every place under a short lab
directory; the target the fake device on 127.0.0.1:2223, accepting `netops`,
`S3cret`, and the enable secret `en`; a Redis server and a Vault server, each a
short script speaking the protocol and logging what it was sent, holding the
operator `netops`'s record, whose password field is the variable name
`NETPASS_NYC`, each backend under `env-indirection.password = true`:

| Case | Result |
|---|---|
| env, Redis, Vault: `NETPASS_NYC` exported | exit 0 |
| env, Redis, Vault: `NETPASS_NYC` unset | the text `NETPASS_NYC` sent as the password, `authentication_failed`, exit 108 |
| Redis: `auth-password-env`'s variable unset | `redis_auth_missing: … Redis authentication environment variable is absent`, exit 6, read after the connection |
| Redis: the same, set and empty | `AUTH` sent with an empty password, `redis_auth_failed`, exit 6 |
| Vault: `token-env`'s variable unset, or set and empty | `vault_token_missing: … Vault token environment variable is absent`, exit 6 |
| Vault, a run through the daemon | exit 0; the daemon's environment holds `COLORTERM HOME LANG LOGNAME PATH TERM USER` alone |

The six reads call `os.LookupEnv` themselves, and the three packages have no
tests. The Vault read through the daemon was the client's: a job's credentials
are resolved in the client that plans it, whatever runs the job.

**What it gains.** The first part: the hazard chapter 55 removed from the CSV,
a name sent as a password when its variable is unset, leaves the three backends
that keep it; their messages name the variable; an empty variable is one rule
where Redis sent an empty `AUTH` and Vault called it missing; and the three
packages gain tests. It changes no value while the provider reads the process
environment. The helper: a site's script fetches secrets at invocation, from a
password manager, a vault's own client, or a keyring, into karvi's memory alone.
Today a secret reaches karvi from a file at rest (a credential CSV, a
`.cloginrc`), from the shell's environment (`export`, or `eval "$(script)"`,
which every program the shell starts inherits; karvi's own children receive
`HOME`, `USER`, `LOGNAME`, `PATH`, and the allow-list), from the prompt (a
terminal, once per field per invocation), or from Vault or Redis, whose token is
itself a variable. The unattended collection, `crun --all --no-daemon` under a
timer or cron, needs a backend that answers without a prompt
([`docs/COLLECTION.md`, section 7](COLLECTION.md#7-the-schedule)), today a file
at rest or a variable in the unit.

**What it waits on.** Nothing: the one lookup is the helper's door. The
ROADMAP's question whether the daemon may run the helper for an unattended job
is answered by the code: the daemon resolves no credential, and an unattended
collection is a client, so the helper runs where resolution runs.

**At the operator's questions.** Nine, on the backends and the fallback,
answered on the lab:

- A Redis or Vault backend is asked only when a policy's `backend-sequence`
  names it; both defined and named by none, a device took `NETUSER` and
  `NETPASS`. Their variables hold the login to the store, not the device's
  credential: Vault always needs its token (`token-env`, default `VAULT_TOKEN`);
  Redis needs a variable only for a server that asks for a login, an open
  server, one with a password (`auth-password-env`), or one with users
  (`auth-username-env` beside it), each over TLS by default. The record, chosen
  by the operator's name after the backend's transform, gives the username, the
  password, and the enable password (Redis's hash fields `username`, `password`,
  `enable_password`; Vault's `username-field`, `password-field`,
  `enable-field`). Three devices through one backend made three Redis logins and
  reads, or three Vault reads, the answers merged into one grant.
- The token is read when a device's sequence reaches Vault: a device answered by
  an earlier CSV row ran with `VAULT_TOKEN` unset, and `config validate` reads
  none. Unset, the device stops, and the job with it, at planning, with
  `NETUSER` and `NETPASS` exported and untried; a wrong token is
  `vault_http_error` (HTTP 403), exit 6; no record at the path is not found, the
  device moving on to the fallback.
- A device's policy is the first matching `[[credential-policy-map]]` rule (an
  `address-cidr` rule by its longest prefix); its `backend-sequence` is the
  precedence, where a backend's answer ends the walk, its not finding moves on,
  and its failure stops the device. Then the platform's fallback: `["netvars",
  "prompt"]` for the network built-ins, `["keys"]` for `linux`. At a terminal,
  three devices and `NETUSER` exported asked `Password for 3 targets:` once, at
  planning, `backend=interactive-tty` on each.
- `NETUSER`, `NETPASS`, and `NETENABLE` are read only when no backend of the
  device's policy answered, and never fill a field a backend's answer left
  blank: a CSV row with a blank enable cell, `NETENABLE` exported, reached the
  device and failed, `privilege_failed: the device asked for an enable secret
  after "enable" and the credential has none`, or under `requires-enable` was
  `credential_enable_missing` at planning. A store takes a `NET*` value by
  naming it: a CSV cell `env:NETENABLE` (a bare `NETENABLE` cell is sent as the
  text, and the device stayed at `Router>`), an env backend's
  `enable-var-template = "NETENABLE"`. The prompt asks for an enable secret only
  under the platform's `requires-enable`, which no built-in sets: `Enable
  password for d1:`.
- `NETSUDO` is read by nothing: `sudo` with a password is designed
  ([`docs/DESIGN.md`, section 5](DESIGN.md#5-transports-and-the-device-session))
  and not built, and goes to the ROADMAP's Later list at the operator's word.
- `matched_on` is a credential's provenance, in each command record, the
  manifest, the grant, and `--debug`, and part of what merges two devices'
  grants. Its `source` is a file's path, a store's record, or a built-in
  source's name; Redis's is the text `redis-key-digest-not-implemented`, in
  every record, and `value_digest`, declared beside it and in the credential
  package's schema, is set by nothing and read by nothing.
- The templates' `%s` came from the specification, which gave
  `key-template="netdo:credential:%s"` and `username-template = "svc.%s"` beside
  configuration macros, `%name%` filled at load, and never said how the two
  meet. Each template is Go's `printf` given the operator's name: in a formula's
  `username-template`, the dry run named:

| `username-template` | Beside it | The username |
|---|---|---|
| `%s-adm` | | `netops-adm` |
| `svc` | | `svc%!(EXTRA string=netops)` |
| `svc-%d` | | `svc-%!d(string=netops)` |
| `%s-%s`, `%s-50%` | | refused: `config_macro_undefined: undefined macro %s-%`, `… %s-50%` |
| `%user%` | | refused: `undefined macro %user%` |
| `%user%` | `[macros] user = "fixed"` | `fixed%!(EXTRA string=netops)` |

A Redis `key-template = "karvi:shared"`, one record for every operator, asked
for `karvi:shared%!(EXTRA string=netops)` and a Vault `path-template =
"karvi/shared"` for the same, neither found, the device on to the prompt.

**Its issues, one at a time:** the three backends' reads on the one lookup, and
the operator's name in their templates; their `env-indirection` flags; then five
found on the way, which the operator agreed to take in this chapter:
`auth-username-env` read by nothing without `auth-password-env` (no `AUTH` was
sent), the configuration's variable names unchecked at load (`token-env = "VAULT
TOKEN"` and `auth-password-env = "redis-pass"` valid), Redis's
`matched_on.source`, Vault's defaults filled in by `Resolve` while devices
resolve in parallel (from the code), and the unread `value_digest`; then the
helper's own: when it runs, the names it may set, its output's grammar, the
executable's checks, environment, timeout, standard error, and exit, and its
configuration beside the helper protocols operators know; and, found while
designing them or at the operator's word, refusals said without colour at a
terminal, the operator-keyed stores' answers read once and held, and TLS to the
stores; and, found while building, an empty value, what a helper leaves
running, and colour turned off for one invocation and never written into a
file; and, found while writing its documents, the removed flags' hint.

**Issue 1, the reads on the one lookup and `%operator%`, agreed.** On the lab
build, with the flags off: the env backend answers when any of its variables is
set, a blank password `credential_password_missing` and a blank username
`credential_incomplete`, all three set and empty `credential_incomplete`, none
set the fallback; Redis given `auth-username-env` naming an unset variable sent
`AUTH` with an empty username; Vault with no `token-env` read `VAULT_TOKEN`.
The rule, in two parts. *The operator's name.* `%operator%` is a built-in
macro, the operator's login name from the password database, filled when the
configuration loads in every value of every layer, as a site's macro is, the
digest and `config show` the filled values. Seven keys keep it as written for
the backend: the env backend's `username-var-template`, `password-var-template`,
and `enable-var-template`, Redis's `key-template`, Vault's `path-template`, a
formula's `username-template`, and a policy's `username-template`; there it is
filled when the backend is asked, with the name after the backend's `operator`
transform, the key being filled deciding, so a site's macro holding
`%operator%` keeps it in one of those keys. Every `%operator%` is replaced, as
text, and a template without one is used as written: `karvi:shared`,
`SRV_USER`. `%s` is text; the defaults are `karvi:credential:%operator%` and
`karvi/%operator%`. `[macros] operator` is refused at load,
`config_macro_name_reserved` (exit 2), and `%Operator%` is an ordinary macro. A
store's answer is data and is never expanded: a username `%operator%` from a CSV
cell or a Redis field is sent as written, as `%s` and `%HOME%` are today. *The
one lookup.* The env backend's three variables, Redis's two, and Vault's token
are read through `ResolveRequest.LookupEnv`, the resolver's one lookup, and
`os.LookupEnv` leaves the three packages; a request without a lookup reads no
variable. The env backend's rule stays. A variable the configuration names for
Redis or Vault (the token, the password, the username when its key is set),
unset or empty, is `credential_env_missing` (exit 6), read before any
connection, naming the backend, the key, and the variable: `credential backend
v: token-env: VAULT_TOKEN is not set`. `redis_auth_missing` and
`vault_token_missing` retire into it in v0.30.0. The three packages gain tests,
and OPERATIONS gains the Redis and Vault backends and the configuration's
macros, which no document an operator reads describes. A configuration that
still writes `%s` reads it as text, under the operator's stance on breaking
changes: an env backend's variable `KARVI_%s_PASSWORD` is never set, a Redis key
or Vault path finds no record, and a formula sends `%s-adm`. *Not taken:* `%s`
kept (`printf` exposed, a fixed name broken); one value everywhere, the name at
load (a backend's `operator` transform no longer reaching its templates); a
placeholder outside the macro syntax, `{operator}` (two placeholder styles in
one file); `%user%` (the device's username everywhere else); `%s` refused in
the seven keys (a guard for an upgrade); a store's answer expanded (a password
holding `%operator%` changed, a second reference form in data). Noted and left:
a blank username from the env backend, Redis, or Vault is
`credential_incomplete`, where a CSV row's or a `.cloginrc`'s is the operator's
own name.

**Issue 2, the three backends' `env-indirection` flags, agreed.** On the lab
build, under a field's flag each of the three backends sent the name
`NETPASS_NYC` as the password when the variable was unset (exit 108), and a
Redis record's real password `USER`, the device accepting that text, was
replaced by the value of the variable `USER`; without a flag a Redis password
field `env:NETPASS_NYC` and a Vault enable field `env:NETENABLE` were sent as
the text, `authentication_failed` and `privilege_failed`. Under a flag a field
is a name or a value as the environment happens to say, and without one a store
cannot name a variable, where the operator's rule is that a store takes a `NET*`
value by naming it. The keys `env-indirection.username`, `.password`, and
`.enable-password` leave the registry and are refused as removed in v0.30.0 on
any `[credential-backend.NAME]`, `config_key_removed`, as the `sqlite` keys are,
the hint that a Redis or Vault field names a variable as `env:NAME` and an env
backend's template names its variable; chapter 55's refusal of them on a `csv`
backend is this one rule. A Redis or Vault record's username, password, or
enable password field (Redis's fixed field names, Vault's `username-field`,
`password-field`, and `enable-field`) whose value, trimmed, begins with `env:`,
the prefix's case ignored, is a reference to the variable its rest names, read
through the one lookup by the CSV's own functions, `envindirect.Reference` and
`Read`; an unset or empty one is `credential_env_missing`, naming the backend,
the record, the field, and the variable (`credential backend r:
karvi:credential:netops password: NETPASS_NYC is not set`); any other value is a
literal, and a password that begins with `env:` lives in a variable and is
named. A reference whose rest is not a portable variable name is the record's
form wrong, read at resolution and not at load: the store's own code for a
malformed record, `redis_malformed` or `vault_response_malformed` (exit 6),
their descriptions widened, naming the backend, the record, and the field and
never the value. The env backend's flags go with nothing in their place: a
variable's value is the value, `env:X` the text `env:X`, and its template names
the variable (`enable-var-template = "NETENABLE"`). The three backends'
`indirect` functions and fields and the resolver's flag reads go. *Not taken:*
the flags kept (two rules for one need, the hazard kept); the flags kept with an
unset name failing (every field of the column a name); no reference in a store
(a store unable to name `NETENABLE`); `env:` in the env backend's values (a
variable naming a variable, which its template does); a new code for a bad
reference in a store (a third code where each store has one for a malformed
record).

**Issue 3, found: keys a backend's other keys leave unread, agreed.** On the lab
build each of these is `valid: true`: Redis's `auth-username-env` alone, read by
nothing, no `AUTH` sent; a client certificate without its key, Redis's under TLS
and Vault's, refused only when a device reaches the backend,
`redis_client_cert_key_unpaired` and `vault_client_cert_key_unpaired`, exit 6;
Redis's `ca-file`, `client-cert-file`, and `client-key-file` under `tls =
false`, none of the files existing, unread and the run exit 0; a Vault `ca-file`
beside an `http://` address, read for a connection that uses no TLS,
`vault_tls`, exit 6. Each is chapter 55's issue 6 again, a setting the operator
takes to be in force that is not. A key that the backend's other keys leave
unread is refused when the configuration loads, `config validate` included,
under `config_credential_backend_key_unsupported` (exit 2), its description "a
key its type does not read, or its other keys leave unread", the message naming
what the key needs: Redis's `auth-username-env` without `auth-password-env` (`is
read only beside auth-password-env`); Redis's or Vault's `client-cert-file`
without `client-key-file`, or the reverse (`is read only beside
client-key-file`); Redis's three TLS files under `tls = false` (`is read only
under tls = true`); Vault's three TLS files with an `address` that is not
`https://` (`is read only for an https address`).
`redis_client_cert_key_unpaired` and `vault_client_cert_key_unpaired` retire
into it in v0.30.0, and their branches, which no configuration can reach, go.
Whether a named file exists stays a question of the run: `config validate` opens
no credential file. *Not taken:* the case found alone refused (the other four
kept); a code of its own (chapter 55's one code for a key not in force); a
warning; the files checked at load.

**Issue 4, found: the configuration's variable names, agreed.** On the lab build
each of these is `valid: true`: Vault's `token-env = "VAULT TOKEN"`,
`vault_token_missing` with `VAULT_TOKEN` exported; `token-env = "KARVI-TOKEN"`,
the variable set by `env(1)` and dropped by the shell between it and karvi;
`token-env = ""`, silently `VAULT_TOKEN`; an env backend's
`password-var-template = "KARVI-%s-PASSWORD"`, its variable never arriving, and
`password-var-template = ""`, reading nothing; Redis's `auth-password-env =
"redis-pass"`. A name that is no portable variable name cannot reach karvi
through a shell, where an `env:` cell's name is checked when the file loads.
`token-env`, `auth-username-env`, and `auth-password-env` must each be a
portable variable name, letters, digits, and underscores, not beginning with a
digit; anything else, `""` included, is refused when the configuration loads,
`config validate` included, `config_credential_backend_variable_invalid` (exit
2), quoting the value, a name and no secret (`"VAULT TOKEN" is not a variable
name … for credential-backend.v.token-env at …`); a key left out says none, or
for Vault the default. An env backend's three templates are checked at load with
each `%operator%` stood in by a letter (`KARVI_%operator%_PASSWORD` passes,
`KARVI-%operator%-PASSWORD` and `""` do not), and when the backend is asked with
the operator's name after its transform: a name that is then no variable name
(`KARVI_j.smith_PASSWORD`) stops the device at planning under the same code,
naming the variable and the remedy, a transform's `replace-chars`, where today
it is silently unset and the device moves on. Redis's `key-template`, Vault's
`path-template`, and the two `username-template` keys name no variable and are
not checked. *Not taken:* the names unchecked (a key that can never work,
valid); the operator's name checked at load (a shared configuration refused for
`j.smith` though no run of theirs reaches the env backend); `""` kept as none or
the default (two spellings); the computed name silently unset (the device on to
`NET*` or the prompt, nothing said); `config_credential_backend_key_unsupported`
(a key not in force, where this one is in force and names nothing).

**Issue 5, found: Redis's `matched_on.source`, agreed.** Every Redis credential
on the lab build carries `"source": "redis-key-digest-not-implemented"`, in each
command record and in the manifest's grant, where three devices' credentials
merged into one; Vault's names the path it read, `v1/secret/data/karvi/netops`.
The specification described `matched_on` as the category, a lookup key's digest
or safe value, the matched pattern, and the source record, and the Redis backend
wrote a note that the digest was not done. A Redis credential's `source` is the
key the backend read, its `key-template` with `%operator%` filled after the
transform (`karvi:credential:netops`, or `karvi:shared` for a fixed key), as
Vault's is its path; it goes wherever `matched_on` goes, the records, the grant,
and `--debug`'s `matched_source=`, and the devices a policy sends to one Redis
backend read one key, so their grants merge as before. OPERATIONS's Redis and
Vault sections say what `source` holds. *Not taken:* a digest of the key (no
secret, and nothing would consume it); the field dropped for Redis (the one
store whose records do not say where a credential came from); the address or
database added (the record's `backend` names the backend).

**Issue 6, found: Vault's defaults written during resolution, and the values
beside them, agreed.** On a lab copy of the tree, `go test -race` calling the
Vault backend from eight goroutines, as the planning pool calls a backend for
several devices, built as the resolver builds it for a table with no
`path-template`, reported a data race: `Resolve` writes the default
`PathTemplate` into the backend every device shares (`backend.go:43` and `:44`),
on every Vault run of two devices or more under the default; the value is the
same each time, and the race is still undefined. Beside it, on the lab build,
each of these is `valid: true` and silently the default: Redis's `tls =
"false"`, a string, TLS on and a TLS hello sent to a plain server,
`redis_unavailable`; `database = "2"`, no `SELECT`; `database = -1`, `SELECT -1`
sent; `connect-timeout = "abc"`, and Vault's `"0s"` (`"-1s"` validating too),
the default timeout, which `Resolve` then writes, the same race; Redis's
`address = 6380`, an integer, `redis_address_missing` at resolution; Vault's
`token-env = 5`, `VAULT_TOKEN`; an env template `1`, reading nothing. The
backend table's keys have no kinds at load, and the resolver's readers fall back
to a default without a word. Each key of the env, Redis, and Vault types has a
kind, checked when the configuration loads, `config validate` included: a
string, but `tls` a boolean, `database` an integer of 0 or more, and
`connect-timeout` a duration above zero; a wrong kind is `config_type_error`, an
unparsable duration `config_duration_error`, a negative one
`config_duration_negative`, and a negative `database` or a zero timeout
`config_value_out_of_range`, each exit 2. Redis's and Vault's `address` is
required and well formed, Redis's `host:port`, Vault's an `http://` or
`https://` URL with a host, else `config_credential_backend_address_invalid`
(exit 2), missing or malformed; `redis_address_missing` and `vault_address`
retire into it in v0.30.0. The defaults are set once, where the resolver builds
the backend (Vault's mount, path template, field names, token variable, and
timeout; Redis's key template and timeout), and `Resolve` reads its backend and
never writes it, its default branches gone and the race with them. The tests:
`Resolve` leaves its backend as built (failing today without `-race`), a
concurrent `Resolve` under `-race`, and each value above refused at load. *Not
taken:* the race fixed alone, by a lock or the one default moved (the silent
defaults kept); a warning (the setting not in force left in the file);
`connect-timeout = "0s"` as no timeout (a read at planning that never ends); a
code per key. At the operator's word, the optional `ca-file` and client
certificate under TLS are to be revisited in this chapter.

**Issue 7, found: the unread `value_digest`, agreed.** `credentials.Match`
declares `ValueDigest` (`value_digest`, omitted when blank) and the credential
package's envelope schema lists it among a match's optional properties; no code
sets it and nothing reads it, the command record's `matched_on` written by hand
without it, so no grant, plan report, or package has carried it. It is the
specification's lookup key digest, as Redis's placeholder was (issue 5).
`ValueDigest` leaves `credentials.Match` and `value_digest` the schema's `match`
definition. The credential package's counter stays 2: `credkey` joined the same
definition as an optional property with no move, and an optional property no
package ever carried leaves no byte of the wire changed, every package valid
before valid after and the reverse. The package test that validates a package
against the schema gains a match carrying `value_digest`, refused
(`additionalProperties: false`), which fails today. *Not taken:* the counter
moved (a change no package can show); the field kept for a later digest (an
unread value waits for no reader).

**Issue 8, when the helper runs, agreed.** In the tree, credentials are resolved
in the client alone, in three places: the planner, for `command`, `run` (its dry
run and a run through the daemon included), and `crun`, its twin for a run sent
to the daemon, and `login`'s resolver; `config validate`, `daemon`, `job`,
`prune`, and `version` resolve none, and the daemon resolves nothing. Chapter 55
left the lookup without an error, the helper a step before resolution whose
values the lookup reads. A stream resolves per job: at a pseudo-terminal, a
stream of two jobs, `NETUSER` exported and `NETPASS` not, asked `Password for
d1:` at each `--go`. When a helper is configured, an invocation that resolves
credentials runs it once, at its first credential step, before any backend or
fallback is asked, and holds its values for the invocation, every lookup reading
them; it runs whether or not a device ends up reading a variable, since
configuring it is the operator's choice to run it, and an invocation that
resolves no credential, and the daemon, never run it. A stream runs it at its
first job's credential step and holds its values for every later job, and the
first job after a `--restart` runs it again, so rotated secrets are fetched
without leaving the stream; a stream that sends no job never runs it. A failure
refuses that invocation, or that stream's job, at planning, before any device is
reached (its code is issue 11's); nothing is held, the failed job is not sent
again, and the next job the operator sends runs the helper again, as a command
run again would; within one job it runs once, never per device, on a second
planning pass, or as a retry. *Not taken:* per device, given the device's name
(a script that answers per device is a credential backend, a type of its own);
lazily at the first lookup (the lookup takes no error, and a failure would land
on whichever device asked first); per job in a stream, as the prompt asks (a
helper that unlocks a password manager asking at every `--go`); at the stream's
start, before any line (an unlock asked for a stream that may send nothing); a
failure held until `--restart` (a stream outlives the cause, and `--restart`
empties the draft); the daemon running it (it resolves nothing). At the
operator's word, the helper's values held for the invocation are to shape how
the operator-keyed stores are asked: a Redis or Vault answer read once and held,
not read again for each device of a thousand-device job, to be taken up in this
chapter.

**Issue 9, the helper's names, its configuration, and its failures, agreed.** In
the tree the one lookup is read for names of every kind: `NETUSER`, `NETPASS`,
and `NETENABLE` by the fallback, any name by an `env:` cell or field, the env
backend's template names, Redis's two login variables, and Vault's token; the
configuration's `KARVI__*` variables are read apart, from the process
environment, when it loads. The helper may set any portable variable name, and
its values reach the credential readers alone, through the lookup: they
configure nothing, enter no child's environment, and reach the daemon only
inside the sealed credentials. A name it sets overrides the process
environment's silently, an override the operator expects; `--debug` names the
path it ran and the names it set, never a value. Three keys, beside
`creds.interactive-prompt`: `creds.helper` (string, default `"karvi-credh"`),
`creds.helper-enabled` (boolean, default `true`), and `creds.helper-unavailable`
(`skip`, `warn`, or `fail`, default `skip`). A `creds.helper` without a `/` is
that name in the directory of the running karvi executable, where
`karvi-askpass` is found (the executable a link names, not the link's
directory), never searched on `PATH`; any other value is a place, as every path
key is: `~/` under the operator's home, an absolute path as written, a relative
path from the working directory (`./credh` the file in it, since `credh` alone
is beside karvi), each made absolute at load so `config show` prints the file
that runs; `~otheruser` is refused as for every place. A site restricts the
helper by locking the key. An enabled helper that cannot be run, no file at its
path or one the operator cannot execute, is passed by silently under `skip`, so
a site that has placed no `karvi-credh` sees nothing; under `warn` a warning
names the path and the reason first; under `fail` the invocation is refused at
planning, before any device, `credential_helper_unavailable` (credential, exit
6), naming the path and the reason. A file present but unsafe is never
unavailable (issue 11). A helper that ran and exited non-zero refuses the
invocation at planning, `credential_helper_failed` (credential, exit 6),
whatever `creds.helper-unavailable` says: karvi never proceeds without the
values of a helper that failed. `--no-credh`, accepted by `login`, `command`,
`run` (its dry run included), `crun`, and `stream`, sets `creds.helper-enabled =
false` for the invocation in the flags layer, as `--workers` sets its key, the
process environment then read as today; a site that locks the key refuses it,
`config_lock_violation`, exit 3. In a stream it is a run option like any other:
on the stream's command line it covers every job, as a draft line the jobs whose
draft holds it, which neither run nor read the helper. A site that locks
`creds.helper-enabled` to `true` and `creds.helper-unavailable` to `fail` makes
its helper mandatory. The name, chosen by the operator from `karvi-credh`,
`karvi-credenv`, `karvi-crede`, `karvi-plugin`, `karvi-auth`, `karvi-env`,
`karvi-cvars`, `karvi-cv`, `karvi-ch`, `karvi-credhelp`, and `karvi-credhelper`:
an off-switch should say exactly what it skips, a program run while every other
source stays; a name for the variables (`credenv`, `cvars`, `cv`, `env`) makes
`--no-…` read as "read no credential variables"; `auth` is the record's word for
how a session authenticated, `env` a backend type, `plugin` a general word for
one narrow role, `ch` read as the platform's `channel`, and `help` a word of
karvi's command line (`--help`, `karvi config help`), so `credhelp` reads as
help about credentials; the parser's prefix matching makes any long option short
to type. *Not taken:* the credential names alone (the `env:` cells, the tokens,
and the env backend out of the helper's reach); the process environment winning
(a stale export defeating the helper); a warning for a shadowed export; a
refusal when both set a name; a declared list of the helper's names; `PATH`
searched (a different executable per shell); a restricted path (a second rule
beside the place rule every path key takes, where the site's lock is the
restriction); `./` required for every path below the working directory (a rule
the shell does not have); a `required` boolean, as credential files have (no
warning level); proceeding after a non-zero exit.

**Issue 10, the grammar of the helper's output, agreed.** Evaluated by dash and
bash in an empty environment, the lines a helper might print: inside double
quotes a backslash escapes `"`, `\`, `$`, and `` ` `` and is kept before
anything else (`"p\w"` is `p\w`); `$word`, unquoted or double-quoted, is
expanded (`"pa$word"` is `pa`), `'pa$word'` and `"pa\$word"` are `pa$word`;
`export A=a b` drops `b`; `A=a echo INJECTED`, `export A=x; echo INJECTED`, and
`export A="$(echo INJECTED)"` each ran `echo`; `export A=~/x` is `~/x` to dash
and the home to bash. The output is read as text, line by line, and never given
to a shell, and a line karvi accepts means what both shells give it under
`eval`, so a site tests its helper with `eval "$(karvi-credh)"`. A blank line is
skipped, and so is a comment, its first non-blank character `#`. Any other line
is an optional `export` and one or more assignments separated by blanks, each a
portable variable name, `=` with no blank on either side (`NETPASS = x` is
refused, a shell running a command `NETPASS`), and a value: unquoted, of
letters, digits, and `_ . , : / @ % + = -` alone; double-quoted, blanks and `; |
& #` literal, `\"`, `\\`, `\$`, and `` \` `` the four escapes, any other
backslash kept, and a bare `$` or `` ` `` refused; single-quoted, every
character as written but `'`; or empty (`NETPASS=`, `""`, `''`), set and empty.
Several assignments on a line are each taken, as a shell takes them; a trailing
comment after blanks is ignored, as a shell ignores it. A value holds no control
character, a tab and a carriage return included; other bytes are kept as
written. Refused, and the run stopped at planning before any device,
`credential_helper_output_invalid` (credential, exit 6), naming the helper's
path, the line number, and the reason and quoting nothing from the line (it may
be a secret): a blank on either side of `=`, an unquoted special character, a
bare `$` or `` ` `` in double quotes, a control character, a word that is no
assignment (`export NETPASS=a b`, `NETPASS=a echo x`), a name assigned twice in
the output (both line numbers), and output past 64 KiB or a line past 4 KiB. An
empty output is valid. A line karvi cannot read never lets an exported value
through in its place: the helper's override (issue 9) holds only for a line it
reads. *Not taken:* evaluating with a shell (the output running commands); the
rest of the line taken verbatim (`export NETPASS="x"` a password with quotes,
unlike `eval`); blanks around `=` trimmed (not what a shell does); `$` expanded
from karvi's environment (karvi a shell); `~` unquoted (the shells disagree);
the last assignment winning (a script's mistake hidden); a line karvi cannot
read dropped silently (a stale export read in its place); a line's text in the
error.

**Issue 11, the helper file's checks, agreed.** A credential file is checked on
the descriptor karvi opened, so the file checked is the file read: on the lab
build a group-writable CSV was `credential_file_mode_unsafe` and a symlink to a
0600 one `credential_file_symlink_rejected`, exit 6, the 0600 file bound; a
shared one must be exactly 0640 (0660 and 0600 were
`credential_file_shared_mode_invalid`), its owner reading and writing, the
operators' group reading, so that no operator changes the credentials every
other operator's runs use. At the operator's question, what ownership and write
status risk when the operator may read or run the file anyway: the checks guard
against the other accounts of a shared host. On this host, under the shell's
umask 0002, a script given `+x` is 775; a second account in the operator's
group, unable to read a stand-in password store (0600), read a 0664 credential
CSV directly, and edited a 0775 helper that fetched from the store, the edit
replacing the file with one the second account owned through the group-writable
directory; the operator ran the helper, its output unchanged, and the second
account read the secret it had captured. At 0600 and 0755, in a 0755 directory,
it could neither read the CSV, write the helper, nor create a file beside it. A
credential file holds secrets, so others reading it is its risk; a helper holds
none and runs as the operator with the operator's access, so others changing it
is its risk. karvi opens the file `creds.helper` names, a symlink at the path
refused unless `security.allow-credential-symlinks` is on, as for a credential
file, and checks the opened file: a regular file, owned by the operator, root,
or a name in `security.approved-admin-users`, and writable by neither its group
nor others (0700, 0750, and 0755 pass, 0775 and 0777 do not); one the operator
cannot execute is unavailable (issue 9). The file checked is the file run: karvi
runs it through the descriptor it checked, which the build confirms for a script
that begins with `#!`. A failed check is a credential file code, its description
widened to the helper and its message naming `credential helper PATH`:
`credential_file_symlink_rejected`, `credential_file_not_regular`,
`credential_file_owner_uninspectable`, `credential_file_owner_mismatch` (owner
neither the operator, root, nor an approved administrator), and
`credential_file_mode_unsafe` (`writable by group or others; remediation: chmod
go-w PATH`), each exit 6 whatever `creds.helper-unavailable` says. The
directories on the path are not checked, as for a credential file: a file
replaced through a writable directory must still pass the owner and the mode.
*Not taken:* no checks, as git's credential helpers and `SSH_ASKPASS` have (a
site's executable named by a configuration a shared tree carries); the
credential file's exact mode (an executable needs `x`, and 0755 holds no
secret); group write allowed under a private group (karvi cannot know the
group's members); every directory checked, as OpenSSH checks an
`AuthorizedKeysCommand` (no karvi file takes that rule, and the opened file's
owner and mode refuse a substitute); symlinks always followed (a second rule
beside the key).

**Issue 12, how the helper runs, agreed.** karvi's child filter passes a child
`HOME`, `USER`, `LOGNAME`, `PATH`, and the allow-list (`LANG`, `LC_ALL`,
`LC_CTYPE`, `TERM`, `COLORTERM`, `SSH_AUTH_SOCK`), and drops the rest of this
session's environment, `DBUS_SESSION_BUS_ADDRESS` (a desktop keyring's client)
and `XDG_RUNTIME_DIR` (where agents keep their sockets) among it; a stand-in
helper under `set -x`, as a site debugs a script, wrote `+ v=S3cret` on standard
error, its standard output the one clean line; Ctrl-C at a karvi prompt is exit
113, the code of any cancellation. The helper runs with the operator's
environment, karvi's as karvi received it, unfiltered: it is the operator's
program, run as if typed in their shell, and fetching a secret needs the
session's agents, bus, and client settings; `ssh` and the daemon keep the
filter. It takes no argument; its standard input is `/dev/null`, so a stream's
lines or a piped command file never reach it, and a helper that must ask (a
passphrase, a push approval) opens the terminal itself, as `pinentry` does,
before karvi's own prompts and, in a stream, while no line is read; its working
directory is the operator's; it runs in karvi's process group, the terminal's
foreground one, so it can read the terminal and Ctrl-C reaches it with karvi,
the invocation then ending with exit 113 as at any other moment of planning. A
new key, `creds.helper-timeout` (a duration, default `2m`, from `1s` to `1h`),
leaves time to type a passphrase or approve a push; past it the helper is sent
SIGTERM and, two seconds on, SIGKILL, and the invocation is refused,
`credential_helper_failed` (`did not exit within 2m`). Its standard error is
discarded, never shown or logged, and a failure's message says to run it by hand
to see its message. Exit 0 has its output read (issue 10); anything else is
`credential_helper_failed` (exit 6), naming the path and the status or the
signal, and a failed helper's output is never read. The values are held as
secrets: the raw output overwritten once parsed, each value kept in memory for
the invocation, or the stream until `--restart`, and cleared at its end, never
logged, never in `--debug` (the names alone), and never in a record or the plan
but as the credentials the readers build from them, sealed as today. *Not
taken:* the filtered child environment (a helper that unlocks a keyring or
reaches an agent failing where it works by hand); an allow-list key of the
helper's own (a list learned from its failures); standard input passed through
(a stream's next lines consumed); a process group of its own (no terminal to ask
at); standard error shown, always or on a failure (a trace printing the secret);
no timeout (a helper hung on a dead agent holding the run, and a timer's
collection). At the operator's word, every message the helper's path gives, its
warning, its refusals, and its notices, is said as karvi says its others at a
terminal, in their colours. On the lab build, at a pseudo-terminal, a
configuration warning is in the warning colour, a device's failure line during a
run in the failure colour, and a refusal at planning, `vault_token_missing` and
every other, in none.

**Issue 13, found: refusals without colour at a terminal, agreed.** At a
pseudo-terminal on the lab build a configuration warning is in the warning
colour and a device's failure line during a run in the failure colour, while a
refusal at planning (`vault_token_missing: 1 of 1 targets failed …`) and a
stream's dropped line (`stream line 1 dropped: cli_option_unknown: …`) are in
none. Every refusal is printed by one of two functions, `reportError` (107 call
sites) and `printResultError` (5), and the display has an error role,
`display.colors.error`. A refusal that ends the invocation, the code and its
message, is said in the error colour, and a line a stream drops and goes on from
in the warning colour, under the display's rules: at a terminal alone, so a
redirected stream, a suite, or a log receives no escape; `display.color`,
`display.theme`, and `display.colors.error` from the configuration, or the
built-in defaults for a refusal before it is read; `--nocolor` and `NO_COLOR`
turning it off. The helper's warning goes through `WriteWarning`, as the
configuration's warnings do. DISPLAY-CONFIGURATION's colour roles say that
refusals take the error role. *Not taken:* the helper's refusals coloured alone
(its errors unlike every other beside them); a role of its own for refusals (the
error role means failed); refusals left plain (the line an operator most needs
to see).

**Issue 14, the helper beside the protocols operators know, agreed.** git's
credential helper protocol, run with a stand-in helper, writes a request on the
helper's standard input (`protocol=ssh`, `host=sw-nyc-01`) and reads `key=value`
lines back, the value unquoted to the end of the line, one credential per call
for one host; `SSH_ASKPASS`, which karvi uses through `karvi-askpass`, gives a
program one prompt and reads one answer. karvi's helper takes no request and
prints any number of named values once per invocation, as `export` lines a site
tests with `eval`: its own protocol, issue 10's grammar, with no git or askpass
mode, and a site whose secrets sit behind `git credential`, `pass`, a keyring,
or a vault client writes a `karvi-credh` that asks them. A helper that asks the
operator, a PIN or a push approval, asks on `/dev/tty`, as `pinentry`, `sudo`,
and `ssh` do: run as karvi will run it at a pseudo-terminal, a stand-in that
asked on `/dev/tty` showed its prompt, took the PIN unechoed, and printed the
one line karvi read and never displayed; given a wrong PIN it wrote its reason
to `/dev/tty` and exited 1; one that asked on standard error showed nothing, its
prompt discarded with the stream, and one that asked on standard output put its
prompt into the output, which issue 10 refuses. karvi reports that a helper
failed, its path and its exit status, and not why: a reason the operator should
see the helper writes to `/dev/tty`, and with no terminal, under a timer, the
documents say to run it by hand. `examples/karvi-credh` is a commented POSIX
`sh` helper whose core is one quoting function, a value in double quotes with
`\`, `"`, `$`, and `` ` `` escaped, printing `NETUSER`, `NETPASS`, and
`NETENABLE` from `pass show`, with commented lines for `secret-tool lookup`,
`git credential fill`, and `vault kv get -field`, and showing the prompt and a
failure's reason on `/dev/tty`; `examples/README.md` gives its row and says to
install it where it is to run (`install -m 0755 examples/karvi-credh
/usr/local/lib/karvi/credh`, `creds.helper` naming it), the package never
installing a `karvi-credh`, since the default stays absent until a site places
one. A test runs the example's quoting function over hard values (blanks, both
quotes, `$`, `\`, `` ` ``, `#`, `;`) and requires karvi's parser and `sh -c
'eval …'` to read the same values. OPERATIONS gains "The credential helper";
ERROR-CODES, DESIGN, ARCHITECTURE, `examples/config.toml`, the ROADMAP, and the
CHANGELOG follow. *Not taken:* a git protocol mode (a request per host, where
karvi's readers ask by name and one run serves them all); an askpass mode (one
prompt, one answer); no example (each site's own quoting, where mistakes are
made).

**Issue 15, at the operator's word: Redis and Vault answers read once and held,
agreed.** On the lab build, a dry run of 40 inventory devices made 40 Redis
logins and reads (`AUTH`, `HGETALL`), or 40 Vault reads, in 1.3 seconds; with
Redis at an address that never answers and `connect-timeout = "1s"`, every
device waited out its own timeout, 16 at a time, the planning pool's width, and
the job was refused after 3.0 seconds, `redis_unavailable … 40 of 40 targets
failed`; at the default timeouts a 2,500-device job against an unreachable store
would be refused after about five minutes for Redis (2 seconds each) or thirteen
for Vault (5 seconds). The env, Redis, and Vault backends are operator-keyed:
their request is the operator's name after the backend's transform, the same for
every device, the policy's name stamped on the credential by the resolver after.
An operator-keyed backend is asked once per resolver, once per invocation or per
job of a stream, and its answer held for every device the policies send to it: a
credential, each device given its own copy, as the CSV gives copies of its rows,
so that sealing one grant leaves the held answer whole; not found, every device
moving on without asking again; a failure, every device given it without asking
again, a dead store costing one timeout. Devices resolving in parallel wait for
the one read, as `credfile.Cache` holds a CSV's rows; a formula over Redis or
Vault takes its source's held answer; the credentials, `matched_on`, and merged
grants are as before. A stream asks per job, as a CSV is read per job, so a
password rotated in the store reaches the next job without `--restart`, the
helper's values alone held across jobs (issue 8), since only the helper may ask
the operator. Tests: a counting Redis and Vault give one read for many devices,
and an unanswering store is asked once. *Not taken:* a cache across invocations
(secrets at rest or in a resident process); store answers held across a stream's
jobs (a rotation waiting for `--restart`); failures not held (a dead store
holding a large job for minutes); planning stopped at the first failure (a
change to the planner, where the held failure gives one timeout).

**Issue 16, at the operator's word: TLS to Redis and Vault, agreed.** On the lab
build, against TLS stores, with a site CA and another CA standing in for one the
host trusts (Go's system pool given it by `SSL_CERT_FILE`): a server from the
site CA without `ca-file` was refused, `x509: certificate signed by unknown
authority`, nothing sent, and with `ca-file` naming the site CA read; a server
from the other CA, `ca-file` naming the site CA, was read while the host trusted
the other CA, the token sent to a server the named CA never vouched for, and
refused while it did not; a store requiring a client certificate refused a
client without one (`tls: certificate required`) and took `client-cert-file` and
`client-key-file`, the key at mode 0644 read unchecked; Redis, under TLS by
default, the same. The server's name is checked against the address and TLS 1.2
is the least, and no key skips verification. A new key, `tls-verify` (boolean,
default `true`), on Redis and Vault backends: `true` verifies the server's
certificate chain and its name, the chain leading to a CA in `ca-file` when it
is given, the file then the backend's whole trust, or to the host's trust (the
public roots and the CAs the site installed) when it is not; `false` checks
neither, the connection still encrypted. A self-signed store is verified by
naming its own certificate in `ca-file`: on the lab a self-signed Vault was
refused without it and read with it. `ca-file` under `tls-verify = false`, and
`tls-verify` on Redis under `tls = false` or on Vault with an `http://` address,
are keys left unread, refused at load (issue 3). Mutual TLS stays optional:
given `client-cert-file` and `client-key-file`, a pair, karvi presents the
certificate and every further certificate in the file as its chain, and checks
neither file's permissions, since one certificate may serve a site's machine
authentication, a store may be shared or run by a service account on a host of
its own, and restricting the files is the site's choice as it installs them; a
file karvi cannot read fails as today (`redis_tls_config_invalid`, `vault_tls`).
Plain text, Redis's `tls = false` or a Vault `http://` address, and `tls-verify
= false` are the site's choices, without a warning. OPERATIONS's Redis and Vault
sections say what each setting trusts, that without verification a host on the
path can pose as the store and receive its token or password, and how a site
trusts a self-signed store: best, the certificate file copied from the store's
host; else collected with `openssl s_client -connect HOST:PORT </dev/null
2>/dev/null | openssl x509 -out FILE`, which on the lab took the self-signed
Vault's certificate and a TLS Redis's alike, its SHA-256 fingerprint compared
with the one read on the store's host, then named in `ca-file` with `tls-verify`
left `true`, a dry run reading the store; a replaced certificate is refused
until `ca-file` holds the new one; a store under a private CA is trusted through
that CA's certificate; the file is public, any mode. `examples/config.toml`'s
commented Vault block carries the same lines. *Not taken:* `ca-file` added to
the host's trust, as today (any CA the host trusts vouching for the store); no
way to skip verification; a warning under `tls-verify = false` or plain text; a
permission check on the client key (a site's machine credential as often as a
user's).

**Issue 17, found while building S1: an empty value, agreed.** On the lab builds
of `9b722da` and of S1, a Vault backend whose `mount`, `path-template`,
`namespace`, and three field names were each `""` validated and read
`/v1/secret/data/karvi/netops`, every one silently its default; Redis's
`key-template = ""` read `karvi:credential:netops`; and Redis's `ca-file` and
client pair at `""` validated, the run trusting the host's CAs and presenting no
certificate. At the operator's questions, on the lab build of S1: a setting is
left undefined by leaving its key out, TOML having no null, a fixed key then
taking its built-in default (`config show`'s source `<builtin>`) and a backend's
key the default its backend gives it, a value (Vault's `mount`, `secret`) or
none (Vault's `namespace`); with no configuration file karvi runs on its
built-in defaults, with no backend table, `creds.helper` is `karvi-credh`,
passed by silently under `skip` when absent, so no default gives `""` and an
empty value is always written; `auto` is karvi's word where it computes a place
from a chain, `none` is `sharedroot`'s for consulting nothing, `default` names a
table, a policy, an order, or a colour, and `""` is already none where a key's
default is none (`audit.file`, a display template); a default is never judged, a
Redis backend under `tls = false` or a Vault one at an `http://` address with
nothing else written being valid; and a `ca-file` naming a file without TLS is
refused (issue 3). Layers merge a backend's table key by key: a second file set
`namespace = ""` and `ca-file = ""` over a first file's values and could not
remove either key, so `""` is the only way a later layer, or `--set`, says none
over an earlier one's value, where a key whose default is a value restores it by
writing it (`mount = "secret"`). A key whose default is none takes `""` as that
none, the same as the key left out and never a key left unread (issue 3): the
env backend's three templates; Redis's `ca-file`, `client-cert-file`,
`client-key-file`, `auth-username-env`, and `auth-password-env`; and Vault's
`namespace`, `ca-file`, and client pair. `ca-file = ""` under `tls = false`
passes, and a client certificate beside `client-key-file = ""` is refused for
want of its key. This amends issue 4, which refused `""` for
`auth-username-env`, `auth-password-env`, and the env templates. A key whose
default is a value refuses `""`, its own value spelling the default: Vault's
`mount`, `path-template`, `username-field`, `password-field`, and
`enable-field`, Redis's `key-template`, `transform` on the three types, and
`creds.helper`, whose off switch is `creds.helper-enabled = false`; the refusal
is `config_type_error` (exit 2), `must not be empty`, when the configuration
loads; `token-env` keeps issue 4's code and `address` its own. A written value,
the default's included, is a setting like any other, judged by issues 3 and 16:
`tls-verify = true` under `tls = false` or with an `http://` address stays
refused, at the operator's word, the written `true` claiming a verification the
plain connection never makes, where left out it claims nothing. *Not taken:* a
word `none` (a new spelling, and one a value may hold); `""` refused on every
key (a later layer unable to undo an earlier one's value); `""` as the default
where the default is a value (two spellings); a written default never refused
(the refusal kept on `tls-verify = false`, which claims nothing untrue, and
lifted from `true`, which does).

**Issue 18, found while building S3: what a helper leaves running, agreed.** At
the operator's questions, on the lab build of S3: a helper that prints and
exits at once costs its own time (2 ms), its output read to the end of the
pipe, which closes as it exits; the two seconds after an exit are spent only
when a child it left in the background holds its output (2.004 s); a compiled
Go program at mode 0711, which the operator may execute and not read, runs as
a script does; an exit 0 with no output sets nothing, every name the
environment's. A helper that never exits was refused after
`creds.helper-timeout`, `credential_helper_failed`, two seconds later if it
ignored SIGTERM, and left running the processes it had started: a fetch hung
in a command substitution (`v=$(…)`, the shape of `examples/karvi-credh`'s
`pass show`), which SIGTERM to the helper's shell never reached; a child in the
background; a child that ignored SIGTERM as its helper did and held its
output, so karvi waited its two seconds for the end, 7 seconds at a 3-second
timeout; and the same fetch when karvi was sent SIGTERM, as a timer's unit is
stopped, exit 113. Without a terminal each stays running after karvi ends,
one more for each timed-out run of an unattended collection. The helper runs
in karvi's process group (issue 12), so karvi cannot signal the group without
signalling itself. A prototype ran a helper both ways at a pseudo-terminal: in
a group of its own, made the terminal's foreground while it runs, a timeout's
signal to the group ended every child and a PIN asked on `/dev/tty` was read,
but Ctrl-C reached the helper alone, one that caught it carrying on and karvi
going on with its output, and Ctrl-Z stopped the helper alone, the shell given
the terminal back only at the timeout; in karvi's group Ctrl-C reached both
and Ctrl-Z stopped both, `fg` resuming them. The helper stays in karvi's
process group. When it is to be ended, past `creds.helper-timeout` or with the
invocation cancelled, karvi lists the processes descended from it, by their
parents in `/proc`, while it still runs, and sends SIGTERM to the helper and
each of them, and two seconds on SIGKILL to each still running, listing them
again first while the helper runs; each is held by a pidfd opened while its
start time matched the listing, so no signal reaches a process that took its
pid since. A process that has left the tree, its parent ended before it (a
daemon's double fork, as `gpg-agent` makes), is no descendant and is left
running, and a helper that exits by itself, 0 or not, leaves what it started,
as it chose. On the lab build of issue 18 nothing was left running in those
cases but the double fork's, the stubborn child's took 5 seconds, and the
cancelled run's fetch ended with it. `creds.helper-timeout`'s default is
`60s`, at the operator's word, amending issue 12's `2m`: a helper that never
exits is refused 60 seconds from its start, 62 if it ignores SIGTERM, 64 at
most if a process outside its tree holds its output. *Not taken:* a group of
its own (karvi's Ctrl-C lost to a helper that catches it, and Ctrl-Z leaving
the terminal held); a group of its own without a terminal alone (two
behaviours, a terminal's strays kept); the strays left as the helper's own (a
timer's run adding one each time); karvi made the child subreaper, adopting
the orphans (every orphan below karvi, an `ssh` control master's among them,
karvi's to reap); descendants ended after a helper exits by itself (an agent
it started on purpose ended).

**Issue 19, found while building S4: colour off for one invocation, and none in
a file, agreed.** On the lab build of S4, at a pseudo-terminal, a refusal was
in bold red, as a device's failure line is, and a stream's dropped line in bold
orange, as a warning line is: the three `dropped:` lines and two more lines the
stream passes over, `standard input is the stream; --cf - is not accepted` and
`nothing to send`, with `stream line N: ` on the red line of a job the stream
refuses. Before the read, `display.color = never` in a file and
`KARVI__DISPLAY__COLOR=never` left the refusal of `run --bogus` red, `NO_COLOR`
alone turning it off; issue 13's `--nocolor` named no option karvi had; and
under `display.color = always` a refusal, a warning, and a run's own display
written into a file carried their escapes. At the operator's word: `--nocolor`,
a global option before the command word, sets `display.theme = "nocolor"` for
the invocation in the options layer, as `--ansi` sets `output.ansi`, so `config
show` names it the value's source, `--set` outranks it, `watch`'s own `--theme`
outranks it for the screen, a site that locks `display.theme` refuses it
(`config_lock_violation`, exit 3), and after the command word it is an unknown
option. It turns off every colour of the invocation, a refusal before the read
included: until the read a refusal takes the built-in settings under the command
line's own display options, so `karvi --nocolor run --bogus` and a configuration
that fails to load are plain. Warnings stay orange and errors red. A stream
written into a regular file is plain whatever `display.color` says, by the
display's one rule (`display.ColorEnabled`) for every line karvi colours, its
refusals, warnings, dropped lines, a run's display, the help, `config colors`,
the watch screen, and `karvi-prune -h`: `auto` colours a terminal unless
`NO_COLOR` is set, `always` a terminal and a pipe, and `never` nothing. On the
lab build of it, under `always` the refusal, the warning, and the run's display
were plain in a file and coloured through a pipe, and with `--nocolor` the
refusals before and after the read, the help, a run, and a stream were plain.
`v070-smoke-test`, which read `always`'s escapes from a file, reads the display
through a pipe; the battery's first run on the build stopped there. *Not taken:*
`--nocolor` after the command word too (a second place for one global switch,
where `--ansi` has one); `--nocolor` outside the options layer, above `--set`
and a lock (an option unlike every other that sets a key); the configuration's
display keys read for a refusal of the command line (a second read); a pipe
written plain under `always` (`| less -R` losing its colour, at the operator's
word); `always` colouring a file (escapes in a log read with an editor).

**Built.** In five sections, each committed on the operator's word, and every
new string in the short form, a word that adds nothing dropped, at the
operator's word: `envindirect.Read` says `NAME not set` and `NAME empty` (the
issues above quote the long form, as designed), so chapter 55's CSV cell says
`…/creds.csv:2 password: NETPASS_NYC not set` too; the ROADMAP's review of
output strings takes the rest of karvi's. S1 (`36d0b05`), the configuration:
`%operator%` at load (`operatorMacro` and `operatorKept` in `configload`,
`Options.Operator` from every caller, `operator_identity_unavailable` with no
name known) and its fill, moved from S2 since S1 refused `%s` and the backends'
`fmt.Sprintf` would have broken every template between the two commits:
`credentials.ResolveRequest.Fill`, a plain replacement in the env backend,
Redis's key, Vault's path, and the formula's username, and
`ResolveRequest.UsernameTemplate`, `RequiredEnable`, and `Now`, read by nothing,
removed; the `env-indirection` keys removed (issue 2); keys left unread (3, 16),
variable names (4, the grammar moved to `internal/envname`, which the loader,
`envindirect`, and the helper's parser share, since the loader may import no
backend), kinds and the address (6), and `""` (17) refused at load; the helper's
four keys and `tls-verify`, `creds.helper` a place whose bare name is kept as
written (`Entry.BesideExecutable`, `configschema.BareName`). S2 (`96bf169`), the
three backends: every read on the one lookup (1B), `envindirect.Record` and
`Missing` shared by the CSV, Redis, and Vault; a store's `env:` field (2);
Redis's source (5); the defaults set once in the resolver (6); `ValueDigest`
removed (7), and `credentials.FormulaBased`, read by nothing, with it; the hold
(15: `Resolver.ask`, `heldKey`, `copyMaterial`, by `Backend.Mode()`, the
planner's test fake declaring `DeviceKeyed`); TLS (16, `storetls.Config`);
`redis/redistest` and `storetls/tlstest` for the tests. S3 (`22984d8`), the
helper (8 to 12, 14, and 18): the package `credhelper`; `credentialInput` the
one credential step of the planner, the draft's client, and `login`; the file
opened `O_PATH` and run as `/proc/self/fd/3`, so a binary at `0711` runs and
`golang.org/x/sys` is a direct requirement; unavailable every open and exec
failure (no exec permission, an exec format error, a missing `#!`
interpreter), the checks and anything after a start hard failures; the output
read to the pipe's end, at most two seconds more; the default timeout `60s`
(18), the golden K03 draft re-pinned for it. S4 (`1ea520f`), refusal colours
(13 and 19): the refusal methods of `globalOptions` (112 call sites) colouring
by `globalOptions.shown`, the built-in settings under the command line's
display options until the read; `Parse` setting the global options before an
error in the global position; `--nocolor`; `display.Destination`,
`DestinationOf`, and `ColorEnabled(mode, theme, to)`, `osutil.IsRegularFile`,
and `jobexec.DisplayDestination` in place of `DisplayTerminal`, which nothing
else read; `v070-smoke-test` reading the display through a pipe. S5, the
documents: OPERATIONS (configuration macros, the env backend's `%operator%`
and its names, the Vault and Redis backends, a store backend's keys at load,
TLS to a store with the `openssl s_client` method, the credential helper),
DESIGN (section 4: ten entries new and three amended; section 12: two new and
two amended; section 2's help line), ARCHITECTURE, DISPLAY-CONFIGURATION,
CREDENTIAL-CSV (sections 2, 6, 7, and 11), BUILD-HOWTO (the modules),
`examples/config.toml` (a commented Vault block with its TLS lines and a
`[creds]` block) and `examples/README.md`, the ROADMAP, and the CHANGELOG;
ERROR-CODES, the reference, the schema, and the man pages were regenerated in
the sections that changed them. The tests: `TestOperatorMacro`, `TestFill`,
`TestStoreBackendKinds`, `TestStoreBackendAddress`,
`TestStoreBackendVariables`, `TestStoreBackendUnreadKeys`,
`TestStoreBackendEmpty`, `TestCredentialHelperKeys`, `TestBareName`, and
`TestRemovedKeysRefused` (S1); `TestLoginVariables`, `TestToken`, `TestRecord`,
`TestRecordReferences`, `TestSourceIsTheKey`, `TestStoreAnswersHeld`,
`TestStoresBuiltWithTheirDefaults` with its concurrent case under `-race`,
`TestTLS`, and `TestMatchTakesNoValueDigest` (S2);
`TestStreamHoldsTheCredentialHelper`, `TestCredentialHelperRefusesTheRun`,
`TestPlaceResolver`, `TestRunEndsDescendants`, and the new package's own,
`TestExampleQuoting` among them, reading the example's quoting function as `sh
-c 'eval …'` does (S3); `TestRefusalColours`, `TestStreamLinesColoured`,
`TestParseGlobalRegion`, and `TestRefusalBuiltinStyle` (S4). Each failed on the
tree before its section, the shims named in the evidence, but the new package's,
which compile only with it, and `TestRefusalBuiltinStyle`, which names the new
`display.Destination`; `TestNoCredhLock` and `TestNoColorLock`, which guard the
two options' keys under a lock, passed before them.

**Executed.** Lab builds of each section beside the one before, the fake device
on 127.0.0.1:2223, the stand-in Redis and Vault servers logging what they were
sent:

| Case | Result |
|---|---|
| 40 devices, one Vault or Redis backend | 1 read (before S2, 40) |
| a Redis address that never answers, `connect-timeout = "1s"` | refused after 1.0 s (before S2, 3.0 s) |
| a stream of two jobs on three devices | 2 reads (before S2, 6); a password rotated in the store reaches the second job |
| `ca-file` the site CA, the server from a CA the host trusts | refused (before S2, read) |
| a self-signed Vault, `ca-file` its certificate collected by `openssl s_client` | read; refused without it, and a replaced certificate refused |
| `VAULT_TOKEN` unset | `credential backend v: token-env: VAULT_TOKEN not set`, exit 6, nothing sent |
| a helper, three devices | one run |
| a helper exiting 1 | `credential_helper_failed`, exit 6, no device reached |
| a helper past `creds.helper-timeout = 2s` | refused at 2.04 s, nothing left running |
| a stream, `--restart`, a third job | the helper run twice |
| `warn`, no helper, a stream of two jobs | a warning at each job |
| a refusal at a pseudo-terminal | bold red, `ESC[1;31m` |
| `display.color = always` | refusal, warning, and run plain in a file, coloured through a pipe |
| `--nocolor` | refusals before and after the read, help, a run, and a stream plain |

The full battery passed on the lab builds of S1 to S4, all 17 suites, leaving
no `/tmp/karvi-<uid>` or `/var/tmp/karvi-<uid>`; the first run on S4's stopped
in lane 3 at `v070-smoke-test`, which read `always`'s escapes from a file. Noted
while writing the documents: `%s` in an env backend's template is refused at
load under issue 4's rule, `config_credential_backend_variable_invalid`, where
issue 1 said its variable is never set; and on a `csv` backend
`config_key_removed`'s hint for an `env-indirection` key names the ways of
Redis, Vault, and the env backend and not the CSV's own `env:` cell. The
evidence is kept beside the tree
(`release-design-evidence/credential-helper-2026-10-11`).

**Closed.** `go test ./...`, `go vet`, and `make generated-clean` passed at
every section, `-race` on the packages each touched, and the full battery on
the lab builds of S1 to S4 (S5 changes the documents and the example's comments
alone; `examples/config.toml` validates on S4's build with its new blocks
uncommented). The ROADMAP's item is gone, and its Next is build numbers, beside
the next release. The codes this chapter retires and the keys it removes are
the next release's (`retiredV0300`, `nextRelease`), to be checked when the
release is given its number.

**Issue 20, found while writing the documents: the removed flags' hint,
agreed.** On the lab build of S4, `env-indirection.password` on a `csv` backend
was refused, `config_key_removed: removed in v0.30.0; a Redis or Vault field
names a variable as env:NAME; an env backend's template names its variable`,
exit 2: the hint said how Redis, Vault, and the env backend name a variable and
not how the credential CSV does, its own `env:` cell, though the flag left the
CSV in chapter 55. The hint, one for every table, names each type's way: `a
credential CSV cell or a Redis or Vault field names a variable as env:NAME; an
env backend's template names its variable`. On the lab build of it the flag on a
`csv`, `env`, `redis`, `vault`, or `cloginrc` backend from a file, and on a
`csv` one from `--set`, was refused with that hint, exit 2.
`TestRemovedKeysRefused` pins it, and failed before the change. *Not taken:* a
hint per type (a removed key is refused by its path, before its table's type is
judged, so the type may be missing or wrong); the CSV's way alone.

## 57. A build names its tree (2026-10-12)

The ROADMAP's Next item 1, opened as build numbers and rescoped at the
operator's word (`deac902`): two builds of different trees told apart wherever
a build is named; the daemon's part buildable now, the stamp beside the next
release.

**The evidence.** What each build says in `karvi version`, which reads no
configuration:

| Build | `commit` | `build_time` |
|---|---|---|
| the released `bin/` | `source-release-v0.29.0` | 2026-10-09T00:00:00Z |
| the dev line's `make build` of `70d6f5c` | `development` | 1970-01-01T00:00:00Z |
| the same of `be2d8d7` | `development` | 1970-01-01T00:00:00Z |
| a lab build of `be2d8d7` | `be2d8d7-lab` | the second it was built |
| a release-style `make build` of `be2d8d7`, twice | `source-release-v0.29.0` | the day's midnight |

The two dev-line builds are different programs and say the same, in `karvi
version` and in a job's manifest; the two release-style builds were byte for
byte the same. A job's manifest names the build that ran it (`app.build`) and
the client's version and commit (`header.client`); `daemon status`, an audit
event's `process`, and the scoreboard's producer name the version alone. The
`be2d8d7` build's client asking the `70d6f5c` build's daemon was told `version:
0.29.0` and `compatible: true`, nothing naming the build.

**What it gains.** In development, a build that names its tree and a daemon
that names its build: chapter 56's lab stopped the daemon between builds for
want of it. For a site on releases, nothing: a release is one identity, its
rebuild byte-identical.

**What it waits on.** The stamp waits on the next release, whose tools set and
check it (the day's midnight, the `source-release-v` commit,
`scripts/verify-release.sh`, `scripts/build-deb.sh`); the daemon's part waits on
nothing. Rescoped at the operator's word from a build counter, which nothing
would read and which a release's one identity would break, to `make build`'s
default commit taken from git and the daemon's commit named in `daemon status`
and the compatibility line.

**The operator's rule: a daemon of another version or build, agreed.** On a lab
of three builds, A a lab build of `deac902`, B the same tree stamped otherwise,
and V the same tree at version 0.29.9, with A's daemon running a 20-second job
on the fake device: B's `daemon status` said `compatible: true`, and B's run
went to A's daemon, its manifest naming A's build and B's client; V's run was
refused, `daemon_incompatible` (exit 112), the daemon not replaced; V's `daemon
restart` was refused while the job ran, and `--grace` waited without draining a
daemon of another version, so a run of A's client during the wait was accepted
before V stopped the daemon and started its own. Three ways to have a daemon
finish its jobs and exit exist. SIGTERM drained it at once (a new run
`daemon_draining`, exit 112) and it exited at its job's end, 20.4 s; but at
`daemon.shutdown-grace-seconds` (120 by default) it cancels what still runs, and
at 5 the job ended `incomplete_shutdown`, exit 106. A `drain` sent as V's client
would send it was accepted, the daemon checking the IPC schema alone, and the
job finished; but the daemon stayed, draining with no job. The client's
`--grace` waits in the client. Under a user unit with the packaged unit's
`Restart=on-failure`, an install that replaced the executable left the daemon
running the old program; the installed client's `daemon restart` stopped it,
exit 0, which systemd did not restart, and started its own in the operator's
session scope, outside the unit; `systemctl --user restart` started the
installed build in the unit. The rule. A daemon serves a client only when its
version, its IPC schema, and its build all equal the client's. A client that
reaches a daemon of another version or build drains it: from then the daemon
admits no job from any client, finishes every job it holds with no time limit,
and exits after the last, killing nothing. A daemon holding no job exits at
once, and the client starts a daemon of its own build and runs its job in the
same invocation; for one holding jobs, the client refuses its job, naming the
daemon's version, its build, the jobs it is finishing, and `--no-daemon`, and
every client's job is refused alike until the daemon has exited, the first
client after it starting a daemon of its own build. The drain is the existing
request, its daemon now exiting after its last job: a drained daemon with no job
refuses every job and serves nothing, and `--grace` and `--after`, the drain's
only senders, stop it next. The drain joins the lifecycle requests sent at the
daemon's own schema, as `stop` is, so it reaches a daemon of an older schema.
Two builds used in turn drain each other's daemon, and a second build's way is
`--no-daemon`; a binary elsewhere on the host beside the installed one is the
operator's to sort out. This replaces DESIGN section 8's entry "A client keeps
lifecycle access to a daemon of another release, and compatibility is the pair",
whose *Why* said a client never kills an incompatible daemon automatically and
whose *Not taken* named comparing the commit. *Not taken:* the signal (it
cancels the jobs past the old daemon's grace, and lifting that lengthens a
`systemctl stop`); a new request beside the drain (the same effect, keeping a
drain without an exit that nothing uses); the client waiting out the drain (a
run held for the old jobs' length, and an interrupt leaving the daemon
draining); a second daemon beside the draining one (two daemons for one
operator, the old jobs out of reach of `job follow` and `job cancel`, the job
and capacity limits counted twice); a notice alone, as the ROADMAP had it.

**Its issues, one at a time:** the build's identity, what is compared; the
daemon's answer naming its build, and whether it moves the IPC schema; found
while designing that answer, what the client reports to the daemon and the
moment between its probe and its submission; the drain that exits; the
client's sequence, its refusal, and the commands that apply the rule; a
draining daemon's jobs reached from another build; the daemon under a systemd
unit; the stamp and the release tools' checks; and the documents.

**Issue 1, the build's identity, agreed.** In a worktree of `deac902`, `make
build` with its commit taken from `git describe --always --dirty`: the clean
tree said `karvi-v0.29.0-43-gdeac902`, naming the tag before it; after one
string changed, and after a second, both said
`karvi-v0.29.0-43-gdeac902-dirty`, two programs whose executables and Go build
IDs differed; a comment added to the second changed neither its executable nor
its build ID; two release-style builds were the same in both, and the lab
builds A and B, which differ by their stamp alone, differed in both. Go's own
stamp, `-buildvcs=true`, records `vcs.modified=true`, the same for every change.
The build ID,
`actionID(binary)/actionID(main.a)/contentID(main.a)/contentID(binary)`
in the executable's ELF note `.note.go.buildid`, was read from a 12 MB
executable in 7 to 11 µs, where its SHA-256 took 32 to 34 ms; a running program
whose file had been deleted gave its own through `/proc/PID/exe`. The rule. A
build is derived from the Go build ID its executable carries, which the process
reads from its own executable, `/proc/self/exe`: the daemon at its start, the
client when it reaches a daemon. After the IPC schema, which must match for the
daemon's answer to be read, the build decides: a daemon is of the client's
build when its build equals the client's, and the version and the commit,
compiled into the program, differ only with it; a daemon that names no build is
of another build. The version and the commit stay what an operator reads, in
`daemon status` and in the refusal; the commit taken from git names the tree for
people and no longer has to tell two programs apart. *Not taken:* the commit
alone (two programs of a modified tree, one name); Go's VCS stamp (the same,
and it needs `.git`); the commit with the modified tree's contents hashed (a
comment another build, only `make build` stamping it, and two toolchains or
flags on one tree one name); the executable's SHA-256 (the same verdicts, at 33
ms an invocation).

**Issue 2, the daemon's answer and where a build is named, agreed.** Go's build
ID for an executable is four hashes,
`actionID(binary)/actionID(main.a)/contentID(main.a)/contentID(binary)`, the
last "a hash of the action output, namely the archive or binary itself"
(`cmd/go/internal/work/buildid.go`), stored so that it is read without hashing
the file: the last parts of issue 1's builds were `Fjp47FjoGz2mPlGLdc4E` (the
first change), `XfTtoeK1qq9HkGakcVu7` (the second, and the comment), and
`koTfnKBP37SejCB-tkZv` (both release-style builds). A build made with
`-ldflags=-buildid=` carries none, and runs. The ping and status answer is the
response's `result`, which the IPC schema leaves unconstrained. The rule. The
build is the build ID's last part, its 20 characters shown as they are. The ping
and status answer gains `build` and `commit`, the client comparing the IPC
schema and then the build, and no schema moves. `daemon status` names the
daemon's values that have a client's beside them with `daemon_`, as the client's
carry `client_`, and stacks each pair, the daemon's over the client's, keys of
one length so that the values line up: `daemon_version:` over `client_version:`,
`daemon_commit:` over `client_commit:`, `daemon_ipc_schema:` over
`client_ipc_schema:`, and `daemon_build:` over `client_build:`, the last pair
over `compatible:`, which the schema and the build decide; the lines without a
client's value keep their names. When colour is on, each pair's two values are
in the success colour when they are equal and in the error colour when not, and
`compatible:`'s value alike. Its JSON takes the same keys (amended at the
operator's word, the daemon's version once `version:` and its schema
`ipc_schema_version` there). Beside a daemon of another build it reads:

```
status: running
pid: 2267268
uid: 1000
socket: /home/neteng/.local/share/karvi/socket/d.sock
daemon_version: 0.29.0
client_version: 0.29.0
daemon_commit: karvi-v0.29.0-43-gdeac902
client_commit: karvi-v0.29.0-43-gdeac902-dirty
daemon_ipc_schema: 11
client_ipc_schema: 11
daemon_build: 9Au3WHU839F5xE-67H93
client_build: XfTtoeK1qq9HkGakcVu7
compatible: false
remediation: karvi daemon restart
started_at: 2026-10-12T01:34:55.610075038-04:00
active_jobs: 1
accepted_jobs: 3
```

`karvi version` gains `build:` after `commit:`, and with it the manifest's
`app.build`, the same identity under an open schema, names the build that ran
each job. A process that cannot read its own build stops: `daemon serve` refuses
to start, and a client refuses to submit through a daemon, each with a
registered code, `build_unreadable`; an empty build is never compared.
`--no-daemon` and `karvi version`, which says `build: none`, are unaffected.
*Not taken:* the builds four lines apart, each after its version (two values
compared are read at a glance stacked); the whole build ID (83 characters, four
hashes, the program the last); a hash of karvi's own (a second name for what Go
names); `buildid` as the field (Go's name for the whole string); the build in
every record, an audit event's `process` and the scoreboard's producer (the
manifest names it once a job, and every record names its job).

**Issue 3, found while designing the daemon's answer: the client controls,
agreed.** Every request carries `client_version` and `client_pid`, which the
schema requires and the daemon reads neither of; the job header's `client`
(version, commit, pid, hostname) is read by nothing, only recorded in the
manifest; and the client probes the daemon and then sends `prepare_job` on a
new connection, nothing holding the daemon between the two, so a daemon
replaced in that moment takes the job, as a daemon took another build's job on
the lab. The daemon's answer to `prepare_job` already reports the preparing
daemon, its `daemon` block holding `pid`, `version`, and `ipc_schema_version`
under an open schema, read today by the exercise report and the dry run alone.
The rule. Whether a daemon is acceptable is the client's judgment alone: the
daemon takes a job from a client of any version or build and checks nothing of
the client's, so a later client may accept a daemon of another version or build
without the daemon changing. The client reports neither its version nor its
build to the daemon: the request loses `client_version`, and `client_pid`,
which nothing reads either; the job header's `client` keeps the client's pid
and hostname and loses its version and commit. The daemon reports its own, and
the client closes the moment between its probe and its submission: the prepare
answer's `daemon` block gains `build` and `commit`, as the status does, and a
client that finds the preparing daemon unacceptable abandons the preparation
before any credential is sent, the preparation expiring in the daemon's sweep,
and begins its sequence again. The request moves the IPC schema to 12, and the
header the execution plan's to 13 with the planner's pinned draft digest; the
`daemon` block's fields move nothing. A manifest no longer names the build of
the client that planned its job, under this rule always `app.build`'s; a client
that accepts another daemon would bring it back. *Not taken:* the daemon
checking the client's build (the judgment is the client's); the moment left
open (a daemon replaced between the probe and the request takes the job).

**Issue 4, the drain that exits, agreed.** On the lab build, a daemon drained
during a 20-second job served its run to the end and a second follower, `job
follow` from the same build, both receiving the terminal at 20.4 s, and then
stayed, `draining` with no job, until stopped; during the drain `daemon stop`
was refused, `daemon_active_jobs` (exit 112), and `--force` cut the job,
`incomplete_shutdown` (exit 106); `daemon stop --grace` drained, polled until no
job was active, and stopped, the job ending at 20.4 s and the daemon gone at
20.6 s. In the code, the commit of a preparation made before a drain is refused,
`daemon_draining`, and a follow stream under the server's cancel waits for its
job and sends the terminal. The rule. A drained daemon exits when its last
running job ends, and at once with none: no time limit, nothing killed, the
drain answered first, `stopping: drained` logged, exit 0. Only accepted jobs
hold it; a preparation not yet committed does not, its commit refused. Until it
exits it serves as before: `ping` and `status` (`draining`, its jobs),
`follow_job` and `cancel_job` for its jobs, every follower receiving its
terminal before the exit; `prepare_job` and `commit_job` refused,
`daemon_draining`; a stop during a drain as at any other time, refused while
jobs run, `--force` cancelling them, a signal applying its grace; a second drain
answered `draining`. The drain is sent at the daemon's own IPC schema, as `stop`
is, so it reaches a daemon of an older schema. `daemon stop --grace` becomes a
drain and a wait for the daemon to go, `--after=DURATION` a drain, a wait up to
the limit, and a forced stop, and `daemon restart` with either the same and then
a start; an interrupt ends the wait alone, the daemon finishing its jobs and
exiting, as its message says; and both drain whatever daemon they reach, where
`--grace` did not drain a daemon of another version. A client replaces an idle
daemon by draining it, waiting up to `daemon.start-timeout` for it to go, and
starting its own. *Not taken:* a time limit (the jobs finish); a drained daemon
kept after its last job (it refuses every job); the draining daemon starting its
successor (the client starts one, or the unit).

**Issue 5, the client's sequence, its refusal, and the commands, agreed.** On
the lab, beside an idle daemon of another version, `daemon start`, `run
--exercise`, `run --detach`, and each job of a stream were refused,
`daemon_incompatible` (exit 112), the stream going on to its next job; the dry
run reported the daemon `incompatible` with the error finding "a live run would
not replace it", exit 112; beside one of another build of the same version, each
used it. Every submission, `run`, `crun`, `--exercise`, `--detach`, and a
stream's job, reaches the daemon through one function, `ensureDaemon`, as do
`daemon start` and `daemon restart` after its stop; `RunViaDaemon` already
repeats its first request once when the daemon is gone or draining. The rule.
Before every submission the client probes: nothing answering, it starts a daemon
of its build; its own build running, it uses it; another build, or any daemon
draining, it drains it at the daemon's own schema and reads its jobs from the
answer. With none the daemon exits at once, and the client waits up to
`daemon.start-timeout` for it to go, starts its own, and goes on, saying `daemon
drained version=… build=…` before `daemon started socket=…` unless `--quiet`,
the notice without the commit as the refusal is (at the operator's word); with
jobs, or not gone within the wait (the refusal then naming `karvi daemon stop`),
the submission is refused, `daemon_draining`, exit 112, the daemon's build over
the client's, each with its version and no commit, and every line in the
refusal's colour when colour is on, opened and closed on the line itself, by the
display's one rule (plain under `--nocolor`, through a pipe unless
`display.color = always`, and in a file):

```
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build 9Au3WHU839F5xE-67H93 0.29.0
  client build XfTtoeK1qq9HkGakcVu7 0.29.0
```

A daemon whose schema the client cannot speak, a newer one, is refused
`daemon_incompatible` as before, its text naming `karvi daemon stop` from the
newer karvi and no longer saying it was not replaced automatically. A prepare
answer naming another build (issue 3) abandons the preparation and runs the
sequence once more, within the repeat that exists; a second is refused alike.
`run`, `crun`, `--exercise`, `--detach`, every job of a stream (a refused job
reported and the stream going on), and `daemon start` drain; `daemon stop` and
`daemon restart` are explicit and keep issue 4's options; `daemon status` reads
and never drains; `--no-daemon` never reaches the daemon. The dry run says what
a live run would do and drains nothing: for an idle daemon of another build an
info finding, `daemon_other_build`, a live run draining it and starting one of
this build; for one with jobs the error finding `daemon_draining`, exit 112.
*Not taken:* the client waiting out the jobs (the rule refuses); a code of its
own for the refusal (`daemon_draining` already says the daemon takes no job,
whoever drained it); an older client draining a newer daemon (the daemon would
answer every older schema; after an upgrade an older karvi's operator stops it
explicitly); the builds on one line (the two set one over the other are read at
a glance); the commit beside them (the build tells them apart).

**Issue 6, a daemon's jobs reached from another build, agreed.** On the lab,
beside a daemon running a job, a client of another version was refused `job
follow` as `job_orphaned`, "no running daemon holds the job", while that daemon
ran it, the job directory's state judged before the daemon's, and `job cancel`
as `daemon_incompatible` (exit 112); after the job's end its follow rendered
from the files, exit 0. A client of another build of the same version
cancelled the job, and its follow, begun before, showed the cancel, exit 113.
The follow stream and the cancel are one wire under one IPC schema, and a
follower decodes each record as it reads a finished job's files, which any
build reads. The rule. `job follow` and `job cancel` use a daemon of any version
or build that speaks the client's IPC schema, the client's judgment (issue 3)
for verbs that plan nothing: after an upgrade the jobs a draining daemon
finishes are followed and cancelled one at a time, not only all at once with
`daemon stop --force`; neither drains, since neither submits. A daemon whose
schema the client cannot speak refuses a running job's follow and cancel,
`daemon_incompatible`, naming the karvi that speaks it, and a job that has ended
still renders from its directory. Found: such a job is never reported
`job_orphaned`, the daemon judged before the directory. The probe answers two
questions: a submission needs the schema and the build, follow and cancel the
schema. *Not taken:* follow and cancel refused across builds (the old daemon's
jobs out of reach but by cancelling them all); a drain on follow or cancel
(nothing is submitted).

**Issue 7, the daemon under a systemd unit, agreed.** On transient user units
with the packaged unit's restart settings: an install that replaced the
executable left the unit's daemon running the old program; drained or stopped,
it exits 0, which `Restart=on-failure` does not restart, and the next client
started one in the operator's session, outside the unit. The unit's daemon
carries `INVOCATION_ID` and `SYSTEMD_EXEC_PID` and the unit's cgroup, a
client-launched daemon neither. A client run 0.3 s after the unit's daemon was
killed started its own, and the unit's restarts failed, `daemon_already_running`
(exit 1), five in 12 s. `RestartForceExitStatus=` restarts an exit it names, and
a socket unit started a service that had exited 0 at the next connection. An
operator of another UID was refused at the socket's directory (`drwx------`),
`Permission denied`, before a byte, the daemon's peer check behind it. systemd's
stop timeout defaults to 90 s beside the daemon's 120-second grace: with 5 s
standing for it, `systemctl stop` during a 20-second job killed the draining
daemon at 5.3 s, the run losing its follow (`follow_stream_lost`, exit 111) and
the job its summary; with `TimeoutStopSec=infinity` the stop waited for the job,
which ended exit 0 with its summary. The rule. Two shapes: an operator's own
daemon, launched by the operator's client under the operator's UID, as on a jump
box, under issues 1 to 6; and a service account's daemon under its systemd unit,
centrally administered, whose life is the unit's and its administrator's, which
a client never drains, replaces, or starts a daemon beside. Only the daemon's
own UID reaches it, so an individual operator sends no job to a service
account's daemon. A daemon started by systemd knows it from `INVOCATION_ID` at
its start and names its unit in `daemon status`, `unit: karvi-daemon.service`,
text and JSON; a client-launched daemon names none. A unit's daemon of another
build is refused, never drained, in issue 5's layout:

```
daemon_incompatible: karvi-daemon.service runs another build; none submitted; restart the unit, or --no-daemon
  daemon build 9Au3WHU839F5xE-67H93 0.29.0
  client build XfTtoeK1qq9HkGakcVu7 0.29.0
```

A new key, `daemon.launch` (default true), set false in the service account's or
the site's configuration and lockable, keeps every client from starting a
daemon: one that finds none refuses, `daemon_unreachable`, the daemon being
started by its unit, and `daemon start` refuses alike. `karvi daemon stop` and
`daemon restart` refuse a unit's daemon, naming `systemctl --user stop` or
`restart` of its unit. The packaged unit gains `TimeoutStopSec=infinity`, the
daemon's grace keys bounding its stop, so a site that raises the grace changes
no unit. After an install the administrator restarts the unit, which drains the
old daemon under its grace and starts the installed build; OPERATIONS says so as
the unit's part of an upgrade, and the idle timer stays off under the unit.
`daemon.launch` is documented as the key of the centralized install, a service
account's daemon under its unit, which packagers and sites are to note (at the
operator's word): OPERATIONS gains that install method, the service account, its
user manager kept running (`loginctl enable-linger`), the packaged user unit
installed for it, `daemon.launch = false` in its configuration or, for every
operator of the host, locked in the site's global file, and the administrator's
restart after an install; the packaged unit's comments name the key and the
restart; `examples/config.toml` carries the key, commented, with its reason;
FILES section 4.7 (what the package installs) and BUILD-HOWTO section 4.3 (the
Debian package) point to the method; and the reference, the manual page
`karvi-daemon(1)`, and the CHANGELOG name it. In `daemon status`, `unit:`
follows `socket:`, and a unit's daemon's `remediation:` names `systemctl --user
restart` of its unit. *Not taken:* socket activation, and an exit status of its
own for systemd to restart (a client's touch choosing the moment the service
changes build, which is the administrator's); `Restart=always` (a stop undone,
and the moment before a restart left open); a client draining a unit's daemon
(the administrator's act).

**Issue 8, the stamp and the release tools' checks; first, the stamp, agreed.**
The documents' command that reproduces a release's executables, `make build
COMMIT=source-release-v$(cat VERSION) BUILD_TIME=2026-09-30T00:00:00Z` in the
README, BUILDING, BUILD-HOWTO section 4.2, and BUILD-QUALIFICATION, was run on
the v0.29.0 bundle: all three executables failed `sha256sum -c
CHECKSUMS.sha256`; with the release's own date, 2026-10-09, all three passed,
the build the shipped one's, `gyzw8oOlJCNN-GsQ0BRT`. That date was right for
v0.24.0 and v0.25.0 alone, and in the bundle the release's date is written only
in the CHANGELOG's heading and `release/evidence/version.txt`. The tree
`deac902` built twice with the time it was built, two seconds apart, gave two
builds, `WErTs2nB46MMqFsVvCKo` and `I13-a3nJoa99NEpnQTvN`, and twice with one
fixed time one build and the same bytes. A dev build had two defaults, the
Makefile's `development` and 1970 and `verify-release.sh`'s own `git rev-parse
--short=12 HEAD` and the time it ran. `git describe --always --dirty` named a
clean clone of dev `karvi-v0.29.0-43-gdeac902`, added `-dirty` while a tracked
file differed and not for an untracked one, and with no tag reachable gave the
commit's hash where `--dirty` alone failed; in a copy without `.git` placed
inside another checkout it named that checkout's commit. The rule. A build is
stamped with its version and its commit, and the build time is removed: from
`karvi version`, text and JSON, and with it the manifest's `app.build`; from
the Makefile and `verify-release.sh`; and from the release tools, `common.sh`'s
midnight and `evidence-rest.sh`'s two passes. Nothing compares it; a release's
repeats the CHANGELOG's heading; a dev build's says nothing at 1970 and makes
every `make build` another build at the time it ran; and it is the one value a
rebuild must be told from outside the tree. `karvi version` reads:

```
karvi 0.29.0
commit: karvi-v0.29.0-43-gdeac902-dirty
build: XfTtoeK1qq9HkGakcVu7
go: go1.27.1
```

`make build`'s commit is `git describe --always --dirty` in a git checkout's
root, `.git` present there, and `development` elsewhere. It is the one default:
`verify-release.sh` loses its own, `make` taking `COMMIT` from the environment
when it is set, and `make html`'s footer takes the same. A release passes
`COMMIT=source-release-vVERSION`, as its tools do, and `make build
COMMIT=source-release-v$(cat VERSION)` reproduces its bytes, the command the
documents give. `verify-shipped.sh` and `verify-release.sh` check that `karvi
version` names a build, 20 characters and never `none`, so that a release
without its Go build ID, whose daemon would refuse to start, is found in
seconds; `build-deb.sh`'s check that a dev-line package carries no release's
commit stays; and at the next release `BUILD-RESULT.md`'s identity block and
`release-manifest.json` name the build where they named the build time. An
untracked file leaves the commit clean: the build tells such builds apart
(issue 1), and a release tree holds none (`release-tools/artifacts.sh`). *Not
taken:* the dates derived, a release's from the CHANGELOG's heading and a dev
build's from its commit (dates the version and the commit imply, and a modified
tree dated by a commit it does not match); the release's commit derived from
the heading (a modified tree under it would claim the release); the tag's name,
which `git describe` gives at the tag (the bundle has no `.git`, so its rebuild
would say `development`).

**Issue 8, continued: the lifecycle replay, agreed.** The next release moves the
IPC schema to 12, so the newest release of another schema is v0.29.0. Its
daemon, idle and drained at schema 11 as the new client drains one, was still
there 6.3 s later, `draining` with no job, and a run was refused
`daemon_draining` (exit 112); its own client's `daemon stop --grace`, which
waits for no job and then stops, ended it in 0.1 s. Under issues 4 and 5 a
replay against it would wait without end on `--grace` and refuse its run after
`daemon.start-timeout`. `run --exercise` through a daemon to 192.0.2.1 with the
replay's credentials exited 0, `device_contacted: false`, no `ssh` process
started. The rule. Nothing is done for a daemon from before this chapter (at the
operator's word: no one runs one, and the next client never reaches its
`daemon.sock`), and issues 4 and 5 stand. The next release has no lifecycle
replay: at that release `common.sh`'s `PRIOR_VERSION` is emptied, its comment
saying why, v0.29.0's daemon predating the drain that exits and listening on
`daemon.sock`; `evidence-rest.sh`'s skip line names `common.sh` for the reason,
no longer saying that no release's schema differs; and BUILD-QUALIFICATION's
history of priors says there was none for it. In the build the replay moves to
this rule: the status read by its stacked keys; its run step `run --exercise` to
192.0.2.1, the idle older daemon drained, exiting, and replaced by the client's;
and `--grace` and `--after` draining first. Its first run is at the release that
next moves the schema, against the next release. *Not taken:* the wait after a
drain ending at no job and stopping a daemon still answering, and a daemon's
missing commit and build shown `none` (each for a past release's daemon alone);
the replay run in the build against a lab build at another schema.

**Issue 9, the documents, agreed.** The documents that say what this chapter
changes, found by their words (`compatible`, `daemon restart`, `--grace`,
`drain`, `daemon_incompatible`, `build_time`, `Restart=`, `upgrad`): DESIGN
sections 7, 8, and 16; OPERATIONS' "Upgrade" and "The daemon's idle exit";
QUICKSTART's "After upgrading from an older daemon"; ARCHITECTURE's "Daemon
upgrade boundary"; README's "Release status"; BUILD-HOWTO sections 4.2, 4.3,
and 8; BUILDING; BUILD-QUALIFICATION; the manual page `karvi-daemon(1)`, its
DESCRIPTION generated from the help and its FILES written by hand; ERROR-CODES
and the reference, generated from their registries; `examples/config.toml`; the
packaged unit; FILES section 4.7; the CHANGELOG; and the ROADMAP. Found:
README's counters line and BUILD-HOWTO section 8 name the configuration
registry 28, the tree at 29 since `daemon.sockets`, which `daemon.launch` does
not move again (the counter moves once a release); and BUILD-QUALIFICATION's
daemon upgrade gates require a run beside the schema-2 fixture to fail with exit
112 and start no daemon, where under this chapter the run drains an older
daemon. The rule. The documents say what this chapter builds, and nothing of a
daemon from before it. The generated ones move with their code in each section
of the build, `make generated-clean` holding at every commit: ERROR-CODES
(`build_unreadable` and `daemon_other_build` new; `daemon_incompatible` a newer
schema, or a unit's daemon of another build; `daemon_draining` the client's own
drain of a busy daemon as well; `daemon_stop_wait_interrupted` the daemon
finishing its jobs and exiting, no longer remaining draining); the reference and
the configuration schema (`daemon.launch`, its documentation naming the
centralized install); and `karvi-daemon(1)`'s SYNOPSIS and DESCRIPTION from the
help.

The written ones come in the build's closing section, one commit, then `make
html`. DESIGN: section 8's entry replaced by "A daemon serves its own build; a
client drains another's" (the rule, issues 5 and 6; its *Why* that nothing is
killed, the drain finishing the jobs); "`daemon stop` and `daemon restart`
refuse an active daemon without an option" amended by issue 4's `--grace`,
`--after`, and interrupt, and "`job follow` renders the whole job as the
foreground run would have" by issue 6; new entries, "A drained daemon exits
after its last job" (issue 4) and "A unit's daemon is its administrator's"
(issue 7) in section 8, "A build is its Go build ID's last part" (issues 1 and
2) and "The client judges the daemon; the daemon checks nothing of the
client's" (issue 3) in section 7, and "A build is stamped with its version and
its commit" (issue 8) in section 16; "Shutdown is a cause, not a cancel" and
"The daemon leaves by itself when idle" unchanged. OPERATIONS: "Upgrade"
rewritten for the operator's own daemon, with nothing to run: the next
submission drains a daemon of another build, an idle one replaced in the same
invocation (`daemon drained …`, `daemon started …`), a busy one refused with
the builds stacked until its jobs end, `--no-daemon` meanwhile, and `job follow`
and `job cancel` reaching its jobs; `daemon status`'s pairs; `daemon stop
--grace` to end it; an older karvi beside a newer daemon refused, `karvi daemon
stop` from the newer; the v0.10.0 preview's paragraph removed. A new section
after "The daemon's idle exit", "A service account's daemon under its unit":
the centralized install (the service account, `loginctl enable-linger`, the
packaged user unit installed for it, `daemon.launch = false` in its
configuration or locked in the site's global file, the administrator's
`systemctl --user restart` after an install), `TimeoutStopSec=infinity` and the
grace keys, a client of another build refused naming the unit, `daemon stop`
and `restart` refused naming `systemctl`, `unit:` in `daemon status`, and no
other UID reaching the daemon; "The daemon's idle exit"'s unit paragraph points
to it. QUICKSTART's section becomes "After an upgrade", two sentences and
`karvi daemon status`. ARCHITECTURE's "Daemon upgrade boundary" rewritten: the
build read from `/proc/self/exe`; the probe at the lifecycle envelope, the
schema and then the build; `ensureDaemon`'s sequence; the drain at the daemon's
schema; follow and cancel at the schema alone; the prepare answer's `daemon`
block checked; `INVOCATION_ID` and `daemon.launch`. README: "Release status"'s
compatibility sentence and its paragraph "A newer client still inspects, stops,
and restarts a daemon launched by an older executable" replaced by the rule; the
counters line (registry 29, IPC 12, plan 13) and the reproduction command
(issue 8). BUILD-HOWTO: section 4.2's command; section 4.3 pointing to the
install method; section 8 rewritten as OPERATIONS' "Upgrade" in short, with the
counters. BUILDING: the command, and its sentence on `COMMIT`, no `BUILD_TIME`
and the default from git. BUILD-QUALIFICATION: the commands; the verifiers'
check of the build; the daemon upgrade gates rewritten for the rule, the
fixture answering a drain by exiting as a daemon of this chapter does (built
with the suite). `karvi-daemon(1)`'s FILES: the drained daemon's exit, and the
unit's paragraph (`TimeoutStopSec=infinity`, `daemon.launch`, the
administrator's restart). `examples/config.toml`: a commented `[daemon]` table
with `launch = false` and its reason. The packaged unit:
`TimeoutStopSec=infinity` with its comment, and a comment naming
`daemon.launch` and the restart after an install. FILES section 4.7: the units'
row pointing to OPERATIONS' new section. The CHANGELOG's `## Unreleased`, the
breaking changes first: a daemon serves its own build, a client draining
another's; `daemon status`'s keys renamed, text and JSON; IPC 12 and plan 13; a
drained daemon exiting, and `--grace` and `--after` draining any daemon; the
unit; `karvi version`'s `build:` and no `build_time`, and `make build`'s commit
from git; then follow and cancel across builds, `job_orphaned`'s fix, and the
new codes. The ROADMAP: Next 1 removed once built, the next item the
operator's, asked at the build's end. At the release, not before:
`BUILD-RESULT.md` and `release-manifest.json` name the build, `common.sh`'s
prior emptied, and BUILD-QUALIFICATION's history of priors gains the release
(issue 8).

**Issue 10, found while building S3: the stop's mode, its count, and the wait,
agreed.** On the lab build of section 3, during a 30-second job, a stop naming
`if_idle` was refused, `daemon_active_jobs`, and one naming no mode was answered
`stopping`: the run lost its follow at 5.1 s (`follow_stream_lost`, exit 111),
and the daemon left at 10.1 s logging `shutdown_incomplete`, the job's folder
without its summary. The client named the mode only to a daemon it judged
compatible, of its schema and version and, since section 1, its build, so a
build of section 2 beside the section's daemon sent `daemon stop --force` with
none: `daemon_stop_timeout` (exit 106) after 10 s and the job lost so, where a
build of section 3 had it recorded `incomplete_shutdown` (exit 106) with its
summary. With no option that client counted the daemon's jobs itself, from its
probe, which no job another client submits before the stop reaches. A drained
daemon stopped with `--force` logged `stopping: drained` as its cancelled job
ended, and one sent SIGTERM after a drain logged the signal's stop and the
drain's. `--grace`'s client waited without a word; ended by SIGINT or SIGTERM
(exit 113, its message), SIGHUP (129), or SIGKILL (137), it left the drained
daemon to finish its job and exit; and an `--after=5s` interrupted at 1 s forced
nothing at 5 s. The rule. Every stop and restart the client sends names its
mode, `if_idle` without an option and `force` under `--force` and at `--after`'s
limit, and the client counts nothing: the daemon alone counts its jobs, under
the lock that admits them, so that no job is admitted between the count and the
stop; it refuses an `if_idle` stop while any run and takes a stop that names no
mode as `if_idle`; `--grace`, `--after`, and `--force` overrule the refusal (at
the operator's word, no daemon of an older release considered). A stop or a
signal after a drain takes over from it, so that the log names the stop that
ended the daemon. A `--grace` or `--after` wait on a daemon with jobs begins
with a line on standard error, the jobs from the drain's answer and an earlier
drain from the probe's status, every time, so that an operator back after a
broken wait is told; `--quiet` leaves it out:

```
daemon draining: 1 job running; waiting for it to exit
daemon already draining: 2 jobs running; waiting for it to exit
daemon draining: 1 job running; waiting up to 5s, then forcing
```

*Not taken:* the client's count before the stop (blind to other clients, the
daemon's needed anyway); a stop naming no mode stopping at once (its jobs lost
unrecorded); the daemon holding `--after`'s limit, so that it outlives the
client (at the operator's word, the wait and its limit are the client's).

**Issue 11, found while building S3: the grace and systemd's stop limits,
agreed.** This host's systemd 259 (Ubuntu) stops a login session's scope, where
a client-launched daemon runs, in 90 s, `KillMode=control-group`, and
`user@.service`, the user manager under which a user unit runs, in 5 s, by the
package's drop-in `user@.service.d/timeout.conf`, `KillMode=mixed`; read from
the configuration, no shutdown run. At a shutdown a daemon receives SIGTERM,
drains, every new job refused (`daemon_draining`), and waits
`daemon.shutdown-grace-seconds`, 120 by default, for its jobs before cancelling
and recording them: the scope's 90 s killed it first. Scaled on transient user
scopes with `TimeoutStopSec=5`, a 30-second job stopped with the scope: under a
grace of 3 the job was recorded `incomplete` (exit 106) with its summary and the
socket removed; under a grace of 8 the daemon was killed at 5.2 s, the run
losing its follow (exit 111), the job without its summary and the socket left.
The rule. `daemon.shutdown-grace-seconds` defaults to 60, under a session's
90 s, its registry text saying why, and the planner's pinned draft digest moves
with it. A user unit's 5 s, which the unit's `TimeoutStopSec=infinity` cannot
lengthen, is issue 7's, opened for section 5's design.

**Issue 12, found while building S4: what issues 5 and 6 left unsaid, agreed.**
On the lab of section 4, A and B two builds of the tree and N the tree at
0.30.0 and IPC schema 13: B's run beside A's idle daemon drained it and started
B's in the same invocation, exit 0; beside A running a job it was refused,
`daemon_draining` (exit 112), and so was A's own run, A exiting by itself at
its job's end; N drained and replaced B's idle daemon, of an older schema to N;
and B beside N's daemon was refused. Four things the issues did not say were
settled in the build. The rule. A drained daemon holding no job that has not
exited within `daemon.start-timeout` refuses the submission in issue 5's
layout (in the unit test: a daemon exits within milliseconds):

```
daemon_draining: no job running, not exited after 5s; none submitted; karvi daemon stop, or --no-daemon
  daemon build 9Au3WHU839F5xE-67H93 0.29.0
  client build XfTtoeK1qq9HkGakcVu7 0.29.0
```

A daemon of a newer IPC schema, whose build the client cannot read, is refused
with the schemas stacked as the builds are, and `job follow` and `job cancel`
beside a daemon of another schema name the karvi that speaks it, an older
daemon's by the version it answered with, a newer one's as the newer karvi:

```
daemon_incompatible: the daemon speaks a newer IPC schema; none submitted; karvi daemon stop from the newer karvi, or --no-daemon
  daemon ipc_schema 13
  client ipc_schema 12
daemon_incompatible: the daemon speaks an older IPC schema; follow its jobs with karvi 0.29.0
  daemon ipc_schema 12
  client ipc_schema 13
```

The dry run's daemon line and the exercise report's name the daemon's build
after its version, so that `daemon_other_build`'s finding is read against it:
`daemon local: incompatible pid=… version=0.29.0 build=XvVcKUyDY-UJ1l3tZw8E
ipc_schema=12`. An interrupt during the sequence's wait, for a drained daemon
to exit or a launched one to answer, is `cancelled` (exit 113), nothing having
been submitted, where it was `daemon_start_failed` (112). A daemon of another
build that prepares the job a second time, after the sequence has run once
more, is refused `daemon_incompatible`, its registry text saying so. *Not
taken:* the client stopping a drained daemon that has not exited (a client
drains and never stops); the schemas on one line (two values compared are read
stacked); the client's build on the dry run's line (`karvi version` names it);
a code of its own for the second prepare (three daemons in one invocation, the
code that names a daemon the client will not use).

**Issue 13, found while designing section 5: the unit's kill mode, agreed.** The
packaged unit names no `KillMode`, so systemd's `control-group` applies: a stop
sends SIGTERM to every process of the unit at once, the daemon and each OpenSSH
process of the system transport. On a transient user service with
`TimeoutStopSec=infinity`, as issue 7 has the unit, a 12-second job (`sleep 12;
echo done`) through the system transport to 127.0.0.1 and the unit stopped 3 s
into it: under `control-group` the stop returned at 3.1 s, the job's session
lost (`command_session_lost`, exit 101, its summary `errored`); under
`KillMode=mixed`, SIGTERM to the daemon alone and SIGKILL to what remains once
it has exited, the job ran to its end, exit 0, `completed`, the stop returning
at 12.3 s; under `mixed` with a grace of 4 the daemon cancelled and recorded it
at 7.1 s, `incomplete_shutdown` (exit 106), nothing left in the unit's cgroup. A
job of the native transport has no child and drained under either, as on issue
7's lab. The rule. The packaged daemon unit sets `KillMode=mixed` beside
`TimeoutStopSec=infinity`: a stop or a restart signals the daemon alone, which
drains and ends its own sessions within its grace, and systemd kills what
remains after it exits; the unit's comment says so. A login session's scope,
where a client-launched daemon runs, stops by `control-group` too, so at a
shutdown, or a logout that ends the user's processes, that daemon's jobs of the
system transport end at once, recorded as on the service; no unit of karvi's
sets that scope. *Not taken:* `control-group` (every OpenSSH session cut with
the daemon's SIGTERM, the drain defeated for the system transport); `process`
(the daemon alone signalled, and what it leaves keeps running after it).

**Issue 14, the service account's daemon at a host's shutdown, agreed.** Issue
11 found a user unit's daemon under `user@.service`'s 5-second stop at a
shutdown, which the unit's `TimeoutStopSec=infinity` cannot lengthen. With
netops.test standing for the service account, a 12-second job on the fake
device, and the stop 3 s into it. A user unit (`TimeoutStopSec=infinity`,
`KillMode=mixed`) under the account's user manager, the manager stopped as a
shutdown stops it: the daemon killed 5 s later, the run losing its follow
(`follow_stream_lost`, exit 111), the job without its summary, `d.sock` left.
The same with a drop-in for that account's manager alone raising its stop to 90
s: the job completed, exit 0; but a drop-in named `karvi-s5.conf` sorted before
Ubuntu's `timeout.conf`, which won, and the stop stayed 5 s, where one of the
same name or sorting after it took. A transient system unit, `User=netops.test`,
`TimeoutStopSec=infinity`, `KillMode=mixed`, `Wants=` and
`After=network-online.target`, no user manager and no linger: the stop waited,
and the job completed, exit 0, at 12.7 s. `network-online.target` is loaded and
active in the system manager and `not-found` in a user manager, so the packaged
user unit's `After=` ordered nothing. Found: logind's `RemoveIPC=yes`, the
default, removes every file an account owns under `/dev/shm` 10 s
(`UserStopDelaySec`) after its last logind session ends, a user manager started
for it counting as one: a first run of the system unit's case lost its running
job's manifest and `commands.jsonl` so, the job ending `errored`. System users
are excluded (`logind.conf(5)`), a lingering user is never finalized, and `sudo
-u` opens no session. The rule. A service account's daemon runs under a system
unit: the package ships the template `karvi-daemon@.service`, `User=%i`, which
the administrator enables for the account, `systemctl enable --now
karvi-daemon@ACCOUNT.service`, started after the network, stopped at a shutdown
before the network goes, and bounded by the daemon's grace alone
(`TimeoutStopSec=infinity`, `KillMode=mixed`), with `Restart=on-failure` and the
idle timer off as before, and no user manager or linger. The account is a system
user (`adduser --system`), whose files logind leaves alone. The packaged user
unit `karvi-daemon.service` is removed. Issue 7's words move with it: no
`loginctl enable-linger` and no `systemctl --user`; `daemon status` names `unit:
karvi-daemon@ACCOUNT.service`; `daemon stop` and `daemon restart` refuse naming
`systemctl restart` of that unit; and the crun unit's comment names the
template. An operator's own daemon is the client's launch (issues 1 to 6); an
operator who kept one through a logout under the user unit on a host that ends
users' processes at logout no longer can. *Not taken:* the user unit as issue 7
had it (killed 5 s into every shutdown on Ubuntu); the user unit with a drop-in
for the account's user manager (three things to set, a drop-in's name that
loses without a word, and no order against the network); a packaged drop-in for
every user's manager (every user's shutdown changed). Noted, not opened: an
operator's own daemon running after the operator's last logout loses the
operator's files under `/dev/shm`, the scoreboards among them, 10 s later.

**Issue 15, how a client knows a daemon is systemd's, agreed.** Issue 7 has a
client never drain a unit's daemon: drained, the daemon exits 0, which
`Restart=on-failure` does not restart, so after an install the account's first
run would leave it without a daemon until the administrator acted. Neither the
daemon's pid nor its parent tells who started it: a client's launch from a login
session has PID 1 for its parent, as a system unit's daemon has, and a client's
launch from a user service's shell the user manager, as a user unit's daemon
has. The daemon's environment and cgroup would tell it (`INVOCATION_ID` set and
the cgroup ending in the unit's `.service`, where a client's launch, which
filters the environment, has no `INVOCATION_ID`), at the price of the daemon
reading both and its answer naming its unit and its manager. The client's own
configuration says it more plainly. The rule. `daemon.launch` names who starts
the account's daemon, a word, as `display.color` takes one: `"client"`, the
default, the client starting its own daemon as issues 1 to 6 have it, for an
operator; `"systemd"`, set for the service account by the install script, or
locked for every operator of a host in the site's global file, the daemon
started by the unit `karvi-daemon@USER.service`, USER the client's own account.
Under `"systemd"` a client sends no drain and starts no daemon: a daemon of its
own build not draining takes the submission; a daemon of another build refuses
it, never drained, in issue 5's layout:

```
daemon_incompatible: the daemon runs another build; none submitted; systemctl restart karvi-daemon@karvi.service, or --no-daemon
  daemon build 9Au3WHU839F5xE-67H93 0.29.0
  client build XfTtoeK1qq9HkGakcVu7 0.29.0
```

A draining daemon, stopping under its unit, refuses it `daemon_draining` as in
issue 5; with no daemon the submission and `daemon start` are refused
`daemon_unreachable`, naming `systemctl start` of the unit; `daemon stop` and
`daemon restart` are refused with a new code, `daemon_managed`:

```
daemon_managed: daemon.launch is systemd; systemctl stop karvi-daemon@karvi.service
```

The dry run reports a daemon of another build as an error, and `daemon status`'s
remediation names the unit's restart. The daemon is unchanged: it names no unit
and reads neither its environment nor its cgroup, which replaces issue 7's
`unit:` line, its `INVOCATION_ID`, and its boolean `daemon.launch`. *Not taken:*
the daemon knowing its unit from `INVOCATION_ID` and its cgroup (a reading and
two fields where the client's setting says it); the parent pid (above);
`daemon.launch` a boolean (`false` says what a client does not do, not who
does); `"systemd-managed"` (the key already says launch); the refusals naming
"its unit" (the install script enables exactly `karvi-daemon@USER.service`).

**Issue 16, the service account's install and its removal, agreed.** What it
gains: the service account's daemon under systemd set up on a host in one
command, run as root, and undone in one, where OPERATIONS would otherwise give
the administrator steps to follow and to remember for their undoing. It waits on
issues 14 and 15, the template unit and `daemon.launch = "systemd"`, and is
built with them. Found while designing it: a home at `/var/lib/karvi`, one of
karvi's two system roots, owned by the account at 0700, would refuse other
operators' runs, which look for `/var/lib/karvi/shared` and
`/var/lib/karvi/users/<username>` there and pass by an absent one but not one
they may not read (`internal/osutil/paths.go`, read, not run). The rule. A bash
script, `karvi-sysutil`, in the tree's `packaging/sbin/` and installed as
`/usr/sbin/karvi-sysutil` with a manual page `karvi-sysutil(8)`, its commands
naming their object as karvi's do: `sudo karvi-sysutil daemon install [--group
NAME]` and `sudo karvi-sysutil daemon remove [--purge]`. It runs as root alone,
directly or through `sudo`, and exits 1 otherwise. `daemon install`, in order:
runs `karvi setup shared --group NAME`, which reports each place `exists` on a
host already set up, so that the site's shared trees and `/opt/karvi/users`
exist, every operator's jobs, collections, and transcripts then going to the
trees under `/opt/karvi/shared`; makes the account `karvi`, a system user (issue
14) with its group, its home `/opt/karvi/users/karvi`, which is also its private
root, and no login shell, an existing account of that name taken only when it is
a system user; adds it to the operators' group, `netops` unless `--group` names
another, a group that does not exist refused; writes the account's
`/opt/karvi/users/karvi/.config/karvi/config.toml`, its own and mode 0600, with
`[daemon] launch = "systemd"`, a file already there refused, never edited;
checks as the account that `karvi config show daemon.launch` says `systemd`, so
that a global file setting `config.allow-user-layer = false` is found; checks
that the package's template unit is installed, refusing without it, and runs
`systemctl enable --now karvi-daemon@karvi.service`; checks `karvi daemon
status` as the account; each part entered in the record
`/etc/karvi/service-karvi.installed` as it is made or found (below). The record
states that the unit runs the daemon as the account with the configuration karvi
reads for it, the global file (`/etc/karvi/config.toml`, else
`/opt/karvi/config.toml`, the first that exists) and then the account's own,
named by its full path, and lists what the install made as against what it
found. `daemon remove` undoes what the record lists, in reverse: `systemctl
disable --now` of the instance, the stop waiting for its jobs under the daemon's
grace as at a shutdown; and the configuration file and the group membership,
each when the install made it. The account and its home stay, and the record
keeps their lines; under `--purge` the account's files in the shared trees and
the shared scratch go to root, and the account with its home, when the install
made it, and the record go too (below). What the install found is left, and so
are the template unit, the package's, and the shared trees, which hold every
operator's work. karvi reads no configuration file in a private root: only the
global file, the account's `~/.config/karvi/config.toml`, and `--config`. *Not
taken:* the home `/var/lib/karvi` (above); `karvi-service` (at the operator's
word, a name for root's system tasks); the bare `install` and `remove` (read as
installing karvi); the script in `/usr/share/karvi` (not on root's path) or
`scripts/` (the tree's test and release tools, not shipped); `karvi setup
service` in Go (the operator's bash, its work `useradd` and `systemctl`).

**Issue 16, continued: the template unit's place, agreed.** What it gains: the
unit an instance runs is the installed release's, where a copy the install made
into `/etc/systemd/system` from `/usr/share/karvi/systemd/system` would keep its
settings through every later upgrade without a word, this chapter's own
`KillMode` and `TimeoutStopSec` among them. It waits on nothing. The rule. The
package installs the template where systemd finds a package's units,
`/usr/lib/systemd/system/karvi-daemon@.service`, the one unit it installs there,
and an upgrade replaces it. A template runs nothing until an instance is
enabled, so nothing the package installs is active until the site chooses, as
before. The package never enables, starts, or restarts an instance (issue 7):
`dh_installsystemd` makes no maintainer-script snippet for a unit named with `@`
(`/usr/bin/dh_installsystemd`, read, not run), so the rules need no override. A
site's own settings go in a drop-in,
`/etc/systemd/system/karvi-daemon@.service.d/`, which an upgrade never touches.
`karvi-sysutil` copies no unit: `daemon install` refuses without the template
(`karvi-daemon@.service not installed; install the karvi package`), and `daemon
remove` leaves it. An install from the release bundle places the file as
BUILD-HOWTO section 10 says. *Not taken:* the install's copy into
`/etc/systemd/system` (stale after every upgrade); `systemctl link` (a second
way of placing a unit for the administrator to recognise); `daemon install` run
again after each upgrade to refresh the copy (a step to forget).

**Issue 16, continued: the reload at an upgrade, agreed.** What it gains: the
administrator's restart after an upgrade runs the new release's unit. It waits
on the template's place (above). Found: an upgrade replaces the template's file
and systemd keeps the unit it loaded. On a runtime user template standing for
it, its file replaced while an instance ran: a restart without a `daemon-reload`
warned that the file had changed on disk and ran the old unit, its `KillMode`
and its command; a `daemon-reload` alone gave the running instance the new
`KillMode` at once, its pid the same, and the new command at its next restart.
`dh_installsystemd` makes no reload for a template, and systemd's dpkg triggers
watch no unit directory. The rule. The package runs `systemctl --system
daemon-reload` itself, as debhelper's snippets do for any other unit:
`packaging/debian/karvi.postinst` at `configure` and dpkg's `abort-` cases,
`packaging/debian/karvi.postrm` at `remove`, each when systemd runs
(`/run/systemd/system` exists) and `DPKG_ROOT` is empty, a failure ignored. It
enables, starts, and restarts nothing. After an upgrade the administrator's one
step is `systemctl restart karvi-daemon@karvi.service`. *Not taken:* the
administrator's own `daemon-reload` before the restart (forgotten, the restart
runs the old unit with a warning alone).

**Issue 16, continued: what a removal keeps, and `--purge`, agreed.** What it
gains: no later account takes over the service account's files. It waits on
nothing. Found: with the shared trees in place, the account's home holds its
configuration, its trust store, and the daemon's log and state; its jobs,
collection files, and transcripts are in the shared trees, and its scoreboards,
the ledger files it last wrote, and its scratch in the shared scratch, all owned
by its uid (FILES section 2). `adduser --system` gives a new account the lowest
free uid from 100 (`first_avail_uid` in `/usr/sbin/adduser`, read, not run): an
account removed hands its uid to the next system account a package makes, which
would own the service account's jobs and collections, devices' configurations
among them, and could open them to anyone. The rule. `daemon remove` stops and
disables the instance and removes the configuration file and the group
membership, each when the install made it; the account and its home stay, its
files keeping their owner, and a later `daemon install` takes the account back
with its trust store; the record keeps its lines for the account and its home,
so that a later `daemon remove --purge` knows the install made them. `daemon
remove --purge` does the same, then gives every file the account owns in the
shared trees and the shared scratch to root, its group and mode unchanged, so
that the operators read them still and no later account owns them; removes the
account and its home, when the install made it; and removes the record. *Not
taken:* the account removed by a plain `daemon remove` (its uid reused); its
files left in the shared trees under a removed uid at `--purge` (the same); its
files there removed at `--purge` (other operators' jobs sit in day folders it
made, and they are the site's records).

**Issue 16, continued: an install or a removal run again, agreed.** What it
gains: an install that failed partway is finished by running it again, or
undone, where a record written last would leave none: its account taken as found
by the next run, and so never removed, and its configuration file refused. It
waits on nothing. The rule. The install enters each part in the record as it
makes or finds it, so that a failed install leaves the list of what it did.
`daemon install` reads the record: each part it lists is checked and reported
`exists`, a part missing is made, and the two checks, `daemon.launch` and
`daemon status`, always run; run again on a whole install, it changes nothing
and reports each part `exists`, as `karvi setup shared` does, and after a plain
`daemon remove` it takes the account back and makes the rest. A configuration
file the record does not list is refused, as before. A `--group` other than the
one whose membership the record lists is refused, the two stacked, naming
`daemon remove`. `daemon remove` reports a part already gone `absent`, and
without a record is refused: `no service installed:
/etc/karvi/service-karvi.installed absent`. *Not taken:* a second install
refused outright (a failed one cleaned by hand); the record written last
(above).

**Issue 16, continued: no dry run, and an install that repairs, agreed.** What
it gains: a refused install leaves the host as it was, and an install run over
an existing one sets right what has drifted from what it made. It waits on
nothing. The rule. `karvi-sysutil` has no `--dry-run`: `daemon install` checks
every refusal before it changes anything (root, the template installed, the
group, an account `karvi` that is not a system user, a configuration file the
record does not list, a `--group` other than the record's, the recorded uid held
by another account), so that a refusal changes nothing and a failure partway is
an error it did not foresee, which the record covers; the manual page lists the
steps. Over an existing install, `daemon install` repairs each part the record
lists as made: a part missing is made again, the account with the uid the record
holds, so that its files keep their owner; the account's home and login shell,
the home's owner and mode, the configuration file's owner and mode (the
account's, 0600), and the group membership are set back; and the instance is
enabled and started when it is not, after `systemctl reset-failed` when it
failed. Each part is reported `made`, `exists`, or `repaired`, a repaired part's
value as found over the value set, stacked. It repairs neither the configuration
file's content, which the administrator may have added to (a `daemon.launch`
other than `systemd` is refused, stacked, naming the file), nor a running daemon
of another build, which waits on the administrator's restart (issue 7), the
status naming it. *Not taken:* `--dry-run` (a second path through the script to
keep in step with the first, its answer only as good as what it can check before
anything is made); a repair that rewrites the configuration file (the
administrator's additions lost); a repair that restarts the daemon (the
restart's moment the administrator's).

**Issue 16, continued: the test, in a container, agreed.** What it gains:
`karvi-sysutil`, the package's template and maintainer scripts, and the
account's daemon tested as root on an Ubuntu 26.04 host that is not this one, at
the operator's word, so that nothing here needs `sudo` or changes. It waits on
the S5 build. Found: `ubuntu:26.04` (Ubuntu 26.04.1 LTS, systemd 259.5) with
systemd its PID 1 under Docker 29.8.2, without `--privileged`; as Docker runs
it, systemd exits 255, `Failed to create /init.scope control group: Read-only
file system`, and with `--cap-add SYS_ADMIN` alone the same; with `SYS_ADMIN`,
AppArmor unconfined, a private cgroup namespace, and an entrypoint that remounts
`/sys/fs/cgroup` writable, it runs with no unit failed, logind and sshd up. In
it, logind removed an ordinary user's `/dev/shm` file 13 s after the user's ssh
session ended and kept a system user's, and `docker stop`, systemd's halt
signal, waited out a unit's 8-s stop, systemd exiting 0, as on this host (issue
14). The rule. `scripts/sysutil-smoke-test.sh PACKAGE` builds the image
(`ubuntu:26.04` with systemd, logind, adduser, sudo, and OpenSSH), boots it with
no network, installs PACKAGE with `dpkg -i`, and runs: the refusals (not root,
no template, the group missing, a `karvi` account not a system user, a
configuration file the record does not list), each exiting 1 with the accounts,
`/opt/karvi`, and `/etc/karvi` as before; the install, each part `made`,
`daemon.launch` `systemd` as the account, and `daemon status` running; the
install again, each part `exists` and nothing changed; the repair, the
membership, the configuration file's mode, and the instance broken and the
account removed, each `repaired` or `made`, the account with its uid; a
`--group` other than the record's, refused, stacked; the shutdown, a 12-s job
and `docker stop` 3 s into it, the job's summary after `docker start` saying it
completed; RemoveIPC, an operator's ssh login and logout, the account's files
under `/dev/shm` there 13 s later; the upgrade, the installed template changed
by hand and PACKAGE installed again, the instance no longer needing a reload and
its daemon's pid the same; the removal, the account and its home kept, `absent`
at a second removal, the account taken back by an install, `--purge` giving its
shared files to root and removing it, and a removal without a record refused;
and `dpkg -r`, the template gone and systemd reloaded. It removes its container
and image at the end, and touches no other. Every connection is to the
container's own sshd on 127.0.0.1, which needs no network; the image is built
with one, for its packages. The unit's order against the network is the one
thing the container cannot show, with a network or without: Docker sets up its
interface outside its systemd. The test reads the unit's `Wants=` and `After=`
instead, systemd stopping units in the reverse of their start order. It is run
by hand at S5's end and by `verify-release.sh` beside `check-deb.sh` (S6); the
battery does not run it, since it needs Docker and a package. *Not taken:* the
test with `sudo` on this host (the host changed); LXD (here only its installer,
which needs `sudo` and adds a bridge, NAT rules, and a storage pool to this
host); `--privileged` (every capability and the host's devices, where one
capability and the cgroup's remount do); a network in the container (it reaches
this host and what this host reaches, the site's devices among them, and tests
nothing loopback does not).

**Issue 17, found while building S5, agreed but its first point.** On S5's lab
builds, the client's (`5a429b3-s5a`) and the package's (`5a429b3-s5b`), the
battery and `scripts/sysutil-smoke-test.sh` passed. The points. (1) A daemon of
a newer IPC schema under `daemon.launch = "systemd"`, which issue 15 left
unsaid: built refusing the submission, `daemon start`, and the dry run,
`daemon_incompatible`, the schemas stacked, naming `systemctl restart` of the
unit, where `karvi daemon stop` from the newer karvi would be refused
`daemon_managed`; its review is the next issue. (2) `karvi-sysutil` reports a
part it makes `created`, the word `karvi setup shared` writes in the same output
above it; the record keeps `made` and `found`. (3) An existing account `karvi`
is taken only when it is a system user whose home is `/opt/karvi/users/karvi`,
since karvi reads the account's configuration from the home the password
database names; another home is refused, the two stacked. (4) `--purge` removes
the account's own spool directories, `/tmp/karvi-UID` and `/var/tmp/karvi-UID`,
with its home. (5) The package depends on `adduser`, whose `adduser`,
`addgroup`, `deluser`, and `delgroup` the script runs. (6) The template keeps
the user unit's other settings, `NoNewPrivileges=yes`, its limits, `UMask=0077`,
and no file-system sandbox, the daemon writing where its clients read; under it
a job's folder was 2750 and its files 0640 in the operators' group, as FILES
says. (7) The test's job runs on karvi's fake device, built from the tree, and
the operator logs in through the container's sshd, both on its 127.0.0.1. Found
by the test: the account made again with its recorded uid, 100 in the container,
by `adduser --system --group --uid 100` failed, `groupadd: GID '100' already
exists`, Ubuntu's `users`: the script makes the account's group first, `addgroup
--system`, at a gid of its own, and the account in it. Noted, not opened: the
daemon upgrade suite waits 2 s for `go run` of its fixture, which a cold build
cache exceeded under three lanes in a fresh copy of the tree; the battery passed
again with the cache warm.

**Issue 17, continued: the first point, agreed.** On S5a's lab build beside a
fixture daemon of IPC schema 13, the client's 12: under `daemon.launch =
"client"` `daemon start` was refused naming `karvi daemon stop` from the newer
karvi; under `"systemd"` naming `systemctl restart` of the unit, and `daemon
stop` was refused `daemon_managed`; exit 112 throughout. Under `"systemd"` the
unit runs `/usr/bin/karvi`, so a daemon newer than the client follows a rollback
(BUILD-HOWTO section 10, `apt install --allow-downgrades`), its daemon running
the newer program until restarted, or a client that is not the installed karvi.
The rule, as built: the refusal names `systemctl restart` of the unit, which
stops the daemon under its grace whatever its schema and starts the installed
karvi; for a client that is not the installed karvi the stacked schemas show it.
*Not taken:* the client shape's `karvi daemon stop` from the newer karvi
(refused `daemon_managed`, and gone after a rollback); the client reading the
daemon's `/proc/PID/exe` to tell a rollback from another copy (a reading for a
rare case).

**Issue 18: the jump box's rollback, not taken; the idle timer's default
10m.** On the lab, build N's daemon (0.30.0, IPC schema 13) ran a 12 s job
beside S5a's karvi (0.29.0, schema 12), its operator's own under `"client"`:
`run` was refused naming `karvi daemon stop` from the newer karvi, which the
rollback removed; `daemon status` said `daemon not running or unreadable`;
`daemon stop` and `daemon stop --grace` were refused `ipc_schema_incompatible`;
exit 112 throughout. A `SIGTERM` to the socket's listener drained the daemon,
the job completed with exit 0, and the older karvi then launched its own. The
gap considered: `daemon stop` reaching a newer daemon by signal, its pid from
the socket's peer credentials. Not taken, on the owner's word: an operator
does not downgrade; the administrator does, and ends the running daemons or
restarts the host. In its place, `daemon.shutdown-idle-timer`'s default
becomes `10m` from `1h`, so that after an upgrade or a downgrade an idle daemon
of the old build is gone within some ten minutes of its last job, at the cost
of a relaunch of some 80 ms after a longer pause. The unit's timer stays off.
*Not taken:* the signal from `daemon stop`, its options `--grace`, `--after`,
and `--force` (the operator's tool for the administrator's step); naming
`kill PID` in the refusal; the default left at an hour.

**Built.** In sections on the operator's word, each with `go test ./...` and
every suite on a lab build of the tree: S1 `ffb61ba` (issues 1 and 2: the build
read from the Go build ID, `karvi version`'s `build:`, `daemon status`'s pairs,
`build_unreadable`); S2 `9386767` (issue 3: IPC schema 12, execution plan 13,
the prepare answer's `daemon` block checked); S3 `75a1406` (issue 4 with issues
10 and 11: the drain that exits, every stop naming its mode, the grace 60); S4
`75e12f0` (issues 5, 6, and 12: `ensureDaemon`'s sequence, the dry run's
findings, follow and cancel across builds); S5a `7a7967a` and S5b `4989570`
(issues 7 and 13 to 17: `daemon.launch`, `daemon_managed`, the template unit,
`karvi-sysutil`, the package's reload, the container test); `ab37589` (issue
18: the idle timer's default `10m`); S6 `d1da703` (issue 8: no build time,
`make build`'s one commit default, the verifiers' check of the build, and
`verify-release.sh` running the container test, which with the whole battery
passed in a clone of the tree, 451 s; the release tools lost `BUILD_TIME`, and
their prior was emptied there, the tools running at a release alone); and the
closing section, the written documents (issue 9, amended by issues 13 to 18):
DESIGN sections 7, 8, 14, and 16; OPERATIONS' "Upgrade" and its new section "A
service account's daemon under systemd"; QUICKSTART's "After an upgrade";
ARCHITECTURE's "Daemon upgrade boundary" and its daemon paragraph; README;
BUILD-HOWTO sections 4.2, 4.3, 8, and 10; BUILDING; BUILD-QUALIFICATION, its
daemon upgrade gates the suite's four steps; `karvi-daemon(1)`'s FILES;
`examples/config.toml`'s commented `[daemon]`; FILES section 4.7; COLLECTION
section 7; CONTRIBUTING; the CHANGELOG; and the ROADMAP, whose Next item is
removed, the next the operator's. At the release, not before:
`BUILD-RESULT.md` and `release-manifest.json` name the build, and
BUILD-QUALIFICATION's history of priors says there was none for it.

**Issue 19, found writing the documents: the service account's setup from the
bundle, agreed.** What it gains: the operator's rule that neither the package
nor the bundle sets up a model, and both carry the same method for the site
that chooses a service account's daemon over operators' own daemons, with the
shared trees or without. It waits on nothing. Found: `karvi-sysutil` and the
template unit both named `/usr/bin/karvi`, the package's place, where an
install from the bundle linked karvi from `/usr/local/bin` and placed neither,
BUILD-HOWTO section 10 giving its commands by hand; this host's systemd 259
resolves a bare program name in `ExecStart` along its fixed search path,
`/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin` (`systemd-path
search-binaries-default`, `systemd.service(5)`), and reads system units from
`/usr/local/lib/systemd/system`. The rule. The template's `ExecStart` names
`karvi` bare, so one file serves both installs, systemd finding the bundle's
`/usr/local/bin/karvi` first as `PATH` does; `karvi-sysutil` runs the first of
`/usr/local/bin/karvi` and `/usr/bin/karvi`, in that order, and its refusal
without the template names both installs. The bundle carries the install,
`sudo ./scripts/install.sh`, in place of section 10's commands: the four
executables `karvi`, `karvi-askpass`, `karvi-prune`, and `karvi-sysutil` under
versioned names in `/usr/local/lib/karvi`, the first three linked from
`/usr/local/bin` and `karvi-sysutil` from `/usr/local/sbin`, as the package has
it in `/usr/sbin`; its manual page in `/usr/local/share/man/man8`; the template
in `/usr/local/lib/systemd/system`; and `systemctl daemon-reload`, enabling and
starting nothing. The site opts in with `sudo karvi-sysutil daemon install` as
under the package. A rollback is the older bundle's `install.sh`, as `apt
install --allow-downgrades` is the package's: the links repointed, that
release's template back, systemd reloaded, and the administrator's restart of
the unit where one runs. The container test gains a step: the install from the
bundle on the host without the package, the daemon set up and running the
bundle's karvi, then removed. *Not taken:* `karvi-sysutil` writing a drop-in
for `ExecStart` (a second file to keep in step); the copied template edited
with `sed` (a unit other than the release's); a bundle install into
`/usr/bin` (the package's place); `ExecStart=/usr/bin/env karvi` (the bare
name, one process fewer); the commands left by hand (three more steps to
remember at each upgrade and rollback).

**Issue 19, built.** `verify-release.sh` in a clone of the tree with the issue
applied passed the tests, every suite, and the package's check, and the
container test stopped at its new step: in the container root may not read the
daemon's `/proc/PID/exe` (another account's, and Docker grants no
`CAP_SYS_PTRACE`), and systemd's `ExecStart` property keeps the bare name,
resolved only at the exec. The step now holds the bundle's
`/usr/local/bin/karvi` the host's one karvi and the daemon answering it
`compatible: true`; run again on the same package, the container test passed its
eleven steps, the daemon set up from the bundle running
`/usr/local/lib/karvi/karvi-v0.29.0`, a second `install.sh` reloading systemd
with the daemon's pid the same.

## 58. The documents on GitHub Pages (2026-10-12)

At the operator's word: the HTML published with the repository's Pages.

**The evidence.** The repository is public, and its Pages were on with GitHub
Actions as their source and `main` named, but nothing had deployed: the
repository has no workflow, and `https://robert-patrick-texas.github.io/karvi/`
answered 404. `make html` at the tag `karvi-v0.29.0`, in a clone, wrote 40
pages and 3 other files, 4.3 MB, the footer `karvi-v0.29.0`.

**The rule, agreed.** The published site is the latest release's, since its
readers have the released bundle and the development line's documents name
what the release has not (`scripts/install.sh`, the service account's daemon,
the drain). It is the branch `gh-pages`, holding the site `make html` builds at
the release's tag and an empty `.nojekyll`, so that Pages serves it as it is,
with no history of the tree's; Pages deploys from that branch. At each release
`release-tools/pages.sh` builds the site from the tag, replaces the branch's
content with it, and commits and pushes it when it differs. *Not taken:* a
GitHub Actions workflow building the site (a file on `main`, which moves only
at a release, and Go 1.27 on GitHub's runners); the development line's site.

**Executed.** The branch made from the site, `2c5a773`, pushed, and Pages set
to deploy from `gh-pages` at its root (`build_type` legacy); the build asked
for, `built` within 30 s; each of the site's 43 files answered 200 at
`https://robert-patrick-texas.github.io/karvi/`, the index's footer
`karvi-v0.29.0`, the stylesheet `text/css`. `release-tools/pages.sh`, run
then, rebuilt the site from the tag the same to the byte and left the branch
(`gh-pages unchanged`). README's HTML item names the site, and DESIGN section
16's entry the branch and the step.

## 59. The release 0.30.0 (2026-10-13)

The seventh public release, on the operator's word and number, carrying
chapters 49 to 57 (58, the Pages site, adds none); the daemon IPC schema moves
from 11 to 12, and for the first time since it moved there is no lifecycle
replay. The sequence is [chapter 48](#48-the-release-0290-2026-10-09)'s, with
the differences chapter 57 left for the release.

**What it gains.** A site upgrades an operator's daemon by running karvi, the
next submission draining a daemon of another build; runs a service account's
daemon under the package's template, set up by `karvi-sysutil`; installs the
bundle with `scripts/install.sh`; and has every change since 0.29.0, the
socket directory, one read of the configuration, the credential helper and
`%operator%`, the stores' keys checked at load, the transports' own algorithm
lists, and a stream's `--restart`, from a published, checksummed bundle and
package, with the documents on GitHub Pages at the release.

**Before the number.** The release tools were archived first
(`~/karvi/backup/archive-2026-10-12-8`: a mirror of the tree at `45a3a8e` and
the six tools as they were). Nothing in them changed: `common.sh`'s prior was
already empty and `evidence-rest.sh`'s skip line named `common.sh`, both since
chapter 57's S6. The verifiers already checked the tree's counters (IPC 12,
job 3, registry 29). The registry's new keys already said `Since: "0.30.0"`
and the error registry's retirements `v0.30.0`; `internal/configload`'s
removed keys named their release by a constant `nextRelease`, "the release
after v0.29.0", already `"v0.30.0"`. At the number it became `removedV0300`,
its comments saying v0.30.0, as `reviewRelease` was named at v0.14.0, so that
no later key takes "next" for a release that has shipped.

**The compatibility example.** v0.29.0's daemon listens on `daemon.sock`,
which this client never reaches (chapter 57, issue 8), so the example shows
that, not a refusal: the released v0.29.0 executable, copied out of `bin/` and
checked against `CHECKSUMS.sha256` before the rebuild, started its daemon; this
client's `daemon status` said `daemon_unreachable` (exit 110) for `d.sock`; its
run, an exercise to 192.0.2.1 so that the daemon it started contacted no
address, started a daemon of this build on `d.sock` beside the older one (exit
0, `device_contacted: false`); and each executable stopped its own daemon,
the older still running after this client's stop. *Not taken:* the older
daemon given `daemon.socket` at the new client's `d.sock`, as the replay can:
it predates the drain that exits, so it would stay `draining` (chapter 57,
issue 8), a case no site meets.

**The sequence, as run**, from the archive at 03:02 to the published check at
03:30 (UTC; 23:02 to 23:30 on the 12th, EDT):

| Step | Wall (UTC) | Result |
|---|---|---|
| the tools archived | 03:02:34 | a mirror at `45a3a8e` and the six tools; no tool changed |
| the baseline on a clean clone of `dev` at `45a3a8e` | 03:03:46 to 03:11:27 | gofmt, make, the release verifier with its package and container steps, exit 0 each |
| the number, the compatibility example, 1/3 | 03:11:52, 03:12:06 | `36812ae`; the build `P7zVqO_tVBEzQMcMrxna`; the released v0.29.0 daemon unseen by this client, each executable stopping its own |
| the core evidence | 03:12:11 to 03:14:06 | 1,020 named tests across 89 packages, vet 0, both socket lengths exit 0 |
| the documents | 03:15:03 | `f7c7dab` (2/3): `release/` from the v0.29.0 pattern, the build where the build time was, the upgrade by the drain; OPERATIONS' examples at 0.30.0 |
| the remaining evidence | 03:15:12 to 03:22:30 | the shipped checks exit 0, the release verifier exit 0 with the package and its container test, the checksums unchanged by its rebuild; the replay skipped |
| 3/3, the tag, `main` | 03:22:57 | `fdd19fe`, `karvi-v0.30.0`, `main` fast-forwarded from `c4e8e16` |
| the artifacts | 03:23:09 to 03:28:22 | the bundle and the package each reproducible byte for byte; the bundle verified from its own archive, the package checked against its extraction; 37,778,234 and 5,939,740 bytes |
| the package installed in a throwaway `ubuntu:26.04` | 03:28:42 | `apt install` exit 0 with `openssh-client` and `adduser`; the installed executables `CHECKSUMS.sha256`'s; `karvi-sysutil` and the template unit in place; 22 files under `/usr/share/karvi`, 0.29.0's 23 less the user daemon unit |
| the push, the site, the GitHub release | 03:28:53 to 03:29:49 | `dev`, `main`, and the tag pushed; `pages.sh` pushed the release's site (`dd08645`), built, its 51 files 200 and its footer `karvi-v0.30.0`; release `karvi-v0.30.0` with the five assets, marked latest; the assets downloaded back match |

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[2] the client's executable asks its daemon's status
daemon_unreachable: daemon not running or unreadable: dial unix …/base/socket/d.sock: connect: no such file or directory
exit=110
[3] the client exercises a run (target 192.0.2.1, TEST-NET-1)
exit=0
device_contacted: false
-- stderr
daemon started socket=…/base/socket/d.sock
[6] the client stops its daemon; the older is still there
pid 3213449 gone
pid 3213394 still present
[7] the older executable stops its daemon
pid 3213394 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.30.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.30.0-artifacts.sha256    # the assets downloaded back
karvi-v0.30.0-source-linux-amd64.tar.gz: OK
karvi_0.30.0_amd64.deb: OK
```

**Found on the way.** BUILD-RESULT named a forty-five-row v0100 suite; it runs
44 rows, and the 2/3 sweep says so. OPERATIONS' upgrade examples showed a drain
of `version=0.29.0`, true of the development builds that printed it but not of
the release, which never reaches a 0.29.0 daemon; 2/3 set them to 0.30.0. The
bundle is 37.8 MB, 21.9 MB more than v0.29.0's, 21.8 MB of it the seven images
added since, 2.9 to 3.3 MB each. The release verifier's container test pulled
`ubuntu:26.04` through the build and left no image; the install check pulled it
as an image, removed after, so Docker was as found. `golang.org/x/sys` is a
direct requirement now, and `go-version-m.txt` is v0.29.0's.

**Roadmap.** Unchanged by the release; Next is empty, the operator's next item
to be asked.

## 60. The release 0.30.1 (2026-10-13)

The eighth public release and the first patch release since the tree was
public, on the operator's word and number: no code since 0.30.0, the
executables rebuilt with Go 1.27.2, which the operator installed on the host
since 0.30.0 was built with 1.27.1.
Every counter is 0.30.0's, so there is no lifecycle replay; the compatibility
example is the drain. The sequence is [chapter
59](#59-the-release-0300-2026-10-13)'s, with one rule found at the baseline.

**What it gains.** A site has Go 1.27.2's security fixes in the packages
`karvi` links (`crypto/tls`, `net/http`, `net/textproto`, `os`; the helpers
link `os` alone), from a published, checksummed bundle and package, with
nothing to change: an operator's 0.30.0 daemon is drained by the first
submission after the upgrade, and OPERATIONS' upgrade examples are this
release's own output.

**Before the number.** The release tools were archived first
(`~/karvi/backup/archive-2026-10-13-2`: a mirror of the tree at `d957857` and
the six tools as they were). `common.sh`'s comment then said the first replay
would run against "the release after v0.29.0"; by its own rule, the newest
release at another schema, that becomes the newest release at 12, and the
comment says so. The prior stays empty.

**The baseline before the number.** The first baseline, on a clean clone of
`dev` at `d957857`, passed gofmt, `make`, the tests, vet, the race run, and
every suite, and stopped at the release verifier's package step:

```text
./scripts/build-deb.sh
build-deb: bin/ does not hold the executables CHECKSUMS.sha256 lists; the package of 0.30.0 carries the release's qualified build
make: *** [Makefile:64: deb] Error 1
verify-release exit=2
```

`build-deb.sh` reads the changelog's first heading: under `## Unreleased` it
packages a dev build, under a release's heading it requires `bin/` to be that
release's build. `dev` held two documents commits since 0.30.0 and no
`## Unreleased`, so its heading was still `## 0.30.0`, and the clone's build,
`karvi-v0.30.0-2-gd957857` with Go 1.27.2, could never be the release's; the
same holds for any release whose `dev` carries no code change. 0.30.0's
baseline passed because its `dev` held `## Unreleased`. Opened with what it
gains (a baseline that passes whole, the package and its container test
included, whatever `dev` carries) and what it waits on (nothing), the rule,
the operator's: *a release's change is in the changelog's `## Unreleased`
before its baseline runs; a release with no code change opens that block for
what does change.* `3a15ff7` opened it for the toolchain; the second baseline,
at `3a15ff7`, passed whole; `baseline.sh`'s header states the rule. *Not
taken:* the refusal accepted and the package left to the remaining evidence's
verifier (the baseline would never test it); `build-deb.sh` packaging a dev
build under a release's heading (the release's check weakened).

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.30.1 - 2026-10-13` under a
lead paragraph (every counter 0.30.0's, the module graph 0.30.0's, nothing for
a site to change). No registry key or retirement is new since 0.30.0, and
`internal/configload` holds no placeholder for a next release.

**The compatibility example.** The released v0.30.0 executables, copied out of
`bin/` and checked against `CHECKSUMS.sha256` before the release-identity
build replaced them, ran the older daemon beside this client, at its IPC
schema and of another build. Idle, the client's exercise to 192.0.2.1 drained
it and started its own in the same invocation; holding a ten-second job on the
fake device built from the tree, the client's run was refused, the builds
stacked, and the daemon exited after the job. Those two outputs are what
OPERATIONS' upgrade section shows, so 2/3 set its examples to them, where they
had shown builds of chapter 57's lab.

**The sequence, as run**, from the archive at 05:59 to the published check at
06:55 (UTC; 01:59 to 02:55, EDT), the stop for the baseline's rule and the stop
for the operator's word before the push included:

| Step | Wall (UTC) | Result |
|---|---|---|
| the tools archived | 05:59:37 | a mirror at `d957857` and the six tools; then `common.sh`'s comment |
| the first baseline, at `d957857` | 05:59:57 to 06:08:04 | everything to the package step passed; `make deb` refused, exit 2 |
| `## Unreleased`, the second baseline | 06:25:02; 06:25:10 to 06:32:36 | `3a15ff7`; gofmt, make, the release verifier with its package and container steps, exit 0 each |
| the number, the compatibility example, 1/3 | 06:33:15, 06:33:40 | `8d7ce4e`; the build `N5PmKyJFWom88FQHvi1o`; the v0.30.0 daemon drained idle, refusing busy |
| the core evidence | to 06:35:51 | 1,020 named tests across 89 packages, vet 0, both socket lengths exit 0 |
| the documents | 06:37:28 | `5bbbabf` (2/3): `release/` from the v0.30.0 pattern; OPERATIONS' examples the release's own |
| the remaining evidence | 06:37:36 to 06:45:11 | the shipped checks exit 0, the release verifier exit 0 with the package and its container test, the checksums unchanged by its rebuild; the replay skipped |
| 3/3, the tag, `main` | 06:45:31 | `7be89d0`, `karvi-v0.30.1`, `main` fast-forwarded from `fdd19fe` |
| the artifacts | 06:45:37 to 06:51:00 | the bundle and the package each reproducible byte for byte; the bundle verified from its own archive, the package checked against its extraction; 37,794,078 and 5,955,928 bytes |
| the package installed in a throwaway `ubuntu:26.04` | 06:52 | `apt install` exit 0; the installed executables `CHECKSUMS.sha256`'s; `karvi-sysutil` and the template unit in place; 22 files under `/usr/share/karvi`, as 0.30.0 |
| the push, the site, the GitHub release | 06:54:20 to 06:54:53 | `dev`, `main`, and the tag pushed; `pages.sh` pushed the release's site (`f687e26`), built, its 51 files 200 and its footer `karvi-v0.30.1`; release `karvi-v0.30.1` with the five assets, marked latest; the assets downloaded back match |

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.30.0 build=P7zVqO_tVBEzQMcMrxna
daemon started socket=/dev/shm/r301/compat/base/socket/d.sock
pid 3561681 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build P7zVqO_tVBEzQMcMrxna 0.30.0
  client build N5PmKyJFWom88FQHvi1o 0.30.1
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 3561783 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.30.1 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.30.1-artifacts.sha256    # the assets downloaded back
karvi-v0.30.1-source-linux-amd64.tar.gz: OK
karvi_0.30.1_amd64.deb: OK
```

**Found on the way.** The toolchain alone moved the bytes: `karvi` is 12,288
bytes larger, `karvi-askpass` 4,096, `karvi-prune` the same size with other
bytes; the bundle is 15,844 bytes larger and the package 16,188.
`go-version-m.txt` names go1.27.2 and the same modules; the default
configuration is 0.30.0's. `gh release create` outside a checkout needs `-R
OWNER/REPO`; the first call, from the tools' parent, created nothing. The
install check pulled `ubuntu:26.04`, removed after, so Docker was as found.

**Roadmap.** Unchanged by the release; Next item 1, shorter output strings,
waits on the operator's review of every message.

## 61. A list of jobs: `karvi job list` (2026-10-15)

The ROADMAP's Next item 2, opened on the operator's word for the next minor
release: a read-only `karvi job list` of the jobs in the output root, from the
summaries their folders already hold.

**The evidence.** A lab of the released 0.30.1 executable, the fake device
built from `765164a`, and a configuration with every path under the lab
(`sharedroot = "none"`): five jobs in process at 15:14 and 15:15 EDT on
2026-10-15, a `command`, three runs (one with a second device at an
unreachable address), and a run under `--timezone Pacific/Kiritimati`.

```console
$ ls -d jobs/*/*
jobs/261015/261015-151448-00
jobs/261015/261015-151449-00
jobs/261015/261015-151449-01
jobs/261015/261015-151533-00
jobs/261016/261016-091500-00
```

Every folder holds `summary.json` (2,603 bytes for the run of two devices),
which names the job, its start and end, its status, its exit, and its device
counts. The run with the unreachable device is `errored`,
`ExitPartialFailure` 101, one of two devices failed, its folder holding
`failed-devices.txt` with the device's name; the others are `completed`,
`ExitSuccess` 0. A `command` writes a folder as a run does, and two jobs in one
second take `-00` and `-01`. The Kiritimati run started at 15:15:00 EDT by its
summary's `started_at`, and its ID and day folder name that zone's date,
`261016`, while the host's was the 15th; the run 33 seconds later,
`261015-151533-00`, sorts before it. The manifest, which names the operator and
the selection, was 19,288 bytes for the two devices.

**What it gains.** An operator finds a job's ID, its result, and its folder
without listing day folders and reading JSON: the ID `job follow` and `job
cancel` take, and the `failed-devices.txt` a rerun takes (`--tf`).

**What it waits on.** Nothing: every finished job writes its summary, and the
list needs no daemon or credential; issue 2 moves the job summary schema from 3
to 4.

**Its issues, one at a time:** what it lists with no option; the filters; the
columns at a terminal's width and the rows' order; another operator's jobs in
shared mode; and a run under `--nof`, which leaves no folder.

**Issue 1, what it lists with no option, agreed.** On the lab above. The rule.
With no option, `job list` lists the newest 20 jobs of the operator's output
root, whatever their day: it reads the day folders newest first and stops once
it has 20, a running or unfinished job counting among them. Twenty lines and a
header fit a terminal of 24. *Why:* it always answers, whatever the day or the
timezone, and its cost does not grow with the retention. *Not taken:* today's
folder (empty after midnight, or holding only the 02:15 collection of
`packaging/cron/karvi-crun`; and which folder is today follows the effective
timezone, as the Kiritimati run's did); the last 24 hours (empty on a quiet
day, and every summary in the window read for its start); every job kept (31
days at `karvi-prune`'s default, the daily collection alone 31 lines).

**Issue 2, the filters, agreed.** On the lab above and two measurements. A copy
of the errored run's summary in 1,240 job folders, 31 days of 40, was read and
decoded whole in 38 and 61 ms (Python, the page cache warm), so a filter can
read back through every day kept. The summary names no device, its
`device_counts` the counts alone. `commands.jsonl` names one in every record
(`device.canonical_name`, beside `operator`, `activity_type`, and `command`) and
carries the output: a run of the fake's 65.7 MB `show big` wrote a
`commands.jsonl` of 66,605,035 bytes, read once for a name in 161 and 177 ms,
beside a summary of 2,549 bytes. The manifest names the devices the selection
resolved to (`plan.targets`, beside the inputs as typed in `selection`), 19,288
bytes for two devices. Where `output.<device>.txt` is kept, its name answers:

```console
$ ls jobs/*/*/output.dead-iosxe.txt
jobs/261015/261015-151449-01/output.dead-iosxe.txt
```

A site may turn off every output file but the summary and `commands.jsonl`, and
there the operator's question, what was run at a device and by whom, needs the
list by device. The rule. `job list` takes three filters, each judging the job
and applied before the count. `--last N` is the count, 20 by default, 0 every
job kept, as `karvi-prune`'s `--minfree 0` turns its floor off. `--failed` keeps
the finished jobs whose exit is not 0, a partial failure and a cancellation
among them; an unfinished job has no exit and is left out. `--target NAME` keeps
the jobs that reached a device, NAME taken as `run`'s `--target` takes it
(lowercased, a glob, repeatable, a job matching when any of its devices does);
the named device's own outcome is issue 3's. The job summary names the job's
devices, each with its outcome (one of `device_counts`' five), so the search
reads summaries alone: job summary schema 3 to 4. An unfinished job, without a
summary, is matched from the records its `commands.jsonl` holds so far. *Why:*
the searches an operator makes, at the cost of the file every site keeps, which
holds across the retention. *Not taken:* `--all` (in `run` and `crun` every
device of the inventory, and a second option for one limit); each job's
`commands.jsonl` searched (the cost grows with the output kept, not with the
devices); the manifest (its size grows with the plan, and it is a switch a site
turns off); the name of `output.<device>.txt` (a switch too); `--failed` judged
by a named device's outcome (one option with two meanings); dates, `--day` or
`--since` (the effective timezone's question again, answered by `--last 0`); the
kind of job, a column; the operator, issue 4. Found: the audit's
`command_completed` names its device inside `KARVI_AUDIT_JSON` alone, which
`journalctl` matches only whole, and a run under `--nof` leaves no folder while
its event still names the device; a `KARVI_DEVICE` field is ROADMAP Later, on
the operator's word.

**Issue 2, continued: the summary written at acceptance, agreed.** A run of
`show slow` at 20 seconds, killed (`kill -9`) after 3, left `261015-160057-00`
with a manifest of 17,368 bytes, a `commands.txt` of 10, and a `commands.jsonl`
and an `errors.jsonl` of 0, though the fake had been sent the command; its
manifest's `plan.targets` named `fake-iosxe`, its records nothing. A job's
summary is written last, and `InspectJobDirectory`, which `job follow` reads,
takes its presence for the job's end; `karvi-prune` reads its `final_status` and
keeps a folder whose summary is not final as live. The operator's word: the
devices go in the summary, since many sites turn the manifest off. The rule. A
job's `summary.json` is written when the job is accepted, naming its devices
with no outcome and none of the result fields, and written whole again at its
end; a job is finished when its summary names a final status.
`InspectJobDirectory` and `job follow`'s path through the folder read the
status, not the file's presence; the pruner takes a summary that is not final
as it takes a folder without one, under the age rule alone; FILES section 4.3's
"written last" becomes written at the job's acceptance and again at its end. An
unfinished job is then matched by `--target` from its summary like any other.
*Why:* a job cut short at any point names its devices in the one file every
site keeps. *Not taken:* the manifest's `plan.targets` first where it is kept,
proposed first (a site that turns it off loses the job); the records alone,
issue 2's first rule (a job killed before its first record matches nothing); a
file of the devices beside the summary (a switch a site turns off too).

**Issue 3, the columns and the rows' order, agreed with the operator's two
additions.** On the lab above. `watch --format table`, under a pseudo-terminal
of 80 columns, printed its header in 89 cells and its rows in 93 to 104, 83 of
them before TARGET: a table it never narrows. Its TIME is a finished job's end,
`HH:MM:SS`, without the date; its MODE says `run` or `cmd`; it orders the
finished jobs newest first by their end, the Kiritimati run among them in its
place by time. The site's `display.timestamp` (`hh:mm:ss yyyy-mm-dd`) takes 19
cells. A sketch, laid out by a script from the lab's summaries and not printed
by karvi, with OPERATOR shown, left TARGET 7 cells at 80 columns, `+12` for a
job of twelve devices (`wide-001` to `wide-012`); at 120, five names and `+7`;
at 160, nine and `+3`; to a pipe, all twelve in a line of 180. The rule. The
text is `watch`'s table, its headings, cells, and status colours from the code
`watch` uses (`Duration`, `DoneCell`, the heading line), but: no ACTV, a folder
holding no live count; TIME the job's duration, its start being its ID; MODE the
kind of job, `cmd`, `run`, or `crun` (an exercise is `run`, its STATUS
`exercised`), four cells; and OPERATOR always, on the operator's word. The line
fits the terminal's width, read at each run as `watch` reads it, with no limit
at 80: TARGET takes what the fixed columns leave, each name whole while it fits
and the rest counted, `+N`; to a pipe or a file nothing is cut. The rows stand
in job-ID order, newest first, an unfinished job in its place with STATUS
`unfinished` and TIME blank. Under `--target`, on the operator's word, a row is
one matching device: JOB-ID, TIME, OPERATOR, MODE, OUTCOME (the device's own),
and DEVICE, 59 cells before DEVICE, and `--last` counts rows. `--format json`
prints one array of the rows, each the job's summary fields and its folder's
path, under `--target` also the device and its outcome. *Why:* `watch`'s words
and code, a line that fits its terminal, and no read beyond issues 1 and 2's.
*Not taken:* `watch`'s table as it is (it wraps at 80); the end with its date
(19 cells); the order of the start instants (every summary read for an order
the ID gives but across a changed timezone, where the Kiritimati run stands
first by its ID and no cell contradicts it, its TIME a duration); `watch`'s
running rows above a rule (a folder's unfinished job may be days dead); a name
cut (`fake-iosxe de` in the first sketch); a limit at 80 columns; under
`--target`, the device's outcome in TARGET (`dead-iosxe=failed`, 17 cells, `+1`
at 80). Found: `watch --all-retained` is registered as not built, from before
the public tree, with no specification; `job list --last 0` is that view, and
the placeholder goes when `job list` is built.

**Issue 4, another operator's jobs in shared mode, agreed.** A lab of two
operators, `netops` and `netops.test`, both of the group `netops`, each with
its own configuration, base directory, and trust store and one shared root in
`/dev/shm` (group `netops`, its `jobs` tree 2770), each running one job:

```console
$ ls -ld shared/jobs/*/*
drwxr-s--- 2 netops      netops 200 Oct 15 17:01 261015/261015-170121-00
drwxr-s--- 2 netops.test netops 200 Oct 15 17:01 261015/261015-170122-00
```

Both jobs stand in the one tree, every file 0640 in the operators' group;
`netops` read `netops.test`'s summary, whose manifest names `operator:
netops.test`. The daemon refuses a client whose UID is not its own, so a job's
files are its operator's, a service account's job the service account's. `job
follow` by `netops` of `netops.test`'s finished job exited 111,
`run_output_records_unreadable: …/commands.jsonl is owned by uid 1001, not
1000`: the folder's path opens `commands.jsonl` only when it is the caller's
own, while FILES section 4.3 says any member reads another's job with `karvi
job follow ID`. The rule. `job list` reads the output root issue 1 names: in
shared mode every job of the shared tree, every operator's and a service
account's; in individual mode the operator's own. OPERATOR is the owner of the
job's summary, named by the system's user database, the UID where it names
none. `--operator NAME`, repeatable, keeps that operator's jobs, applied before
the count as the other filters are. A folder the operator cannot read is listed
with `?` in the flag column, as `watch` marks an unreadable file. `job follow`,
in the shared tree, takes a file another member owns when its group is the
tree's and its mode 0640 or stricter, its other checks (a regular file, no link
followed) as they are, so FILES holds. *Why:* the question that brought
`--target`, whether any operator, agent, or application ran a job at a device,
is answered by the shared tree, and the owner is the file system's word, not a
file's. *Not taken:* the operator's own jobs by default, another's on an option
(the question is everyone's); OPERATOR from a field of the summary (the same
value, which a crafted file could name otherwise); FILES changed to the folder's
path (a listed job that cannot be followed); an unreadable folder left out (a
list that hides what is there).

**Issue 4, continued: another member's live job followed from its folder,
agreed.** On the lab of two operators, with both configurations' `scoreboards`
in one shared directory (3770, group `netops`) as a site's scratch root has
them, `netops` started a run of `show slow` at 25 seconds through its daemon
(`--detach`, `261015-170932-00`). While it ran, `netops.test`'s `watch --format
table` showed it, `running`, `netops`, `0/1`, one device in flight; its `job
follow` exited 112, `job_orphaned: job 261015-170932-00: … holds no summary and
no running daemon holds the job … the daemon that ran it is gone`, though the
job was live; `netops`'s own follow rendered it to its end, exit 0,
`elapsed=25.62s`. A follow asks the caller's own daemon, which holds its own
jobs alone and refuses another UID, and then the folder, which it reads for a
finished job only. The rule. `job follow` of a job no daemon of the caller's
holds, whose summary is not final, follows its folder: it renders each record
of `commands.jsonl` as it is written and ends when the summary names a final
status, the follow's display ending as it does for a job that has ended. It
answers `job_orphaned` only when the job's scoreboard is stale by `watch`'s
rule (`watch.stale-after`) or is gone. A site that turns `commands.jsonl` off
sees such a job at its end alone. *Why:* `job list` shows another member's
running jobs, and following one is the next thing an operator does; issue 2's
summary at acceptance says the job is running, and issue 4's rule lets a member
read its files. *Not taken:* a daemon serving followers of another UID (the
daemon's one boundary crossed); the false `job_orphaned` recorded as a defect
and the follow across members left for later.

**Issue 5, a job without a folder and the summary's switch, agreed.** On the
lab: a run under `--nof` left no folder (seven before and after) while its
`command_completed` audit event named `fake-iosxe` and the job, and
`output.persist-command = false` does the same for every job on every path. A
run with `output.files.summary-json=false` completed, exit 0, and left a folder
without a summary; `job follow 261015-171544-00` answered `job_orphaned`, exit
112. The operator's rule. Every job that makes a folder writes its summary:
`output.files.summary-json` is removed, and the summary is the folder's index,
which the list, the follow, the live follow, and the pruner read. An operator
or a site may choose no output, `--nof` or `output.persist-command = false`,
and the job then makes no folder, no summary, and no other file, and `job list`
does not list it, with no warning. A folder without a summary is then a job cut
short before its summary's first write: unfinished, and orphaned by the stale
scoreboard's rule alone. The configuration registry loses the key and moves;
the generated reference, schema, and ERROR-CODES follow it; `job_orphaned`
loses its clause on the switch; FILES section 4.3 names the summary as always
written. *Why:* the list's one source is wherever a folder is, and no output
stays the operator's choice. *Not taken:* the switch kept and the functions it
costs documented (a row that cannot say what the job did, a follow without its
end, no follow across members), proposed and set aside on the operator's word;
`--nof` writing the summary alone (the choice of nothing on disk overridden).
Beyond the list, on the operator's word: what karvi writes to journald, and so
to the syslog a host forwards it to, does not suffice as the audit trail, a
later improvement (ROADMAP Later); after it, an audit review tool, perhaps the
administrators', can answer for every job, while `job list` answers an operator
for the jobs they made and, on a shared host, the team's.

**Issue 4, continued while building: a job without a scoreboard, agreed.** On a
lab of the two operators, one shared tree and one scoreboard folder, with the
follow from the folder built: `netops` ran `show slow` under `--set
watch.enabled=false` (`--detach`, `261015-215025-00`), no scoreboard was
written for it, and `netops.test`'s `job follow` answered at once, exit 112,
`job_orphaned: job 261015-215025-00 has no final summary and no scoreboard`. A
run killed with SIGKILL 2 seconds in (`261015-215338-01`) was followed by
`netops.test` until its scoreboard went stale, 8 seconds later, exit 112, the
refusal stacking the scoreboard's last update over `watch.stale-after`. The
rule, as issue 4's continuation had it. With no scoreboard nothing shows the
job running, and the follow from its folder answers `job_orphaned` at once, its
words naming the fact; a site that turns `watch.enabled` off cannot follow
another member's live job, while each operator follows their own through their
daemon. *Why:* the scoreboard is the one sign of a live job that a member can
read. *Not taken:* following on without a scoreboard (a dead job's follow never
ends, and every long-dead job has none, scoreboards being pruned); the summary
naming whether the job keeps a scoreboard (a field, and a dead job's follow on
such a site still never ends).

**Issue 4, continued while building: a job without `commands.jsonl`, agreed.**
On the same lab, a run of `show slow` under `--set
output.files.commands-jsonl=false` (`261015-222039-00`) left a folder without
`commands.jsonl`, its summary's `paths` naming none, as the summary is built "so
no reader is sent to a file that will not exist". `netops`'s follow through its
daemon rendered the job live, exit 0, and after its end showed the footer and
`warning: records 1 to 1 were before this follow and are not kept
(output.files.commands-jsonl is false)`; `netops.test`'s follow from the
folder, and `netops`'s once its daemon was stopped, exited 111,
`run_output_records_unreadable: open …/commands.jsonl: no such file or
directory`, as a finished job's follow from its folder did before. The rule.
When the job's summary names no `commands_jsonl` in its `paths`, the follow
from its folder opens no file and renders no record: it writes one warning,
`the job's records are not kept (output.files.commands-jsonl is false)`, waits
until the summary is final under the rule above, and ends with the display's
end from `summary.json` (the footer, the summary line under `--format jsonl`,
`[]` under `json`) and the job's exit, at once for a finished job. Whether the
summary names the file counts, never the path it names; a summary naming
`commands_jsonl` whose file is missing stays `run_output_records_unreadable`. A
job that keeps `commands.jsonl` is rendered record by record as it is written.
Built, `netops.test`'s follow of such a job (`261015-225241-00`) printed the
warning and the footer, exit 0, as `netops`'s from the folder did after its
end. *Why:* the follow from the folder ends as the daemon's follow of the same
job ends. *Not taken:* no warning, the setting being deliberate (the follower
may not be the one who chose it, and the daemon's follow warns); the file's
absence alone (a lost file and one never written alike).

**Issue 4, continued while building: a job ended without its final summary,
agreed.** On the same lab, a run of `show slow` (`--detach`,
`261015-225412-00`) whose folder the lab's script made unwritable 2 seconds in
ended as a full output disk would end it: `netops`'s follow through its daemon
showed `! exit=111`, the scoreboard and `watch` said `errored`, and the summary
was still the one written at acceptance. A job writes its final scoreboard
before its final summary, and a scoreboard naming a final status is never stale
by `watch`'s rule, so `netops.test`'s follow from the folder rendered the record
and waited until the script stopped it after 60 seconds, saying the job
continued. The rule. While the summary is not final, a scoreboard that names
the job's end is stale once its last update is older than `watch.stale-after`,
as any other is; the follow then answers `job_orphaned`, its words saying the
scoreboard ended and stacking its last update over `watch.stale-after`.
`watch` keeps its own rule. Built, the same run (`261015-230251-00`) was
followed by `netops.test` to `job_orphaned: job 261015-230251-00 has no final
summary and its scoreboard ended errored`, exit 112, 29 seconds after the job's
start. *Why:* the follow ends with a true answer where the job's own end left no
summary. *Not taken:* ending as soon as the scoreboard names an end (the
summary's last write follows the scoreboard's, and one read could fall between
them); ending with the scoreboard's status as the result (it holds no exit); a
new code (`job_orphaned` already names a job without a final summary).

**Issue 3, continued while building: the kind of job in the summary,
agreed.** On a lab of the S2 tree (`47105b9`), one operator: a `command`, a
`run`, a `crun`, a `run --exercise`, and a `crun --exercise`, each finished,
and a detached `run` and `crun` of `show slow` read 2 seconds after their
acceptance. Every summary's `mode` was `live`, or `exercise` for the two
exercises, the plan's mode; nothing in it told a `command` from a `run`, and
`collection` was present for the finished `crun` alone, absent from both
exercises and from the live `crun`'s summary, written at acceptance. Their
scoreboards' `mode` said `cmd`, `run`, `crun`, `exercise`, and `exercise`. A
job of `stream`, with or without `--cd=PATH`, and a `run --cd=PATH` were `run`
by their scoreboards, the last two with `collection` present: a collection is
not a `crun`. The rule. The summary names the job's kind, `kind`, at its
acceptance and at its end: `cmd` for a `command`, `crun` for a `crun`, and
`run` for a `run` and a job of `stream`; `job list`'s MODE shows it. An
exercise keeps its kind, its STATUS `exercised`, so an exercised `crun` is
`crun`. `mode` stays `live` or `exercise`. Job summary schema 4, not yet
released, takes the field. *Why:* MODE from the one file the list reads, for
every job, an unfinished one among them. *Not taken:* `activity_type`
(`command` or `run`, as the records name it; a `crun` is not told at its
acceptance); the scoreboard's words in the summary's `mode` (an existing
field's meaning changed, an exercise's kind lost); the scoreboard or the
manifest (pruned sooner, or a switch a site turns off); `collection` (absent
at acceptance, and present for a `run --cd`).

**Issue 2, continued while building: a `--target` beginning with `!`,
agreed.** On the same lab: `run --dry-run --target '*-iosxe' --target
'!dead*'` planned one target, and `run --dry-run --target '!dead*'` exited 5,
`inventory_positive_selector_missing: … a value beginning with "!" only removes
devices`. A run of `fake-iosxe` and `dead-iosxe` (`261016-002853-00`, exit 101)
left a summary naming `fake-iosxe` succeeded and `dead-iosxe` failed. The rule.
`job list`'s `--target` values are applied to each job's devices, its summary's
`devices`, as `run` applies them to the inventory: a value that selects keeps
the devices it matches, and one beginning with `!` removes the devices it
matches, wherever it stands. A job is listed when one of its devices remains,
and under `--target` each remaining device is a row. A line whose every
`--target` value begins with `!` is refused before any folder is read, as `run`
refuses it, `inventory_positive_selector_missing`, exit 5, its words naming
`job list`. On that job, `--target '*-iosxe' --target '!dead*'` gives one row,
`fake-iosxe` succeeded; `--target 'dead*'` one row, `dead-iosxe` failed;
`--target '!dead*'` alone the refusal. *Why:* `--target` means in `job list`
what it means in `run`, the removal among it, and no line lists nothing
without saying why. *Not taken:* `!` refused in `job list` (the option no
longer `run`'s); `!` alone meaning every device but those (`run`'s rule broken,
one option with two meanings); `!` alone listing nothing (an empty list without
its reason).

**Issue 4, continued while building: an unreadable folder's row, agreed.** On
the same lab, three finished jobs made unreadable by the lab's script:
`261016-003305-00`'s summary given mode 000, `261016-003307-00`'s cut to 100
bytes, and `261016-003309-00`'s folder given mode 000. Each one's `job follow`
exited 111, the first and the third `run_output_records_unreadable: … permission
denied`, the second `run_output_record_decode_failed: … unexpected end of JSON
input`. The summary's owner was found for the first two, `netops`, and for the
third only the folder's; `watch --format table`, with a scoreboard file of
mode 000, showed it `? 261016-003305-00  -  invalid  -  -  -  -  -` and the
file's path in TARGET. The rule. A job folder whose summary cannot be read or
decoded is a `?` row; a folder without one is unfinished. Its cells are
`watch`'s invalid row's: `?` in the flag column, JOB-ID the folder's name,
STATUS `invalid`, `-` in TIME, MODE, DONE, and FAIL, TARGET the summary's path;
OPERATOR is the summary's owner, or the folder's where the summary cannot be
reached, which the file system names when the file cannot be read.
`--operator` judges the row by that owner; `--failed` and `--target` cannot
judge it and keep it, and `--last` counts it. Under `--target` the row's
OUTCOME is `invalid` and its DEVICE the path. `--format json` gives it as
`{"path", "operator", "error"}`, as `watch`'s JSON gives `{"path", "error"}`.
The exit stays 0, with no warning, as `watch`'s. *Why:* the list shows every
folder under every filter, and `--operator` still judges each. *Not taken:*
the row left out under `--failed` or `--target` (a job that may match hidden);
OPERATOR `-` (the owner is known, and `--operator` could not judge the row); a
warning or another exit (the list answered).

**Issue 3, continued while building: an unfinished job's counts, agreed with
the operator's refinement.** On the same lab, a detached run of `fake-iosxe`
and `dead-iosxe` (`261016-003707-00`) while it ran, and a run under
`--no-daemon` killed with SIGKILL 2 seconds in (`261016-003708-00`): each
summary, the one written at acceptance, named its devices without an outcome
and held no `final_status` and no `device_counts`. `watch --format table
--stale-after 4s` showed the first `running`, DONE `0/2`, FAIL `0`, ACTV `1`,
and the second the same with `!`, the killed job's last counts. The rule. An
unfinished job's DONE shows `u`, unknown, over the number of its summary's
devices, the slash under DONE's O as in every row (`u/2`), and its FAIL shows
`u`; the two `u` and STATUS `unfinished` take the warning colour, never written
into a file. TIME stays blank, and TARGET names the devices as for any job.
Under `--target` the row's OUTCOME is `unfinished`, in the warning colour, and
its TIME blank. `--format json` gives the summary's fields as written at
acceptance, with `path` and `operator`, and under `--target` `device` without
`outcome`, the summary's device having none. A sketch, laid out by a script and
not printed by karvi:

```text
  JOB-ID            TIME      STATUS      OPERATOR  MODE    DONE   FAIL  TARGET
  261016-003708-00            unfinished  netops    run     u/1       u  fake-iosxe
  261016-003707-00            unfinished  netops    run     u/2       u  fake-iosxe dead-iosxe
  261016-002853-00  0m04s     errored     netops    run     2/2       1  fake-iosxe dead-iosxe
```

*Why:* every cell from the summary alone, and none naming a count not known;
`u`, not `?`, which reads as a digit's place and is the flag column's mark of
an unreadable folder; the warning colour, since the job may run or be dead,
and the error colour is FAIL's for failed devices. *Not taken:* the
scoreboard's live counts (a second read for some rows, gone under
`watch.enabled = false` or once pruned, and a dead job's last counts not its
end); `0/2` and `0` (counts not known shown as none done and none failed); a
blank FAIL, proposed first; `-` (`watch`'s mark of a file not read); the error
colour.

**Issue 3, continued while building: OPERATOR in the JSON, agreed.** On the
same lab, the finished job `261016-003707-00`: its scoreboard and its manifest
named `operator` as `{"username":"netops","uid":1000,"primary_gid":1000,
"groups":[…]}`, its summary named none, and `stat` named the summary's owner
`netops`, UID 1000. The summary names no operator by issue 4's rule, so the
rows issue 3 gave as the summary's fields and the folder's path held no
OPERATOR. The rule. Each row of `job list --format json` is one object: the
summary's fields as the file holds them, then `path`, the job's folder, and
`operator`, `{"username", "uid"}`, the shape the scoreboard and the manifest
use, from the summary's owner as the list finds it, the folder's for a `?`
row; `username` is `""` where the user database names none, and the table then
shows the UID. Under `--target` the row adds `device` and `outcome`, `outcome`
left out for an unfinished job; a `?` row is `{"path", "operator", "error"}`.
`summary.json` is unchanged. *Why:* a script reads what the table shows, and
`--operator`'s judgement can be checked on every row. *Not taken:* `operator`
as the cell's text (a name not told from a UID); the whole operator with its
groups (a second lookup for values nothing reads); no `operator` (the one
column the summary cannot give missing). Found: `watch` shows the
scoreboard's `operator.username`, which the job's process writes, and never
reads the file's owner, so a scoreboard in the shared folder (3770) naming
another operator is shown under that name, where `job list` names the owner;
`watch`'s OPERATOR from the owner is ROADMAP Later, on the operator's word.

**Issue 1, continued while building: an empty list, agreed.** On a lab of the
working tree, `job list --operator nobody` exited 0 and printed `(no jobs)`.
The rule. A list with no rows prints the one line `(no jobs)` on stdout, exit
0, as `watch --format table` prints `(no retained activities)`: for an empty
output root, one not yet made, and filters that leave nothing alike. `job list`
makes no folder, taking the base folder's path as `watch` takes it.
`--format json` prints `[]`. *Why:* a list without rows says so. *Not taken:*
the heading alone (a list that reads as cut short); nothing (an empty answer
not told from a failure); a warning on stderr (an empty list is no fault).

**Issue 4, continued while building: an unreadable folder's row at a
terminal, agreed.** On the same lab, under `script(1)` at 80 columns, `job
list --last 4` printed its heading in 79 cells and its rows in 75, and each `?`
row in 144, its TARGET the summary's path, 72 cells where 7 were left; a site's
path, `/opt/karvi/shared/jobs/261016/261016-010107-00/summary.json`, is 59 cells
and fits whole from 132 columns. The rule. At a terminal a `?` row's TARGET, or
its DEVICE under `--target`, is the summary's path when it fits whole and `…`
when it does not, the mark of text left out as `watch`'s cut uses it; to a pipe
or a file the path is whole. The row still names the job, its owner, and
`invalid`, and `--format json` (`path`, `error`) or `job follow ID`, whose
refusal names both, gives the path and the reason. *Why:* every row fits the
terminal, as the table's rule has it. *Not taken:* the path whole, as built
first (the one row that wraps); the path cut at its start or its end (7 cells
at 80 say nothing, and a name cut is issue 3's not taken); `-` (`watch`'s mark
of no value, where one was left out); the error's words (as wide at 80, and new
words in a cell).

**Issue 4, continued while building: a day folder that cannot be read,
agreed.** On a lab of the working tree, two runs on the 16th and one under
`--timezone Pacific/Honolulu`, whose day folder was the 15th's, and then
`261016` given mode 000 by the lab's script: `job list` exited 0 and listed
`? 261016  -  invalid  netops`, the folder's path in TARGET, and then the
Honolulu run, `261015-193306-00`, `completed`; `--format json` gave the
folder's row as its path, its owner, and `run_output_records_unreadable: read
…/jobs/261016: open …: permission denied`. The rule. A day folder the operator
cannot read is one `?` row in its day's place: JOB-ID the folder's name, STATUS
`invalid`, `-` in the other cells, OPERATOR the folder's owner, TARGET (DEVICE
under `--target`) the folder's path or `…` at a terminal where it does not fit.
The filters take it as a `?` job folder: `--operator` judges it, `--failed` and
`--target` keep it, and `--last` counts it as one row. `--format json` gives
`{"path", "operator", "error"}`, and the exit is 0. *Why:* the list goes on
past the folder and shows it is there. *Not taken:* the list refused, exit 111
(every other day hidden by one folder); a warning and the day passed over (the
table silent where it is, the JSON without it); a row per job (their IDs
cannot be read).

**Issue 4, continued while building: a job whose day folder cannot be read,
followed, agreed.** On a lab of `47105b9`, `job follow` of a job whose folder
the lab's script gave mode 000 exited 111, `run_output_records_unreadable: read
…/summary.json: … permission denied`, and of a job whose day folder it gave
mode 000 exited 112, `job_unknown: no job 261016-015352-00: … does not exist`:
`LocateJobDirectory` took every `lstat` failure for an absent folder. The rule.
`job follow` takes a job folder that `lstat` cannot reach, for any reason but
its absence, as found, and its check names why, `run_output_records_unreadable`,
exit 111, as for a job folder it cannot read; the daemon is asked first, as
before. Built, the same follow exited 111, `run_output_records_unreadable:
…/261016/261016-015356-00: lstat …: permission denied`. *Why:* the follow's
answer is true, and the operator looks at the folder's mode or group. *Not
taken:* the answer left (a false one); a new code (the one that names an
unreadable folder, at the same exit as a job folder's); the other day folders
searched first (the derived folder is where the job was written, and a glob
sees no more through an unreadable folder).

**Issue 5, continued while building: a folder without a summary, agreed.** On
a lab of the working tree, a run through the daemon without `NETPASS` exited 6,
`credential_prompt_unavailable: client planning: …`, and left
`261016-020953-00` empty, the folder the daemon had made for it (ROADMAP Later);
`job list` showed it `unfinished`, MODE blank, DONE `u/0`, FAIL `u`, TARGET
blank. A job writes its summary at its acceptance before any device is
contacted, so a folder without one reached no device. The rule. A job folder
without a summary is unfinished, STATUS `unfinished` and TIME blank; MODE `u`,
DONE `u/u`, and FAIL `u`, every `u` in the warning colour, its kind and its
count of devices not known; TARGET blank, no device reached. `--target` leaves
it out, as a job that reached no device, `--failed` as an unfinished job, and
`--operator` judges it by the folder's owner. `--format json` gives `{"path",
"operator"}`, there being no summary's fields. *Why:* the row claims nothing
not known, and `--target` answers truly for it. *Not taken:* `u/0` and a blank
MODE, as built first (a count of none claimed, a blank read as a missing
column); a `?` row (nothing failed to be read: the folder holds no summary);
the row kept under `--target`, as a `?` row is (a `?` row may hide a match,
and this folder cannot).

**Built.** In four sections, each committed on the operator's word. S1 `d2e5b56`
(issue 2's summary at acceptance and issue 5): `records.AcceptedSummary` at the
head of `records.Summary`, written by `jobexec.Run` after the manifest and whole
at the end; `devices` and job manifest and summary schema 4, the summary schema
requiring the result fields once `final_status` is present;
`app.InspectJobDirectory` and the pruner reading the status;
`output.files.summary-json` removed, registry 30; the native suite's S29 and the
v0100 suite's wait through `json_wait` in `scripts/lib/json.sh`. S2 `47105b9`
(issue 4's follow across members and its three continuations): `openChecked`
taking a member's file in the tree's group; `app.FollowJobDirectory` following
any job no own daemon holds through the daemon follow's renderer,
`jobexec.RunRenderer`, the scoreboard deciding while the summary is not final
(`scoreboard.Find`, `scoreboard.Stale`); the container test's step 8, the
service account's live job followed by one member and a member's by another. S3
`0d701e1` (the list of issues 1 to 4, and the ten rules agreed while building
it): `app.ListJobs`; `watchui.ListTable`; the summary's `kind` from
`jobexec.jobKind`, which the scoreboard's mode takes too; `LocateJobDirectory`'s
`lstat` rule; `watch`'s `--all-retained` removed; the help, `karvi-job(1)`, and
the completion tests; `scripts/job-list-smoke-test.sh` in the suites' third
lane. S4, the documents: the CHANGELOG; OPERATIONS' new section "The list of
jobs", its example from a lab build of `0d701e1`; DESIGN sections 2, 8, 10, 13,
and 14; README; and the ROADMAP, whose Next item 2 is removed. The tests:
`TestDeviceOutcomesAgreeWithTheCounts`, the acceptance summary on a held daemon
job (`assertAcceptedSummary`), the devices against `device_counts`
(`assertAccounted`), the pruner's summaries not final, and `job follow` on one
(S1); `TestJobFollowFollowsAnUnfinishedFolder`,
`TestJobFollowWithoutCommandsJSONL`, and `TestFindAndStale` (S2);
`TestListJobsOrderAndCount`, `TestListJobsFilters`, `TestListJobsUnreadable`,
`TestJobListEntryJSON`, `TestJobListParses`, `TestJobListText`,
`TestListTableLayout`, `TestListTableTargetAtWidth`, `TestListTableByDevice`,
`TestListTableColours`, and `TestLocateJobDirectoryUnreachable` (S3).

**Settled while building S1, agreed.** Four points the issues left open, on the
operator's word. `devices` is a list of `{name, outcome}` in the plan's order,
as the scoreboard's `targets`: the canonical name, and the outcome left out at
acceptance and at the end the `device_counts` category the device is counted in,
an exercise's `ready` or `not_ready`, from the rule that counts it
(`deviceOutcomes` beside `terminalCounts`). The seven other switches false leave
a folder holding the summary alone; no folder is `--nof` or
`output.persist-command = false` alone. The manifest moves to 4 with the
summary, one counter (`records.JobSchemaVersion`, `buildinfo.JobSchema`), its
content unchanged. The daemon IPC schema stays 12, though the follow's terminal
frame carries the summary and so its new fields: a daemon serves a client of its
own build alone, so client and daemon are one build.

**Found while building S2.** A finished job followed from its folder now prints
the `! ssh accepted new host-key …` line, as the daemon's follow did, the two
going through one renderer; the after-the-fact renderer (`RenderJobDirectory`,
`app.RenderRunOutput`, `jobexec.RenderRunOutput`) was removed, nothing calling
it.

**Executed.** S1 to S3 each passed gofmt, vet, `make generated-clean`, and `go
test ./...`. S1 passed all 17 suites (run_suites, `KARVI` the lab build) and
`verify-shipped.sh` in a throwaway copy holding the lab build; S2 the 17 suites
and the container test twice, on a deb of its final tree built in a copy; S3 all
18 suites, the job list suite among them, and the container test on a deb of its
final tree, its step 8 following the members' jobs; and each section's lab
scripts ran on its final build, leaving no `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, or `/dev/shm/karvi`. On a lab build of `0d701e1`, for
the documents, a command, a run of `fake-iosxe` and `dead-iosxe`, a `crun`, an
exercise, and a detached run of `show slow` gave OPERATIONS' example; the
removed switch was refused, exit 2, and under `script(1)` at 80 columns every
TARGET was counted, the fixed columns leaving 7 cells:

```text
$ karvi --set output.files.summary-json=false job list
config_unknown_key: unknown configuration key for output.files.summary-json at --set[1]
$ karvi job list
  JOB-ID            TIME      STATUS      OPERATOR  MODE    DONE   FAIL  TARGET
  261016-023522-00            unfinished  netops    run     u/1       u  +1
  261016-023521-00  0m00s     exercised   netops    run     1/1       0  +1
  261016-023519-00  0m01s     completed   netops    crun    1/1       0  +1
  261016-023518-00  0m01s     errored     netops    run     2/2       1  +2
  261016-023516-00  0m01s     completed   netops    cmd     1/1       0  +1
```

**Found while writing the documents.** OPERATIONS' section on the output files
still said a folder without `summary.json` is an orphan to `job follow`, true
before S2; it now says such a folder, a job cut short before its summary's first
write, is unfinished to `job list`, an orphan to `job follow` once its
scoreboard is stale or gone, and an orphan to the pruner. `watch
--all-retained`, refused `cli_option_unavailable` before S3, is now
`cli_option_unknown`, exit 4 both, which the CHANGELOG names.

**Closed.** The ROADMAP's Next item 2 is gone; Next is item 1, shorter output
strings, which waits on the operator's review of every message. Job manifest and
summary schema 4 and registry 30 are the next release's, the verifiers pinning
both since S1. S4 changes the documents alone: `make generated-clean` passed,
and the HTML built with every link resolved. The evidence is kept beside the
tree (`release-design-evidence/job-list-2026-10-15`, the design's labs and
sketches; `job-list-s1-2026-10-15`, `job-follow-s2-2026-10-15`,
`job-list-s3-2026-10-15`, and `job-list-s4-2026-10-16`).

## 62. The releases 0.31.0 and 0.31.1 (2026-10-16)

The ninth public release, 0.31.0, on the operator's word and number, carrying
[chapter 61](#61-a-list-of-jobs-karvi-job-list-2026-10-15) (`karvi job list`,
the summary at acceptance, `job follow` across the shared tree's members),
`--pl` and `--ps`, the HTML's repository link, and OPERATIONS' tab completion
for a shorter name. The configuration registry moves from 29 to 30 and the job
manifest and summary from 3 to 4; the daemon IPC schema stays 12, so there is no
lifecycle replay and the compatibility example is the drain. The sequence is
[chapter 60](#60-the-release-0301-2026-10-13)'s, the baseline's rule already
met: `dev` held its `## Unreleased` block since S4.

**What it gains.** A site has `karvi job list` and the rest of chapter 61, from
a published, checksummed bundle and package, with the documents on GitHub Pages
at the release: an operator's 0.30.1 daemon is drained by the first submission
after the upgrade, and OPERATIONS' upgrade examples are this release's own
output.

**Before the number.** The release tools were archived first
(`~/karvi/backup/archive-2026-10-16-2`: a mirror of the tree at `52093ce` and
the six tools as they were). Nothing in them changed: `common.sh`'s prior was
empty, its comment already naming the release that next moves the schema. The
verifiers already pinned job 4 and registry 30, since S1. No registry key has a
new `Since`, no error code is new or retired, and `internal/configload` holds no
placeholder for a next release: `output.files.summary-json` is refused as an
unknown key, not by `removed.go`.

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.31.0 - 2026-10-16` under a
lead paragraph: the two counters that moved, the rest 0.30.1's, the module
graph 0.30.1's, and what a site changes (a configuration naming
`output.files.summary-json`, a script that took `summary.json` for a job's end,
a script that typed `--pl NAME` for `--platform NAME`).

**The compatibility example.** The released v0.30.1 executables, copied out of
`bin/` and checked against `CHECKSUMS.sha256` before the release-identity build
replaced them, ran the older daemon beside this client, at its IPC schema and of
another build (`v0310-ipc-schema-compat.sh`, 0.30.1's script with its header
changed). Idle, the client's exercise to 192.0.2.1 drained it and started its
own in the same invocation; holding a ten-second job on the fake device built
from the tree, the client's run was refused, the builds stacked, and the daemon
exited after the job. 2/3 set OPERATIONS' upgrade examples to those two outputs.

**The sequence, as run**, from the archive at 07:23 to the published check at
08:13 (UTC; 03:23 to 04:13, EDT), the artifacts' first run and the stop for the
operator's word before the push included:

- 07:23:35, the tools archived: a mirror at `52093ce` and the six tools; no
  tool changed.
- 07:23:51 to 07:31:50, the baseline on a clean clone of `dev` at `52093ce`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 07:32:50 and 07:33:20, the compatibility example and 1/3: `4ba9085`; the
  build `89IPVx9eRsYXSHKjpog8`; the v0.30.1 daemon drained idle, refusing busy.
- 07:33:24 to 07:35:18, the core evidence: 1,035 named tests across 89
  packages, vet 0, both socket lengths exit 0.
- 07:37:12, the documents: `65b0871` (2/3), `release/` from the v0.30.1
  pattern, the suites now eighteen, OPERATIONS' examples the release's own.
- 07:37:24 to 07:45:20, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the package and its container test, the
  checksums unchanged by its rebuild; the replay skipped.
- 07:45:42, 3/3, the tag, `main`: `a59ac0a`, `karvi-v0.31.0`, `main`
  fast-forwarded from `7be89d0`.
- 07:45:54, the artifacts' first run: the bundle reproducible byte for byte;
  its verifier, in the bundle's extraction, exit 1 at the native suite's S33
  (issue 1).
- 08:00:29 to 08:05:28, the artifacts' second run: the same bundle bytes,
  verified from its own archive; the package reproducible and checked against
  the extraction; 37,870,857 and 5,987,200 bytes.
- 08:05:40 to 08:05:51, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the installed executables `CHECKSUMS.sha256`'s;
  `karvi-sysutil` and the template unit in place; 22 files under
  `/usr/share/karvi`, as 0.30.1.
- 08:12:02 to 08:12:42, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`e965f4b`), built,
  its 51 files 200 and its footer `karvi-v0.31.0`; release `karvi-v0.31.0` with
  the five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.30.1 build=N5PmKyJFWom88FQHvi1o
daemon started socket=/dev/shm/r310/compat/base/socket/d.sock
pid 2900483 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build N5PmKyJFWom88FQHvi1o 0.30.1
  client build 89IPVx9eRsYXSHKjpog8 0.31.0
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 2900583 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.31.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.31.0-artifacts.sha256    # the assets downloaded back
karvi-v0.31.0-source-linux-amd64.tar.gz: OK
karvi_0.31.0_amd64.deb: OK
```

**Found on the way.** The code moved the bytes: `karvi` is 69,632 bytes larger,
`karvi-prune` 4,096, `karvi-askpass` the same size with other bytes; the bundle
is 76,779 bytes larger and the package 31,272. `go-version-m.txt` is 0.30.1's;
the default configuration has no `output.files.summary-json`. The install check
found `ubuntu:26.04` already on the host, pulled after 0.30.1's check by later
work, and left it there.

**Issue 1, the native suite's S33 check, agreed.** The artifacts' first run
stopped in the bundle's own verifier at `S33 hook timeout: the hook's child
outlived it`. The check (`scripts/native-smoke-test.sh`, line 870) runs `pgrep
-f "sleep 20"` across the whole host just after `crun` returns from a
`crun.after` hook it ended at a one-second bound, and on a match `pkill -f
'sleep 20'`. The same check had passed in both release verifier runs; alone from
the same extraction S33 passed five times in five, and the bound's signalling in
a plain shell left the hook's sleep behind in none of 300 runs on the host as it
was. Whether the hook's sleep was not yet gone under the verifier's three lanes,
or another process matched, is not settled: other work's containers were being
started and stopped on the host at the time. The second run passed whole, the
same bundle bytes. *What it gains:* S33 fails only for the suite's own
processes and ends no other: any `sleep 20…` on the host, another project's,
another operator's, or another lane's, failed it, and its `pkill` then ended
that process and every shell whose command line held the pattern. *What it
waits on:* nothing. The rule, the operator's: *a suite looks for, and ends,
only processes it started: by a PID or process group it recorded, or by a
pattern holding its own work directory; never by a pattern another process on
the host can match.* Line 870 is the only breach: line 757 names `$TMP`, and the
v0100 suite's `serving()` keeps the daemons whose command line holds its base
directory. The check: the hook writes `$$`, the process group it leads, and
after `crun` returns `pgrep -g` that group, given two seconds to empty, and on
failure `kill -KILL -PGID` that group alone (dash, which runs the suite, refuses
`kill -KILL -- -PGID`). In a copy of the bundle's extraction, beside an
unrelated `sleep 200` (the bystander), the check as released and the check
drafted (`[script]` lines are the lab script's; `[suite]` lines the suite's exit
and its last line):

```text
the check as released:
[suite] run 1 exit=1: native smoke: FAIL: S33 hook timeout: the hook's child outlived it
[script] bystander pid 3205501 gone: the suite's pkill ended it
the check drafted, four runs alike:
[suite] run 1 exit=0: native smoke: S33 the collection run: the file, the kept device, the folder, the summary,
[script] bystander pid 3217776 still running
the check drafted, the copy's hook child ignoring SIGTERM:
[suite] run 1 exit=1: native smoke: FAIL: S33 hook timeout: the hook's group 3235694 outlived it
[script] bystander pid 3234497 still running
```

*Not taken:* a narrower `pkill` pattern, which can still match another's
process; a `sleep` copied under `$TMP` so that the pattern holds the work
directory, more machinery for the same scope. The control above found karvi's
own bound short of what its documents say, issue 2; with issue 2 in, the check
has no wait, looking at the group when `crun` returns, and the suite's hook
child ignores SIGTERM, so that the suite proves the kill.

**Issue 2, the `crun.after` bound, agreed.** `collectionHook.run`
(`internal/app/crun_after.go`) sent SIGTERM to the hook's process group at the
bound, and `os/exec`'s kill five seconds on (`WaitDelay`) reached the hook's
shell alone, and only when the shell was still there: a child ignoring SIGTERM
outlived `crun`, where COLLECTION, `crun.after-timeout`'s documentation, and the
code's comment said the group was killed. *What it gains:* a hook past its
bound, or interrupted, leaves nothing running, as the documents say, and issue
1's check needs no wait. *What it waits on:* nothing. The rule, the operator's:
*when karvi signals a hook's process group, at its bound or at the invocation's
interrupt, it returns only once the group is gone: SIGTERM to the group;
SIGKILL to whatever is left of it five seconds later; then up to five seconds
more for the killed processes to go, a process that will not die even then (in
uninterruptible sleep) left. A hook that exits on its own is not followed:
whatever it leaves in its group is its own. The duration the warning and the
audit report is the hook's own, up to the end of its shell.* The change: the
`Cancel` function notes when it signalled; after `Run`, `endGroup` looks at the
group every 20 ms (`kill(-pgid, 0)` until `ESRCH`), sends SIGKILL at the signal
plus five seconds, and gives up five seconds after that. A Go test
(`TestCollectionHookEndsItsGroup`) runs a hook whose child ignores SIGTERM past
a 300 ms bound: the group is gone when `run` returns, 5.33 s on; against the
released code it fails, the group still there. Executed by
`hookbound.sh KARVI FAKE WORKDIR`, a `crun --no-daemon` against the fake device
with `crun.after-timeout` 1s (a minute for the interrupt), the hook leading its
group and waiting on a background `sleep 30`; the released build and a lab build
of the tree (`[script]` lines are the script's; the `warning:` lines karvi's):

```text
the released 0.31.0, the hook's child ignoring SIGTERM:
[2] karvi crun --no-daemon --transport native --target d1, the hook past its 1s bound
exit=0 after 1.7s
-- stderr
warning: crun_after_failed: /dev/shm/r310/hb/hook.sh ran past crun.after-timeout (1s) and was ended
[script] the hook's group 3420094, its child 3420095
[script] the group when crun returned:
3420095 3420094 S    sleep 30
[script] the group six seconds later:
3420095 3420094 S    sleep 30
the tree, the same hook:
[2] karvi crun --no-daemon --transport native --target d1, the hook past its 1s bound
exit=0 after 6.8s
-- stderr
warning: crun_after_failed: /dev/shm/r310/hb/hook.sh ran past crun.after-timeout (1s) and was ended
[script] the hook's group 3627474, its child 3627475
[script] the group when crun returned:
  (none)
the released 0.31.0, SIGINT to karvi while the hook runs:
[2] karvi crun --no-daemon --transport native --target d1, interrupted in the hook
[script] SIGINT to karvi pid 3425620
exit=0 0.0s after the SIGINT
-- stderr
warning: crun_after_failed: /dev/shm/r310/hb/hook.sh was interrupted after 254ms
[script] the hook's group 3425661, its child 3425662
[script] the group when crun returned:
3425662 3425661 S    sleep 30
[script] the group six seconds later:
3425662 3425661 S    sleep 30
the tree, the same:
[2] karvi crun --no-daemon --transport native --target d1, interrupted in the hook
[script] SIGINT to karvi pid 3628043
exit=0 5.0s after the SIGINT
-- stderr
warning: crun_after_failed: /dev/shm/r310/hb/hook.sh was interrupted after 251ms
[script] the hook's group 3628109, its child 3628110
[script] the group when crun returned:
  (none)
```

A child that does not ignore SIGTERM goes at the signal in both, the group gone
when `crun` returns: 1.7 s released, 1.8 s the tree. *Cost:* a group member
that ignores SIGTERM delays `crun`'s return by up to the five seconds the
documents name. *Not taken:* SIGKILL at once, which leaves a hook no time to
clean up (git's lock); a wait without a cap, which a process in uninterruptible
sleep would hang; ending the group when the hook exits on its own, since a hook
may start what is meant to outlive it.

**The release 0.31.1**, the tenth public release, on the operator's word and
number: issues 1 and 2 (`71a9184`), a patch release that moves no counter. The
daemon IPC schema stays 12, so there is no lifecycle replay and the
compatibility example is the drain, beside the released 0.31.0 daemon. *What it
gains:* a site has the hook's bound as its documents name it, from a published,
checksummed bundle and package, and the bundle's own verifier no longer fails
on another process matching `sleep 20`. The release tools were archived first
(`~/karvi/backup/archive-2026-10-16-5`: a mirror at `71a9184` and the six
tools) and none changed; the `## Unreleased` block came with the fix, before
the baseline, by the rule. The sequence, as run, from the archive at 12:29 to
the published check at 12:57 (UTC; 08:29 to 08:57, EDT), the artifacts passing
at their first run:

- 12:29:50 to 12:38:03, the baseline on a clean clone of `dev` at `71a9184`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 12:38:45 and 12:39:05, the compatibility example and 1/3: `3e5255b`; the
  build `1m0vuMSWJ08PWlb3CIEZ`; the v0.31.0 daemon drained idle, refusing busy.
- 12:39:25 to 12:41:18, the core evidence: 1,036 named tests across 89
  packages, vet 0, both socket lengths exit 0.
- 12:42:27, the documents: `b7aba7a` (2/3), `release/` from the v0.31.0
  pattern, OPERATIONS' examples the release's own.
- 12:42:32 to 12:50:05, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the package and its container test, the
  checksums unchanged by its rebuild; the replay skipped.
- 12:50:20, 3/3, the tag, `main`: `1d33706`, `karvi-v0.31.1`, `main`
  fast-forwarded from `a59ac0a`.
- 12:50:24 to 12:55:40, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive, S33 among its suites; the package
  reproducible and checked against the extraction; 37,877,722 and 5,990,718
  bytes.
- 12:55:57 to 12:56:08, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the installed executables `CHECKSUMS.sha256`'s;
  `karvi-sysutil` and the template unit in place; 22 files under
  `/usr/share/karvi`, as 0.31.0.
- 12:56:17 to 12:57:18, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`f276cca`), built,
  its 52 files 200 (`.nojekyll` among them) and its footer `karvi-v0.31.1`;
  release `karvi-v0.31.1` with the five assets, marked latest; the assets
  downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.31.0 build=89IPVx9eRsYXSHKjpog8
daemon started socket=/dev/shm/r311/compat/base/socket/d.sock
pid 3763731 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build 89IPVx9eRsYXSHKjpog8 0.31.0
  client build 1m0vuMSWJ08PWlb3CIEZ 0.31.1
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 3763833 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.31.1 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.31.1-artifacts.sha256    # the assets downloaded back
karvi-v0.31.1-source-linux-amd64.tar.gz: OK
karvi_0.31.1_amd64.deb: OK
```

**Found on the way.** The three executables keep 0.31.0's sizes, with other
bytes; the bundle is 6,865 bytes larger and the package 3,518. The default
configuration and `go-version-m.txt` are 0.31.0's.

## 63. The audit trail's names and fields (2026-10-17)

The ROADMAP's Later item "The audit trail, and then an audit review tool", its
first part opened on the operator's word: every audit event named and linked
alike in every mode, so that journald itself answers what was run at a device,
in which job, and by whom.

**The evidence.** This host's journal, which the suites and the labs of the
last 30 days filled with audit events, and `/var/log/syslog`, which rsyslog
fills from the journal; read on 2026-10-17, the writer the released tree's
`internal/audit/audit.go`. An event is one journald entry: `MESSAGE` (`karvi
audit EVENT outcome=OUTCOME`), `PRIORITY`, `MESSAGE_ID`,
`SYSLOG_IDENTIFIER=karvi`, three fields of karvi's own (`KARVI_EVENT_NAME`,
`KARVI_ACTIVITY_ID`, and `KARVI_JOB_ID`), and the whole record as JSON in
`KARVI_AUDIT_JSON`; the same JSON line goes to `audit.file` when one is set.
The 30 days held thirteen names: `run.started` 51,411, `run.completed` 46,035,
`run.exercised` 5,340, `run.cancel_requested` 1,988, `command.started` 29,404,
`command.completed` 29,391, `command_completed` 170,844, `crun.after.succeeded`
578, `crun.after.failed` 373, `login.started` 4,505, `login.completed` 2,527,
`login.errored` 1,969, and `test` 228. A run of two devices, a `command`, and a
cancelled run, each by its ID:

```console
$ journalctl SYSLOG_IDENTIFIER=karvi KARVI_ACTIVITY_ID=261016-085318-00 -o cat
karvi audit run.started outcome=started
karvi audit command_completed outcome=succeeded
karvi audit command_completed outcome=succeeded
karvi audit run.completed outcome=completed
$ journalctl SYSLOG_IDENTIFIER=karvi KARVI_ACTIVITY_ID=261016-085457-00 -o cat
karvi audit command.started outcome=started
karvi audit command_completed outcome=succeeded
karvi audit command.completed outcome=completed
$ journalctl SYSLOG_IDENTIFIER=karvi KARVI_ACTIVITY_ID=261016-085239-00 -o cat
karvi audit run.started outcome=started
karvi audit run.cancel_requested outcome=informational
karvi audit command_completed outcome=cancelled
karvi audit command_completed outcome=cancelled
karvi audit command_completed outcome=cancelled
karvi audit command_completed outcome=cancelled
karvi audit run.completed outcome=cancelled
```

What the entries hold:

- `command_completed` is one event per command per device, in every mode, and
  not the `command`'s end; its JSON names no mode. The run's two are its two
  devices, `127.0.0.1` and `127.0.0.2`, named in the JSON alone; the cancelled
  run's four are its two devices' two commands, never sent.
- A collection's job is `run.*` (`261016-085458-00`: `run.started`,
  `command_completed`, `run.completed`, `crun.after.succeeded`), where `job
  list` calls it `crun`. An `--exercise` job ends in `run.exercised`, with no
  `run.completed`.
- A `command`'s events carry `KARVI_JOB_ID` empty, all 29,404 starts and 52,822
  of the `command_completed` events; their ID, the one `job list` shows, is in
  `KARVI_ACTIVITY_ID` alone. A `command`'s summary and records carry `job_id`
  empty too, its folder's name its only job ID. A login has no job, its ID in
  `KARVI_ACTIVITY_ID`.
- The device is in the JSON alone, as `device.canonical_name`, and a login's
  as `device.name`. No field matches it; reading every event's JSON found
  21,399 of the 95,946 events of seven days naming `fake-iosxe`, in 4.8
  seconds:

  ```console
  $ journalctl SYSLOG_IDENTIFIER=karvi KARVI_DEVICE=fake-iosxe -o cat | wc -l
  0
  ```

- A `run.started` names no device: `details.device_count` and
  `action.selector_digest`.
- A command is `action.command_sha256`, which only a guess names; a
  `command_completed` of `261016-085459-00` held `cb75924d…`:

  ```console
  $ printf 'show clock' | sha256sum
  cb75924da5e7bb871e288717e54dc1eb5065c55e8ab1a974be3319cc7f4cd590  -
  ```

- Syslog receives the message alone:

  ```console
  $ grep -c 'karvi audit' /var/log/syslog
  71566
  $ grep -m1 'karvi audit command_completed' /var/log/syslog
  2026-10-11T06:51:09.848576-04:00 nms karvi[1867301]: karvi audit command_completed outcome=authentication_error
  ```

**What it gains.** An operator on a NOC shift asks journald, or the syslog a
host forwards it to, what was run at a device in the last hours, by every
operator and service account, a run under `--nof` included, and reads the
operator, the statement, the job, and the device on each line, by name on every
host; the events of one mode compare with another's word for word.

**What it waits on.** Nothing: every event is written today. The audit schema
moves from 1 to 2; issue 7 moves the command record's, the job summary's, and
the scoreboard's.

**Its issues, one at a time:** the names; the link to the job; the device's
field; the statements in place of the digests; the operator's name; the line's
form; the outcome's words; the mask.

**Issue 1, the names, agreed.** The rule. Every audit event is named
`<kind>.<event>`. The kind is the job's kind as `job list` shows it, `cmd`,
`run`, or `crun` (the summary's `kind`), or `login`; `action.mode` holds the
same word in every event. The events: `start` and `end`, once each per job or
login; `command`, once per device per command, in place of `command_completed`;
`cancel`, when a cancel is asked; `after`, a collection's `crun.after` hook. An
`--exercise` job ends in `<kind>.end` with the outcome `exercise`; a login ends
in `login.end` with the outcome `complete` or `error`; the hook is `crun.after`
with the outcome `success` or `fail` (the words issue 7's). The outcome is in
its own field alone, never in the name. *Why:* one word per mode across the
summary, `job list`, and the audit, and the same event words in every mode, so
that `run.end` and `cmd.end` compare as `run.command` and `cmd.command` do; each
job and each login has one start and one end. *Not taken:* `cmd.completed` for
the per-command event (one name for a `cmd` job's end and for every device
command of every job, the 29,391 and the 170,844 events of the 30 days under one
match); `command.completed` for it (free once the mode is `cmd`, but a journal
kept across the change would hold both meanings); `command_completed` kept (the
one name with an underscore, and no mode); the past-tense words (`started`,
`completed`, `exercised`, `cancel_requested`); a collection's job named `run`;
the outcome in the name (`login.errored`, `crun.after.failed`).

**Issue 2, the link to the job, agreed.** The rule. Every event of a job, its
`start`, each `command`, a `cancel`, its `end`, and `crun.after`, carries
`KARVI_JOB_ID`, the ID `job list` shows, a `cmd` job's included; a login's
events carry `KARVI_LOGIN_ID`, the ID of its row in `watch`. `KARVI_ACTIVITY_ID`
leaves journald, and the JSON follows: `job_id` on a job's events, `login_id` on
a login's, no `activity_id`. The message names the job (`job=ID`) or the login
(`login=ID`), and the device where the event has one (`device=NAME`), in the
line issue 6 sets. *Why:* `journalctl SYSLOG_IDENTIFIER=karvi KARVI_JOB_ID=ID`
gives a job's whole trail in order; a login takes its ID from another sequence
(the scoreboard folder's) than a job (the output root's), so one field for both
would match a login by a job's ID; on every job event the activity ID repeated
the job ID, and nothing read it; a forwarder that sends the message alone still
links each line. *Not taken:* `KARVI_ACTIVITY_ID` kept as the one link (the ID
the operator sees is the job's); a login's ID in `KARVI_JOB_ID`.

**Issue 3, the device's field, agreed.** The rule. Every `<kind>.command` event,
and a login's `login.start` and `login.end`, carries `KARVI_DEVICE`, the
device's canonical name: its inventory name, lowercase, or a direct target as
given. The JSON names the device `device.canonical_name` in every event, a
login's `device.name` renamed. A job's `start`, `cancel`, and `end`, and
`crun.after`, carry none. *Why:* `journalctl SYSLOG_IDENTIFIER=karvi
KARVI_DEVICE=NAME` answers what was run at a device, by every operator and
service account, a run under `--nof` included; every selected device has at
least one `command` event, a cancelled or never attempted one included (the
cancelled run above), so a job's `command` events name its every device; and
journald matches a field whole, with its case, so the name is the one `job
list` shows. *Not taken:* `KARVI_DEVICE` on a job's `start`, one value per
device (2,500 values in one entry for the fleet); a `KARVI_ADDRESS` field for
the address karvi connected to (on the operator's word; the address stays in
the JSON, `device_identity.selected_address`).

**Issue 4, the statements in place of the digests, agreed.** The rule. The audit
records no digest. A `<kind>.command` event carries its statement as sent:
`action.command` in the JSON, and `command="…"` in the message. A job's `start`
carries its statements in order, `action.commands`; no other job event repeats
them. `action.command_sha256`, `action.command_sha256_array`,
`action.selector_digest`, `action.plan_digest`, `policy.config_digest`, and the
empty command lists of a login's and `crun.after`'s events are removed. Host-key
fingerprints and `plan_id` stay: they name a key and a plan, and are no digest
of karvi's output. In the audit alone, the value after a platform's secret word
is masked, by a list the platform definition holds, built in for `cisco_iosxe`;
the job's folder keeps the statements as written. *Why:* a digest answers what
was run only to someone who guesses it, and the message is what rsyslog
forwards. The audit is read more widely than a job's folder: on this host the
journal's files are `root:systemd-journal` 0640 with an access list and
`/var/log/syslog` is `syslog:adm` 0640, besides whatever the host forwards to,
where the folder is its operator's or the team's (the reason the scoreboard
names no statement, [`docs/DESIGN.md`, section
13](DESIGN.md#13-the-watch-screen)); a configuration statement can carry a
secret in clear (`snmp-server community`, a type 0 `password`, `key 0`), which
IOS XE's own configuration logger masks too (`archive log config` with
`hidekeys`). *Not taken:* the digests kept beside the statements (nothing reads
them); the statements in clear under the operator's rule alone, as `--expect`'s
responses are in the plan (the audit reaches syslog and whatever it forwards
to); the statements repeated on `end` and `cancel` (the `start` holds them). The
list's key, its built-in words, and the mask are issue 8's.

**Issue 5, the operator's name, agreed.** The JSON names the operator
(`operator.username`, beside the UID and the groups), journald's own `_UID` the
process's account by number; a UID is a host's, the same operator's differing
from host to host, so a central log searched by name finds nothing in `_UID`.
The name is the password database's for the process's UID (`user.Current()`),
a daemon's job taking the daemon's own, and the daemon refuses a client of
another UID. 344,156 events of the 30 days named `netops` beside `_UID` 1000;
the only events with no name were the tests'. Under `sudo`, 72 events ran as
`netops.test` from a `netops` login: their name was `netops.test`, and the
person who logged in was journald's `_AUDIT_LOGINUID=1000` alone, the kernel's
login UID, which `sudo` keeps. The rule. Every event names its operator:
`KARVI_OPERATOR=NAME` in journald and `operator=NAME` in the line, NAME the
account the job or the login ran as. When the kernel's login UID names another
account, `KARVI_LOGINUSER=NAME` and `loginuser=NAME` name it too; with no login
UID, as for the service account's daemon under systemd, they are absent. A job
through the daemon takes its client's login UID, which the daemon reads from the
client's process (`/proc/PID/loginuid`, the PID the socket's peer credentials
give), never its own, which is the login of whoever launched it. *Why:* a SIEM
matches an operator by name across hosts; on a jump box where operators `sudo`
to a shared or role account, the shared name alone hides the person. *Not
taken:* `_UID` alone (a host's number); the login user on every event (it
repeats the operator's); the login UID the client reports (the kernel's word
over the client's).

**Issue 6, the line's form, agreed.** The rule. The message is one line of
`key=value` pairs, in this order: `karvi.audit=<kind>.<event>`; `operator=NAME`;
`loginuser=NAME` when it differs; `outcome=WORD`, which a `start` and a
`cancel` leave out; `job=ID` or `login=ID`; `device=NAME` on `<kind>.command`,
`login.start`, and `login.end`; and `command="…"` on `<kind>.command` alone,
quoted always with `"` and `\` escaped, so that a statement holding spaces, `=`,
or quotes stays one value, and masked as issue 8 masks it. The first key keeps
its dot. The form, its values illustrative:

```text
karvi.audit=run.start operator=netops job=261016-085318-00
karvi.audit=run.command operator=netops outcome=success job=261016-085318-00 device=core-rtr-1 command="show clock"
karvi.audit=run.end operator=netops outcome=complete job=261016-085318-00
karvi.audit=login.end operator=noc loginuser=jsmith outcome=error login=261017-101500-00 device=core-rtr-1
```

*Why:* one `key=value` rule reads the whole line, and Splunk extracts the pairs
without one; the first key tells an audit line from the daemon's log, which
reaches journald under the same identifier and is `key=value` too (`time=…
level=INFO msg=request …`); and it carries karvi's name, so a line stands alone
where another source's `audit` field would meet it, or where the syslog tag is
dropped (`journalctl -o cat`). *Not taken:* `karvi audit <kind>.<event>` (bare
words, a parser rule per source); the name bare after it (`karvi audit netops
run.command …`); `audit=` (another source's field); `karvi_audit=` (some read
the dot as nesting, Elasticsearch an `audit` under `karvi`; kept on the
operator's word).

**Issue 7, the outcome's words, agreed.** An event's outcome is a word karvi's
records already hold: a `command` event's is the device record's `status`
(`commands.jsonl`, the summary's devices, `job list --target`'s OUTCOME), a
job's `end` the summary's `final_status` (`job list`'s and `watch`'s STATUS).
The 30 days held `started`, `completed`, `errored`, `cancelled`, `halted`,
`incomplete`, `exercised`, `not_ready`, `informational`, `succeeded`, `failed`,
and the device statuses from `device_error` to
`not_attempted_prior_command_failure`. The rule. An outcome or a status that is
a past tense becomes one present-tense word, alike in every record karvi
writes, the command record, the summary, the scoreboard, `job list`, `watch`,
and the audit: `succeeded` `success`, `completed` `complete`, `errored` `error`,
`failed` `fail`, `cancelled` `cancel`, `halted` `halt`, `exercised` `exercise`,
and `started` `start`; `incomplete`, `timeout`, `not_ready`, and the `*_error`
words stay. The compound causes with a past tense inside
(`not_attempted_prior_command_failure`, `not_started_halt`,
`output_limit_exceeded`, `incomplete_shutdown`, and their like) wait for item
20's review of the output strings. A `start` and a `cancel` carry no outcome.
The command record's schema moves from 3 to 4, the job summary's from 4 to 5,
and the scoreboard's from 3 to 4. The section that builds it lists every such
word first for the operator's review, the counts named after outcomes
(`device_counts`, the scoreboard's) and the collection's `replaced` and `kept`
among them. *Why:* one word for one outcome wherever an operator reads it, the
audit beside `job list`; a `start`'s outcome repeated its name, and a cancel's
said `informational`. *Not taken:* the audit translating its words alone
(`complete` in the audit and `completed` in `job list` for one job); the
compound causes shortened now (forms like `not_attempt_…`; item 20 shortens
them whole).

**Issue 7's list, agreed.** S3 listed every past-tense word karvi writes as an
outcome, a status, or a count named after one, and the operator agreed it
whole. The rule's eight words change wherever they stand: `succeeded` (the
command record's `status`, the summary's `devices[].outcome`, the scoreboard's
`targets[].state`, `job list --target`'s OUTCOME, the audit's `<kind>.command`
and `crun.after`), `completed` and `errored` (the summary's `final_status`, the
scoreboard's `status`, `job list`'s and `watch`'s STATUS, the audit's
`<kind>.end`, a login's status and `login.end`), `failed` (where `succeeded`
stands but in the command record and its event), `cancelled` (in every one of
them), `halted` (where `completed` stands but a login's), `exercised` (where
`halted` stands, and the plan report's `outcome`); `started` stood nowhere once
S1 left a start without an outcome. Beyond the eight:

- The counts named after outcomes, the summary's `device_counts` and the
  scoreboard's `counts`, take their outcomes' words: `success`, `fail`,
  `cancel`. Their `completed` counts the devices at an end, whatever the
  outcome, and is `job list`'s DONE: it becomes `done`, since `complete` would
  read as the job's success. `total`, `not_started`, `incomplete`, and
  `in_flight` stay.
- The collection's `replaced` and `kept` (the summary's `collection`, its
  counts and each device's `outcome`, the scoreboard's `collection`, the
  display's `<replaced>` and `<kept>`, `crun.after`'s details) become
  `replace` and `keep`, the counts named alike; the hook's environment, found
  while building, follows on the operator's word: `KARVI_CRUN_REPLACE` and
  `KARVI_CRUN_KEEP`.
- The ping gate's counts in the summary's `ping.devices`, `proceeded`,
  `degraded`, `skipped`, and `capability_failed`, count the record's
  `ping.decision` and take its words: `proceed`, `proceed_degraded`, `skip`,
  `capability_unavailable`; `gated`, every device the gate saw, names no
  outcome and stays. The display's ping line says `proceed` or `skip`, where it
  said `proceeding` or `skipped`.
- The plan report's `outcome` takes `plan` for `planned`, so that one field
  holds one tense (`plan`, `invalid`, `exercise`, `not_ready`); its readiness
  and binding states (`planned`, `deferred`, `bound`, `unresolved`,
  `resolution_failed`, `deferred_to_exercise_or_live_prepare`) are planning
  states, no outcome, and wait for item 20.

What stays: `unfinished`, `job list`'s word for a job not yet at its end, a
state as `incomplete` is; the scoreboard's `metrics.finished`, a count of the
devices timed; the error registry's codes and the halt reasons drawn from them
(a record's `error.code` `cancelled`, the summary's `halt.run_wide` and
`terminal_causes` `halt:cancelled`, the audit's `result.reason`), item 20's
with every `*_failed` code, so that a cancelled record reads `status: cancel`
beside `error.code: cancelled`; `job list --failed`, an option; the daemon's
log and `karvi-prune`'s report, outside the records the rule names; and the
compound causes, as the rule has them. The command record's schema moves to 4,
the job summary's to 5, the scoreboard's to 4 (its schema file, which said 2
and left out `metrics.in_flight_bytes`, corrected with it), and the plan
report's to 3. Found on the way: the display gives a `<status>` value the
success role only when it holds `success` or `completed`, so a record's
`succeeded` showed in the error role; `success` and `complete` take it now.

**Issue 8, the mask; first, its form, its stand-in, and where it applies,
agreed.** The evidence: oxidized (github.com/ytti/oxidized, `master` at
`2cac3f7`, 2026-10-09), which backs up network devices' configurations, hides
their secrets by a `cmd :secret` block per model, Ruby substitutions over a
command's whole output, each keeping the words before a secret as `\1` and
writing `<secret hidden>` after them, or `<configuration removed>` over the rest
of the line. IOS XE takes the IOS model (`IOSXE = IOS`), 25 rules; NX-OS has 7,
EOS 10, IOS XR 2, and Junos 4, three of them on Junos's own `## SECRET-DATA` tag
in `show configuration`. They run only when a site sets `remove_secret: true`,
its documents saying "Removing secrets reduces the usefulness as a full
configuration backup". Dropping a line is another mechanism (`reject_lines`):
IOS's are `ntp clock-period` and `Current configuration`, lines `cisco_iosxe`'s
`crun-filters` drop too; Junos's are none. IOS XE's own configuration logger
hides secrets as well (`archive log config` with `hidekeys`), its guide naming
neither the words nor what it prints in their place. The 25 IOS rules, ported to
Go (each with `(?m)`, `${1}` for `\1`; every one compiles), hid every secret of
a configuration excerpt as the device prints it, and in 3 of 13 statements sent
alone; the port's output, not karvi's:

```text
  sent       "snmp-server comm Publ1c RO"
  unchanged  "snmp-server comm Publ1c RO"

  sent       "key 0 T4cacsKey"
  unchanged  "key 0 T4cacsKey"

  sent       "username ops secret Cl3arPw"
  unchanged  "username ops secret Cl3arPw"

  sent       "snmp-server user mon grp v3 auth sha AuthPw1 priv aes 128 PrivPw1"
  unchanged  "snmp-server user mon grp v3 auth sha AuthPw1 priv aes 128 PrivPw1"
```

The rules are written for the form the device prints: a submode's line indented
(`^( +key-string)`), a `tacacs server`'s key below its parent line, every word
whole and a type digit always, and no rule for a secret the device never prints
(IOS's SNMPv3 user's passwords). A statement comes alone and unindented, perhaps
abbreviated, and a type 0 value perhaps with no digit, the value in clear.

The rule, amending issue 4's. A platform's mask list holds Go regular
expressions; in a statement, every capturing group of every match is replaced by
`<removed>`. A pattern that does not compile, or holds no group, refuses the
configuration before any device is contacted. The mask applies to every
statement the audit records, in journald and `audit.file` alike, and never to
the job's folder (`commands.jsonl` and the output); a collection's file takes it
only when the site turns it on, off by default. The list is its own key, beside
`crun-filters`, which still drops lines from the collection file alone.
`cisco_iosxe`, `cisco_iosxr`, `cisco_nxos`, `juniper_junos`, and `arista_eos`
each have a built-in list, in force by default, oxidized's rules its start and
each written for a statement: `^\s*` where oxidized has `^ +`, the type digit
optional, no parent line, the common abbreviations (`comm`, `pass`), and the
secrets a device never prints; such a rule matches the printed line too, so one
list serves the audit and the collection. A site's `[platform.NAME]` replaces
the list whole, and an empty array turns it off. `juniper_junos`'s
`crun-filters` stays empty: oxidized drops no Junos line, and `## Last commit:`
is the stamp of the configuration's last change, which `cisco_iosxe`'s
`crun-filters` leave in place too. A secret with no word before it, an answer to
a `Password:` prompt sent as its own statement, passes in clear. *Why:* the
precedent `crun-filters` and oxidized are both regular expressions, so a site
writes its own as it would for either; the value in the group, oxidized's rule
turned inside out, keeps the list a string array with one compiler and one
stand-in, which a reader searches as one word; the audit is read more widely
than the job's folder (issue 4), and a collection is the device's backup, whose
restore needs its secrets and which sits in the operator's or the team's folder;
a pattern that misses puts a secret into syslog, where one too wide hides a word
of the record. *Not taken:* a list of words, karvi matching each by its
abbreviations of three letters or more and masking the word after it (run beside
the regular expressions on 13 statements, it caught `username ops pass 0
Cl3arPw`, which a pattern catches only by spelling the prefix, but hid words of
no secret, `chain` in `key chain OSPF-KEYS` and `generate` in `crypto key
generate rsa`, and took seven phrases for one SNMPv3 rule); oxidized's rules as
they stand (3 of 13 statements); oxidized's form, a pattern and a replacement
per rule (a list of pairs, a stand-in per rule); the mask in `crun-filters` (a
statement a drop pattern matched would leave the audit whole); `<secret hidden>`
and `<configuration removed>` (two stand-ins, the second hiding an SNMP
community's `RO` and its ACL too); the collection masked by default (a backup
without its secrets).

**Issue 8, continued: the names, agreed.** The rule. A platform's mask list is
`masks`, a string array in `[platform.NAME]`; a collection applies it when
`crun.mask`, a boolean in `[crun]`, is `true`, `false` by default. The plan
carries both: `crun.mask` in its collection block, as it carries
`crun.directory`, and each target platform's `masks`, which the audit reads as
the collection does. The execution plan's schema moves from 13 to 14, and the
registry from 30 to 31. A site writes the list in TOML's single-quoted strings,
in which a backslash needs no escape:

```toml
[crun]
mask = true

[platform.cisco_iosxe]
masks = ['(?i)^\s*snmp-server comm\S* (\S+)']
```

*Why:* one short word with no hyphen, beside the table's hyphenated
`crun-filters`, `crun-commands`, and `paging-commands`, that names what the list
does in the audit and in the collection alike; `crun.mask` beside `directory`,
`directory-mode`, and `file-mode`; both in the plan, as `crun-filters` and
`crun.directory` are, so that a job run by the daemon masks as one run without
it. *Not taken:* `audit-masks` (the list serves the collection too); `secrets`
(the list holds patterns, not secrets, and the property screen of the audit and
the plan report, `executionplan.SensitivePropertyPattern`, refuses any name
holding `secret`: run on the candidates, it refused `secrets` and
`secret_masks`, and passed `masks`).

**Issue 8, continued: `cisco_iosxe`'s list, agreed.** Nineteen patterns,
oxidized's rules their start, each written for a statement: a command's `no`
form, the type digit optional, the abbreviations `snmp-s…`, `comm…`, `pass…`,
and `sec…` (other keywords whole), and, beyond oxidized's, an SNMPv3 user's two
passwords, the `password-encrypt` master key, NHRP's key, and a URL's password
(`copy … scp://ops:pw@host/…`). A scratch check ran them over 63 statements as
sent, 49 of them holding a secret, and over a configuration of 46 lines as the
device prints it, each line naming its secrets: no secret was left in place, and
two words of no secret were removed; the check's output, not karvi's:

```text
over  sent   "description uplink to core, password reset by noc"
      after  "description uplink to core, password <removed> by noc"
over  line   " key 1"
      after  " key <removed>"
```

The rule. `cisco_iosxe`'s built-in `masks` is the list below. Every pattern is
found on the statement as sent, and text that more than one group covers is
replaced once. The two words removed stand. The password rule leaves `password
encryption aes`, which IOS XE prints once type 6 is on, whole: `encryption` is
an alternative holding no group, which Go's matcher takes first where it matches
(found while drafting `cisco_nxos`'s list; the list first agreed removed the
word). *Why:* a description says anything; the key chain's key ID `key 1` falls
to the bare `key` rule that catches `key T4cacsKey` under `tacacs server`. *Not
taken:* that rule narrowed to a type digit or a value beginning with a letter (a
clear key that begins with a digit would pass); more abbreviations (each widens
a pattern beyond the keyword's own; a keyword abbreviated otherwise passes, as a
secret with no word before it does).

```toml
masks = [
  # SNMP: community, a host's v1/v2c community, a v3 user's auth and priv
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+comm\S*\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+host\s+\S+(?:\s+vrf\s+\S+)?(?:\s+(?:informs?|traps?))?(?:\s+version\s+(?:1|2c|3\s+\S+))?\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bauth\s+(?:md5|sha\S*(?:\s+\d{3})?)\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bpriv\s+(?:des\S*|3des|aes(?:\s+\d{3})?)\s+(\S+)',
  # password or secret anywhere: username, enable (with level), line, BGP
  # neighbor, PPP, IS-IS, dot1x; abbreviations pass… and sec…; encryption
  # holds no secret
  '(?i)\b(?:pass(?:w(?:o(?:r(?:d)?)?)?)?|sec(?:r(?:e(?:t)?)?)?)\s+(?:encryption\s|(?:level\s+\d+\s+)?(?:\d\s+)?(\S+))',
  '(?i)\bpassword-encrypt\s+(\S+)',
  # keys: tacacs/radius server's bare key, legacy -server key, server-key and
  # pac key, ISAKMP, IKEv2 pre-shared and pre-share, OSPF and NTP, key chains
  # and HSRP key-string
  '(?i)^\s*(?:no\s+)?key\s+(?:\d\s+)?(\S+)\s*$',
  '(?i)^\s*(?:no\s+)?(?:tacacs|radius)-server\s.*?\bkey\s+(?:\d\s+)?(\S+)',
  '(?i)\b(?:server-key|pac\s+key)\s+(?:\d\s+)?(\S+)',
  '(?i)^\s*(?:no\s+)?crypto\s+isakmp\s+key\s+(?:\d\s+)?(\S+)',
  '(?i)\bpre-shared-key\s+(?:(?:local|remote)\s+)?(?:\d\s+)?(\S+)',
  '(?i)\bpre-share\s+key\s+(?:\d\s+)?(\S+)',
  '(?i)\bauthentication-key\s+(?:\d+\s+)?(?:(?:md5|sha\S*|cmac\S*|hmac\S*)\s+)?(?:\d\s+)?(\S+)',
  '(?i)\bmessage-digest-key\s+\d+\s+md5\s+(?:\d\s+)?(\S+)',
  '(?i)\bkey-string\s+(?:\d\s+)?(\S+)',
  # HSRP and VRRP plain text, wireless PSK, NHRP, a URL's password
  '(?i)^\s*(?:no\s+)?(?:standby|vrrp)\s+\d+\s+authentication\s+(?:text\s+)?(\S+)\s*$',
  '(?i)\b(?:wpa-psk|set-key)\s+(?:ascii|hex)\s+(?:\d\s+)?(\S+)',
  '(?i)\bnhrp\s+authentication\s+(\S+)',
  '(?i)\b(?:ftp|tftp|scp|sftp|https?)://[^/\s:@]+:([^@\s]+)@',
]
```

**Issue 8, continued: `cisco_iosxr`'s list, agreed.** Fifteen patterns. IOS XR
writes `encrypted` or `clear` where IOS XE writes a type digit, and a type of
two digits (`secret 10 $6$…`); its IS-IS `lsp-password` and `hello-password`
name `hmac-md5` or `text` before the type; HSRP's plain-text key is a bare
`authentication VALUE` line and VRRP's is `text-authentication`; `key-string`
and `pre-shared-key` take `password` before the value. IOS XE's
`password-encrypt`, ISAKMP, `pre-share key`, `pac key`, wireless, NHRP,
`standby` or `vrrp … authentication`, and `enable … level` have no such form on
IOS XR and are left out. The same check ran over 48 statements as sent, 39 of
them holding a secret, and over a configuration of 53 lines in IOS XR's printed
form, written from its documented syntax and not read from a device: no secret
was left in place, and one word of no secret was removed, the key chain's key
ID, as on IOS XE:

```text
over  line   " key 1"
      after  " key <removed>"
```

The rule. `cisco_iosxr`'s built-in `masks` is the list below. The key ID removed
stands, as on IOS XE. A bare `authentication` line's value is removed when it
holds 8 characters or fewer, HSRP's limit, so that OSPF's `authentication
message-digest` stays and `authentication null` loses its word.

```toml
masks = [
  # SNMP: community, a host's community, a v3 user's auth and priv
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+comm\S*\s+(?:(?:encrypted|clear)\s+)?(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+host\s+\S+(?:\s+vrf\s+\S+)?(?:\s+(?:informs?|traps?))?(?:\s+version\s+(?:1|2c|3\s+\S+))?(?:\s+(?:encrypted|clear))?\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bauth\s+(?:md5|sha\S*(?:\s+\d{3})?)\s+(?:(?:encrypted|clear)\s+)?(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bpriv\s+(?:des\S*|3des|aes(?:\s+\d{3})?)\s+(?:(?:encrypted|clear)\s+)?(\S+)',
  # password or secret anywhere: username, BGP and LDP neighbor, IS-IS
  # lsp- and hello-password; abbreviations pass… and sec…
  '(?i)\b(?:pass(?:w(?:o(?:r(?:d)?)?)?)?|sec(?:r(?:e(?:t)?)?)?)\s+(?:(?:hmac-md5|text)\s+)?(?:(?:encrypted|clear|\d{1,2})\s+)?(\S+)',
  # keys: a tacacs/radius host's bare key, -server key, server-key, IKEv2,
  # OSPF and NTP, key chains
  '(?i)^\s*(?:no\s+)?key\s+(?:(?:encrypted|clear|\d)\s+)?(\S+)\s*$',
  '(?i)^\s*(?:no\s+)?(?:tacacs|radius)-server\s.*?\bkey\s+(?:(?:encrypted|clear|\d)\s+)?(\S+)',
  '(?i)\bserver-key\s+(?:(?:encrypted|clear|\d)\s+)?(\S+)',
  '(?i)\bpre-shared-key\s+(?:(?:local|remote)\s+)?(?:(?:clear|password|\d)\s+)?(\S+)',
  '(?i)\bauthentication-key\s+(?:\d+\s+)?(?:(?:md5|sha\S*|hmac\S*)\s+)?(?:(?:encrypted|clear|\d)\s+)?(\S+)',
  '(?i)\bmessage-digest-key\s+\d+\s+md5\s+(?:(?:encrypted|clear|\d)\s+)?(\S+)',
  '(?i)\bkey-string\s+(?:(?:clear|password|\d)\s+)?(\S+)',
  # HSRP plain text (8 characters at most), VRRP text, a URL's password
  '(?i)^\s*(?:no\s+)?authentication\s+(\S{1,8})\s*$',
  '(?i)\btext-authentication\s+(\S+)',
  '(?i)\b(?:ftp|tftp|scp|sftp|https?)://[^/\s:@]+:([^@\s]+)@',
]
```

**Issue 8, continued: `cisco_nxos`'s list, agreed.** Thirteen patterns. NX-OS
quotes some values (`tacacs-server key 7 "…"`, an LDAP server's password), so a
value is a quoted string, taken whole with its spaces, or one word. It prints an
SNMPv3 user's keys (`auth md5 0x… priv 0x… localizedkey`), `priv` taking
`aes-128` before the value; a host's community is the word after `traps` or
`informs`, so that `snmp-server host … use-vrf management` stays; and
`snmp-server mib community-map` names a community too. Its `password` lines that
hold no secret, `no password strength-check`, `password secure-mode`, and
`feature password encryption aes`, stay whole by alternatives holding no group,
which Go's matcher takes first. It has no `tacacs server` submode, so the bare
`key` rule is left out, and with it the key ID removed; ISAKMP, IKEv2, NHRP, and
wireless are left out too; PIM's `hello-authentication ah-md5` and HSRP's and
VRRP's `authentication text` are added. The same check ran over 41 statements as
sent, 28 of them holding a secret, and over a configuration of 36 lines in
NX-OS's printed form, written from its documented syntax and not read from a
device: no secret was left in place, and no word of no secret was removed. The
rule. `cisco_nxos`'s built-in `masks` is the list below.

```toml
masks = [
  # SNMP: community, a host's community after traps or informs, the MIB
  # community map, a v3 user's auth and priv (printed as localized keys too)
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+comm\S*\s+("[^"]*"|\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+host\s+\S+\s+(?:informs|traps)(?:\s+version\s+(?:1|2c|3\s+\S+))?\s+("[^"]*"|\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+mib\s+community-map\s+("[^"]*"|\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bauth\s+(?:md5|sha\S*)\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bpriv\s+(?:aes-128\s+)?(\S+)',
  # password or secret anywhere: username, enable, BGP neighbor, LDAP;
  # strength-check, secure-mode, and encryption hold no secret
  '(?i)\b(?:pass(?:w(?:o(?:r(?:d)?)?)?)?|sec(?:r(?:e(?:t)?)?)?)\s+(?:strength-check|secure-mode|encryption\s|(?:\d\s+)?("[^"]*"|\S+))',
  # keys: tacacs/radius, OSPF and NTP, key chains and HSRP key-string
  '(?i)^\s*(?:no\s+)?(?:tacacs|radius)-server\s.*?\bkey\s+(?:\d\s+)?("[^"]*"|\S+)',
  '(?i)\bauthentication-key\s+(?:\d+\s+)?(?:(?:md5|sha\S*)\s+)?(?:\d\s+)?("[^"]*"|\S+)',
  '(?i)\bmessage-digest-key\s+\d+\s+md5\s+(?:\d\s+)?("[^"]*"|\S+)',
  '(?i)\bkey-string\s+(?:\d\s+)?("[^"]*"|\S+)',
  # HSRP and VRRP text, PIM hello, a URL's password
  '(?i)^\s*(?:no\s+)?authentication\s+text\s+("[^"]*"|\S+)',
  '(?i)\bhello-authentication\s+ah-md5\s+(?:\d\s+)?("[^"]*"|\S+)',
  '(?i)\b(?:ftp|tftp|scp|sftp|https?)://[^/\s:@]+:([^@\s]+)@',
]
```

**Issue 8, continued: `arista_eos`'s list, agreed.** Thirteen patterns. EOS
writes `sha512` as a type word. Its password rule takes `password` or `secret`
as a word alone, so that `session shared-secret profile PROF` stays (EOS's IS-IS
has no `area-password`), and leaves `management security`'s `password minimum
…`, `password policy …`, and `password encryption-key …` whole by alternatives
holding no group; a shared-secret profile's `secret 1 7 KEY receive-lifetime …`
loses `KEY` alone, by an alternative before the general one. SNMPv3 takes `sha`
to `sha512` and `des`, `3des`, and `aes` to `aes256`; in the printed form,
`localized ENGINEID auth sha 0x… priv aes 0x…`, the engine ID stays, since it
names the engine and is no secret, where oxidized hides it. IS-IS's
`authentication key`, VRRP's `peer authentication text` and `ietf-md5
key-string`, and a MACsec profile's `key CKN 7 CAK` are masked, the CAK alone,
the CKN an ID; `service unsupported-transceiver NAME KEY` loses the key alone,
where oxidized removes the tail; the URL rule takes EOS's `scp:` with or without
`//`. The bare `key` rule (EOS has no `tacacs server` submode), HSRP, ISAKMP,
IKEv2, NHRP, and wireless are left out. The same check ran over 43 statements as
sent, 32 of them holding a secret, and over a configuration of 46 lines in EOS's
printed form, written from its documented syntax and not read from a device: no
secret was left in place, and no word of no secret was removed. The rule.
`arista_eos`'s built-in `masks` is the list below.

```toml
masks = [
  # SNMP: community, a host's community, a v3 user's auth and priv
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+comm\S*\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+host\s+\S+(?:\s+vrf\s+\S+)?(?:\s+(?:informs?|traps?))?(?:\s+version\s+(?:1|2c|3\s+\S+))?\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bauth\s+(?:md5|sha\d{0,3})\s+(\S+)',
  '(?i)^\s*(?:no\s+)?snmp-s\S*\s+user\s.*?\bpriv\s+(?:des|3des|aes\d{0,3})\s+(\S+)',
  # password or secret as a word: username, enable, aaa root, BGP neighbor,
  # a shared-secret profile's key; management security's minimum, policy,
  # and encryption-key hold no secret
  '(?i)(?:^|\s)(?:pass(?:w(?:o(?:r(?:d)?)?)?)?|sec(?:r(?:e(?:t)?)?)?)\s+(?:minimum\s|policy\s|encryption\S*\s|\d+\s+\d\S*\s+(\S+)\s+receive-lifetime|(?:(?:\d|sha512)\s+)?(\S+))',
  # keys: tacacs/radius, OSPF and NTP, IS-IS and VRRP, key-string, MACsec CAK
  '(?i)^\s*(?:no\s+)?(?:tacacs|radius)-server\s.*?\bkey\s+(?:\d\s+)?(\S+)',
  '(?i)\bauthentication-key\s+(?:\d+\s+)?(?:(?:md5|sha\S*)\s+)?(?:\d\s+)?(\S+)',
  '(?i)\bmessage-digest-key\s+\d+\s+md5\s+(?:\d\s+)?(\S+)',
  '(?i)\bauthentication\s+(?:key|text)\s+(?:\d\s+)?(\S+)',
  '(?i)\bkey-string\s+(?:\d\s+)?(\S+)',
  '(?i)^\s*key\s+[0-9a-f]+\s+\d\s+(\S+)',
  # the licence key, a URL's password
  '(?i)\bunsupported-transceiver\s+\S+\s+(\S+)',
  '(?i)\b(?:ftp|tftp|scp|sftp|https?):(?://)?[^/\s:@]+:([^@\s]+)@',
]
```

**Issue 8, continued: `juniper_junos`'s list, agreed.** Ten patterns. Junos tags
each secret line of its printed form itself, `"…"; ## SECRET-DATA`, and one
rule, oxidized's, removes the value before the tag; a `set` statement carries no
tag, so the others name each keyword: `encrypted-password`,
`plain-text-password-value`, `authentication-password`, `privacy-password`,
`simple-password`, `privacy-key`, `secret`, `authentication-key`, `md5 N key`,
and `pre-shared-key ascii-text` or `hexadecimal`, each serving both forms. A
value is quoted, taken whole with its spaces, or one word without the `;`. The
community is the secret: after `snmp community`, as v3's `community-name`, or a
printed `community NAME {` block, so that a policy's `community CUST members …`
stays. NTP's `authentication-key 1 type md5 value V` loses `V`, not the key's
number, by an alternative before the general one; `system login password
minimum-length 8`, `format sha512`, and the printed `password {` stay whole by
alternatives holding no group; oxidized's archive-site rule covers a URL's
password, `pasvftp` among the schemes. A bare `plain-text-password` holds no
value, Junos asking for it at a prompt, and so falls under the recorded limit,
as Junos's abbreviations do. The same check ran over 33 `set` statements, 22 of
them holding a secret, and over a `show configuration` of 94 lines in Junos's
hierarchical form, written from its documented syntax and not read from a
device: no secret was left in place, and no word of no secret was removed. The
rule. `juniper_junos`'s built-in `masks` is the list below. The printed form
follows Junos's own tag, so that an SSH public key, which Junos tags, is removed
there, as oxidized removes it, and kept in a statement, since a public key is no
secret. *Not taken:* an exception to the tag for SSH keys (a rule beside Junos's
own word on what is secret).

```toml
masks = [
  # the printed form: Junos tags each secret line itself
  '(?i)\s("[^"]*"|[^\s;]+);\s*## SECRET-DATA',
  # SNMP: the community in a statement, v3's community-name, a printed block
  '(?i)\bsnmp\s+community\s+("[^"]*"|\S+)',
  '(?i)^\s*community\s+("[^"]*"|\S+)\s*\{',
  '(?i)\bcommunity-name\s+("[^"]*"|[^\s;]+)',
  # authentication-key (BGP, IS-IS, VRRP, v3), NTP's value first
  '(?i)\bauthentication-key\s+(?:\d+\s+type\s+\S+\s+value\s+("[^"]*"|[^\s;]+)|("[^"]*"|[^\s;]+))',
  # passwords and secrets: login, v3 users, OSPF simple, RADIUS, TACACS+,
  # key chains; login password rules and a printed block hold no secret
  '(?i)\b(?:encrypted-password|plain-text-password-value|authentication-password|privacy-password|simple-password|privacy-key|secret)\s+("[^"]*"|[^\s;]+)',
  '(?i)\bpassword\s+(?:(?:minimum|maximum)-\S+\s|format\s|change-type\s|[{;]|("[^"]*"|[^\s;]+))',
  # OSPF MD5, IKE, a URL's password
  '(?i)\bmd5\s+\d+\s+key\s+("[^"]*"|[^\s;]+)',
  '(?i)\bpre-shared-key\s+(?:ascii-text|hexadecimal)\s+("[^"]*"|[^\s;]+)',
  '(?i)\b(?:ftp|pasvftp|tftp|scp|sftp|https?)://[^/\s:@"]+:([^@\s"]+)@',
]
```

**Issue 8, continued: a job's events, agreed.** A job sends the same statements
to every device, so that a device's events masked by its own platform's list
alone would leave in clear what another platform's list hides. A job across
`cisco_iosxe`, `juniper_junos`, and `linux`, its statements `show clock`,
`snmp-server community Publ1c RO`, and `set snmp community Publ1c authorization
read-only`, each device's events masked by its own list and by the lists of all
the job's platforms; a scratch check's output, not karvi's:

```text
  core-rtr-1 cisco_iosxe   own list   "set snmp community Publ1c authorization read-only"   <- in clear
  core-rtr-1 cisco_iosxe   all lists  "set snmp community <removed> authorization read-only"
  edge-1     juniper_junos own list   "snmp-server community Publ1c RO"   <- in clear
  edge-1     juniper_junos all lists  "snmp-server community <removed> RO"
  srv-1      linux         own list   "snmp-server community Publ1c RO"   <- in clear
  srv-1      linux         all lists  "snmp-server community <removed> RO"
```

The rule. Every audit event of a job, its `start` and each device's `command`
events, the session-init statements among them, is masked by the plan's `masks`
of every target platform together; a job whose devices share one platform is
masked by that platform's list alone. A collection's file, under `crun.mask =
true`, is masked by its device's own platform's list. A device on `linux` in a
job across platforms takes the network platforms' lists; a job on `linux` alone
has none unless the site sets `[platform.linux] masks`. *Why:* no list leaves a
statement in clear in any event of the job, and the cost falls on a job across
platforms alone: every platform's statements masked by all five lists left no
secret in place, and removed words the platform's own list keeps on 14 of
`cisco_iosxe`'s 63 statements, 20 of `cisco_iosxr`'s 48, 13 of `cisco_nxos`'s
41, 13 of `arista_eos`'s 43, and 5 of `juniper_junos`'s 33, most of them type
words (`0`, `clear`, `aes`, `sha512`) and some a word one list keeps and another
removes (NX-OS's `strength-check`, EOS's `minimum` and `profile`, Junos's
`format`); a collection's file is its device's own printed form, which another
platform's rules would read wrongly. *Not taken:* each device's events by its
own list and the `start` alone by all (the lines in clear above); every job by
all five built-in lists (words removed in every job).

Issue 8 is settled; S4 builds it.

**Issue 8, continued while building S4: `crun.mask` in the plan, agreed.** The
names' rule had the plan carry `crun.mask` in its collection block, as it
carries `crun.directory`. The plan's configuration block already carries every
key, and since chapter 47 (`1feebad`) a job reads from it each key the plan
only copied, `crun.file-mode` among them; `crun.directory` stays in the
collection block because the client resolves it. A crun through the daemon
under `--set crun.mask=true`, the lab script's report of the job's manifest and
the collection file, not karvi's output:

```text
plan.output.collection  {"directory":"/dev/shm/karvi-s4/lab/cd","word":"crun"}
cd/fake-iosxe           ! snmp-server community <removed> RO
```

The rule, amending the names'. The plan carries `platform_masks`, each target
platform's list, and no field for `crun.mask`: the job reads the key from the
plan's configuration block, as it reads `crun.file-mode`, so that a job run by
the daemon masks its collection as one run without it. *Why:* one source for
the key, and no plan field that copies one. *Not taken:* a `mask` boolean in
the collection block (a copy of a key, of the kind chapter 47 removed).

**Issue 8, continued while building S4: the collections `crun.mask` covers,
agreed.** A `run` or `command` given `--cd` writes one file per device into a
collection directory as a `crun` does; `crun-filters` are a `crun`'s alone,
since they quiet a nightly diff and a run's file says what the device said. A
`run --cd` under each value, then a site's file holding `crun.mask = true` and
a one-off `--set crun.mask=false`; the lab scripts' report of the file's marker
line, not karvi's output:

```text
run --cd, crun.mask=false              ! snmp-server community Publ1c RO
run --cd, crun.mask=true               ! snmp-server community <removed> RO
crun, the site's crun.mask = true      ! snmp-server community <removed> RO
crun, --set crun.mask=false            ! snmp-server community Publ1c RO
```

The rule. `crun.mask = true` masks every collection file: a `crun`'s, and a
`run`'s or `command`'s given `--cd`. An operator who needs one job's file whole
writes `--set crun.mask=false` for that invocation, unless the site has locked
the key: `crun.mask` is lock-eligible, and a lock declared in the global file
(`[config-lock] "crun.mask" = true`) refuses the `--set` with
`config_lock_violation`, as chapter 47's issue 6 shows for another key (the
lock was not run here: only the auto-discovered global file may declare one).
*Why:* the mask is about what the directory holds, and a `run --cd` into it
under the site's choice would put secrets back; the one-off is the key's own
precedence, and the lock the site's way to forbid it. *Not taken:* the mask a
`crun`'s alone, as the filters are.

**Issue 8, continued while building S4: the marker line, agreed.** Each block
of a collection file begins with `! COMMAND`, the statement as sent, which
`crun-filters` never match. A `crun` of `snmp-server community Publ1c RO`; the
lab script's report of the marker line, not karvi's output:

```text
crun.mask=false   ! snmp-server community Publ1c RO
crun.mask=true    ! snmp-server community <removed> RO
```

The rule. Under `crun.mask = true` the marker's statement is masked by the
device's own platform's list, as the device's output lines are; under `false`
it stays as sent. The list is matched against the statement, not the whole
line, so that a pattern anchored at the start (`^\s*…snmp-s…`) finds it after
the `! `. *Why:* the marker is a line of the file, and a statement there holds a
secret as the audit's does. *Not taken:* the marker whole under the mask (the
file would keep a secret the audit hides).

**Issue 8, continued while building S4: the code and the plan's name, agreed.**
A configuration whose mask list holds a bad pattern, karvi's messages:

```text
config_platform_mask_invalid: pattern 2 "(" does not compile: error parsing regexp: missing closing ): `(` for platform.lab_iosxe.masks at --set[1]
config_platform_mask_invalid: pattern 1 "^hostname \\S+" holds no capturing group for platform.lab_iosxe.masks at --set[1]
```

The rule. A pattern that does not compile or holds no group is refused
`config_platform_mask_invalid` (exit 2, before any device is contacted), beside
`config_platform_crun_filter_invalid` and in its form; the plan carries the
lists as `platform_masks`, beside `platform_commands` and `platform_filters`
(a job across `cisco_iosxe`, `juniper_junos`, and `linux` carried the first two,
`linux` having none). The plan's check refuses the same two faults under
`execution_plan_invalid`, naming `platform_masks`. *Why:* each name beside its
precedent's.

**Issue 8, continued while building S4: a group that matched no text,
agreed.** A site's pattern may hold a group that can match nothing, `(\S*)`;
none of the five built-in lists does. The mask's unit test, `opt(\d*)`, its
cases, not karvi's output:

```text
"opt"     stays    "opt"
"opt12"   becomes  "opt<removed>"
```

The rule. A group that matched no text is left alone: only text a group covers
is replaced by `<removed>`. *Why:* the stand-in says text was removed, and
where there was none it would say what is not so. *Not taken:* the stand-in
written at an empty group's place.

**Found, for later.** Three, each after this chapter's build, in this order:

- The tests write into the host's journal: `internal/audit/audit_test.go`'s
  228 `test` events, `internal/app/one_read_test.go`'s `crun.after.succeeded`
  events of a job `261010-120000-00` with no activity ID (81), 112
  `command_completed` events with no operator or ID, and every suite's jobs,
  the 170,844 `command_completed` events among them. An audit review would
  show them as work done.
- `karvi-audit`, its shape agreed on the operator's word, chapter 64's: a
  fourth executable, like `karvi-prune`, that reads the trail by running
  `journalctl -o json SYSLOG_IDENTIFIER=karvi` with the matches, so that
  following, reversing, grepping, and who reads whose events are journalctl's
  (an operator their own, `adm` and `systemd-journal` everyone's), and shows a
  table: TIME, KIND, EVENT, OPERATOR, OUTCOME, JOB-ID (a job's or a login's),
  DEVICE, and COMMAND, the command cut at the terminal's width with `…` and
  never to a pipe or a file, coloured as karvi's other output (a success green,
  a warning orange, an error red; never into a file). Its options, by Go's
  `flag` package, take one or two dashes and `=` or a space: `-f`/`-follow`,
  `-r`/`-reverse`, `-g`/`-grep PATTERN`, `-o`/`-operator NAME` (the operator or
  the login user), `-d`/`-device NAME` (lowercased), the last two repeatable
  and matched whole, with journalctl's `-n`/`-lines`, `-S`/`-since`, and
  `-U`/`-until`, and karvi's `-nocolor`; with none, every event, oldest first.
  Its design opens with a mock-up of the table from real events, laid out by a
  script.
- A job ID is unique only in the folder that reserved it: the output root, a
  collection's `--cd` folder, or none under `--nof`, whose ID is always `-00`.
  Of the 43,173 job IDs of the 30 days' `run.started` events, 6,712 were
  started by more than one process; `261016-085416-00` is a `command` (pid
  3825619) and an exercised run (pid 3825609), the two in the same second, so
  once a `cmd` job's events carry `KARVI_JOB_ID` that ID matches both. The
  direction: one sequence per operator on a host for every job and login.

**The build, in sections, each committed on the operator's word.** S1 the
names, the links, the device, the operator, and the line (issues 1 to 3, 5, and
6); S2 the statements in place of the digests (issue 4 without the mask); S3
the outcome's words (issue 7); S4 the mask (issue 8, once agreed); S5 the
closing documents and the full battery.

**Built.** In five sections, each committed on the operator's word. S1
`d4de68e` (issues 1 to 3, 5, and 6): `records.AuditRecord` with `JobID`,
`LoginID`, `LoginUser`, and `Device`, no `ActivityID`;
`credentials.Operator.LoginUser`, filled by `osutil.CurrentOperator` and
`osutil.LoginUser`, a daemon's job taking its client's by the socket's peer PID
and a cancel its requester's; `audit.Line` and the journal entry's fields;
`executor.Options.Kind`, from `jobexec.jobKind`; `schema/audit.schema.json` 2
naming every key, each writer's lines checked against it
(`canarytest.SchemaParityLines`); `scripts/lib/json.sh`'s `jsonl_lines` and
`audit_events`, six suites moved off grep on JSON. S2 `d909c02` (issue 4
without the mask): `action.command` and the line's `command="…"`,
`action.commands` on a job's `start`; the digests and the helpers that made
them removed, with the screen's exceptions; S1's leftover names in comments,
the daemon's log, and the `host_key_enrolled` description. S3 `31e76ae`
(issue 7, its list agreed first): the words in every record, the counts, the
collection's, the ping gate's, and the plan report's; command record 4, job 5,
scoreboard 4 (its schema file corrected), plan report 3; the K03 draft's pin
moved with the footer's default; the verifiers' counters. S4 `9269734` (issue
8): `platform.CompileMasks` and `platform.Mask`, the five built-in lists,
`Definition.Masks` and the resolver; `crun.mask`, registry 31, and
`config_platform_mask_invalid`; `platform_masks`, execution plan 14; the job's
sink masking every statement (`audit.Sink.SetMasks`, the lists of all the
job's platforms compiled once by `jobexec.jobMasks`); the collection's marker
and kept lines under `crun.mask`; the design checks' corpora as
`platform/testdata/masks`. S5, the documents: the CHANGELOG's `Unreleased`
block; OPERATIONS' new section "The audit trail" and its collection's mask;
COLLECTION's section 6.1, "The secrets: the mask"; DESIGN's section 10, the
words and the audit, and section 11, the mask; the `crun` help,
`karvi-crun(1)`, `karvi-login(1)`, and `karvi-run(1)`; the `crun_after_failed`
description; the old words in ARCHITECTURE, OPERATIONS (the list of jobs'
example from a lab build), DISPLAY-CONFIGURATION, PRUNE, the device
qualification runbook, BUILD-QUALIFICATION, COMMAND-SESSION,
SSH-HOST-KEY-POLICY, SSH-TROUBLE, TIMEOUTS, and README; and the ROADMAP, its
Later item on the audit trail gone and the three found for later its Next
items 1 to 3, in their order. The tests: `TestLoginUser`, `TestLine`,
`TestJournalEntry`, `TestCommandEvent`, and `TestLoginEvents` (S1);
`TestStatementKeysPass` and `TestJobEventStatements` (S2); the records', the
scoreboard's, and the display's tests with the words (S3); `TestCompileMasks`,
`TestMask`, `TestResolveMasks`, `TestBuiltinMasksCompile`,
`TestBuiltinMasksCorpus`, `TestAllMasksCorpus`, `TestMasksValidation`,
`TestPlatformMasksValidate`, `TestDraftPlatformMasks`,
`TestSinkMasksStatements`, `TestJobMasks`, `TestCollectionMasks`, and
`TestLineFilterMasks` (S4).

**Agreed while building S2: a session-init statement.** A session-init
profile's statements are chosen per device, so a job's `start`, whose
`action.commands` holds the job's statements, names none of them; each has its
own `<kind>.command` event, told from the job's statements by
`action.command_kind`, `session_init` or `requested`, in the JSON alone. A run
under a profile sending `show clock`; the S2 lab script's report of
`audit.file` (`audit_events`: the event, the job, the kind, the statement, the
statements), not karvi's output:

```text
run.start    261017-074223-00                              ["show version"]
run.command  261017-074223-00  session_init  show clock
run.command  261017-074223-00  requested     show version
run.end      261017-074223-00
```

**Found while building S2 and S3.**

- A blind send's event records its statement as any other's, and an
  `--expect` response is not in the audit, whose `action` names no
  expectation: the S2 lab's run of `clear counters` under `--blind-return 1`
  and `copy running-config startup-config` under `--expect Destination
  filename=` recorded its two statements alone.
- The audit's property screen kept exceptions for keys that matched the
  sensitive pattern; the one it named, `transcript_recording`, was written
  nowhere and is in no schema, and S2 removed the exceptions with the digests.
- The registry counter moves for a key, a table field, a path mark, or a
  reload class alone: the footer's default changed in S3 and the counter
  stayed 30. The daemon IPC schema stayed 12 though the summary its follow
  frame embeds moved, as in chapter 61.
- An exercise's scoreboard counts its device `done` while the target's state
  stays `queued`, as before S3, which changed the words alone; found, not
  changed. The S3 lab script's report of the exercise's scoreboard (the job,
  its status, its counts, its targets), not karvi's output:

  ```text
  261017-091934-00  exercise  {"total":1,"done":1,"success":0,"fail":0,"not_started":0,"in_flight":0,"incomplete":0,"cancel":0}  [{"name":"fake-iosxe","state":"queued","bytes":0}]
  ```

- `packaging/man/karvi-crun.1` and `karvi-login.1` hold hand-written text
  beside the generated regions, which `make generated-clean` does not cover:
  S5 searched them with the documents.

**Executed.** S1 to S4 each passed gofmt, vet, `make generated-clean`, and `go
test ./...`, all 18 suites on a lab build of its final tree (run_suites, `KARVI`
the lab build), and its lab scripts on that build, leaving no
`/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`, or `/dev/shm/karvi`: S1's, a
command, a run of two devices, a crun, an exercise, and a cancelled run, each
job's trail read back from journald by its ID, the device's by `KARVI_DEVICE`,
and the operator's by `KARVI_OPERATOR`, and a second operator's command and run
under `sudo -n -u netops.test`, each event naming `operator=netops.test
loginuser=netops`; S2's, the statements in the trail, a quoted one, a blind send
and an `--expect` command, a session-init profile, and no key naming a digest;
S3's, every record's words, a crun replacing one file and keeping another, and a
ping-gated run proceeding and skipping; S4's, the mask in journald and
`audit.file` and none in the job's folder, a job across `cisco_iosxe`,
`juniper_junos`, and `linux`, a crun under `crun.mask` false and true, in
process and through the daemon, a run's `--cd`, an alias's site list, the
refusals, and a site's `crun.mask = true` with a one-off `--set
crun.mask=false`. S5, at the work's end, on the final tree: gofmt, vet, `go test
./...`, and `make generated-clean`; all 18 suites on a lab build;
`scripts/verify-release.sh` whole in a copy of the tree, its tests under
`-race`, its suites, its package with `check-deb.sh`, and the container test
(`sysutil-smoke-test.sh`, edited in S3 and not run since) among them, then
`verify-shipped.sh` on the copy's build, the copy the final tree but for the
ROADMAP's order and these two paragraphs; and `s5-docs-lab.sh`, whose output
OPERATIONS' list of jobs and audit trail and COLLECTION's mask quote.
`scripts/device-qualification.sh`, edited in S3, needs a real device and was not
run. A display template naming a removed placeholder is refused at load:

```text
$ karvi --set 'display.collection.footer=! <replaced> <kept>' config validate
display_placeholder_unsupported: unsupported display placeholder <replaced> for display.collection.footer at --set[1]
```

**Closed.** The ROADMAP's Later item on the audit trail is gone, its first part
built here. On the operator's word, the review tool is Next item 1,
`karvi-audit`, its design next, and the release after it; unique job IDs is item
2, and shorter output strings item 3, holding the messages and the prose chapter
63's words reach, the list reviewed after the release; the tests' events out of
the host's journal is a Later item. Audit schema 2, command record 4, job
manifest and summary 5, scoreboard 4, plan report 3, execution plan 14, and
registry 31 are the next release's, the verifiers pinning each since its
section, and the CHANGELOG's `Unreleased` block names them. The evidence is kept
beside the tree (`release-design-evidence/audit-names-2026-10-17`: the trail's
reading, oxidized's rules at `2cac3f7`, each list's design checks, each
section's lab scripts and their output, patches, and suite logs, and S5's lab,
its suites' log, and the verifiers' logs).

## 64. `karvi-audit`, the audit trail as a table (2026-10-17)

The ROADMAP's Next item 1, opened on the operator's word: a fourth executable,
like `karvi-prune`, that reads the audit trail by running `journalctl -o json`
and shows it as a table, its shape and its options agreed in chapter 63's
"Found, for later".

**The evidence.** A lab build of the tree at `7ffa2ec` made 26 events in one
window (`c0-lab.sh`): a `cmd`; a run of two devices, a masked statement and a
long one among its three, `dead-iosxe` unreachable; a crun with its hook; an
exercise; a cancelled run; a login; and a `cmd` by `netops.test` under `sudo -n
-u` from the `netops` login. The daemon's log reaches journald under the same
identifier: 23 of the 30 days' entries under `SYSLOG_IDENTIFIER=karvi` carry no
`MESSAGE_ID`, each a line like `time=… level=INFO msg=request …`, so the
reading matches the audit's `MESSAGE_ID`, `9cb838d10f074d8a928e9f7c2f98450a`,
too. The host's trail is large: 359,728 events in 30 days, the tests' and the
suites' among them, which `journalctl -o json --output-fields=KARVI_AUDIT_JSON`
read in 16 seconds, 552 MB through its pipe, and which a Go reader holding each
event's eight cells kept in 157 MB after 18 seconds (`c0-rows.go`). The lab, the
events, and the layouts are kept beside the tree
(`release-design-evidence/karvi-audit-2026-10-17`).

**What it gains.** An operator, or whoever reviews the operators, reads the
trail as a table: what was run, by whom, at which device, in which job, and how
it ended, without journalctl's field names, and follows it on a NOC shift.

**What it waits on.** Nothing: every event is written today. On a host where
the tests run, the table shows the tests' events as work done (the ROADMAP's
Later item).

**Its issues, one at a time:** the widths; a terminal narrower than the
columns; the operator under `sudo`; the colours; the run, journalctl missing or
refused, nothing matched, an event it cannot read, and the exit statuses.

**Issues 1 and 2, the layout, agreed.** The rule. No TIME column. The columns, at fixed
widths with one space between them: JOB-ID 16 (a job's or a login's ID),
OPERATOR 18, MODE 5 (the event's kind: `cmd`, `run`, `crun`, or `login`), EVENT
7, OUTCOME 16, DEVICE 20, then COMMAND. A cell longer than its column is cut
with `…`. At a terminal the line is cut with `…` so that at least one cell stays
free at its right edge: COMMAND may be cut, or not shown at all; to a pipe or a
file nothing cuts the line, and COMMAND is whole. OPERATOR and DEVICE, heading
and cells, are centred in their columns, an odd cell to the right, while the
width holds the column whole, and at the column's left when the width cuts into
it. The cell after DEVICE is kept for the line's `…`, so DEVICE is whole from 89
columns. The `c3-mockup.py` script's layout of four of the lab's events at 100
columns, not karvi's output:

```text
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                 DEVICE        COMMAND
261017-143817-00       netops       cmd   command success               fake-iosxe      show versi…
261017-143818-00       netops       run   command connection_error      dead-iosxe      show clock
261017-143825-00       netops       login start                         fake-iosxe
261017-143828-00 netops.test(netop… cmd   command device_error          fake-iosxe      show ip in…
```

The same four at 80 columns, DEVICE at its left:

```text
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME          DEVICE     …
261017-143817-00       netops       cmd   command success          fake-iosxe …
261017-143818-00       netops       run   command connection_error dead-iosxe …
261017-143825-00       netops       login start                    fake-iosxe
261017-143828-00 netops.test(netop… cmd   command device_error     fake-iosxe …
```

*Why:* the job ID holds the job's start to the second (`261017-143817-00`), and
a login's its own; one rule for every mode, a table read whole or followed
under `-f`, its first line at once and its memory flat, which widths measured
over the rows cannot give (the 30 days' 359,728 rows held before the first
line, and under `-f` rows not yet read); OUTCOME at 16 holds 9 of a command's
17 words, `device_error` and `connection_error` among them, and tells
`not_attempted_prior_command_failure` from `not_attempted_session_init_failure`
(`not_attempted_p…`, `not_attempted_s…`); centred cells read as a column, and a
column the width cuts keeps its names whole at its left (`fake-iosxe` at 80
columns, which centred would be cut). *Not taken:* TIME (`2026-10-17
14:38:17`, 19 cells, watch's form); widths measured over every row read, as
`job list`'s (`c0-mockup.out`); fixed widths with a longer cell whole, pushing
the rest of its row (`c0-mockup-fixed.out`, three of the 26 rows out of line);
the heading KIND; two cells between columns, as `job list`'s; OUTCOME at 10 (3
of the 17 words, both `not_attempted` words `not_attem…`).

**Issue 3, the operator under `sudo`, agreed.** The rule. OPERATOR shows the
event's operator, the account the job or the login ran as, or
`OPERATOR/LOGINUSER` when the event names a login user, the person behind
`sudo` (chapter 63, issue 5). A pair longer than its 18 cells keeps
`/LOGINUSER` whole and cuts the operator's part with `…`; a login user too long
for that is cut at the pair's end; the layouts of issues 1 and 2 show the pair
as it stood before this issue. `-o NAME` matches either name, as agreed.
The `c5-operator.py` script's layout of the cell, centred, for the lab's two
operators and three illustrative pairs, not karvi's output:

```text
operator, loginuser          |     OPERATOR     |
netops, -                    |      netops      |
netops.test, netops          |netops.test/netops|
noc, jsmith                  |    noc/jsmith    |
svc-karvi, jsmith            | svc-karvi/jsmith |
svc-karvi-collector, jsmith  |svc-karvi-…/jsmith|
```

*Why:* on a jump box where operators `sudo` to a shared or role account, the
shared name alone hides the person, whom a review looks for, so the person's
name is the part kept whole; one cell, one character between the names, so that
the lab's `netops.test/netops` fits its 18. *Not taken:* `OPERATOR(LOGINUSER)`
(a cell more, the lab's pair cut at 19); the pair cut at its end (the person cut
first, `netops.test(netop…`); the operator alone (the person hidden); a column
of its own (the width issue 1 spends).

**Issue 4, the colours, agreed.** The rule. The headings in the label role
(blue in the dark theme), OPERATOR's cells in the accent role (cyan), DEVICE's
in the target role (yellow, bold), and OUTCOME's by the word: the success role
(green) for `success`, `complete`, and `exercise`; the warning role (orange,
bold) for work not done or cut short, `cancel`, `halt`, `incomplete`, and a
command's `not_attempted_*`, `not_started_*`, and `incomplete_*`; the error role
(red) for every other word, `error`, `fail`, and a command's failures
(`device_error`, `connection_error`, `authentication_error`, `timeout`, …). The
rest plain. `karvi-audit` reads no configuration, as `karvi-prune`: the dark
theme's roles, the colour written to a terminal and to a pipe, never into a
file; `-nocolor` and `NO_COLOR` turn it off. The `c7-colour.py` script wrote the
lab's 26 events at 132 columns in karvi's codes (`c7-colour.ansi`); two of its
rows, the codes shown by `cat -v`, not karvi's output:

```text
261017-143828-00 ^[[36mnetops.test/netops^[[0m cmd   start
261017-143828-00 ^[[36mnetops.test/netops^[[0m cmd   command ^[[31mdevice_error^[[0m          ^[[1;33mfake-iosxe^[[0m      show ip interface brief
```

*Why:* the roles and the words' colours are `watch`'s and `job list`'s
(`complete` and `exercise` green, `cancel` and `halt` orange, `error` red); a
statement not sent is not the failure, which a row before it in the same job
carries in red; the operator in the accent reads apart from the device; a
reader of the trail pages it (`karvi-audit | less -R`), so a pipe keeps the
colour, and a file never holds it (chapter 56, issue 19). *Not taken:* the
colour at a terminal alone (`display.color = auto`'s rule, the pager plain);
`not_attempted_*` red (one failure shown as many); OPERATOR plain; the
configuration's `display.*` read (the fourth executable reads none, as
`karvi-prune`).

**Issue 5, the run, agreed.** The rule. `karvi-audit` runs `journalctl
--no-pager -o json --output-fields=KARVI_AUDIT_JSON SYSLOG_IDENTIFIER=karvi
MESSAGE_ID=9cb838d10f074d8a928e9f7c2f98450a` with the matches, `-S`, `-U`, and
`-g` passed as given and `-n` a Go integer. It refuses its own options alone:
an unknown option, a positional argument, or an `-n` that is not a number, in
few words with the help, exit 2, as `karvi-prune`. A value journalctl refuses, a
time, a pattern, or `-r` with `-f`, is journalctl's: its message on standard
error as it wrote it, exit 1. journalctl missing is `karvi-audit: journalctl
not found` in red, exit 1. Not following, the heading is printed with the first
row, and when journalctl returned no entry, `karvi-audit: no matches` goes to
standard error in orange, with no heading, exit 0; following, the heading
first, then each row as it comes. An entry with no `KARVI_AUDIT_JSON`, JSON
that does not decode, or an audit schema other than 2 has no row: at the end,
one line on standard error in orange counts them (`karvi-audit: N events not
shown: not audit schema 2`), a follow ended by Ctrl-C included, and when every
entry was such, that line alone. The exit is 0 when journalctl ended 0, a follow
ended by Ctrl-C or by its reader's closing included; 1 when journalctl is
missing or ends otherwise; 2 for a usage error. A reader that quits (`less`,
`head`) ends it quietly, under `-f` without waiting for the next event, as
journalctl's own follow ends. The `c8-run.sh` script's report of journalctl in
four of the cases, not karvi's output:

```text
$ journalctl SYSLOG_IDENTIFIER=karvi MESSAGE_ID=9cb8… -o json --since=yesterdayx
(script) exit 1, stdout 0 lines
    Failed to parse timestamp: yesterdayx
$ journalctl SYSLOG_IDENTIFIER=karvi MESSAGE_ID=9cb8… -o json --reverse --follow -n 1
(script) exit 1, stdout 0 lines
    Please specify either --reverse or --follow, not both.
$ journalctl SYSLOG_IDENTIFIER=karvi MESSAGE_ID=9cb8… -o json -f -n 1, SIGINT after a second
(script) exit 0
(script) the trail's events by audit schema, and those with no KARVI_AUDIT_JSON
    schema_version: {1: 344592, 2: 15123, 7: 1}
    no KARVI_AUDIT_JSON, by executable: {'?': 12}
```

Nothing matched, journalctl ended 0 and wrote nothing under `-o json`; a job's
trail by its ID as the pattern (`-g 261017-143818-00`) gave its 8 events; and
`netops.test`, a member of neither `adm` nor `systemd-journal`, read its own
events with no hint. *Why:* journalctl already judges its values and says why in
one line, so whose refusal is whose has one rule; a heading with no row reads as
a table whose rows were lost, and a message on standard output would be a row to
a script reading the pipe; the program's name before the message, as the count
line's and `karvi-prune`'s, says which program spoke on a shared standard error;
on a host upgraded from v0.31.1 the journal keeps schema 1's events (this
host's 344,592), which a window can match alone, so "no matches" would be false
there. *Not taken:* `karvi-audit` refusing `-r` with `-f` itself; the heading
alone for nothing matched; `(no matches)`; the message on standard output; a row
for an event it cannot read (the old schema's rows in the new table); a warning
per such event (this host's 344,605 lines); exit 1 for nothing matched (grep's;
journalctl's 0 kept).

**The build, in sections, each committed on the operator's word.** S1 the
command line that `karvi-prune` and `karvi-audit` share, out of
`internal/prune`: the synopsis, the help, the tab completion, and the man page's
regions from one definition of each executable's flags, `karvi-prune`'s text
byte for byte; S2 `karvi-audit` itself, its options, journalctl's invocation and
matches, the rows, the layout, the colours, and the run (issues 1 to 5), with
its tests; S3 the fourth executable beside the other three, in the build, the
package, the install script, the verifiers, the man pages, the tab completion,
and a suite; S4 the closing documents and the full battery.

**Agreed while building S2: a follow's heading, and a statement's control
characters.** The rule. Under `-f` the heading comes with the first row, or once
journalctl has run half a second without ending, so that journalctl's refusal
of a value, which it says at its start, stands alone, as it does without `-f`;
issue 5's "following, the heading first" so amended. A statement's control
characters, a tab, a newline, an escape, are written in COMMAND as Go writes
them in a quoted string (`\t`, `\n`, `\x1b`), so that a row stays one line and
its width is its cells. Before the change, `-r -f` wrote the heading to
standard output and then journalctl's refusal. The S2 lab after it
(`s2-lab.sh`, `s2-follow-empty.out`): a `$ ` line the command run, a
`(script)` line the script's own report, and an indented line `karvi-audit`'s
output:

```text
$ karvi-audit -r -f
(script) exit 1, 0 lines out, 1 err
    Please specify either --reverse or --follow, not both.
$ karvi-audit -f -S yesterdayx
(script) exit 1, 0 lines out, 1 err
    Failed to parse timestamp: yesterdayx
$ karvi-audit --nocolor -f -d nosuch, Ctrl-C after 1 s
(script) after 0.3 s: 0 lines
(script) after 1 s: 1 lines
(script) exit 0, standard error 0 bytes
```

*Why:* a heading over a refusal reads as a table cut short; journalctl refuses
at its start, well inside the half second; an empty follow still shows that it
waits. A newline in a statement would start a row with no columns, and a tab or
an escape moves the cells after it. *Not taken:* the heading with the first row
under `-f` too (an empty follow blank until an event); `karvi-audit` refusing
`-r` with `-f` itself (issue 5's not taken, and journalctl's other refusals
under `-f` would still follow the heading); the control characters removed, or
replaced by a space (the statement as sent no longer shown).

**Found while building S2.**

- Ctrl-C reaches journalctl twice, from the terminal and passed on by the
  reader, and the second can end it by the signal before its own handler ends
  it 0: the S2 lab's first follow ended by Ctrl-C exited 1. The reader takes a
  journalctl ended by a signal it got too as the run's end, exit 0.
- The tree's check on uncoded errors (`TestUncodedErrorsAreDetails`) refused
  `--lines`'s own refusal of a word; it says the flag package's words, as
  `karvi-prune --days x` does (`invalid value "x" for flag -n: parse error`),
  and is listed among the details the check allows.
- `-o` matches a name whole, with its case, as journald matches a field:
  `-o NETOPS.TEST` matched none of the lab's events; `-d` alone is lowercased,
  as a device's canonical name is.

**Agreed while building S3: the suite on a host without journald.** The rule.
The audit suite reads the jobs' events back from the host's journal, the first
suite to read journald. With journald, its socket
`/run/systemd/journal/socket` and `journalctl`, every row runs: the jobs run
under `audit.journald-required = true`, so a journal that takes no event fails
karvi itself, and an event not read back within ten seconds fails the suite.
Without journald, the reader's own refusals, its help, and `journalctl not
found` still run, then one line says that the journal's rows are skipped and
why, and the suite passes, as the canary and v0100 suites skip their ICMP rows
on a host without an ICMP method. A copy of the suite whose socket path names
none (`skip.sh`), then the suite itself, on a lab build of the tree with S3's
changes: a `$ ` line the command run, a `(script)` line this report's own, the
rest the suite's output:

```text
$ sh skip.sh
audit smoke: j1-j9 SKIP: no journald on this host (/run/systemd/journal/socket, journalctl)
audit smoke: ok
(script) exit 0
$ KARVI=/dev/shm/ka3/bin/karvi ./scripts/audit-smoke-test.sh
audit smoke: ok
(script) exit 0
```

*Why:* the suites run wherever the bundle is verified, a container without
systemd among them, and a row skipped with its reason is the list's rule for a
host that cannot hold it; the rows that need no journal still hold the reader's
own run. *Not taken:* the suite failing on a host without journald (the bundle
verifier failing there for the host, not for karvi); a fake `journalctl`
replaying recorded events (the reader's own tests do that; the suite is the
round trip through journald); the jobs under `journald-required = false` (a
journal that took no event would read as the reader's fault).

**Found while building S3.**

- A job ID names a job in its own output root alone: another suite running
  beside this one may start a job in the same second under the same ID, so the
  read by job ID looks for the run's six rows in order among what the pattern
  matched, not for those rows alone; unique job IDs (the ROADMAP's Next item 2)
  would make it exact. The run's read, `karvi-audit`'s output kept from the
  suite's work directory:

  ```text
  JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                 DEVICE        COMMAND
  261017-170821-00       netops       run   start
  261017-170821-00       netops       run   command success              up-6015c889      show clock
  261017-170821-00       netops       run   command success              up-6015c889      show version
  261017-170821-00       netops       run   command connection_error    dead-6015c889     show clock
  261017-170821-00       netops       run   command not_attempted_p…    dead-6015c889     show version
  261017-170821-00       netops       run   end     error
  ```

- The man page's SYNOPSIS spells a flag as the help does, by its one letter and
  with `...` after a repeatable one, and its OPTIONS gives both spellings (`-f,
  --follow`); `karvi-prune.8` comes out the same, byte for byte.
- The release tools' evidence step (`evidence-rest.sh`, outside the tree) names
  three executables to `go version -m`; the release step adds `karvi-audit`.

**Built.** In four sections, each committed on the operator's word. S1
`90a2e96`: `internal/flagspec`, the command line of an executable that parses
with Go's `flag` package, `karvi-prune`'s moved out of `internal/prune` into one
`flagspec.Spec` from which its synopsis, help, tab completion, and man page
regions come, byte for byte as before. S2 `4e54862` (issues 1 to 5):
`cmd/karvi-audit` and `internal/auditview`, its flags, journalctl's invocation
and matches, the rows, the layout, the colours, and the run;
`audit.Identifier`, `audit.MessageID`, and the `audit.Field*` names the writer
and the reader share; `osutil.IsPipe`; `flagspec`'s one-letter spellings,
repeatable flags, and `HelpStyle`. S3 `c0b1bfb`: the fourth executable beside
the other three in the Makefile, the Debian package (its install, man page in
section 1, and `lintian` override), `install.sh`, `build-deb.sh`,
`check-deb.sh`, `verify-shipped.sh`, and the container test; `tools/mangen`
writing a flag's one letter and `...` after a repeatable one, and
`packaging/man/karvi-audit.1`; the bash function registered for
`karvi-audit`; and `scripts/audit-smoke-test.sh` in the suites' third lane. S4,
the documents: the CHANGELOG's `Unreleased` block; OPERATIONS' "The audit
trail" read with `karvi-audit`, and its tab completion; DESIGN's four entries,
the reader, its run, its table, and its colours, and its entries on tab
completion, the help, `NO_COLOR`, and the man pages; ARCHITECTURE, README,
FILES, BUILD-HOWTO, BUILD-QUALIFICATION (the audit suite's gate),
DISPLAY-CONFIGURATION, and PRUNE; and the ROADMAP, its Next item 1 gone and
its Later item on the tests' journal events naming the audit suite. The tests:
`TestPlaceholder`, `TestHelpShapes`, and `TestWrap` (S1); `TestUsage`,
`TestSpec`, `TestArgs`, `TestDecode`, `TestLayout`, `TestColours`,
`TestOperatorCell`, `TestOutcomeRole`, `TestVisible`, `TestRun`, and
`TestShortSpellings` (S2); `TestSpecRegions`, and `TestSetupTab` and
`TestPageTable` widened (S3).

**Executed.** S1 passed gofmt, vet, `go test ./...`, and `make
generated-clean`, `karvi-prune`'s help, synopsis, and man page the same bytes,
and the completion suite on a lab build. S2 passed the same, `-race` on
`internal/auditview` and the command, and its lab scripts on a lab build
against this host's journal (`s2-lab.sh`, `s2-follow-empty.sh`): the lab's 26
events read by operator, device, pattern, newest first, and count; the colours
through a pipe, none into a file or under `NO_COLOR`; `netops.test`'s own
reading under `sudo -n -u`; issue 5's cases; and a follow ended by Ctrl-C and by
its reader's closing, leaving no `journalctl`. S3 passed gofmt, vet, `go test
./...`, and `make generated-clean`; the audit and completion suites on a lab
build, the audit suite failing when its expected layout was changed and passing
its skip with the socket path naming none; `s3-lab.sh`, whose output the man
page and OPERATIONS quote; and a package built in a copy of the tree, checked
by `check-deb.sh` with `lintian`, the copy's `verify-shipped.sh`, and the
container test (`sysutil-smoke-test.sh`, `install.sh` placing the five
executables). S4, at the work's end, on the final tree: gofmt, vet, `go test
./...` (72 packages), and `make generated-clean`; all 19 suites on a lab build
(`run_suites`, `KARVI` the lab build, 202 seconds), the host's shared places
unchanged; `scripts/verify-release.sh` whole in a copy of the tree without
`.git` (483 seconds), its tests under `-race`, its suites, its package with
`check-deb.sh`, and the container test among them, then `verify-shipped.sh` on
the copy's build, the copy the final tree but for these two paragraphs. None
left a `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, karvi
process, or container.

**Closed.** The ROADMAP's Next item 1 is gone, built here: unique job IDs is
item 1, the audit suite's read by job ID exact once it is built, and shorter
output strings item 2; the tests' events out of the host's journal stays a Later
item, the audit suite, whose subject is the journal, among its questions. The
next release, its number the operator's, carries `karvi-audit` beside the
schemas chapter 63 moved; its step adds the fourth executable where the release
lists the executables, the manifest, `CHECKSUMS.sha256`, and the release tools'
`go version -m` line. The evidence is kept beside the tree
(`release-design-evidence/karvi-audit-2026-10-17`: the mock-ups and their
events, issue 5's runs, each section's patch and lab scripts with their
output, and S4's test, suite, and verifier logs).

## 65. The release 0.32.0 (2026-10-17)

The eleventh public release, 0.32.0, on the operator's word and number,
carrying [chapter 63](#63-the-audit-trails-names-and-fields-2026-10-17) (the
audit trail's names, fields, and line; the statements in place of their
digests; the mask; the present-tense words; the collection's `replace` and
`keep`) and [chapter 64](#64-karvi-audit-the-audit-trail-as-a-table-2026-10-17)
(`karvi-audit`, the fourth executable). Seven counters move: the registry 30 to
31, the execution plan 13 to 14, the command record 3 to 4, the job manifest and
summary 4 to 5, the plan report 2 to 3, the scoreboard 3 to 4, and the audit 1
to 2. The daemon IPC schema stays 12, so there is no lifecycle replay and the
compatibility example is the drain, beside the released 0.31.1 daemon. The
sequence is [chapter 62](#62-the-releases-0310-and-0311-2026-10-16)'s, the
baseline's rule already met: `dev` held its `## Unreleased` block since chapter
63's closing section.

**What it gains.** A site has the audit trail chapters 63 and 64 made, and
`karvi-audit` to read it, from a published, checksummed bundle and package, with
the documents on GitHub Pages at the release: an operator's 0.31.1 daemon is
drained by the first submission after the upgrade, and OPERATIONS' upgrade
examples are this release's own output.

**Before the number.** The tree and the release tools were archived first
(`~/karvi/backup/archive-2026-10-17-2`: a mirror at `9b9b12f` and the six tools
as they were). One tool changed, for the fourth executable:
`evidence-rest.sh`'s `go version -m` line names `bin/karvi-audit-linux-amd64`
beside the other three. `common.sh`'s prior stays empty. The verifiers already
pinned the moved counters, since chapter 63's sections; the number alone
changed in them.

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.32.0 - 2026-10-17` under a
lead paragraph: the seven counters that moved, the rest 0.31.1's, `karvi-audit`
the fourth executable, the module graph 0.31.1's, and what a site changes (a
parser of the audit file, the journal, or the syslog it forwards; a script
reading the past-tense words or `replaced` and `kept`; a display template naming
`<replaced>` or `<kept>`; a hook reading `KARVI_CRUN_REPLACED` or
`KARVI_CRUN_KEPT`; a host holding the tab completion file from before).
`CHECKSUMS.sha256` has four lines.

**Where the release lists the executables.** `release/BUILD-RESULT.md`'s table
has `karvi-audit`'s row, its package line four executables, its suites nineteen
with the audit suite, and its build identity the audit counter, which it had
not listed; `release/release-manifest.json` has `karvi-audit-linux-amd64`
beside the others, with the counters; `release/DOWNLOADS.md` names four
executables in the package; `release/evidence/go-version-m.txt` the four. The
package, the bundle, `install.sh`, and the verifiers had the executable since
chapter 64's S3.

**The sequence, as run**, from the archive at 22:08 to the published check at
22:37 (UTC; 18:08 to 18:37, EDT), the artifacts passing at their first run:

- 22:08:43, the tree and the tools archived: a mirror at `9b9b12f` and the six
  tools.
- 22:08:57 to 22:17:31, the baseline on a clean clone of `dev` at `9b9b12f`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 22:17:43 to 22:18:17, the release-identity build, the compatibility example,
  and 1/3: `ba663d7`; the build `hyA17Kpg085-04k7Q6FO`; the v0.31.1 daemon
  drained idle, refusing busy.
- To 22:20:22, the core evidence: 1,069 named tests across 92 packages, vet 0,
  both socket lengths exit 0.
- 22:21:01, the documents: `436a9e7` (2/3), `release/` from the v0.31.1
  pattern, OPERATIONS' examples the release's own.
- 22:21:13 to 22:29:11, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the nineteen suites, the package, and its
  container test, the checksums unchanged by its rebuild; the replay skipped.
- 22:29:42, 3/3, the tag, `main`: `2737d35`, `karvi-v0.32.0`, `main`
  fast-forwarded from `1d33706`.
- 22:29:49 to 22:35:26, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive, the audit suite among its suites; the
  package reproducible and checked against the extraction; 39,601,440 and
  6,444,864 bytes.
- 22:35:37 to 22:35:49, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the four installed executables `CHECKSUMS.sha256`'s;
  `karvi-audit --help` exit 0; `karvi-sysutil` and the template unit in place;
  22 files under `/usr/share/karvi`, as 0.31.1.
- 22:36 to 22:37:10, the push, the site, the GitHub release: `dev`, `main`, and
  the tag pushed; `pages.sh` pushed the release's site (`ce56f2c`), built, its
  52 files 200 and its footer `karvi-v0.32.0`; release `karvi-v0.32.0` with the
  five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.31.1 build=1m0vuMSWJ08PWlb3CIEZ
daemon started socket=/dev/shm/r320/compat/base/socket/d.sock
pid 2069378 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build 1m0vuMSWJ08PWlb3CIEZ 0.31.1
  client build hyA17Kpg085-04k7Q6FO 0.32.0
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 2069561 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest --jq '"latest: \(.tag_name) draft=\(.draft) prerelease=\(.prerelease) assets=\(.assets|length)"'
latest: karvi-v0.32.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.32.0-artifacts.sha256    # the assets downloaded back
karvi-v0.32.0-source-linux-amd64.tar.gz: OK
karvi_0.32.0_amd64.deb: OK
```

**Found on the way.** The code moved the bytes: `karvi` is 40,960 bytes larger,
`karvi-prune` 4,096, `karvi-askpass` the same size with other bytes, and
`karvi-audit` is 3,940,512; the bundle is 1,723,718 bytes larger and the package
454,146. The default configuration gains `crun.mask` and the `masks` key's
comment, and its collection footer and the ping gate's words take the present
tense. 0.31.1's artifact index named the diff `karvi-v0.31.1..karvi-v0.31.1`,
its own tag twice; this release's names `karvi-v0.31.1..karvi-v0.32.0`. In the
throwaway container `man karvi-audit` has no page: the package holds
`/usr/share/man/man1/karvi-audit.1.gz` (`dpkg-deb -c`), and the image's
`/etc/dpkg/dpkg.cfg.d/excludes` drops every man page at install
(`path-exclude=/usr/share/man/*`), as it does karvi's others; `check-deb.sh`
names no man page, the package taking them from `packaging/man` by glob. The
evidence is kept beside the tree (`release-design-evidence/v0320-*`).

## 66. One-letter command words, and `karvi-audit`'s DEVICE at 30 (2026-10-18)

Two changes on the operator's word after the release 0.32.0
([chapter 65](#65-the-release-0320-2026-10-17)), each its own commit: the
command words `c`, `r`, `l`, and `s`, and `karvi-audit`'s DEVICE column at 30
cells.

**Issue 1, the one-letter command words.** The operator's word: "add aliases for
karvi action words, c for command mode, r for run mode, l for login", then "add
s as alias for action word stream".

**What it gains.** One letter for each of the four words an operator types most.
The released 0.32.0 refused `c` (`command`, `config`, `crun`) and `s` (`setup`,
`stream`) as ambiguous; `r` and `l` reached `run` and `login` as prefixes alone,
so a word added later beginning with either letter would have made it
ambiguous. It waits on nothing: the parser's word rule matches a full name or
an alias exactly before any prefix, as it does `cmd` and `-`, so each letter is
one alias in the table.

**The rule, agreed.** `c`, `r`, `l`, and `s` are aliases of `command`, `run`,
`login`, and `stream`, matched exactly as `cmd` and `-` are; every other prefix
resolves as before, `co` still ambiguous (`command`, `config`) and the only
ambiguous one left among the top-level words, `cr` still `crun`, `se` still
`setup`, `st` still `stream`. The `-c` option is unchanged: `--cmd` after the
command word, `--config` before it. The help and `karvi(1)` list the letters
beside `cmd` and `-`, and stream's usage names `karvi s`; tab completion offers
the full words alone, abbreviation reaching the rest as before, and completes a
device after `c`. The parser hands on the canonical word, so a job's kind stays
`cmd`, `run`, or `crun` and no record, audit event, or display names a letter.

**Executed.** The released 0.32.0 beside a lab build of `397ddea` with the
change, against the fake IOS XE device built from the tree on 127.0.0.1:2231,
`d1` in a one-row inventory. Each karvi call carries the lab's places (`--set`
for the base, `sharedroot = "none"`, the spool, the temporary directory, the
trust store, the capacity root, the scoreboards, `audit.file`) and `--config`
naming the inventory, left out below. The released 0.32.0:

```text
$ karvi c d1 show version; echo exit=$?
cli_command_ambiguous: "c" is ambiguous: command, config, crun
exit=4
$ karvi r --no-daemon --transport native --t d1 show version; echo exit=$?
! ssh accepted new host-key d1 (ED25519)
! d1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
Cisco IOS XE Software, Version 17.09.04a
fake-iosxe uptime is 1 day
! exit=0 elapsed=618ms artifacts=/dev/shm/kal/w/base/jobs/261017/261017-225453-00
exit=0
$ karvi l --help | sed -n 1,3p
Usage:
  karvi login [options] DEVICE
$ karvi s </dev/null; echo exit=$?
cli_command_ambiguous: "s" is ambiguous: setup, stream
exit=4
```

The change's build:

```text
$ karvi --help | sed -n '/^Commands:/,/^  stream/p'
Commands:
  login, l                       Open one interactive SSH session
  command, cmd, c                Run commands on one device
  run, r                         Run commands against an explicit scope
  crun                           Collect commands from a scope into one file per device
  stream, s, -                   Read a run line by line from standard input
$ karvi c --transport native d1 show version; echo exit=$?
! d1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
Cisco IOS XE Software, Version 17.09.04a
fake-iosxe uptime is 1 day
! exit=0 elapsed=615ms artifacts=/dev/shm/kal/w/base/jobs/261017/261017-225454-00
exit=0
$ karvi r --no-daemon --transport native --t d1 show version; echo exit=$?
! d1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
Cisco IOS XE Software, Version 17.09.04a
fake-iosxe uptime is 1 day
! exit=0 elapsed=617ms artifacts=/dev/shm/kal/w/base/jobs/261017/261017-225455-00
exit=0
$ karvi l --help | sed -n 1,3p
Usage:
  karvi login [options] DEVICE
$ printf '%b' '--no-daemon\n--transport native\n--t d1\nshow version\n--go\n' | karvi s; echo exit=$?
! d1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
Cisco IOS XE Software, Version 17.09.04a
fake-iosxe uptime is 1 day
! exit=0 elapsed=614ms artifacts=/dev/shm/kal/w/base/jobs/261017/261017-225455-01
exit=0
$ karvi co d1 show version; echo exit=$?
cli_command_ambiguous: "co" is ambiguous: command, config
exit=4
$ karvi cr --help | sed -n 1,3p
Usage:
  karvi crun [target inputs] [options]
$ karvi se --help | sed -n 1,3p
Usage:
  sudo karvi setup shared [--group NAME] [--mode 2770|2775]
$ karvi job list
  JOB-ID            TIME      STATUS      OPERATOR  MODE    DONE   FAIL  TARGET
  261017-225455-01  0m01s     complete    netops    run     1/1       0  d1
  261017-225455-00  0m01s     complete    netops    run     1/1       0  d1
  261017-225454-00  0m01s     complete    netops    cmd     1/1       0  d1
  261017-225453-00  0m01s     complete    netops    run     1/1       0  d1
```

A login is shown by its help alone, since it needs a terminal; its parse is the
tests'. The four jobs are the released `r`, then the change's `c`, `r`, and `s`:
`cmd` and `run`, never a letter. No `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`,
`/dev/shm/karvi`, or `~/.local/share/karvi` was left.

**Found on the way.** Four tests had pinned the words as they were and now hold
the letters: `TestCrunWordParses`, `c` command's alias and never `crun`;
`TestParseEveryCode`, `co` the ambiguous word; `TestCompleteCases`, `co` the
ambiguous word and a device completed after `c`; `TestHelpStyleDecision`, the
list's `login, l` and stream's usage. `TestParseAliases` gains the letters, `-c
site.toml c router01 -c "show clock"` among them (the configuration before the
word, the command after it), and `se tab`; `TestParseEveryPrefixOfEveryWord`
reaches every prefix of the four by construction.

**Not taken.** `r` and `l` left as prefixes: they worked, until a word beginning
with their letter is added. The letters offered by tab completion: the list
stays the full words, as it does for `cmd` and `-`.

**Issue 2, `karvi-audit`'s DEVICE at 30.** The operator's word: DEVICE at 30
characters, so that `karvi-audit` displays the extended hostnames of switches,
routers, and servers.

**What it gains.** A canonical name of up to 30 characters whole in DEVICE,
where [chapter 64](#64-karvi-audit-the-audit-trail-as-a-table-2026-10-17)'s 20
cut the extended hostnames. It waits on nothing: the widths are one list, and
chapter 64's rules (a longer cell cut with `…`, centred while the width holds
the column whole, at its left when the width cuts into it) take any width.

**The rule, agreed.** DEVICE is 30 cells; every other column and rule is chapter
64's. COMMAND begins at the 99th cell, from the 89th; at a terminal DEVICE is
whole and centred from 99 columns (89 before) and at its column's left below
that; a name longer than 30 is cut to 29 and `…`. To a pipe the lines move with
it, so a script that reads the table by position follows.

**Executed.** The read of OPERATIONS' example, chapter 64's lab job
`261017-171016-00` still in the host's journal, by both builds, the window
written with its date since `-S 17:10` now names today. The released 0.32.0:

```text
$ karvi-audit --nocolor -S '2026-10-17 17:10' -g 261017-171016-00
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                 DEVICE        COMMAND
261017-171016-00       netops       run   start
261017-171016-00       netops       run   command success               fake-iosxe      show clock
261017-171016-00       netops       run   command connection_error      dead-iosxe      show clock
261017-171016-00       netops       run   end     error
```

The change's build:

```text
$ karvi-audit --nocolor -S '2026-10-17 17:10' -g 261017-171016-00
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261017-171016-00       netops       run   start
261017-171016-00       netops       run   command success                    fake-iosxe           show clock
261017-171016-00       netops       run   command connection_error           dead-iosxe           show clock
261017-171016-00       netops       run   end     error
```

`TestLayout` pins the lines at a pipe and at 110, 99, 98, and 80 columns: at
110 COMMAND cut with one cell free, at 99 DEVICE still centred with the line's
`…` in the cell after it, at 98 and 80 DEVICE at its left. Its lines were
checked against a rendering of the rule written apart from the code
(`layout-oracle.py`), the same at every width. `TestDeviceWidth` holds a name
of 30 characters whole and one of 31 cut, and `TestColours` the row's codes at
the new padding.

**Found on the way.** The audit suite lays out its expected table with its own
copy of the widths in awk, which moves with the code's. OPERATIONS' example and
`karvi-audit(1)`'s rows are the change's read above.

**Not taken.** DEVICE at 20, which cut them. Widths measured over the rows,
chapter 64's not-taken alternative, stands: a followed trail stays in line only
at fixed widths.

**Built.** In two commits on the operator's word. Issue 1 `0665f13`: the four
aliases in `internal/cli`'s table, the help's list and stream's usage,
`karvi(1)` and `karvi-stream(1)` generated from them, README, OPERATIONS,
ARCHITECTURE, and DESIGN's stream entry, the CHANGELOG's `Unreleased` block
opened, and the tests above. Issue 2: DEVICE's width in `internal/auditview`,
the audit suite's awk, `karvi-audit(1)`'s DEVICE line and its rows, OPERATIONS'
example, DESIGN's table entry with its reason and DEVICE at 20 not taken, the
CHANGELOG's second entry, and `TestLayout`, `TestColours`, and
`TestDeviceWidth`.

**Executed.** Issue 1 passed gofmt, vet, `go test ./...`, and `make
generated-clean` on its own tree, and its lab (`aliases-lab.sh`). Issue 2
passed the same and the audit suite on a lab build. At the work's end, on the
final tree but for these paragraphs: gofmt, vet, `go test ./...` (72 packages),
and `make generated-clean`; all 19 suites on a lab build (`run_suites`, `KARVI`
the lab build, 200 seconds). None left a `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, or karvi process.

**Closed.** The ROADMAP is unchanged: Next 1 unique job IDs, 2 shorter output
strings. The next release, its number the operator's, carries both in its
`Unreleased` block. The evidence is kept beside the tree
(`release-design-evidence/command-word-aliases-2026-10-17`,
`audit-device-30-2026-10-18`, and `chapter66-battery-2026-10-18`: the lab
scripts with their output, the layout oracle, the patches, and the test and
suite logs).

## 67. The release 0.32.1 (2026-10-18)

The twelfth public release, 0.32.1, on the operator's word and number,
carrying [chapter
66](#66-one-letter-command-words-and-karvi-audits-device-at-30-2026-10-18): the
one-letter command words `c`, `r`, `l`, and `s`, and `karvi-audit`'s DEVICE at
30 cells. No counter moves, so it is a patch release on 0.32.0: the daemon IPC
schema stays 12, there is no lifecycle replay, and the compatibility example is
the drain, beside the released 0.32.0 daemon. The sequence is [chapter
65](#65-the-release-0320-2026-10-17)'s, the baseline's rule already met: `dev`
held its `## Unreleased` block since chapter 66's first commit.

**What it gains.** A site has the four letters and the wider DEVICE column from
a published, checksummed bundle and package, with the documents on GitHub Pages
at the release: an operator's 0.32.0 daemon is drained by the first submission
after the upgrade, and OPERATIONS' upgrade examples are this release's own
output.

**Before the number.** The tree and the release tools were archived first
(`~/karvi/backup/archive-2026-10-18`: a mirror at `a736944` and the six tools
as they were). No tool changed: `common.sh`'s prior stays empty, and
`evidence-rest.sh` already names the four executables.

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.32.1 - 2026-10-18` under a
lead paragraph: a patch release on 0.32.0, every counter 0.32.0's, the module
graph 0.32.0's, and a site changing only a script that reads `karvi-audit`'s
table by position. `CHECKSUMS.sha256` has its four lines from the
release-identity build.

**The sequence, as run**, from the archive at 04:56 to the published check at
05:23 (UTC; 00:56 to 01:23, EDT), every step passing at its first run:

- 04:56:17, the tree and the tools archived: a mirror at `a736944` and the six
  tools.
- 04:56:28 to 05:04:28, the baseline on a clean clone of `dev` at `a736944`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 05:04:47 to 05:05:24, the release-identity build, the compatibility example,
  and 1/3: `fac6af3`; the build `AVfLwnLJ5Ay5xcmJOSWS`; the v0.32.0 daemon
  drained idle, refusing busy.
- To 05:07:20, the core evidence: 1,070 named tests across 92 packages, vet 0,
  both socket lengths exit 0.
- 05:08:54, the documents: `520dba5` (2/3), `release/` from the v0.32.0
  pattern, OPERATIONS' examples the release's own.
- 05:09:01 to 05:16:22, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the nineteen suites, the package, and its
  container test, the checksums unchanged by its rebuild; the replay skipped.
- 05:16:45, 3/3, the tag, `main`: `e0e6d89`, `karvi-v0.32.1`, `main`
  fast-forwarded from `2737d35`.
- 05:16:50 to 05:21:59, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive; the package reproducible and checked
  against the extraction; 39,606,392 and 6,449,238 bytes.
- To 05:22:44, the package installed in a throwaway `ubuntu:26.04`: `apt
  install` exit 0; the four installed executables `CHECKSUMS.sha256`'s;
  `karvi-audit --help` exit 0; `karvi-sysutil` and the template unit in place;
  22 files under `/usr/share/karvi`, as 0.32.0.
- 05:22:44 to 05:23:30, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`13b94a3`), built,
  its 52 files 200 and its footer `karvi-v0.32.1`; release `karvi-v0.32.1` with
  the five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.32.0 build=hyA17Kpg085-04k7Q6FO
daemon started socket=/dev/shm/r321/compat/base/socket/d.sock
pid 2491319 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build hyA17Kpg085-04k7Q6FO 0.32.0
  client build AVfLwnLJ5Ay5xcmJOSWS 0.32.1
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 2491425 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest
latest: karvi-v0.32.1 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.32.1-artifacts.sha256    # the assets downloaded back
karvi-v0.32.1-source-linux-amd64.tar.gz: OK
karvi_0.32.1_amd64.deb: OK
```

**Found on the way.** The four executables are 0.32.0's sizes to the byte, with
other bytes; the bundle is 4,952 bytes larger and the package 4,374. The default
configuration and the module metadata of the four executables were regenerated
to 0.32.0's bytes, since no key and no module changed, so 3/3 carries eight
evidence files where 0.32.0's carried ten. The artifact index's diff range came
out `karvi-v0.32.1..karvi-v0.32.1` when the range was set before the version
was replaced across the file, the slip chapter 65 found in 0.31.1's; it was
caught by the check of the edited files before 2/3 and is
`karvi-v0.32.0..karvi-v0.32.1` in the release. In the throwaway container `man karvi-audit` has no page, as in
chapter 65: the package holds the fourteen pages under `/usr/share/man/man1`,
and the image drops every man page at install. The evidence is kept beside the
tree (`release-design-evidence/v0321-*`).

## 68. One activity ID for every activity (2026-10-18)

The operator's review of the ROADMAP's first item, unique job IDs, and the
build on the operator's word: every activity takes its ID by one method, so
that no two activities share one, the ID's form unchanged; and a `cmd` job's
`job_id` with it.

**The review.** The operator judged the risk low and acceptable: two
activities must start in one second, and outside shared mode, under `--nof`,
or as a login beside a job; a site concerned can enforce shared mode and tell
its staff to avoid `--nof`. The question was how to take it toward zero with a
light fix that keeps the date-and-time form, a central list of IDs in a
scratch or persistent folder the proposal to weigh. The code read first: a job
that writes files reserved its ID by creating its job directory exclusively
under its output root; a login by its scoreboard file, created exclusively;
`--nof`, a dry run, and a login under `watch.enabled = false` took `-00` with
nothing behind it. Shared mode puts every operator's job directories in one
folder, but left those, a job under `--of=PATH`, and a login each its own
sequence.

**What it gains.** One ID names one activity: `karvi-audit -g ID` and
`journalctl KARVI_JOB_ID=ID` find one job, a login's scoreboard is never
replaced by a job's, and two runs under `--nof` through one daemon in one
second both run, where the second was refused, the daemon's idempotency key
being the job ID. A `cmd` job's summary, records, and scoreboard name its ID
as `job_id`, which its summary held empty and its records and scoreboard left
out. It waits on nothing: the sequence loop and the exclusive create are the
job directory's and the login's scoreboard's already.

**The rule, agreed.** In simple terms: every activity claims its ID once, in
one shared folder, before anything else, and the claim is never handed back.

- Every activity (`cmd`, `run`, `crun`, each run of a `stream`, a dry run, an
  exercise, a login) claims its ID first by creating an empty file `<ID>.id`
  exclusively in the scoreboards folder: `-00` first, the next sequence when
  the name is taken.
- A job that writes files also makes its job directory under that ID; both
  names must be free, or the next sequence is tried.
- The folder is the scoreboards' chain, whatever `watch.enabled` says:
  `/dev/shm/karvi/scoreboards` in shared mode, one namespace for the host;
  else the operator's private `<basedir>/state/scoreboards`.
- An activity never removes its claim, since a claim released within its
  second would reopen the ID; each claim removes the operator's own claims of
  earlier days, the folder being sticky.
- No setting. A shared folder that cannot be used falls back to the private
  one with the one orange warning there is today; a claim that cannot be
  written stops the activity before anything runs,
  `activity_id_generation_failed` naming the path and the reason; a site that
  wants no fallback names the shared folder in `scoreboards` and locks the
  key, an explicit path being used or refused.
- The form stays `YYMMDD-HHMMSS-xx`; a job's `job_id` is its ID, a `cmd`'s as a
  `run`'s.

**Executed.** The released 0.32.1 beside a lab build of `ed4daa8` with the
change, against the fake IOS XE device built from the tree on
127.0.0.1:2231, each build with a work directory of its own, so neither
drains the other's daemon. Each pair of activities starts together 20 ms after
a second boundary (the lab's `ids-lab.sh`); a login runs under `script(1)`,
which gives it a terminal, and types `exit`, the fake then closing without an
exit status (exit 110, runbook row D15). Each karvi call carries the lab's
places, left out below. The released 0.32.1, a dry run beside a `cmd`, and
two runs under `--nof` through the daemon:

```text
$ karvi run --dry-run --no-daemon --transport native --t c-ae5454 show clock | sed -n 1p
dry-run 261018-123724-00
$ karvi command --transport native c-ae5454 show clock
! ssh accepted new host-key c-ae5454 (ED25519)
! c-ae5454 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=616ms artifacts=/dev/shm/k68/w/old/base/jobs/261018/261018-123724-00
$ karvi run --nof --transport native --t e-ae5454 show clock
! ssh accepted new host-key e-ae5454 (ED25519)
! e-ae5454 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=615ms artifacts=none
$ karvi run --nof --transport native --t e-ae5454 show clock
idempotency_conflict: daemon validation: key "261018-123728-00" was committed with plan e98548b7ec1ddb0aae6e13008dcda7f3ef8fe47b88b8ff509c8cfcf5a95c32d5, not 8c4eb31649788bbc5bf338ff943b9eba6388001e16b11a9ebf93858e7d77093f
exit=112
```

The audit trail of the two `cmd` jobs under `--nof` (device `b-ae5454`) and of
the login with the `cmd` 0.3 seconds after it (`d-ae5454`), each pair in one
second:

```text
$ karvi-audit --nocolor -S '2026-10-18 12:37:22' -d b-ae5454
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261018-123723-00       netops       cmd   command success                     b-ae5454            show clock
261018-123723-00       netops       cmd   command success                     b-ae5454            show clock
$ karvi-audit --nocolor -S '2026-10-18 12:37:22' -d d-ae5454
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261018-123725-00       netops       login start                               d-ae5454
261018-123725-00       netops       cmd   command success                     d-ae5454            show clock
261018-123725-00       netops       login end     error                       d-ae5454
```

The scoreboards folder (the lab's `ls`) holds one `261018-123725-00.json`,
the `cmd` job's, which replaced the login's; and each `cmd` job's
`summary.json` (the lab's `json_get` of `job_id` and `activity_id`):

```text
261018-123724-00: job_id="" activity_id="261018-123724-00"
261018-123725-00: job_id="" activity_id="261018-123725-00"
```

The change's build, the same calls:

```text
$ karvi run --dry-run --no-daemon --transport native --t c-ae5454 show clock | sed -n 1p
dry-run 261018-123732-01
$ karvi command --transport native c-ae5454 show clock
! ssh accepted new host-key c-ae5454 (ED25519)
! c-ae5454 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=619ms artifacts=/dev/shm/k68/w/new/base/jobs/261018/261018-123732-00
$ karvi-audit --nocolor -S '2026-10-18 12:37:30' -d b-ae5454
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261018-123731-00       netops       cmd   command success                     b-ae5454            show clock
261018-123731-01       netops       cmd   command success                     b-ae5454            show clock
$ karvi-audit --nocolor -S '2026-10-18 12:37:30' -d d-ae5454
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261018-123733-00       netops       login start                               d-ae5454
261018-123733-01       netops       cmd   command success                     d-ae5454            show clock
261018-123733-00       netops       login end     error                       d-ae5454
$ karvi-audit --nocolor -S '2026-10-18 12:37:30' -d e-ae5454
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261018-123736-00       netops       run   command success                     e-ae5454            show clock
261018-123736-01       netops       run   command success                     e-ae5454            show clock
```

Both runs under `--nof` through the daemon ran, exit 0. The summaries (the
lab's `json_get`):

```text
261018-123732-00: job_id="261018-123732-00" activity_id="261018-123732-00"
261018-123733-01: job_id="261018-123733-01" activity_id="261018-123733-01"
```

The scoreboards folder (the lab's `ls`) holds a claim for each of the eight
activities, `261018-123732-01.id` the dry run's with no scoreboard beside it,
and a scoreboard for each of the others. No `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, `~/.local/share/karvi`, or karvi
process was left.

**Found on the way.**

- 0.32.1 refused the second run with `idempotency_conflict`, exit 112: the
  daemon keys a commit by the job ID, and the two plans differ in their draft
  time. The reading of the code before the lab had named `job_id_conflict`.
- In 0.32.1 a login and a job shared an ID only when the login reserved first,
  its empty scoreboard file not stopping the job's directory; when the job's
  scoreboard was written first, the login took the next sequence (the lab's
  first run).
- The dry run first claimed before its `--platform` check, which a test caught
  by the base folder it made in the operator's home
  (`TestPlatformOptionRefusedBeforeInventory`): it now claims inside the
  client's first half, where a run does. `RunOptions.ActivityID`, which only
  the dry run had set, is gone.
- `watch.max-files` counted every entry of the folder, claims included; it
  counts the scoreboard files, and the registry's text says so. With no empty
  reservation left, an empty scoreboard file is a row in error like any file
  that does not decode.
- The job ID parameters beside the activity ID (the executor's, the summary's,
  the scoreboard's, the exercise's) were one value and are folded into it, and
  the executor's request without an ID, which took `NewID`'s other form, is
  refused.
- The audit suite's read by job ID stays tolerant of another suite's job in
  the same second: each suite has a scoreboards folder of its own, so suites in
  parallel lanes are separate namespaces, as two operators without shared mode
  are.

**Not taken.** One list file of IDs: a lock, a read and a rewrite, and
trimming, where an exclusive create is atomic. A claim as an empty directory:
both creates are atomic, and the file is the login's mechanism, holds nothing,
and is told apart by its suffix. The claims in a folder of their own: the
first operator would make it with the shared folder's bits. A key to turn the
claim off. A warning of the claim's own, beside the scoreboards' one. One
sequence across every operator without shared mode: there is no folder every
operator can write.

**Built.** S1, the claim: `osutil.ClaimActivityID` (the claim, the job
directory, the sweep of earlier days) in place of `ReserveJobID` and
`UnreservedJobID`; `scoreboard.Folder`, the writer's folder whatever
`watch.enabled` says, with `Writer.Reserve` and `Release` gone; one `claim` in
`internal/app` behind `reserveActivityID` (a job) and `ClaimActivityID` (a dry
run, a login, the recording wrapper). S2, the `cmd` job's `job_id`: the
executor, the summary, the scoreboard, and the exercise take the one ID.
Tests: `TestClaimActivityIDSequencesWithinOneSecond`,
`TestClaimActivityIDAcrossActivities`, `TestClaimActivityIDNeedsBothNamesFree`,
`TestClaimActivityIDRefusal`, `TestSweepClaims`, `TestFolderWhateverWatchSays`,
`TestReadPassesClaimsBy`, and `TestEveryActivityClaimsItsID` (a `cmd` with
files, a `cmd` under `--nof`, a dry run, and a `cmd` under `watch.enabled =
false` through a fake ssh, each its own claim, the `cmd` job's summary,
records, and scoreboard naming it); `TestCommandEvent` takes a `cmd` record
with its `job_id`.

**Executed.** On the final code: gofmt, vet, `go test ./...` (72 packages),
and `make generated-clean`; all 19 suites on a lab build (`run_suites`,
`KARVI` the lab build, 203 seconds); and, with the documents in place, `go
test ./...`, `make generated-clean`, and the HTML built into a lab folder. None
left a `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`, `/dev/shm/karvi`,
`~/.local/share/karvi`, or karvi process.

**Closed.** The ROADMAP's Next is now one item, shorter output strings (item
20, on the operator's reviewed input). DESIGN's job ID entry states the claim,
FILES lists the claim file, and the CHANGELOG opens its `Unreleased` block. The
evidence is kept beside the tree
(`release-design-evidence/unique-activity-ids-2026-10-18`: the lab script and
its output, the patch, the test and suite logs).

## 69. The six longest messages, shorter (2026-10-18)

The first part of the ROADMAP's shorter output strings (item 20), on the
operator's word: the six longest of karvi's messages, nominated from a list
made by script, each with a shorter form, kept as proposed and built.

**The list.** The extractor of the 2026-10-13 review (`msgx`, a reader of the
tree's Go source) over `71b15a7` gave 1,466 sites; `rank.py` takes the whole
messages among them (coded errors, warnings, the stream's dropped lines, and
`karvi-sysutil`'s and `install.sh`'s refusals), one entry per code and text,
771 entries, and ranks them by the literal's characters, fmt verbs counted as
written. The six longest, from 261 characters to 189: `credkeyref_unresolved`,
`control_path_root_too_long`, `setup_tmpfiles_dir_missing`,
`setup_tmpfiles_mismatch`, `inventory_secret_column`, and
`config_inventory_source_secret_mapping`. `sketch.py` filled each, as it is and
as proposed, with the same sample values and measured the lines.

**What it gains.** Six refusals an operator reads in one line, each naming its
subject by its value and its fix last, where each took two or three lines of a
terminal: 253 to 342 characters with sample values, 130 to 174 after. It waits
on nothing: each text sits at its own line of the source, and the code's
description already holds what each drops.

**The rule, agreed.** The 2026-10-13 review's draft, "good thus far" in the
operator's words and to be reviewed as the work goes on. In simple terms: say
the subject, the fault, and the fix, in few words.

- The code is not repeated; it leads the line.
- The subject is named by its value: the key, the path, the device.
- No word that adds nothing.
- The reason and the background are the code's description
  ([`docs/ERROR-CODES.md`](ERROR-CODES.md)), not the message's.
- A remedy last, after `; `, as the operator would type it.
- Quoting unchanged; values to compare stacked one over the other, two spaces
  in, coloured per line.

**Executed.** The released 0.32.1 beside a lab build of `71b15a7` with the
change (the lab's `msgs-lab.sh`). Four on this host, each refused at planning
or at validation, nothing contacted, every place under the work directory: a
mistyped pin over [`CREDENTIAL-CSV.md`](CREDENTIAL-CSV.md)'s section 1 file
(`NETUSER` and `NETPASS` set), a Linux target over `system` under a
control-path root of 74 bytes, an inventory file with a `password` column, and
an attribute mapping named `enable_password`. The two of `setup shared` as root
in a throwaway `ubuntu:26.04` container (`karvi-ch69`, removed): with no
`/etc/tmpfiles.d`, and with a `karvi.conf` the site wrote. The released 0.32.1:

```text
credkeyref_unresolved: 1 of 1 targets failed credential resolution: name:sw-nyc-09 (device sw-nyc-09: credkeyref "break-glas" is unresolved: no backend of the policy that can honour a key answered for it (asked: site-creds; skipped, cannot honour a key: none); the key is absent, or its row's other selectors exclude the device; a pinned device takes no general credential policy=default)
control_path_root_too_long: the control-path root /dev/shm/k69/w/old/control-sockets/site-nyc-core/a-directory-name-too-long is 74 bytes; a control socket's path must fit OpenSSH's 108-byte limit with its 16-character name and 17-character binding suffix, so the root may be at most 73 bytes; set ssh.control-path-root to a shorter directory
setup_tmpfiles_dir_missing: the directories are made, but /etc/tmpfiles.d is not present, so no systemd-tmpfiles rule was written: /dev/shm/karvi is a tmpfs emptied at every boot, and the site makes the scratch root again at boot its own way, or runs sudo karvi setup shared after each
setup_tmpfiles_mismatch: the directories are made, but /etc/tmpfiles.d/karvi.conf exists and is not a rule karvi wrote; nothing was changed there: move the site's file aside to let karvi place its own, or keep the site's if it makes /dev/shm/karvi in the operators' group
inventory_secret_column: inventory source ex1: /dev/shm/k69/w/old/secret.csv: the header of column 6 names a secret (it is or ends with "password"); an inventory file holds no secret column: move the secrets to a credential CSV (a credential backend of type "csv") and delete the column
config_inventory_source_secret_mapping: inventory source lab: the attribute "enable_password" names a secret (it is or ends with "password"); an inventory file holds no secret column: keep secrets in a credential CSV (a credential backend of type "csv") for inventory-source.0.mappings.attributes.enable_password at /dev/shm/k69/w/old/c-mapping.toml:15
```

The change's build, the same six, with the same exits (6, 2, 8, 9, 5, 2):

```text
credkeyref_unresolved: 1 of 1 targets failed credential resolution: name:sw-nyc-09 (device sw-nyc-09: credkeyref "break-glas": no keyed backend answered (asked: site-creds; skipped, unkeyed: none) policy=default)
control_path_root_too_long: ssh.control-path-root /dev/shm/k69/w/new/control-sockets/site-nyc-core/a-directory-name-too-long too long; set a shorter directory
  length 74 bytes
  limit  73 bytes
setup_tmpfiles_dir_missing: directories made; no tmpfiles rule, /etc/tmpfiles.d absent; /dev/shm/karvi empties at boot: remake it at boot, or sudo karvi setup shared after each
setup_tmpfiles_mismatch: directories made; /etc/tmpfiles.d/karvi.conf not karvi's, left as it is; move it aside, or keep it if it makes /dev/shm/karvi in the operators' group
inventory_secret_column: inventory source ex1: /dev/shm/k69/w/new/secret.csv: column 6 names a secret (ends with "password"); move it to a credential CSV
config_inventory_source_secret_mapping: inventory source lab: attribute "enable_password" names a secret (ends with "password"); keep secrets in a credential CSV for inventory-source.0.mappings.attributes.enable_password at /dev/shm/k69/w/new/c-mapping.toml:15
```

`setup shared` made its nine directories before each refusal, in both builds.
No `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`, `/dev/shm/karvi`,
`~/.local/share/karvi`, karvi process, or `karvi-ch69` container was left.

**Found on the way.**

- `setup_tmpfiles_dir_missing` names the scratch root, `/dev/shm/karvi`, where
  the sketch's sample had `/dev/shm`.
- [`CREDENTIAL-CSV.md`](CREDENTIAL-CSV.md)'s two examples had drifted before
  this change: both showed a `client planning:` stage the refusal no longer
  prints, and the secret column's showed the file as `inv.csv` where the
  refusal names the resolved path. Both are this build's output now, and the
  `credkeyref` example says what "unkeyed" means and where the causes went.
- The outer parts of two messages stay as they are, for the questions still
  open: the planning summary around `credkeyref_unresolved` ("1 of 1 targets
  failed credential resolution: name:… (…) policy=default") and the
  configuration error's `for KEY at SOURCE`.
- `control_path_root_too_long` is also the system transport's guard at a
  session's start (`internal/transport/systemssh/exec.go`), so a session
  refused there carries the stacked lines in its record's message; planning
  refuses first wherever the client and the daemon resolve the same root.

**Not taken.** The causes kept in the message beside the description: said
once, in the description, they are not read on every occurrence. A remedy
written as prose ("move the site's file aside to let karvi place its own").
The longest messages' wording kept for their history: the chapters quote what
was run, and the source says what runs.

**Built.** The six texts in `internal/credentialbackend`, `internal/osutil`,
`internal/cli`'s `setup`, `internal/inventoryload`, and `internal/configload`,
with their comments; `control_path_root_too_long`'s description names the
limit beside the root and its length, and `docs/ERROR-CODES.md` is regenerated.
`TestCheckControlPathRoot` holds the whole stacked message,
`TestControlPathRootCheckedForExecOverSystem` the root and the two lines, and
`TestCredKeyRefPin`'s refusal "unkeyed". DESIGN states the rule as an
entry of its own; the ROADMAP's item keeps the rest of the review and its open
questions; the CHANGELOG's `Unreleased` block says so.

**Executed.** gofmt, vet, `go test ./...` (72 packages), and `make
generated-clean` on the final tree; all 19 suites on a lab build (`run_suites`,
`KARVI` the lab build, 201 seconds). None left a `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, `~/.local/share/karvi`, or karvi
process.

**Closed.** Item 20 goes on under the rule, longest first: `rank.py` names the
next six on the operator's word. The evidence is kept beside the tree
(`release-design-evidence/shorter-output-strings-2026-10-18`: the extractor,
its output, `rank.py` and its ranking, `sketch.py` and its renderings, the lab
script and its output, the test and suite logs).

## 70. The release 0.33.0 (2026-10-18)

The thirteenth public release, 0.33.0, on the operator's word and number,
carrying [chapter 68](#68-one-activity-id-for-every-activity-2026-10-18) (one
claim for every activity's ID, and a `cmd` job's `job_id`) and [chapter
69](#69-the-six-longest-messages-shorter-2026-10-18) (the six longest messages
shorter, under DESIGN's message rule). No counter moves and the module graph is
0.32.1's; the operator numbered it a minor release, where chapter 67's
precedent would have made it a patch. The daemon IPC schema stays 12, so there
is no lifecycle replay and the compatibility example is the drain, beside the
released 0.32.1 daemon. The sequence is [chapter
67](#67-the-release-0321-2026-10-18)'s, the baseline's rule already met: `dev`
held its `## Unreleased` block since chapter 68's commit. The operator's first
word was to build the release, so the sequence stopped after the package's
install check and went on to the push at the operator's second word, to
publish it.

**What it gains.** A site has one ID for every activity, a `cmd` job's
`job_id`, and the six shorter messages from a published, checksummed bundle
and package, with the documents on GitHub Pages at the release: an operator's
0.32.1 daemon is drained by the first submission after the upgrade, and
OPERATIONS' upgrade examples are this release's own output.

**Before the number.** The tree and the release tools were archived first
(`~/karvi/backup/archive-2026-10-18-2`: a mirror at `0db26c9` and the six tools
as they were). No tool changed: `common.sh`'s prior stays empty, and
`evidence-rest.sh` already names the four executables.

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.33.0 - 2026-10-18` under a
lead paragraph: a minor release on 0.32.1, every counter 0.32.1's, the module
graph 0.32.1's, and a site changing a script that lists the scoreboards folder
(each activity's claim `<ID>.id` lies there, whatever `watch.enabled` says),
takes a `cmd` job's `job_id` for empty or absent, or matches the six messages'
old words. `CHECKSUMS.sha256` has its four lines from the release-identity
build.

**The sequence, as run**, from the archive at 18:32 to the published check at
19:33 (UTC; 14:32 to 15:33, EDT), every step passing at its first run:

- 18:32:11, the tree and the tools archived: a mirror at `0db26c9` and the six
  tools.
- 18:32:22 to 18:40:30, the baseline on a clean clone of `dev` at `0db26c9`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 18:41:00 to 18:41:36, the release-identity build, the compatibility example,
  and 1/3: `5138208`; the build `pEeV3vr3M3y-k2vZryhR`; the v0.32.1 daemon
  drained idle, refusing busy.
- To 18:43:31, the core evidence: 1,074 named tests across 92 packages, vet 0,
  both socket lengths exit 0.
- 18:44:51, the documents: `2267e8d` (2/3), `release/` from the v0.32.1
  pattern, OPERATIONS' examples the release's own.
- 18:44:55 to 18:52:39, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the nineteen suites, the package, and its
  container test, the checksums unchanged by its rebuild; the replay skipped.
- 18:52:58, 3/3, the tag, `main`: `e55e3ff`, `karvi-v0.33.0`, `main`
  fast-forwarded from `e0e6d89`.
- 18:53:03 to 18:58:27, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive; the package reproducible and checked
  against the extraction; 39,615,164 and 6,454,980 bytes.
- 18:58:37 to 18:58:48, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the four installed executables `CHECKSUMS.sha256`'s;
  `karvi-audit --help` exit 0; `karvi-sysutil` and the template unit in place;
  22 files under `/usr/share/karvi`, as 0.32.1. The stop for the operator's
  word.
- 19:32:49 to 19:33:50, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`d7702cd`), built,
  its 52 files 200 and its footer `karvi-v0.33.0`; release `karvi-v0.33.0` with
  the five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.32.1 build=AVfLwnLJ5Ay5xcmJOSWS
daemon started socket=/dev/shm/r330/compat/base/socket/d.sock
pid 2849946 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build AVfLwnLJ5Ay5xcmJOSWS 0.32.1
  client build pEeV3vr3M3y-k2vZryhR 0.33.0
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 2850048 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest
latest: karvi-v0.33.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.33.0-artifacts.sha256    # the assets downloaded back
karvi-v0.33.0-source-linux-amd64.tar.gz: OK
karvi_0.33.0_amd64.deb: OK
```

**Found on the way.** `karvi` is 4,096 bytes smaller; `karvi-askpass`,
`karvi-prune`, and `karvi-audit` keep 0.32.1's sizes, with other bytes; the
bundle is 8,772 bytes larger and the package 5,742. The default configuration
and the module metadata of the four executables were regenerated to 0.32.1's
bytes, since no key and no module changed, so 3/3 carries eight evidence
files, as 0.32.1's did. The artifact index's diff range was set after the
version was replaced across the file, chapter 67's slip not repeated:
`karvi-v0.32.1..karvi-v0.33.0`. In the throwaway container `man karvi-audit`
has no page, as in chapters 65 and 67: the image drops every man page at
install. The evidence is kept beside the tree
(`release-design-evidence/v0330-*`).

## 71. A device as the first word, `karvi DEVICE` (2026-10-19)

The operator's request: a first word that would be refused as an unknown
command, when it names a target, is a login at it alone, or a command at it
with the words after it as the command, "shortcuts for less typing, such as
`karvi device-name` to login at device-name, and `karvi router1 show ip int
brief` which executes command `show ip int brief` at `router1`". A target is an
exact match in any inventory, a name DNS resolves (a short name by the
resolver's search list, `router1` as `router1.net.example.com` at
`192.0.2.1`), or an IPv4 or IPv6 address. Designed in this session and
recorded for the build; the program is unchanged.

**What it gains.** The two most frequent invocations shorter by their action
word: `karvi router1` for `karvi login router1`, `karvi router1 show clock` for
`karvi command router1 show clock`. It waits on nothing: `login` and `command`
already resolve a positional device as asked (`internal/app/targets.go`). A
name is matched, ignoring case, against each inventory row's name, canonical
name, or ID; any other is a direct target, a literal address its own
management address with no lookup, a name looked up in DNS after its name
transform by Go's resolver (the executables are built with `CGO_ENABLED=0`),
which applies `/etc/resolv.conf`'s `search` list. The shortcut is the parser's
reading of an unknown first word as one of the two modes, a guard that keeps a
mistyped command word from becoming a connection, and the refusals.

**The rule, agreed.** In simple terms: a first word that is no command and
names a target is a login at it, or a command at it when words follow.

1. Only a first word the parser refuses as unknown (`cli_command_unknown`) is
   tried. A command word, an alias, or a unique prefix of one keeps its
   meaning, and an ambiguous prefix stays `cli_command_ambiguous`; a device
   named as one of them is reached by `karvi login NAME`.
2. The word is a plain name, one `karvi login` takes as one literal name: none
   of `* ? [ \ ^ $` and no leading `!`. Any other word is refused at once as
   `cli_command_unknown`, before the configuration is read. A bracketed IPv6
   address is a pattern; the plain form, with or without a zone, is an
   address.
3. Login or command: the words after the device are read as login's options.
   It becomes a command at the first word of command text, which with every
   word after it is the command and never read as options; at `--` with words
   after it; or at an option login does not know and command knows or finds
   ambiguous (`--cmd`, `--cf`, `--echo`, ...). Otherwise it is a login. The
   mode chosen parses the whole line, so an abbreviation means what it means
   in that mode, and an option neither knows is refused as login's.
4. The target: an inventory name or a literal address goes ahead with no
   lookup. A word one slip from a command word of four letters or more
   (`login`, `command`, `crun`, `stream`, `daemon`, `config`, `setup`,
   `watch`, `version`, `help`; one letter added, dropped, or changed, or two
   neighbours swapped) that is no inventory name is refused as
   `cli_command_near_miss` (exit 4): `"lgoin" is not a command; did you mean
   login?`. Any other word is looked up where its mode looks it up now:
   `login` before its credentials, `command` at planning, or after its
   credentials under daemon address authority.
5. A shortcut's word DNS says does not exist is `cli_command_unknown` (exit
   4): `"router9" is neither a command nor a target: DNS has no such name`;
   the registry's text widens to "neither a command nor a target". A timeout
   or a server failure keeps `dns_timeout` or `dns_servfail` (exit 7): the
   word may be a device.
6. Unchanged: the host-key policy is the mode's, with no check of the trust
   store for a name DNS alone found; no lookup earlier than the mode's;
   nothing records that the shortcut was used, the parser handing on `login`
   or `command`; a stream's lines; and tab completion, which offers command
   words and options and never a device for the shortcut.

Accepted with it:

- A plain word costs the configuration read and the inventory load every login
  makes: a broken configuration or inventory answers it with its own refusal,
  and a word DNS does not know waits for DNS's answer, at most
  `name.dns-timeout`.
- A word that does not resolve leaves what `karvi login WORD` leaves today: an
  empty `<ID>.id` claim in the scoreboards folder, removed on a later day; for
  `command`, a job directory made and removed; with `--record`, the transcript
  of the failed session. Under daemon address authority `command`'s
  credentials, a prompt among them, come before the refusal, as for `karvi
  command WORD TEXT` today; the guard keeps the mistyped command words from it.
- A command word added later takes every device name that is a prefix of it;
  `karvi login NAME` reaches such a device.

**Executed.** The parser's present answers at `bf009f1`, through three probes
of package `cli` given to `go test -overlay`, the tree untouched. A first word
as the parser takes it, and a literal's address as a direct target (lines
chosen from the log):

```text
"router1"                    path=""        targets=[] cli_command_unknown
"router1 show ip int brief"  path=""        targets=[] cli_command_unknown
"c"                          path="command" targets=[] cli_device_missing
"co"                         path=""        targets=[] cli_command_ambiguous
"cr"                         path="crun"    targets=[] -
"ver"                        path="version" targets=[] -
"w"                          path="watch"   targets=[] -
"2001:db8::1"                path=""        targets=[] cli_command_unknown
"rtr*"                       path=""        targets=[] cli_command_unknown
"!r1"                        path=""        targets=[] cli_command_unknown
"login [2001:db8::1]"        path="login"   targets=[{target [2001:db8::1] true}] -
Direct("2001:db8::1") management address 2001:db8::1
Direct("fe80::1%eth0") management address fe80::1%eth0
```

`c l r s - d j v w h` and `cr con lo ru se st ver he` reach their commands, as
does every longer prefix of a command word; `co` alone is ambiguous. Login's
and command's option tables, every word and every prefix resolved in both:

```text
options in both: 32, of them a different table entry: 0
login only:   --record --ssh-option
command only: --tl --cmd --cf --format --echo --border --noborder --continue-device-on-error --expect --blind --blind-return --timeout --maxbytes --blind-wait --literal --nof --of --cd --fs
words and prefixes: 291
naming two different options: 0
ambiguous in login, one option in command: 0
unknown to login, known or ambiguous in command: 96
login's meaning, refused by command:
  --e (--exclude; command: ambiguous)
  --ex (--exclude; command: ambiguous)
  --m (--management-address; command: ambiguous)
  --ma (--management-address; command: ambiguous)
  --o (--order; command: ambiguous)
  --r (--record; command: unknown)
```

Eleven more lines follow, the longer prefixes of `--record` and of
`--ssh-option`, each unknown to command. So every option both modes take is
one table entry, taking its value the same way in both, and a login reading
finds the end of the options where a command reading finds it; an
abbreviation's meaning changes from one mode to the other only to a refusal,
never to another option. `karvi r1 --e x` is a login with `--exclude x`;
`karvi r1 --e x show clock` is a command, refused because `--e` is ambiguous
there (`--echo`, `--exclude`, `--expect`).

**Found on the way.**

- README's command grammar and COMMAND-TROUBLESHOOTING's prompt entry said a
  karvi option may follow the command words and that `--` is needed before
  text holding an option's name; the parser and DESIGN's freeform boundary end
  the options where the text begins (`cmd router1 show clock --echo` sends
  `show clock --echo`), and README's `--` example had an unquoted `|` the shell
  would take. Both corrected in `11cf2e7`, the troubleshooting entry losing its
  "Version 0.9.0".
- DESIGN's section 2 shortcut entry and section 3 target set named `--tl` among
  every mode's target inputs; the table gives it to `command`, `run`, `crun`,
  and a stream's lines, not `login`. Corrected in `bf009f1`.
- A first reading held that under daemon address authority a name only the
  daemon's resolver knows would refuse the shortcut. `login` and `command` run
  in the invoking process, and `command`'s daemon-authority lookup is that
  process's own (`resolver.PrepareDaemon`, "the local process being the
  endpoint"): the resolver is the same, and the concern is withdrawn.
- `login`'s lookup (`internal/app/login.go`) takes the system resolver with no
  way for a test to answer in its place; `command`'s planner takes one
  (`planner.AddressOptions.Lookup`).

**Not taken.**

- A lookup before the mode's, to refuse a word that is no target before any
  claim: a second place that resolves, or one name looked up twice. The
  mode's own place leaves what `karvi login WORD` leaves today, and the guard
  keeps the mistyped command words from it.
- Reading the line as a command first, and as a login when no command text
  follows: `karvi r1 --echo` would be refused as an option login does not
  know, where as a command it is refused for the text it lacks.
- A check that a name DNS alone found has its host key in the trust store
  before credentials are sent.
- An ambiguous prefix tried as a device.
- A code of its own for a word DNS does not know: the rule is one, a first
  word that is a command or a target, and so is its code; `dns_nxdomain`, which
  says a target was named.
- A bracketed IPv6 address with its brackets removed: a second spelling of one
  address.
- Tab completion for the shortcut: device names at the first word, or both
  modes' options after a device.

**Left for the build.**

- The parser: an unknown first word that is a plain name is the shortcut's,
  read as rule 3 says, its device a positional target marked as the
  shortcut's.
- The modes: rule 4's guard where the target set is assembled, before any
  claim, in `login`, `command`, and the recording wrapper; rule 5's refusal
  where each looks the name up.
- `cli_command_near_miss` registered, `cli_command_unknown`'s description
  widened, and `docs/ERROR-CODES.md` regenerated.
- The help: the usage lines `karvi DEVICE` and `karvi DEVICE COMMAND TEXT...`
  and a sentence on command words, `karvi(1)` regenerated from it; `karvi r1
  --help` prints the chosen mode's help.
- DESIGN's entry, README's grammar, QUICKSTART, and the CHANGELOG.
- The tests: the parser's readings under rules 1 to 3; each mode's cases of
  rules 4 and 5 (an inventory name, a literal, the guard, no such name, a
  timeout keeping its code); `login`'s lookup given the seam `command`'s has,
  an optional lookup in its options, the system resolver when none.
- The executed examples: the fake IOS XE device for the inventory, literal,
  and guard cases; the search list in an Ubuntu 26.04 container with a DNS
  server of its own (dnsmasq) and `search net.example.com`, the list being
  applied to DNS queries.

**Closed.** The ROADMAP's item holds the build, its design this chapter. The
evidence is kept beside the tree
(`release-design-evidence/device-shortcut-2026-10-19`: the probes, the
overlay, and their log).

## 72. The device shortcut built (2026-10-19)

The ROADMAP's item "A device as the first word", built by chapter 71's rule
in four sections, each committed on the operator's word: the parser
(`005d5b6`), the modes (`6162641`), the help and the documents (`6a47cd5`),
and this chapter.

**What it gains.** `karvi router1` logs in at router1 and `karvi router1 show
clock` runs a command there, as chapter 71 agreed; a mistyped command word is
refused before it becomes a connection, and a name DNS says does not exist is
refused as neither a command nor a target.

**Settled while building**, on the operator's agreement:

- The guard ignores case. In simple terms: a first word that matches no
  inventory row and is within one slip of a command word, whatever its case,
  is refused. `Login`, `LGOIN`, and `Lgoin` are refused unless the inventory
  names them; an inventory row matches ignoring case, so `karvi LGOIN` reaches
  the row `lgoin`.
- Rule 5 kept as agreed: only DNS saying there is no such name makes the word
  neither a command nor a target. On a host whose resolver is systemd-resolved
  with no search domain, as this one, resolved does not send a one-label name
  to unicast DNS ("No appropriate name servers or networks for name found")
  and its stub answers SERVFAIL, so a mistyped one-label word there keeps
  `dns_servfail` (exit 7); a site that uses short names sets a search domain,
  and a word not found is then NXDOMAIN and refused, as in the container
  below. Not taken: SERVFAIL refused for a one-label word, which would tell an
  operator whose server fails that an existing device does not exist.

Where chapter 71's words left the parser a choice, it reads them literally,
as reported at the first section's gate:

- An option ambiguous in login keeps the line a login, refused as login's
  (`karvi r1 --p x show clock`: "ambiguous in login"); no word ambiguous in
  login is one option in command.
- `karvi r1 --record /tmp/t` is login's refusal of the detached value, not a
  command.
- `karvi -- -r1` is a login at `-r1`, as `karvi login -- -r1` is.
- A blank first word stays `cli_command_unknown`.

**Built.**

- The parser (`internal/cli/parse.go`): `plainName` is rule 2, `parseShortcut`
  and `shortcutCommand` rule 3; the device is a positional target marked
  `TargetInput.Shortcut`. `nearCommand` and `oneSlip` give the command word of
  four letters or more one slip from the word.
- The modes (`internal/app/shortcut.go`): `app.Shortcut`, the word and its
  near command word, recorded nowhere; `CheckShortcut`, rule 4, after the
  assembly in `login`, `command`, and the recording wrapper, before any claim;
  rule 5's refusal at login's lookup and at command's planning and
  daemon-authority preparation. Login's and command's options take a lookup,
  nil the host's resolver, which `resolver.Resolve` and `PrepareDaemon` now
  take as `Select` did.
- `cli_command_near_miss` registered (usage, exit 4), `cli_command_unknown`'s
  description widened, `docs/ERROR-CODES.md` regenerated.
- The top help's usage lines and paragraph, `karvi(1)` regenerated from them;
  DESIGN section 2's entry; README's grammar; QUICKSTART; CHANGELOG's
  `Unreleased` block. Tab completion is unchanged.
- Tests: `TestParseDeviceShortcut` (rules 1 to 3, each mode's messages and
  help), `TestNearCommand`, `TestShortcutGuard` (through `Main`, the recording
  wrapper among them), and `TestShortcutModes` (in `login` and in `command`:
  an inventory name, a literal, the guard, no such name, no such name under
  daemon address authority, a timeout, and the name without the shortcut,
  each with its lookups counted). The tests that took a plain word for an
  unknown command, and k03's c1, now give a pattern.

**Executed.** A lab build of `6a47cd5` (`karvi 0.33.0`, commit `6a47cd5-lab`)
against the fake IOS XE device built from the tree on 127.0.0.1:2231, with an
inventory of two rows, `core1` and `lgoin`, both the fake; each karvi call
carries the lab's places, left out below, and its credentials come from the
environment. An inventory name, as a command and as a login under `script(1)`
typing `exit` (the fake closes without an exit status, exit 110 as in chapter
68), and a literal address:

```text
$ karvi core1 --transport native show clock
! ssh accepted new host-key core1 (ED25519)
! core1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=619ms artifacts=/dev/shm/k72/w/d/base/jobs/261019/261019-145346-00
$ karvi core1
! core1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=system
Router>exit
ssh_process_failed: exit status 255
exit=110
$ karvi 127.0.0.1 --pi --port 2231 --transport native show clock
! ssh accepted new host-key 127.0.0.1 (ED25519)
! 127.0.0.1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=615ms artifacts=/dev/shm/k72/w/d/base/jobs/261019/261019-145349-00
```

The inventory row one slip from `login`, in two cases, goes ahead; a word one
slip from a command word that is no inventory name does not (each refusal
15 to 20 ms by the lab's clock, exit 4):

```text
$ karvi LGOIN --transport native show clock
! lgoin [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=619ms artifacts=/dev/shm/k72/w/d/base/jobs/261019/261019-145350-00
$ karvi logni
cli_command_near_miss: "logni" is not a command; did you mean login?
$ karvi logni --record
cli_command_near_miss: "logni" is not a command; did you mean login?
$ karvi Login core1
cli_command_near_miss: "Login" is not a command; did you mean login?
$ karvi comand core1 show clock
cli_command_near_miss: "comand" is not a command; did you mean command?
$ karvi verison
cli_command_near_miss: "verison" is not a command; did you mean version?
$ karvi stup shared
cli_command_near_miss: "stup" is not a command; did you mean setup?
```

The scoreboards folder held five claims before the six refusals and five after
(the lab's `ls`), and the base no transcript (the lab's `find`). The parser's
refusals and the chosen mode's help, each refusal exit 4:

```text
$ karvi 'core*'
cli_command_unknown: unknown command "core*"
$ karvi co core1
cli_command_ambiguous: "co" is ambiguous: command, config
$ karvi core1 --e x show clock
cli_option_ambiguous: --e is ambiguous in command: --echo, --exclude, --expect
$ karvi core1 --record /tmp/t
cli_option_value_detached: --record takes its PATH with =: --record=/tmp/t
$ karvi core1 --echo
cli_command_text_missing: command requires device command text: freeform words, --cmd TEXT, or --cf PATH
$ karvi core1 --help | sed -n 2p
  karvi login [options] DEVICE
$ karvi core1 --echo --help | sed -n 2p
  karvi command [options] DEVICE <device command words...>
```

DNS on this host, systemd-resolved with `search .`: a one-label name it will
not send keeps `dns_servfail`; a dotted name DNS does not know is refused, and
the same name after `login` keeps `dns_nxdomain`:

```text
$ karvi nosuch1
dns_servfail: lookup nosuch1 on 127.0.0.53:53: server misbehaving (nosuch1)
exit=7
$ karvi nosuch1.example.com
cli_command_unknown: "nosuch1.example.com" is neither a command nor a target: DNS has no such name
exit=4
$ karvi login nosuch1.example.com
dns_nxdomain: lookup nosuch1.example.com on 127.0.0.53:53: no such host (nosuch1.example.com)
exit=7
$ karvi nosuch1.example.com show clock
cli_command_unknown: "nosuch1.example.com" is neither a command nor a target: DNS has no such name
exit=4
```

The audit trail (`karvi-audit --nocolor -S '2026-10-19 14:53:46' -d core1`,
then `-d lgoin`) holds `cmd` and `login` events as before; nothing marks the
shortcut:

```text
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261019-145346-00       netops       cmd   command success                      core1              show clock
261019-145347-00       netops       login start                                core1
261019-145347-00       netops       login end     error                        core1
JOB-ID                OPERATOR      MODE  EVENT   OUTCOME                      DEVICE             COMMAND
261019-145349-01       netops       cmd   command success                      lgoin              show clock
261019-145350-00       netops       cmd   command success                      lgoin              show clock
```

The search list in an Ubuntu 26.04.1 container under Docker with no network:
dnsmasq answers `router1.net.example.com` with 127.0.0.1 and every other name
as not existing, `/etc/resolv.conf` names it with `search net.example.com`,
the fake listens on 127.0.0.1:2231, and an operator `op` runs the same build:

```text
$ karvi router1 --pi --port 2231 --transport native show clock
! ssh accepted new host-key router1 (ED25519)
! router1 [127.0.0.1] platform=cisco_iosxe user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=674ms artifacts=/home/op/w/base/jobs/261019/261019-185402-00
$ karvi router9
cli_command_unknown: "router9" is neither a command nor a target: DNS has no such name
exit=4
$ karvi router9 show clock
cli_command_unknown: "router9" is neither a command nor a target: DNS has no such name
exit=4
$ karvi login router9
dns_nxdomain: lookup router9 on 127.0.0.1:53: no such host (router9)
exit=7
```

dnsmasq's log (the lab's `sed` of it) shows the search list applied, the
preferred family first:

```text
query[AAAA] router1.net.example.com from 127.0.0.1
config router1.net.example.com is NODATA-IPv6
query[AAAA] router1 from 127.0.0.1
config router1 is NXDOMAIN
query[A] router1.net.example.com from 127.0.0.1
config router1.net.example.com is 127.0.0.1
query[AAAA] router9.net.example.com from 127.0.0.1
config router9.net.example.com is NXDOMAIN
query[AAAA] router9 from 127.0.0.1
config router9 is NXDOMAIN
query[A] router9.net.example.com from 127.0.0.1
config router9.net.example.com is NXDOMAIN
query[A] router9 from 127.0.0.1
config router9 is NXDOMAIN
```

With `nameserver 127.0.0.2`, where a listener takes the queries and never
answers, both forms keep `dns_timeout` after `name.dns-timeout` (2025 and 2027
ms by the lab's clock):

```text
$ karvi router9
dns_timeout: lookup router9: i/o timeout (router9)
exit=7
$ karvi router9 show clock
dns_timeout: 1 of 1 targets failed address resolution: name:router9 (lookup router9: i/o timeout (router9))
exit=7
```

gofmt, vet, `go test ./...` (72 packages), and `make generated-clean`
on `6a47cd5`; all 19 suites on the lab build (`run_suites`, `KARVI` the lab
build, 203 seconds). No lab or suite left a `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, `~/.local/share/karvi`, or karvi
process.

**Found on the way.**

- A `command` test that names no transport takes the native transport, which
  reaches whatever listens at the target's port: a draft of
  `TestShortcutModes` reached this host's OpenSSH on 127.0.0.1:22 twice, its
  authentication refused. The test names `--transport system` with a fake
  `ssh` and no askpass helper on `PATH`, so every case that goes ahead ends at
  `dependency_askpass_unavailable` having contacted nothing.
- The container's image builds only on the host's network (`docker build
  --network host`): Docker's build network here resolves no name.

**Closed.** The ROADMAP's item is removed; the CHANGELOG's `Unreleased` block
holds the shortcut for the next release. The evidence is kept beside the tree
(`release-design-evidence/device-shortcut-build-2026-10-19`: the lab script
and its output, the container's Dockerfile, script, and output, and the test
and suite logs); the lab build and the container image are removed.

## 73. The release 0.34.0 (2026-10-19)

The fourteenth public release, 0.34.0, on the operator's word and number,
carrying [chapter 72](#72-the-device-shortcut-built-2026-10-19): a device as
the first word, `karvi DEVICE`, by [chapter
71](#71-a-device-as-the-first-word-karvi-device-2026-10-19)'s rule, and the
short form's usage line in `login`'s and `command`'s help. No counter moves and
the module graph is 0.33.0's; the operator numbered it a minor release, for the
new grammar. The daemon IPC schema stays 12, so there is no lifecycle replay
and the compatibility example is the drain, beside the released 0.33.0 daemon.
The sequence is [chapter 70](#70-the-release-0330-2026-10-18)'s, the baseline's
rule already met: `dev` held its `## Unreleased` block since chapter 72's
documents commit. The baseline's first run failed at its last step, the
container test, on the host's Docker network; it passed once the operator had
restarted Docker. The operator's first word was to build the release, so the
sequence stopped after the package's install check and went on to the push at
the operator's second word, to publish it.

**What it gains.** A site has `karvi DEVICE` and `cli_command_near_miss` from a
published, checksummed bundle and package, with the documents on GitHub Pages
at the release: an operator's 0.33.0 daemon is drained by the first submission
after the upgrade, and OPERATIONS' upgrade examples are this release's own
output.

**Before the number.** The tree and the release tools were archived first
(`~/karvi/backup/archive-2026-10-19`: a mirror at `c433174` and the six tools
as they were). No tool changed: `common.sh`'s prior stays empty, and
`evidence-rest.sh` already names the four executables.

**The baseline's first run.** gofmt and make passed on the clean clone, and
the release verifier passed the Go tests, the race run, the nineteen suites,
and the package with `check-deb.sh`, then stopped at the container test:
`sysutil-smoke: FAIL: the image did not build`, `apt-get update` reaching no
mirror. A container on Docker's default network reached no address, by name or
by number, where the host reached each one and a build on the host's network
(`--network host`) ran; the host had restarted that morning, and the day
before, chapter 70's container steps had passed. The fault was the host's, not
the tree's, so nothing in the tree changed: the operator restarted Docker, the
same probe then reached every address and an image build on the default
network ran `apt-get update`, and the baseline ran again on a fresh clone. The
probe, a shell loop in a throwaway `ubuntu:26.04` on the default network:

```text
# before Docker's restart
8.8.8.8/53 not reached
1.1.1.1/443 not reached
91.189.91.82/80 not reached
# after Docker's restart
8.8.8.8/53 reached
1.1.1.1/443 reached
91.189.91.82/80 reached
```

**The number.** `VERSION`, the `Makefile`, `buildinfo.Version`, and the two
verifiers; the `## Unreleased` block became `## 0.34.0 - 2026-10-19` under a
lead paragraph: a minor release on 0.33.0, every counter 0.33.0's, the module
graph 0.33.0's, and a site changing a script that takes a first word that is
no command for `cli_command_unknown` at once (a plain word now names a device,
and a word one slip from a command word is `cli_command_near_miss`).
`CHECKSUMS.sha256` has its four lines from the release-identity build.

**The sequence, as run**, from the archive at 19:25 to the published check at
21:10 (UTC; 15:25 to 17:10, EDT), every step after the baseline's rerun passing
at its first run:

- 19:25:39, the tree and the tools archived: a mirror at `c433174` and the six
  tools.
- 19:25:45 to 19:34:22, the baseline's first run on a clean clone of `dev` at
  `c433174`: gofmt and make exit 0, the release verifier exit 1 at the
  container test. The stop for the operator.
- Before 20:25, Docker restarted by the operator, the probe passing.
- 20:25:42 to 20:33:39, the baseline again on a fresh clone at `c433174`:
  gofmt, make, the release verifier with its package and container steps, exit
  0 each.
- 20:34:07 to 20:34:37, the release-identity build, the compatibility example,
  and 1/3: `e4f4365`; the build `Tk7LptpG6De_7CGUjfqI`; the v0.33.0 daemon
  drained idle, refusing busy.
- To 20:36:35, the core evidence: 1,078 named tests across 92 packages, vet 0,
  both socket lengths exit 0.
- 20:37:42, the documents: `8df9d61` (2/3), `release/` from the v0.33.0
  pattern, OPERATIONS' examples the release's own.
- 20:37:46 to 20:45:30, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the nineteen suites, the package, and its
  container test, the checksums unchanged by its rebuild; the replay skipped.
- 20:45:59, 3/3, the tag, `main`: `26a45c8`, `karvi-v0.34.0`, `main`
  fast-forwarded from `e55e3ff`.
- 20:46:03 to 20:51:25, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive; the package reproducible and checked
  against the extraction; 39,638,296 and 6,465,508 bytes.
- 20:51:35 to 20:51:45, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the four installed executables `CHECKSUMS.sha256`'s;
  `karvi-audit --help` exit 0; `karvi-sysutil` and the template unit in place;
  22 files under `/usr/share/karvi`, as 0.33.0. The stop for the operator's
  word.
- 21:09:32 to 21:10:28, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`42ba9fe`), built,
  its 52 files 200 and its footer `karvi-v0.34.0`; release `karvi-v0.34.0` with
  the five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.33.0 build=pEeV3vr3M3y-k2vZryhR
daemon started socket=/dev/shm/r340/compat/base/socket/d.sock
pid 426127 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build pEeV3vr3M3y-k2vZryhR 0.33.0
  client build Tk7LptpG6De_7CGUjfqI 0.34.0
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 426232 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest
latest: karvi-v0.34.0 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.34.0-artifacts.sha256    # the assets downloaded back
karvi-v0.34.0-source-linux-amd64.tar.gz: OK
karvi_0.34.0_amd64.deb: OK
```

**Found on the way.**

- `karvi` is 12,288 bytes larger; `karvi-askpass`, `karvi-prune`, and
  `karvi-audit` keep 0.33.0's sizes, with other bytes; the bundle is 23,132
  bytes larger and the package 10,528.
- The default configuration and the module metadata of the four executables
  were regenerated to 0.33.0's bytes, since no key and no module changed, so
  3/3 carries eight evidence files, as 0.33.0's did.
- The artifact index's diff range was set after the version was replaced
  across the file, as in chapter 70: `karvi-v0.33.0..karvi-v0.34.0`.
- Chapter 72's note that Docker's build network here resolves no name was this
  same fault, from the host's restart, not a property of the host: after
  Docker's restart the default network builds the images.
- The release verifier removes its package folder only when every step after
  the package's build passes: the first run left
  `/tmp/karvi-verify-deb-<random>` with the package in it, removed by hand. A
  failed verifier leaving its folder is left for the operator to decide.
- In the throwaway container `man karvi-audit` has no page, as in chapters 67
  and 70: the image drops every man page at install.

The evidence is kept beside the tree (`release-design-evidence/v0340-*`, the
first baseline's log among them).

## 74. A shorter name keeps its scratch files (2026-10-20)

A site reported, on recorded logins, `warning: transcript_timing_unreadable:
/opt/karvi/shared/transcripts/261020/austin-rtr1-092239.log is rendered at 212
columns without its resizes: open
/dev/shm/karvi/jsmith/karvi-script-743682-4076103593.timing: no such file or
directory` (the device and the operator renamed). The site starts karvi
through a symbolic link, `/usr/bin/k` to
`/usr/bin/karvi`: through the link every recorded login said it, and through
`karvi` none did (the site's own check).

**What it gains.** A recorded login through a site's shorter name is rendered
as the terminal showed it, its resizes kept; a running karvi under that name
keeps its askpass socket, its `ssh` configuration, and its spools from another
karvi's sweep. It waits on nothing.

**The cause.** The recording wrapper writes `script(1)`'s timing log into the
scratch as `karvi-script-<pid>-*.timing`, its own pid in the name, and the
login's child sweeps the scratch at its start (chapter 30). The sweep keeps a
file whose pid is alive as karvi, and judged that by the base name of the
pid's `argv[0]`: `k`. The wrapper was judged dead and its log removed a second
into the session; at the session's end the transcript was rendered at the
starting columns. The spool sweep shares the rule (`osutil.KarviAlive`). One
other cause fits the same message: logind's `RemoveIPC` (chapter 57, issue 14)
removes an operator's files under `/dev/shm` 10 s after the last logind
session ends, which a recording outlives only when run outside the operator's
own sessions; the site's check settled it.

**The rule, agreed.** In simple terms:

- A shorter name is a symbolic link or an alias, `k` for the fewest keys.
- The executable keeps its own name and place: `karvi-askpass` is found beside
  it, and the sweeps judge an owner by the name of the file it runs.
- A pid is alive as karvi when the file it runs (`/proc/PID/exe`) is named
  `karvi…`.

**Executed.** The released 0.34.0 beside a lab build of `c05c432` with the
change, each started as `k`, a symbolic link to its `karvi-linux-amd64`, in a
100 by 30 terminal, a fake system transport printing `core1#` and ending a
second later, every place under the lab (`link-lab.sh`). The released 0.34.0:

```text
! transcript=/dev/shm/k74/lab/released/state/transcripts/261020/core1-102258.log
! core1 [127.0.0.1] platform=generic user=lab backend=builtin-env-fallback transport=system
core1#
warning: transcript_timing_unreadable: /dev/shm/k74/lab/released/state/transcripts/261020/core1-102258.log is rendered at 100 columns without its resizes: open /dev/shm/k74/lab/released/state/tmp/karvi-script-799558-3639330774.timing: no such file or directory
! transcript=/dev/shm/k74/lab/released/state/transcripts/261020/core1-102258.log
```

The change's build:

```text
! transcript=/dev/shm/k74/lab/fixed/state/transcripts/261020/core1-102300.log
! core1 [127.0.0.1] platform=generic user=lab backend=builtin-env-fallback transport=system
core1#
! transcript=/dev/shm/k74/lab/fixed/state/transcripts/261020/core1-102300.log
```

Both exited 0 and left the scratch empty. The lab's own `script(1)`, the
terminal the session ran in, writes a NUL at its input's end, echoed as `^@`
before the second line in both runs and dropped above. While a session ran
through a link `kv`, its wrapper's `argv[0]` was the link's path and its
`/proc/PID/exe` the `karvi-linux-amd64` the link names.

**Why this way.**

- The file a process runs names the executable whatever link or alias started
  it. An upgrade that replaces the file while karvi runs leaves the kernel's
  `/usr/bin/karvi (deleted)`; the suffix is dropped, as `os.Executable` drops
  it, so a karvi running across an upgrade keeps its files.
- A renamed or copied executable is outside the rule, as it is outside
  `karvi-askpass`'s: OPERATIONS says so beside the shorter name's completion.

**Not taken.** `argv[0]`, what the starter chose (a link's path, or anything
`exec -a` gives). `/proc/PID/comm`, which a link sets to its own name, as
`argv[0]` (executed with a link `k` to `bash`: `comm=k`). The pid's start time
in each file's name beside the pid: exact against a reused pid, but every name
changes, and the askpass socket's longer name shortens the scratch it fits
under (107 bytes in all). The timing log held open or kept anonymous: it
mends the timing log alone, and the askpass socket, the `ssh` configuration,
and the spools stay judged by `argv[0]`. No name check at all: a pid reused by
another program would keep an abandoned file.

**Found on the way.** A terminal with no size, a harness with none: `script(1)`
logs columns of -1 and the notice reads `timing log line 4: columns "-1"`,
through the link or not. A terminal an operator types in has its size; the
suite's new case sizes its own.

**Built.** `osutil.ProcessExecutableName`, the base name of `/proc/PID/exe`
without the suffix, in place of `ProcessCommandName` (`argv[0]`), and
`KarviAlive` by it; `output.SweepSpools`' comment names the rule.
`TestProcessExecutableName`; `TestKarviAliveByExecutable`, the test binary
copied as `karvi-sweep-test` and run through a link `k`, alive, and alive once
its file is removed, and the test binary under `argv[0]` `karvi` not; on the
released rule it fails, `a karvi started as k judged not alive`. The transcript
suite records a login through a link `k` in a sized terminal: no
`transcript_timing_unreadable`, the start record's columns 100, the timing log
gone; on the released 0.34.0 it fails at that case. DESIGN states the rule and
its not-taken form, OPERATIONS the shorter name in one line, the CHANGELOG's
`Unreleased` block the change.

**Executed.** gofmt, vet, `go test ./...` (72 packages), and `make
generated-clean` on the final tree; all 19 suites on a lab build (`run_suites`,
`KARVI` the lab build, `TMPDIR=/var/tmp`, 230 seconds). Under `/tmp` the spool
suite's S9 stopped twice, in three lanes and in one, on
`output_preflight_space`: 3,228,434,432 bytes needed, 2,757,001,216 and
2,903,162,880 free, this host's `/tmp` a 4.9 GB tmpfs holding 1.4 GB of other
work; every suite before it passed both times. None left a `/tmp/karvi-<uid>`,
`/var/tmp/karvi-<uid>`, `/dev/shm/karvi`, `~/.local/share/karvi`, or karvi
process.

**Closed.** The evidence is kept beside the tree
(`release-design-evidence/shorter-name-sweep-2026-10-20`: the two lab scripts
and their output, the suite's runs on both builds, the test and suite logs).

## 75. The release 0.34.1 (2026-10-20)

The fifteenth public release, 0.34.1, on the operator's word and number,
carrying [chapter 74](#74-a-shorter-name-keeps-its-scratch-files-2026-10-20)
(a karvi started under a shorter name keeps its scratch files) and the release
verifier's package folder removed at its exit (`b5691fe`, [chapter
73](#73-the-release-0340-2026-10-19)'s finding). At the build's start the
operator set a rule for this release and every later one: the newest Go on the
host and the newest version of every module. Go 1.27.3, installed on the host
after 0.34.0's build, builds it (the operator: "Use the newer Go"); five
modules moved, and three of karvi's uses of them needed an adaptation. No
counter moves, so the daemon IPC schema stays 12 and the compatibility example
is the drain, beside the released 0.34.0 daemon. The sequence is chapter 73's.
It stopped twice for the operator, each time on a test that read a result
before it was due on this host, and both tests were mended on the operator's
word. The build stopped after the package's install check and went on to the
push at the operator's second word. After publishing, the rule's check became
a release tool of its own, `latest.sh`, the baseline's first step.

**What it gains.** A site has chapter 74's fix from a published, checksummed
bundle and package, with the documents on GitHub Pages at the release. The
native transport runs on an `x/crypto` with none of the ten advisories
`govulncheck` finds on `karvi`'s call paths at the old version, and offers
`mlkem768x25519-sha256` first; `karvi` links Go 1.27.3's fixes to
`crypto/x509`, which the three helpers do not link. Every later release meets
the rule before its build, or stops and names what is behind.

**The rule, agreed.** In simple terms:

- A release builds with the newest stable Go, the first line of go.dev's
  `VERSION`; installing it on the host is the operator's (`sudo bump-go.sh`).
- Every module `go.mod` requires moves to its newest version within its
  major, each move a CHANGELOG entry.
- A new major is a new module path, a ROADMAP item (`scrapligo/v2`).
- The baseline checks both first and stops before its build when one is
  behind.

**Before the number.** The archive's mirror
(`~/karvi/backup/archive-2026-10-19`) was fetched to `d7ea8db`, its README
noting it and its `SHA256SUMS` renewed; the six release tools were unchanged.
A container on Docker's default network reached each address of chapter 73's
probe. The baseline on a clean clone of `d7ea8db` passed, and was moot once
the modules moved.

**The module move.** By `GOFLAGS=-mod=mod go get -u -t ./...`, `go mod tidy`,
`go mod vendor`, and `go mod verify` (`36b3ee4`):

| Module | From | To |
|---|---|---|
| `golang.org/x/crypto` | v0.26.0 | v0.58.0 |
| `golang.org/x/sys` | v0.23.0 | v0.49.0 |
| `golang.org/x/term` | v0.23.0 | v0.47.0 |
| `github.com/creack/pty` | v1.1.23 | v1.1.24 |
| `github.com/sirikothe/gotextfsm` | 2020 snapshot | v1.2.0 |

scrapligo v1.4.2 and goldmark v1.8.6 were the newest already. Four modules
that only the graph names keep their versions (go-cmp v0.6.0, x/net v0.60.0,
x/text, yaml.v3): no package of karvi's needs them, so `go get -u -t ./...`
leaves them, and none is vendored or linked. `govulncheck` v1.9.0 on
`cmd/karvi` before and after (the `#` lines are labels; every other line is
`govulncheck`'s):

```text
# at d7ea8db, x/crypto v0.26.0
Vulnerability #1: GO-2026-6355
    Prevent DoS on deadlocked established channel in golang.org/x/crypto/ssh
...
Vulnerability #10: GO-2025-3487
    Potential denial of service in golang.org/x/crypto
Your code is affected by 10 vulnerabilities from 1 module.
# at the new modules
No vulnerabilities found.

Your code is affected by 0 vulnerabilities.
```

The ten are GO-2025-3487, GO-2026-5013, GO-2026-5015, GO-2026-5017 to
GO-2026-5021, GO-2026-6354, and GO-2026-6355, fixed between v0.35.0 and
v0.56.0. The whole tree had fifteen, the fake device's server side among them,
and has none; `karvi-askpass`, `karvi-prune`, and `karvi-audit` had none
before.

**The three adaptations.** At the new modules `go test ./...` failed in three
packages: the native adapter, its transport, and `termline`. Each failure was
a use of a module that the module had changed under it; the three were agreed
and are in the module move's commit.

1. **A key exchange x/crypto keeps.** karvi offers a name over the native
   transport only when x/crypto implements it, and asked x/crypto by giving
   `SetDefaults` the one name and counting one left. x/crypto now adds
   `curve25519-sha256@libssh.org` beside `curve25519-sha256`, so the count
   was two: karvi's defaults dropped `curve25519-sha256`, and a configured
   list of it alone was refused. The check now asks whether the name is among
   those kept.
2. **A negotiation failure by its type.** karvi read a failed negotiation
   from x/crypto's error text with a regular expression, to name the list and
   both offers in `ssh_algorithm_negotiation_failed`. The text changed ("we
   offered", "peer offered"), and the failure fell through to
   `native_session_open_failed` with x/crypto's words. x/crypto now returns
   `*ssh.AlgorithmNegotiationError`, whose `What` names the list,
   `RequestedAlgorithms` the device's offer, and `SupportedAlgorithms` its
   own; karvi reads those, and the message is as it was.
3. **The Delete key is x/term's.** karvi's line editor at a prompt
   translated `ESC [ 3 ~` through x/term's `AutoCompleteCallback` into a
   private rune. x/term now decodes Delete itself and turns the callback off
   in `ReadPassword`, so at a password prompt the private rune went into the
   password: the test types `secret`, moves left, and presses Delete,
   wanting `secre`, and got `"secre\ue000t"`. karvi's translation and its
   callback are removed.

**Executed.** The released 0.34.0 (`old`), the new modules under 0.34.0's
code (`nofix`), and the new modules with the adaptations (`new`), each over
the native transport against the fake device built from the tree with one
list of its own, every place under the lab (`lab.sh`; the `[n]`, `--`, and
`exit=` lines are its labels, the others karvi's):

```text
[2] the fake device offers aes128-ctr alone (karvi's defaults leave it out)
-- old: karvi  command --transport native d1 show clock
exit=110
ssh_algorithm_negotiation_failed: command failed for name:d1
karvi: target=d1 status=connection_error error=ssh_algorithm_negotiation_failed: no cipher algorithm in common: karvi offered aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr; the device offered aes128-ctr
-- nofix: karvi  command --transport native d1 show clock
exit=110
native_session_open_failed: command failed for name:d1
karvi: target=d1 status=connection_error error=native_session_open_failed: SSH handshake with 127.0.0.1:2231: ssh: handshake failed: ssh: no common algorithm for client to server cipher; we offered: ["aes256-gcm@openssh.com" "chacha20-poly1305@openssh.com" "aes256-ctr"], peer offered: ["aes128-ctr"]
-- new: karvi  command --transport native d1 show clock
exit=110
ssh_algorithm_negotiation_failed: command failed for name:d1
karvi: target=d1 status=connection_error error=ssh_algorithm_negotiation_failed: no cipher algorithm in common: karvi offered aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr; the device offered aes128-ctr
[3] the fake device offers mlkem768x25519-sha256 alone
-- old: karvi  command --transport native d1 show clock
exit=110
ssh_algorithm_negotiation_failed: command failed for name:d1
-- nofix: karvi  command --transport native d1 show clock
exit=0
-- new: karvi  command --transport native d1 show clock
exit=0
[4] karvi's key exchange list curve25519-sha256 alone, the fake device's defaults
-- old: karvi --set ssh-algorithms.kex=["curve25519-sha256"] command --transport native d1 show clock
exit=0
-- nofix: karvi --set ssh-algorithms.kex=["curve25519-sha256"] command --transport native d1 show clock
exit=2
ssh_algorithms_unavailable: command failed for name:d1
karvi: target=d1 status=connection_error error=ssh_algorithms_unavailable: none of the configured key exchange algorithms (curve25519-sha256) is implemented by scrapligo-v1
-- new: karvi --set ssh-algorithms.kex=["curve25519-sha256"] command --transport native d1 show clock
exit=0
```

Case [3]'s `old` line naming both offers is left out above. The native
default key exchanges, by an overlay test printing the offer, before and after
the first adaptation (the `#` lines are labels):

```text
# x/crypto v0.58.0, before
kex: [mlkem768x25519-sha256 curve25519-sha256@libssh.org ecdh-sha2-nistp521 ...]
# x/crypto v0.58.0, adapted
kex: [mlkem768x25519-sha256 curve25519-sha256 curve25519-sha256@libssh.org ecdh-sha2-nistp521 ...]
```

**The first stop: the heartbeat test.** The baseline on a clone of `36b3ee4`
failed at the release verifier's `go test`:
`TestHeartbeatRewritesTheSnapshot` started a heartbeat every 20 ms and read
the scoreboard snapshot once, 120 ms later. Each beat is written by atomic
replacement with an fsync, free on tmpfs and costly on a disk, and the
release runs with `TMPDIR=/var/tmp`, where the test's folder is on the root
disk. The first beat, measured over 200 writers each:

```text
TMPDIR=/dev/shm/kd/lt first beat: median 22ms, p95 22ms, p99 23ms, max 24ms, over 120ms: 0 of 200
TMPDIR=/var/tmp first beat: median 64ms, p95 125ms, p99 176ms, max 185ms, over 120ms: 11 of 200
```

The test now reads the snapshot every 20 ms until the first beat lands, up to
500 ms (the operator's number), and fails as before when none does
(`3e4af95`). Operations are not touched: a beat comes every 2 s, and a
scoreboard is stale only after 10 s. The baseline on a clone of `3e4af95`
passed.

**The second stop: the parallel-halt test.** The core evidence after 1/3
failed `TestParallelHalt` in `dispatch`, unchanged since 0.34.0 and standard
library only: `expected unstarted: {Total:20 Terminal:20 Succeeded:19
Failed:1 NotStarted:0 Inflight:0}`. Twenty tasks that take no time run two
wide, the first failing, with a halt at one error; the test required some left
unstarted. With more than one CPU the other worker could take and finish all
nineteen while the failing task's result waited to be recorded. Failures out
of 20,000 runs (the measurement's own lines):

```text
The test as committed, go test -count=20000 -cpu N -run '^TestParallelHalt$' ./dispatch, failures:
  cpu=1 0   cpu=2 13   cpu=4 32   cpu=8 25
The test that holds every task beside a until a's failure is recorded (parallel-halt-test.patch), failures:
  cpu=1 0   cpu=2 0   cpu=4 0   cpu=8 0
```

A task beside the failing one now waits for the failure's recorded result
(the sink's `task_terminal` for it), so the halt meets the rest unstarted; the
test requires one failure, the halt by error count, and at most two tasks run
(`80f2032`). Over 20,000 runs at four CPUs two had run 37 times, one the rest;
with the halt's stop mutated away the test fails, `a task started after the
halt`. The core evidence then passed.

**The rule's check, `latest.sh`.** Written after publishing, on the operator's
word, from the checks the build had run by hand, and installed as the seventh
release tool. `release-tools/latest.sh [TREE]` compares the release's Go
(`GO`, `/usr/local/go/bin/go` by default) with the first line of
`https://go.dev/VERSION?m=text`, as `bump-go.sh` reads it, then runs `go list
-m -u` on every module `go.mod` requires, in a copy of `go.mod` and `go.sum`.
Each one behind is named above its newest, and it exits 1. It also stops when
it cannot check: no `go.mod` and `go.sum`, go.dev or the module proxy unread,
`GO` unrunnable. `baseline.sh` runs it on the clone, into `latest.txt` beside
the baseline's logs, and stops before the build when it fails. Not counted: a
module only the graph names, a new major, and uv, ty, and ruff, which
`bump-uv.sh` keeps and karvi does not use.

**Executed.** `examples.sh` on the installed tools (the `[n]` and `exit=`
lines are its labels, the others `latest.sh`'s and `baseline.sh`'s):

```text
[1] the tree at 83a321d
== Go: /usr/local/go/bin/go against go.dev
go                               go1.27.3                               newest
== the 7 modules /home/neteng/karvi/karvi/go.mod requires
github.com/scrapli/scrapligo     v1.4.2                                 newest
github.com/yuin/goldmark         v1.8.6                                 newest
golang.org/x/crypto              v0.58.0                                newest
golang.org/x/sys                 v0.49.0                                newest
golang.org/x/term                v0.47.0                                newest
github.com/creack/pty            v1.1.24                                newest
github.com/sirikothe/gotextfsm   v1.2.0                                 newest
latest: Go and every module at their newest
exit=0
[4] Go 1.27.2 as the release's Go (fetched by GOTOOLCHAIN into /dev/shm/r341/ex-installed/gocache)
== Go: /dev/shm/r341/ex-installed/gocache/golang.org/toolchain@v0.0.1-go1.27.2.linux-amd64/bin/go against go.dev
go                               go1.27.2                               behind
                                 go1.27.3                               newest: sudo bump-go.sh
...
latest: 1 behind; move each to its newest, with its CHANGELOG entry, and run the baseline again
exit=1
[5] go.dev unreachable (an HTTPS proxy on a closed port)
curl: (7) Failed to connect to go.dev port 443 via 127.0.0.1 after 0 ms: Could not connect to server
latest: go.dev's newest Go unread
exit=1
[7] baseline.sh with a source whose dev is karvi-v0.34.0
== Go: /usr/local/go/bin/go against go.dev
go                               go1.27.3                               newest
== the 7 modules /dev/shm/r341/ex-installed/j/base/karvi/go.mod requires
github.com/scrapli/scrapligo     v1.4.2                                 newest
github.com/yuin/goldmark         v1.8.6                                 newest
golang.org/x/crypto              v0.26.0                                behind
                                 v0.58.0                                newest
golang.org/x/sys                 v0.23.0                                behind
                                 v0.49.0                                newest
golang.org/x/term                v0.23.0                                behind
                                 v0.47.0                                newest
github.com/creack/pty            v1.1.23                                behind
                                 v1.1.24                                newest
github.com/sirikothe/gotextfsm   v1.0.1-0.20200816110946-6aa2cfd355e4   behind
                                 v1.2.0                                 newest
latest: 5 behind; move each to its newest, with its CHANGELOG entry, and run the baseline again
baseline: stopped before the build; /dev/shm/r341/ex-installed/j/base/latest.txt
exit=1
```

A folder with no `go.mod` and the module proxy unreachable each exit 1 as
well, the first with `latest: …: no go.mod and go.sum`, the second with `go`'s
own lines and `latest: the module proxy unread`. A full draft baseline on
`83a321d` went on past the check through the tests and the suites; the release
verifier failed only at the package, as it does on any released commit, which
holds no `## Unreleased` block.

**The sequence, as run**, from the archive at 15:12 to the published check at
18:25 (UTC; 11:12 to 14:25, EDT):

- 15:12:48, the archive's mirror fetched to `d7ea8db`.
- 15:13:01 to 15:22:37, the baseline on a clean clone of `d7ea8db`: gofmt,
  make, and the release verifier exit 0 each; moot after the module move.
- 15:46:57, the module move and the three adaptations: `36b3ee4`.
- 15:47:14 to 15:48:29, the baseline on a clone of `36b3ee4`: the release
  verifier exit 1 at the heartbeat test. The first stop for the operator.
- 17:11:55, the heartbeat test mended: `3e4af95`.
- 17:12:05 to 17:20:44, the baseline on a clone of `3e4af95`: gofmt, make,
  the release verifier with its package and container steps, exit 0 each.
- 17:21:17 to 17:22:07, the release-identity build, the compatibility
  example, and 1/3: the build `fNsX8VA8zKCBF5ctuqyS` by go1.27.3; the 0.34.0
  daemon drained idle, refusing busy; `59ee9d9`.
- 17:22:18 to 17:24:19, the core evidence: `TestParallelHalt` failed. The
  second stop for the operator.
- 17:30:34, the parallel-halt test mended: `80f2032`.
- 17:30:40 to 17:32:35, the core evidence: 1,079 named tests across 92
  packages, vet 0, both socket lengths exit 0.
- 17:33:39, the documents: `bb7d376` (2/3).
- 17:33:45 to 17:42:12, the remaining evidence: the shipped checks exit 0, the
  release verifier exit 0 with the nineteen suites, the package, and its
  container test, the checksums unchanged by its rebuild; the replay skipped.
- 17:42:50, 3/3, the tag, `main`: `83a321d`, `karvi-v0.34.1`, `main`
  fast-forwarded from `26a45c8`.
- 17:42:56 to 17:49:02, the artifacts: the bundle reproducible byte for byte
  and verified from its own archive; the package reproducible and checked
  against the extraction; 39,758,258 and 6,491,586 bytes.
- 17:49:14 to 17:49:26, the package installed in a throwaway `ubuntu:26.04`:
  `apt install` exit 0; the four installed executables `CHECKSUMS.sha256`'s;
  `karvi-audit --help` exit 0; 22 files under `/usr/share/karvi`. The stop for
  the operator's word.
- 18:24:12 to 18:25:28, the push, the site, the GitHub release: `dev`, `main`,
  and the tag pushed; `pages.sh` pushed the release's site (`d83610d`), built,
  its 52 files 200 and its footer `karvi-v0.34.1`; release `karvi-v0.34.1`
  with the five assets, marked latest; the assets downloaded back match.

**Executed.** The compatibility example's turning points
(`release/evidence/ipc-schema-compat.log`) and the published state:

```text
[3] the client exercises a run beside the idle daemon: drained, replaced
exit=0
-- stderr
daemon drained version=0.34.0 build=Tk7LptpG6De_7CGUjfqI
daemon started socket=/dev/shm/r341/compat/base/socket/d.sock
pid 1155014 gone
[6] the client exercises a run beside the busy daemon: refused, drained
exit=112
-- stderr
daemon_draining: 1 job running; none submitted; retry when it exits, or --no-daemon
  daemon build Tk7LptpG6De_7CGUjfqI 0.34.0
  client build fNsX8VA8zKCBF5ctuqyS 0.34.1
[8] the older executable's job ends; its daemon exits after it
the older run exit=0
pid 1155115 gone
$ gh api repos/robert-patrick-texas/karvi/releases/latest
latest: karvi-v0.34.1 draft=false prerelease=false assets=5
$ sha256sum -c karvi-v0.34.1-artifacts.sha256    # the assets downloaded back
karvi-v0.34.1-source-linux-amd64.tar.gz: OK
karvi_0.34.1_amd64.deb: OK
```

**Found on the way.**

- `karvi` is 61,440 bytes larger; `karvi-askpass`, `karvi-prune`, and
  `karvi-audit` keep 0.34.0's sizes, with other bytes; the bundle is 119,962
  bytes larger and the package 26,078.
- The module metadata of the four executables names Go 1.27.3 and the five
  modules' new versions; the default configuration was regenerated to
  0.34.0's bytes, since no key changed. 3/3 carries nine evidence files.
- `TMPDIR=/var/tmp` puts `t.TempDir()` on the root disk, where an fsync costs
  tens of milliseconds and at times over a hundred; tests that take no time
  race the Go scheduler on a loaded host. A test waits on a condition, never
  a fixed time.
- In the throwaway container `man karvi-audit` has no page, as in chapters 67,
  70, and 73: the minimal image leaves out `/usr/share/man`, and the package
  carries `karvi-audit.1.gz` (`dpkg-deb -c`).
- `gh release view` has no field saying a release is the latest; `gh api
  repos/robert-patrick-texas/karvi/releases/latest` answers it.

The evidence is kept beside the tree (`release-design-evidence/v0341-*`: the
timeline, the baselines, the build and its evidence, the module move's
`v0341-dependencies/`, and the two tests' measurements, patches, overlays,
and mutation; `latest-check-2026-10-20/`: the script, `baseline.sh` and its
patch, the examples, and the full draft baseline).

## 76. The operator's folder, `--record=PATH` (2026-10-20)

The operator reviewed how `--record=PATH` applies to `login`. Given
`--record=./`, karvi made a day folder in the working directory and named the
files by the time, `./261020/router1-184652.log` beside its metadata. The
operator asked for PATH to be taken as meant, the working directory for `.`
and `./`, another path created when it does not exist; for the files to take
the device's name, `router1.log`, with the time added only when that name is
taken; and for a refusal when that name is taken too.

**What it gains.** A recorded login lands in the folder the operator named,
under a name the operator looks for: `--record=.` writes `router1.log` where
the operator stands. It waits on nothing.

**The tree before.** `--record=PATH` took the place of `transcript.root`
alone, so the configured tree's layout came with it:
`PATH/YYMMDD/<device>-HHMMSS.log` beside `<device>-HHMMSS.meta.jsonl` (the
metadata's extension by `transcript.metadata-format`), either name taken
moving both to `.1`, `.2`. The day folder serves `karvi-prune`, which walks
the transcript trees alone and never a `--record=PATH` folder. README's
example `karvi login router1 --record=./router1.log` made a folder named
`router1.log`; `Destination`'s comment, the refusal's text, and the suite's
comment still said `YYYY-MM-DD` for `YYMMDD`.

**The review.** The proposal agreed, with three points raised:

- **Scope.** `--record=PATH` alone; a bare `--record` keeps the day folder
  and `<device>-HHMMSS`, since prune walks day folders and a shared tree holds
  many sessions a day.
- **The second name carries the date.** A folder without day folders spans
  days: with the time alone, Monday's `router1-184652.log` would refuse a
  Tuesday session started at 18:46:52. With the date, a refusal means two
  sessions to one device started in the same second into the same folder.
- **The pair moves together.** Either name taken moves both, and each name
  is created exclusively, so a file of the operator's in PATH, a `crun
  --fs=.log` collection's `router1.log`, is never changed.

`.` and `./` need no case of their own: PATH is used as given.

**The rule, agreed.** In simple terms:

- `--record=PATH` writes straight into PATH, with no day folder; PATH is
  created if missing.
- Names are `router1.log` and `router1.meta.jsonl`.
- If either is taken: `router1-261020-184652.log` and
  `router1-261020-184652.meta.jsonl`.
- If either of those is taken: refused, and nothing is written.
- A bare `--record` is unchanged.

The refusal, agreed with the build: `transcript_name_taken`, exit 111 (the
output class), retryable, since a session started a second later has a free
second name; the message names the folder, then `; retry`, with the taken
names stacked under it. `transcript_path_not_directory` reads
`--record=PATH; name a folder`, its old text naming `<PATH>/YYYY-MM-DD/`.

**Executed.** `record-lab.sh`: six recorded logins of `router1` from one
working directory under a 100 by 30 terminal, a fake system transport
printing `router1#` and ending a second later, every place under the lab. The
`[n]`, `exit=`, and `--` lines are the script's; the folder listings are
`find`'s, mode and path; the rest is karvi's, each session's header and the
fake's prompt left out. The released 0.34.1, cases 1 and 3:

```text
[1] karvi login --record=. router1
exit=0
! transcript=/dev/shm/rp/released/work/261020/router1-201657.log
! transcript=/dev/shm/rp/released/work/261020/router1-201657.log
drwxr-x--- 261020
-rw-r----- 261020/router1-201657.log
-rw-r----- 261020/router1-201657.meta.jsonl
[3] karvi login --record=./new/sub router1
exit=0
! transcript=/dev/shm/rp/released/work/new/sub/261020/router1-201701.log
! transcript=/dev/shm/rp/released/work/new/sub/261020/router1-201701.log
drwxr-x--- sub
drwxr-x--- sub/261020
-rw-r----- sub/261020/router1-201701.log
-rw-r----- sub/261020/router1-201701.meta.jsonl
```

A lab build of the change, every case (in case 5 the script had taken
`router1.log` and the second name of each of the next 30 seconds):

```text
[1] karvi login --record=. router1
exit=0
! transcript=/dev/shm/rp/new/work/router1.log
! transcript=/dev/shm/rp/new/work/router1.log
-rw-r----- router1.log
-rw-r----- router1.meta.jsonl
[2] karvi login --record=. router1
exit=0
! transcript=/dev/shm/rp/new/work/router1-261020-201633.log
! transcript=/dev/shm/rp/new/work/router1-261020-201633.log
-rw-r----- router1-261020-201633.log
-rw-r----- router1-261020-201633.meta.jsonl
-rw-r----- router1.log
-rw-r----- router1.meta.jsonl
[3] karvi login --record=./new/sub router1
exit=0
! transcript=/dev/shm/rp/new/work/new/sub/router1.log
! transcript=/dev/shm/rp/new/work/new/sub/router1.log
drwxr-x--- sub
-rw-r----- sub/router1.log
-rw-r----- sub/router1.meta.jsonl
[4] karvi login --record=./coll router1
exit=0
! transcript=/dev/shm/rp/new/work/coll/router1-261020-201637.log
! transcript=/dev/shm/rp/new/work/coll/router1-261020-201637.log
-rw-r----- router1-261020-201637.log
-rw-r----- router1-261020-201637.meta.jsonl
-rw-rw-r-- router1.log
-- coll/router1.log: collected
[5] karvi login --record=./full router1
exit=111
transcript_name_taken: /dev/shm/rp/new/work/full; retry
  router1.log
  router1-261020-201639.log
-- full holds 31 files, none .meta.jsonl: 0
[6] karvi login --record router1
exit=0
! transcript=/dev/shm/rp/new/state/transcripts/261020/router1-201639.log
! transcript=/dev/shm/rp/new/state/transcripts/261020/router1-201639.log
drwxr-x--- 261020
-rw-r----- 261020/router1-201639.log
-rw-r----- 261020/router1-201639.meta.jsonl
```

In case 3 both `new` and `sub` were created 0750, `output.directory-mode`'s
default. Neither build left a `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`,
`/dev/shm/karvi`, or `~/.local/share/karvi`.

**Why this way.**

- An operator who names a folder means that folder, and the device's name is
  the one looked for; the time joins it only when the name is taken.
- The day folder and the time in every name belong to the configured tree,
  which prune walks and many sessions share.
- Each name is claimed by exclusive create, as before, so a refusal is the
  claim's own answer and no check races another session.

**Not taken.** The configured layout under PATH, the day folder and the time
in every name, where the operator named the place. `<device>-<HHMMSS>` as the
second name: the cross-day refusal. The session ID as the second name
(`router1-261020-184652-k3`): never taken, and longer. `.1`, `.2` after the
second name: the operator chose the refusal.

**Found on the way.**

- The refusal leaves the session ID's empty `.id` claim in the scoreboards
  folder, as every activity does: an activity never removes its claim, and
  each removes its operator's claims of earlier days, so no ID is handed out
  twice. PATH holds nothing of the refused session.
- groff ends a sentence at a line ending in `.`, so the man page's
  `--record=.` at a line's end took two spaces after it; `\&` keeps one.

**Built.** `transcript.Destination` holds the root, the folder a session
records into (`<root>/YYMMDD`, or PATH), and whether PATH chose it; `Claim`
takes the names in order and names, under PATH, each one found taken.
`transcript_name_taken` is registered and in ERROR-CODES.
`TestClaimInChosenFolder`: PATH created with its parents, the device's name,
the second name in the effective timezone (`America/New_York`, a start at
02:46:52 UTC the 21st named `261020-224652`), the refusal and its stacked
names, an operator's `edge.log` left as it was, and a taken metadata name
alone moving the pair. The transcript suite records into PATH, a second name,
the refusal with nothing written, and `--record=.`; on the released 0.34.1 it
fails at the PATH case, where the day folder is. LOGIN-TRANSCRIPTS and
`karvi-login(1)`'s TRANSCRIPTS state the layout, DESIGN the rule with its why
and not-taken forms, FILES the PATH pair, README's example records into the
working directory, and the CHANGELOG's `Unreleased` block has the change
(`bb52d41`, `d705805`).

**Executed.** gofmt, vet, `go test -count=1 ./...` (72 packages), and `make
generated-clean` on the final tree (`d705805`); all 19 suites on a lab build
of it (`run_suites`, `KARVI` the lab build, `TMPDIR=/var/tmp`, 232 seconds).
None left a `/tmp/karvi-<uid>`, `/var/tmp/karvi-<uid>`, `/dev/shm/karvi`,
`~/.local/share/karvi`, or karvi process.

**Closed.** The evidence is kept beside the tree
(`release-design-evidence/record-path-2026-10-20`: the decision, the lab
script and its output on both builds, the suite's runs on both, and the test,
vet, and battery logs).
