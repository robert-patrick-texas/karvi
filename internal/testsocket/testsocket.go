// Package testsocket provides temporary directories for tests that create Unix
// domain sockets.
package testsocket

import (
	"os"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// Dir returns a private directory that is removed when the test ends. Unlike
// t.TempDir, the path does not embed the test name, and it falls back to /tmp
// when TMPDIR is too long to hold a socket path.
func Dir(t testing.TB) string {
	t.Helper()
	// pattern names the directory under the temp root: the tests' prefix,
	// sock, and the random part (testdir.Pattern), read at each call.
	// maxBaseLen keeps socket paths within the 107-byte Linux sun_path limit
	// after adding os.MkdirTemp's suffix (a slash, the pattern, and at most
	// 10 random digits), a slash, and the longest socket name karvi makes
	// (37 bytes, an askpass socket under a seven-digit pid): 43 bytes under
	// the default prefix.
	pattern := testdir.Pattern("sock")
	maxBaseLen := 107 - (1 + len(pattern) + 10) - 1 - 37
	base := os.TempDir()
	if len(base) > maxBaseLen {
		base = "/tmp"
	}
	dir, err := os.MkdirTemp(base, pattern)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
