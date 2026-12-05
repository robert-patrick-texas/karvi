package testdir

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestShortName: Short's folder is under /tmp, named by Pattern.
func TestShortName(t *testing.T) {
	dir := Short(t)
	if filepath.Dir(dir) != "/tmp" || !strings.HasPrefix(filepath.Base(dir), Prefix()+"go.") || len(dir) > 28 {
		t.Fatalf("Short: %q", dir)
	}
}

// TestCheck: the prefixes Check takes, as given, "" as Default, and the
// ones it refuses, each named with its reason, as test_prefix does
// (scripts/lib/exit-test.sh). Each prefix taken matches its own folder
// alone in `rm -rf /tmp/PREFIX*`, never karvi's names or a semaphore.
func TestCheck(t *testing.T) {
	long := strings.Repeat("x", len(Default)) + "."
	for _, tc := range []struct{ v, want string }{
		{"", Default},
		{Default, Default},
		{"kt.", "kt."},
		{"kvt.", "kvt."},
		{"karvi-", `KARVI_TEST_PREFIX="karvi-" refused: could match karvi's names`},
		{"karvi", `KARVI_TEST_PREFIX="karvi" refused: could match karvi's names`},
		{"k", `KARVI_TEST_PREFIX="k" refused: could match karvi's names`},
		{"ka", `KARVI_TEST_PREFIX="ka" refused: could match karvi's names`},
		{"kar", `KARVI_TEST_PREFIX="kar" refused: could match karvi's names`},
		{"karvi-test.", `KARVI_TEST_PREFIX="karvi-test." refused: could match karvi's names`},
		{"karvi.", `KARVI_TEST_PREFIX="karvi." refused: could match karvi's names`},
		{"tmp.", `KARVI_TEST_PREFIX="tmp." refused: mktemp's default name`},
		{"sem.", `KARVI_TEST_PREFIX="sem." refused: POSIX semaphores' name`},
		{"a\tb.", `KARVI_TEST_PREFIX="a?b." refused: only a-z and 0-9 before the dot`},
		{"a\nb.", `KARVI_TEST_PREFIX="a?b." refused: only a-z and 0-9 before the dot`},
		{"kt/", `KARVI_TEST_PREFIX="kt/" refused: a slash (TMPDIR names the folder)`},
		{"../x.", `KARVI_TEST_PREFIX="../x." refused: a slash (TMPDIR names the folder)`},
		{"kt", `KARVI_TEST_PREFIX="kt" refused: no final dot`},
		{"KT.", `KARVI_TEST_PREFIX="KT." refused: only a-z and 0-9 before the dot`},
		{"a b.", `KARVI_TEST_PREFIX="a b." refused: only a-z and 0-9 before the dot`},
		{"kt..", `KARVI_TEST_PREFIX="kt.." refused: only a-z and 0-9 before the dot`},
		{"k.", `KARVI_TEST_PREFIX="k." refused: under two characters before the dot`},
		{long, `KARVI_TEST_PREFIX="` + long + `" refused: longer than the default, ` + Default},
	} {
		got, refusal := Check(tc.v)
		if refusal != "" {
			got = refusal
		}
		if got != tc.want {
			t.Errorf("Check(%q) = %q, want %q", tc.v, got, tc.want)
		}
		if refusal != "" {
			continue
		}
		for _, name := range []string{"karvi-99999", "karvi", ".karvi-atomic-1", "karvi.toml", "sem.1"} {
			if ok, _ := filepath.Match(got+"*", name); ok {
				t.Errorf("%s* matches karvi's own %s", got, name)
			}
		}
		if ok, _ := filepath.Match(got+"*", got+"x.1"); !ok {
			t.Errorf("%s* misses %sx.1", got, got)
		}
	}
}

// TestRefusedPrefixStops: a test binary under a refused prefix ends at its
// start, status 2, the refusal on stderr, and runs no test.
func TestRefusedPrefixStops(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestShortName$", "-test.v")
	cmd.Env = append(os.Environ(), Variable+"=k")
	out, err := cmd.CombinedOutput()
	code := -1
	if e, ok := err.(*exec.ExitError); ok {
		code = e.ExitCode()
	}
	want := `KARVI_TEST_PREFIX="k" refused: could match karvi's names` + "\n"
	if code != 2 || string(out) != want {
		t.Fatalf("status %d, output %q; want 2, %q", code, out, want)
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
// lines. And no file but testdir.go writes Default, less its dot, not even
// in a comment: a path written by hand would not follow Variable.
func TestTempRootNames(t *testing.T) {
	root := filepath.Join("..", "..")
	var found, literal []string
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
		owner := path == filepath.Join(root, "internal", "testdir", "testdir.go")
		for n, line := range strings.Split(string(data), "\n") {
			if !owner && strings.Contains(line, strings.TrimSuffix(Default, ".")) {
				rel, _ := filepath.Rel(root, path)
				literal = append(literal, rel+":"+strconv.Itoa(n+1)+": "+strings.TrimSpace(line))
			}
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
		t.Errorf("a folder under the temp root named without testdir.Pattern:\n%s", strings.Join(found, "\n"))
	}
	if len(literal) > 0 {
		t.Errorf("the default prefix written outside internal/testdir/testdir.go (use Prefix or Default):\n%s", strings.Join(literal, "\n"))
	}
}
