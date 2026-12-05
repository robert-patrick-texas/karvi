package osutil

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
)

// withSetupPlaces points the places setup shared makes at dir's: the
// scratch root dir/shm, the system root dir/opt with dir/opt/shared, for
// one test.
func withSetupPlaces(t *testing.T, dir string) {
	t.Helper()
	scratch, system, shared := ScratchRoot, SystemRoots, SharedRoots
	ScratchRoot = filepath.Join(dir, "shm")
	SystemRoots = []string{filepath.Join(dir, "opt")}
	SharedRoots = []string{filepath.Join(dir, "opt", "shared")}
	t.Cleanup(func() { ScratchRoot, SystemRoots, SharedRoots = scratch, system, shared })
}

// withNoFreeInodes makes the filesystem of every path under full one with
// no free inodes, for one test.
func withNoFreeInodes(t *testing.T, full string) {
	t.Helper()
	saved := Statfs
	Statfs = func(path string, st *syscall.Statfs_t) error {
		if err := saved(path, st); err != nil {
			return err
		}
		if path == full || strings.HasPrefix(path, full+"/") {
			st.Files, st.Ffree = 1000, 0
		}
		return nil
	}
	t.Cleanup(func() { Statfs = saved })
}

func skipAsRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root writes every directory")
	}
}

// TestResolvePath: ~ and ~/ are the home given, ~user is refused, a
// relative path is taken from the working directory, empty stays empty.
func TestResolvePath(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ in, want, code string }{
		{"~", "/home/op", ""},
		{"~/a/../b", "/home/op/b", ""},
		{"/x//y/", "/x/y", ""},
		{"rel/x", filepath.Join(wd, "rel/x"), ""},
		{"~other/x", "", "path_other_user_home_unsupported"},
		{"", "", ""},
	} {
		got, err := ResolvePath(tc.in, "/home/op")
		if got != tc.want || errorcodes.Of(err) != tc.code {
			t.Errorf("%q: %q %v, want %q %s", tc.in, got, err, tc.want, tc.code)
		}
	}
	if _, err := ResolvePath("~/x", ""); errorcodes.Of(err) != "operator_identity_unavailable" {
		t.Errorf("no home: %v", err)
	}
}

// TestCheckSetupPlaces: a path whose making would make a place setup shared
// makes is refused, naming the highest such place and the key; a path
// inside places that exist, or outside them, is not.
func TestCheckSetupPlaces(t *testing.T) {
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	err := CheckSetupPlaces(filepath.Join(ScratchRoot, "x", "y"), "tempdir")
	if errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), ScratchRoot+" is absent") || !strings.Contains(err.Error(), "sudo karvi setup shared") || !strings.Contains(err.Error(), "set tempdir to a path elsewhere") {
		t.Fatalf("under an absent scratch root: %v", err)
	}
	err = CheckSetupPlaces(filepath.Join(dir, "opt", "shared", "jobs"), "output.root")
	if errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), filepath.Join(dir, "opt")+" is absent") {
		t.Fatalf("the highest place: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "opt", "shared"), 0o770); err != nil {
		t.Fatal(err)
	}
	err = CheckSetupPlaces(filepath.Join(dir, "opt", "shared", "jobs", "260101"), "output.root")
	if errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), filepath.Join(dir, "opt", "shared", "jobs")+" is absent") {
		t.Fatalf("an absent tree: %v", err)
	}
	if err := os.Mkdir(ScratchRoot, 0o770); err != nil {
		t.Fatal(err)
	}
	for _, ok := range []string{filepath.Join(ScratchRoot, "u", "sockets"), filepath.Join(ScratchRoot, "scoreboards"), filepath.Join(dir, "elsewhere", "x"), filepath.Join(dir, "opt", "shared", "other")} {
		if err := CheckSetupPlaces(ok, "k"); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	// The maker refuses it too, whatever reached it.
	if err := MakeDirectories(filepath.Join(dir, "opt", "users", "u"), 0o700); errorcodes.Of(err) != "shared_directory_absent" {
		t.Fatalf("the maker: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "opt", "users")); !os.IsNotExist(err) {
		t.Fatalf("users was made: %v", err)
	}
}

// pathOfLength is a path of exactly n bytes under parent, its last
// component padded with x.
func pathOfLength(t *testing.T, parent string, n int) string {
	t.Helper()
	pad := n - len(parent) - 1
	if pad < 1 {
		t.Skipf("%s is too long for a %d-byte path", parent, n)
	}
	return filepath.Join(parent, strings.Repeat("x", pad))
}

// TestScratchBoundedForTheAskpassSocket: an askpass socket's longest name
// fits under MaxScratchDir and one byte more does not bind; the chain
// passes a longer candidate by, listed whether present or not, and the
// maker skips it; an explicit path longer is tempdir_too_long, nothing
// made. The test works under a short directory of its own, so that the
// lengths are exact and the maker never reaches the host's /tmp/karvi-<uid>.
func TestScratchBoundedForTheAskpassSocket(t *testing.T) {
	skipAsRoot(t)
	dir := testdir.Short(t)
	longest := fmt.Sprintf("askpass-%d-%s.sock", 4194304, strings.Repeat("a", ControlSocketNameLength))
	if MaxScratchDir != 69 || MaxScratchDir+1+len(longest) != 107 {
		t.Fatalf("MaxScratchDir %d with the longest name %q", MaxScratchDir, longest)
	}
	fits := pathOfLength(t, dir, MaxScratchDir)
	if err := os.Mkdir(fits, 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", filepath.Join(fits, longest))
	if err != nil {
		t.Fatalf("the longest name under %d bytes: %v", len(fits), err)
	}
	ln.Close()
	if ln, err := net.Listen("unix", filepath.Join(fits, "x"+longest)); err == nil {
		ln.Close()
		t.Fatal("a 108-byte socket path bound")
	}

	// The chain: the scratch root's folder too long is passed by, absent,
	// and listed; <basedir>/tmp of the bound is taken by both.
	withSetupPlaces(t, dir)
	ScratchRoot = pathOfLength(t, dir, MaxScratchDir-1)
	if err := os.Mkdir(ScratchRoot, 0o770); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(ScratchRoot, "u")
	base := pathOfLength(t, dir, MaxScratchDir-len("/tmp"))
	if err := os.Mkdir(base, 0o700); err != nil {
		t.Fatal(err)
	}
	uid := os.Geteuid()
	tmp := filepath.Join(base, "tmp")
	reason := fmt.Sprintf("%d bytes, longer than the askpass socket allows (%d)", MaxScratchDir+1, MaxScratchDir)
	got, err := ScratchPlace("auto", base, dir, "u", uid)
	if err != nil || got.Path != tmp || len(got.Passed) != 1 || got.Passed[0] != (Passed{own, reason}) {
		t.Fatalf("place %+v %v", got, err)
	}
	if made, err := ResolveScratch("auto", base, dir, "u", uid); err != nil || made != tmp {
		t.Fatalf("the maker took %q %v", made, err)
	}
	if _, err := os.Lstat(own); !os.IsNotExist(err) {
		t.Fatalf("the passed folder was made: %v", err)
	}

	// <basedir>/tmp one byte over, present: passed by, the next candidate
	// named (the twin alone: the maker would make it on the host).
	longBase := pathOfLength(t, dir, MaxScratchDir+1-len("/tmp"))
	if err := os.MkdirAll(filepath.Join(longBase, "tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err = ScratchPlace("auto", longBase, dir, "u", uid)
	if err != nil || got.Path != filepath.Join("/tmp", "karvi-"+strconv.Itoa(uid)) || len(got.Passed) != 2 || got.Passed[1] != (Passed{filepath.Join(longBase, "tmp"), reason}) {
		t.Fatalf("a long basedir: %+v %v", got, err)
	}

	// An explicit path: of the bound, taken; one byte over, refused by
	// both, naming its length, and not made.
	if made, err := ResolveScratch(fits, base, dir, "u", uid); err != nil || made != fits {
		t.Fatalf("explicit at the bound: %q %v", made, err)
	}
	over := pathOfLength(t, dir, MaxScratchDir+1)
	for name, resolve := range map[string]func() error{
		"place": func() error { _, err := ScratchPlace(over, base, dir, "u", uid); return err },
		"maker": func() error { _, err := ResolveScratch(over, base, dir, "u", uid); return err },
	} {
		if err := resolve(); errorcodes.Of(err) != "tempdir_too_long" || !strings.Contains(err.Error(), over+" is 70 bytes") || !strings.Contains(err.Error(), "at most 69 bytes") {
			t.Fatalf("explicit over the bound, %s: %v", name, err)
		}
	}
	if _, err := os.Lstat(over); !os.IsNotExist(err) {
		t.Fatalf("the long path was made: %v", err)
	}
}

// TestScratchPlaceNamesWhatTheMakerTakes: in each case the twin names,
// creating nothing, the candidate the maker then takes, and the present
// candidates passed by with their reasons.
func TestScratchPlaceNamesWhatTheMakerTakes(t *testing.T) {
	skipAsRoot(t)
	dir := testdir.Short(t)
	withSetupPlaces(t, dir)
	base := filepath.Join(dir, "base")
	if err := os.Mkdir(base, 0o750); err != nil {
		t.Fatal(err)
	}
	uid := os.Geteuid()
	agree := func(name, raw string, want Place) {
		t.Helper()
		got, err := ScratchPlace(raw, base, dir, "u", uid)
		if err != nil || got.Path != want.Path || len(got.Passed) != len(want.Passed) {
			t.Fatalf("%s: place %+v %v, want %+v", name, got, err, want)
		}
		for i := range want.Passed {
			if got.Passed[i] != want.Passed[i] {
				t.Fatalf("%s: passed %+v, want %+v", name, got.Passed, want.Passed)
			}
		}
		if _, err := os.Lstat(got.Path); !os.IsNotExist(err) && name == "absent" {
			t.Fatalf("%s: the place was made", name)
		}
		made, err := ResolveScratch(raw, base, dir, "u", uid)
		if err != nil || made != got.Path {
			t.Fatalf("%s: the maker took %q %v, the place %q", name, made, err, got.Path)
		}
	}
	// No scratch root: <basedir>/tmp, absent, made by the maker.
	agree("absent", "auto", Place{Path: filepath.Join(base, "tmp")})

	// The scratch root present and the operator's folder absent: taken.
	if err := os.Mkdir(ScratchRoot, 0o770); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(ScratchRoot, "u")
	agree("in the scratch root", "auto", Place{Path: own})

	// The operator's folder closed: passed by, named.
	if err := os.Chmod(own, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(own, 0o700) })
	agree("closed", "auto", Place{Path: filepath.Join(base, "tmp"), Passed: []Passed{{own, reasonNotWritable}}})
	os.Chmod(own, 0o700)

	// The scratch root's filesystem out of inodes: passed by, named.
	withNoFreeInodes(t, ScratchRoot)
	agree("no inodes", "auto", Place{Path: filepath.Join(base, "tmp"), Passed: []Passed{{own, reasonNoInodes}}})

	// An explicit path replaces the chain; under an absent setup place it
	// is refused by both, before anything is made.
	agree("explicit", filepath.Join(dir, "t"), Place{Path: filepath.Join(dir, "t")})
	if err := os.RemoveAll(ScratchRoot); err != nil {
		t.Fatal(err)
	}
	guarded := filepath.Join(ScratchRoot, "x")
	if _, err := ScratchPlace(guarded, base, dir, "u", uid); errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), "tempdir") {
		t.Fatalf("the guard, place: %v", err)
	}
	if _, err := ResolveScratch(guarded, base, dir, "u", uid); errorcodes.Of(err) != "shared_directory_absent" {
		t.Fatalf("the guard, maker: %v", err)
	}
	if _, err := os.Stat(ScratchRoot); !os.IsNotExist(err) {
		t.Fatalf("the scratch root was made: %v", err)
	}
}

// TestSpoolPlaceNamesWhatTheMakerTakes: the first spool root out of inodes
// or closed is passed by for the second, by the twin as by the maker; none
// usable is the refusal of both.
func TestSpoolPlaceNamesWhatTheMakerTakes(t *testing.T) {
	skipAsRoot(t)
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	first, second := filepath.Join(dir, "tmp"), filepath.Join(dir, "vartmp")
	for _, d := range []string{first, second} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	saved := SpoolRoots
	SpoolRoots = []string{first, second}
	t.Cleanup(func() { SpoolRoots = saved })
	uid := os.Geteuid()
	own := func(root string) string { return filepath.Join(root, "karvi-"+strconv.Itoa(uid)) }

	got, err := SpoolPlace("auto", dir, uid)
	if err != nil || got.Path != own(first) || len(got.Passed) != 0 {
		t.Fatalf("absent: %+v %v", got, err)
	}
	if err := os.Mkdir(own(first), 0o700); err != nil {
		t.Fatal(err)
	}
	withNoFreeInodes(t, first)
	got, err = SpoolPlace("auto", dir, uid)
	if err != nil || got.Path != own(second) || len(got.Passed) != 1 || got.Passed[0] != (Passed{own(first), reasonNoInodes}) {
		t.Fatalf("no inodes: %+v %v", got, err)
	}
	if made, err := ResolveSpoolDir("auto", dir, uid); err != nil || made != got.Path {
		t.Fatalf("the maker took %q %v", made, err)
	}
	if err := os.Chmod(second, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(second, 0o700) })
	if err := os.Chmod(own(second), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(own(second), 0o700) })
	got, err = SpoolPlace("auto", dir, uid)
	if errorcodes.Of(err) != "spool_directory_unavailable" || len(got.Passed) != 2 {
		t.Fatalf("none usable: %+v %v", got, err)
	}
	if _, err := ResolveSpoolDir("auto", dir, uid); errorcodes.Of(err) != "spool_directory_unavailable" {
		t.Fatalf("the maker: %v", err)
	}
}

// TestSpoolChainPassesByACandidateNotTheOperatorsPrivateOne: a present
// karvi-<uid> open to the group, or owned by another uid, is passed by with
// privateDirectoryProblem's reason, by the twin as by the maker, and the
// next candidate taken; one absent at the judgement that the maker finds
// another uid's once made is passed by too. An explicit spooldir is the
// site's choice and is taken as it is.
func TestSpoolChainPassesByACandidateNotTheOperatorsPrivateOne(t *testing.T) {
	skipAsRoot(t)
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	first, second := filepath.Join(dir, "tmp"), filepath.Join(dir, "vartmp")
	for _, d := range []string{first, second} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	saved := SpoolRoots
	SpoolRoots = []string{first, second}
	t.Cleanup(func() { SpoolRoots = saved })
	uid := os.Geteuid()
	own := func(root string, uid int) string { return filepath.Join(root, "karvi-"+strconv.Itoa(uid)) }

	// Open to the group: passed by, the next made 0700 and taken.
	if err := os.Mkdir(own(first, uid), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(own(first, uid), 0o775); err != nil {
		t.Fatal(err)
	}
	exposed := Passed{own(first, uid), "mode 0775 exposes group/other"}
	if got, err := SpoolPlace("auto", dir, uid); err != nil || got.Path != own(second, uid) || len(got.Passed) != 1 || got.Passed[0] != exposed {
		t.Errorf("open to the group, place: %+v %v, want %s with %+v passed", got, err, own(second, uid), exposed)
	}
	if made, err := ResolveSpoolDir("auto", dir, uid); err != nil || made != own(second, uid) {
		t.Errorf("open to the group, the maker took %q %v, want %s", made, err, own(second, uid))
	}
	if fi, err := os.Stat(own(second, uid)); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("the next candidate: %v %v, want made 0700", fi, err)
	}

	// Another uid's, as that uid's chain sees karvi-<other>: the first is
	// present and the test's, passed by; the second is absent, so the twin
	// names it, and the maker, which makes it the test's, passes it by once
	// made, so none is taken.
	other := uid + 1
	if err := os.Mkdir(own(first, other), 0o700); err != nil {
		t.Fatal(err)
	}
	owned := Passed{own(first, other), fmt.Sprintf("owned by uid %d, expected %d", uid, other)}
	if got, err := SpoolPlace("auto", dir, other); err != nil || got.Path != own(second, other) || len(got.Passed) != 1 || got.Passed[0] != owned {
		t.Errorf("another uid's, place: %+v %v, want %s with %+v passed", got, err, own(second, other), owned)
	}
	if made, err := ResolveSpoolDir("auto", dir, other); errorcodes.Of(err) != "spool_directory_unavailable" {
		t.Errorf("another uid's, the maker took %q %v, want spool_directory_unavailable", made, err)
	}

	// An explicit spooldir open to the group is taken, by another uid's
	// chain too, and left as it is.
	shared := filepath.Join(dir, "shared")
	if err := os.Mkdir(shared, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0o775); err != nil {
		t.Fatal(err)
	}
	for _, u := range []int{uid, other} {
		if got, err := SpoolPlace(shared, dir, u); err != nil || got.Path != shared || len(got.Passed) != 0 {
			t.Errorf("explicit, uid %d, place: %+v %v", u, got, err)
		}
		if made, err := ResolveSpoolDir(shared, dir, u); err != nil || made != shared {
			t.Errorf("explicit, uid %d, the maker took %q %v", u, made, err)
		}
	}
	if fi, err := os.Stat(shared); err != nil || fi.Mode().Perm() != 0o775 {
		t.Errorf("the explicit directory: %v %v, want left 0775", fi, err)
	}
}

// TestScratchChainPassesByACandidateNotTheOperatorsPrivateOne: the
// operator's folder in the scratch root open to the group is passed by with
// privateDirectoryProblem's reason, by the twin as by the maker, and
// <basedir>/tmp made and taken; to another uid's chain both are another's
// and passed by. An explicit tempdir is the site's choice and is taken as
// it is.
func TestScratchChainPassesByACandidateNotTheOperatorsPrivateOne(t *testing.T) {
	skipAsRoot(t)
	dir := testdir.Short(t)
	withSetupPlaces(t, dir)
	base := filepath.Join(dir, "base")
	if err := os.Mkdir(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(ScratchRoot, 0o770); err != nil {
		t.Fatal(err)
	}
	own, tmp := filepath.Join(ScratchRoot, "u"), filepath.Join(base, "tmp")
	if err := os.Mkdir(own, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(own, 0o775); err != nil {
		t.Fatal(err)
	}
	uid := os.Geteuid()
	exposed := Passed{own, "mode 0775 exposes group/other"}
	if got, err := ScratchPlace("auto", base, dir, "u", uid); err != nil || got.Path != tmp || len(got.Passed) != 1 || got.Passed[0] != exposed {
		t.Errorf("open to the group, place: %+v %v, want %s with %+v passed", got, err, tmp, exposed)
	}
	if made, err := ResolveScratch("auto", base, dir, "u", uid); err != nil || made != tmp {
		t.Errorf("open to the group, the maker took %q %v, want %s", made, err, tmp)
	}
	if fi, err := os.Stat(tmp); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("<basedir>/tmp: %v %v, want made 0700", fi, err)
	}

	// Another uid's: the folder closed again and <basedir>/tmp are the
	// test's, so another uid's chain passes both by (the twin alone: the
	// maker would reach the host's /tmp for the next candidate).
	if err := os.Chmod(own, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	other := uid + 1
	reason := fmt.Sprintf("owned by uid %d, expected %d", uid, other)
	got, _ := ScratchPlace("auto", base, dir, "u", other)
	if len(got.Passed) < 2 || got.Passed[0] != (Passed{own, reason}) || got.Passed[1] != (Passed{tmp, reason}) || got.Path == own || got.Path == tmp {
		t.Errorf("another uid's, place: %+v, want %s and %s passed: %s", got, own, tmp, reason)
	}

	// An explicit tempdir open to the group is taken, by another uid's
	// chain too, and left as it is.
	shared := filepath.Join(dir, "t")
	if err := os.Mkdir(shared, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shared, 0o775); err != nil {
		t.Fatal(err)
	}
	for _, u := range []int{uid, other} {
		if got, err := ScratchPlace(shared, base, dir, "u", u); err != nil || got.Path != shared || len(got.Passed) != 0 {
			t.Errorf("explicit, uid %d, place: %+v %v", u, got, err)
		}
		if made, err := ResolveScratch(shared, base, dir, "u", u); err != nil || made != shared {
			t.Errorf("explicit, uid %d, the maker took %q %v", u, made, err)
		}
	}
	if fi, err := os.Stat(shared); err != nil || fi.Mode().Perm() != 0o775 {
		t.Errorf("the explicit directory: %v %v, want left 0775", fi, err)
	}
}

// TestTreePlaceWritesNothing: a shared tree present and closed is refused
// by the twin with the maker's code, without a probe file; an absent one
// gives the tree under basedir; an explicit tree under an absent shared
// root is refused naming the key.
func TestTreePlaceWritesNothing(t *testing.T) {
	skipAsRoot(t)
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	base := filepath.Join(dir, "base")
	if got, err := OutputRootPlace("auto", "auto", base, dir); err != nil || got != filepath.Join(base, "jobs") {
		t.Fatalf("no shared root: %q %v", got, err)
	}
	if _, err := OutputRootPlace(filepath.Join(dir, "opt", "shared", "jobs"), "auto", base, dir); errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), "output.root") {
		t.Fatalf("explicit, under an absent shared root: %v", err)
	}
	jobs := filepath.Join(dir, "opt", "shared", "jobs")
	if err := os.MkdirAll(jobs, 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := OutputRootPlace("auto", "auto", base, dir); err != nil || got != jobs {
		t.Fatalf("the shared tree: %q %v", got, err)
	}
	if err := os.Chmod(jobs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(jobs, 0o700) })
	_, err := OutputRootPlace("auto", "auto", base, dir)
	if errorcodes.Of(err) != "output_directory_not_writable" || !strings.Contains(err.Error(), reasonNotWritable) {
		t.Fatalf("closed, place: %v", err)
	}
	if _, err := ResolveOutputRoot("auto", "auto", base, dir); errorcodes.Of(err) != "output_directory_not_writable" {
		t.Fatalf("closed, maker: %v", err)
	}
	if got, err := CrunDirectoryPlace("rel", "auto", base, dir); err != nil || !filepath.IsAbs(got) {
		t.Fatalf("relative: %q %v", got, err)
	}
}

// TestDaemonSockets: auto under basedir, ~ the home, a relative path under
// the working directory, and one under an absent setup place refused.
func TestDaemonSockets(t *testing.T) {
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	if got, err := DaemonSockets("auto", "/b", "/h"); err != nil || got != "/b/socket" {
		t.Fatalf("auto: %q %v", got, err)
	}
	if got, err := DaemonSockets("~/d", "/b", "/h"); err != nil || got != "/h/d" {
		t.Fatalf("~: %q %v", got, err)
	}
	// A short working directory keeps the relative path under
	// MaxDaemonSocketDir wherever the tree is checked out.
	wd := testdir.Short(t)
	t.Chdir(wd)
	if got, err := DaemonSockets("d", "/b", "/h"); err != nil || got != filepath.Join(wd, "d") {
		t.Fatalf("relative: %q %v", got, err)
	}
	if _, err := DaemonSockets(filepath.Join(ScratchRoot, "d"), "/b", "/h"); errorcodes.Of(err) != "shared_directory_absent" || !strings.Contains(err.Error(), "daemon.sockets") {
		t.Fatalf("guard: %v", err)
	}
}

// TestDaemonSocketsBounded: both of the daemon's sockets bind under a
// directory of MaxDaemonSocketDir bytes and not one byte more; the
// resolver takes the directory at the bound, explicit or under auto, and
// refuses one byte over with daemon_socket_too_long, naming under auto the
// basedir.
func TestDaemonSocketsBounded(t *testing.T) {
	skipAsRoot(t)
	dir := testdir.Short(t)
	if MaxDaemonSocketDir != 100 || MaxDaemonSocketDir+1+len(DaemonSocketName) != 107 || len(CredentialSocketName) != len(DaemonSocketName) {
		t.Fatalf("MaxDaemonSocketDir %d with %q and %q", MaxDaemonSocketDir, DaemonSocketName, CredentialSocketName)
	}
	fits := pathOfLength(t, dir, MaxDaemonSocketDir)
	if err := os.Mkdir(fits, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{DaemonSocketName, CredentialSocketName} {
		ln, err := net.Listen("unix", filepath.Join(fits, name))
		if err != nil {
			t.Fatalf("%s under %d bytes: %v", name, len(fits), err)
		}
		ln.Close()
	}
	if ln, err := net.Listen("unix", filepath.Join(fits, "x"+DaemonSocketName)); err == nil {
		ln.Close()
		t.Fatal("a 108-byte socket path bound")
	}

	withSetupPlaces(t, dir)
	if got, err := DaemonSockets(fits, "/b", dir); err != nil || got != fits {
		t.Fatalf("explicit at the bound: %q %v", got, err)
	}
	over := pathOfLength(t, dir, MaxDaemonSocketDir+1)
	if _, err := DaemonSockets(over, "/b", dir); errorcodes.Of(err) != "daemon_socket_too_long" || !strings.Contains(err.Error(), "set daemon.sockets to a shorter directory") {
		t.Fatalf("explicit one over: %v", err)
	}
	base := pathOfLength(t, dir, MaxDaemonSocketDir-len("/socket"))
	if got, err := DaemonSockets("auto", base, dir); err != nil || got != filepath.Join(base, "socket") {
		t.Fatalf("auto at the bound: %q %v", got, err)
	}
	longBase := pathOfLength(t, dir, MaxDaemonSocketDir+1-len("/socket"))
	if _, err := DaemonSockets("auto", longBase, dir); errorcodes.Of(err) != "daemon_socket_too_long" || !strings.Contains(err.Error(), "set basedir to a directory of at most 93 bytes") {
		t.Fatalf("auto one over: %v", err)
	}
}

// TestOperatorPrivateRoots: every private root of the operator's that
// exists, in the chain's order, the home's last; nothing is made.
func TestOperatorPrivateRoots(t *testing.T) {
	dir := t.TempDir()
	withSetupPlaces(t, dir)
	home := filepath.Join(dir, "home")
	if got := OperatorPrivateRoots(home, "u"); len(got) != 0 {
		t.Fatalf("a fresh host: %q", got)
	}
	site, xdg := filepath.Join(dir, "opt", "users", "u"), filepath.Join(home, ".local/share/karvi")
	for _, d := range []string{site, xdg, filepath.Join(dir, "opt", "users", "other")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if got := OperatorPrivateRoots(home, "u"); len(got) != 2 || got[0] != site || got[1] != xdg {
		t.Fatalf("both: %q", got)
	}
}

// TestScratchFolderPlaceFollowsALinkUnderFollowLink: a link at the shared
// folder is not a real directory, passed by, as the scoreboards refuse
// one; under FollowLink the folder is what the link points to, judged
// there and taken when usable, with judge given the folder's own path,
// and passed by when that filesystem has no free inodes or the link points
// to nothing. Nothing is made.
func TestScratchFolderPlaceFollowsALinkUnderFollowLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "elsewhere")
	if err := os.Mkdir(target, 0o770); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "shm"), 0o770); err != nil {
		t.Fatal(err)
	}
	at := filepath.Join(dir, "shm", "capacity")
	if err := os.Symlink(target, at); err != nil {
		t.Fatal(err)
	}
	fallback := filepath.Join(dir, "private")
	var judged []string
	judge := func(p string) string {
		judged = append(judged, p)
		return ""
	}
	place := func(follow bool) Place {
		t.Helper()
		pl, err := ScratchFolder{Path: at, Fallback: fallback, FollowLink: follow}.Place(judge, "capacity_root_unusable")
		if err != nil {
			t.Fatal(err)
		}
		return pl
	}
	passed := func(reason string) []Passed { return []Passed{{Path: at, Reason: reason}} }
	if pl := place(false); pl.Path != fallback || !slices.Equal(pl.Passed, passed(reasonNotReal)) || len(judged) != 0 {
		t.Errorf("a link refused: %+v, judged %q", pl, judged)
	}
	if pl := place(true); pl.Path != at || len(pl.Passed) != 0 || !slices.Equal(judged, []string{at}) {
		t.Errorf("a link followed: %+v, judged %q", pl, judged)
	}
	withNoFreeInodes(t, resolved)
	if pl := place(true); pl.Path != fallback || !slices.Equal(pl.Passed, passed(reasonNoInodes)) {
		t.Errorf("no free inodes where the link points: %+v", pl)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if pl := place(true); pl.Path != fallback || !slices.Equal(pl.Passed, passed(reasonNotReal)) {
		t.Errorf("a link to nothing: %+v", pl)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("made where the link points: %v", err)
	}
	if _, err := os.Lstat(fallback); !os.IsNotExist(err) {
		t.Errorf("the fallback was made: %v", err)
	}
}

// TestScratchFolderPlaceJudgesAnAbsentFolderByItsParent: an absent
// scratch-root folder is judged by its parent alone, as
// MakeSharedDirectory makes it: taken where the parent exists, followed
// through a link, a directory the operator can write and search, on a
// filesystem with free inodes; otherwise an explicit folder is refused
// with the reason, and the auto chain's shared folder is passed by and
// listed with it, as the activity warns. A missing parent is never made.
// The scratch's explicit path, whose maker makes every missing
// component, is still taken under missing parents.
func TestScratchFolderPlaceJudgesAnAbsentFolderByItsParent(t *testing.T) {
	skipAsRoot(t)
	dir := testdir.Short(t)
	fallback := filepath.Join(dir, "private")
	open := filepath.Join(dir, "open")
	closed := filepath.Join(dir, "closed")
	full := filepath.Join(dir, "full")
	for _, d := range []string{open, closed, full} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(closed, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(closed, 0o700) })
	withNoFreeInodes(t, full)
	if err := os.Symlink(open, filepath.Join(dir, "to-open")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "nothing"), filepath.Join(dir, "to-nothing")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, parent, reason string }{
		{"parent present", open, ""},
		{"parent a link to a folder", filepath.Join(dir, "to-open"), ""},
		{"parent absent", filepath.Join(dir, "missing"), reasonParentAbsent},
		{"parent a link to nothing", filepath.Join(dir, "to-nothing"), reasonParentAbsent},
		{"parent closed", closed, reasonNotWritable},
		{"parent out of inodes", full, reasonNoInodes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(tc.parent, "capacity")
			explicit, xerr := ScratchFolder{Path: path}.Place(nil, "capacity_root_unusable")
			auto, aerr := ScratchFolder{Path: path, Fallback: fallback}.Place(nil, "capacity_root_unusable")
			if aerr != nil {
				t.Fatalf("auto: %v", aerr)
			}
			if tc.reason == "" {
				if xerr != nil || explicit.Path != path || auto.Path != path || len(auto.Passed) != 0 {
					t.Errorf("explicit %+v %v; auto %+v; want %s taken", explicit, xerr, auto, path)
				}
			} else {
				if want := "capacity_root_unusable: " + path + ": " + tc.reason; errorcodes.Message(xerr) != want {
					t.Errorf("explicit: %v\nwant %s", xerr, want)
				}
				if want := []Passed{{Path: path, Reason: tc.reason}}; auto.Path != fallback || !slices.Equal(auto.Passed, want) {
					t.Errorf("auto: %+v\nwant %s passed %+v", auto, fallback, want)
				}
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Errorf("the folder was made: %v", err)
			}
		})
	}
	if _, err := os.Lstat(filepath.Join(dir, "missing")); !os.IsNotExist(err) {
		t.Errorf("the missing parent was made: %v", err)
	}
	tempdir := filepath.Join(dir, "missing", "t")
	if pl, err := ScratchPlace(tempdir, dir, dir, "u", os.Geteuid()); err != nil || pl.Path != tempdir || len(pl.Passed) != 0 {
		t.Errorf("the scratch's explicit path under missing parents: %+v %v", pl, err)
	}
}
