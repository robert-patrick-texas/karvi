#!/bin/bash
# Tab completion (the command's and the helpers')
# against the prebuilt karvi binary and the helpers beside it: the bash
# function karvi installs, sourced from the executable's own constant and
# driven under bash's completion machinery on a lab inventory and scoreboard
# for karvi and on the flag sets for karvi-prune and karvi-audit, and the
# three hidden words behind it. Runs without a network and writes nothing outside its own
# directory.
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
KARVI=${KARVI:-$ROOT/bin/karvi-linux-amd64}
PRUNE=${KARVI_PRUNE:-$(dirname "$KARVI")/karvi-prune}
AUDIT=${KARVI_AUDIT:-$(dirname "$KARVI")/karvi-audit}
. "$ROOT/scripts/lib/json.sh"; . "$ROOT/scripts/lib/host.sh"
host_config_clean "$KARVI"   # refused on a host whose configuration reaches karvi
. "$ROOT/scripts/lib/exit.sh"; TMP=$(test_tmp completion); T=${TMP#/tmp/}
host_trust_store "$TMP"   # the trust store under the work directory, never the operator's
cleanup() { rm -rf "/tmp/${T:?}"; }
. "$ROOT/scripts/lib/lab.sh"; on_exit cleanup
install -d -m 700 "$TMP/home" "$TMP/state" "$TMP/state/scoreboards" "$TMP/bin"
lab_places "$TMP/places.toml" "$TMP/state"
ln -s "$KARVI" "$TMP/bin/karvi"
ln -s "$PRUNE" "$TMP/bin/karvi-prune"
ln -s "$AUDIT" "$TMP/bin/karvi-audit"
export PATH=$TMP/bin:$PATH HOME=$TMP/home

printf 'name,management_address,platform\ncore-nyc-01,192.0.2.1,cisco_ios\nedge-sfo-02,192.0.2.2,generic\n' >"$TMP/inv.csv"
for id in 260925-101010-00 260925-090909-00; do
  printf '{"schema_version":5,"activity_id":"%s","job_id":"%s","operator":{"username":"u"},"mode":"run","status":"complete","started_at":"2026-09-25T10:00:00Z","last_updated_at":"2026-09-25T10:00:01Z"}\n' "$id" "$id" >"$TMP/state/scoreboards/$id.json"
done
CFG=$TMP/karvi.toml
cat >"$CFG" <<EOF_CFG
[[inventory-source]]
name = "lab"
type = "csv"
path = "$TMP/inv.csv"
required = true
mode = "header"
delimiter = ","
mandatory-fields = ["name", "platform"]
[inventory-source.mappings]
name = ["name"]
management_address = ["management_address"]
platform = ["platform"]
EOF_CFG
chmod 600 "$CFG"
# Two sources list router1 and router2, one with a name transform: the
# other source's devices have only their IDs, name:routerN, as their words.
printf 'name,management_address\nrouter1,192.0.2.11\nrouter2,192.0.2.12\n' >"$TMP/routers.csv"
CFG2=$TMP/colon.toml
cat >"$CFG2" <<EOF_CFG
[[inventory-source]]
name = "tenant-a"
type = "csv"
path = "$TMP/routers.csv"
required = true
name-transform = "tenant-a"
[[inventory-source]]
name = "plain"
type = "csv"
path = "$TMP/routers.csv"
required = true
[name-transform.tenant-a]
operations = [{op = "add-suffix", suffix = ".example.net"}]
EOF_CFG
chmod 600 "$CFG2"

. "$ROOT/scripts/lib/rows.sh"

# karvi takes its places under the home of the passwd entry, not $HOME: the
# hidden words write nothing there or in the host's shared places.
home=$(host_passwd_home)
places_before=$(host_places "$home")
state_before=$(cd "$TMP/state" && find . | sort)   # the scoreboards above, nothing else

# The hidden word, as the function calls it: hidden EXE NAME CURSOR WORD...,
# CURSOR the index of the word under the cursor (the last word, or one past
# it for a Tab after a space); the candidates in $TMP/out. word is karvi's,
# pword karvi-prune's, aword karvi-audit's.
hidden() {
  local exe=$1 name=$2; shift 2
  "$exe" __complete "$@" >"$TMP/out" 2>"$TMP/err" </dev/null || fail "$name: exit $?"
  [ ! -s "$TMP/err" ] || fail "$name: stderr $(head -1 "$TMP/err")"
}
word() { hidden "$KARVI" "$@"; }
pword() { hidden "$PRUNE" "$@"; }
aword() { hidden "$AUDIT" "$@"; }
lines() { # lines NAME LINE...  the output is exactly these lines
  local name=$1; shift
  printf '%s\n' "$@" >"$TMP/want"
  cmp -s "$TMP/want" "$TMP/out" || fail "$name: got $(tr '\n' '|' <"$TMP/out"), want $(tr '\n' '|' <"$TMP/want")"
}
has() { grep -qx -- "$2" "$TMP/out" || fail "$1: lacks $2 in $(tr '\n' '|' <"$TMP/out")"; }
empty() { [ ! -s "$TMP/out" ] || fail "$1: got $(tr '\n' '|' <"$TMP/out"), want nothing"; }

word w1 1 karvi ru;                               lines w1 run
word w2 2 karvi run --tar;                        lines w2 --target
word w3 7 karvi --config "$TMP/places.toml" --config "$CFG" run --target;     lines w3 core-nyc-01 edge-sfo-02
word w4 7 karvi --config "$TMP/places.toml" --config "$CFG" job follow;       has w4 260925-101010-00; has w4 --format
word w5 9 karvi --config "$TMP/places.toml" --config "$CFG" run --target core-nyc-01 show;  empty w5
word w6 2 karvi --set output.r;                   lines w6 output.reserve-multiplier= output.root=
word w7 2 karvi --config;                         lines w7 :files
word w8 3 karvi run --order;                      lines w8 default random shuffle sorted
word w9 2 karvi setup t;                          lines w9 tab
word w10 0 karvi;                                 empty w10
word w11 1 karvi --set=display.col;               has w11 --set=display.color=; has w11 --set=display.colors.success=
[ "$(cd "$TMP/state" && find . | sort)" = "$state_before" ] || fail "the hidden word created state: $(cd "$TMP/state" && find . | sort | tr '\n' ' ')"
host_places_unchanged "$home" "$places_before" || fail "the hidden word wrote in karvi's places"
places_before=$(host_places "$home")   # the helper's words judged on their own

# The helper's hidden word: its flags from its own flag set, a flag's
# words, the path directive, an inline value, nothing after -- or a
# positional; and no private root resolved (nothing under the lab's home or
# in karvi's places under the passwd entry's).
FLAGS=(--basedir --days --dry-run --format --minfree --scoreboards --sharedroot --verbose)
pword p1 1 karvi-prune;                            lines p1 "${FLAGS[@]}"
pword p2 1 karvi-prune --d;                        lines p2 --days --dry-run
pword p3 2 karvi-prune --format;                   lines p3 jsonl text
pword p4 2 karvi-prune --sharedroot;               lines p4 auto none :files
pword p5 2 karvi-prune --scoreboards;              lines p5 :files
pword p6 1 karvi-prune --format=js;                lines p6 --format=jsonl
pword p7 3 karvi-prune --days 7;                   lines p7 "${FLAGS[@]}"
pword p8 2 karvi-prune --days;                     empty p8
pword p9 2 karvi-prune --;                         empty p9
pword p10 2 karvi-prune extra;                     empty p10
[ -z "$(ls -A "$TMP/home")" ] || fail "the helper's hidden word wrote under the home: $(ls -A "$TMP/home")"
host_places_unchanged "$home" "$places_before" || fail "the helper's hidden word wrote in karvi's places"

# karvi-audit's hidden word: its long flags alone, a one-letter spelling
# completing to nothing; nothing for a value Tab cannot know (a name, a
# time), after a positional, or after --.
AFLAGS=(--device --follow --grep --lines --nocolor --operator --reverse --since --until)
aword a1 1 karvi-audit;                            lines a1 "${AFLAGS[@]}"
aword a2 1 karvi-audit --f;                        lines a2 --follow
aword a3 1 karvi-audit -f;                         empty a3
aword a4 2 karvi-audit -o;                         empty a4
aword a5 2 karvi-audit --since;                    empty a5
aword a6 3 karvi-audit -n 5;                       lines a6 "${AFLAGS[@]}"
aword a7 2 karvi-audit extra;                      empty a7
aword a8 2 karvi-audit --;                         empty a8

# setup tab as the operator: refused before anything is looked at.
set +e
"$KARVI" setup tab >"$TMP/out" 2>"$TMP/err" </dev/null; rc=$?
set -e
[ "$rc" -eq 9 ] || fail "s1: setup tab as the operator exited $rc, want 9"
grep -q '^setup_requires_root: ' "$TMP/err" || fail "s1: $(head -1 "$TMP/err")"
[ ! -s "$TMP/out" ] || fail "s1: stdout must be empty"

# The bash function itself, driven under bash's completion machinery with
# the bash-completion library, which supplies the split of the line and the
# file generator; without the library the function is not driven. Each row is
# driven twice: under the library's current names alone (its compatibility
# file is not loaded), and under the older names alone, which are all that
# bash-completion 2.11 has (Ubuntu 24.04). The answers must be the same. On a
# host with 2.11 both are the library's own. The function is the Go constant of
# internal/cli/setup_tab.go, which is what setup tab writes (TestSetupTab
# holds the written file to it byte for byte); the suite has no root, so it
# takes the constant from the source tree beside the executable.
LIB=/usr/share/bash-completion/bash_completion
if [ -r "$LIB" ]; then
  SCRIPT=$TMP/karvi.bash
  awk '/^const completionScript = `/{f=1; next} f && /^`$/{exit} f' "$ROOT/internal/cli/setup_tab.go" >"$SCRIPT"
  grep -q '^complete -F _karvi karvi$' "$SCRIPT" || fail "b0: the script was not extracted"
  grep -q '^complete -F _karvi karvi-prune$' "$SCRIPT" || fail "b0: karvi-prune is not registered"
  grep -q '^complete -F _karvi karvi-audit$' "$SCRIPT" || fail "b0: karvi-audit is not registered"
  # The library turns hostcomplete off, which takes @ out of COMP_WORDBREAKS;
  # this shell does the same, so typed splits a line as a shell with the
  # library does.
  # NOEQ and NOCOLON are the breaks of a shell that has taken = or : out.
  shopt -u hostcomplete; unset WB
  NOEQ=${COMP_WORDBREAKS//=} NOCOLON=${COMP_WORDBREAKS//:}
  # The function runs in this folder, whose names hold a colon or an = (f
  # rows); the home holds a:hdir (f15).
  install -d -m 700 "$TMP/d/a:dir" "$TMP/d/sub" "$HOME/a:hdir"
  : >"$TMP/d/a:b.toml"; : >"$TMP/d/x=y.toml"
  # drive NAME CWORD LINE WORD... : COMPREPLY after the function, one per
  # line in C order (readline sorts them too), with COMP_WORDS the WORDs,
  # COMP_LINE the LINE, and the cursor at its end. The function is called as
  # bash calls it, with the command word, bash's own text of the current
  # word, and the previous word (17.1: the command word names the executable
  # asked). bash's text is the part of the word after a quote, and empty
  # when the word is only = or : breaks. bash runs compopt only in a real
  # completion, so here each call prints its options after the candidates
  # (compopt -o nospace), from an array no library function has as a local.
  # WB, when set, is the row's COMP_WORDBREAKS. A row
  # fails when the function leaves a new variable set in the shell
  # (COMPREPLY and bash's BASH_REMATCH aside). bind turns readline on, with
  # no inputrc, so compgen reads a ~/ path as bash does at a Tab. names is
  # current or older: for older, _comp_initialize gets its older name,
  # _filedir is the compatibility file's, and _comp_compgen answers the
  # library alone.
  drive() {
    local name=$1 names text brk=${WB:-$COMP_WORDBREAKS}; shift
    local words=("${@:3}")
    text=${words[$1]} brk=${brk//[^=:]}
    [ -z "$brk" ] || [ -n "${text//[$brk]}" ] || text=
    text=${text#*[\"\']}
    for names in older current; do
      (cd "$TMP/d" && NAMES=$names TEXT=$text INPUTRC=/dev/null BASH_COMPLETION_COMPAT_IGNORE=000_bash_completion_compat.bash bash -c '
        set -u
        . "$1"; . "$2"; shift 2
        if [ "$NAMES" = older ] && declare -F _comp_initialize >/dev/null; then
          body=$(declare -f _comp_initialize)
          eval "_init_completion${body#_comp_initialize}"
          _filedir() { _comp_compgen -a filedir "$@"; }
          unset -f _comp_initialize
          eval "lib$(declare -f _comp_compgen)"
          _comp_compgen() {
            [ "${FUNCNAME[1]}" != _karvi ] || { echo "_comp_compgen: command not found" >&2; return 127; }
            lib_comp_compgen "$@"
          }
        fi
        bind 2>/dev/null
        [ -z "${WB:-}" ] || COMP_WORDBREAKS=$WB
        COMP_CWORD=$1 COMP_LINE=$2; shift 2
        COMP_WORDS=("$@")
        COMP_POINT=${#COMP_LINE}
        compopts=(); compopt() { local IFS=" "; compopts+=("$*"); }
        v=; declare -A had=(); for v in $(compgen -v); do had[$v]=1; done
        _karvi "${COMP_WORDS[0]}" "$TEXT" "${COMP_WORDS[COMP_CWORD - 1]}"
        for v in $(compgen -v); do
          [ -n "${had[$v]:-}" ] || [ "$v" = COMPREPLY ] || [ "$v" = BASH_REMATCH ] || echo "the function left $v set" >&2
        done
        printf "%s\n" "${COMPREPLY[@]}" | LC_ALL=C sort
        [ ${#compopts[@]} -eq 0 ] || printf "compopt %s\n" "${compopts[@]}"
      ' bash "$LIB" "$SCRIPT" "$@") >"$TMP/$names" 2>"$TMP/err" || fail "$name: $names names: bash exit $?"
      [ ! -s "$TMP/err" ] || fail "$name: $names names: stderr $(head -1 "$TMP/err")"
    done
    cmp -s "$TMP/older" "$TMP/current" || fail "$name: older names: got $(tr '\n' '|' <"$TMP/older"), want $(tr '\n' '|' <"$TMP/current")"
    mv "$TMP/current" "$TMP/out"
  }
  # tab NAME CWORD WORD... : bash's words given whole, the line the words
  # joined by spaces; a Tab after a space is an empty last word, as bash
  # passes it.
  tab() { local name=$1 cword=$2; shift 2; drive "$name" "$cword" "$*" "$@"; }
  # typed NAME WORD... : the line as typed, the WORDs joined by spaces, the
  # cursor in the last word. bash splits each word again at every run of
  # COMP_WORDBREAKS characters (name:r is name, :, and r), and so does this,
  # at WB's characters when WB is set.
  typed() {
    local name=$1 w i c kind last part words=()
    shift
    for w in "$@"; do
      part='' last=''
      for ((i = 0; i < ${#w}; i++)); do
        c=${w:i:1} kind=text
        [[ ${WB:-$COMP_WORDBREAKS} != *"$c"* ]] || kind=sep
        if [ -n "$part" ] && [ "$kind" != "$last" ]; then words+=("$part"); part=''; fi
        part+=$c last=$kind
      done
      words+=("$part")
    done
    drive "$name" $((${#words[@]} - 1)) "$*" "${words[@]}"
  }
  tab b1 1 karvi ru;                                 lines b1 run
  tab b2 2 karvi run --tar;                          lines b2 --target
  tab b3 7 karvi --config "$TMP/places.toml" --config "$CFG" run --target "";    lines b3 core-nyc-01 edge-sfo-02
  tab b4 7 karvi --config "$TMP/places.toml" --config "$CFG" run --target e;     lines b4 edge-sfo-02
  tab b5 7 karvi --config "$TMP/places.toml" --config "$CFG" job follow "";      has b5 260925-090909-00; has b5 --echo
  tab b6 9 karvi --config "$TMP/places.toml" --config "$CFG" run --target core-nyc-01 show "";  lines b6 ""
  tab b7 2 karvi --set output.r;                     lines b7 output.reserve-multiplier= output.root=
  WB=$NOEQ tab b8 1 karvi --set=display.colors.tar;  lines b8 --set=display.colors.target= "compopt -o nospace"
  tab b9 2 karvi setup "";                           lines b9 --help shared tab
  # Where bash splits at = or :, it replaces only the text after the word's
  # last one, so each candidate keeps only the text after it; a shell that
  # does not split there (WB: b8, pb4, c5) gets the whole word. c1 to c5: a
  # device's only word holds a colon.
  typed c1 karvi --config "$TMP/places.toml" --config "$CFG2" run --target na;            lines c1 name:router1 name:router2
  typed c2 karvi --config "$TMP/places.toml" --config "$CFG2" run --target name:r;        lines c2 router1 router2
  typed c3 karvi --config "$TMP/places.toml" --config "$CFG2" run --target name:router1;  lines c3 router1
  typed c4 karvi --config "$TMP/places.toml" --config "$CFG2" run --target=name:r;        lines c4 router1 router2
  WB=$NOCOLON typed c5 karvi --config "$TMP/places.toml" --config "$CFG2" run --target name:r;  lines c5 name:router1 name:router2
  typed e1 karvi --set=display.colors.tar;           lines e1 display.colors.target= "compopt -o nospace"
  # The helpers through the same function.
  tab pb1 1 karvi-prune --d;                         lines pb1 --days --dry-run
  tab pb2 2 karvi-prune --format "";                 lines pb2 jsonl text
  tab pb3 2 karvi-prune --sharedroot "";             lines pb3 auto none
  WB=$NOEQ tab pb4 1 karvi-prune --format=js;        lines pb4 --format=jsonl
  typed pe1 karvi-prune --format=js;                 lines pe1 jsonl
  # An operator's variable named split, which 2.11's _init_completion reads.
  split=1 typed pe2 karvi-prune --format=js;         lines pe2 jsonl
  tab pb5 3 karvi-prune --days 7 "";                 lines pb5 "${FLAGS[@]}"
  tab pb6 2 karvi-prune extra "";                    lines pb6 ""
  # A path option's file names, from the library's file generator in the
  # folder above, each trimmed as every candidate is. A directory whose
  # candidate is not its bare name gets its / from the function (f3, f4,
  # f11); readline adds it to a bare name (f1, f10). One directory takes no
  # space.
  tab f1 2 karvi-prune --scoreboards "";             lines f1 a:b.toml a:dir sub x=y.toml "compopt -o filenames"
  typed f2 karvi-prune --scoreboards a:b;            lines f2 b.toml "compopt -o filenames"
  typed f3 karvi-prune --scoreboards a:;             lines f3 b.toml dir/ "compopt -o filenames"
  typed f4 karvi-prune --scoreboards a:d;            lines f4 dir/ "compopt -o filenames" "compopt -o nospace"
  typed f5 karvi-prune --scoreboards a:z;            lines f5 ""
  typed f6 karvi-prune --scoreboards=a:b;            lines f6 b.toml "compopt -o filenames"
  typed f7 karvi-prune --scoreboards x=y;            lines f7 y.toml "compopt -o filenames"
  typed f8 karvi --config a:b;                       lines f8 b.toml "compopt -o filenames"
  typed f9 karvi config validate a:b;                lines f9 b.toml "compopt -o filenames"
  WB=$NOCOLON typed f10 karvi-prune --scoreboards a:;  lines f10 a:b.toml a:dir "compopt -o filenames"
  WB=$NOEQ typed f11 karvi-prune --scoreboards=s;    lines f11 --scoreboards=sub/ "compopt -o filenames" "compopt -o nospace"
  # The path is the text after the first = (f12), for one dash too (f14). A
  # quote after the = is not in bash's text (f13, f17). ~/ is the home (f15).
  typed f12 karvi-prune --scoreboards=x=y;           lines f12 y.toml "compopt -o filenames"
  drive f13 3 "karvi-prune --scoreboards='a:b" karvi-prune --scoreboards = "'a:b";  lines f13 a:b.toml "compopt -o filenames"
  typed f14 karvi-prune -scoreboards=a:b;            lines f14 b.toml "compopt -o filenames"
  typed f15 karvi-prune --scoreboards '~/a:hd';      lines f15 hdir/ "compopt -o filenames" "compopt -o nospace"
  WB=$NOEQ drive f17 1 "karvi-prune --scoreboards='a:b" karvi-prune "--scoreboards='a:b";  lines f17 a:b.toml "compopt -o filenames"
  # A word that begins with $ is a variable's name: the library completes
  # it, and the function stops there.
  typed v1 karvi-prune --scoreboards '$BASH_VERS';   lines v1 '$BASH_VERSINFO' '$BASH_VERSION'
  tab ab1 1 karvi-audit --f;                         lines ab1 --follow
  tab ab2 3 karvi-audit -o netops "";                lines ab2 "${AFLAGS[@]}"
  tab ab3 2 karvi-audit -d "";                       lines ab3 ""
  echo "completion-smoke: the function driven under bash $BASH_VERSION with $LIB"
else
  echo "completion-smoke: $LIB absent; the function was not driven (the hidden word was)"
fi

finish completion-smoke
