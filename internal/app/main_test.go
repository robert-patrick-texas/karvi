package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/askpass"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
)

// TestMain keeps the tests off the host (osutiltest.Isolate): no test
// consults the host's shared roots, and every
// activity a test starts writes its scoreboard under a directory of this
// run, not the host's shared one. Linked as karvi-askpass, the test binary
// plays the real askpass helper (loginRouter1).
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "karvi-askpass" {
		osutiltest.RaceChild()
		os.Exit(askpass.HelperMain(os.Args[1:]))
	}
	done := osutiltest.Isolate()
	code := m.Run()
	done()
	os.Exit(code)
}
