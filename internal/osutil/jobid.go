package osutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// The job ID: `YYMMDD-HHMMSS-xx`, the
// client's clock when the activity takes it, in the effective timezone, to
// the second, and a two-character sequence over the digits and lowercase
// letters, 00 first and bumped only when the name is taken. Nothing is
// random: uniqueness comes from the claim, an empty file <ID>.id created
// exclusively in the scoreboards folder before anything is drafted or
// opened, and for a job that writes files from its job directory too
// (ClaimActivityID). Every activity takes its ID so: a cmd and a run, a
// crun and each run of a stream, a dry run and an exercise, and a login.
// The other six identifier kinds keep NewID's format.

// JobIDLayout is the stamp, a time.Format layout.
const JobIDLayout = "060102-150405"

// JobIDLength is the length of a job ID: the stamp, a dash, the sequence.
const JobIDLength = len(JobIDLayout) + 1 + 2

// jobSequenceAlphabet orders the 1296 sequences of one second.
const jobSequenceAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

// JobSequences is how many jobs one second holds.
const JobSequences = len(jobSequenceAlphabet) * len(jobSequenceAlphabet)

// ClaimExtension is a claim's suffix: the scoreboards folder's readers
// (karvi watch, the pruner) take only its .json files.
const ClaimExtension = ".id"

// JobIDStamp is now in loc, the ID without its sequence.
func JobIDStamp(now time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	return now.In(loc).Format(JobIDLayout)
}

// jobSequence is the two characters of sequence n, 0 <= n < JobSequences.
func jobSequence(n int) string {
	return string([]byte{jobSequenceAlphabet[n/len(jobSequenceAlphabet)], jobSequenceAlphabet[n%len(jobSequenceAlphabet)]})
}

// reserveSequence takes the first free sequence of now's stamp. try is
// called with each candidate ID in order, 00 first: it returns nil when it
// took the name, os.ErrExist when the name is taken (the next is tried),
// or another error, which ends the search as it is. where names the place
// for the message when every sequence of the second is taken, which no
// site will see.
func reserveSequence(now time.Time, loc *time.Location, where string, try func(id string) error) (string, error) {
	stamp := JobIDStamp(now, loc)
	for n := 0; n < JobSequences; n++ {
		id := stamp + "-" + jobSequence(n)
		err := try(id)
		if err == nil {
			return id, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return "", err
	}
	return "", errorcodes.Errorf("activity_id_generation_failed", "every job ID of %s under %s is taken", stamp, where)
}

// ClaimActivityID takes the first free activity ID of now: the claim, an
// empty file <ID>.id created exclusively in claims with mode, and, when
// root is not "", the job directory under root's day folder, created
// exclusively with dirMode. Both names must be free: a name taken in
// either moves to the next sequence, and a claim made on the way stays,
// so no ID is handed out twice. It returns the ID and the directory (""
// with no root). An activity never removes its claim; each call removes
// the operator's own claims of earlier days. A claim that cannot be
// created, or every sequence of the second taken, is
// activity_id_generation_failed; a directory that cannot be created is
// output_directory_not_writable.
func ClaimActivityID(claims string, mode os.FileMode, root string, dirMode os.FileMode, now time.Time, loc *time.Location) (id, dir string, err error) {
	id, err = reserveSequence(now, loc, claims, func(id string) error {
		claim := filepath.Join(claims, id+ClaimExtension)
		f, err := os.OpenFile(claim, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if errors.Is(err, os.ErrExist) {
			return err
		}
		if err != nil {
			return errorcodes.Errorf("activity_id_generation_failed", "cannot create the claim %s: %w", claim, err)
		}
		f.Close()
		if root == "" {
			return nil
		}
		dir, err = reserveJobDirectory(root, id, dirMode, now, loc)
		return err
	})
	if err != nil {
		return "", "", err
	}
	sweepClaims(claims, id)
	return id, dir, nil
}

// reserveJobDirectory creates id's job directory under root exclusively
// with mode: the day folder is created if missing (under a setgid root
// with the root's mode, DayFolderMode), and a taken name is os.ErrExist.
func reserveJobDirectory(root, id string, mode os.FileMode, now time.Time, loc *time.Location) (string, error) {
	day := filepath.Join(root, DayFolder(now, loc))
	err := HoldOutputDirectory(root, day, mode, "output_directory_not_writable", func(held Folder) error {
		return held.reserve(id, mode)
	})
	if err != nil {
		return "", err
	}
	return filepath.Join(day, id), nil
}

// reserve makes id's job directory in the day folder f. One that cannot have
// its mode, or that f's name no longer leads to, is removed. A refusal also
// removes f when this run made it and f is empty (Leave).
func (f Folder) reserve(id string, mode os.FileMode) (err error) {
	const code = "output_directory_not_writable"
	defer func() {
		if err != nil {
			f.Leave()
		}
	}()
	if err := f.Writable(code); err != nil {
		return err
	}
	dir := filepath.Join(f.path, id)
	if err := f.mkdir(id, mode); err != nil {
		return errorcodes.Errorf(code, "cannot create %s: %w", dir, err)
	}
	// The mode explicitly, so the umask cannot narrow it; an inherited
	// setgid bit stays.
	_, err = f.chmodKeepingSetgid(id, mode)
	if err != nil {
		err = errorcodes.Errorf(code, "chmod %s: %w", dir, err)
	} else {
		err = f.Still()
	}
	if err != nil {
		_ = f.rmdir(id)
	}
	return err
}

// dayFolderTries ends the tries where the folder cannot be made at all. Each
// lost try takes another activity's release, and an activity releases once:
// processes that only take and release a folder needed 11 tries at most in
// 11 million runs.
const dayFolderTries = 100

// longestOpeningWait is the last wait for a folder that is opening. The first is
// 1 ms and each is twice the one before: 8 tries and 127 ms. On a crowded CPU the
// other member's chmod came up to 99 ms after its mkdir. The tries are few, since
// each makes several calls, which a slow disk or a network share answers late.
const longestOpeningWait = 64 * time.Millisecond

// inDayFolder runs try, which makes a day folder where there is none and then
// something in it, and runs it again when the folder went in between
// (os.ErrNotExist): another activity's release removes the day folder it
// leaves empty (ReleaseJobID). It runs it again after a wait when try says that
// the folder is opening. Any other error ends the tries.
func inDayFolder(try func() (opening bool, err error)) (err error) {
	wait := time.Millisecond
	for range dayFolderTries {
		var opening bool
		if opening, err = try(); opening && wait <= longestOpeningWait {
			time.Sleep(wait)
			wait *= 2
		} else if !errors.Is(err, os.ErrNotExist) {
			break
		}
	}
	return err
}

// sweepClaims removes the claims this process's user owns from the days
// before id's: a claim matters only while its second can still be drawn,
// and today's stay against a clock stepped back. Another operator's
// claims in a shared folder are left to that operator; a claim that
// cannot be removed stays, harmless.
func sweepClaims(claims, id string) {
	entries, err := os.ReadDir(claims)
	if err != nil {
		return
	}
	today := id[:len(DayFolderLayout)]
	for _, e := range entries {
		name := e.Name()
		if len(name) != JobIDLength+len(ClaimExtension) || !strings.HasSuffix(name, ClaimExtension) || name[:len(today)] >= today {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != os.Geteuid() {
			continue
		}
		_ = os.Remove(filepath.Join(claims, name))
	}
}

// ReleaseJobID removes a job directory that never became a job: a
// refused plan, a credential error before submission, or a job refused
// before its acceptance (ClearJobDirectory). It removes only an
// empty directory, so a directory that gained files is never touched, and
// an absent one is nothing to do; the day folder goes too when the
// reservation was the only thing in it, so a refused activity leaves no
// trace in the tree (rmdir refuses a folder holding another job). A link or a
// file at its name or the day folder's stays, and no link there is followed. The
// claim stays, so the ID is not taken again.
func ReleaseJobID(dir string) {
	if dir == "" {
		return
	}
	day, err := byName.hold(filepath.Dir(dir), unix.O_NOFOLLOW)
	if err != nil {
		return
	}
	defer day.Close()
	if day.rmdir(filepath.Base(dir)) == nil {
		_ = byName.rmdir(day.path)
	}
}

// ClearJobDirectory removes what a refused job wrote in its directory, for
// the client's ReleaseJobID after it: every entry uid owns, since the
// directory was empty when the job claimed it. dir is what ClaimJobDirectory
// held, never the name again: another member of a group's day folder may
// have put a link there since. That member's entry stays, and each folder
// that holds it; a link is removed, never followed.
func ClearJobDirectory(dir Folder, uid int) {
	root, err := os.OpenRoot(dir.At("."))
	if err != nil {
		return
	}
	defer root.Close()
	var found []string
	_ = fs.WalkDir(root.FS(), ".", func(path string, _ fs.DirEntry, err error) error {
		if err == nil && path != "." {
			found = append(found, path)
		}
		return nil
	})
	// The deepest first: Remove takes no folder that still holds an entry.
	for _, path := range slices.Backward(found) {
		if fi, err := root.Lstat(path); err == nil {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) == uid {
				_ = root.Remove(path)
			}
		}
	}
}

// JobIDTime is the instant a job ID's stamp names in loc, to the second.
// A string that is not a job ID is job_request_malformed, the code the
// daemon answers. The stamp is read in loc because it was written in the
// effective timezone: the day folder is the stamp's date.
func JobIDTime(id string, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = time.Local
	}
	if len(id) != JobIDLength || id[len(JobIDLayout)] != '-' {
		return time.Time{}, errorcodes.Errorf("job_request_malformed", "%q is not a job ID (YYMMDD-HHMMSS-xx)", id)
	}
	t, err := time.ParseInLocation(JobIDLayout, id[:len(JobIDLayout)], loc)
	if err != nil {
		return time.Time{}, errorcodes.Errorf("job_request_malformed", "job ID %q: %w", id, err)
	}
	return t, nil
}

// ClaimJobDirectory prepares a job's directory for its store. The
// directory the client reserved exists and is empty; it is
// accepted when it is a directory owned by this process's UID with nothing
// in it, and refused as output_directory_in_use otherwise, so two jobs can
// never write into one directory (earlier an existing directory was
// accepted as it was). A directory that does not exist is created with
// mode, as before: a job whose ID was made without a reservation on this
// host. The writability check applies as to any folder. dir is
// <root>/YYMMDD/<id> (JobDirectory), so its day folder and itself are below
// the tree's root and must be real folders (EnsureOutputDirectory).
//
// The directory comes back held open, the caller's to make each of the job's
// files in and to close at the job's end, and it is the one that was empty: a
// member of a group's tree may put another folder, or a link, at its name or
// the day folder's at any moment. One that the name leads to no longer is not
// used, and the claim begins again (inDayFolder).
func ClaimJobDirectory(dir string, mode os.FileMode) (held Folder, err error) {
	const code = "output_directory_not_writable"
	fi, err := os.Lstat(dir)
	if err == nil && !fi.IsDir() {
		return Folder{}, errorcodes.Errorf(code, "%s exists and is not a folder", dir)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Folder{}, errorcodes.Errorf(code, "lstat %s: %w", dir, err)
	}
	err = HoldOutputDirectory(filepath.Dir(filepath.Dir(dir)), dir, mode, code, func(job Folder) error {
		held, err = job.claim(fi != nil)
		return err
	})
	return held, err
}

// claim opens the job directory f for its store: empty, what its name leads to,
// and this process's where it was reserved. One that the claim has just made can
// have another owner: a share may give it one. A refused one stays for the
// client's release, and is removed here when the day folder's name leads
// elsewhere, where that release cannot find it.
func (f Folder) claim(reserved bool) (held Folder, err error) {
	const code = "output_directory_not_writable"
	if reserved && int(f.is.Uid) != os.Geteuid() {
		return Folder{}, errorcodes.Errorf("output_directory_in_use", "%s is owned by uid %d, not %d", f.path, f.is.Uid, os.Geteuid())
	}
	day, err := f.hold("..", 0)
	if err == nil {
		defer day.Close()
		defer func() {
			if err != nil && day.Still() != nil {
				_ = day.rmdir(filepath.Base(f.path))
			}
		}()
		held, err = f.hold(".", 0)
	}
	if err != nil {
		return Folder{}, errorcodes.Errorf(code, "read %s: %w", f.path, &os.PathError{Op: "open", Path: f.path, Err: errors.Unwrap(err)})
	}
	// Empty first: the writability check writes, and another job's directory
	// is not to be touched.
	if err = f.empty(); err == nil {
		err = f.Writable(code)
	}
	// The day folder's name too: f's own look follows a link there.
	if err == nil {
		err = day.Still()
	}
	if err == nil {
		err = f.Still()
	}
	if err != nil {
		held.Close()
		return Folder{}, err
	}
	return held, nil
}

// Moved says whether the job directory f, or its day folder, is no longer at
// its name, and where f is now: "" where no path leads to it.
func (f Folder) Moved() (now string, moved bool) {
	err := f.Still()
	if day, held := f.hold("..", 0); held == nil {
		defer day.Close()
		err = errors.Join(err, day.Still())
	}
	if err == nil {
		return "", false
	}
	at := Folder{is: f.is}
	at.path, _ = os.Readlink(f.At("."))
	if at.Still() != nil {
		return "", true
	}
	return at.path, true
}

// empty says whether the job directory f holds nothing.
func (f Folder) empty() error {
	entries, err := os.ReadDir(f.At("."))
	if err != nil {
		return errorcodes.Errorf("output_directory_not_writable", "read %s: %w", f.path, &os.PathError{Op: "open", Path: f.path, Err: errors.Unwrap(err)})
	}
	if len(entries) > 0 {
		return errorcodes.Errorf("output_directory_in_use", "%s already holds %d entries (%s); another job's?", f.path, len(entries), entries[0].Name())
	}
	return nil
}
