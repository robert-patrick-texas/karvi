#!/usr/bin/env bash
# Build and verify an official karvi release, VERSION's number (both
# transports), from an authenticated vendored dependency tree. Once bin/ is
# built, the tests, vet, the race run, the suites, and the package run
# beside each other (run_lanes, scripts/lib/suites.sh); KARVI_SUITE_LANES=1
# runs them one after another.
set -euo pipefail
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

command -v go >/dev/null 2>&1 || { echo 'go is required' >&2; exit 1; }
[[ -s go.sum ]] || { echo 'go.sum is missing; run make deps on an approved connected builder' >&2; exit 1; }
[[ -s vendor/modules.txt ]] || { echo 'vendor/modules.txt is missing; run make vendor' >&2; exit 1; }

# The verifier's own folder under the temp root (test_tmp,
# scripts/lib/exit.sh), after a look for test folders an earlier run left
# there. TMPDIR and GOTMPDIR point into it, so the temporary files of the
# build, the Go runs, and the package land in it. It is removed at the exit,
# passed, failed, or interrupted, after the lanes stop. The suites keep the
# temp root: inside this folder, a suite's scratch would pass the askpass
# socket's bound. Each suite removes its own folder. A refused test prefix
# (test_prefix) and a TMPDIR too long for the suites (suites_tmpdir_fits)
# are refused first, before anything else. The prefix in force is
# exported, so every script and Go test of the run takes the same.
. "$ROOT/scripts/lib/exit.sh"; . "$ROOT/scripts/lib/suites.sh"
KARVI_TEST_PREFIX=$(test_prefix) || exit 1
export KARVI_TEST_PREFIX
suites_tmpdir_fits || exit 1
# One of karvi's places of the operator's own that is there already hides a
# test that would make it, so the host is refused. The shared places of an
# installed karvi are compared, below, and pass (scripts/lib/host.sh).
. "$ROOT/scripts/lib/host.sh"
home=$(host_passwd_home)
host_places_clean "$home" || exit 1
test_tmp_check
TMP=$(test_tmp verify); T=${TMP#/tmp/}
cleanup() { rm -rf "/tmp/${T:?}"; }
on_exit cleanup
suites_tmpdir=${TMPDIR:-/tmp}
TMPDIR=$TMP GOTMPDIR=$TMP
export suites_tmpdir TMPDIR GOTMPDIR

# The native transport is karvi's connection with the host-key policy in the
# handshake, under karvi's device session, with no ssh-keyscan.
grep -q 'HostKeyCallback' internal/transport/native/dial.go
grep -q 'hostkey.Verify' internal/transport/native/dial.go
grep -q 'devsession.Open' internal/transport/native/native.go
if grep -Eq 'CompareInsecure|InspectRemote|ssh-keyscan|os/exec' internal/transport/native/*.go; then
  echo 'the native transport runs a subprocess or ssh-keyscan' >&2
  exit 1
fi

# Go source formatting: gofmt lists nothing outside the vendor tree.
unformatted=$(find . -path ./vendor -prune -o -name '*.go' -type f -print | xargs gofmt -l)
[[ -z "$unformatted" ]] || { echo "gofmt would change:" >&2; echo "$unformatted" >&2; exit 1; }

go mod verify
# The host's shared places and karvi's places under the passwd home must be
# as they were after the tests, the suites, and the package
# (scripts/lib/host.sh).
host_before=$(host_places "$home")
# The commit is the Makefile's: COMMIT from the environment when set (a
# release's source-release-vVERSION), else the checkout's.
make build
# A host whose configuration reaches karvi is refused before the first
# karvi run, the build's (scripts/lib/host.sh).
. "$ROOT/scripts/lib/json.sh"
host_config_clean ./bin/karvi-linux-amd64

# Each output is read whole before it is checked: under pipefail a reader
# that stops early, as grep -q does, leaves karvi's next write to a closed
# pipe, and karvi's SIGPIPE fails the line on a loaded host (--version
# writes its transports a line at a time; docs/EXAMPLES.md chapter 98).
version_json=$(./bin/karvi-linux-amd64 version --format json)
version_text=$(./bin/karvi-linux-amd64 --version)
[[ $(json_get - version <<<"$version_json") == "$(cat VERSION)" ]] \
  || { echo "bin/karvi-linux-amd64 is not version $(cat VERSION)" >&2; exit 1; }
[[ $(json_get - 'ssh_transports.*.id' <<<"$version_json") == $'native\nsystem' ]] \
  || { echo 'bin/karvi-linux-amd64 does not name the native and system transports' >&2; exit 1; }
grep -qx '  native: compiled-in' <<<"$version_text" \
  || { echo 'bin/karvi-linux-amd64 --version names no compiled-in native transport' >&2; exit 1; }
# The executable names its build, the Go build ID's last part: without it
# its daemon would refuse to start (docs/EXAMPLES.md chapter 57, issue 8).
build=$(json_get - build <<<"$version_json")
[[ ${#build} -eq 20 ]] || { echo "bin/karvi-linux-amd64 names no build (build: $build)" >&2; exit 1; }
for command in login command cmd run daemon config watch version; do
  ./bin/karvi-linux-amd64 "$command" --help >/dev/null
done
# The package's directory, in the verifier's folder: the tree gains nothing.
deb_dist=$TMP/deb
mkdir "$deb_dist"
# The canary suite needs bin/secret-scan, so the tools build comes before
# the lanes.
make tools-build
# The lanes, each printed whole in this order once all have ended. None
# writes what another reads: the Go runs write Go's build cache, each suite
# and the package step a folder of its own; the tree and bin/ stay as they
# are.
# The suites are the one list of scripts/lib/suites.sh; the parity suite
# builds the fake device from the tree. The package of this tree
# (docs/EXAMPLES.md chapter 43) comes before the checksums are rewritten:
# under a release's heading bin/ is the build CHECKSUMS.sha256 lists, on the
# dev line a build of its own identity. It is built into the directory
# above, checked against the tree, and tested as root in a container
# (karvi-sysutil, the template unit, the service account's daemon; chapter
# 57, issue 16).
export deb_dist
# shellcheck disable=SC2016 # the lane's shell expands them
run_lanes \
  'go test' 'go test -count=1 -mod=vendor ./...' \
  'go vet' 'go vet -mod=vendor ./...' \
  'go test -race' 'go test -race -count=1 -mod=vendor ./...' \
  'the suites' 'export TMPDIR="$suites_tmpdir" && . ./scripts/lib/exit.sh && . ./scripts/lib/suites.sh && run_suites' \
  'the package' 'DIST="$deb_dist" make deb && ./scripts/check-deb.sh "$deb_dist"/karvi_*_amd64.deb "$PWD" && ./scripts/sysutil-smoke-test.sh "$deb_dist"/karvi_*_amd64.deb'
host_places_unchanged "$home" "$host_before"
# The checksums last: make checksums rebuilds bin/secret-scan, which the
# canary suite runs and the package step reads.
make checksums
printf 'karvi native release verification passed\n'
