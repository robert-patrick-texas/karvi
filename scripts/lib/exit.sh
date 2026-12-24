#!/bin/sh
# The scripts' cleanup at their exit, in one place. Source it:
#
#   . "$ROOT/scripts/lib/exit.sh"; on_exit cleanup
#
# on_exit CLEANUP sets CLEANUP (a command, as trap takes it) to run once when
# the script ends: at its end, at an exit or a failure under set -e, and when
# HUP, INT (a Ctrl-C), or TERM ends it, the signal then ending the script with
# 129, 130, or 143. The script's status is its own, whatever CLEANUP's last
# command returns.
#
# Why not `trap CLEANUP EXIT HUP INT TERM`: a trap on a signal replaces the
# signal's end, so the script runs CLEANUP at the signal and goes on, under
# dash and bash alike, and runs it again at its exit. Why not EXIT alone:
# dash runs nothing when a signal ends the script (bash does). Here each
# signal's trap is an exit, which runs CLEANUP from EXIT, once.
#
# A signal sent to the script while it waits on a command takes effect when
# the command ends; a Ctrl-C reaches the command as well, ending both.
#
# signal_exits sets the three signals' traps alone, as on_exit sets them: a
# function that sets traps of its own for a while (run_suites) calls it to
# put them back.
#
# terminal_job COMMAND... starts COMMAND in the background as a terminal
# starts a job: in a session, and so a process group, of its own, with INT at
# its default; $! is its pid and its group's id. An asynchronous command of a
# script starts with INT ignored, which no trap can undo, so the tests of a
# Ctrl-C start their models this way.
#
# test_prefix prints the prefix of the test folders: KARVI_TEST_PREFIX, or
# the default, karvitest., when it is unset or empty. The default is
# written here alone; internal/testdir holds the same for the Go tests, and
# scripts/lib/exit-test.sh compares the two. A prefix is two or more of a-z
# and 0-9, then a dot, at most as long as the default. Refused, status 1
# and a line on stderr that names it (a control character as ?) and why: a
# slash (TMPDIR names the folder); a prefix that could take karvi's names,
# karvi-<uid>, /dev/shm/karvi, or a user's karvi.toml (karvi- and what
# begins with it, k, ka, kar, karv, karvi, and karvi.); mktemp's default
# name, tmp.; sem., the POSIX semaphores' name in /dev/shm; any other form.
# The verifiers and run_suites export the prefix in force, so the Go tests
# take the same.
#
# test_tmp NAME makes a new folder under the temp root, ${TMPDIR:-/tmp},
# mode 0700, and prints its path: the prefix, NAME., and a random part.
# TMPDIR is /tmp or a folder below it, so the path begins with /tmp/. Any
# other is refused: one with a .. part, or a link that leads out of /tmp.
# NAME says who made it. Every folder that a test or a build step makes
# there takes this name, so `rm -rf /tmp/karvitest.*` (under the default)
# removes what a stopped run left, and nothing of karvi's own
# (/tmp/karvi-<uid>). A refused prefix or TMPDIR makes nothing: status 1 and
# a line on stderr. The script takes /tmp/ off the path once, and writes it
# out in each remove, so that an empty or overwritten variable never removes
# something else (scripts/lib/lab-test.sh checks every script):
#
#   TMP=$(test_tmp native); T=${TMP#/tmp/}
#   cleanup() { rm -rf "/tmp/${T:?}"; }; on_exit cleanup
#
# test_tmp NAME /dev/shm makes the folder there, whatever TMPDIR.
#
# test_tmp_check, at the start of a run of the verifiers or of run_suites,
# warns on stderr when entries named by the prefix are already in /tmp,
# /dev/shm, or TMPDIR: stale ones from an earlier run, or another run's. It
# leaves out the entry that holds the current folder (a lab named
# PREFIXlab.X) or TMPDIR. It lists the first five, a control character in a
# name shown as ?, and prints the command that removes them, with the
# prefix, each folder in single quotes unless its name is plain (none for a
# folder whose name holds a control character). It warns once:
# KARVI_TEST_TMP_CHECKED in the environment marks it done for the lanes and
# suites the run starts. Its status is 0, warning or not, and whether
# stderr takes the warning or not; 1 when the prefix is refused, with no
# listing. test_tmp_root and test_tmp_shm, when set, stand for /tmp and
# /dev/shm; the check, scripts/lib/exit-test.sh, sets them.
# POSIX sh; scripts/lib/exit-test.sh is its check. The functions' variables
# carry the tp_, tm_, and ttc_ prefixes.

on_exit() {
  # shellcheck disable=SC2064 # CLEANUP is the trap's text, as given.
  trap "$1" EXIT
  signal_exits
}

signal_exits() {
  trap 'exit 129' HUP
  trap 'exit 130' INT
  trap 'exit 143' TERM
}

terminal_job() {
  setsid env --default-signal=INT "$@" &
}

test_prefix() {
  tp_default=karvitest.
  tp_p=${KARVI_TEST_PREFIX:-$tp_default}
  case $tp_p in
    */*) tp_why='a slash (TMPDIR names the folder)' ;;
    karvi-* | k | ka | kar | karv | karvi | karvi.) tp_why="could match karvi's names" ;;
    tmp.) tp_why="mktemp's default name" ;;
    sem.) tp_why="POSIX semaphores' name" ;;
    *[!.]) tp_why='no final dot' ;;
    *[!a-z0-9]*.) tp_why='only a-z and 0-9 before the dot' ;;
    . | ?.) tp_why='under two characters before the dot' ;;
    *)
      if [ "${#tp_p}" -le "${#tp_default}" ]; then printf '%s\n' "$tp_p"; return 0; fi
      tp_why="longer than the default, $tp_default"
      ;;
  esac
  printf 'KARVI_TEST_PREFIX="%s" refused: %s\n' "$(printf '%s' "$tp_p" | LC_ALL=C tr '[:cntrl:]' '?')" "$tp_why" >&2
  return 1
}

test_tmp() {
  tm_p=$(test_prefix) || return 1
  tm_d=${TMPDIR:-/tmp}
  if [ "${2:-}" = /dev/shm ]; then
    tm_d=/dev/shm
  else
    tm_real=$(cd -P -- "$tm_d" 2>/dev/null && pwd -P) || tm_real=
    case $tm_d/ in */../*) tm_real= ;; /tmp/*) ;; *) tm_real= ;; esac
    case $tm_real/ in
      "$(cd -P /tmp && pwd -P)"/*) ;;
      *)
        printf 'TMPDIR="%s" refused: not /tmp or a folder below it\n' "$(printf '%s' "$tm_d" | LC_ALL=C tr '[:cntrl:]' '?')" >&2
        return 1
        ;;
    esac
  fi
  mktemp -d "$tm_d/$tm_p$1.XXXXXX"
}

test_tmp_check() {
  ttc_p=$(test_prefix) || return 1
  [ -z "${KARVI_TEST_TMP_CHECKED:-}" ] || return 0
  KARVI_TEST_TMP_CHECKED=1
  export KARVI_TEST_TMP_CHECKED
  ttc_here=$(pwd -P)
  ttc_tmp=$(cd "${TMPDIR:-/tmp}" 2>/dev/null && pwd -P) || ttc_tmp=
  ttc_found='' ttc_rm='' ttc_odd='' ttc_done=''
  ttc_root "${test_tmp_root:-/tmp}"
  ttc_root "${test_tmp_shm:-/dev/shm}"
  [ -z "$ttc_tmp" ] || ttc_root "$ttc_tmp"
  [ -n "$ttc_found" ] || return 0
  ttc_n=$(printf '%s\n' "$ttc_found" | wc -l)
  ttc_msg="warning: test folders already exist:
$(printf '%s\n' "$ttc_found" | sed -n '1,5s/^/  /p')"
  [ "$ttc_n" -le 5 ] || ttc_msg="$ttc_msg
  and $((ttc_n - 5)) more"
  ttc_msg="$ttc_msg
An earlier test left them, or another test is running."
  [ -z "$ttc_rm" ] || ttc_msg="$ttc_msg
When no test runs, remove them:
  rm -rf$ttc_rm"
  [ -z "$ttc_odd" ] || ttc_msg="$ttc_msg
No command for$ttc_odd: a control character in its name."
  # Orange at a terminal, as karvi's warnings, each line; never in a file
  # or a pipe, nor under NO_COLOR. A write that fails is let go.
  ttc_paint=
  if [ -t 2 ] && [ -z "${NO_COLOR:-}" ]; then ttc_paint=1; fi
  printf '%s\n' "$ttc_msg" | while IFS= read -r ttc_line; do
    if [ -n "$ttc_paint" ]; then
      printf '\033[1;38;5;208m%s\033[0m\n' "$ttc_line" >&2 || :
    else
      printf '%s\n' "$ttc_line" >&2 || :
    fi
  done
  return 0
}

# ttc_root ROOT adds ROOT's entries to ttc_found and its glob to ttc_rm, once
# for each ROOT: quoted by ttc_quote, or, for a ROOT whose name holds a
# control character, none: ttc_odd names it, the character as ?.
ttc_root() {
  case "
$ttc_done
" in *"
$1
"*) return 0 ;; esac
  ttc_done="$ttc_done
$1"
  ttc_more=$(ttc_list "$1")
  [ -n "$ttc_more" ] || return 0
  ttc_found="${ttc_found:+$ttc_found
}$ttc_more"
  case $1 in
    *[[:cntrl:]]*) ttc_odd="$ttc_odd $(printf '%s' "$1" | tr '[:cntrl:]' '?')" ;;
    *) ttc_rm="$ttc_rm $(ttc_quote "$1")/$ttc_p*" ;;
  esac
}

# ttc_quote PATH prints PATH as a shell word: as it is when it holds only
# plain characters, else in single quotes, each quote in it as '\''.
ttc_quote() {
  case $1 in
    *[!A-Za-z0-9/._+,:@=-]*) printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")" ;;
    *) printf '%s' "$1" ;;
  esac
}

# ttc_list ROOT prints ROOT's entries named by the prefix, a line each, a
# control character in a path as ?, but the one that holds the current
# folder or TMPDIR.
ttc_list() {
  for ttc_e in "$1/$ttc_p"*; do
    [ -e "$ttc_e" ] || [ -L "$ttc_e" ] || continue
    case $ttc_here/ in "$ttc_e"/*) continue ;; esac
    case $ttc_tmp/ in "$ttc_e"/*) continue ;; esac
    case $ttc_e in
      *[[:cntrl:]]*) printf '%s' "$ttc_e" | tr '[:cntrl:]' '?'; echo ;;
      *) printf '%s\n' "$ttc_e" ;;
    esac
  done
}
