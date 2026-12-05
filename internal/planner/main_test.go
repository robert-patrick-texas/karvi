package planner

import (
	"os"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// fixtureHome is the fixture operator's home (draft_test.go): a fixed path
// of the tests' own, made here and removed after, so the drafts' output
// roots, and the K03 pin with them, are the same on every host and no
// draft creates anything under the real operator's home (with the real
// home the pin encoded this host's layout, and the resolver made the
// operator's XDG root as a side effect). It carries the tests' prefix
// (testdir.Prefix), so `rm -rf /tmp/PREFIX*` removes it after a stopped
// run; its last part is fixed, not random, for the pin. It reads the
// prefix at each call, so go test's cache keys on it. pinnedHome is the
// same path under the default prefix, the one the pin was taken with
// (pinnedSum in draft_test.go).
func fixtureHome() string { return "/tmp/" + testdir.Prefix() + "planner.home" }

const pinnedHome = "/tmp/" + testdir.Default + "planner.home"

// TestMain keeps the tests off the host (osutiltest.Isolate): no test
// consults the host's shared roots, so the drafts'
// output roots, and the K03 pin with them, do not depend on a `sudo karvi
// setup shared` run on this host; and it makes the fixture home.
func TestMain(m *testing.M) {
	done := osutiltest.Isolate()
	os.RemoveAll(fixtureHome())
	if err := os.MkdirAll(fixtureHome(), 0o700); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(fixtureHome())
	done()
	os.Exit(code)
}
