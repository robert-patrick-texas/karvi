# Contributing

karvi is a Go program for network operations against Cisco IOS XE and similar
devices: interactive login, one-device commands, and governed concurrent runs
through a per-operator daemon. [`docs/DESIGN.md`](docs/DESIGN.md) states the
settled decisions and why; [`docs/OPERATIONS.md`](docs/OPERATIONS.md) and the
guides beside it say how it is used; the code and its tests are the reference
for what it does.

## Principles a change must keep

Truthful accounting (every device and command ends in exactly one recorded
state, and the counts partition the total), no silent policy bypass (a value the
reader cannot honour is refused, never ignored), one mechanism per concern,
secret-safe diagnostics (no secret in a log, a record, a message, or a debug
line), deterministic selection, and bounded concurrency. [`docs/DESIGN.md`
section 1](docs/DESIGN.md#1-principles) spells each out with its reasons.

Do not add a credential fallback, a transport fallback, an automatic command
retry, or a compatibility alias without a decision recorded in
[`docs/DESIGN.md`](docs/DESIGN.md). Do not log a secret to make a test easier.
Fixtures use conspicuous non-production sentinels.

## Building and testing

Go is the only build dependency; `vendor/` carries every module, so the
build needs no network. `make build` produces the executables under `bin/`;
`make test` and `make vet` run the Go tests and vet; `make generate` writes
the generated files (the reference configuration, the configuration schema,
the error catalogue) from the registries, and `make generated-clean` fails
when they are stale. `make fmt` formats. `make html` writes the
documentation as HTML beside the tree (`../html`, by `tools/md-to-html`);
`go test` converts the tree too, so a link between documents that does not
resolve fails it, and a new document waits for its line in the converter's
table.

The executable suites live under `scripts/` and run against a built
executable named by `KARVI` (default: the tree's `bin/karvi-linux-amd64`);
`scripts/lib/suites.sh` runs them all in lanes at once with `run_suites`.
Every suite keeps its state under its own work directory and never touches the
host's shared places or the operator's own. `scripts/verify-release.sh` is the release's verifier
and `scripts/verify-bundle.sh` verifies a shipped bundle as bytes.

Verification is proportionate to the change: gofmt, vet, and build for a
comment; `go test ./...` and `generated-clean` for code or generator inputs;
the full battery of tests and suites for a change of behaviour or at the
end of a body of work.

## Writing code

Exported identifiers carry useful Go documentation. Non-obvious invariants,
security boundaries, record cardinality, and failure precedence carry comments
that explain why, not only what. New behaviour comes with table-driven tests
and, where it settles a design question, an entry in
[`docs/DESIGN.md`](docs/DESIGN.md) and a chapter in
[`docs/EXAMPLES.md`](docs/EXAMPLES.md) recording the session that built it: what
it gains, the rule, the executed example, what was not taken.

Every distinct error cause has its own registered code in
`internal/errorcodes`; a test fails the build when a code is emitted but not
registered or registered but not emitted. A configuration key is a row of
the registry in `configschema`, with its range on the row; a key that leaves
the registry is refused as any unknown key.

A script reads JSON through `scripts/lib/json.sh` (`json_get`, `json_has`,
`json_is` for one document; `jsonl_records` for a `.jsonl` stream's command
records, one line each, the values asked for tab-separated) and never by
matching a file's text, which `scripts/lib/json-test.sh` fails on (a grep,
sed, or awk whose pattern names a JSON key, or a JSON stream piped into
one); a must-not-appear check stops the script, through
`absent` in `scripts/lib/lab.sh` or `! ... || fail`, rather than relying on a
negated pipeline. A Go test that
needs a value from a `.json` file decodes it. A script sets its cleanup
through `on_exit` in `scripts/lib/exit.sh`, which runs it once at any end and
ends the script at a signal; `scripts/lib/exit-test.sh` fails on a trap of
its own on EXIT. A script makes its folder under the temp root through
`test_tmp NAME` there: the test prefix, `NAME.`, and a random part. The
temp root is `TMPDIR`: `/tmp`, or a folder below it; `test_tmp` refuses any
other. `test_tmp NAME /dev/shm` makes the folder there. The prefix is
`KARVI_TEST_PREFIX`, by default `karvitest.`; `test_prefix` returns it, or
refuses it. Each remove in a script, the `Makefile`, or `packaging/` begins
with its fixed folder, written out, and guards each variable after it:
`T=${TMP#/tmp/}`, then `rm -rf "/tmp/${T:?}/base"`. A blank variable then
stops the command: `"$TMP/base"` with `TMP` empty is `/base`.
`scripts/lib/lab-test.sh` fails on any other remove, but the few it lists
with their reason. `exit-test.sh` fails on another `mktemp`, on a temp path
written by hand, or on the default written in a shell file other than
`exit.sh`. A Go test names such a folder through `testdir.Pattern`, and
`TestTempRootNames` fails on a literal name, or on the default written
outside `internal/testdir/testdir.go`. A suite or lab stops its daemon
through `daemon_stop_force` in `scripts/lib/lab.sh` (`daemon stop --force`,
then the socket's wait; a status the caller acts on, never an exit) and its
fake through `fake_stop`,
and reads its daemon's pid through `daemon_pid`; it builds its helpers
through `lab_build`, starts its fake through `fake_start`, finds its newest
job through `newest_job`, and writes its places (the private and shared
roots, the scratch, the control sockets, the spool, the scoreboards, the
capacity root, the audit file, the floor) through `lab_places` into a file
it passes first, `--config`, a row whose subject is another root or floor, or
whose scratch needs a shorter path, saying so on its line ("the row's own"); `scripts/lib/lab-test.sh` fails on
a `daemon stop` whose status is ignored, on one in a cleanup, on a daemon's
pid read elsewhere, on a copy of `absent`, on a bare negated pipeline, and
on a build, a fake's start, a newest-job lookup, or a place key outside
lab.sh. A suite whose rows go on
past a failure runs them through `row`, `row_open`, `fail`, and `finish` in
`scripts/lib/rows.sh`; `scripts/lib/rows-test.sh` fails on a copy of them
or a counted `fail` of a suite's own.
karvi takes its home from the passwd entry, not `$HOME`: a script whose
karvi runs must write nothing there compares karvi's places under that home
through `host_places` and `host_places_unchanged` in `scripts/lib/host.sh`.
Every suite, lab, and verifier calls `host_config_clean` there before it
makes anything, and `run_suites` before its lanes, so a host whose
configuration reaches karvi (a global or user file, an inherited `KARVI__`
variable) is refused, each one named; `scripts/lib/host-test.sh` fails on a
script sourcing host.sh, or a suite, that does not call it first.
A script that copies the tree tars it through `TREE_EXCLUDES` in
`scripts/lib/tree.sh`, which leaves out git's folder and what a checkout may
hold at its root that git ignores and no release publishes (a tool's
`.claude/`, and the working notes `STATUS.md`, `CLAUDE.local.md`, and
`local-notes/`). `scripts/check-deb.sh` skips the same names at the root
through `tree_kept` there. `scripts/lib/tree-test.sh` bundles a model tree
that holds each, checks `tree_kept` against the bundle, and fails on a
script's own `.git` exclude or a `check-deb.sh` without `tree_kept`.

A new command that ships lives in `cmd/NAME`. Its name goes in the
Makefile's `CMDS`; the build, the package, and the release read it. Four
files keep their own lists of the commands: `scripts/verify-shipped.sh`,
`scripts/install.sh`, `packaging/debian/rules`, and
`scripts/sysutil-smoke-test.sh`. The new command goes in every one of these
lists. `scripts/lib/lab-test.sh` fails when one of them differs from `CMDS`.
The package needs the command's manual page in `packaging/man/` and a
`statically-linked-binary` line in `packaging/debian/karvi.lintian-overrides`.
If either is missing, lintian fails the package in `scripts/check-deb.sh`.

## Branches and releases

Development happens on `main`. A release tags a commit there,
`karvi-vX.Y.Z`. A release ships a source bundle and a Debian package, with one
checksum file, `SHA256SUMS`, and its signature. The release tools
refuse a tree that holds anything git does not track. The one exception is
`bin/`: it must hold exactly the files and links that
`make build tools-build` writes. Breaking changes are accepted before 1.0: a
renamed option or removed key is not aliased, and every build replaces the
daemon. [`ROADMAP.md`](ROADMAP.md) lists what is open, in order.
