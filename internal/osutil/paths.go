package osutil

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// Folder and file modes of the state, job, and transcript trees.
const (
	// RootMode is the mode of a state root or logs subtree karvi creates.
	RootMode os.FileMode = 0o750
	// PrivateMode is the mode of the socket and state subtrees.
	PrivateMode os.FileMode = 0o700
	// OutputFileMode is the mode of every file in the job and transcript trees.
	OutputFileMode os.FileMode = 0o640
	// DefaultDirectoryMode is the default of output.directory-mode.
	DefaultDirectoryMode os.FileMode = 0o750
)

// DirectoryMode parses an output.directory-mode or crun.directory-mode
// value ("0700", "0750", "0755", or "0770"). Configuration validation has
// already rejected other values; an unparsable value yields the default.
func DirectoryMode(value string) os.FileMode {
	return parseMode(value, DefaultDirectoryMode)
}

// DefaultCrunFileMode is the default of crun.file-mode: group write, so any
// member of the directory's group can collect and replace.
const DefaultCrunFileMode os.FileMode = 0o660

// FileMode parses a crun.file-mode value ("0640", "0644", or "0660"), the
// mode of a collection file; an unparsable value yields the default.
func FileMode(value string) os.FileMode {
	return parseMode(value, DefaultCrunFileMode)
}

func parseMode(value string, fallback os.FileMode) os.FileMode {
	n, err := strconv.ParseUint(strings.TrimSpace(value), 8, 32)
	if err != nil || n == 0 {
		return fallback
	}
	return os.FileMode(n) & os.ModePerm
}

// safePrivateDirectory accepts a real directory owned by uid with no group or
// other access that the operator can write to (the socket and state subtrees
// and the control-path root). With create, a missing path is made
// with PrivateMode.
func safePrivateDirectory(path string, uid int, create bool) (string, error) {
	p, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if create {
		if err := makeDirectories(p, PrivateMode); err != nil {
			return "", err
		}
	}
	if err := checkPrivateDirectory(p, uid); err != nil {
		return "", err
	}
	if err := byName.probeWritable(p); err != nil {
		return "", errorcodes.Errorf("private_directory_not_writable", "%s is not writable: %w", p, err)
	}
	return p, nil
}

// checkPrivateDirectory is the judgement of a present private directory,
// without writing: a real directory owned by uid with no group or other
// access, that the operator can write and search, on a filesystem with
// free inodes. The error carries the activity's code and message.
func checkPrivateDirectory(p string, uid int) error {
	_, err := privateDirectoryProblem(p, uid)
	return err
}

// privateDirectoryProblem is checkPrivateDirectory's rule: the refusal of
// the first rule p fails, with its reason in the judgement's words for a
// `passed:` line; nil when p passes.
func privateDirectoryProblem(p string, uid int) (reason string, err error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return reasonNotWritable, err
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return reasonNotReal, errorcodes.Errorf("private_directory_not_real", "%s is not a real directory", p)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return "its owner cannot be inspected", errorcodes.Errorf("private_directory_owner_uninspectable", "cannot inspect ownership of %s", p)
	}
	if int(st.Uid) != uid {
		reason = fmt.Sprintf("owned by uid %d, expected %d", st.Uid, uid)
		return reason, errorcodes.Errorf("private_directory_owner_mismatch", "%s is %s", p, reason)
	}
	if fi.Mode().Perm()&0o077 != 0 {
		reason = fmt.Sprintf("mode %04o exposes group/other", fi.Mode().Perm())
		return reason, errorcodes.Errorf("private_directory_mode_exposed", "%s %s; expected 0700", p, reason)
	}
	if syscall.Access(p, 0o3) != nil { // W_OK|X_OK
		return reasonNotWritable, errorcodes.Errorf("private_directory_not_writable", "%s is not writable by the operator", p)
	}
	if NoFreeInodes(p) {
		return reasonNoInodes, errorcodes.Errorf("private_directory_not_writable", "%s is on a filesystem with no free inodes", p)
	}
	return "", nil
}

// writableDirectory accepts a real directory the operator can create files in,
// whatever its owner, group, and permissions. code is
// the registered code for a directory that is not writable.
func writableDirectory(path, code string) (string, error) {
	p, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	held, err := realDirectory(p)
	if err != nil {
		return "", err
	}
	defer held.Close()
	return p, held.Writable(code)
}

// realDirectory holds the folder at path open; a link there is refused.
func realDirectory(path string) (Folder, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return Folder{}, err
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return Folder{}, errorcodes.Errorf("private_directory_not_real", "%s is not a real directory", path)
	}
	return byName.hold(path, unix.O_NOFOLLOW)
}

// makeDirectories creates the missing components of path with mode, applying
// the mode explicitly so the process umask cannot narrow it. Existing
// components are left exactly as they are. A path whose making would make
// a place setup shared makes is refused first (CheckSetupPlaces), whichever
// key reached it.
func makeDirectories(path string, mode os.FileMode) error {
	if err := CheckSetupPlaces(path, ""); err != nil {
		return err
	}
	_, err := mkdirs(path, mode)
	return err
}

// mkdirs is makeDirectories without the guard: setup shared's own, which
// makes the places the guard keeps from every operator's run. made says that
// this call made path itself.
func mkdirs(path string, mode os.FileMode) (made bool, err error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			// A link is followed once, like MkdirAll does, but never changed.
			if target, err := os.Stat(path); err == nil && target.IsDir() {
				return false, nil
			}
		}
		if fi.IsDir() {
			return false, nil
		}
		return false, &os.PathError{Op: "mkdir", Path: path, Err: syscall.ENOTDIR}
	} else if !os.IsNotExist(err) && !errors.Is(err, syscall.ENOTDIR) {
		// ENOTDIR: a component above path is a file; the walk up names it.
		return false, err
	}
	parent := filepath.Dir(path)
	if parent != path {
		if _, err := mkdirs(parent, mode); err != nil {
			return false, err
		}
	}
	if err := os.Mkdir(path, mode); err != nil {
		if os.IsExist(err) {
			return false, nil
		}
		return false, err
	}
	_, err = chmodKeepingSetgid(path, mode)
	return true, err
}

// chmodKeepingSetgid applies mode to a folder karvi has just created: the
// explicit chmod defeats the umask, and it keeps the setgid bit the new
// folder inherited from a setgid parent, so a folder made inside a site's
// group directory stays in the group for what is made below it. Nothing
// else of the parent's is kept. Another activity may have removed the folder
// since, or put its own at the name, so the mode goes to the folder opened
// here: one that is gone is os.ErrNotExist, a link is refused, and others says
// that the chmod was refused because the folder is another user's. It makes
// the system calls itself, since os.File takes longer, and until the chmod a
// group's other members wait (opening).
func chmodKeepingSetgid(path string, mode os.FileMode) (others bool, err error) {
	return byName.chmodKeepingSetgid(path, mode)
}

// chmodKeepingSetgid is the same for the folder name in f.
func (f Folder) chmodKeepingSetgid(name string, mode os.FileMode) (others bool, err error) {
	fd, err := f.open(name, unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		// Another user's can be closed to the open too, until its own chmod.
		var at unix.Stat_t
		look := unix.Fstatat(f.fd, name, &at, unix.AT_SYMLINK_NOFOLLOW)
		return errors.Is(err, syscall.EACCES) && look == nil && int(at.Uid) != os.Geteuid(), err
	}
	defer syscall.Close(fd)
	var st syscall.Stat_t
	err = f.call("chmod", name, func() error {
		if err := syscall.Fstat(fd, &st); err != nil {
			return err
		}
		return syscall.Fchmod(fd, uint32(mode.Perm())|st.Mode&syscall.S_ISGID)
	})
	return errors.Is(err, syscall.EPERM) && int(st.Uid) != os.Geteuid(), err
}

// uninterrupted makes call again while a signal ends it early, as package os
// does for its own calls: a FUSE or network mount can answer so.
func uninterrupted(call func() error) error {
	for {
		if err := call(); err != syscall.EINTR {
			return err
		}
	}
}

// Folder is a folder held open: what is made or removed through it is in that
// folder, whatever its name leads to since. In a group's tree another member
// can put a link at a day folder's name at any moment.
type Folder struct {
	fd   int
	path string         // its name
	is   syscall.Stat_t // what was opened
	made bool           // made by the call that holds it, not found there
}

// byName is the Folder in which each name is a path.
var byName = Folder{fd: unix.AT_FDCWD}

// call makes a system call on name in f, its error as package os gives it.
func (f Folder) call(op, name string, call func() error) error {
	if err := uninterrupted(call); err != nil {
		return &os.PathError{Op: op, Path: filepath.Join(f.path, name), Err: err}
	}
	return nil
}

func (f Folder) open(name string, flags int, mode os.FileMode) (fd int, err error) {
	err = f.call("open", name, func() (err error) {
		fd, err = unix.Openat(f.fd, name, flags|unix.O_CLOEXEC, uint32(mode))
		return err
	})
	return fd, err
}

// OpenFile is os.OpenFile for the file name in f.
func (f Folder) OpenFile(name string, flags int, mode os.FileMode) (*os.File, error) {
	fd, err := f.open(name, flags, mode)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), filepath.Join(f.path, name)), nil
}

// hold holds the folder name in f open: one behind a link there for follow 0,
// none for O_NOFOLLOW. O_PATH, unlike os.Root, also holds a folder that the
// operator may write in and not list.
func (f Folder) hold(name string, follow int) (Folder, error) {
	fd, err := f.open(name, unix.O_PATH|unix.O_DIRECTORY|follow, 0)
	if err != nil {
		return Folder{}, err
	}
	held := Folder{fd: fd, path: filepath.Join(f.path, name)}
	if err := f.call("stat", name, func() error { return syscall.Fstat(fd, &held.is) }); err != nil {
		held.Close()
		return Folder{}, err
	}
	return held, nil
}

// Path is f's name, which may lead elsewhere by now.
func (f Folder) Path() string { return f.path }

// Close ends the hold.
func (f Folder) Close() { syscall.Close(f.fd) }

func (f Folder) mkdir(name string, mode os.FileMode) error {
	return f.call("mkdir", name, func() error { return unix.Mkdirat(f.fd, name, uint32(mode)) })
}

// At is a path to name in f that leads there whatever f's name leads to, while
// f is held.
func (f Folder) At(name string) string {
	return filepath.Join("/proc/self/fd", strconv.Itoa(f.fd), name)
}

// rename puts the file from in f at the name to, its error as os.Rename gives it.
func (f Folder) rename(from, to string) error {
	if err := uninterrupted(func() error { return unix.Renameat(f.fd, from, f.fd, to) }); err != nil {
		return &os.LinkError{Op: "rename", Old: filepath.Join(f.path, from), New: filepath.Join(f.path, to), Err: err}
	}
	return nil
}

// unlink removes the file or the link name in f.
func (f Folder) unlink(name string) error {
	return f.call("remove", name, func() error { return unix.Unlinkat(f.fd, name, 0) })
}

// rmdir removes the empty folder name in f, and no file or link that came there.
func (f Folder) rmdir(name string) error {
	return f.call("remove", name, func() error { return unix.Unlinkat(f.fd, name, unix.AT_REMOVEDIR) })
}

// Writable refuses, under code, a folder the operator cannot make a file in.
func (f Folder) Writable(code string) error {
	if err := f.probeWritable(""); err != nil {
		return errorcodes.Errorf(code, "%s is not writable by the operator: %w", f.path, err)
	}
	return nil
}

// probeWritable creates and removes a temporary file in f, or in its folder dir.
func (f Folder) probeWritable(dir string) error {
	name := filepath.Join(dir, ".karvi-write-"+strconv.FormatUint(rand.Uint64(), 10))
	fd, err := f.open(name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	syscall.Close(fd)
	_ = f.unlink(name)
	return nil
}

// Still says whether f's name leads to f. One that leads elsewhere is
// os.ErrNotExist, as one that is gone, so that inDayFolder begins again.
func (f Folder) Still() error {
	if at, err := os.Lstat(f.path); err == nil {
		if st, ok := at.Sys().(*syscall.Stat_t); ok && st.Dev == f.is.Dev && st.Ino == f.is.Ino {
			return nil
		}
	}
	return &os.PathError{Op: "lstat", Path: f.path, Err: syscall.ENOENT}
}

// MakeDirectories is makeDirectories for a package outside osutil that
// creates a directory of its own: what it creates gets mode, and what exists
// is left exactly as it is.
func MakeDirectories(path string, mode os.FileMode) error {
	return makeDirectories(path, mode)
}

// UsersDirMode is the mode of a system root's `users` directory, the parent
// of the operators' private roots: group write
// and search so a member creates its own root, the sticky bit so no member
// removes or renames another's, nothing for others. `sudo karvi setup shared`
// makes it in the operators' group beside `shared`; karvi never makes it.
const UsersDirMode os.FileMode = 0o770

// ResolveBaseDir resolves basedir: an explicit basedir or a present
// automatic candidate must
// be a real directory the operator can write to and is accepted whatever
// its owner, group, and mode. The automatic candidates are the operator's
// own root under each system root's `users` directory, named by username
// (/opt/karvi/users/<username>, then /var/lib/karvi/users/<username>),
// then the XDG root (~/.local/share/karvi, the only one karvi makes; the
// legacy ~/karvi left the chain with the karvi line's fresh start). A
// `users` directory the site
// provisioned lets the operator's root be created there at RootMode, as
// the XDG root is created; a `users` directory that is not a real
// directory, is writable by everyone, or cannot be written by the operator
// hard-fails rather than falling through, since the site made it for this
// and a fall-through would split the operator's state across two roots.
// An absent `users` directory is passed by: only the site makes it.
func ResolveBaseDir(raw, home, username string) (string, error) {
	choice, err := chooseBaseDir(raw, home, username)
	if err != nil {
		return "", err
	}
	switch choice.make {
	case makeUsersLeaf:
		if err := makeDirectories(choice.path, RootMode); err != nil {
			return "", errorcodes.Errorf("private_directory_not_writable", "create %s: %w", choice.path, err)
		}
	case makeXDG:
		if err := makeDirectories(choice.path, RootMode); err != nil {
			return "", err
		}
	}
	return writableDirectory(choice.path, "private_directory_not_writable")
}

// BaseDirPath is the private root ResolveBaseDir picks, by the same rule and
// with the same refusals of a `users` directory, without creating anything:
// where the site's `users` exists and the operator's folder does not yet,
// the folder the first activity makes. `config show --explain basedir` names
// it.
func BaseDirPath(raw, home, username string) (string, error) {
	choice, err := chooseBaseDir(raw, home, username)
	if err != nil {
		return "", err
	}
	return filepath.Abs(choice.path)
}

// baseDirChoice is the private root the rule picks and what ResolveBaseDir
// makes when it is absent.
type baseDirChoice struct {
	path string
	make baseDirMake
}

type baseDirMake int

const (
	makeNothing   baseDirMake = iota // explicit, or an operator's folder that exists
	makeUsersLeaf                    // <root>/users/<username> in a users directory the site made
	makeXDG                          // ~/.local/share/karvi
)

// chooseBaseDir is the rule of ResolveBaseDir; it reads the file system and
// changes nothing.
func chooseBaseDir(raw, home, username string) (baseDirChoice, error) {
	if raw != "" && raw != "auto" {
		p, err := ResolvePath(raw, home)
		if err != nil {
			return baseDirChoice{}, err
		}
		return baseDirChoice{path: p}, nil
	}
	if username == "" || username == "." || username == ".." || strings.ContainsRune(username, '/') {
		return baseDirChoice{}, errorcodes.Errorf("operator_identity_unavailable", "the operator's username %q cannot name a private root", username)
	}
	for _, root := range SystemRoots {
		users := filepath.Join(root, "users")
		leaf := filepath.Join(users, username)
		if _, err := os.Lstat(leaf); err == nil {
			return baseDirChoice{path: leaf}, nil
		} else if !os.IsNotExist(err) && !errors.Is(err, syscall.ENOTDIR) {
			// ENOTDIR: users is a file, which the check below names.
			return baseDirChoice{}, err
		}
		fi, err := os.Lstat(users)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return baseDirChoice{}, err
		}
		if err := checkUsersDirectory(users, fi); err != nil {
			return baseDirChoice{}, err
		}
		return baseDirChoice{path: leaf, make: makeUsersLeaf}, nil
	}
	return baseDirChoice{path: filepath.Join(home, ".local/share/karvi"), make: makeXDG}, nil
}

// checkUsersDirectory is the hard check of a present `users` directory
// a real directory, not writable by everyone, and one
// the operator can create a directory in. Each refusal names what the site
// sets right.
func checkUsersDirectory(p string, fi os.FileInfo) error {
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return errorcodes.Errorf("private_directory_not_real", "%s exists and is not a real directory; the site makes it a directory in the operators' group at mode 1770 (sudo karvi setup shared)", p)
	}
	if fi.Mode().Perm()&0o002 != 0 {
		return errorcodes.Errorf("private_directory_not_writable", "%s is writable by everyone (mode %s); the site sets it to 1770 in the operators' group (sudo karvi setup shared)", p, modeString(fi.Mode()))
	}
	if err := syscall.Access(p, 0o3); err != nil { // W_OK|X_OK
		return errorcodes.Errorf("private_directory_not_writable", "%s exists and the operator cannot create a private root in it (mode %s, group %s); the site adds the operator to the group or sets the mode to 1770 (sudo karvi setup shared)", p, modeString(fi.Mode()), groupName(int(fi.Sys().(*syscall.Stat_t).Gid)))
	}
	return nil
}

// EnsureStateTree creates the required subtrees of a state root:
// logs with RootMode, socket and state with PrivateMode, and jobs and
// transcripts with outputMode (output.directory-mode). An
// existing socket or state subtree must be a real directory owned by uid with
// no group or other access; an existing logs, jobs, or transcripts subtree is
// accepted when the operator can write to it. The permissions and group of a
// path that already exists are never changed.
func EnsureStateTree(base string, uid int, outputMode os.FileMode) error {
	sub := func(name string, mode os.FileMode) (string, error) {
		p := filepath.Join(base, name)
		return p, makeDirectories(p, mode)
	}
	if p, err := sub("logs", RootMode); err != nil {
		return err
	} else if _, err := writableDirectory(p, "private_directory_not_writable"); err != nil {
		return err
	}
	for _, name := range []string{"socket", "state"} {
		p, err := sub(name, PrivateMode)
		if err != nil {
			return err
		}
		if _, err := safePrivateDirectory(p, uid, false); err != nil {
			return err
		}
	}
	if p, err := sub("jobs", outputMode); err != nil {
		return err
	} else if _, err := writableDirectory(p, "output_directory_not_writable"); err != nil {
		return err
	}
	if p, err := sub("transcripts", outputMode); err != nil {
		return err
	} else if _, err := writableDirectory(p, "transcript_directory_not_writable"); err != nil {
		return err
	}
	return nil
}

// SharedRoots are the site's shared directories consulted, in order, when
// sharedroot is "auto": the `shared` directory under each of the two
// system roots of private state, so a site that keeps its private roots under
// /opt/karvi/users keeps its shared trees beside them, under
// /opt/karvi/shared. A test points the variable at a directory of its own.
var SharedRoots = []string{"/opt/karvi/shared", "/var/lib/karvi/shared"}

// SystemRoots are the two system roots under which a site
// provisions private roots as users/<username> and keeps its shared directory
// (SharedRoots). A test points the variable at a directory of its own.
var SystemRoots = []string{"/opt/karvi", "/var/lib/karvi"}

// SiteUserRoots lists the private roots a site provisioned under the
// system roots, <root>/users/<username> for every operator present, in the roots'
// order: what a root run of karvi-prune walks in place of its own basedir.
// A root under an operator's home is that
// operator's own and is not listed.
func SiteUserRoots() []string {
	var roots []string
	for _, root := range SystemRoots {
		entries, err := os.ReadDir(filepath.Join(root, "users"))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				roots = append(roots, filepath.Join(root, "users", e.Name()))
			}
		}
	}
	return roots
}

// OperatorPrivateRoots lists every private root of the operator's that
// exists, making nothing: the site's <root>/users/<username> under each
// system root, then the home's ~/.local/share/karvi, every place the
// basedir chain has taken or could take, so a run walks what the
// operator left in one before the site made another (karvi-prune).
func OperatorPrivateRoots(home, username string) []string {
	var candidates []string
	for _, root := range SystemRoots {
		candidates = append(candidates, filepath.Join(root, "users", username))
	}
	candidates = append(candidates, filepath.Join(home, ".local/share/karvi"))
	var roots []string
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			roots = append(roots, p)
		}
	}
	return roots
}

// SharedTrees are the trees a site shares under a shared root, the ones
// `karvi setup shared` creates (14.3): the job tree, the collection
// directory, and the transcript tree.
var SharedTrees = []string{"jobs", "crun", "transcripts"}

// ResolveSharedTree finds the shared tree sub. shared is
// the sharedroot setting: "auto" consults SharedRoots in order, "none"
// consults nothing, and a path consults that root. The first root holding
// sub is the tree when the operator can create files in it (a probe file,
// the activity's real test, after SharedTreeChoice's judgement); one the
// operator cannot write to, or that is not a real directory, is refused
// with code and a message naming the way out (a site made the tree
// so the shift's work is in one place, so an operator outside its group is
// told, not diverted). A root without the tree is passed by, and ok is
// false when no root holds it. key names the setting that overrides the
// default in the message.
func ResolveSharedTree(shared, sub, key, code string) (path string, ok bool, err error) {
	p, ok, err := SharedTreeChoice(shared, sub, key, code)
	if err != nil || !ok {
		return "", false, err
	}
	if err := byName.probeWritable(p); err != nil {
		return "", false, sharedTreeClosed(sub, p, key, code, err.Error())
	}
	return p, true, nil
}

// SharedTreeChoice is ResolveSharedTree's chooser: it reads the file
// system and writes nothing, judging a present tree by judgeDirectory
// (karvi-prune's walk, and the trees' twins).
func SharedTreeChoice(shared, sub, key, code string) (path string, ok bool, err error) {
	var roots []string
	switch shared {
	case "", "auto":
		roots = SharedRoots
	case "none":
		return "", false, nil
	default:
		roots = []string{shared}
	}
	for _, root := range roots {
		p := filepath.Join(root, sub)
		ok, err := SharedTreeAt(p, sub, key, code)
		if err != nil {
			return "", false, err
		}
		if ok {
			return p, true, nil
		}
	}
	return "", false, nil
}

// SharedTreeAt is SharedTreeChoice's judgement of one candidate p, the
// shared sub tree: absent, false and no error; a real directory the
// operator can use (judgeDirectory), true; anything else refused with code,
// naming key as the setting that passes it by. karvi-prune judges the
// shared scoreboards by it as well.
func SharedTreeAt(p, sub, key, code string) (bool, error) {
	fi, err := os.Lstat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, errorcodes.Errorf(code, "the shared %s tree %s: %w", sub, p, err)
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return false, errorcodes.Errorf(code, "the shared %s tree %s exists and is not a real directory; set %s to a private path to pass it by", sub, p, key)
	}
	if _, reason := judgeDirectory(p); reason != "" {
		return false, sharedTreeClosed(sub, p, key, code, reason)
	}
	return true, nil
}

func sharedTreeClosed(sub, p, key, code, why string) error {
	return errorcodes.Errorf(code, "the shared %s tree %s exists and the operator cannot create files in it (%s); join the group that owns it, or set %s to a private path", sub, p, why, key)
}

// ResolveOutputRoot resolves output.root: "auto" is the shared jobs tree
// when a shared root
// holds one, else <basedir>/jobs; an explicit path is that path.
func ResolveOutputRoot(raw, shared, base, home string) (string, error) {
	p, _, err := ResolveOutputTree(raw, shared, base, home)
	return p, err
}

// ResolveOutputTree is ResolveOutputRoot that also says whether the root is
// the shared jobs tree, in whose group every member's job files stand
// (FILES section 4.3).
func ResolveOutputTree(raw, shared, base, home string) (path string, isShared bool, err error) {
	return resolveTreeShared(raw, shared, base, home, "jobs", "output.root", "output_directory_not_writable")
}

// ResolveTranscriptRoot resolves transcript.root: "auto" is the shared
// transcripts tree when a shared root holds one, else <basedir>/transcripts.
func ResolveTranscriptRoot(raw, shared, base, home string) (string, error) {
	return resolveTree(raw, shared, base, home, "transcripts", "transcript.root", "transcript_directory_not_writable")
}

// ResolveCrunDirectory resolves crun.directory: "auto" is the shared crun
// tree when a shared root holds one, else <basedir>/crun.
func ResolveCrunDirectory(raw, shared, base, home string) (string, error) {
	return resolveTree(raw, shared, base, home, "crun", "crun.directory", "crun_directory_not_writable")
}

// resolveTree is the one rule of the three trees: "auto" asks the shared
// root first and falls back under basedir; an explicit path is resolved by
// ResolvePath and refused when making it would make a place setup shared
// makes. It makes nothing: the tree is made where it is used.
func resolveTree(raw, shared, base, home, sub, key, code string) (string, error) {
	p, _, err := resolveTreeShared(raw, shared, base, home, sub, key, code)
	return p, err
}

// resolveTreeShared is resolveTree that also says whether the tree is the
// shared root's.
func resolveTreeShared(raw, shared, base, home, sub, key, code string) (string, bool, error) {
	if raw == "" || raw == "auto" {
		if p, ok, err := ResolveSharedTree(shared, sub, key, code); err != nil {
			return "", false, err
		} else if ok {
			return p, true, nil
		}
		return filepath.Join(base, sub), false, nil
	}
	p, err := explicitPath(raw, home, key)
	return p, false, err
}

// OutputRootPlace, TranscriptRootPlace, and CrunDirectoryPlace are the
// three makers' twins (treePlace), writing nothing.
func OutputRootPlace(raw, shared, base, home string) (string, error) {
	return treePlace(raw, shared, base, home, "jobs", "output.root", "output_directory_not_writable")
}

func TranscriptRootPlace(raw, shared, base, home string) (string, error) {
	return treePlace(raw, shared, base, home, "transcripts", "transcript.root", "transcript_directory_not_writable")
}

func CrunDirectoryPlace(raw, shared, base, home string) (string, error) {
	return treePlace(raw, shared, base, home, "crun", "crun.directory", "crun_directory_not_writable")
}

// treePlace is resolveTree's twin: a shared tree is judged by permissions
// and free inodes (SharedTreeChoice), not by a probe file.
func treePlace(raw, shared, base, home, sub, key, code string) (string, error) {
	if raw == "" || raw == "auto" {
		if p, ok, err := SharedTreeChoice(shared, sub, key, code); err != nil {
			return "", err
		} else if ok {
			return p, nil
		}
		return filepath.Abs(filepath.Join(base, sub))
	}
	return explicitPath(raw, home, key)
}

// DayFolderMode is the mode of a day folder karvi creates under root:
// under a root that carries the setgid bit,
// the root's own permission bits, so every member of the root's group can
// create a job folder in a day folder another member made; elsewhere mode,
// output.directory-mode. Job folders take mode in every tree.
func DayFolderMode(root string, mode os.FileMode) os.FileMode {
	if fi, err := os.Stat(root); err == nil && fi.IsDir() && fi.Mode()&os.ModeSetgid != 0 {
		return fi.Mode().Perm()
	}
	return mode
}

// DayFolderLayout names the day folder of the job tree and the transcript
// tree: `YYMMDD` in the effective timezone (the earlier layout was
// `YYYY-MM-DD`), the first six characters of a job ID, so a job directory reads as one thing:
// jobs/260923/260923-215106-00.
const DayFolderLayout = "060102"

// DayFolder names the day folder of a job or transcript tree: the date of
// accepted in the effective timezone.
func DayFolder(accepted time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	return accepted.In(loc).Format(DayFolderLayout)
}

// IsDayFolder says whether name is a day folder of the job or transcript
// tree: exactly DayFolderLayout, a valid date. It is
// the one matcher beside the one layout, for a walker that reads a tree
// karvi wrote (karvi-prune) and for the mode of a folder karvi makes
// (makeBelow). Any other name, the earlier `YYYY-MM-DD` layout
// included, is not a day folder.
func IsDayFolder(name string) bool {
	_, ok := DayFolderDate(name, time.UTC)
	return ok
}

// DayFolderDate parses a day folder's name as the day it belongs to, at
// midnight in loc, the zone DayFolder named it in (time.Local when nil),
// false when name is not a day folder. A walker compares this date against
// a retention cutoff where a folder holds no record of its own time (an
// empty day folder, a job folder without a summary; 19.4, 19.5).
func DayFolderDate(name string, loc *time.Location) (time.Time, bool) {
	if len(name) != len(DayFolderLayout) {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.Local
	}
	t, err := time.ParseInLocation(DayFolderLayout, name, loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// JobDirectory is <root>/YYMMDD/<id>.
func JobDirectory(root, id string, accepted time.Time, loc *time.Location) string {
	return filepath.Join(root, DayFolder(accepted, loc), id)
}

// EnsureOutputDirectory prepares path, a folder in the job or transcript
// tree whose root is root: missing components are created with mode, an
// existing leaf is accepted when the operator can create files in it, and
// nothing that exists is changed. root and what is above it are the site's,
// a link there followed once; below root (a day folder, a job folder) every
// component must be a real folder, and a link there is refused under code,
// so a link another member of a shared tree plants at a day folder's name
// takes no one's files elsewhere. A path that is root itself is made as the
// root is. code names the not-writable failure
// (output_directory_not_writable or transcript_directory_not_writable).
// A day folder is created with DayFolderMode.
func EnsureOutputDirectory(root, path string, mode os.FileMode, code string) error {
	return HoldOutputDirectory(root, path, mode, code, func(held Folder) error { return held.Writable(code) })
}

// HoldOutputDirectory is EnsureOutputDirectory for a caller that goes on to
// make something in path: work gets it held open, to test (Writable) and to
// work in. Where the folder goes meanwhile, it is made again and work runs again
// (inDayFolder). So does work that a day folder refused while it was opening.
func HoldOutputDirectory(root, path string, mode os.FileMode, code string, work func(held Folder) error) error {
	return inDayFolder(func() (bool, error) {
		held, err := makeBelow(root, path, mode, code)
		if err != nil {
			return false, notMade(path, code, err)
		}
		defer held.Close()
		err = work(held)
		return errors.Is(err, os.ErrPermission) && held.opening(root), err
	})
}

// opening says whether f is a day folder in a group's tree that did not have its
// mode yet (DayFolderMode) when it was held: the umask narrows the one that another
// member makes, until the chmod right after (makeFolder).
func (f Folder) opening(root string) bool {
	open := DayFolderMode(root, 0)
	return open != 0 && f.is.Mode&0o777 != uint32(open) && IsDayFolder(filepath.Base(f.path))
}

// notMade is err, which kept the folder at path from being made, under code
// where a file or a permission is in the way.
func notMade(path, code string, err error) error {
	if pe, ok := err.(*os.PathError); ok && pe.Err == syscall.ENOTDIR {
		return errorcodes.Errorf(code, "%s exists and is not a folder", pe.Path)
	}
	if os.IsPermission(err) {
		return errorcodes.Errorf(code, "cannot create %s: %w", path, err)
	}
	return err
}

// MakeFolder is EnsureOutputDirectory for the folder name in f, which comes
// back held open, the caller's to close.
func (f Folder) MakeFolder(name string, mode os.FileMode, code string) (Folder, error) {
	held, err := f.makeFolder(name, mode, code)
	if err != nil {
		return Folder{}, notMade(filepath.Join(f.path, name), code, err)
	}
	if err := held.Writable(code); err != nil {
		held.Close()
		return Folder{}, err
	}
	return held, nil
}

// makeBelow is makeDirectories for path below root, held open: root and what
// is above it are made as mkdirs makes them, and each component below root is
// made in the one before it (makeFolder), a day folder with DayFolderMode. A
// path that is not below root is made as makeDirectories makes it.
func makeBelow(root, path string, mode os.FileMode, code string) (Folder, error) {
	if err := CheckSetupPlaces(path, ""); err != nil {
		return Folder{}, err
	}
	rel, err := filepath.Rel(root, path)
	if root == "" || err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		made, err := mkdirs(path, mode)
		if err != nil {
			return Folder{}, err
		}
		held, err := realDirectory(path)
		held.made = made
		return held, err
	}
	if _, err := mkdirs(root, mode); err != nil {
		return Folder{}, err
	}
	// The root is the site's: a link there is followed.
	held, err := byName.hold(root, 0)
	if err != nil {
		return Folder{}, err
	}
	for _, name := range strings.Split(rel, string(filepath.Separator)) {
		as := mode
		if IsDayFolder(name) {
			as = DayFolderMode(root, mode)
		}
		next, err := held.makeFolder(name, as, code)
		if err != nil && IsDayFolder(filepath.Base(held.path)) {
			held.Leave()
		}
		held.Close()
		if err != nil {
			return Folder{}, err
		}
		held = next
	}
	return held, nil
}

// makeFolder holds the folder name in f open, made with mode where there is
// none. It must be a real folder: a link there is refused under code.
func (f Folder) makeFolder(name string, mode os.FileMode, code string) (Folder, error) {
	// mkdir before the look: it waits for a removal to end, where a look can
	// find the folder that is going at every try.
	made := f.mkdir(name, mode)
	if made == nil {
		var others bool
		if others, made = f.chmodKeepingSetgid(name, mode); others {
			made = os.ErrExist // another member's, made since
		}
	}
	// The look tells a link from a file.
	var at unix.Stat_t
	err := f.call("lstat", name, func() error { return unix.Fstatat(f.fd, name, &at, unix.AT_SYMLINK_NOFOLLOW) })
	if err == nil && at.Mode&unix.S_IFMT == unix.S_IFLNK {
		return Folder{}, errorcodes.Errorf(code, "%s is a link, not a folder", filepath.Join(f.path, name))
	}
	if made != nil && !os.IsExist(made) && (err == nil || os.IsNotExist(err)) {
		err = made
	}
	if err != nil {
		return Folder{}, err
	}
	held, err := f.hold(name, unix.O_NOFOLLOW)
	held.made = made == nil
	return held, err
}

// Leave removes f, where the call that holds it made it, while f is empty and its
// name still leads to it: a refused run or login leaves no trace (ReleaseJobID).
func (f Folder) Leave() {
	if f.made && f.Still() == nil {
		_ = byName.rmdir(f.path)
	}
}

// CreateExclusive creates the file name in f, a folder of the job or transcript
// tree: exclusively, without following a symbolic link at name, with
// OutputFileMode applied explicitly so the umask cannot narrow it. flags adds
// to O_WRONLY (for example os.O_APPEND).
func (f Folder) CreateExclusive(name string, flags int) (*os.File, error) {
	file, err := f.OpenFile(name, unix.O_CREAT|unix.O_EXCL|unix.O_WRONLY|flags, OutputFileMode)
	if err != nil {
		return nil, err
	}
	if err := file.Chmod(OutputFileMode); err != nil {
		file.Close()
		_ = f.unlink(name)
		return nil, err
	}
	return file, nil
}

// ResolveScratch resolves tempdir, the scratch directory of the askpass
// socket and the system transport's ssh configuration, and makes it:
// "auto" is the chain <ScratchRoot>/<username> (when the scratch root
// exists), <basedir>/tmp, /tmp/karvi-<uid>, /var/tmp/karvi-<uid>, the
// first the chain's maker accepts, a present one only when it is uid's
// with no group or other access; an explicit path replaces the chain and
// is taken whatever its owner and mode. A candidate longer than
// MaxScratchDir is passed by, and an explicit path longer is
// tempdir_too_long. The output spool never lives here (ResolveSpoolDir).
func ResolveScratch(raw, base, home, username string, uid int) (string, error) {
	c, err := scratchChain(raw, base, home, username, uid)
	if err != nil {
		return "", err
	}
	return c.make()
}

// ScratchPlace is ResolveScratch's twin: where it would resolve, and the
// candidates passed by, creating nothing.
func ScratchPlace(raw, base, home, username string, uid int) (Place, error) {
	c, err := scratchChain(raw, base, home, username, uid)
	if err != nil {
		return Place{}, err
	}
	return c.place()
}

func scratchChain(raw, base, home, username string, uid int) (chain, error) {
	const code, message = "scratch_directory_unavailable", "no writable scratch directory"
	if raw != "" && raw != "auto" {
		c, err := explicitChain(raw, home, "tempdir", code, message)
		if err != nil {
			return chain{}, err
		}
		if p := c.candidates[0]; len(p) > MaxScratchDir {
			return chain{}, errorcodes.Errorf("tempdir_too_long", "the scratch directory %s is %d bytes; an askpass socket's path must fit 107 bytes with its name of up to %d, so the directory may be at most %d bytes; set tempdir to a shorter directory", p, len(p), 107-1-MaxScratchDir, MaxScratchDir)
		}
		return c, nil
	}
	own := fmt.Sprintf("karvi-%d", uid)
	var candidates []string
	if scratchRootPresent() {
		candidates = append(candidates, filepath.Join(ScratchRoot, username))
	}
	candidates = append(candidates, filepath.Join(base, "tmp"), filepath.Join("/tmp", own), filepath.Join("/var/tmp", own))
	return chain{candidates: candidates, maxLength: MaxScratchDir, private: true, uid: uid, code: code, message: message}, nil
}

// ScratchRoot is the site's scratch root on tmpfs, made in the operators'
// group by sudo karvi setup shared and, at every boot, by the tmpfiles rule
// it writes. An operator's process never creates it, since the operator
// who did would close it to every other: each makes only its own folder
// inside it, and on a host without it the chains move on to their private
// candidates. A test points the variable at a directory of its own
// (osutiltest.Isolate).
var ScratchRoot = "/dev/shm/karvi"

// scratchRootPresent says whether ScratchRoot is a directory.
func scratchRootPresent() bool {
	fi, err := os.Stat(ScratchRoot)
	return err == nil && fi.IsDir()
}

// ControlPathRoot resolves ssh.control-path-root and makes it: "auto" is
// <ScratchRoot>/<username>/sockets when the scratch root exists and the
// folder is the operator's private one or can be made, else
// <basedir>/socket/ssh; an explicit path replaces both (ResolvePath).
func ControlPathRoot(raw, base, home, username string, uid int) (string, error) {
	if raw != "" && raw != "auto" {
		p, err := explicitPath(raw, home, "ssh.control-path-root")
		if err != nil {
			return "", err
		}
		return safePrivateDirectory(p, uid, true)
	}
	if p, ok := scratchSockets(username, uid); ok && p.Reason == "" {
		if got, err := safePrivateDirectory(p.Path, uid, true); err == nil {
			return got, nil
		}
	}
	return safePrivateDirectory(filepath.Join(base, "socket", "ssh"), uid, true)
}

// scratchSockets is the control sockets' first candidate, the operator's
// folder in the scratch root, with the reason it is passed by (empty when
// it is taken); ok is false where the scratch root is absent or the folder
// is absent and cannot be made, a candidate not listed.
func scratchSockets(username string, uid int) (Passed, bool) {
	if !scratchRootPresent() {
		return Passed{}, false
	}
	p := filepath.Join(ScratchRoot, username, "sockets")
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return Passed{Path: p}, makeableReason(p) == ""
	}
	reason, _ := privateDirectoryProblem(p, uid)
	return Passed{Path: p, Reason: reason}, true
}

// The daemon's sockets. The daemon binds two path sockets in
// daemon.sockets: its envelope socket and, beside it, the credential
// channel's, each path within 107 bytes (sun_path's 108 less its
// terminating NUL). Beside them is its lifetime lock, a regular file.
const (
	DaemonSocketName     = "d.sock"
	CredentialSocketName = "c.sock"
	DaemonLockName       = "d.lock"
)

// MaxDaemonSocketDir is the longest socket directory both of the daemon's
// sockets fit under: 107 bytes less the separator and the longer name.
const MaxDaemonSocketDir = 107 - 1 - max(len(DaemonSocketName), len(CredentialSocketName))

// DaemonSockets is daemon.sockets' directory: "auto" is <basedir>/socket;
// anything else is resolved by ResolvePath, and refused when making it
// would make a place setup shared makes. A directory longer than
// MaxDaemonSocketDir is daemon_socket_too_long, naming under auto the
// basedir that makes it so.
func DaemonSockets(raw, base, home string) (string, error) {
	dir := filepath.Join(base, "socket")
	remedy := fmt.Sprintf("daemon.sockets is auto, <basedir>/socket: set basedir to a directory of at most %d bytes, or daemon.sockets to a shorter directory", MaxDaemonSocketDir-len("/socket"))
	if raw != "" && raw != "auto" {
		p, err := ResolvePath(raw, home)
		if err != nil {
			return "", err
		}
		if err := CheckSetupPlaces(p, "daemon.sockets"); err != nil {
			return "", err
		}
		dir, remedy = p, "set daemon.sockets to a shorter directory"
	}
	if len(dir) > MaxDaemonSocketDir {
		return "", errorcodes.Errorf("daemon_socket_too_long", "the daemon's socket directory %s is %d bytes; the daemon binds %s and %s there, each path within 107 bytes, so the directory may be at most %d bytes; %s", dir, len(dir), DaemonSocketName, CredentialSocketName, MaxDaemonSocketDir, remedy)
	}
	return dir, nil
}

// EnsureCollectionDirectory prepares a crun's collection directory once,
// before any device is contacted: missing,
// it is created with mode (crun.directory-mode); present, it must be a
// directory the operator can create files in, left exactly as it is in
// mode, group, and setgid bit; and one with the sticky bit that the
// operator does not own is refused, since the kernel would refuse every
// rename over another operator's file one device at a time. The message
// names the shape a shared directory needs where the shape is the remedy: a
// present directory the operator may not create files in, and the sticky
// case; any other cause is named alone.
func EnsureCollectionDirectory(path string, mode os.FileMode) error {
	const code = "crun_directory_not_writable"
	if err := EnsureOutputDirectory(path, path, mode, code); err != nil {
		msg := strings.TrimPrefix(err.Error(), code+": ")
		if fi, serr := os.Lstat(path); serr == nil && fi.IsDir() && errors.Is(err, os.ErrPermission) {
			return errorcodes.Errorf(code, "%s; %s", msg, collectionDirectoryShape)
		}
		return errorcodes.Errorf(code, "%s", msg)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return errorcodes.Errorf(code, "stat %s: %v", path, err)
	}
	if fi.Mode()&os.ModeSticky != 0 {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
			return errorcodes.Errorf(code, "%s has the sticky bit and is owned by uid %d, not %d: a collection file another operator wrote could not be replaced; %s", path, st.Uid, os.Geteuid(), collectionDirectoryShape)
		}
	}
	return nil
}

const collectionDirectoryShape = "a shared collection directory needs mode 2770 or 2775 (group write and search, setgid, no sticky bit)"

// ResolveSpoolDir resolves spooldir, the directory of the output spools,
// and makes it: a spool is a file of one in-flight
// command's recorded bytes past output.spool-threshold-bytes, infrequent and
// possibly large, and must cost disk, never memory. It is therefore not the
// scratch directory: tempdir's auto chain prefers /dev/shm, a tmpfs, by
// design (small, fast, cleared at every reboot), and the two
// keys stay separate so that a site that wants both on one volume says so
// with explicit paths. "auto" tries /tmp/karvi-<uid>, then
// /var/tmp/karvi-<uid>, each made 0700 for uid, a present one passed by
// unless it is uid's with no group or other access, a real directory and
// not a link, probed with one file as the scratch chain probes
// (chain.make); an explicit path (ResolvePath) replaces the list, taken
// whatever its owner and mode. No candidate writable is
// spool_directory_unavailable naming what was tried, reported at the job's
// admission before any device is contacted.
func ResolveSpoolDir(raw, home string, uid int) (string, error) {
	c, err := spoolChain(raw, home, uid)
	if err != nil {
		return "", err
	}
	return c.make()
}

// SpoolPlace is ResolveSpoolDir's twin, creating nothing.
func SpoolPlace(raw, home string, uid int) (Place, error) {
	c, err := spoolChain(raw, home, uid)
	if err != nil {
		return Place{}, err
	}
	return c.place()
}

func spoolChain(raw, home string, uid int) (chain, error) {
	const code, message = "spool_directory_unavailable", "no writable spool directory"
	if raw != "" && raw != "auto" {
		return explicitChain(raw, home, "spooldir", code, message)
	}
	own := fmt.Sprintf("karvi-%d", uid)
	candidates := make([]string, 0, len(SpoolRoots))
	for _, root := range SpoolRoots {
		candidates = append(candidates, filepath.Join(root, own))
	}
	return chain{candidates: candidates, private: true, uid: uid, code: code, message: message}, nil
}

// SpoolRoots are the parents of spooldir's auto chain, /tmp then /var/tmp,
// each holding karvi-<uid>. A test points the
// variable at a directory of its own (osutiltest.Isolate), since the chain
// is a place of the host's, shared with the operator's real daemon.
var SpoolRoots = []string{"/tmp", "/var/tmp"}
