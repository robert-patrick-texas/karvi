#!/bin/sh
# The executable suites, in one place: both
# verifiers run the same list against bin/ as it stands, so the list cannot
# drift between them. Source it after scripts/lib/exit.sh (the caller's
# cleanup set through on_exit), then call run_suites from the tree's root;
# run_suites refuses a caller that has not sourced exit.sh, before anything
# runs, where it would fail at the lanes' end. It first exports the test
# prefix in force (test_prefix in exit.sh), or stops at a refused one. It
# warns of test folders already under the temp root (test_tmp_check), unless
# the verifier that runs it has, and refuses a TMPDIR too long for the
# suites' longest scratch (suites_tmpdir_fits).
# The libraries' own tests go first: the suites assert through the JSON
# reader, clean up through on_exit, stop their daemons and fakes and assert
# what must not appear through lab.sh, and compare the home's places through
# host.sh, the bundle and the package copy the tree through tree.sh, and
# run_suites's lanes are the subject of suites-test.sh, which runs them over
# model suites. Then a host whose configuration reaches karvi
# ($KARVI, or bin/'s) is refused once, before the lanes start
# (host_config_clean in host.sh), rather than by each suite in its lane.
#
# The suites run in lanes at once, RS_LANES's lines, each lane's suites in
# order. Each suite keeps its own work directory, socket, scoreboard
# directory, capacity root, and ephemeral ports, so the lanes share nothing
# but the CPU; the suites mostly wait on timeouts. The parity suite runs in
# parts: a word SUITE:S1,S2 runs the suite's cases S1 and S2 (ONLY), and the
# suite's bare word every case that no part of it names (SKIP).
# suites-test.sh fails when a suite of scripts/ is in no lane or in two, or
# a case is in no part or in two. KARVI_SUITE_LANES=1 runs each suite whole,
# one after another, the output live, for a machine or a fault that wants it.
#
# run_lanes runs the lanes, and the verifiers run their own steps through it
# too. Each lane runs in a session, and so a process group, of its own
# (setsid), its pid the group's id: an asynchronous command of a script
# starts with INT ignored, which no trap undoes, so a Ctrl-C would end the
# caller and leave the lanes running. A lane's output goes to a file and is
# printed whole when every lane has ended, lane by lane in a fixed order, so
# a log reads the same at each run. While they run, HUP, INT, and TERM stop
# them (rl_stop): TERM to each lane's group, so each suite runs its cleanup,
# up to 30 s for them to end, then to what a lane started outside its
# group, up to 5 s; a KILL to what still runs; a second signal meanwhile
# ignored; the lanes' output printed, the lane folder removed, and the
# caller ended with 129, 130, or 143, its own cleanup run. A lane that runs
# run_suites stops its own lanes the same way. rl_stop_tenths and
# rl_sweep_tenths, when set, stand for the 30 s and the 5 s in tenths of a
# second; the check, scripts/lib/suites-test.sh, shortens them.
# Once the lanes have ended, the caller's signal traps are on_exit's again
# (signal_exits). Under KARVI_SUITE_LANES=1 the lanes run one after
# another, the output live.
#
# The canary suite needs bin/secret-scan (make tools-build); the parity suite
# builds the fake device from the tree; the
# completion suite reads the bash function's constant from the source tree;
# the audit suite reads the host's journal, its rows skipped on a host
# without journald.
# POSIX sh: no local; the functions' variables carry the rs_, rl_, re_,
# rt_, and rw_ prefixes.
RS_LANES='native-smoke-test:S15,S16,S17,S18,S33,S35,S38
native-smoke-test:S13,S14,S19,S20,S21,S22,S23,S24,S25,S29
native-smoke-test
v0100-smoke-test display-smoke-test
smoke-test halt-smoke-test hostkey-smoke-test transcript-smoke-test v060-smoke-test v061-smoke-test v070-smoke-test v080-smoke-test v090-smoke-test completion-smoke-test daemon-upgrade-smoke-test
k03-smoke-test canary-smoke-test spool-smoke-test job-list-smoke-test audit-smoke-test'

# rs_run WORD...: the suites in order, stopping at the first failure. A word
# SUITE:S1,S2 runs the suite with ONLY='S1 S2', a word SUITE:-S1,S2 with
# SKIP='S1 S2'.
rs_run() {
  for rs_word in "$@"; do
    rs_suite=./scripts/${rs_word%%:*}.sh
    case $rs_word in
      *:-*) SKIP=$(printf '%s\n' "${rs_word#*:-}" | tr , ' ') "$rs_suite" || return 1 ;;
      *:*) ONLY=$(printf '%s\n' "${rs_word#*:}" | tr , ' ') "$rs_suite" || return 1 ;;
      *) "$rs_suite" || return 1 ;;
    esac
  done
}

# rs_words WORD...: the words as rs_run takes them, a line each: the bare
# word of a suite that RS_LANES also names in parts becomes SUITE:-CASES,
# the cases of its parts, so that it runs the rest.
rs_words() {
  for rs_w in "$@"; do
    rs_parts=
    # shellcheck disable=SC2086 # RS_LANES's words
    case $rs_w in *:*) ;; *) rs_parts=$(printf '%s\n' $RS_LANES | sed -n "s/^$rs_w://p" | paste -sd , -) ;; esac
    printf '%s\n' "$rs_w${rs_parts:+:-$rs_parts}"
  done
}

# rl_below PID...: every process below the PIDs, a line each, as PID:START
# (rl_tag).
rl_below() {
  ps -eo pid=,ppid= | awk -v roots="$*" '
    function walk(p,   k, n, i) { n = split(kids[p], k, " "); for (i = 1; i <= n; i++) { print k[i]; walk(k[i]) } }
    { kids[$2] = kids[$2] " " $1 }
    END { n = split(roots, r, " "); for (i = 1; i <= n; i++) walk(r[i]) }' | rl_tag
}

# rl_tag reads pids, a line each, and prints each still running as
# PID:START, START its start in clock ticks since boot (rl_start): a
# signal sent later reaches it only while that pid is still it (rl_signal),
# never a process that took the pid since.
rl_tag() {
  while read -r rt_p; do
    if rt_s=$(rl_start "$rt_p"); then printf '%s:%s\n' "$rt_p" "$rt_s"; fi
  done
}

# rl_start PID prints the process's start (/proc/PID/stat, the 22nd field,
# the 20th after its name); status 1 when it has ended.
rl_start() {
  awk '{ sub(/^.*\) /, ""); print $20 }' "/proc/$1/stat" 2>/dev/null
}

# rl_signal SIG ID sends SIG (0, TERM, STOP, KILL) to ID: a lane's group,
# -PGID, or a process, PID:START, while that pid still has that start. Its
# status is kill's, or 1.
rl_signal() {
  case $2 in
    -*) kill -s "$1" -- "$2" 2>/dev/null ;;
    *) [ "$(rl_start "${2%%:*}")" = "${2#*:}" ] && kill -s "$1" "${2%%:*}" 2>/dev/null ;;
  esac
}

# rl_sweep ID...: each process, PID:START, still running takes a TERM, then
# rl_end; what runs below one that outlived it takes a KILL.
rl_sweep() {
  rw_ids=
  for rw_p in "$@"; do
    case " $rw_ids " in *" $rw_p "*) continue ;; esac
    if rl_signal TERM "$rw_p"; then rw_ids="$rw_ids $rw_p"; fi
  done
  # shellcheck disable=SC2086 # the processes
  rl_end "${rl_sweep_tenths:-50}" $rw_ids
  for rw_p in $re_below; do rl_signal KILL "$rw_p" || :; done
}

# rl_stop STATUS: the lanes stopped at a signal, the caller ended with
# STATUS. A lane whose status file is written has ended and is left alone:
# its pid may be another process's by now. A lane not yet in its own group
# takes the TERM by its pid. A process a lane started in a session of its
# own (a daemon a Go test launched) takes no TERM to the lane's group: once
# the groups are empty, each such process still running takes its own.
# What outlives its TERM takes a KILL (rl_end); what a group that outlived
# its TERM started meanwhile is swept too. Not stopped: a process that left
# a lane's process tree before the stop. karvi starts its own daemon that
# way (internal/cli/daemon_command.go, ensureDaemon): the suite's own
# cleanup stops it, and if the suite takes the KILL first, the daemon ends
# by its idle timer. Nothing is chosen by its folder or its command line,
# which would take an observer's process too.
rl_stop() {
  trap '' HUP INT TERM
  rl_live=
  rl_i=0
  for rl_pg in $rl_groups; do
    rl_i=$((rl_i + 1))
    [ -e "$rl_out/$rl_i.status" ] || rl_live="$rl_live $rl_pg"
  done
  # shellcheck disable=SC2086 # the lanes' pids
  rl_procs=$(rl_below $rl_live)
  rl_ids=
  for rl_pg in $rl_live; do
    kill -TERM "-$rl_pg" 2>/dev/null || kill -TERM "$rl_pg" 2>/dev/null || :
    rl_ids="$rl_ids -$rl_pg"
  done
  # shellcheck disable=SC2086 # the groups, -PGID each
  rl_end "${rl_stop_tenths:-300}" $rl_ids
  # shellcheck disable=SC2086 # the processes, PID:START each
  rl_sweep $rl_procs $re_below
  signal_exits
  if [ -n "$rl_out" ]; then
    rl_i=0
    while [ "$rl_i" -lt "$rl_n" ]; do rl_i=$((rl_i + 1)); cat "$rl_out/$rl_i.out" 2>/dev/null || :; done
    rl_t=${rl_out#/tmp/}
    rm -rf "/tmp/${rl_t:?}"
  fi
  exit "$1"
}

# rl_end TENTHS ID...: up to TENTHS tenths of a second in all for the IDs,
# groups (-PGID) or processes (PID:START) sent a TERM, to end. Each still
# running is stopped (STOP, which no process can catch), named on stderr,
# and takes a KILL, which none can catch or ignore: a Go test binary
# catches TERM while karvi's Main runs in it, goes on to its next test, and
# launches its daemons. Then up to 5 s for those to go. re_below: what runs
# below the stopped ones, walked once they stand still, for the caller to
# sweep.
rl_end() {
  re_n=$1; shift
  re_i=0
  for re_id in "$@"; do
    while rl_signal 0 "$re_id" && [ "$re_i" -lt "$re_n" ]; do sleep 0.1; re_i=$((re_i + 1)); done
  done
  re_killed=
  for re_id in "$@"; do
    if rl_signal STOP "$re_id"; then re_killed="$re_killed $re_id"; fi
  done
  re_below=
  [ -n "$re_killed" ] || return 0
  # shellcheck disable=SC2046 # the members' pids
  re_below=$(rl_below $(ps -eo pid=,pgid= | awk -v ids="$re_killed" '
    BEGIN { n = split(ids, a, " "); for (i = 1; i <= n; i++) if (a[i] ~ /^-/) g[substr(a[i], 2)] = 1; else { sub(/:.*/, "", a[i]); p[a[i]] = 1 } }
    ($2 in g) || ($1 in p) { print $1 }'))
  for re_id in $re_killed; do
    case $re_id in -*) re_what="lane group ${re_id#-}" ;; *) re_what="lane process ${re_id%%:*}" ;; esac
    printf '%s\n' "$re_what still running $((re_n / 10)) s after its TERM: killed" >&2
    rl_signal KILL "$re_id" || :
  done
  re_i=0
  for re_id in $re_killed; do
    while rl_signal 0 "$re_id" && [ "$re_i" -lt 50 ]; do sleep 0.1; re_i=$((re_i + 1)); done
    if rl_signal 0 "$re_id"; then printf '%s\n' "lane ${re_id%%:*} still there 5 s after its KILL" >&2; fi
  done
}

# run_lanes LABEL COMMAND [LABEL COMMAND]...: each COMMAND, shell text that
# sh runs from the current folder, in a lane of its own, all at once. When
# every lane has ended: each lane's output, in the order given, and each
# lane that failed named on stderr, "LABEL failed"; status 1 when any
# failed. Under KARVI_SUITE_LANES=1 the commands run one after another, the
# output live, up to the first that fails.
run_lanes() {
  command -v signal_exits >/dev/null 2>&1 \
    || { printf '%s\n' 'run_lanes: source scripts/lib/exit.sh first' >&2; return 1; }
  if [ "${KARVI_SUITE_LANES:-}" = 1 ]; then
    while [ $# -ge 2 ]; do
      sh -c "$2" || { printf '%s\n' "$1 failed" >&2; return 1; }
      shift 2
    done
    return 0
  fi
  rl_out=
  rl_groups=
  rl_n=0
  trap 'rl_stop 129' HUP
  trap 'rl_stop 130' INT
  trap 'rl_stop 143' TERM
  rl_out=$(test_tmp lanes) || { signal_exits; return 1; }
  while [ $# -ge 2 ]; do
    rl_n=$((rl_n + 1))
    printf '%s\n' "$1" >"$rl_out/$rl_n.label"
    # shellcheck disable=SC2016 # the lane's shell expands them
    setsid sh -c 'sh -c "$1" >"$2.out" 2>&1; echo $? >"$2.status"' sh "$2" "$rl_out/$rl_n" &
    rl_groups="$rl_groups $!"
    shift 2
  done
  wait
  signal_exits
  rl_failed=0
  rl_i=0
  while [ "$rl_i" -lt "$rl_n" ]; do
    rl_i=$((rl_i + 1))
    cat "$rl_out/$rl_i.out"
    [ "$(cat "$rl_out/$rl_i.status" 2>/dev/null)" = 0 ] || { printf '%s\n' "$(cat "$rl_out/$rl_i.label") failed" >&2; rl_failed=1; }
  done
  rl_t=${rl_out#/tmp/}
  rm -rf "/tmp/${rl_t:?}"
  return $rl_failed
}

# suites_tmpdir_fits refuses, status 1 and a line on stderr, a TMPDIR (or
# /tmp) longer than the suites can use, or a refused prefix. Their longest
# scratch, TMPDIR/PREFIXtranscript.XXXXXX/state/tmp (test_prefix in
# exit.sh), must fit the askpass socket's bound, osutil.MaxScratchDir's 69
# bytes: TMPDIR may have 41 bytes less the prefix's length, 31 under the
# default. run_suites calls it, and each verifier at its start, before it
# builds. rs_tmpdir_max, when set, stands for that limit; the check,
# scripts/lib/suites-test.sh, sets it.
suites_tmpdir_fits() {
  rs_p=$(test_prefix) || return 1
  rs_max=${rs_tmpdir_max:-$((41 - ${#rs_p}))}
  rs_len=$(printf '%s' "${TMPDIR:-/tmp}" | wc -c)
  [ "$rs_len" -le "$rs_max" ] && return 0
  printf '%s\n' "TMPDIR is $rs_len bytes; the suites need $rs_max or fewer: set TMPDIR to a shorter folder" >&2
  return 1
}

run_suites() {
  command -v signal_exits >/dev/null 2>&1 \
    || { printf '%s\n' 'run_suites: source scripts/lib/exit.sh before scripts/lib/suites.sh' >&2; return 1; }
  # The prefix in force, exported as the verifiers do: a caller's shell
  # variable alone would reach no suite.
  KARVI_TEST_PREFIX=$(test_prefix) || return 1
  export KARVI_TEST_PREFIX
  test_tmp_check || return 1
  suites_tmpdir_fits || return 1
  ./scripts/lib/json-test.sh >/dev/null || return 1
  ./scripts/lib/exit-test.sh >/dev/null || return 1
  ./scripts/lib/lab-test.sh >/dev/null || return 1
  ./scripts/lib/rows-test.sh >/dev/null || return 1
  ./scripts/lib/host-test.sh >/dev/null || return 1
  ./scripts/lib/tree-test.sh >/dev/null || return 1
  ./scripts/lib/suites-test.sh >/dev/null || return 1
  . ./scripts/lib/json.sh; . ./scripts/lib/host.sh
  host_config_clean "${KARVI:-./bin/karvi-linux-amd64}" || return 1
  if [ "${KARVI_SUITE_LANES:-}" = 1 ]; then
    # Each suite whole, its parts left out.
    # shellcheck disable=SC2046,SC2086 # RS_LANES's words
    rs_run $(printf '%s\n' $RS_LANES | grep -v :)
    return $?
  fi
  set --
  rs_n=0
  while IFS= read -r rs_lane; do
    [ -n "$rs_lane" ] || continue
    rs_n=$((rs_n + 1))
    # shellcheck disable=SC2046,SC2086 # the lane's words
    set -- "$@" "suite lane $rs_n" ". ./scripts/lib/suites.sh && rs_run $(rs_words $rs_lane | tr '\n' ' ')"
  done <<EOF
$RS_LANES
EOF
  run_lanes "$@"
}
