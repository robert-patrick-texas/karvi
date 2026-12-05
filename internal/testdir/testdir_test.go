package testdir

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestShortName: Short's folder is under /tmp, named by Pattern.
func TestShortName(t *testing.T) {
	dir := Short(t)
	if filepath.Dir(dir) != "/tmp" || !strings.HasPrefix(filepath.Base(dir), Prefix+"go.") || len(dir) > 28 {
		t.Fatalf("Short: %q", dir)
	}
}

// tempRootCall is a call that makes a folder or file directly under the
// temp root: its root "", "/tmp", "/var/tmp", "/dev/shm", os.TempDir(), or
// os.Getenv("TMPDIR"); its pattern a literal or a name (group 4).
var tempRootCall = regexp.MustCompile(`\b(os\.MkdirTemp|os\.CreateTemp|ioutil\.TempDir|ioutil\.TempFile)\(\s*("(/tmp|/var/tmp|/dev/shm)?/?"|os\.TempDir\(\)|os\.Getenv\("TMPDIR"\))\s*,\s*("[^"]*"|[A-Za-z_][A-Za-z0-9_]*)\s*\)`)

// TestTempRootNames: over the tree (vendor/ and testdata/ aside), no file
// names a folder or file under the temp root with a literal pattern, or
// with a constant that holds one, not through Pattern. A file that ships
// (not a _test.go, in a package not named test... or ...test) may use
// karvi's own names, karvi- or .karvi-: what karvi makes at a site keeps
// them. Unseen: a root held in a variable (testsocket's base), a pattern
// made at run time (osutiltest's map), a path joined by hand and made with
// Mkdir or MkdirAll (the planner's fixture home), and a call split over
// lines.
func TestTempRootNames(t *testing.T) {
	root := filepath.Join("..", "..")
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dir := filepath.Base(filepath.Dir(path))
		ships := !strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(dir, "test") && !strings.HasSuffix(dir, "test")
		for n, line := range strings.Split(string(data), "\n") {
			m := tempRootCall.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			pattern := m[4]
			if !strings.HasPrefix(pattern, `"`) {
				// A name: a constant or a variable of this file set to a literal.
				decl := regexp.MustCompile(`(?m)^\s*(?:const\s+|var\s+)?` + regexp.QuoteMeta(pattern) + `\s*(?:string\s*)?:?=\s*("[^"]*")\s*$`).FindStringSubmatch(string(data))
				if decl == nil {
					continue
				}
				pattern = decl[1]
			}
			if ships && (strings.HasPrefix(pattern, `"karvi-`) || strings.HasPrefix(pattern, `".karvi-`)) {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			found = append(found, rel+":"+strconv.Itoa(n+1)+": "+strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		t.Fatalf("a folder under the temp root named without testdir.Pattern:\n%s", strings.Join(found, "\n"))
	}
}
