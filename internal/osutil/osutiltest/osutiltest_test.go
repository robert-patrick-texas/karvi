package osutiltest

import (
	"slices"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

// TestIsolateMovesEveryRoot: after Isolate, no root that osutil finds a
// place under is the host's. On a host where karvi is installed, a test
// then reads and makes nothing in the site's folders.
func TestIsolateMovesEveryRoot(t *testing.T) {
	roots := func() []string {
		return slices.Concat(osutil.SystemRoots, osutil.SharedRoots, osutil.SpoolRoots, []string{osutil.ScratchRoot})
	}
	host := roots()
	defer Isolate()()
	for _, root := range roots() {
		if slices.Contains(host, root) {
			t.Errorf("%s is the host's", root)
		}
	}
}
