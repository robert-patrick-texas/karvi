package osutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// ResolvePath is the one rule of every place key and every file key: `~`
// and `~/…` are the operator's home, home, the password database's and
// never $HOME; `~user` is refused (path_other_user_home_unsupported); a
// relative path is taken from the working directory, the invoking
// client's, and made absolute. The result is clean. An empty value is
// unset and stays empty: the caller decides what an unset key means.
func ResolvePath(raw, home string) (string, error) {
	if raw == "" {
		return "", nil
	}
	p := raw
	switch {
	case raw == "~" || strings.HasPrefix(raw, "~/"):
		if home == "" {
			return "", errorcodes.Errorf("operator_identity_unavailable", "the operator's home is unknown, so %s cannot be resolved", raw)
		}
		p = filepath.Join(home, strings.TrimPrefix(raw[1:], "/"))
	case strings.HasPrefix(raw, "~"):
		return "", errorcodes.Errorf("path_other_user_home_unsupported", "~otheruser paths are not supported: %s", raw)
	}
	return filepath.Abs(p)
}

// Passed is a candidate of a chain that was passed by, present on the host
// or a scratch-root folder that cannot be made (ScratchFolder.Place), with
// the reason: the activity's own words where it warns, else the
// judgement's (`config show --explain` prints it on a `passed:` line).
type Passed struct {
	Path, Reason string
}

// Place is where a chain resolves, found without creating anything: Path
// the candidate the activity would take, Passed the candidates before it
// that are present and were passed by. An absent candidate passed by is not
// listed: absence is a host's ordinary state, and the activity passes it in
// silence too. The one exception is a scratch-root folder absent that
// cannot be made, which the activity warns about (ScratchFolder.Place).
type Place struct {
	Path   string
	Passed []Passed
}

// setupPlaces are the directories `sudo karvi setup shared` makes and no
// operator's run does: the scratch root, each system root with its `users`
// and `shared`, and the trees under each shared root.
func setupPlaces() []string {
	places := []string{ScratchRoot}
	shared := append([]string(nil), SharedRoots...)
	for _, root := range SystemRoots {
		places = append(places, root, filepath.Join(root, "users"))
		shared = append(shared, filepath.Join(root, "shared"))
	}
	for _, s := range shared {
		places = append(places, s)
		for _, tree := range SharedTrees {
			places = append(places, filepath.Join(s, tree))
		}
	}
	return places
}

// CheckSetupPlaces is the one guard of the places setup shared makes: it
// finds the components of path that do not exist and refuses, with
// shared_directory_absent, a path whose making would make one of them,
// naming the highest such place, `sudo karvi setup shared`, and key, the
// setting to point elsewhere ("" where the caller has none to name). It
// reads the file system and changes nothing; makeDirectories calls it
// before it makes anything, and each chain's chooser calls it on an
// explicit path, so the refusal comes before any device is contacted and
// `config show --explain` prints it.
func CheckSetupPlaces(path, key string) error {
	places := setupPlaces()
	refused := ""
	for q := filepath.Clean(path); ; q = filepath.Dir(q) {
		if _, err := os.Lstat(q); err == nil || !os.IsNotExist(err) {
			break
		}
		for _, place := range places {
			if q == filepath.Clean(place) {
				refused = q
			}
		}
		if filepath.Dir(q) == q {
			break
		}
	}
	if refused == "" {
		return nil
	}
	elsewhere := "point the setting that names " + path + " elsewhere"
	if key != "" {
		elsewhere = "set " + key + " to a path elsewhere"
	}
	return errorcodes.Errorf("shared_directory_absent", "%s is absent, and only `sudo karvi setup shared` makes it, never an operator's run: the site runs that, or %s", refused, elsewhere)
}

// Statfs reads a filesystem's counts for the inode judgement
// (NoFreeInodes). A test points the variable at a fake of its own
// (osutiltest.NoFreeInodesUnder).
var Statfs = syscall.Statfs

// NoFreeInodes says whether path's filesystem counts inodes and has none
// free, where a directory or a file cannot be made whatever the
// permissions say (a full /tmp moved the spool to /var/tmp).
func NoFreeInodes(path string) bool {
	var st syscall.Statfs_t
	if Statfs(path, &st) != nil {
		return false
	}
	return st.Files > 0 && st.Ffree == 0
}

// The reasons a candidate is passed by, in the judgement's words; the last
// is an absent scratch-root folder's, whose maker makes only the last
// component (ScratchFolder.Place).
const (
	reasonNotReal      = "not a real directory"
	reasonNotWritable  = "not writable by the operator"
	reasonNoInodes     = "no free inodes"
	reasonParentAbsent = "parent absent"
)

// judgeDirectory is the judgement of a candidate the operator writes in,
// as the activity's maker would find it, without writing: present says
// whether something is at path, and reason is empty when the activity can
// take the candidate. A present candidate must be a real directory, not a
// link, that the operator can write and search (access(2)), on a
// filesystem with free inodes. An absent one is taken where the maker can
// make it: the nearest existing ancestor a directory the operator can
// write and search, on a filesystem with free inodes, and no place setup
// shared makes among the missing components.
func judgeDirectory(path string) (present bool, reason string) {
	fi, err := os.Lstat(path)
	if err == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			return true, reasonNotReal
		}
		if syscall.Access(path, 0o3) != nil { // W_OK|X_OK
			return true, reasonNotWritable
		}
		if NoFreeInodes(path) {
			return true, reasonNoInodes
		}
		return true, ""
	}
	if !os.IsNotExist(err) {
		return true, reasonNotWritable
	}
	return false, makeableReason(path)
}

// makeableReason says why an absent path cannot be made by the operator,
// empty when it can (judgeDirectory).
func makeableReason(path string) string {
	if CheckSetupPlaces(path, "") != nil {
		return "a place setup shared makes"
	}
	a := filepath.Dir(path)
	for {
		fi, err := os.Stat(a)
		if err == nil {
			switch {
			case !fi.IsDir():
				return reasonNotReal
			case syscall.Access(a, 0o3) != nil:
				return reasonNotWritable
			case NoFreeInodes(a):
				return reasonNoInodes
			}
			return ""
		}
		if !os.IsNotExist(err) || filepath.Dir(a) == a {
			return reasonNotWritable
		}
		a = filepath.Dir(a)
	}
}

// chain is a list of candidates the operator writes in, the first usable
// taken (the scratch and the spool), with the code and message of the
// refusal when none is. maxLength, when not 0, passes by a longer candidate
// (the scratch's, MaxScratchDir). private marks an auto chain's own
// candidates: a present one must be uid's with no group or other access
// (privateDirectoryProblem), or it is passed by; an explicit value's one
// candidate is the site's choice and is not judged so.
type chain struct {
	candidates    []string
	maxLength     int
	private       bool
	uid           int
	code, message string
}

// judge is the chain's judgement of candidate p: judgeDirectory's, and for
// a present candidate of a private chain privateDirectoryProblem's, which
// adds the owner and the mode to judgeDirectory's rules, in its own words.
func (c chain) judge(p string) (present bool, reason string) {
	present, reason = judgeDirectory(p)
	if present && c.private {
		reason, _ = privateDirectoryProblem(p, c.uid)
	}
	return present, reason
}

// tooLong is the reason a candidate longer than the chain's maxLength is
// passed by, empty when it is not.
func (c chain) tooLong(p string) string {
	if c.maxLength == 0 || len(p) <= c.maxLength {
		return ""
	}
	return fmt.Sprintf("%d bytes, longer than the askpass socket allows (%d)", len(p), c.maxLength)
}

// place is the chain's twin: what the maker takes, by the chain's
// judgement, creating nothing. A candidate too long is listed whether
// present or not: its length, not the host, passed it by.
func (c chain) place() (Place, error) {
	var pl Place
	for _, p := range c.candidates {
		if reason := c.tooLong(p); reason != "" {
			pl.Passed = append(pl.Passed, Passed{Path: p, Reason: reason})
			continue
		}
		present, reason := c.judge(p)
		if reason == "" {
			pl.Path = p
			return pl, nil
		}
		if present {
			pl.Passed = append(pl.Passed, Passed{Path: p, Reason: reason})
		}
	}
	return pl, c.refusal()
}

// make is the chain's maker: each candidate the judgement accepts is made
// 0700 when missing, must then be a real directory and not a link, in a
// private chain uid's with no group or other access (judged again once
// made, since another user may have made it after the judgement), and
// must take one temporary file, the activity's real test; the first that
// does is the answer.
func (c chain) make() (string, error) {
	for _, p := range c.candidates {
		if c.tooLong(p) != "" {
			continue
		}
		if _, reason := c.judge(p); reason != "" {
			continue
		}
		if err := makeDirectories(p, PrivateMode); err != nil {
			continue
		}
		if c.private {
			if reason, _ := privateDirectoryProblem(p, c.uid); reason != "" {
				continue
			}
		} else if fi, err := os.Lstat(p); err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if byName.probeWritable(p) != nil {
			continue
		}
		return p, nil
	}
	return "", c.refusal()
}

func (c chain) refusal() error {
	return errorcodes.Errorf(c.code, "%s: tried %s", c.message, strings.Join(c.candidates, ", "))
}

// explicitChain is the chain of an explicit value: the one path
// (explicitPath).
func explicitChain(raw, home, key, code, message string) (chain, error) {
	p, err := explicitPath(raw, home, key)
	if err != nil {
		return chain{}, err
	}
	return chain{candidates: []string{p}, code: code, message: message}, nil
}

// explicitPath is an explicit place key's path: resolved by ResolvePath,
// and refused when making it would make a place setup shared makes.
func explicitPath(raw, home, key string) (string, error) {
	p, err := ResolvePath(raw, home)
	if err != nil {
		return "", err
	}
	if err := CheckSetupPlaces(p, key); err != nil {
		return "", err
	}
	return p, nil
}

// ScratchFolder is the chain of a folder of the scratch root that every
// operator shares, the scoreboards and the capacity ledger: Path the
// candidate tried first, made in an existing parent (MakeSharedDirectory),
// "" when the chain has none; Fallback the operator's private folder
// under basedir, "" for an explicit path, which is used or refused.
// FollowLink, for Place, says the activity takes a link at Path as the
// site's and follows it, as the ledger does; the scoreboards refuse one.
type ScratchFolder struct {
	Path, Fallback string
	FollowLink     bool
}

// ScratchFolderChoice is that chain for key, whose folder in the scratch
// root and under <basedir>/state is name: "auto" is <ScratchRoot>/name
// where the scratch root exists, else <basedir>/state/name; an explicit
// path (explicitPath) replaces both. It reads the file system and changes
// nothing: an operator's run never makes the scratch root, so without it
// the private folder is taken without a word.
func ScratchFolderChoice(raw, home, key, name, base string) (ScratchFolder, error) {
	if raw != "" && raw != "auto" {
		p, err := explicitPath(raw, home, key)
		return ScratchFolder{Path: p}, err
	}
	fallback, err := filepath.Abs(filepath.Join(base, "state", name))
	if err != nil {
		return ScratchFolder{}, err
	}
	if scratchRootPresent() {
		return ScratchFolder{Path: filepath.Join(ScratchRoot, name), Fallback: fallback}, nil
	}
	return ScratchFolder{Fallback: fallback}, nil
}

// Place is the chain's twin: the folder the activity would take, judged
// by judgePath and, when present, by judge, the folder's own rule (""
// when the folder passes it; nil for none), creating nothing. Under
// FollowLink a link at Path is followed, judgeDirectory's rules made on
// what it points to and judge given Path; a link to nothing is present
// and not a real directory. The shared folder passed by, present or absent
// and not to be made, is listed with its reason, as the activity warns,
// and the private folder taken unjudged; an explicit path passed by is
// refused with code.
func (f ScratchFolder) Place(judge func(string) string, code string) (Place, error) {
	var pl Place
	if f.Path != "" {
		present, reason := f.judgePath()
		if reason == "" && present && judge != nil {
			reason = judge(f.Path)
		}
		if reason == "" {
			pl.Path = f.Path
			return pl, nil
		}
		if f.Fallback == "" {
			return pl, errorcodes.Errorf(code, "%s: %s", f.Path, reason)
		}
		pl.Passed = append(pl.Passed, Passed{Path: f.Path, Reason: reason})
	}
	pl.Path = f.Fallback
	return pl, nil
}

// judgePath is the judgement of Path as MakeSharedDirectory and the
// activity find it: present, judgeDirectory's, under FollowLink of what a
// link there points to; absent, its parent's alone (parentReason), since
// the maker makes only the last component.
func (f ScratchFolder) judgePath() (present bool, reason string) {
	p := f.Path
	if f.FollowLink {
		if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(p)
			if err != nil {
				return true, reasonNotReal
			}
			p = target
		}
	}
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return false, parentReason(filepath.Dir(p))
	}
	return judgeDirectory(p)
}

// parentReason says why MakeSharedDirectory cannot make a folder in
// parent, empty when it can: the parent must exist, followed through a
// link as os.Stat follows it, and be a directory the operator can write
// and search (access(2)), on a filesystem with free inodes. A missing
// parent is never made.
func parentReason(parent string) string {
	fi, err := os.Stat(parent)
	switch {
	case os.IsNotExist(err):
		return reasonParentAbsent
	case err != nil:
		return reasonNotWritable
	case !fi.IsDir():
		return reasonNotReal
	case syscall.Access(parent, 0o3) != nil: // W_OK|X_OK
		return reasonNotWritable
	case NoFreeInodes(parent):
		return reasonNoInodes
	}
	return ""
}

// UsableDirectory is the activity's test of a folder it writes in, once
// made: a real directory, not a link, that the operator can write and
// search (access(2)). The error is the bare cause, for the caller's
// message that names the folder.
func UsableDirectory(p string) error {
	fi, err := os.Lstat(p)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return pe.Err
		}
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return syscall.ENOTDIR
	}
	return syscall.Access(p, 0o3) // W_OK|X_OK
}
