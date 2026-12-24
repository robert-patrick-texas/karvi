#!/bin/sh
# What a copy of the tree leaves out, and which of its files are shell, in
# one place. Source it:
#
#   . "$ROOT/scripts/lib/tree.sh"
#   tar $TREE_EXCLUDES -cf OUT .
#
# TREE_EXCLUDES is tar's options for git's own folder and for what a checkout
# may hold at its root that is never published: a tool's folder
# (.claude/) and the working notes kept beside the code (STATUS.md,
# CLAUDE.local.md, local-notes/). git ignores those four, by .gitignore or a
# clone's own exclude file, so `git status` shows a tree that holds them as
# clean, and a tar of the tree as it stands would carry them into the source
# bundle and the package. Both are made through these options
# (package-source-bundle.sh, build-deb.sh), which scripts/lib/tree-test.sh
# checks. Each word is one option with no space in it, so $TREE_EXCLUDES is
# written unquoted.
# shellcheck disable=SC2034 # read by the scripts that source this file
TREE_EXCLUDES='--exclude=./.git --exclude=./.claude --exclude=./STATUS.md --exclude=./CLAUDE.local.md --exclude=./local-notes'

# tree_kept NAME: a status, 1 when TREE_EXCLUDES leaves out NAME at the
# tree's root, else 0. Each pattern is matched as tar matches it at the
# root: unquoted, so its wildcards work, against ./NAME and NAME.
# check-deb.sh compares the root's documents a copy keeps through it, and
# scripts/lib/tree-test.sh checks it against the bundle.
# POSIX sh: no local; the function's variable carries the tk_ prefix.
tree_kept() {
  # shellcheck disable=SC2254 # the pattern's wildcards are tar's
  for tk_x in $TREE_EXCLUDES; do
    tk_x=${tk_x#--exclude=}
    case ./$1 in $tk_x) return 1 ;; esac
    case $1 in $tk_x) return 1 ;; esac
  done
}

# tree_shells prints the shell files below the current folder, one a line:
# the Makefile, packaging/'s files, each *.sh, and each file whose first line
# names a shell. vendor/, bin/, dist/, and dot folders are left out. The
# rules over the tree read it (exit-test.sh, lab-test.sh). Its variable
# carries the ts_ prefix.
tree_shells() {
  find . \( -name vendor -o -name bin -o -name dist -o -name '.?*' \) -prune -o -type f -print |
    while IFS= read -r ts_f; do
      case $ts_f in
        ./Makefile | ./packaging/* | *.sh) printf '%s\n' "${ts_f#./}" ;;
        *) case $(head -c 64 "$ts_f" | head -n 1) in '#!'*sh*) printf '%s\n' "${ts_f#./}" ;; esac ;;
      esac
    done
}
