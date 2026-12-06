package hostkey

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Change is a key Apply added to the store or removed from it.
type Change struct{ Type, Fingerprint string }

// Update is one device's change: Host and Port name it as Identity does,
// Presented are the keys it presented (every one read), and Replace says
// --replace (false: --enroll).
type Update struct {
	Host      string
	Port      int
	Presented []Presented
	Replace   bool
}

// Outcome is what Apply did for one update: the keys added and removed (in
// file order, then in presented order), or Err, coded, when it refused the
// device and left its lines as they were.
type Outcome struct {
	Added, Removed []Change
	Err            error
}

// The file system calls of the store's rewrite, which tests replace to make
// one fail.
var (
	linkFile   = os.Link
	renameFile = os.Rename
	syncDir    = syncDirectory
)

// maxRedo bounds how many times Apply reads the store again when it moved
// during the rewrite.
const maxRedo = 3

// maxKeyWire bounds a presented key's wire encoding. The largest real keys,
// ML-DSA-87 and 16384-bit RSA, are under 3 KiB.
const maxKeyWire = 16 << 10

// fileLine is one line of the store: raw its bytes, newline included;
// number its line number in the store as read, a line Apply added numbered
// after the last; changed says an update of this call edited or added it.
type fileLine struct {
	raw     []byte
	number  int
	changed bool
}

// Apply makes every update in one rewrite of p.KnownHostsFile under its
// lock, and returns one Outcome per update in their order. err, coded, is a
// store that could not be made, read, or written: then nothing changed.
//
// The store is made as accept-new makes it, whatever p.Mode is. The updates
// are made in order, each on the store as the ones before it left it. A
// device's lines are those storeKeys reads for Identity(Host, Port); a name
// a store line would misread refuses the device (CheckIdentity). An update
// may present no key. Under both options, a presented key that a matching
// @revoked line marks refuses the device (host_key_revoked). --enroll adds
// each presented key not stored, and refuses a presented type stored with
// another key (host_key_changed). --replace edits every plain line of the
// device, whether it names the device alone, beside other names, or
// hashed: the presented key of the line's type takes the old key's place
// (only the base64 changes, as sed s/OLD/NEW/), a line of a type not
// presented goes, and a presented key no line holds is added. A line it
// would change that holds a pattern or a negation, or that names the
// device only as a pattern, refuses the device (host_key_line_pattern); so
// does a line an earlier update of this call changed or added
// (host_key_line_conflict). Every other line stays byte for byte. With no
// change, nothing is written.
//
// OpenSSH appends to the store without karvi's lock. Just before the
// rename, a store that moved since the read is read again and every update
// made again, at most maxRedo times; then host_key_enrollment_write_failed.
// An append between that check and the rename still lands only in .old.
func Apply(p Policy, updates []Update) ([]Outcome, error) {
	if len(updates) == 0 {
		return nil, nil
	}
	file := p.KnownHostsFile
	if err := ensureTrustFile(file); err != nil {
		return nil, err
	}
	// Open for writing too: on NFS, Linux emulates flock with fcntl locks,
	// which need it.
	f, err := openLocked(file, "", os.O_RDWR|syscall.O_NOFOLLOW)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	for redo := 0; ; redo++ {
		read, previous, lines, err := readLocked(f, file)
		if err != nil {
			return nil, err
		}
		outcomes := make([]Outcome, len(updates))
		changed := false
		last := len(lines)
		for i, u := range updates {
			lines, outcomes[i] = applyUpdate(p, lines, u)
			changed = changed || len(outcomes[i].Added)+len(outcomes[i].Removed) > 0
			for j := range lines {
				if lines[j].number == 0 {
					last++
					lines[j].number = last
				}
			}
		}
		if !changed {
			return outcomes, nil
		}
		var content []byte
		for _, l := range lines {
			content = append(content, l.raw...)
		}
		moved, err := rewrite(f, file, read, previous, content)
		switch {
		case err != nil:
			return nil, err
		case moved && redo == maxRedo:
			return nil, &Error{Code: "host_key_enrollment_write_failed", Path: file, Err: fmt.Errorf("store changed during each of %d rewrites", maxRedo+1)}
		case !moved:
			return outcomes, nil
		}
	}
}

// readLocked reads the locked store f from its start: its state before the
// read (size, mode, modification time), its bytes, and its lines.
func readLocked(f *os.File, file string) (os.FileInfo, []byte, []fileLine, error) {
	read, err := f.Stat()
	if err != nil {
		return nil, nil, nil, &Error{Code: "host_key_enrollment_read_failed", Path: file, Err: err}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, nil, nil, &Error{Code: "host_key_enrollment_read_failed", Path: file, Err: err}
	}
	previous, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, nil, &Error{Code: "host_key_enrollment_read_failed", Path: file, Err: err}
	}
	var lines []fileLine
	if err := eachStoreLine(bytes.NewReader(previous), func(raw []byte) error {
		lines = append(lines, fileLine{raw: bytes.Clone(raw), number: len(lines) + 1})
		return nil
	}); err != nil {
		return nil, nil, nil, &Error{Code: "host_key_enrollment_read_failed", Path: file, Err: err}
	}
	return read, previous, lines, nil
}

// applyUpdate makes u's change to lines, the store as the updates before it
// left it, and returns the lines after it. A refusal returns lines as
// given, with its coded error in the Outcome.
func applyUpdate(p Policy, lines []fileLine, u Update) ([]fileLine, Outcome) {
	identity, file := Identity(u.Host, u.Port), p.KnownHostsFile
	if err := CheckIdentity(identity); err != nil {
		return lines, Outcome{Err: err}
	}
	presented, err := presentedKeys(p, identity, u.Presented)
	if err != nil {
		return lines, Outcome{Err: err}
	}
	// The device's lines, read as storeKeys reads them: device its plain
	// lines and their indexes in lines, plain their keys, revoked the keys
	// of its @revoked lines.
	type deviceLine struct {
		index int
		storeLine
	}
	var device []deviceLine
	var plain, revoked []keyRecord
	for i, l := range lines {
		line, ok, err := readStoreLine(l.raw, []string{identity})
		if err != nil {
			return lines, Outcome{Err: err}
		}
		switch {
		case !ok:
		case line.Marker == "@revoked":
			revoked = append(revoked, line.Key)
		default:
			device = append(device, deviceLine{i, line})
			plain = append(plain, line.Key)
		}
	}
	if err := revokedError(identity, file, presented, revoked); err != nil {
		return lines, Outcome{Err: err}
	}

	// An edit puts key in place of the base64 at at in a line's bytes.
	type edit struct {
		at  [2]int
		key keyRecord
	}
	var out Outcome
	remove, edits := map[int]bool{}, map[int]edit{}
	if u.Replace {
		// Each line of the device that holds no presented key: the first
		// presented key of its type takes the old key's place, only the
		// base64 changing; a line of a type not presented goes.
		var patterned, conflicts []int
		for _, d := range device {
			if sameKey(presented, d.Key) {
				continue
			}
			if holdsPattern(d.Hosts) || !namesItself(d.Hosts, identity) {
				patterned = append(patterned, lines[d.index].number)
				continue
			}
			if lines[d.index].changed {
				conflicts = append(conflicts, lines[d.index].number)
				continue
			}
			out.Removed = appendChange(out.Removed, d.Key)
			if to := slices.IndexFunc(presented, func(key keyRecord) bool { return key.Type == d.Key.Type }); to >= 0 {
				edits[d.index] = edit{d.KeyAt, presented[to]}
			} else {
				remove[d.index] = true
			}
		}
		if len(patterned) > 0 {
			return lines, Outcome{Err: &Error{Code: "host_key_line_pattern", Host: identity, Path: file, Err: errors.New(linesPhrase(patterned, "holds a pattern", "hold a pattern"))}}
		}
		// Each Outcome says what the store holds: a line changed for an
		// earlier device of this call is not changed again.
		if len(conflicts) > 0 {
			return lines, Outcome{Err: &Error{Code: "host_key_line_conflict", Host: identity, Path: file, Err: errors.New(linesPhrase(conflicts, "was changed for another device in this command", "were changed for another device in this command"))}}
		}
	} else {
		var changed []string
		for _, key := range presented {
			if !sameKey(plain, key) && !slices.Contains(changed, key.Type) && slices.ContainsFunc(plain, func(stored keyRecord) bool { return stored.Type == key.Type }) {
				changed = append(changed, key.Type)
			}
		}
		if len(changed) > 0 {
			return lines, Outcome{Err: &Error{Code: "host_key_changed", Host: identity, Path: file, Err: fmt.Errorf("%s changed; use --replace", strings.Join(changed, ", "))}}
		}
	}
	// held are the device's keys after the edits: a presented key none
	// holds is a new line.
	var held, adding []keyRecord
	for _, d := range device {
		switch e, ok := edits[d.index]; {
		case ok:
			held = append(held, e.key)
		case !remove[d.index]:
			held = append(held, d.Key)
		}
	}
	for _, key := range presented {
		if !sameKey(plain, key) {
			out.Added = appendChange(out.Added, key)
		}
		if !sameKey(held, key) {
			adding = append(adding, key)
		}
	}
	if len(adding) == 0 && len(remove) == 0 && len(edits) == 0 {
		return lines, out
	}

	next := make([]fileLine, 0, len(lines)+len(adding))
	for i, l := range lines {
		switch e, ok := edits[i]; {
		case remove[i]:
		case ok:
			next = append(next, fileLine{raw: slices.Concat(l.raw[:e.at[0]], []byte(e.key.Blob), l.raw[e.at[1]:]), number: l.number, changed: true})
		default:
			next = append(next, l)
		}
	}
	if n := len(next); n > 0 && len(adding) > 0 && !bytes.HasSuffix(next[n-1].raw, []byte("\n")) {
		next[n-1].raw = append(bytes.Clone(next[n-1].raw), '\n')
	}
	for _, key := range adding {
		text, err := keyLine(identity, key, "karvi-ssh-check")
		if err != nil {
			return lines, Outcome{Err: err}
		}
		next = append(next, fileLine{raw: []byte(text), changed: true})
	}
	return next, out
}

// presentedKeys checks the keys a device presented before any goes into a
// store line, and gives each once, in the order given. A type must be
// spelt as SSH spells a name (sshalgorithms.ValidName) and a wire encoding
// hold 1 byte to maxKeyWire, else host_key_scan_key_invalid. A prohibited
// type is never added: host_key_type_prohibited.
func presentedKeys(p Policy, identity string, keys []Presented) ([]keyRecord, error) {
	var out []keyRecord
	for _, key := range keys {
		if !sshalgorithms.ValidName(key.Type) || len(key.Wire) == 0 || len(key.Wire) > maxKeyWire {
			return nil, &Error{Code: "host_key_scan_key_invalid", Host: identity, Path: p.KnownHostsFile, Err: errors.New("presented key not valid")}
		}
		if p.Prohibits(key.Type) {
			return nil, &Error{Code: "host_key_type_prohibited", Host: identity, Path: p.KnownHostsFile, Err: fmt.Errorf("presented key type %s prohibited", key.Type)}
		}
		record := keyRecord{Type: key.Type, Blob: base64.StdEncoding.EncodeToString(key.Wire)}
		if !sameKey(out, record) {
			out = append(out, record)
		}
	}
	return out, nil
}

// holdsPattern says whether a host field holds a pattern or a negation:
// editing its line would change the key of hosts the device does not name.
// A token is one when it holds *, ? or !, or, outside the brackets of
// OpenSSH's port form [name]:PORT (portFormName), [, ] or \, which karvi's
// matcher (path.Match) also reads as pattern characters. A hashed name
// holds none of them (base64 has none).
func holdsPattern(hosts string) bool {
	return slices.ContainsFunc(strings.Split(hosts, ","), func(token string) bool {
		return strings.ContainsAny(token, "*?!") || strings.ContainsAny(portFormName(token), `[]\`)
	})
}

// namesItself says whether a host field names identity itself in a token:
// the same name, case aside, or its hash (tokenNames). A line the device
// matches only through karvi's pattern reading of a token (path.Match reads
// [router1]:2222 as a class that r:2222 matches) is not its own.
func namesItself(hosts, identity string) bool {
	return slices.ContainsFunc(strings.Split(hosts, ","), func(token string) bool { return tokenNames(token, identity) })
}

// linesPhrase names lines by number and says one thing of them, as one or
// many: "line 5 holds a pattern", "lines 3, 7 hold a pattern".
func linesPhrase(numbers []int, one, many string) string {
	if len(numbers) == 1 {
		return "line " + strconv.Itoa(numbers[0]) + " " + one
	}
	var text []string
	for _, n := range numbers {
		text = append(text, strconv.Itoa(n))
	}
	return "lines " + strings.Join(text, ", ") + " " + many
}

// appendChange adds key to changes unless it is there.
func appendChange(changes []Change, key keyRecord) []Change {
	change := Change{Type: key.Type, Fingerprint: fingerprint(key)}
	if slices.Contains(changes, change) {
		return changes
	}
	return append(changes, change)
}

// rewrite puts content in place of the locked store f at file, whose bytes
// were previous when it was as read: a temporary file of the store's mode
// in its folder, synced and locked; the previous file kept as file.old
// (keepOld); the temporary file renamed over the store; the folder synced.
// The new store's lock is held until after the sync and any undo, so that
// a writer that opens it meanwhile waits, then finds the store at the path
// (openLocked). moved is a store that changed since the read: nothing is
// written. A failure removes the temporary file and leaves the store as it
// was.
func rewrite(f *os.File, file string, read os.FileInfo, previous, content []byte) (moved bool, err error) {
	tmp, err := writeTemp(file, content, read.Mode().Perm())
	if err != nil {
		return false, err
	}
	defer tmp.Close()
	name := tmp.Name()
	if err := syscall.Flock(int(tmp.Fd()), syscall.LOCK_EX); err != nil {
		os.Remove(name)
		return false, &Error{Code: "host_key_enrollment_lock_failed", Path: file, Err: err}
	}
	if err := keepOld(file, previous, read.Mode().Perm()); err != nil {
		os.Remove(name)
		return false, errorCode(err, "host_key_enrollment_write_failed", "", file)
	}
	now, err := f.Stat()
	if err != nil {
		os.Remove(name)
		return false, &Error{Code: "host_key_enrollment_read_failed", Path: file, Err: err}
	}
	if now.Size() != read.Size() || !now.ModTime().Equal(read.ModTime()) {
		os.Remove(name)
		return true, nil
	}
	if err := renameFile(name, file); err != nil {
		os.Remove(name)
		return false, &Error{Code: "host_key_enrollment_write_failed", Path: file, Err: err}
	}
	if err := syncDir(filepath.Dir(file)); err != nil {
		// The rename may not last a crash: put the previous file back, so
		// that the store is as it was, as the error says.
		if undo := renameFile(file+".old", file); undo != nil {
			err = errors.Join(err, undo)
		}
		return false, &Error{Code: "host_key_enrollment_sync_failed", Path: file, Err: err}
	}
	return false, nil
}

// keepOld makes file.old the store's previous file, over an older one: a
// hard link to the file at the path, or, where the folder takes no link, a
// copy of its bytes, previous.
func keepOld(file string, previous []byte, mode os.FileMode) error {
	old := file + ".old"
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if linkFile(file, old) == nil {
		return nil
	}
	tmp, err := writeTemp(file, previous, mode)
	if err != nil {
		return err
	}
	tmp.Close()
	if err := renameFile(tmp.Name(), old); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// writeTemp writes data to a new temporary file of mode in file's folder,
// synced, and returns it open. A failure removes it.
func writeTemp(file string, data []byte, mode os.FileMode) (_ *os.File, err error) {
	tmp, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".*")
	if err != nil {
		return nil, &Error{Code: "host_key_enrollment_write_failed", Path: file, Err: err}
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		return nil, &Error{Code: "host_key_enrollment_write_failed", Path: file, Err: err}
	}
	if _, err := tmp.Write(data); err != nil {
		return nil, &Error{Code: "host_key_enrollment_write_failed", Path: file, Err: err}
	}
	if err := tmp.Sync(); err != nil {
		return nil, &Error{Code: "host_key_enrollment_sync_failed", Path: file, Err: err}
	}
	return tmp, nil
}

// syncDirectory syncs the folder dir, so that a rename in it lasts.
func syncDirectory(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
