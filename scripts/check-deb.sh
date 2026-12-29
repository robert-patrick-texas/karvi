#!/bin/sh
# check-deb.sh PACKAGE TREE: the Debian package `make deb` built from TREE
# (a checkout or an extracted release bundle), checked against it
# (docs/EXAMPLES.md chapter 43). The release verifier runs it on the package
# of the tree it verifies, and the release's artifact step on the package of
# the bundle:
#   - the executables are TREE's bin/ bytes, one for each command TREE's
#     `make bin-list` names;
#   - every document and example configuration packaging/debian/rules
#     installs is in the package under its own name, the same bytes, so none
#     was gzipped or left out;
#   - karvi-sysutil, the release signers, and the service account's template
#     unit are the tree's bytes, the template where systemd finds a package's
#     units; and README.md and the signers file's own comments give each
#     signer's fingerprint, which a first install compares by hand;
#   - every unit's Documentation=file: target is in the package;
#   - configs/reference.toml under the documents reaches the one copy under
#     /usr/share/karvi;
#   - lintian reports no error or warning that the package does not
#     override (packaging/debian/karvi.lintian-overrides).
# POSIX sh: no local; the functions' variables carry the cd_ prefix.
set -eu

[ $# -eq 2 ] || { echo "usage: check-deb.sh PACKAGE TREE" >&2; exit 2; }
PKG=$1
TREE=$(CDPATH='' cd -- "$2" && pwd)
command -v dpkg-deb >/dev/null 2>&1 || { echo "check-deb: dpkg-deb not found (the dpkg-dev package)" >&2; exit 2; }
command -v lintian >/dev/null 2>&1 || { echo "check-deb: lintian not found (the lintian package)" >&2; exit 2; }
command -v ssh-keygen >/dev/null 2>&1 || { echo "check-deb: ssh-keygen not found (the openssh-client package)" >&2; exit 2; }
command -v make >/dev/null 2>&1 || { echo "check-deb: make not found (the make package)" >&2; exit 2; }

cd_failed=0
fail() { echo "check-deb: $*" >&2; cd_failed=1; }

. "$(dirname -- "$0")/lib/exit.sh"; cd_work=$(test_tmp check-deb); cd_t=${cd_work#/tmp/}
cleanup() { rm -rf "/tmp/${cd_t:?}"; }
on_exit cleanup
R=$cd_work/root
dpkg-deb -x "$PKG" "$R"
DOC=$R/usr/share/doc/karvi

# The commands are the links make bin-list names, "l bin/NAME -> TARGET".
# The name alone is read: the package carries the linux-amd64 executables,
# whatever GOOS and GOARCH the environment sets.
make -s --no-print-directory -C "$TREE" bin-list >"$cd_work/bin-list" ||
  { echo "check-deb: make bin-list failed in $TREE" >&2; exit 2; }
cd_cmds=$(sed -n 's|^l bin/\([^ ]*\) -> .*|\1|p' "$cd_work/bin-list")
[ -n "$cd_cmds" ] || fail "make bin-list in $TREE names no command"
for cd_exe in $cd_cmds; do
  cmp -s "$TREE/bin/$cd_exe-linux-amd64" "$R/usr/bin/$cd_exe" ||
    fail "usr/bin/$cd_exe is not $TREE/bin/$cd_exe-linux-amd64"
done

# same_file SOURCE INSTALLED: the tree's file installed as itself.
same_file() {
  cmp -s "$1" "$2" || fail "${2#"$R"/} is missing or differs from ${1#"$TREE"/}"
}
# The package is built from a copy of the tree, which leaves out a
# checkout's working notes (scripts/lib/tree.sh): the root's documents
# less those.
. "$(dirname -- "$0")/lib/tree.sh"
for cd_f in "$TREE"/*.md; do
  tree_kept "${cd_f##*/}" || continue
  same_file "$cd_f" "$DOC/${cd_f##*/}"
done
for cd_f in "$TREE"/docs/*.md; do same_file "$cd_f" "$DOC/docs/${cd_f##*/}"; done
for cd_f in "$TREE"/release/*.md; do same_file "$cd_f" "$DOC/release/${cd_f##*/}"; done
for cd_f in "$TREE"/examples/*; do same_file "$cd_f" "$DOC/examples/${cd_f##*/}"; done
same_file "$TREE/configs/development.toml" "$DOC/configs/development.toml"

same_file "$TREE/packaging/sbin/karvi-sysutil" "$R/usr/sbin/karvi-sysutil"
same_file "$TREE/packaging/systemd/system/karvi-daemon@.service" "$R/usr/lib/systemd/system/karvi-daemon@.service"
same_file "$TREE/packaging/release-signers" "$R/usr/share/karvi/release-signers"
# A tree with no key has no fingerprint to give: ssh-keygen's error is hidden,
# and the count tells it from a key that gives none.
cd_prints=$(sed -n 's/^karvi-release namespaces="karvi-release" //p' "$TREE/packaging/release-signers" | ssh-keygen -lf - 2>/dev/null | cut -d' ' -f2)
[ "$(grep -c '^karvi-release ' "$TREE/packaging/release-signers")" -eq "$(echo "$cd_prints" | wc -w)" ] ||
  fail "packaging/release-signers holds a key that is not for the namespace karvi-release, or that ssh-keygen cannot read"
for cd_d in $cd_prints; do
  for cd_f in README.md packaging/release-signers; do
    grep -qF "$cd_d" "$TREE/$cd_f" || fail "$cd_f lacks the fingerprint of a key in packaging/release-signers, $cd_d"
  done
done

cd_docs=$(grep -rh '^Documentation=' "$R/usr/share/karvi/systemd" "$R/usr/lib/systemd/system" | sed 's/^Documentation=//' | tr ' ' '\n' | sed -n 's/^file://p' | sort -u)
[ -n "$cd_docs" ] || fail "no unit names a Documentation=file: target"
for cd_d in $cd_docs; do
  [ -f "$R$cd_d" ] || fail "a unit's Documentation=file:$cd_d is not in the package"
done

[ "$(readlink "$DOC/configs/reference.toml" 2>/dev/null)" = ../../../karvi/reference.toml ] ||
  fail "usr/share/doc/karvi/configs/reference.toml is not the link to ../../../karvi/reference.toml"
same_file "$TREE/configs/reference.toml" "$R/usr/share/karvi/reference.toml"

lintian --fail-on error,warning "$PKG" >"$cd_work/lintian.txt" 2>&1 ||
  fail "lintian: $(cat "$cd_work/lintian.txt")"

[ "$cd_failed" -eq 0 ] || exit 1
echo "check-deb: ${PKG##*/} matches ${TREE}: executables, karvi-sysutil, the release signers, the template unit, documents, units' documentation, reference link, lintian"
