// Package capacity coordinates credential-free server and per-device leases.
// The on-disk ledger is protected by flock and reaps only verifiably dead
// process identities.
package capacity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

type Manager struct {
	Root, JobID      string
	ServerLimit      int
	PollMin, PollMax time.Duration
	// dirMode and fileMode are what the ledger creates under Root
	// (ledgerModes).
	dirMode, fileMode os.FileMode
}
type Lease struct {
	manager                        *Manager
	serverID, deviceID, devicePath string
	once                           bool
}
type entry struct {
	ID, JobID, BootID, Start string
	PID                      int
	Created                  time.Time
}

// New resolves the ledger's root (sessions.shared-capacity-root, raw; home
// the operator's, base the private root) and prepares it: under "auto"
// the scratch root's capacity folder where the scratch root exists, passed
// by with one warning when this operator cannot lease in it, its
// filesystem's free inodes among the tests; else, or then, the private
// <basedir>/state/capacity, as Place takes it. An explicit path is used or
// refused. The warning, and an explicit path's refusal, carry
// capacity_root_unusable.
func New(raw, home, base, jobID string, limit int, warn func(string)) (*Manager, error) {
	if limit < 1 {
		limit = 32
	}
	f, err := Choice(raw, home, base)
	if err != nil {
		return nil, err
	}
	m := &Manager{Root: f.Path, JobID: jobID, ServerLimit: limit, PollMin: 50 * time.Millisecond, PollMax: 250 * time.Millisecond}
	if f.Path != "" {
		err := m.ensureRoot(true)
		if err == nil {
			return m, nil
		}
		err = errorcodes.Ensure(err, "capacity_root_unusable")
		if f.Fallback == "" {
			return nil, err
		}
		if warn != nil {
			warn(fmt.Sprintf("shared capacity root unavailable (%v); using private fallback %s", err, f.Fallback))
		}
	}
	m.Root = f.Fallback
	if err := m.ensureRoot(false); err != nil {
		return nil, err
	}
	return m, nil
}

// Choice is the ledger's chain (osutil.ScratchFolderChoice): the scratch
// root's capacity folder, then the private one, or an explicit path.
func Choice(raw, home, base string) (osutil.ScratchFolder, error) {
	return osutil.ScratchFolderChoice(raw, home, "sessions.shared-capacity-root", "capacity", base)
}

// Place is New's twin, creating nothing and taking no lock: a link at the
// root, the site's, is followed as ensureRoot follows it, and a present
// root is judged, on what such a link points to, by the file system's
// rule and by the ledger's own (rootReason): the sticky bit on another
// operator's root, a devices folder closed to the operator, a server lock
// New could not open, and a server ledger New could not read or decode.
func Place(raw, home, base string) (osutil.Place, error) {
	f, err := Choice(raw, home, base)
	if err != nil {
		return osutil.Place{}, err
	}
	f.FollowLink = true
	return f.Place(rootReason, "capacity_root_unusable")
}

// rootReason is the ledger's own judgement of a present root, through a
// link at it as ensureRoot follows one, the reason it is passed by in
// ensureRoot's terms, "" when it passes. The server lock is judged as
// openLock would find it, by Lstat and access(2), and is not opened. The
// server ledger is judged by Lstat and access(2), the reason naming what
// stands there, then read and decoded as ensureRoot reads it
// (loadEntries), without the lock: withLedger replaces the file by a
// rename, so a read sees a whole one. Nothing is made.
func rootReason(root string) string {
	fi, err := os.Stat(root)
	if err != nil {
		return err.Error()
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && fi.Mode()&os.ModeSticky != 0 && int(st.Uid) != os.Geteuid() {
		return fmt.Sprintf("the sticky bit, owned by uid %d: a ledger another operator wrote could not be replaced", st.Uid)
	}
	devices := filepath.Join(root, "devices")
	if fi, err := os.Lstat(devices); err == nil {
		if fault := notFolder(fi); fault != "" {
			return devices + " " + fault
		}
		// ensureDir sets the operator's own devices folder right.
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() && syscall.Access(devices, 0o3) != nil { // W_OK|X_OK
			return devices + " not writable by the operator"
		}
	}
	// openLock opens the lock for reading and writing, never through a
	// link; the open fails on a folder (EISDIR) and a socket (ENXIO), and
	// a FIFO opens and locks.
	lock := filepath.Join(root, "server.lock")
	if fi, err := os.Lstat(lock); err == nil {
		switch {
		case fi.Mode()&os.ModeSymlink != 0:
			return lock + " is a link, not a file"
		case fi.IsDir() || fi.Mode()&os.ModeSocket != 0:
			return lock + " exists and is not a file"
		case syscall.Access(lock, 0o6) != nil: // R_OK|W_OK
			return lock + " closed to the operator"
		}
	}
	// loadEntries reads the ledger by osutil.ReadRegularFile.
	ledger := filepath.Join(root, "server.json")
	if fi, err := os.Lstat(ledger); err == nil {
		switch {
		case fi.Mode()&os.ModeSymlink != 0:
			return ledger + " is a link, not a file"
		case !fi.Mode().IsRegular():
			return ledger + " exists and is not a file"
		case fi.Size() > maxLedgerBytes:
			return fmt.Sprintf("%s is %d bytes, more than the %d allowed", ledger, fi.Size(), maxLedgerBytes)
		case syscall.Access(ledger, 0o4) != nil: // R_OK
			return ledger + " not readable by the operator"
		}
		if _, err := loadEntries(filepath.Join(root, "server")); err != nil {
			return errorcodes.Text(err)
		}
	}
	return ""
}

// ensureRoot prepares m.Root and takes its modes: the root is made only in
// a parent that exists (osutil.MakeSharedDirectory), its devices
// directory is made, and the root must be one this operator can lease in,
// so a shared root that is present but closed to the operator is said once
// here and the fallback taken, not met by every device's admission. Under
// the sticky bit a ledger another operator wrote could not be replaced.
// judgeInodes, for the scratch root's folder or an explicit root, also
// needs free inodes on the root's filesystem, where every lease makes a
// temporary file, as Place judges it; the private fallback is taken
// without that judgement, as Place takes it.
func (m *Manager) ensureRoot(judgeInodes bool) error {
	if m.Root == "" {
		return errorcodes.Errorf("capacity_root_blank", "capacity root is blank")
	}
	if err := osutil.MakeSharedDirectory(m.Root, 0o700); err != nil {
		return err
	}
	m.dirMode, m.fileMode = ledgerModes(m.Root)
	fi, err := os.Stat(m.Root)
	if err != nil {
		return err
	}
	if err := syscall.Access(m.Root, 0o3); err != nil { // W_OK|X_OK
		return errorcodes.Errorf("capacity_root_unusable", "%s: %v; %s", m.Root, err, sharedRootShape)
	}
	if judgeInodes && osutil.NoFreeInodes(m.Root) {
		return errorcodes.Errorf("capacity_root_unusable", "%s: no free inodes", m.Root)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && fi.Mode()&os.ModeSticky != 0 && int(st.Uid) != os.Geteuid() {
		return errorcodes.Errorf("capacity_root_unusable", "%s has the sticky bit and is owned by uid %d, not %d: a ledger another operator wrote could not be replaced; %s", m.Root, st.Uid, os.Geteuid(), sharedRootShape)
	}
	devices := filepath.Join(m.Root, "devices")
	if err := m.ensureDir(devices); err != nil {
		return rootUnusable(err)
	}
	if err := syscall.Access(devices, 0o3); err != nil { // W_OK|X_OK
		return errorcodes.Errorf("capacity_root_unusable", "%s: %v; %s", devices, err, sharedRootShape)
	}
	if _, err := m.readLedger(filepath.Join(m.Root, "server")); err != nil {
		return rootUnusable(err)
	}
	return nil
}

const sharedRootShape = "a shared capacity root needs mode 2770 in the operators' group (group write and search, setgid, no sticky bit), as sudo karvi setup shared makes it"

// rootUnusable is err under capacity_root_unusable with the shape a shared
// root needs. A refusal coded so already, a link at a name of the ledger's
// (linkRefusal), keeps its own remedy; a server ledger that does not
// decode (capacity_ledger_malformed) gives its text alone, under the one
// code, since no mode would set it right.
func rootUnusable(err error) error {
	switch errorcodes.Of(err) {
	case "capacity_root_unusable":
		return err
	case "capacity_ledger_malformed":
		return errorcodes.Errorf("capacity_root_unusable", "%s", errorcodes.Text(err))
	}
	return errorcodes.Errorf("capacity_root_unusable", "%v; %s", err, sharedRootShape)
}

// linkRefusal refuses a link at path, a name the ledger makes and never
// follows (what is "file" for a lock, "folder" for devices): the link
// named and its removal, after which the ledger makes the name itself.
func linkRefusal(path, what string) error {
	return errorcodes.Errorf("capacity_root_unusable", "%s is a link, not a %s; remove it", path, what)
}

// ledgerModes are the modes of what the ledger creates under root: under a
// root carrying the setgid bit, the group-shared root, the root's own
// permission bits for a directory and the same without search for a file,
// so that every member of the group takes and releases leases in a ledger
// another member made (2770 gives 0660); elsewhere 0700 and 0600, one
// operator's.
func ledgerModes(root string) (dir, file os.FileMode) {
	if fi, err := os.Stat(root); err == nil && fi.IsDir() && fi.Mode()&os.ModeSetgid != 0 {
		perm := fi.Mode().Perm()
		return os.ModeSetgid | perm, perm &^ 0o111
	}
	return 0o700, 0o600
}

// ensureDir makes a folder of the ledger at dirMode, explicitly so the
// umask cannot narrow it. One that exists is set to dirMode when this
// operator owns it at other permission bits, as openLock sets a lock file;
// another member's is left as it is. Every member writes in a shared root,
// so a folder below it (devices) must be a real one: a link at its name,
// dangling or not, is refused, as is anything else that is not a folder,
// and its mode is set through a descriptor opened without following a
// link. The root is the site's, a link there followed, and its mode set by
// name.
func (m *Manager) ensureDir(dir string) error {
	err := os.Mkdir(dir, m.dirMode.Perm())
	if err != nil && !os.IsExist(err) {
		return err
	}
	made := err == nil
	root := filepath.Clean(dir) == filepath.Clean(m.Root)
	stat := os.Lstat
	if root {
		stat = os.Stat
	}
	fi, err := stat(dir)
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return linkRefusal(dir, "folder")
	}
	if fault := notFolder(fi); fault != "" {
		return fmt.Errorf("%s %s", dir, fault)
	}
	if !made && !ownedAtOtherMode(fi, m.dirMode) {
		return nil
	}
	if root {
		return os.Chmod(dir, m.dirMode)
	}
	d, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer d.Close()
	if made {
		return d.Chmod(m.dirMode)
	}
	return ownMode(d, m.dirMode)
}

// notFolder is why fi, read without following a link, is not a folder of
// the ledger, "" when it is one.
func notFolder(fi os.FileInfo) string {
	switch {
	case fi.Mode()&os.ModeSymlink != 0:
		return "is a link, not a folder"
	case !fi.IsDir():
		return "exists and is not a folder"
	}
	return ""
}

// openLock opens a ledger's lock file, created at fileMode when missing,
// never through a link: every member writes in a shared ledger's folders,
// so a link at the name, dangling or not, is refused (the open's ELOOP,
// linkRefusal) and nothing is opened or made where it points. A file this
// operator owns at another mode (made under the umask) is set to fileMode
// through the descriptor; another member's is left as it is.
func (m *Manager) openLock(path string) (*os.File, error) {
	name := path + ".lock"
	if _, err := os.Lstat(name); os.IsNotExist(err) {
		m.placeLock(name)
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, m.fileMode)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			if fi, lerr := os.Lstat(name); lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
				return nil, linkRefusal(name, "file")
			}
		}
		return nil, err
	}
	if err := ownMode(f, m.fileMode); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// placeLock makes the lock file name with fileMode before it has that name, so
// that no other member meets one that the umask has closed. A hard link never
// replaces what is there. Where the file system has no hard links, openLock makes
// the file.
func (m *Manager) placeLock(name string) {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".ledger-")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if tmp.Chmod(m.fileMode) == nil {
		_ = link(tmp.Name(), name)
	}
}

// link is os.Link; a test sets it to act as a file system with no hard links.
var link = os.Link

// ownMode sets mode on f, through its descriptor, when this process owns
// it at other permission bits.
func ownMode(f *os.File, mode os.FileMode) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if ownedAtOtherMode(fi, mode) {
		return f.Chmod(mode)
	}
	return nil
}

// ownedAtOtherMode is whether this process owns fi and its permission bits
// differ from mode's.
func ownedAtOtherMode(fi os.FileInfo, mode os.FileMode) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid() && fi.Mode().Perm() != mode.Perm()
}

func (m *Manager) Acquire(ctx context.Context, device string, cap int) (*Lease, error) {
	if cap < 1 {
		cap = 1
	}
	deviceSum := sha256.Sum256([]byte(device))
	devicePath := filepath.Join(m.Root, "devices", hex.EncodeToString(deviceSum[:]))
	for {
		serverID, ok, err := m.try(filepath.Join(m.Root, "server"), m.ServerLimit)
		if err != nil {
			return nil, err
		}
		if !ok {
			if err := m.wait(ctx); err != nil {
				return nil, err
			}
			continue
		}
		deviceID, dok, err := m.try(devicePath, cap)
		if err != nil {
			_ = m.release(filepath.Join(m.Root, "server"), serverID)
			return nil, err
		}
		if dok {
			return &Lease{manager: m, serverID: serverID, deviceID: deviceID, devicePath: devicePath}, nil
		}
		_ = m.release(filepath.Join(m.Root, "server"), serverID)
		if err := m.wait(ctx); err != nil {
			return nil, err
		}
	}
}
func (m *Manager) wait(ctx context.Context) error {
	d := m.PollMin
	if d <= 0 {
		d = 50 * time.Millisecond
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
func (m *Manager) try(path string, limit int) (string, bool, error) {
	var id string
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return "", false, err
	}
	id = hex.EncodeToString(raw)
	ok := false
	err := m.withLedger(path, func(entries []entry) ([]entry, error) {
		entries = reap(entries)
		if len(entries) >= limit {
			return entries, nil
		}
		entries = append(entries, entry{ID: id, JobID: m.JobID, BootID: osutil.BootID(), PID: os.Getpid(), Start: osutil.ProcessStartIdentity(os.Getpid()), Created: time.Now()})
		ok = true
		return entries, nil
	})
	return id, ok, err
}
func (l *Lease) Release() error {
	if l == nil || l.once {
		return nil
	}
	l.once = true
	e1 := l.manager.release(l.devicePath, l.deviceID)
	e2 := l.manager.release(filepath.Join(l.manager.Root, "server"), l.serverID)
	if e1 != nil {
		return e1
	}
	return e2
}
func (m *Manager) release(path, id string) error {
	return m.withLedger(path, func(entries []entry) ([]entry, error) {
		out := entries[:0]
		for _, e := range entries {
			if e.ID != id {
				out = append(out, e)
			}
		}
		return out, nil
	})
}
func reap(entries []entry) []entry {
	boot := osutil.BootID()
	out := entries[:0]
	for _, e := range entries {
		if e.BootID == boot && osutil.ProcessAlive(e.PID, e.Start) {
			out = append(out, e)
		}
	}
	return out
}
func (m *Manager) withLedger(path string, fn func([]entry) ([]entry, error)) error {
	if err := m.ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	lock, err := m.openLock(path)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	entries, err := loadEntries(path)
	if err != nil {
		return err
	}
	next, err := fn(entries)
	if err != nil {
		return err
	}
	// Indented like every .json file karvi writes; the ledger is small, and
	// its cost is the rename and the lock.
	data, err := json.MarshalIndent(next, "", osutil.JSONIndent)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".ledger-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(m.fileMode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path+".json")
}

// Assessment is a read-only view of the ledgers:
// the server limit and its live entries, and each asked device's cap and
// live entries. Nothing is appended and no lease is taken.
type Assessment struct {
	ServerLimit int
	ServerInUse int
	Devices     map[string]DeviceAssessment
}

// DeviceAssessment is one device ledger's cap and live entries.
type DeviceAssessment struct {
	Cap   int
	InUse int
}

// Assess reads the server ledger and the ledger of every device in caps
// under a shared lock with the reaper applied.
func (m *Manager) Assess(caps map[string]int) (Assessment, error) {
	a := Assessment{ServerLimit: m.ServerLimit, Devices: map[string]DeviceAssessment{}}
	n, err := m.readLedger(filepath.Join(m.Root, "server"))
	if err != nil {
		return a, err
	}
	a.ServerInUse = n
	for device, cap := range caps {
		if cap < 1 {
			cap = 1
		}
		deviceSum := sha256.Sum256([]byte(device))
		n, err := m.readLedger(filepath.Join(m.Root, "devices", hex.EncodeToString(deviceSum[:])))
		if err != nil {
			return a, err
		}
		a.Devices[device] = DeviceAssessment{Cap: cap, InUse: n}
	}
	return a, nil
}

// readLedger counts a ledger's live entries without writing it; a ledger
// whose folder is absent has none. A link at the lock's name is openLock's
// error, never an absent ledger.
func (m *Manager) readLedger(path string) (int, error) {
	lock, err := m.openLock(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_SH); err != nil {
		return 0, err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	entries, err := loadEntries(path)
	if err != nil {
		return 0, err
	}
	return len(reap(entries)), nil
}

// maxLedgerBytes bounds a ledger file read. A ledger holds one entry per
// lease, under 250 bytes, and the server's at most
// dispatch.server-max-inflight's ceiling of 4096, under 1 MiB; a larger
// file is not one karvi wrote and is not read.
const maxLedgerBytes = 16 << 20

// loadEntries reads a ledger's entries; a missing or empty file has none.
// A file that cannot be read is an error, never an empty ledger: the
// write that follows would replace another operator's leases. The file is
// read by osutil.ReadRegularFile, at most maxLedgerBytes: a link, a FIFO,
// or anything else at the name is such an error, never followed or waited
// on, since every member writes in a shared ledger's folders.
func loadEntries(path string) ([]entry, error) {
	entries := []entry{}
	name := path + ".json"
	b, err := osutil.ReadRegularFile(name, maxLedgerBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return entries, nil
	}
	if err != nil {
		if !errors.As(err, new(*fs.PathError)) {
			// The open's and the read's errors name the file; the
			// helper's own do not.
			err = fmt.Errorf("%s: %w", name, err)
		}
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &entries); err != nil {
			return nil, errorcodes.Errorf("capacity_ledger_malformed", "%s: %w", name, err)
		}
	}
	return entries, nil
}
