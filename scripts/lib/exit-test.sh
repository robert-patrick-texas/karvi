#!/bin/sh
# The check of scripts/lib/exit.sh: a model script under sh and bash, ended
# by each signal and by itself, runs its cleanup once and ends with the status
# on_exit names; and every script sets its cleanup through on_exit. Then
# test_tmp's folder, the TMPDIRs it refuses, test_tmp_check's
# warning (none, an entry, twice, a lane after it, its own lab, two roots,
# /dev/shm, many, a space, a quote, or a newline in a name, a stderr that
# takes nothing), test_prefix's prefixes taken and refused, and every
# folder under the temp root made through test_tmp. The rows' folders take
# the prefix in force (P).
set -eu
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
. "$ROOT/scripts/lib/exit.sh"
TMP=$(test_tmp exit-test); T=${TMP#/tmp/}
P=$(test_prefix)
cleanup() { rm -rf "/tmp/${T:?}"; }
on_exit cleanup
failures=0
check() { # check NAME WANT GOT
  if [ "$2" = "$3" ]; then echo "exit lib: $1: pass"; else echo "exit lib: $1: FAIL: want [$2] got [$3]" >&2; failures=$((failures + 1)); fi
}

# The model: on_exit, a mark that it is waiting, then a wait on a command
# (sleep) until the stop file appears, or an end of its own.
cat >"$TMP/model.sh" <<'EOF'
. "$1"; OUT=$2; READY=$3; STOP=$4
cleanup() { echo cleanup >>"$OUT"; false; }
on_exit cleanup
: >"$READY"
case $5 in
  wait) while [ ! -e "$STOP" ]; do sleep 0.05; done; echo "carried on" >>"$OUT" ;;
  exit3) exit 3 ;;
  errexit) set -e; false; echo "carried on" >>"$OUT" ;;
  end) ;;
esac
EOF
# model SHELL END [SIGNAL TARGET]: the model's status and what it wrote, on
# one line. The model starts as a terminal's job (terminal_job), not as a
# plain asynchronous command, whose INT starts ignored. TARGET "group"
# signals the model and its command, as a Ctrl-C or `kill -- -PGID` does;
# "script" the model alone, as timeout(1) does.
model() {
  d=$(mktemp -d "$TMP/model.XXXXXX")
  terminal_job "$1" "$TMP/model.sh" "$ROOT/scripts/lib/exit.sh" "$d/out" "$d/ready" "$d/stop" "$2" 2>"$d/err"
  pid=$!
  i=0
  while [ ! -e "$d/ready" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
  if [ $# -eq 4 ]; then
    if [ "$4" = group ]; then kill -s "$3" -- "-$pid"; else kill -s "$3" "$pid"; fi
  fi
  : >"$d/stop"
  rc=0; wait "$pid" || rc=$?
  echo "$rc $({ tr '\n' ' ' <"$d/out"; } 2>/dev/null | sed 's/ $//')"
}

for sh in sh bash; do
  check "$sh HUP" "129 cleanup" "$(model "$sh" wait HUP group)"
  check "$sh INT (a Ctrl-C)" "130 cleanup" "$(model "$sh" wait INT group)"
  check "$sh TERM" "143 cleanup" "$(model "$sh" wait TERM group)"
  check "$sh TERM to the script alone" "143 cleanup" "$(model "$sh" wait TERM script)"
  check "$sh its end" "0 carried on cleanup" "$(model "$sh" wait)"
  check "$sh exit 3" "3 cleanup" "$(model "$sh" exit3)"
  check "$sh set -e" "1 cleanup" "$(model "$sh" errexit)"
done

# Every script sets its cleanup through on_exit: no trap on EXIT elsewhere.
others=$(cd "$ROOT" && grep -rnE "^[^#]*trap +('[^']*'|\"[^\"]*\"|[A-Za-z_][A-Za-z0-9_]*) +[A-Z0-9 ]*EXIT" scripts Makefile |
  grep -v '^scripts/lib/exit\.sh:' || true)
check "every script through on_exit" "" "$others"

# test_tmp and test_tmp_check under sh and bash, through a caller in a
# work folder W: W/root stands for /tmp (test_tmp_root), W/shm for /dev/shm
# (test_tmp_shm), W/tmpdir is TMPDIR, the mark not in the environment,
# stderr a file, under set -eu (and pipefail under bash).
cat >"$TMP/tmpcheck.sh" <<'EOF'
set -eu
[ -z "${BASH_VERSION:-}" ] || set -o pipefail
. "$1"; shift
case $1 in
  prefix) p=$(test_prefix); echo "$p status 0" ;;
  make) d=$(test_tmp unit); echo "$d $(stat -c %a "$d")" ;;
  shm) d=$(test_tmp unit /dev/shm); echo "$d $(stat -c %a "$d")" ;;
  check) test_tmp_check; echo "status $?" ;;
  full) test_tmp_check 2>/dev/full; echo "status $?" ;;
  twice) test_tmp_check; test_tmp_check; echo "status $?" ;;
  child) test_tmp_check; sh -c '. "$1"; test_tmp_check' sh "$LIB"; echo "status $?" ;;
esac
EOF
LIB=$ROOT/scripts/lib/exit.sh
export LIB
# work: a new W with its three roots, as TT_W, and as TT_T without /tmp/.
work() { TT_W=$(mktemp -d "$TMP/tt.XXXXXX"); TT_T=${TT_W#/tmp/}; mkdir "$TT_W/root" "$TT_W/shm" "$TT_W/tmpdir"; }
# tt SHELL CASE [DIR [VAR=VALUE...]]: the caller under SHELL, from DIR (W
# when not given), TMPDIR W/tmpdir unless a VAR=VALUE sets it; its stdout
# and stderr, W written W, |-separated, whatever its status (a caller
# stopped by a refused prefix writes no status line).
tt() {
  tt_sh=$1 tt_case=$2 tt_dir=${3:-$TT_W}; shift 2; [ $# -eq 0 ] || shift
  (cd "$tt_dir" && env -u KARVI_TEST_TMP_CHECKED -u NO_COLOR test_tmp_root="$TT_W/root" test_tmp_shm="$TT_W/shm" TMPDIR="$TT_W/tmpdir" "$@" \
    "$tt_sh" "$TMP/tmpcheck.sh" "$LIB" "$tt_case") >"$TT_W/out" 2>"$TT_W/err" || :
  printf '%s|%s' "$(cat "$TT_W/out")" "$(tr '\n' '|' <"$TT_W/err")" | sed "s|$TT_W|W|g"
}
WARN_HEAD="warning: test folders already exist:"
WARN_TAIL="An earlier test left them, or another test is running.|When no test runs, remove them:|  rm -rf"
TROOT=/tmp SHM=/dev/shm
for sh in sh bash; do
  work
  got=$(tt "$sh" make)
  case $got in "W/tmpdir/${P}unit."??????" 700|") got=ok ;; esac
  check "$sh test_tmp: under TMPDIR, ${P}NAME. and 6 random, 0700" ok "$got"
  got=$(cd "$TT_W" && env -u TMPDIR "$sh" "$TMP/tmpcheck.sh" "$LIB" make)
  u=${got% *}; u=${u#/tmp/}
  case ${got% *} in "$TROOT/${P}unit."??????) rmdir "/tmp/${u:?}"; got=ok ;; esac
  check "$sh test_tmp: under /tmp without TMPDIR" ok "$got"
  got=$(tt "$sh" make "$TT_W" TMPDIR="$TROOT/"); got=${got%"|"}
  u=${got% *}; u=${u#/tmp/}
  case ${got% *} in "$TROOT/${P}unit."?????? | "$TROOT//${P}unit."??????) rmdir "/tmp/${u:?}"; got=ok ;; esac
  check "$sh test_tmp: TMPDIR /tmp and a slash" ok "$got"
  got=$(tt "$sh" make "$TT_W" TMPDIR="$TROOT//$TT_T/tmpdir")
  case $got in "$TROOT//$TT_T/tmpdir/${P}unit."??????" 700|") got=ok ;; esac
  check "$sh test_tmp: TMPDIR below /tmp, a slash twice" ok "$got"
  got=$(tt "$sh" shm "$TT_W" TMPDIR=/srv); got=${got%"|"}
  u=${got% *}; u=${u#/dev/shm/}
  case $got in "$SHM/${P}unit."??????" 700") rmdir "/dev/shm/${u:?}"; got=ok ;; esac
  check "$sh test_tmp NAME /dev/shm: there, whatever TMPDIR" ok "$got"
  # Any other TMPDIR: refused on one line, its caller stopped. tmpdir is
  # there, but not written from /tmp/; W/link leads out of /tmp, W/none is not
  # there.
  ln -s /var "$TT_W/link"
  for d in /srv /dev/shm "$SHM/x" tmpdir "${TROOT}x" "$TROOT/.." "$TROOT/../srv" W/tmpdir/../tmpdir W/link W/none; do
    check "$sh test_tmp: TMPDIR [$d]: refused, its caller stopped" "|TMPDIR=\"$d\" refused: not /tmp or a folder below it|" \
      "$(tt "$sh" make "$TT_W" TMPDIR="$(printf '%s' "$d" | sed "s|^W/|$TT_W/|")")"
  done
  check "$sh test_tmp: TMPDIR with a newline: refused, shown as ?" "|TMPDIR=\"/srv/a?b\" refused: not /tmp or a folder below it|" \
    "$(tt "$sh" make "$TT_W" TMPDIR="/srv/a
b")"

  work
  check "$sh check: nothing there, no warning" "status 0|" "$(tt "$sh" check)"
  mkdir "$TT_W/root/${P}old.ab12CD"
  check "$sh check: an entry, the warning with its path, status 0, no colour into a file" \
    "status 0|$WARN_HEAD|  W/root/${P}old.ab12CD|$WARN_TAIL W/root/${P}*|" "$(tt "$sh" check)"
  check "$sh check: twice, one warning" \
    "status 0|$WARN_HEAD|  W/root/${P}old.ab12CD|$WARN_TAIL W/root/${P}*|" "$(tt "$sh" twice)"
  check "$sh check: a lane or a suite after it, one warning" \
    "status 0|$WARN_HEAD|  W/root/${P}old.ab12CD|$WARN_TAIL W/root/${P}*|" "$(tt "$sh" child)"
  check "$sh check: the mark in the environment, no warning" "status 0|" "$(tt "$sh" check "$TT_W" KARVI_TEST_TMP_CHECKED=1)"
  check "$sh check: TMPDIR the same folder, each entry once" \
    "status 0|$WARN_HEAD|  W/root/${P}old.ab12CD|$WARN_TAIL W/root/${P}*|" "$(tt "$sh" check "$TT_W" TMPDIR="$TT_W/root")"

  work
  mkdir -p "$TT_W/root/${P}lab.ab12CD/karvi"
  check "$sh check: its own lab alone, no warning" "status 0|" "$(tt "$sh" check "$TT_W/root/${P}lab.ab12CD/karvi")"
  mkdir "$TT_W/root/${P}lab.ab12CD/tmp"
  check "$sh check: the lab that holds TMPDIR alone, no warning" "status 0|" "$(tt "$sh" check "$TT_W" TMPDIR="$TT_W/root/${P}lab.ab12CD/tmp")"
  mkdir "$TT_W/root/${P}lab.ab12CD/tmp/${P}native.ab12CD"
  check "$sh check: an entry in TMPDIR, inside the lab" \
    "status 0|$WARN_HEAD|  W/root/${P}lab.ab12CD/tmp/${P}native.ab12CD|$WARN_TAIL W/root/${P}lab.ab12CD/tmp/${P}*|" \
    "$(tt "$sh" check "$TT_W/root/${P}lab.ab12CD/karvi" TMPDIR="$TT_W/root/${P}lab.ab12CD/tmp")"

  work
  for n in 1 2 3 4 5 6; do mkdir "$TT_W/root/${P}go.$n"; done
  mkdir "$TT_W/tmpdir/${P}deb.ab12CD"
  check "$sh check: seven in two roots, the first five and a count, both roots' command" \
    "status 0|$WARN_HEAD|  W/root/${P}go.1|  W/root/${P}go.2|  W/root/${P}go.3|  W/root/${P}go.4|  W/root/${P}go.5|  and 2 more|$WARN_TAIL W/root/${P}* W/tmpdir/${P}*|" \
    "$(tt "$sh" check)"

  # /dev/shm a third place; a command that cannot be misread whatever the
  # folder's name: a space and a quote quoted, a newline shown as ? with no
  # command; an entry named with a newline shown as ?, once; and stderr that
  # takes nothing, the caller going on, status 0.
  work
  mkdir "$TT_W/shm/${P}spool.ab12CD" "$TT_W/sp ace" "$TT_W/sp ace/${P}a.1" "$TT_W/it's" "$TT_W/it's/${P}b.1"
  check "$sh check: an entry in /dev/shm, its own command" \
    "status 0|$WARN_HEAD|  W/shm/${P}spool.ab12CD|$WARN_TAIL W/shm/${P}*|" "$(tt "$sh" check)"
  rmdir "/tmp/${TT_T:?}/shm/${P:?}spool.ab12CD"
  check "$sh check: TMPDIR with a space, in single quotes" \
    "status 0|$WARN_HEAD|  W/sp ace/${P}a.1|$WARN_TAIL 'W/sp ace'/${P}*|" "$(tt "$sh" check "$TT_W" TMPDIR="$TT_W/sp ace")"
  check "$sh check: TMPDIR with a quote, quoted as '\\''" \
    "status 0|$WARN_HEAD|  W/it's/${P}b.1|$WARN_TAIL 'W/it'\\''s'/${P}*|" "$(tt "$sh" check "$TT_W" TMPDIR="$TT_W/it's")"
  NL='
'
  mkdir "$TT_W/new${NL}line" "$TT_W/new${NL}line/${P}c.1" "$TT_W/root/${P}e${NL}x.1"
  check "$sh check: a newline in TMPDIR and in an entry's name, each as ?, no command for that TMPDIR" \
    "status 0|$WARN_HEAD|  W/root/${P}e?x.1|  W/new?line/${P}c.1|An earlier test left them, or another test is running.|When no test runs, remove them:|  rm -rf W/root/${P:?}*|No command for W/new?line: a control character in its name.|" \
    "$(tt "$sh" check "$TT_W" TMPDIR="$TT_W/new${NL}line")"
  check "$sh check: stderr that takes nothing (/dev/full): the caller goes on, status 0" "status 0|" "$(tt "$sh" full)"
done

# test_prefix under sh and bash: KARVI_TEST_PREFIX unset or empty, the
# default (DEF); a prefix it takes, as given; one it refuses, named on
# stderr with the reason, its caller stopped. Under a refused prefix
# test_tmp makes nothing, and test_tmp_check lists nothing and prints no
# command, the mark set or not; each stops its caller.
# shellcheck disable=SC2016 # the shell it starts expands it
DEF=$(env -u KARVI_TEST_PREFIX sh -c '. "$1"; test_prefix' sh "$LIB")
LONG=$(printf '%s' "${DEF%.}" | tr -c . x)x.
for sh in sh bash; do
  work
  # shellcheck disable=SC2016 # the shell it starts expands it
  check "$sh prefix unset: the default" "$DEF" "$(env -u KARVI_TEST_PREFIX "$sh" -c '. "$1"; test_prefix' sh "$LIB")"
  for v in '' "$DEF" kt. kvt.; do
    check "$sh prefix [$v]: taken" "${v:-$DEF} status 0|" "$(tt "$sh" prefix "$TT_W" KARVI_TEST_PREFIX="$v")"
  done
  while IFS='|' read -r v why; do
    check "$sh prefix [$v]: refused, its caller stopped" "|KARVI_TEST_PREFIX=\"$v\" refused: $why|" "$(tt "$sh" prefix "$TT_W" KARVI_TEST_PREFIX="$v")"
  done <<EOF
karvi-|could match karvi's names
karvi|could match karvi's names
k|could match karvi's names
ka|could match karvi's names
kar|could match karvi's names
karvi-test.|could match karvi's names
karvi.|could match karvi's names
tmp.|mktemp's default name
sem.|POSIX semaphores' name
kt/|a slash (TMPDIR names the folder)
../x.|a slash (TMPDIR names the folder)
kt|no final dot
KT.|only a-z and 0-9 before the dot
a b.|only a-z and 0-9 before the dot
kt..|only a-z and 0-9 before the dot
k.|under two characters before the dot
$LONG|longer than the default, $DEF
EOF
  # A control character in the value, shown as ? on the line.
  check "$sh prefix [a, a tab, b.]: refused, the tab as ?" "|KARVI_TEST_PREFIX=\"a?b.\" refused: only a-z and 0-9 before the dot|" \
    "$(tt "$sh" prefix "$TT_W" KARVI_TEST_PREFIX="a$(printf '\t')b.")"
  check "$sh prefix [a, a newline, b.]: refused, the newline as ?" "|KARVI_TEST_PREFIX=\"a?b.\" refused: only a-z and 0-9 before the dot|" \
    "$(tt "$sh" prefix "$TT_W" KARVI_TEST_PREFIX="a${NL}b.")"
  REFUSED="|KARVI_TEST_PREFIX=\"k\" refused: could match karvi's names|"
  mkdir "$TT_W/root/karvi-99999" "$TT_W/root/${P}old.ab12CD"
  check "$sh a refused prefix: test_tmp makes nothing, its caller stopped" "$REFUSED|" \
    "$(tt "$sh" make "$TT_W" KARVI_TEST_PREFIX=k)|$(ls -A "$TT_W/tmpdir")"
  check "$sh a refused prefix: test_tmp_check lists nothing, no command, its caller stopped" "$REFUSED" \
    "$(tt "$sh" check "$TT_W" KARVI_TEST_PREFIX=k)"
  check "$sh a refused prefix, the mark set: test_tmp_check refuses still" "$REFUSED" \
    "$(tt "$sh" check "$TT_W" KARVI_TEST_PREFIX=k KARVI_TEST_TMP_CHECKED=1)"
done

# In a folder of its own, each prefix taken, the default among them, takes
# its own folder alone in `rm -rf ROOT/PREFIX*`: never karvi's names
# (karvi-<uid>, karvi as /dev/shm/karvi, .karvi-*, karvi.toml), a
# semaphore (sem.*), nor another prefix's.
G=$(mktemp -d "$TMP/glob.XXXXXX")
mkdir "$G/karvi-99999" "$G/karvi" "$G/.karvi-atomic-1" "$G/karvi.toml" "$G/sem.1"
for q in "$DEF" kt. kvt.; do mkdir -p "$G/${q}x.1"; done
for q in "$DEF" kt. kvt.; do
  check "the prefix $q: its own folder alone" "${q}x.1 " "$(for e in "$G/$q"*; do printf '%s ' "${e#"$G"/}"; done)"
done

# Over the tree: a script, a library, the Makefile, or a file of packaging/
# (each whose first line names a shell, and debian/rules) makes its folder
# under the temp root through test_tmp alone. A mktemp at a command's start
# (a line's start, $(, or after ; & |) has its template in a folder of the
# script's own ("$VAR/...", VAR not TMPDIR). No path under /tmp, /var/tmp,
# /dev/shm, or TMPDIR is written by hand (${TMPDIR...}/X, $TMPDIR/X,
# /tmp/X, /var/tmp/X, /dev/shm/X), but karvi's own (/tmp/karvi-<uid>,
# /var/tmp/karvi-<uid>, /dev/shm/karvi): a line may read or test those,
# never make or remove them (mkdir, mktemp, rm, rmdir, touch, install, ln,
# cp, mv, tee). A remove may name a folder that test_tmp made:
# /tmp/${VAR:?} or /dev/shm/${VAR:?}. packaging/'s files but debian/rules
# are what karvi installs: they make karvi's own names at a site, and nothing else. Comment lines
# aside, and a line that runs its command in the container (through the
# suite's x or xsh, or docker exec) and says so, "# in the container" at
# its end: its paths are the container's; exit.sh is the function's.
# Unseen: a temp root held in a variable (T=/tmp; mkdir "$T/x"), a folder
# variable that holds the temp root, mktemp run another way (a variable,
# xargs), a write to karvi's own name by a redirect alone, and a path in
# another language's text (an awk or python program). Seen wrongly: a
# message or a read naming a temp path not karvi's own.
made=$(cd "$ROOT" && for f in scripts/*.sh scripts/lib/*.sh Makefile packaging/debian/rules $(find packaging -type f ! -name rules); do
  [ "$f" != scripts/lib/exit.sh ] || continue
  case $f in
    packaging/debian/rules | scripts/* | Makefile) ;;
    *) case $(head -n 1 "$f") in '#!'*sh*) ;; *) continue ;; esac ;;
  esac
  awk -v f="$f" '/^[[:space:]]*#/ || (/^[[:space:]]*(x|xsh)[[:space:]]|docker exec/ && /# in the container$/) { next }
    { t = $0; if (f == "Makefile" || f == "packaging/debian/rules") gsub(/\$\$/, "$", t)
      site = f ~ /^packaging\// && f != "packaging/debian/rules"
      makes = t ~ /(^|[^A-Za-z0-9_.-])(mkdir|mktemp|rm|rmdir|touch|install|ln|cp|mv|tee)([[:space:]]|$)/
      n = split(t, part, /[;&|]/); t = ""
      for (i = 1; i <= n; i++) {
        if (part[i] ~ /(^|[^A-Za-z0-9_.-])(rm|rmdir)[[:space:]]/) gsub(/(\/tmp|\/dev\/shm)\/\$\{[A-Za-z_]+:\?\}/, "", part[i])
        t = t (i == 1 ? "" : ";") part[i]
      } }
    t ~ /(^|\$\(|[;&|])[[:space:]]*mktemp([[:space:]]|\)|$)/ &&
      (t !~ /mktemp( +-[a-z]+)* +"\$\{?[A-Za-z_][A-Za-z0-9_]*\}?\// || t ~ /mktemp( +-[a-z]+)* +"\$\{?TMPDIR/) &&
      !(site && t ~ /karvi-/) {
      print f ":" FNR ": " $0; next }
    site || !makes { gsub(/(\/tmp|\/var\/tmp)\/karvi-|\/dev\/shm\/karvi([^A-Za-z0-9._-]|$)/, "", t) }
    t ~ /(\$\{TMPDIR[^}]*\}|\$TMPDIR|(^|[^A-Za-z0-9_.}\/-])(\/tmp|\/var\/tmp|\/dev\/shm))\/[A-Za-z0-9._$-]/ { print f ":" FNR ": " $0 }' "$f"
done)
check "every folder under the temp root through test_tmp" "" "$made"

# Over the tree: the default prefix is written in exit.sh alone, on its
# one tp_default line, and the Go tests' default (Default in
# internal/testdir) is the same. No other line of exit.sh but a comment, and
# no line of another shell file (tree_shells) writes it, not even a comment.
# Each takes the prefix through test_prefix or test_tmp.
check "the default prefix: internal/testdir's (got) as exit.sh's (want)" "$DEF" \
  "$(sed -n 's/^const Default = "\(.*\)"$/\1/p' "$ROOT/internal/testdir/testdir.go")"
. "$ROOT/scripts/lib/tree.sh"
literal=$(cd "$ROOT" && tree_shells | xargs -r -d '\n' grep -nF -- "${DEF%.}" |
  awk -v d="  tp_default=$DEF" '{ f = $0; sub(/:.*/, "", f); rest = $0; sub(/^[^:]*:[^:]*:/, "", rest) }
    f == "scripts/lib/exit.sh" && (rest ~ /^[[:space:]]*#/ || (rest == d && !seen++)) { next } { print }')
check "the default prefix written in exit.sh alone" "" "$literal"

# Over the library tests: a row, or a model script a test writes, writes by
# an absolute path alone ("$TMP/x", "$D/x", a model's "$STATE/x", /dev/null),
# never to a relative path or through .., which would land in the folder of
# whoever runs it. Quoted text, read left to right on its line, is no path
# here unless it is in double quotes and begins with $ or /: a message, an
# awk or sed program. Unseen: a write but a redirect (cp, mv, tee, mkdir,
# touch), a variable that holds a relative path, and a quote that a line
# opens and a later line closes.
written=$(cd "$ROOT" && for f in scripts/lib/*-test.sh; do
  awk -v f="$f" '
    # unquoted(X): X with the text of each quote taken out, but a double
    # quote that begins with $ or /, less the single quotes inside it (a
    # "$(awk ...)"); \047 is the single quote.
    function unquoted(x,   out, i, c, q, keep, inner) {
      out = ""; q = ""; inner = 0
      for (i = 1; i <= length(x); i++) {
        c = substr(x, i, 1)
        if (inner) { if (c == "\047") inner = 0 }
        else if (q == "") {
          out = out c
          if (c == "\"" || c == "\047") { q = c; keep = (c == "\"" && substr(x, i + 1, 1) ~ /[$\/]/) }
        } else if (q == "\"" && c == "\\") { if (keep) out = out c substr(x, i + 1, 1); i++ }
        else if (c == q) { q = ""; out = out c }
        else if (keep && c == "\047") inner = 1
        else if (keep) out = out c
      }
      return out
    }
    /^[[:space:]]*#/ { next }
    { s = unquoted($0)
      while (match(s, /(^|[^0-9&<\076=!-])[0-9]?\076\076?[[:space:]]*[^&[:space:])]/)) {
        split(substr(s, RSTART + RLENGTH - 1), w, /[[:space:];|&)]/)
        if (w[1] !~ /^"?[$\/]/ || w[1] ~ /\.\./) { print f ":" FNR ": " $0; next }
        s = substr(s, RSTART + RLENGTH)
      }
    }' "$f"
done)
check "every library test writes by an absolute path" "" "$written"

[ "$failures" -eq 0 ] || { echo "exit lib: $failures failed" >&2; exit 1; }
echo "exit lib: pass"
