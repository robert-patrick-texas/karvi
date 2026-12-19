package osutil

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// JSONIndent is the indentation of every .json file karvi writes: a file an
// operator opens is multi-line. A .jsonl file
// is one compact object per line and never uses it.
const JSONIndent = "  "

// AtomicJSON writes value to path as indented JSON ending in a newline, in one
// step (Folder.Replace). Missing folders above it are made.
func AtomicJSON(path string, value any, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return byName.AtomicJSON(path, value, mode)
}

// AtomicJSON is the same for the file name in f, with no folder made.
func (f Folder) AtomicJSON(name string, value any, mode os.FileMode) error {
	return f.Replace(name, mode, func(w io.Writer) error {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", JSONIndent)
		return enc.Encode(value)
	})
}

// ReplaceFile puts data at path, a file of mode, in one step (Folder.Replace).
func ReplaceFile(path string, data []byte, mode os.FileMode) error {
	return byName.Replace(path, mode, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// Replace puts what write writes at name in f, through a temporary file of
// mode in the same folder, renamed into place and synced with its folder. No
// reader sees a partial file, and a link at name is replaced, never followed.
func (f Folder) Replace(name string, mode os.FileMode, write func(io.Writer) error) error {
	dir := filepath.Dir(name)
	as := filepath.Join(dir, ".karvi-atomic-"+strconv.FormatUint(rand.Uint64(), 10))
	tmp, err := f.OpenFile(as, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			_ = f.unlink(as)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := write(tmp); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := f.rename(as, name); err != nil {
		return err
	}
	in, err := f.OpenFile(dir, os.O_RDONLY, 0)
	if err == nil {
		err = in.Sync()
		in.Close()
	}
	if err != nil {
		return fmt.Errorf("sync parent directory: %w", err)
	}
	ok = true
	return nil
}
func AppendJSONLine(f *os.File, value any, fsync bool) (int64, int, error) {
	start, err := f.Seek(0, 2)
	if err != nil {
		return 0, 0, err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return 0, 0, err
	}
	data = append(data, '\n')
	n, err := f.Write(data)
	if err != nil {
		return start, n, err
	}
	if n != len(data) {
		return start, n, errorcodes.Errorf("jsonl_short_write", "short write: %d/%d", n, len(data))
	}
	if fsync {
		if err := f.Sync(); err != nil {
			return start, n, err
		}
	}
	return start, n, nil
}
