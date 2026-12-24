#!/bin/sh
# Verify the included executables and their source without rebuilding them.
# The tests and tools run offline from the vendor tree, and the smoke suites
# run against bin/ as shipped. scripts/verify-release.sh is the verifier that
# builds from source. The checks of
# the shipped bytes themselves are scripts/verify-shipped.sh, run first; the
# suites are scripts/lib/suites.sh, the one list both verifiers run. The
# tests, vet, and the suites run beside each other (run_lanes, in
# suites.sh); KARVI_SUITE_LANES=1 runs them one after another.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

# The verifier's own folder under the temp root (test_tmp,
# scripts/lib/exit.sh), after a look for test folders an earlier run left
# there. TMPDIR and GOTMPDIR point into it, so the temporary files of the
# checks and the Go runs land in it. It is removed at the exit, passed,
# failed, or interrupted, after the lanes stop. The suites keep the temp
# root: inside this folder, a suite's scratch would pass the askpass
# socket's bound. Each suite removes its own folder. A refused test prefix
# (test_prefix) and a TMPDIR too long for the suites (suites_tmpdir_fits)
# are refused first, before anything else. The prefix in force is
# exported, so every script and Go test of the run takes the same.
. "$ROOT/scripts/lib/exit.sh"; . "$ROOT/scripts/lib/suites.sh"
KARVI_TEST_PREFIX=$(test_prefix) || exit 1
export KARVI_TEST_PREFIX
suites_tmpdir_fits || exit 1
test_tmp_check
TMP=$(test_tmp verify); T=${TMP#/tmp/}
cleanup() { rm -rf "/tmp/${T:?}"; }
on_exit cleanup
suites_tmpdir=${TMPDIR:-/tmp}
TMPDIR=$TMP GOTMPDIR=$TMP
export suites_tmpdir TMPDIR GOTMPDIR

./scripts/verify-shipped.sh

# Lint each script with the interpreter its first line names: bash scripts
# use arrays, which /bin/sh (dash) cannot parse.
for script in scripts/*.sh; do
  case "$(head -1 "$script")" in
    '#!/bin/bash'*|'#!/usr/bin/env bash'*) bash -n "$script" ;;   # either bash shebang: sh -n rejects bash syntax
    *) sh -n "$script" ;;
  esac
done
# Go source formatting: gofmt lists nothing outside the vendor tree.
unformatted=$(find . -path ./vendor -prune -o -name '*.go' -type f -print | xargs gofmt -l)
[ -z "$unformatted" ] || { echo "gofmt would change:" >&2; echo "$unformatted" >&2; exit 1; }
[ -s vendor/modules.txt ] || { echo 'vendor/modules.txt is missing; run make vendor' >&2; exit 1; }
# The host's shared places and karvi's places under the passwd home must be
# as they were after the tests and the suites: no test or suite writes to
# the host's shared trees or scoreboard directory, or to the operator's own
# private root or configuration (scripts/lib/host.sh). verify-shipped.sh
# has already refused a host whose configuration reaches karvi; the call
# stands here as in every script sourcing host.sh.
. "$ROOT/scripts/lib/json.sh"; . "$ROOT/scripts/lib/host.sh"
host_config_clean ./bin/karvi-linux-amd64
home=$(host_passwd_home)
host_before=$(host_places "$home")

GOTOOLCHAIN=local go run -mod=vendor ./tools/configgen \
  -schema "$TMP/config-schema.json" -reference "$TMP/reference.toml"
cmp schema/config-schema.json "$TMP/config-schema.json"
cmp configs/reference.toml "$TMP/reference.toml"
GOTOOLCHAIN=local go run -mod=vendor ./tools/errorcodegen \
  -output "$TMP/ERROR-CODES.md"
cmp docs/ERROR-CODES.md "$TMP/ERROR-CODES.md"
GOTOOLCHAIN=local go run -mod=vendor ./tools/mangen -dir "$TMP/man"
for f in "$TMP"/man/*; do cmp "packaging/man/${f##*/}" "$f"; done
# The lanes, each printed whole in this order once all have ended. None
# writes what another reads: the Go runs write Go's build cache, and each
# suite a folder of its own; the tree and bin/ stay as they are. The suites
# are the one list of scripts/lib/suites.sh (the canary suite needs
# bin/secret-scan, shipped beside the executables; the parity suite builds
# the fake device from the tree).
# shellcheck disable=SC2016 # the lane's shell expands it
run_lanes \
  'go test' 'GOTOOLCHAIN=local go test -count=1 -mod=vendor ./...' \
  'go vet' 'GOTOOLCHAIN=local go vet -mod=vendor ./...' \
  'the suites' 'export TMPDIR="$suites_tmpdir" && . ./scripts/lib/exit.sh && . ./scripts/lib/suites.sh && run_suites'
host_places_unchanged "$home" "$host_before"

echo 'bundle verification: pass (the executables as shipped; devices not qualified here)'
