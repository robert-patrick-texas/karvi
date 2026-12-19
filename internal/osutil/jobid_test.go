package osutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

var jobTestNow = time.Date(2026, 9, 23, 21, 51, 6, 830975000, time.FixedZone("EDT", -4*3600))

// claimJob is ClaimActivityID for a job that writes files under root,
// its claims in a folder of its own.
func claimJob(t *testing.T, claims, root string, mode os.FileMode, loc *time.Location) (string, string, error) {
	t.Helper()
	return ClaimActivityID(claims, 0o600, root, mode, jobTestNow, loc)
}

// TestClaimActivityIDSequencesWithinOneSecond: the first job of a second is
// 00, the next 01, each an empty claim created exclusively in the claims
// folder at the given mode and an exclusively created directory under the
// day folder of the stamp at the directory mode.
func TestClaimActivityIDSequencesWithinOneSecond(t *testing.T) {
	claims, root := t.TempDir(), t.TempDir()
	loc := jobTestNow.Location()
	var ids []string
	for i := 0; i < 3; i++ {
		id, dir, err := claimJob(t, claims, root, 0o700, loc)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(root, "260923", id); dir != want {
			t.Errorf("dir %s, want %s", dir, want)
		}
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Errorf("%s: %v %v", dir, fi, err)
		}
		claim := filepath.Join(claims, id+ClaimExtension)
		if fi, err := os.Stat(claim); err != nil || fi.Size() != 0 || fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", claim, fi, err)
		}
		ids = append(ids, id)
	}
	if want := []string{"260923-215106-00", "260923-215106-01", "260923-215106-02"}; ids[0] != want[0] || ids[1] != want[1] || ids[2] != want[2] {
		t.Errorf("ids %v, want %v", ids, want)
	}
	// The stamp is the effective timezone's wall clock.
	if id, _, err := claimJob(t, claims, root, 0o750, time.UTC); err != nil || id != "260924-015106-00" {
		t.Errorf("UTC: %s %v", id, err)
	}
}

// TestClaimActivityIDAcrossActivities: activities with and without a job
// directory draw from one sequence in their claims folder: two jobs of
// `--nof`, a login or a dry run, and a job that writes files, all in one
// second, take 00 to 03, and only the last has a directory.
func TestClaimActivityIDAcrossActivities(t *testing.T) {
	claims, root := t.TempDir(), t.TempDir()
	loc := jobTestNow.Location()
	var ids []string
	for i := 0; i < 3; i++ {
		id, dir, err := ClaimActivityID(claims, 0o640, "", 0o700, jobTestNow, loc)
		if err != nil || dir != "" {
			t.Fatalf("claim alone: %s %q %v", id, dir, err)
		}
		ids = append(ids, id)
	}
	id, dir, err := claimJob(t, claims, root, 0o700, loc)
	if err != nil {
		t.Fatal(err)
	}
	ids = append(ids, id)
	if want := "260923-215106-00 260923-215106-01 260923-215106-02 260923-215106-03"; strings.Join(ids, " ") != want {
		t.Errorf("ids %v, want %s", ids, want)
	}
	entries, err := os.ReadDir(filepath.Join(root, "260923"))
	if err != nil || len(entries) != 1 || filepath.Join(root, "260923", entries[0].Name()) != dir {
		t.Errorf("job folders %v %v, want %s alone", entries, err, dir)
	}
}

// TestClaimActivityIDNeedsBothNamesFree: a job directory already present
// without its claim (another host's job under a shared output root) moves
// the job to the next sequence, and the claim made on the way stays, so
// the ID is not drawn again; a claim present without its directory moves
// it on too.
func TestClaimActivityIDNeedsBothNamesFree(t *testing.T) {
	claims, root := t.TempDir(), t.TempDir()
	loc := jobTestNow.Location()
	if err := os.MkdirAll(filepath.Join(root, "260923", "260923-215106-00"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claims, "260923-215106-01"+ClaimExtension), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	id, dir, err := claimJob(t, claims, root, 0o700, loc)
	if err != nil || id != "260923-215106-02" || dir != filepath.Join(root, "260923", id) {
		t.Fatalf("id %s dir %s err %v", id, dir, err)
	}
	if _, err := os.Stat(filepath.Join(claims, "260923-215106-00"+ClaimExtension)); err != nil {
		t.Errorf("the claim made on the way is gone: %v", err)
	}
	if id, _, err := ClaimActivityID(claims, 0o600, "", 0o700, jobTestNow, loc); err != nil || id != "260923-215106-03" {
		t.Errorf("next claim: %s %v", id, err)
	}
}

// TestClaimActivityIDRefusal: a claim that cannot be created is
// activity_id_generation_failed naming its path, and nothing is made under
// the output root.
func TestClaimActivityIDRefusal(t *testing.T) {
	claims := filepath.Join(t.TempDir(), "absent")
	root := t.TempDir()
	_, _, err := claimJob(t, claims, root, 0o700, jobTestNow.Location())
	if errorcodes.Of(err) != "activity_id_generation_failed" || !strings.Contains(err.Error(), filepath.Join(claims, "260923-215106-00"+ClaimExtension)) {
		t.Errorf("refusal: %v", err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Errorf("the output root gained %v", entries)
	}
}

// TestSweepClaims: a claim removes the operator's own claims of earlier
// days and keeps today's, a later day's (a clock stepped back), and every
// file that is not a claim.
func TestSweepClaims(t *testing.T) {
	claims := t.TempDir()
	kept := []string{"260923-101010-00.id", "260924-000000-00.id", "260922-101010-00.json", "260922-101010-00.idx", "notes.id"}
	gone := []string{"260922-235959-zz.id", "251231-000000-00.id"}
	for _, name := range append(append([]string{}, kept...), gone...) {
		if err := os.WriteFile(filepath.Join(claims, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	id, _, err := ClaimActivityID(claims, 0o600, "", 0o700, jobTestNow, jobTestNow.Location())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range append(kept, id+ClaimExtension) {
		if _, err := os.Stat(filepath.Join(claims, name)); err != nil {
			t.Errorf("%s removed: %v", name, err)
		}
	}
	for _, name := range gone {
		if _, err := os.Stat(filepath.Join(claims, name)); !os.IsNotExist(err) {
			t.Errorf("%s kept: %v", name, err)
		}
	}
}

// TestJobSequenceCoversTheAlphabet: 36 letters and digits in order, 1296
// per second, and the loop ends with a coded error when all are taken.
func TestJobSequenceCoversTheAlphabet(t *testing.T) {
	if jobSequence(0) != "00" || jobSequence(9) != "09" || jobSequence(10) != "0a" || jobSequence(36) != "10" || jobSequence(JobSequences-1) != "zz" {
		t.Errorf("sequence %s %s %s %s %s", jobSequence(0), jobSequence(9), jobSequence(10), jobSequence(36), jobSequence(JobSequences-1))
	}
	claims := t.TempDir()
	for n := 0; n < JobSequences; n++ {
		if err := os.WriteFile(filepath.Join(claims, "260923-215106-"+jobSequence(n)+ClaimExtension), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := claimJob(t, claims, t.TempDir(), 0o700, jobTestNow.Location()); errorcodes.Of(err) != "activity_id_generation_failed" {
		t.Errorf("exhausted: %v", err)
	}
}

// TestClearJobDirectory: every entry of the user goes, a folder with its
// files and a link without its target, and no entry of another user; and the
// directory cleared is the one claimed, not a link put at its name since.
func TestClearJobDirectory(t *testing.T) {
	dir, outside := filepath.Join(t.TempDir(), "261212", "261212-101500-00"), filepath.Join(t.TempDir(), "kept")
	held, err := ClaimJobDirectory(dir, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	for _, path := range []string{filepath.Join(dir, "summary.json"), filepath.Join(dir, "commands", "router1"), filepath.Join(outside, "file")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{"link": outside, "dangling": "absent"} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	moved := dir + ".moved"
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dir); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ uid, left int }{{os.Geteuid() + 1, 4}, {os.Geteuid(), 0}} {
		ClearJobDirectory(held, c.uid)
		if entries, err := os.ReadDir(moved); err != nil || len(entries) != c.left {
			t.Errorf("uid %d: %d entries left, want %d (%v)", c.uid, len(entries), c.left, err)
		}
	}
	if _, err := os.Stat(filepath.Join(outside, "file")); err != nil {
		t.Errorf("the link's target: %v", err)
	}
}

// TestReleaseJobIDRemovesOnlyAnEmptyDirectory: a reservation that gained
// files is never touched, and the claim stays whatever the release does.
func TestReleaseJobIDRemovesOnlyAnEmptyDirectory(t *testing.T) {
	claims, root := t.TempDir(), t.TempDir()
	loc := jobTestNow.Location()
	id, dir, err := claimJob(t, claims, root, 0o700, loc)
	if err != nil {
		t.Fatal(err)
	}
	ReleaseJobID(dir)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("empty reservation remains: %v", err)
	}
	// The day folder the reservation alone had made goes with it.
	if _, err := os.Stat(filepath.Dir(dir)); !os.IsNotExist(err) {
		t.Errorf("empty day folder remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(claims, id+ClaimExtension)); err != nil {
		t.Errorf("the claim went with the release: %v", err)
	}
	ReleaseJobID(dir) // absent: nothing to do
	ReleaseJobID("")
	// The released ID is not drawn again.
	next, dir, err := claimJob(t, claims, root, 0o700, loc)
	if err != nil || next == id {
		t.Fatalf("after the release: %s %v", next, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "commands.jsonl"), []byte("{}\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	ReleaseJobID(dir)
	if _, err := os.Stat(filepath.Join(dir, "commands.jsonl")); err != nil {
		t.Errorf("a directory with files was touched: %v", err)
	}
	// A second reservation beside a job: its release keeps the day folder,
	// which holds the job.
	_, other, err := claimJob(t, claims, root, 0o700, loc)
	if err != nil {
		t.Fatal(err)
	}
	ReleaseJobID(other)
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("the day folder with a job was removed: %v", err)
	}
}

// TestAReleaseRefusesNoOtherRun: activities that take and release their job
// folders at once, with no other job that day, remove the day folder under
// each other at every step. None is refused, each gets the name it asked
// for, by the reservation or by the claim, in a day folder that keeps the
// group root's setgid bit, and no day folder stays.
func TestAReleaseRefusesNoOtherRun(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, os.ModeSetgid|0o770); err != nil {
		t.Fatal(err)
	}
	loc := jobTestNow.Location()
	var runs sync.WaitGroup
	for n := range 8 {
		runs.Go(func() {
			id := JobIDStamp(jobTestNow, loc) + "-" + jobSequence(n)
			dir := JobDirectory(root, id, jobTestNow, loc)
			for range 300 {
				var err error
				if n%2 == 0 {
					_, err = reserveJobDirectory(root, id, 0o700, jobTestNow, loc)
				} else {
					err = claimed(dir, 0o700)
				}
				if err != nil {
					t.Error(err)
					return
				}
				if fi, err := os.Lstat(filepath.Dir(dir)); err != nil || fi.Mode()&os.ModeSetgid == 0 {
					t.Errorf("a held job's day folder went (%v) or lost its setgid bit", err)
					return
				}
				ReleaseJobID(dir)
			}
		})
	}
	runs.Wait()
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Errorf("left in the root: %v %v", entries, err)
	}
}

// TestInDayFolder: a try that says the folder is gone, whatever wraps it, is
// made again up to dayFolderTries times, and the last try's end comes back;
// every other end is the first try's.
func TestInDayFolder(t *testing.T) {
	gone := errorcodes.Errorf("output_directory_not_writable", "gone: %w", &os.PathError{Op: "open", Path: "day", Err: syscall.ENOENT})
	for _, c := range []struct {
		name string
		gone int   // the tries that say so before the last
		end  error // the last try's
	}{
		{"made", 0, nil},
		{"gone once", 1, nil},
		{"gone at all tries but the last", dayFolderTries - 1, nil},
		{"gone for good", dayFolderTries - 1, gone},
		{"name taken", 0, os.ErrExist},
		{"not writable", 0, errorcodes.Errorf("output_directory_not_writable", "%w", syscall.EACCES)},
		{"disk full", 0, syscall.ENOSPC},
	} {
		tries := 0
		err := inDayFolder(func() (bool, error) {
			if tries++; tries <= c.gone {
				return false, gone
			}
			return false, c.end
		})
		if err != c.end || tries != c.gone+1 {
			t.Errorf("%s: %v after %d tries, want %v after %d", c.name, err, tries, c.end, c.gone+1)
		}
	}
}

// TestInDayFolderBothReasons: a folder that is gone takes none of the tries for
// one that is opening.
func TestInDayFolderBothReasons(t *testing.T) {
	tries := 0
	err := inDayFolder(func() (opening bool, err error) {
		switch tries++; {
		case tries <= 8:
			return false, os.ErrNotExist
		case tries <= 15:
			return true, os.ErrPermission
		}
		return false, nil
	})
	if err != nil || tries != 16 {
		t.Errorf("%v after %d tries, want none after 16", err, tries)
	}
}

// TestADayFolderRefusal: what is at the day folder's name, when it is no
// folder the operator can write to, is refused by its own name and cause, and
// never as a folder that is gone, which alone is tried again.
func TestADayFolderRefusal(t *testing.T) {
	loc := jobTestNow.Location()
	for _, c := range []struct {
		put  func(day string) error
		want string
	}{
		{func(day string) error { return os.Symlink(t.TempDir(), day) }, "is a link, not a folder"},
		{func(day string) error { return os.Symlink("absent", day) }, "is a link, not a folder"},
		{func(day string) error { return os.WriteFile(day, nil, 0o600) }, "exists and is not a folder"},
		{func(day string) error { return os.Mkdir(day, 0o500) }, "is not writable by the operator: open DAY/.karvi-write-[0-9]+: permission denied"},
	} {
		if strings.HasSuffix(c.want, "denied") && os.Geteuid() == 0 {
			continue // root writes in a folder of any mode
		}
		root := t.TempDir()
		day := filepath.Join(root, DayFolder(jobTestNow, loc))
		if err := c.put(day); err != nil {
			t.Fatal(err)
		}
		_, _, err := claimJob(t, t.TempDir(), root, 0o750, loc)
		want := strings.ReplaceAll("^output_directory_not_writable: DAY "+c.want+"$", "DAY", day)
		if err == nil || !regexp.MustCompile(want).MatchString(err.Error()) || errors.Is(err, os.ErrNotExist) {
			t.Errorf("%v, want %s", err, want)
		}
		if _, err := os.Lstat(day); err != nil {
			t.Errorf("what was at the day folder's name is gone: %v", err)
		}
	}
}

// TestARefusedReservationLeavesNoDayFolderItMade: a reservation refused in the
// day folder it made removes that folder, and the refusal is as before. Where
// something comes into the folder, or another folder to its name, nothing is
// removed.
func TestARefusedReservationLeavesNoDayFolderItMade(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes in a folder of any mode")
	}
	const code = "output_directory_not_writable"
	loc := jobTestNow.Location()
	stamp := JobIDStamp(jobTestNow, loc)
	// The day folder is made with a mode the operator cannot write in.
	root := t.TempDir()
	day := filepath.Join(root, DayFolder(jobTestNow, loc))
	_, _, err := claimJob(t, t.TempDir(), root, 0o500, loc)
	want := "^" + code + ": " + day + " is not writable by the operator: open " + day + "/.karvi-write-[0-9]+: permission denied$"
	if err == nil || !regexp.MustCompile(want).MatchString(err.Error()) {
		t.Errorf("%v, want %s", err, want)
	}
	if _, err := os.Lstat(day); !os.IsNotExist(err) {
		t.Errorf("the day folder stays: %v", err)
	}
	// A job folder's name too long to make is refused after the write check,
	// which changes the folder's times: the names are compared.
	names := func(root string) (list string) {
		err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
			list += path + "\n"
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	for name, come := range map[string]func(day string) error{
		"another job's folder in it": func(day string) error {
			job := filepath.Join(day, stamp+"-01")
			return errors.Join(os.Mkdir(job, 0o700), os.WriteFile(filepath.Join(job, "job.json"), nil, 0o600))
		},
		"another folder at its name": func(day string) error {
			return errors.Join(os.Rename(day, day+".moved"), os.Mkdir(day, 0o700))
		},
	} {
		root := t.TempDir()
		day := filepath.Join(root, DayFolder(jobTestNow, loc))
		var was string
		err := HoldOutputDirectory(root, day, 0o700, code, func(held Folder) error {
			if err := come(day); err != nil {
				t.Fatal(err)
			}
			was = names(root)
			return held.reserve(strings.Repeat("x", 256), 0o700)
		})
		if errorcodes.Of(err) != code {
			t.Errorf("%s: %v", name, err)
		}
		if is := names(root); is != was {
			t.Errorf("%s: the root was\n%sand is\n%s", name, was, is)
		}
	}
}

// TestARefusedClaimLeavesNoDayFolderItMade: a job folder claimed without its
// reservation, whose day folder the claim made and whose own folder it cannot
// make, leaves no day folder.
func TestARefusedClaimLeavesNoDayFolderItMade(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, DayFolder(jobTestNow, jobTestNow.Location()), strings.Repeat("x", 256))
	if held, err := ClaimJobDirectory(dir, 0o700); err == nil {
		held.Close()
		t.Fatal("a folder of a name too long was claimed")
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Errorf("the root holds %v: %v", entries, err)
	}
}

// TestANewDayFolderIsWaitedFor: in a group's tree another member's new day
// folder is closed until its chmod. The call that meets it waits for that, and
// refuses a folder that stays closed as it refuses any other. Where the folder
// has the mode that karvi gives it, nothing is waited for.
func TestANewDayFolderIsWaitedFor(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes in a folder of any mode")
	}
	loc := jobTestNow.Location()
	for _, c := range []struct {
		name         string
		root, folder os.FileMode
		job          bool // the folder is a job's, in an open day folder
		opens        int  // the try before which the folder gets its mode, 0 for never
		tries        int
		refused      bool
	}{
		{"open", os.ModeSetgid | 0o770, 0o770, false, 0, 1, false},
		{"opened after the first try", os.ModeSetgid | 0o770, 0o550, false, 2, 2, false},
		{"opened before the last", os.ModeSetgid | 0o770, 0o550, false, 8, 8, false},
		{"never opened", os.ModeSetgid | 0o770, 0o550, false, 0, 8, true},
		{"not a group's tree", 0o770, 0o550, false, 0, 1, true},
		{"closed by the root's own mode", os.ModeSetgid | 0o570, 0o570, false, 0, 1, true},
		{"a closed job folder", os.ModeSetgid | 0o770, 0o550, true, 0, 1, true},
	} {
		root := t.TempDir()
		folder := filepath.Join(root, DayFolder(jobTestNow, loc))
		if c.job {
			folder = filepath.Join(folder, JobIDStamp(jobTestNow, loc)+"-00")
		}
		if err := errors.Join(os.MkdirAll(folder, 0o770), os.Chmod(folder, c.folder), os.Chmod(root, c.root)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(root, 0o700) }) // for its removal
		tries, start := 0, time.Now()
		err := HoldOutputDirectory(root, folder, 0o750, "output_directory_not_writable", func(held Folder) error {
			err := held.Writable("output_directory_not_writable")
			if tries++; tries+1 == c.opens {
				if err := os.Chmod(folder, 0o770); err != nil {
					t.Error(err)
				}
			}
			return err
		})
		want := "^output_directory_not_writable: " + folder + " is not writable by the operator: open " + folder + "/.karvi-write-[0-9]+: permission denied$"
		if tries != c.tries || (err != nil) != c.refused || err != nil && !regexp.MustCompile(want).MatchString(err.Error()) {
			t.Errorf("%s: %v after %d tries, want refused %v after %d", c.name, err, tries, c.refused, c.tries)
		}
		// Between two tries the other member has the time for its chmod: 1 ms,
		// and then twice the time before.
		if took := time.Since(start); took < time.Duration(1<<(c.tries-1)-1)*time.Millisecond {
			t.Errorf("%s: %d tries in %v", c.name, tries, took)
		}
		// A refusal for no permission's sake comes at once: a taken ID.
		taken := 0
		_ = HoldOutputDirectory(root, folder, 0o750, "output_directory_not_writable", func(Folder) error { taken++; return os.ErrExist })
		if taken != 1 {
			t.Errorf("%s: a taken name tried %d times", c.name, taken)
		}
	}
}

// look lists dir: each entry's name, mode and time of change.
func look(t *testing.T, dir string) (list string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err == nil {
			list += fmt.Sprintln(strings.TrimPrefix(path, dir), fi.Mode(), fi.Sys().(*syscall.Stat_t).Ctim)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// TestTheDayFolderHeldIsWorkedIn: another thing comes to the day folder's name
// once the folder is held, before the job folder's own steps. Behind a link, out
// of the tree or to another day folder that holds a folder of the job's name,
// nothing is made, changed or removed, and the call is refused as any link there
// is, one to the held folder itself too. With another folder there the call begins
// again in that one. Nothing stays in the folder that was held, and no descriptor
// stays open.
func TestTheDayFolderHeldIsWorkedIn(t *testing.T) {
	const code = "output_directory_not_writable"
	loc := jobTestNow.Location()
	id := JobIDStamp(jobTestNow, loc) + "-00"
	claim := func(job Folder) error {
		held, err := job.claim(true)
		if err == nil {
			held.Close()
		}
		return err
	}
	// Each call holds the folder at its path, and swap comes before its work.
	calls := []struct {
		name, path string
		work       func(held Folder) error
	}{
		{"reserve", "", func(day Folder) error { return day.reserve(id, 0o750) }},
		{"make", "", func(day Folder) error {
			job, err := day.makeFolder(id, 0o750, code)
			if err != nil {
				return err
			}
			defer job.Close()
			return claim(job)
		}},
		{"claim", id, claim},
	}
	descriptors := func() int {
		open, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			t.Fatal(err)
		}
		return len(open)
	}
	before := descriptors()
	for _, call := range calls {
		for _, to := range []string{"outside", "inside", "held", "folder"} {
			root, target := t.TempDir(), t.TempDir()
			day, moved := filepath.Join(root, DayFolder(jobTestNow, loc)), filepath.Join(root, "moved")
			if to == "inside" {
				target = filepath.Join(root, "260922")
				if err := os.MkdirAll(filepath.Join(target, id), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			was, link := look(t, target), target
			if to == "held" {
				link = moved
			}
			swap := func() error {
				if to == "folder" {
					return errors.Join(os.Rename(day, moved), os.Mkdir(day, 0o700))
				}
				return errors.Join(os.Rename(day, moved), os.Symlink(link, day))
			}
			tries := 0
			err := HoldOutputDirectory(root, filepath.Join(day, call.path), 0o750, code, func(held Folder) error {
				if tries++; tries == 1 {
					if err := swap(); err != nil {
						t.Fatal(err)
					}
				}
				return call.work(held)
			})
			if to == "folder" {
				if err != nil || mode(t, filepath.Join(day, id)) != 0o750 {
					t.Errorf("%s, %s: %v", call.name, to, err)
				}
			} else if want := code + ": " + day + " is a link, not a folder"; err == nil || err.Error() != want {
				t.Errorf("%s, %s: %v, want %s", call.name, to, err, want)
			}
			if is := look(t, target); is != was {
				t.Errorf("%s, %s: where the link points was\n%sand is\n%s", call.name, to, was, is)
			}
			if entries, err := os.ReadDir(moved); err != nil || len(entries) != 0 {
				t.Errorf("%s, %s: left in the folder that was held: %v %v", call.name, to, entries, err)
			}
		}
	}
	if after := descriptors(); after > before {
		t.Errorf("%d descriptors open, %d before", after, before)
	}
}

// TestALinkIsNotTheFolderHeld: a link at the name of the folder held is not that
// folder, though it leads there. The try ends as one whose folder is gone.
func TestALinkIsNotTheFolderHeld(t *testing.T) {
	for name, work := range map[string]func(held Folder) error{
		"reserve": func(day Folder) error { return day.reserve("260923-215106-00", 0o750) },
		"claim":   func(job Folder) error { _, err := job.claim(true); return err },
	} {
		path := filepath.Join(t.TempDir(), "held")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		held, err := realDirectory(path)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		if err := errors.Join(os.Rename(path, path+".moved"), os.Symlink(path+".moved", path)); err != nil {
			t.Fatal(err)
		}
		if err := work(held); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAReleaseFollowsNoLink: the release of a job whose day folder's name is a
// link by then removes nothing where it points, and not the link.
func TestAReleaseFollowsNoLink(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	id := "260923-215106-00"
	if err := errors.Join(os.Mkdir(filepath.Join(target, id), 0o700), os.Symlink(target, filepath.Join(root, "260923"))); err != nil {
		t.Fatal(err)
	}
	before := look(t, target)
	ReleaseJobID(filepath.Join(root, "260923", id))
	if after := look(t, target); after != before {
		t.Errorf("before:\n%safter:\n%s", before, after)
	}
	if _, err := os.Readlink(filepath.Join(root, "260923")); err != nil {
		t.Error(err)
	}
}

// TestWhatComesToTheJobFoldersNameStays: another member renames the job folder
// inside the day folder and puts a link, a file or an empty folder at its name.
// The claim that holds the job folder refuses the link and the file as any there,
// takes the folder, and removes none of them. A release removes no link and no
// file, nor does the claim's own clean-up, where the day folder is renamed too.
func TestWhatComesToTheJobFoldersNameStays(t *testing.T) {
	const code = "output_directory_not_writable"
	for what, c := range map[string]struct {
		put     func(dir string) error
		refused string
	}{
		"link":   {func(dir string) error { return os.Symlink(t.TempDir(), dir) }, " is a link, not a folder"},
		"file":   {func(dir string) error { return os.WriteFile(dir, nil, 0o600) }, " exists and is not a folder"},
		"folder": {func(dir string) error { return os.Mkdir(dir, 0o701) }, ""},
	} {
		root := t.TempDir()
		dir := filepath.Join(root, "260923", "260923-215106-00")
		var put os.FileInfo
		stays := func(call string) {
			if at, err := os.Lstat(dir); err != nil || at.Mode() != put.Mode() {
				t.Errorf("%s, %s: what came to the name is gone: %v %v", call, what, at, err)
			}
		}
		err := HoldOutputDirectory(root, dir, 0o750, code, func(job Folder) error {
			if put == nil {
				err := errors.Join(os.Rename(dir, dir+".moved"), c.put(dir))
				if err != nil {
					t.Fatal(err)
				}
				put, _ = os.Lstat(dir)
			}
			held, err := job.claim(true)
			if err == nil {
				held.Close()
			}
			return err
		})
		if c.refused == "" && err != nil || c.refused != "" && (err == nil || err.Error() != code+": "+dir+c.refused) {
			t.Errorf("claim, %s: %v", what, err)
		}
		stays("claim")
		if c.refused == "" {
			continue
		}
		ReleaseJobID(dir)
		stays("release")
		// The claim's clean-up: the job folder held by its old name.
		job, err := realDirectory(dir + ".moved")
		if err != nil {
			t.Fatal(err)
		}
		defer job.Close()
		job.path = dir
		if err := os.Rename(filepath.Dir(dir), filepath.Join(root, "moved")); err != nil {
			t.Fatal(err)
		}
		if _, err := job.claim(true); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("clean-up, %s: %v", what, err)
		}
		dir = filepath.Join(root, "moved", filepath.Base(dir))
		stays("clean-up")
	}
}

// TestALinkThatComesAtAnyMoment: something does nothing but exchange the day
// folder's name, or the job folder's, with a link, beside reservations, claims
// and releases. Nothing changes where the link points, and the link stays.
func TestALinkThatComesAtAnyMoment(t *testing.T) {
	const id = "260923-215106-00"
	// The job folder's name is there for less of a run.
	for name, runs := range map[string]int{"260923": 2000, filepath.Join("260923", id): 12000} {
		root, target := t.TempDir(), t.TempDir()
		path, link := filepath.Join(root, name), filepath.Join(root, "link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		was := look(t, target)
		stop, swaps := make(chan bool), make(chan int)
		go func() {
			n := 0
			for {
				select {
				case <-stop:
					swaps <- n
					return
				default:
					if unix.Renameat2(unix.AT_FDCWD, path, unix.AT_FDCWD, link, unix.RENAME_EXCHANGE) == nil {
						n++
					}
				}
			}
		}()
		for range runs {
			if dir, err := reserveJobDirectory(root, id, 0o750, jobTestNow, jobTestNow.Location()); err == nil {
				_ = claimed(dir, 0o750)
			}
			ReleaseJobID(filepath.Join(root, "260923", id))
		}
		close(stop)
		if <-swaps == 0 {
			t.Errorf("%s: no exchange", name)
		}
		if is := look(t, target); is != was {
			t.Errorf("%s: where the link points was\n%sand is\n%s", name, was, is)
		}
		_, atLink := os.Readlink(link)
		if _, atPath := os.Readlink(path); atLink != nil && atPath != nil {
			t.Errorf("%s: the link is gone", name)
		}
	}
}

// TestAClaimRefusedInPlaceLeavesTheFolder: a job folder that the claim refuses,
// and that its name leads to, stays for the client's release. The refusal names
// it by its path.
func TestAClaimRefusedInPlaceLeavesTheFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads and writes in a folder of any mode")
	}
	for mode, want := range map[os.FileMode]string{
		0:     "read DIR: open DIR: permission denied",
		0o300: "read DIR: open DIR: permission denied",
		0o500: "DIR is not writable by the operator: open DIR/.karvi-write-[0-9]+: permission denied",
	} {
		dir := filepath.Join(t.TempDir(), "260923", "260923-215106-00")
		if err := errors.Join(os.Mkdir(filepath.Dir(dir), 0o700), os.Mkdir(dir, mode)); err != nil {
			t.Fatal(err)
		}
		err := claimed(dir, 0o750)
		if want = strings.ReplaceAll("^output_directory_not_writable: "+want+"$", "DIR", dir); err == nil || !regexp.MustCompile(want).MatchString(err.Error()) {
			t.Errorf("mode %04o: %v, want %s", mode, err, want)
		}
		if _, err := os.Lstat(dir); err != nil {
			t.Errorf("mode %04o: %v", mode, err)
		}
	}
}

// TestADayFolderThatCannotBeListed: a day folder the operator may write in and
// not read takes a job, as any that is writable.
func TestADayFolderThatCannotBeListed(t *testing.T) {
	root, loc := t.TempDir(), jobTestNow.Location()
	day := filepath.Join(root, DayFolder(jobTestNow, loc))
	if err := os.Mkdir(day, 0o300); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(day, 0o700) // for the test's own removal
	_, dir, err := claimJob(t, t.TempDir(), root, 0o750, loc)
	if err != nil {
		t.Fatal(err)
	}
	if err := claimed(dir, 0o750); err != nil {
		t.Error(err)
	}
	ReleaseJobID(dir)
	if _, err := os.Lstat(day); !os.IsNotExist(err) {
		t.Errorf("after the release: %v", err)
	}
}

// TestAShareThatGivesAnotherOwner: a share can give each folder another owner. A
// job folder that the claim has just made is this job's all the same; a reserved
// one is refused.
func TestAShareThatGivesAnotherOwner(t *testing.T) {
	job, err := realDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer job.Close()
	job.is.Uid++
	held, err := job.claim(false)
	if err != nil {
		t.Fatal(err)
	}
	held.Close()
	if _, err := job.claim(true); errorcodes.Of(err) != "output_directory_in_use" {
		t.Error(err)
	}
}

// TestAnotherUsersJobFolderIsRefused: another user's folder at a job's path is
// not this job's.
func TestAnotherUsersJobFolderIsRefused(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("/proc is root's")
	}
	if err := claimed("/proc/sys/kernel", 0o750); errorcodes.Of(err) != "output_directory_in_use" || !strings.Contains(err.Error(), "is owned by uid") {
		t.Error(err)
	}
}

// claimed is ClaimJobDirectory without the directory it holds.
func claimed(dir string, mode os.FileMode) error {
	held, err := ClaimJobDirectory(dir, mode)
	if err == nil {
		held.Close()
	}
	return err
}

// TestClaimJobDirectory: the reserved empty directory is
// accepted, an absent one is created, and one holding entries is refused
// as output_directory_in_use before anything is written.
func TestClaimJobDirectory(t *testing.T) {
	root := t.TempDir()
	_, dir, err := claimJob(t, t.TempDir(), root, 0o700, jobTestNow.Location())
	if err != nil {
		t.Fatal(err)
	}
	if err := claimed(dir, 0o700); err != nil {
		t.Errorf("reserved: %v", err)
	}
	absent := filepath.Join(root, "260923", "260923-215106-07")
	if err := claimed(absent, 0o750); err != nil {
		t.Errorf("absent: %v", err)
	}
	if fi, err := os.Stat(absent); err != nil || fi.Mode().Perm() != 0o750 {
		t.Errorf("absent created: %v %v", fi, err)
	}
	if err := os.Chmod(absent, 0o500); err != nil {
		t.Fatal(err)
	}
	// Root writes in a directory of any mode.
	if err := claimed(absent, 0o750); os.Geteuid() != 0 && errorcodes.Of(err) != "output_directory_not_writable" {
		t.Errorf("empty, not writable: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), []byte("{}"), 0o640); err != nil {
		t.Fatal(err)
	}
	// Refused as in use, and not written in: not by the writability check
	// either, whose refusal would come first in a directory of mode 0500.
	old := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(dir, old, old); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []os.FileMode{0o500, 0o700} {
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
		if err := claimed(dir, 0o700); errorcodes.Of(err) != "output_directory_in_use" {
			t.Errorf("in use, mode %04o: %v", mode, err)
		}
		fi, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !fi.ModTime().Equal(old) {
			t.Errorf("in use, mode %04o: written in at %v", mode, fi.ModTime())
		}
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := claimed(file, 0o700); errorcodes.Of(err) != "output_directory_not_writable" {
		t.Errorf("not a folder: %v", err)
	}
}

// TestJobIDTime reads the stamp in the given zone and codes a malformed ID.
func TestJobIDTime(t *testing.T) {
	at, err := JobIDTime("260923-215106-0z", time.UTC)
	if err != nil || !at.Equal(time.Date(2026, 9, 23, 21, 51, 6, 0, time.UTC)) {
		t.Errorf("%v %v", at, err)
	}
	for _, bad := range []string{"", "260923-215106", "260923-215106-000", "260923T215106-00", "261323-215106-00"} {
		if _, err := JobIDTime(bad, time.UTC); errorcodes.Of(err) != "job_request_malformed" {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

// TestClaimActivityIDKeepsSetgid: a job directory inside a setgid day
// folder keeps the bit as the folder helper does.
func TestClaimActivityIDKeepsSetgid(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, os.ModeSetgid|0o770); err != nil {
		t.Fatal(err)
	}
	_, dir, err := ClaimActivityID(t.TempDir(), 0o600, root, 0o750, time.Date(2026, 9, 24, 2, 0, 0, 0, time.UTC), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	// The day folder takes the setgid root's own bits, the job folder the
	// configured mode; both keep the bit.
	for path, want := range map[string]os.FileMode{filepath.Dir(dir): 0o770, dir: 0o750} {
		fi, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode()&os.ModeSetgid == 0 || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v, want setgid and %o", path, fi.Mode(), want)
		}
	}
}

// TestReserveSequence: the one loop behind every claim: a name reported
// taken is passed over, a name taken ends the search with it, another
// error ends the search as it is, and every sequence taken is the coded
// error.
func TestReserveSequence(t *testing.T) {
	loc := jobTestNow.Location()
	taken := map[string]bool{"260923-215106-00": true, "260923-215106-01": true}
	var tried []string
	id, err := reserveSequence(jobTestNow, loc, "here", func(id string) error {
		tried = append(tried, id)
		if taken[id] {
			return os.ErrExist
		}
		return nil
	})
	if err != nil || id != "260923-215106-02" || len(tried) != 3 {
		t.Errorf("id %s err %v tried %v", id, err, tried)
	}
	fault := errors.New("disk gone")
	if _, err := reserveSequence(jobTestNow, loc, "here", func(string) error { return fault }); !errors.Is(err, fault) {
		t.Errorf("a fault should end the search: %v", err)
	}
	_, err = reserveSequence(jobTestNow, loc, "here", func(string) error { return os.ErrExist })
	if errorcodes.Of(err) != "activity_id_generation_failed" || !strings.Contains(err.Error(), "under here") {
		t.Errorf("every sequence taken: %v", err)
	}
}

// TestALinkAtTheDayFolderIsRefused: in a tree whose root another member
// can write (a shared jobs tree, no sticky bit), a link planted at the day
// folder's name is refused as output_directory_not_writable by the
// reservation and by the claim, and nothing is made where it points. A
// link at the root itself is the site's and is followed.
func TestALinkAtTheDayFolderIsRefused(t *testing.T) {
	root, elsewhere := t.TempDir(), t.TempDir()
	loc := jobTestNow.Location()
	day := filepath.Join(root, DayFolder(jobTestNow, loc))
	if err := os.Symlink(elsewhere, day); err != nil {
		t.Fatal(err)
	}
	if _, _, err := claimJob(t, t.TempDir(), root, 0o750, loc); errorcodes.Of(err) != "output_directory_not_writable" {
		t.Errorf("reservation: %v", err)
	}
	if err := claimed(filepath.Join(day, "260923-215106-00"), 0o750); errorcodes.Of(err) != "output_directory_not_writable" {
		t.Errorf("claim: %v", err)
	}
	if entries, err := os.ReadDir(elsewhere); err != nil || len(entries) != 0 {
		t.Errorf("made through the link: %v %v", entries, err)
	}
	siteRoot := t.TempDir()
	linked := filepath.Join(t.TempDir(), "jobs")
	if err := os.Symlink(siteRoot, linked); err != nil {
		t.Fatal(err)
	}
	_, dir, err := claimJob(t, t.TempDir(), linked, 0o750, loc)
	if err != nil {
		t.Fatalf("a linked root: %v", err)
	}
	if err := claimed(dir, 0o750); err != nil {
		t.Fatalf("a linked root's job: %v", err)
	}
	if fi, err := os.Lstat(filepath.Join(siteRoot, filepath.Base(filepath.Dir(dir)), filepath.Base(dir))); err != nil || !fi.IsDir() {
		t.Fatalf("the job folder under the root's target: %v %v", fi, err)
	}
}

// TestMoved: a job folder is moved when its name, or its day folder's, no
// longer leads to it, a link there that leads back too; where it is now is
// given only for a path that leads to it.
func TestMoved(t *testing.T) {
	for _, c := range []struct {
		name  string
		do    func(dir, day string) error
		now   string // below the root
		moved bool
	}{
		{"it stays", func(string, string) error { return nil }, "", false},
		{"its own name", func(dir, _ string) error { return os.Rename(dir, dir+".aside") }, "261212/261212-214500-00.aside", true},
		{"a link back at its own name", func(dir, _ string) error {
			return errors.Join(os.Rename(dir, dir+".aside"), os.Symlink(dir+".aside", dir))
		}, "261212/261212-214500-00.aside", true},
		{"the day folder's name", func(_, day string) error { return os.Rename(day, day+".aside") }, "261212.aside/261212-214500-00", true},
		{"a link back at the day folder's name", func(_, day string) error {
			return errors.Join(os.Rename(day, day+".aside"), os.Symlink(day+".aside", day))
		}, "261212.aside/261212-214500-00", true},
		{"another folder at its name", func(dir, _ string) error { return errors.Join(os.Remove(dir), os.Mkdir(dir, 0o700)) }, "", true},
		{"it is removed, a folder at the name the kernel gives it", func(dir, _ string) error {
			return errors.Join(os.Remove(dir), os.Mkdir(dir+" (deleted)", 0o700))
		}, "", true},
		{"it is closed to its owner", func(dir, _ string) error { return os.Chmod(dir, 0) }, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			day := filepath.Join(root, "261212")
			dir := filepath.Join(day, "261212-214500-00")
			held, err := ClaimJobDirectory(dir, 0o700)
			if err != nil {
				t.Fatal(err)
			}
			defer held.Close()
			if err := c.do(dir, day); err != nil {
				t.Fatal(err)
			}
			want := c.now
			if want != "" {
				want = filepath.Join(root, want)
			}
			if now, moved := held.Moved(); now != want || moved != c.moved {
				t.Errorf("%q %t, want %q %t", now, moved, want, c.moved)
			}
		})
	}
}
