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
// `rm -rf /tmp/karvitest.*` (under the default) removes what a stopped run
// left, and nothing of karvi's own (/tmp/karvi-<uid>). TestTempRootNames
// fails on a test that names such a folder another way.
package testdir

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Variable names the environment variable that sets the prefix (Prefix).
const Variable = "KARVI_TEST_PREFIX"

// Default is the prefix when Variable is unset or empty: test_prefix's default
// in scripts/lib/exit.sh, which scripts/lib/exit-test.sh compares with it.
const Default = "karvitest."

// Prefix returns what begins the name of every folder a test makes
// directly under the temp root: Variable's value, or Default. It reads
// Variable at each call, so go test's cache, which keys a package's result
// on the variables its tests read, runs them again when it changes. A
// package that reads it only in TestMain is not run again: after a change,
// use -count=1, as the verifiers do. A value
// Check refuses ends the test binary, status 2: at its start (init), before
// any folder is made.
func Prefix() string {
	p, refusal := Check(os.Getenv(Variable))
	if refusal != "" {
		fmt.Fprintln(os.Stderr, refusal)
		os.Exit(2)
	}
	return p
}

func init() { Prefix() }

// Check returns the prefix that a value of Variable sets, Default for "",
// under test_prefix's rules (scripts/lib/exit.sh): two or more of a-z and
// 0-9, then a dot, at most as long as Default. Refused: a slash; a prefix
// that could take karvi's names (karvi- and what begins with it, what
// karvi- begins with, and karvi.); mktemp's default name, tmp.; sem., the
// POSIX semaphores' name in /dev/shm; any other form. A refusal is its
// line, which names the value, a control character as ?, and why, as
// test_prefix's does; the prefix is "".
func Check(v string) (prefix, refusal string) {
	if v == "" {
		return Default, ""
	}
	body, dot := strings.CutSuffix(v, ".")
	var why string
	switch {
	case strings.Contains(v, "/"):
		why = "a slash (TMPDIR names the folder)"
	case strings.HasPrefix(v, "karvi-") || strings.HasPrefix("karvi-", v) || v == "karvi.":
		why = "could match karvi's names"
	case v == "tmp.":
		why = "mktemp's default name"
	case v == "sem.":
		why = "POSIX semaphores' name"
	case !dot:
		why = "no final dot"
	case strings.Trim(body, "abcdefghijklmnopqrstuvwxyz0123456789") != "":
		why = "only a-z and 0-9 before the dot"
	case len(body) < 2:
		why = "under two characters before the dot"
	case len(v) > len(Default):
		why = "longer than the default, " + Default
	default:
		return v, ""
	}
	shown := []byte(v)
	for i, c := range shown {
		if c < 0x20 || c == 0x7f {
			shown[i] = '?'
		}
	}
	return "", fmt.Sprintf("%s=\"%s\" refused: %s", Variable, shown, why)
}

// Pattern is the os.MkdirTemp pattern of such a folder: Prefix, name, and the
// dot before the random part.
func Pattern(name string) string { return Prefix() + name + "." }

// Short returns a new directory under /tmp, not TMPDIR, so its length does
// not depend on TMPDIR's, removed when the test ends: /tmp/, Prefix, go., and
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
