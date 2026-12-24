//go:build race

package osutiltest

import (
	"os"
	"strings"
	"syscall"
)

// RaceChild runs this process again in its place, the pid and arguments the
// same, without the second that the race detector waits at each process's
// exit (GORACE's atexit_sleep_ms, read at the process's start). It is for a
// process that a test starts from its own binary, such as an askpass helper:
// the test waits for its end, and one that karvi starts receives no GORACE
// from the test (the child allow-list). The detector reports a race and
// exits 66 as before. The tests' own process does not call it and keeps its
// wait.
func RaceChild() {
	set := os.Getenv("GORACE")
	if strings.Contains(set, "atexit_sleep_ms=") {
		return
	}
	os.Setenv("GORACE", strings.TrimSpace(set+" atexit_sleep_ms=0"))
	// Where this fails, the process goes on and waits at its exit.
	_ = syscall.Exec("/proc/self/exe", os.Args, os.Environ())
}
