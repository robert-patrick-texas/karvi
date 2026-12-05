#!/bin/sh
# The check of scripts/lib/tree.sh: the source bundle of a model tree that
# holds git's folder, a tool's, and the working notes at its root
# leaves each of them out and keeps the rest, bin/ and a file of a note's
# name below the root among it; and each script that tars the tree does so
# through TREE_EXCLUDES, none with a .git exclude of its own.
set -eu
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
. "$ROOT/scripts/lib/exit.sh"
TMP=$(test_tmp tree-test)
cleanup() { rm -rf "${TMP:?}"; }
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

# Each script that tars the tree takes the options, on one line of its own
# text, and no script but the library excludes git's folder itself.
for t in package-source-bundle build-deb; do
  check "$t.sh through TREE_EXCLUDES" 1 "$(grep -c '^[^#]*[$]TREE_EXCLUDES' "$ROOT/scripts/$t.sh" || true)"
done
others=$(cd "$ROOT" && grep -rnE '^[^#]*--exclude=\./\.git' scripts Makefile | grep -v '^scripts/lib/tree\.sh:' || true)
check "no .git exclude outside the library" "" "$others"

[ "$failures" -eq 0 ] || { echo "tree lib: $failures failed" >&2; exit 1; }
echo "tree lib: pass"
