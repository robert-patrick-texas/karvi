// Package osutiltest keeps a package's tests off the host. A test binary
// whose dependencies reach osutil.ResolveSharedTree (through planner.draft,
// app.reserve, app.jobdir, or cli.login_record: the app, cli, daemon, and
// planner packages) calls Isolate from its TestMain, so that no test
// consults the host's system and shared roots or its scratch root, and
// every activity a test starts writes its scoreboard and its capacity
// leases under directories of the run. A `sudo karvi setup shared`
// on the development host must take no test's job: the first verifier run
// after the operator's found the daemon package's jobs in /opt/karvi/jobs,
// its TestMain being the one without the guard. Both verifiers now count
// the host's shared entries before the Go tests and after the suites
// (scripts/lib/host.sh). NoFreeInodesUnder gives another package's tests
// osutil's inode count to fake, Claim a job's folder, Tree what a folder
// holds, and OpenPaths what the process holds open.
package osutiltest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// Isolate points osutil.SystemRoots, and osutil.SharedRoots under it, at a
// directory that does not exist, osutil.ScratchRoot at a scratch root of
// this process (under /tmp and not
// TMPDIR, so an askpass or control socket in an operator's folder there
// stays within the socket path limit however long TMPDIR is, as the release's
// 145-byte TMPDIR run requires; a test whose configuration reads no
// environment resolves the auto chain), KARVI__SCOREBOARDS at a
// scoreboard directory and
// KARVI__SESSIONS__SHARED_CAPACITY_ROOT at a capacity root of this run,
// and the
// spool directory's auto chain (osutil.SpoolRoots; /tmp/karvi-<uid> on
// the host, the operator's own daemon's place) and
// KARVI__SPOOLDIR at a spool directory of this run. A process the binary
// re-executes (the cli's `daemon serve`, the daemon package's fake device)
// inherits the variables and keeps them, so each is set only when absent.
// Each directory it makes carries the tests' prefix (testdir.Pattern). The
// returned function removes the directories this call made; a TestMain
// calls it after m.Run.
func Isolate() func() {
	system := filepath.Join(os.TempDir(), "karvi-test-no-system-root")
	osutil.SystemRoots, osutil.SharedRoots = []string{system}, []string{filepath.Join(system, "shared")}
	scratch, err := os.MkdirTemp("/tmp", testdir.Pattern("scratch"))
	if err != nil {
		panic(err)
	}
	osutil.ScratchRoot = scratch
	made := []string{scratch}
	for name, pattern := range map[string]string{"KARVI__SCOREBOARDS": testdir.Pattern("scoreboards"), "KARVI__SESSIONS__SHARED_CAPACITY_ROOT": testdir.Pattern("capacity")} {
		if os.Getenv(name) != "" {
			continue
		}
		dir, err := os.MkdirTemp("", pattern)
		if err != nil {
			panic(err)
		}
		os.Setenv(name, dir)
		made = append(made, dir)
	}
	spool := os.Getenv("KARVI__SPOOLDIR")
	if spool == "" {
		dir, err := os.MkdirTemp("", testdir.Pattern("spool"))
		if err != nil {
			panic(err)
		}
		os.Setenv("KARVI__SPOOLDIR", dir)
		spool, made = dir, append(made, dir)
	}
	// A test that loads with an explicit empty environment reads no
	// variable, so the chain itself is moved under the run's directory.
	osutil.SpoolRoots = []string{spool}
	return func() {
		for _, dir := range made {
			os.RemoveAll(dir)
		}
	}
}

// NoFreeInodesUnder points osutil.Statfs at a fake that reports the
// filesystem of every path under one of roots, a root itself included, as
// one with no free inodes, and every other as it is; the returned function
// restores the seam (t.Cleanup(osutiltest.NoFreeInodesUnder(root))).
func NoFreeInodesUnder(roots ...string) (restore func()) {
	saved := osutil.Statfs
	osutil.Statfs = func(path string, st *syscall.Statfs_t) error {
		if err := saved(path, st); err != nil {
			return err
		}
		for _, root := range roots {
			if path == root || strings.HasPrefix(path, root+"/") {
				st.Files, st.Ffree = 1000, 0
			}
		}
		return nil
	}
	return func() { osutil.Statfs = saved }
}

// Claim is the job folder at dir as a job claims it, held until the test ends.
func Claim(t testing.TB, dir string) osutil.Folder {
	t.Helper()
	held, err := osutil.ClaimJobDirectory(dir, osutil.DefaultDirectoryMode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(held.Close)
	return held
}

// Tree is every entry at and below dir with its mode, time, and bytes or
// link, to compare before and after.
func Tree(t testing.TB, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := os.Lstat(path)
		if err != nil {
			return err
		}
		var holds []byte
		if fi.Mode().IsRegular() {
			holds, err = os.ReadFile(path)
		}
		link, _ := os.Readlink(path)
		fmt.Fprintf(&b, "%s %v %v %q %q\n", path, fi.Mode(), fi.ModTime(), holds, link)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// OpenPaths is which of paths this process holds open, each resolved as
// the kernel names an open file.
func OpenPaths(t testing.TB, paths ...string) []string {
	t.Helper()
	var open []string
	fds, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			p = resolved
		}
		for _, fd := range fds {
			if target, err := os.Readlink(filepath.Join("/proc/self/fd", fd.Name())); err == nil && target == p {
				open = append(open, fd.Name()+" "+filepath.Base(p))
			}
		}
	}
	return open
}
