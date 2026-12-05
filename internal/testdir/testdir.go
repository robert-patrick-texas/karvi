// Package testdir gives a test a short directory of its own. A test whose
// scratch, or whose basedir under the scratch's auto chain, must fit the
// askpass socket's bound (osutil.MaxScratchDir, 69 bytes) takes its directory
// from Short and not from t.TempDir, which lies under TMPDIR and appends the
// test's name: under the release's 25-byte TMPDIR such a path was already 70
// bytes or more, so auto passed <basedir>/tmp by and made the host's
// /tmp/karvi-<uid> (docs/EXAMPLES.md chapter 44). The package imports nothing
// of karvi, so osutil's own tests use it too.
//
// Every folder a test or a test helper makes directly under the temp root
// (TMPDIR or /tmp) is named by Pattern: Prefix, a short name, and the random
// part, as the scripts name theirs (test_tmp in scripts/lib/exit.sh). Then
// `rm -rf /tmp/karvitest.*` removes what a stopped run left, and nothing of
// karvi's own (/tmp/karvi-<uid>). TestTempRootNames fails on a test that
// names such a folder another way.
package testdir

import (
	"os"
	"testing"
)

// Prefix begins the name of every folder a test makes directly under the
// temp root.
const Prefix = "karvitest."

// Pattern is the os.MkdirTemp pattern of such a folder: Prefix, name, and the
// dot before the random part.
func Pattern(name string) string { return Prefix + name + "." }

// Short returns a new directory under /tmp, not TMPDIR, so its length does
// not depend on TMPDIR's, removed when the test ends: /tmp/karvitest.go. and
// the random part, at most 28 bytes.
func Short(t testing.TB) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", Pattern("go"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}
