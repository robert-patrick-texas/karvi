#!/bin/sh
# The check of scripts/lib/tree.sh: the source bundle of a model tree that
# holds git's folder, a tool's, and the working notes at its root
# leaves each of them out and keeps the rest, bin/ and a file of a note's
# name below the root among it; tree_kept keeps a root name just when the
# bundle does, and as tar does under a model list with a wildcard and a bare
# name; each script that tars the tree does so through TREE_EXCLUDES,
# none with a .git exclude of its own; and check-deb.sh compares the root's
# documents through tree_kept. tree_shells names a model's shell files.
set -eu
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
. "$ROOT/scripts/lib/exit.sh"
TMP=$(test_tmp tree-test); T=${TMP#/tmp/}
cleanup() { rm -rf "/tmp/${T:?}"; }
on_exit cleanup
failures=0
check() { # check NAME WANT GOT
  if [ "$2" = "$3" ]; then echo "tree lib: $1: pass"; else echo "tree lib: $1: FAIL: want [$2] got [$3]" >&2; failures=$((failures + 1)); fi
}

# The model tree: the bundle's script and what it sources, as the tree has
# them, with a file under each name that stays out and each that ships.
M=$TMP/tree
mkdir -p "$M/scripts/lib" "$M/docs" "$M/bin" "$M/.git" "$M/.claude/worktrees/agent-1" "$M/local-notes"
cp "$ROOT/scripts/package-source-bundle.sh" "$M/scripts/"
cp "$ROOT/scripts/lib/exit.sh" "$ROOT/scripts/lib/tree.sh" "$M/scripts/lib/"
echo 0.0.0 >"$M/VERSION"
for f in README.md docs/STATUS.md bin/karvi .gitignore \
  .git/config .claude/settings.local.json .claude/worktrees/agent-1/README.md \
  STATUS.md CLAUDE.local.md local-notes/note.md; do
  echo "$f" >"$M/$f"
done
"$M/scripts/package-source-bundle.sh" "$TMP/bundle.tar.gz" >/dev/null
check "the bundle's files" \
  ".gitignore README.md VERSION bin/karvi docs/STATUS.md scripts/lib/exit.sh scripts/lib/tree.sh scripts/package-source-bundle.sh" \
  "$(tar -tzf "$TMP/bundle.tar.gz" | sed -n 's|^karvi-v0\.0\.0/\(.*[^/]\)$|\1|p' | LC_ALL=C sort | tr '\n' ' ' | sed 's/ $//')"
# roots: the root names of a tar listing on stdin, its first folder taken
# off. kept: the model's root names that tree_kept keeps. Each sorted, on
# one line.
roots() { sed -n 's|^[^/]*/\([^/][^/]*\).*|\1|p' | LC_ALL=C sort -u | tr '\n' ' ' | sed 's/ $//'; }
kept() {
  for kt_p in "$M"/* "$M"/.[!.]*; do
    if tree_kept "${kt_p##*/}"; then echo "${kt_p##*/}"; fi
  done | LC_ALL=C sort | tr '\n' ' ' | sed 's/ $//'
}
. "$ROOT/scripts/lib/tree.sh"
# tree_kept keeps a name at the model's root just when the bundle holds it.
check "tree_kept as the bundle" "$(tar -tzf "$TMP/bundle.tar.gz" | roots)" "$(kept)"
# tree_kept matches as tar does under a model list: a wildcard, and a bare
# name, which tar matches at any depth, the root among them.
TREE_EXCLUDES='--exclude=./READ*.md --exclude=VERSION'
# shellcheck disable=SC2086 # TREE_EXCLUDES: one option a word
check "tree_kept as tar, a wildcard and a bare name" "$(cd "$M" && tar $TREE_EXCLUDES -cf - . | tar -tf - | roots)" "$(kept)"

# tree_shells names a shell file by its place, its name, or its first line,
# and leaves out vendor/, bin/, and dot folders.
mkdir "$M/examples" "$M/packaging" "$M/vendor"
for f in Makefile packaging/page.8 vendor/v.sh bin/b.sh .claude/c.sh; do : >"$M/$f"; done
printf '#!/bin/bash\n' >"$M/examples/hook"
printf '#!/usr/bin/awk -f\n' >"$M/examples/table"
check "tree_shells: the model's shell files" \
  "Makefile examples/hook packaging/page.8 scripts/lib/exit.sh scripts/lib/tree.sh scripts/package-source-bundle.sh" \
  "$(cd "$M" && tree_shells | LC_ALL=C sort | tr '\n' ' ' | sed 's/ $//')"

# Each script that tars the tree takes the options, on one line of its own
# text, and no script but the library excludes git's folder itself.
for t in package-source-bundle build-deb; do
  check "$t.sh through TREE_EXCLUDES" 1 "$(grep -c '^[^#]*[$]TREE_EXCLUDES' "$ROOT/scripts/$t.sh" || true)"
done
others=$(cd "$ROOT" && grep -rnE '^[^#]*--exclude=\./\.git' scripts Makefile | grep -v '^scripts/lib/tree\.sh:' || true)
check "no .git exclude outside the library" "" "$others"
# check-deb.sh skips the root's documents a copy leaves out, as the copy does:
# tree.sh sourced and the loop over them, word for word. A test of
# check-deb.sh itself needs a package.
# shellcheck disable=SC2016 # check-deb.sh's text
check "check-deb.sh through tree_kept" '. "$(dirname -- "$0")/lib/tree.sh"
for cd_f in "$TREE"/*.md; do
  tree_kept "${cd_f##*/}" || continue
  same_file "$cd_f" "$DOC/${cd_f##*/}"
done' "$(sed -n '/^\. "\$(dirname -- "\$0")\/lib\/tree\.sh"$/,/^done$/p' "$ROOT/scripts/check-deb.sh")"

[ "$failures" -eq 0 ] || { echo "tree lib: $failures failed" >&2; exit 1; }
echo "tree lib: pass"
