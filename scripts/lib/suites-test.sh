#!/bin/sh
# suites-test.sh [SHELL...]: under sh and bash, or each SHELL alone, as
# run_suites calls it, for its rows wait on signals and cleanups.
# The check of scripts/lib/suites.sh's lanes: a model verifier under sh and
# bash runs run_suites over model suites in as many lanes as suites.sh runs
# (a; b then c; then one model suite a lane: d, e, ...), in a scratch root
# whose library tests pass at once. At their end:
# each suite's output, lane by lane, status 0, and the verifier's signal
# traps as on_exit set them; a failing suite: its lane named, the lane's next
# suite not run, the run failed. A signal while the lanes run (HUP or INT to
# the verifier's group, as a terminal's hangup or Ctrl-C sends it; TERM to
# the verifier alone, as timeout(1) does): each running suite's cleanup run,
# no lane's process left, the output printed, the lane folder removed, and
# the verifier ended with 129, 130, or 143, its cleanup run once. A second
# Ctrl-C while the suites' cleanups run: ignored, each cleanup completed. A
# host whose configuration reaches karvi (a model karvi naming a file):
# refused, the file named, no suite run. A failing library test: named, no
# suite run. A verifier that has not sourced
# exit.sh: refused, no suite run. A suite in parts: each part's cases
# (ONLY), the rest (SKIP), and under KARVI_SUITE_LANES=1 the suite whole,
# once. A verifier whose own lanes (run_lanes) hold run_suites beside a
# model step: the output in order, a failing suite named twice, and a TERM
# that stops every lane at both levels and a process the step started in a
# session of its own. A step that outlives its TERM, its stray, and the
# stray it starts at the TERM: each killed, named, gone when the verifier
# ends. A process the lanes did not start, working in the lane folder: still
# running after a stop. rl_signal: no signal under a start that is not the
# process's own. run_lanes under KARVI_SUITE_LANES=1: its steps in order,
# the output live, stopped at the first failure, named. A TMPDIR over the
# limit (31 bytes under the default prefix, 38 under kt.): refused before
# any suite. A TMPDIR that test_tmp refuses: run_lanes fails, no step run. A
# refused prefix: refused before any suite. A prefix the
# verifier set without export: the suites take it. A test folder
# already in the temp root:
# one warning, from run_suites or from the verifier that runs it. Every run's environment
# is the row's own (env -i), never the operator's KARVI__ variables, and
# its look for test folders sees its own folder, never the host's /tmp;
# it takes the prefix in force (P).
# Over the tree: every suite of scripts/ but the container's in one lane,
# each case of a suite in parts in one part, and each verifier exporting
# the prefix in force, then refusing a long TMPDIR, before its folder and
# its build.
set -eu
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
. "$ROOT/scripts/lib/exit.sh"
SHELLS=${*:-sh bash}
TMP=$(test_tmp suites-test); T=${TMP#/tmp/}
P=$(test_prefix)
# shellcheck disable=SC2016 # the shell it starts expands it
DEF=$(env -u KARVI_TEST_PREFIX sh -c '. "$1"; test_prefix' sh "$ROOT/scripts/lib/exit.sh")
# A model suite ends once its row's folder is gone, so the removal ends any
# the test leaves running.
cleanup() { rm -rf "/tmp/${T:?}"; }
on_exit cleanup
failures=0
check() { # check NAME WANT GOT
  if [ "$2" = "$3" ]; then echo "suites lib: $1: pass"; else echo "suites lib: $1: FAIL: want [$2] got [$3]" >&2; failures=$((failures + 1)); fi
}

# The model's lanes, as many as suites.sh's: lane 1 model-a, lane 2 model-b
# then model-c, each other lane one model suite (SINGLES).
# shellcheck disable=SC1091 # suites.sh, its lanes read alone
REAL_LANES=$(. "$ROOT/scripts/lib/suites.sh" && printf '%s\n' "$RS_LANES")
LANES=$(printf '%s\n' "$REAL_LANES" | grep -c .)
SINGLES=$(echo d e f g h i j k l m n o q r s t u v w y z | tr ' ' '\n' | head -n "$((LANES - 2))" | tr '\n' ' ')
MODEL_LANES=$(printf 'model-a\nmodel-b model-c\n'; for m in $SINGLES; do echo "model-$m"; done)
# words FORMAT LETTER...: FORMAT for each letter, its %s the letter, joined
# by a space.
words() { wd_f=$1; shift; for wd_m in "$@"; do printf '%s\n' "$wd_f" | sed "s/%s/$wd_m/g"; done | tr '\n' ' ' | sed 's/ $//'; }

# The scratch root: the library under test, exit.sh, json.sh and host.sh, a
# stub for each library test run_suites runs first, which fails when the row
# names it, a model karvi whose configuration names CONFIGURED's file or
# none, the model suites, and the verifiers.
mkdir -p "$TMP/root/scripts/lib" "$TMP/root/bin"
ln -s "$ROOT/scripts/lib/suites.sh" "$ROOT/scripts/lib/exit.sh" "$ROOT/scripts/lib/json.sh" "$ROOT/scripts/lib/host.sh" "$TMP/root/scripts/lib/"
cat >"$TMP/root/bin/karvi-linux-amd64" <<'EOF'
#!/bin/sh
if [ -n "${CONFIGURED:-}" ]; then printf '{"sources":["%s"]}\n' "$CONFIGURED"; else printf '{"sources":null}\n'; fi
EOF
chmod +x "$TMP/root/bin/karvi-linux-amd64"
for t in "$ROOT"/scripts/lib/*-test.sh; do
  # shellcheck disable=SC2016 # the stub's shell expands them
  printf '#!/bin/sh\n[ "$FAIL" != "${0##*/}" ]\n' >"$TMP/root/scripts/lib/${t##*/}"
  chmod +x "$TMP/root/scripts/lib/${t##*/}"
done
# The model suite: its output, its group's id and a mark that it runs, then
# a wait until the row's stop file appears (at most 20 s), or a failure when
# the row names it. Under SLOW its cleanup marks its start and takes 0.5 s.
# The cases it was given, ONLY and SKIP, go to the row's cases file. The
# model step (model-x) starts a stray: a process in a session of its own,
# as a daemon a Go test launches, which marks a TERM and ends at it or at
# the stop file.
cat >"$TMP/model-suite.sh" <<'EOF'
#!/bin/sh
. ./scripts/lib/exit.sh
NAME=$(basename "$0" .sh)
cleanup() {
  if [ -n "$SLOW" ]; then echo "$NAME cleanup start" >>"$STATE/marks"; sleep 0.5; fi
  echo "$NAME cleanup" >>"$STATE/marks"
}
on_exit cleanup
echo "$NAME output"
echo "$NAME ONLY=[${ONLY:-}] SKIP=[${SKIP:-}]" >>"$STATE/cases"
test_prefix >"$STATE/$NAME.prefix"
ps -o pgid= -p $$ | tr -d ' ' >"$STATE/$NAME.group"
[ "$NAME" != model-x ] || setsid ./stray.sh &
: >"$STATE/$NAME.ready"
[ "$FAIL" != "$NAME" ] || exit 1
i=0
while [ -d "$STATE" ] && [ ! -e "$STATE/stop" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
echo "$NAME end" >>"$STATE/marks"
EOF
chmod +x "$TMP/model-suite.sh"
cat >"$TMP/root/stray.sh" <<'EOF'
#!/bin/sh
trap 'echo "stray cleanup" >>"$STATE/marks"; exit 143' TERM
ps -o pgid= -p $$ | tr -d ' ' >"$STATE/stray.group"
i=0
while [ -d "$STATE" ] && [ ! -e "$STATE/stop" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
EOF
chmod +x "$TMP/root/stray.sh"
for m in a b c p x $SINGLES; do ln -s "$TMP/model-suite.sh" "$TMP/root/scripts/model-$m.sh"; done
printf "RS_LANES='%s'\n" "$MODEL_LANES" >"$TMP/root/lanes.sh"
# The verifier, as a lane of the verifiers calls run_suites; its traps written
# before and after.
cat >"$TMP/root/verifier.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
trap >"$STATE/traps.before"
. ./scripts/lib/suites.sh
. ./lanes.sh
run_suites
trap >"$STATE/traps.after"
echo "verifier passed" >>"$STATE/marks"
EOF
# The verifier with the prefix a shell variable of its own, not exported.
cat >"$TMP/root/verifier-unexported.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
. ./scripts/lib/suites.sh
. ./lanes.sh
unset KARVI_TEST_PREFIX
KARVI_TEST_PREFIX=kvt.
run_suites
echo "verifier passed" >>"$STATE/marks"
EOF
# The same verifier without exit.sh, which run_suites's lanes need at their end.
cat >"$TMP/root/verifier-noexit.sh" <<'EOF'
set -eu
. ./scripts/lib/suites.sh
. ./lanes.sh
run_suites
echo "verifier passed" >>"$STATE/marks"
EOF
# The verifier as verify-release.sh runs its steps: its look for test
# folders first, then a model step (model-x) in a lane beside run_suites in
# another.
cat >"$TMP/root/verifier-steps.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
test_tmp_check
. ./scripts/lib/suites.sh
run_lanes 'the step' './scripts/model-x.sh' \
  'the suites' '. ./scripts/lib/exit.sh && . ./scripts/lib/suites.sh && . ./lanes.sh && run_suites'
echo "verifier passed" >>"$STATE/marks"
EOF
# A step that catches TERM and goes on, as a Go test binary that catches it
# and launches its next test's daemon: at the TERM it starts a late stray.
# Each stray runs in a session of its own and ignores TERM; the early one
# runs from the step's start. Each writes its pid and runs until the row's
# stop file appears (at most 20 s).
cat >"$TMP/root/stubborn.sh" <<'EOF'
#!/bin/sh
# shellcheck disable=SC2016 # the stray's shell expands them
stray() { setsid sh -c 'trap "" TERM; echo $$ >"$STATE/$1.pid"; i=0; while [ ! -e "$STATE/stop" ] && [ $i -lt 400 ]; do sleep 0.05; i=$((i + 1)); done' sh "$1" & }
trap 'stray late' TERM
echo $$ >"$STATE/step.pid"
stray early
i=0
while [ ! -e "$STATE/stop" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
EOF
chmod +x "$TMP/root/stubborn.sh"
# The verifier of the stubborn step, and the verifier of three steps, the
# first waiting for the row's go file (at most 5 s), the second failing.
cat >"$TMP/root/verifier-stubborn.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
. ./scripts/lib/suites.sh
run_lanes 'the stubborn step' './stubborn.sh'
EOF
cat >"$TMP/root/verifier-serial.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
. ./scripts/lib/suites.sh
# shellcheck disable=SC2016 # the step's shell expands them
run_lanes 'one' 'echo one; i=0; while [ ! -e "$STATE/go" ] && [ $i -lt 100 ]; do sleep 0.05; i=$((i + 1)); done' \
  'two' 'echo two; exit 3' \
  'three' 'echo three'
echo "verifier passed" >>"$STATE/marks"
EOF
# A verifier whose one lane waits for the row's stop file (at most 20 s):
# a process the lanes did not start watches its lane folder.
cat >"$TMP/root/verifier-observed.sh" <<'EOF'
set -eu
. ./scripts/lib/exit.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
. ./scripts/lib/suites.sh
# shellcheck disable=SC2016 # the lane's shell expands them
run_lanes 'the waiting step' 'i=0; while [ ! -e "$STATE/stop" ] && [ $i -lt 400 ]; do sleep 0.05; i=$((i + 1)); done'
EOF
# A caller that goes on after run_lanes fails, as one under || does: the
# status, and the signal traps before and after.
cat >"$TMP/root/verifier-refused.sh" <<'EOF'
. ./scripts/lib/exit.sh; . ./scripts/lib/suites.sh
cleanup() { echo "verifier cleanup" >>"$STATE/marks"; }
on_exit cleanup
trap >"$STATE/traps.before"
rc=0; run_lanes 'the step' 'echo "the step ran" >>"$STATE/marks"' || rc=$?
trap >"$STATE/traps.after"
echo "run_lanes $rc" >>"$STATE/marks"
EOF
# A caller of rl_signal: a process that runs, signalled under a start that
# is not its own, then under its own.
cat >"$TMP/root/signal.sh" <<'EOF'
. ./scripts/lib/exit.sh; . ./scripts/lib/suites.sh
sleep 30 & p=$!
rc=0; rl_signal TERM "$p:1" || rc=$?
if kill -0 "$p" 2>/dev/null; then alive=running; else alive=gone; fi
id=$(echo "$p" | rl_tag)
rc2=0; rl_signal TERM "$id" || rc2=$?
wait "$p" 2>/dev/null || :
if kill -0 "$p" 2>/dev/null; then alive2=running; else alive2=gone; fi
echo "another start: status $rc, $alive; its own: status $rc2, $alive2; tag ${id%%:*}=$p"
EOF
cd "$TMP/root"

# run SHELL FAIL [SIGNAL TARGET [again]]: one run of VERIFIER (verifier.sh
# when unset), its suites' files in the row's folder D. The verifier starts
# as a terminal's job; TARGET "group" signals its group, "verifier" the
# verifier alone, once every suite that runs at the start (FIRST's letters,
# less model-b when it fails) has marked it. "again": the suites' cleanups
# slow, and the same signal sent a second time once all have started.
# Without a signal the stop file ends the suites at once. After the
# verifier ends: the groups of the suites still running in D/left, then the
# stop file, and the test waits (at most 10 s) for those to end.
FIRST="a b $SINGLES"
run() {
  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  slow=
  [ "${5:-}" != again ] || slow=1
  terminal_job env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" FAIL="$2" SLOW="$slow" "$1" "./${VERIFIER:-verifier.sh}" >"$D/out" 2>"$D/err"
  pid=$!
  first=$FIRST
  [ "$2" != model-b ] || first=$(echo "$FIRST" | sed 's/\bb //')
  i=0
  for m in $first; do
    while [ ! -e "$D/model-$m.ready" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
  done
  if [ $# -ge 4 ]; then
    signal "$3" "$4"
    if [ -n "$slow" ]; then
      i=0
      while [ "$(grep -c ' cleanup start$' "$D/marks")" -lt "$(echo "$first" | wc -w)" ] && [ "$i" -lt 400 ]; do sleep 0.02; i=$((i + 1)); done
      signal "$3" "$4"
    fi
  else
    : >"$D/stop"
  fi
  status=0
  wait "$pid" || status=$?
  : >"$D/left"
  for g in "$D"/*.group; do
    [ -e "$g" ] || continue
    if kill -0 "-$(cat "$g")" 2>/dev/null; then basename "$g" .group >>"$D/left"; fi
  done
  : >"$D/stop"
  i=0
  while [ -s "$D/left" ] && [ "$i" -lt 200 ]; do
    still=
    while read -r m; do kill -0 "-$(cat "$D/$m.group")" 2>/dev/null && still=1; done <"$D/left"
    [ -n "$still" ] || break
    sleep 0.05; i=$((i + 1))
  done
}
signal() { # signal SIGNAL TARGET: to the verifier's group or the verifier
  if [ "$2" = group ]; then kill -s "$1" -- "-$pid"; else kill -s "$1" "$pid"; fi
}
lines() { # lines FILE: its lines on one, sorted when SORT is set
  if [ -n "${SORT:-}" ]; then sort "$1"; else cat "$1"; fi | tr '\n' ' ' | sed 's/ $//'
}
# The suites' own lines of the verifier's output: a lane's file also holds
# dash's "Terminated" when the TERM ends a suite's command, as it may or may
# not.
suite_lines() {
  grep -x 'model-[a-z] output' "$1" | tr '\n' ' ' | sed 's/ $//'
}
# A scratch row run straight, its folder D: row SHELL VERIFIER [VAR=VALUE...].
row() {
  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"; : >"$D/cases"; : >"$D/stop"
  row_sh=$1; row_v=$2; shift 2
  status=0
  env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" FAIL=none SLOW= "$@" "$row_sh" "./$row_v" >"$D/out" 2>"$D/err" || status=$?
}

# shellcheck disable=SC2086 # the letters
{
  ALL="a b c $SINGLES"
  end_out=$(words 'model-%s output' $ALL)
  end_marks="$(words 'model-%s cleanup model-%s end' $ALL) verifier cleanup verifier passed"
  fail_out=$(words 'model-%s output' a b $SINGLES)
  fail_marks="model-a cleanup model-a end model-b cleanup $(words 'model-%s cleanup model-%s end' $SINGLES) verifier cleanup"
  stopped="$(words 'model-%s cleanup' a b $SINGLES) verifier cleanup"
  stopped_out=$(words 'model-%s output' a b $SINGLES)
  again_marks="$(words 'model-%s cleanup model-%s cleanup start' a b $SINGLES) verifier cleanup"
}
mkdir -p "$TMP/stale/${P}old.ab12CD"
STALE="warning: test folders already exist:   $TMP/stale/${P}old.ab12CD An earlier test left them, or another test is running. When no test runs, remove them:   rm -rf /tmp/${T:?}/stale/${P:?}*"
check "the model runs as many lanes as suites.sh" "$LANES" "$(printf '%s\n' "$MODEL_LANES" | grep -c .)"
for sh in $SHELLS; do
  run "$sh" none
  check "$sh their end: status" 0 "$status"
  check "$sh their end: output lane by lane" "$end_out" "$(lines "$D/out")"
  check "$sh their end: marks" "$end_marks" "$(SORT=1 lines "$D/marks")"
  check "$sh their end: the traps after as before" "$(cat "$D/traps.before")" "$(cat "$D/traps.after" 2>/dev/null)"
  check "$sh their end: no lane folder" '' "$(ls -A "$D/tmp")"

  run "$sh" model-b
  check "$sh a failing suite: status" 1 "$status"
  check "$sh a failing suite: its lane named" 'suite lane 2 failed' "$(lines "$D/err")"
  check "$sh a failing suite: output" "$fail_out" "$(lines "$D/out")"
  check "$sh a failing suite: marks, model-c not run" "$fail_marks" "$(SORT=1 lines "$D/marks")"
  check "$sh a failing suite: no lane folder" '' "$(ls -A "$D/tmp")"

  for s in 'HUP group 129' 'INT group 130' 'TERM verifier 143'; do
    # shellcheck disable=SC2086 # the row's three words
    set -- $s
    name="$sh $1 to the $2"
    run "$sh" none "$1" "$2"
    check "$name: status" "$3" "$status"
    check "$name: each running suite's cleanup, the verifier's once" "$stopped" "$(SORT=1 lines "$D/marks")"
    check "$name: no lane left" '' "$(lines "$D/left")"
    check "$name: output printed" "$stopped_out" "$(suite_lines "$D/out")"
    check "$name: no lane folder" '' "$(ls -A "$D/tmp")"
  done

  row "$sh" verifier-refused.sh TMPDIR=/srv
  check "$sh a TMPDIR that test_tmp refuses: run_lanes fails, no step run" 'run_lanes 1 verifier cleanup' "$(lines "$D/marks")"
  check "$sh a TMPDIR that test_tmp refuses: its one line" 'TMPDIR="/srv" refused: not /tmp or a folder below it' "$(lines "$D/err")"
  check "$sh a TMPDIR that test_tmp refuses: the traps after as before" "$(cat "$D/traps.before")" "$(cat "$D/traps.after")"

  row "$sh" verifier.sh FAIL=lab-test.sh
  check "$sh a failing library test: status" 1 "$status"
  check "$sh a failing library test: named" 'lab-test.sh failed' "$(lines "$D/err")"
  check "$sh a failing library test: no suite run, the verifier's cleanup" 'verifier cleanup' "$(lines "$D/marks")"

  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  status=0
  env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" FAIL=none SLOW= CONFIGURED=/etc/karvi/config.toml "$sh" ./verifier.sh >"$D/out" 2>"$D/err" || status=$?
  check "$sh a configured host: status" 1 "$status"
  check "$sh a configured host: refused, the file named" "karvi reads this host's configuration; run where it reads none (docs/BUILD-QUALIFICATION.md):   file: /etc/karvi/config.toml" "$(lines "$D/err")"
  check "$sh a configured host: no suite run, the verifier's cleanup" 'verifier cleanup' "$(lines "$D/marks")"
  check "$sh a configured host: no lane folder" '' "$(ls -A "$D/tmp")"

  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  status=0
  env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" FAIL=none SLOW= "$sh" ./verifier-noexit.sh >"$D/out" 2>"$D/err" || status=$?
  check "$sh no exit.sh: status" 1 "$status"
  check "$sh no exit.sh: refused" 'run_suites: source scripts/lib/exit.sh before scripts/lib/suites.sh' "$(lines "$D/err")"
  check "$sh no exit.sh: no suite run" '' "$(lines "$D/marks")"
  check "$sh no exit.sh: no lane folder" '' "$(ls -A "$D/tmp")"

  run "$sh" none INT group again
  check "$sh a second Ctrl-C: status" 130 "$status"
  check "$sh a second Ctrl-C: each cleanup completed" "$again_marks" "$(SORT=1 lines "$D/marks")"
  check "$sh a second Ctrl-C: no lane left" '' "$(lines "$D/left")"
  check "$sh a second Ctrl-C: no lane folder" '' "$(ls -A "$D/tmp")"

  # A suite in parts: model-p's two parts and its rest in lanes of their
  # own beside model-a; under KARVI_SUITE_LANES=1 each suite whole, once, in
  # the lanes' order, and no lane folder.
  printf "RS_LANES='model-p:S1,S2 model-a\nmodel-p:S3\nmodel-p'\n" >"$TMP/root/lanes.sh"
  row "$sh" verifier.sh
  check "$sh a suite in parts: status" 0 "$status"
  check "$sh a suite in parts: each part's cases, then the rest" 'model-a ONLY=[] SKIP=[] model-p ONLY=[S1 S2] SKIP=[] model-p ONLY=[S3] SKIP=[] model-p ONLY=[] SKIP=[S1 S2 S3]' "$(SORT=1 lines "$D/cases")"
  check "$sh a suite in parts: output lane by lane" 'model-p output model-a output model-p output model-p output' "$(lines "$D/out")"
  row "$sh" verifier.sh KARVI_SUITE_LANES=1
  check "$sh one lane: status" 0 "$status"
  check "$sh one lane: each suite whole, once, in order" 'model-a ONLY=[] SKIP=[] model-p ONLY=[] SKIP=[]' "$(lines "$D/cases")"
  check "$sh one lane: no lane folder" '' "$(ls -A "$D/tmp")"
  # A prefix the verifier set but did not export: run_suites exports it, so
  # the suite takes it too.
  printf "RS_LANES='model-a'\n" >"$TMP/root/lanes.sh"
  row "$sh" verifier-unexported.sh
  check "$sh a prefix not exported: the suite takes it" "0|kvt." "$status|$(cat "$D/model-a.prefix" 2>/dev/null)"
  printf "RS_LANES='%s'\n" "$MODEL_LANES" >"$TMP/root/lanes.sh"

  # A test folder already in the temp root: run_suites warns once, alone and
  # under KARVI_SUITE_LANES=1; under a verifier that warned first, no lane
  # or suite warns again.
  row "$sh" verifier.sh test_tmp_root="$TMP/stale"
  check "$sh a stale folder: status" 0 "$status"
  check "$sh a stale folder: run_suites warns once" "$STALE" "$(lines "$D/err")"
  row "$sh" verifier.sh test_tmp_root="$TMP/stale" KARVI_SUITE_LANES=1
  check "$sh a stale folder, one lane: warned once" "0|$STALE" "$status|$(lines "$D/err")"
  row "$sh" verifier-steps.sh test_tmp_root="$TMP/stale"
  check "$sh a stale folder, steps: the verifier's warning alone" "0|$STALE|0" "$status|$(lines "$D/err")|$(grep -c '^warning:' "$D/out" || :)"

  # The verifier's own lanes: the step's output, then the suites', in order;
  # a failing suite named by its lane, in the output, and by the verifier's;
  # a TERM to the verifier stops the step and every suite lane.
  VERIFIER=verifier-steps.sh; FIRST="x a b $SINGLES"
  run "$sh" none
  check "$sh steps: status" 0 "$status"
  check "$sh steps: output in order" "model-x output $end_out" "$(lines "$D/out")"
  check "$sh steps: no lane folder" '' "$(ls -A "$D/tmp")"
  run "$sh" model-b
  check "$sh steps, a failing suite: status" 1 "$status"
  check "$sh steps, a failing suite: its lane named in the output" 'suite lane 2 failed' "$(grep -x 'suite lane 2 failed' "$D/out" || :)"
  check "$sh steps, a failing suite: the step named" 'the suites failed' "$(lines "$D/err")"
  run "$sh" none TERM verifier
  check "$sh steps, TERM: status" 143 "$status"
  # shellcheck disable=SC2086 # the letters
  check "$sh steps, TERM: every cleanup, the stray's, the verifier's once" "$(words 'model-%s cleanup' a b $SINGLES x) stray cleanup verifier cleanup" "$(SORT=1 lines "$D/marks")"
  check "$sh steps, TERM: no lane left" '' "$(lines "$D/left")"
  check "$sh steps, TERM: no lane folder" '' "$(ls -A "$D/tmp")"
  VERIFIER=; FIRST="a b $SINGLES"

  # A step that outlives its TERM, its early stray, and the late one it
  # starts at the TERM, both strays ignoring their own: each takes a KILL,
  # named on stderr, and none runs once the verifier has ended. The waits
  # shortened to a second each.
  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  terminal_job env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" rl_stop_tenths=10 rl_sweep_tenths=10 \
    "$sh" ./verifier-stubborn.sh >"$D/out" 2>"$D/err"
  pid=$!
  i=0
  while { [ ! -s "$D/step.pid" ] || [ ! -s "$D/early.pid" ]; } && [ "$i" -lt 100 ]; do sleep 0.05; i=$((i + 1)); done
  kill -s TERM "$pid"
  status=0
  wait "$pid" || status=$?
  left=
  for p in step early late; do if [ ! -s "$D/$p.pid" ] || kill -0 "$(cat "$D/$p.pid")" 2>/dev/null; then left="$left $p"; fi; done
  : >"$D/stop"
  check "$sh a step that outlives TERM: status" 143 "$status"
  check "$sh a step that outlives TERM: it and both strays gone when the verifier ends" '' "$left"
  check "$sh a step that outlives TERM: each KILL named" \
    "lane group G still running 1 s after its TERM: killed lane process $(cat "$D/early.pid") still running 1 s after its TERM: killed lane process $(cat "$D/late.pid") still running 1 s after its TERM: killed" \
    "$(sed 's/^lane group [0-9]* /lane group G /' "$D/err" | tr '\n' ' ' | sed 's/ $//')"
  check "$sh a step that outlives TERM: the verifier's cleanup, no lane folder" 'verifier cleanup|' "$(lines "$D/marks")|$(ls -A "$D/tmp")"

  # Under KARVI_SUITE_LANES=1 run_lanes runs its steps one after another,
  # the output live: the first step's line is out while it runs; the second
  # fails, named, and the third does not run.
  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" KARVI_SUITE_LANES=1 "$sh" ./verifier-serial.sh >"$D/out" 2>"$D/err" &
  pid=$!
  i=0
  while ! grep -qx one "$D/out" && [ "$i" -lt 100 ]; do sleep 0.05; i=$((i + 1)); done
  live=no
  if grep -qx one "$D/out"; then live=yes; fi
  : >"$D/go"
  status=0
  wait "$pid" || status=$?
  check "$sh one after another: the first step's line out while it runs" yes "$live"
  check "$sh one after another: in order, stopped at the failure, named" "1|one two|two failed|verifier cleanup" \
    "$status|$(lines "$D/out")|$(lines "$D/err")|$(lines "$D/marks")"

  # A process the lanes did not start, with no terminal, working in the
  # lane folder and naming it (one watching the run): still running after
  # the stop. A stop never picks a process by its folder or its command
  # line, which would take an observer's.
  D=$(mktemp -d "$TMP/row.XXXXXX")
  mkdir "$D/tmp"
  : >"$D/marks"
  terminal_job env -i PATH="$PATH" KARVI_TEST_PREFIX="$P" TMPDIR="$D/tmp" test_tmp_root="$D/tmp" test_tmp_shm="$D/tmp" rs_tmpdir_max=999 STATE="$D" rl_stop_tenths=10 rl_sweep_tenths=10 \
    "$sh" ./verifier-observed.sh >"$D/out" 2>"$D/err"
  pid=$!
  i=0
  while ! ls -d "$D/tmp/${P}lanes."* >/dev/null 2>&1 && [ "$i" -lt 100 ]; do sleep 0.05; i=$((i + 1)); done
  lanes=$(ls -d "$D/tmp/${P}lanes."*)
  # shellcheck disable=SC2016 # the observer's shell expands them
  (cd "$lanes" && setsid sh -c 'echo $$ >"$2/observer.pid"; i=0; while [ $i -lt 200 ]; do sleep 0.1; i=$((i + 1)); done' observer "$lanes" "$D" </dev/null >/dev/null 2>&1 &)
  i=0
  while [ ! -s "$D/observer.pid" ] && [ "$i" -lt 100 ]; do sleep 0.05; i=$((i + 1)); done
  observer=$(cat "$D/observer.pid")
  kill -s TERM "$pid"
  status=0
  wait "$pid" || status=$?
  if kill -0 "$observer" 2>/dev/null; then seen=running; else seen=stopped; fi
  kill "$observer" 2>/dev/null || :
  : >"$D/stop"
  check "$sh an observer in the lane folder: still running after the stop, status 143" "running|143" "$seen|$status"

  # rl_signal reaches a process only under its own start (F9).
  check "$sh rl_signal: not under another start, under its own" "another start: status 1, running; its own: status 0, gone" \
    "$("$sh" ./signal.sh | sed 's/; tag .*//')"

  # A TMPDIR longer than the suites can use: refused, named, no suite run;
  # at the limit, run. The limit is 41 bytes less the prefix's length: 31
  # under the default, 38 under kt. Here rs_tmpdir_max stands for it, but
  # where the row sets it empty. A refused prefix: refused, named, no suite
  # run, no folder.
  row "$sh" verifier.sh rs_tmpdir_max= KARVI_TEST_PREFIX="$DEF"
  len=$(printf '%s' "$D/tmp" | wc -c)
  check "$sh a TMPDIR over 31 bytes, the default prefix: refused, no suite run" "1|TMPDIR is $len bytes; the suites need 31 or fewer: set TMPDIR to a shorter folder|verifier cleanup" \
    "$status|$(lines "$D/err")|$(lines "$D/marks")"
  row "$sh" verifier.sh rs_tmpdir_max= KARVI_TEST_PREFIX=kt.
  len=$(printf '%s' "$D/tmp" | wc -c)
  check "$sh a TMPDIR over 38 bytes, the prefix kt.: refused, no suite run" "1|TMPDIR is $len bytes; the suites need 38 or fewer: set TMPDIR to a shorter folder|verifier cleanup" \
    "$status|$(lines "$D/err")|$(lines "$D/marks")"
  row "$sh" verifier.sh rs_tmpdir_max="$len"
  check "$sh a TMPDIR at the limit: the suites run" "0|verifier passed" "$status|$(grep -o 'verifier passed' "$D/marks" || :)"
  row "$sh" verifier.sh KARVI_TEST_PREFIX=k
  check "$sh a refused prefix: refused, named, no suite run, no folder" \
    "1|KARVI_TEST_PREFIX=\"k\" refused: could match karvi's names|verifier cleanup|" \
    "$status|$(lines "$D/err")|$(lines "$D/marks")|$(ls -A "$D/tmp")"
done

# Over the tree: the lanes run every suite of scripts/ once, but the
# container's (sysutil-smoke-test.sh), which verify-release.sh runs on the
# package. A suite's bare word runs it whole, or the rest of its parts, so
# each suite has one; a part is SUITE:S1,S2.
# shellcheck disable=SC2086 # the lanes' words
lane_words=$(printf '%s\n' $REAL_LANES)
suites=$(cd "$ROOT/scripts" && for f in *smoke-test.sh; do echo "${f%.sh}"; done | grep -vx sysutil-smoke-test)
placed=$(
  for s in $suites; do
    n=$(printf '%s\n' "$lane_words" | grep -cx -- "$s" || :)
    [ "$n" -eq 1 ] || echo "$s: bare in $n lanes"
  done
  for w in $lane_words; do
    printf '%s\n' "$suites" | grep -qx -- "${w%%:*}" || echo "$w: no such suite"
  done
)
check "every suite of scripts/ in one lane" '' "$placed"

# Over the tree: a suite in parts has each case in one part. Its cases are
# the labels its case functions take and its `if only` lines (the parity
# suite's forms); a part's word S13 takes S13 and S13b to S13k, as only()
# does, and the bare word every case no part takes.
picks() { for pk_w in $1; do case $2 in "$pk_w" | "$pk_w"[a-z]) return 0 ;; esac; done; return 1; }
parted=$(
  for s in $(printf '%s\n' "$lane_words" | sed -n 's/:.*//p' | sort -u); do
    cases=$(sed -nE "s/^(parity_case|cross_pair|s38_case) '(S[0-9]+[a-z]*) .*/\2/p; s/^if only (S[0-9]+[a-z]*); then\$/\1/p" "$ROOT/scripts/$s.sh" | sort -u)
    [ -n "$cases" ] || echo "$s: no case found"
    parts=$(printf '%s\n' "$lane_words" | sed -n "s/^$s://p" | tr , ' ')
    for c in $cases; do
      n=0
      while IFS= read -r p; do if picks "$p" "$c"; then n=$((n + 1)); fi; done <<EOF_PARTS
$parts
EOF_PARTS
      [ "$n" -gt 0 ] || n=1
      [ "$n" -eq 1 ] || echo "$s: $c in $n parts"
    done
    for w in $parts; do
      found=
      for c in $cases; do if picks "$w" "$c"; then found=1; fi; done
      [ -n "$found" ] || echo "$s: part word $w takes no case"
    done
  done
)
check "each case of a suite in parts in one part" '' "$parted"

# Over the tree: each verifier refuses a TMPDIR too long for the suites
# (suites_tmpdir_fits) before it makes its folder or builds.
late=$(cd "$ROOT" && for f in scripts/verify-release.sh scripts/verify-bundle.sh; do
  awk -v f="$f" '/^[[:space:]]*#/ { next }
    !c && /suites_tmpdir_fits/ { c = NR }
    !m && /test_tmp verify|make build|verify-shipped/ { m = NR }
    END { if (!c || (m && m < c)) print f ": no suites_tmpdir_fits before its folder and its build" }' "$f"
done)
check "each verifier refuses a long TMPDIR first" '' "$late"

# Over the tree: each verifier, before that, takes the prefix in force from
# test_prefix, stops at a refusal, and exports it for what it runs.
unexported=$(cd "$ROOT" && for f in scripts/verify-release.sh scripts/verify-bundle.sh; do
  awk -v f="$f" '/^[[:space:]]*#/ { next }
    !e && /^KARVI_TEST_PREFIX=\$\(test_prefix\) \|\| exit 1$/ { e = NR }
    !x && e && /^export KARVI_TEST_PREFIX$/ { x = NR }
    !c && /suites_tmpdir_fits/ { c = NR }
    END { if (!x || c < x) print f ": no KARVI_TEST_PREFIX=$(test_prefix) || exit 1, then its export, before suites_tmpdir_fits" }' "$f"
done)
check "each verifier exports the prefix in force, or stops, first" '' "$unexported"

[ "$failures" -eq 0 ] || { echo "suites lib: $failures failed" >&2; exit 1; }
echo "suites lib: pass"
