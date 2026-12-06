package sshmethods

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// The testdata lists are this host's of 2026-12-05, as the methods
// mock-up read them: x/crypto v0.60.0's supported and insecure names
// (xcrypto.txt), and OpenSSH 10.2's ssh -Q answers and ssh -G lists. The
// .golden files are laid out from them by the mock-up's own script with
// each case's changes, not by this package.

// fixture is the testdata lists: native as the mock-up takes x/crypto
// (it implements its supported and insecure names and defaults to the
// supported), and system as ssh -Q and ssh -G gave them.
func fixture(t *testing.T) (native, system sshalgorithms.Methods) {
	t.Helper()
	native = sshalgorithms.Methods{Implemented: sshalgorithms.Lists{}, Defaults: sshalgorithms.Lists{}}
	system = sshalgorithms.Methods{Implemented: sshalgorithms.Lists{}, Defaults: sshalgorithms.Lists{}}
	kinds := map[string]sshalgorithms.Kind{
		"kex": sshalgorithms.Kex, "hostkey": sshalgorithms.HostKey, "ciphers": sshalgorithms.Ciphers, "macs": sshalgorithms.MACs,
		"HostKeyAlgorithms": sshalgorithms.HostKey, "cipher": sshalgorithms.Ciphers, "mac": sshalgorithms.MACs,
		"kexalgorithms": sshalgorithms.Kex, "hostkeyalgorithms": sshalgorithms.HostKey,
	}
	read := func(name string, each func(fields []string)) {
		f, err := os.Open(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			each(strings.Fields(s.Text()))
		}
	}
	read("xcrypto.txt", func(f []string) {
		k := kinds[f[1]]
		names := strings.Split(f[2], ",")
		native.Implemented[k] = append(native.Implemented[k], names...)
		if f[0] == "SUPPORTED" {
			native.Defaults[k] = names
		}
	})
	read("openssh-impl.txt", func(f []string) { system.Implemented[kinds[f[0]]] = f[1:] })
	read("openssh-defaults.txt", func(f []string) { system.Defaults[kinds[f[0]]] = strings.Split(f[1], ",") })
	return native, system
}

// transport is a column of the given methods offering lists by
// sshalgorithms' rule, its keys answered from answers by path (yes when
// not named).
func transport(name, version string, m sshalgorithms.Methods, lists sshalgorithms.Lists, prohibit []string, answers map[string]KeyAnswer) Transport {
	offered, err := lists.Offer(name, m.Implements, m.Defaults, prohibit)
	if err != nil {
		panic(err)
	}
	t := Transport{Name: name, Version: version, Implemented: m.Implemented, Offered: offered, Keys: map[string]KeyAnswer{}}
	for _, k := range keys {
		t.Keys[k.Path] = KeyAnswer{Answer: Yes}
	}
	for path, a := range answers {
		t.Keys[path] = a
	}
	return t
}

// keys are the mock-up's three: two read, one skipped at planning.
var keys = []Key{
	{Shown: "~/.ssh/id_ed25519", Path: "/home/operator/.ssh/id_ed25519"},
	{Shown: "~/.ssh/id_mldsa44", Path: "/home/operator/.ssh/id_mldsa44"},
	{Shown: "~/.ssh/id_rsa", Path: "/home/operator/.ssh/id_rsa", Skipped: "protected by a passphrase"},
}

func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name+".golden"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func text(r Report) string { return strings.Join(r.Lines(display.LineStyle{}), "\n") + "\n" }

// TestLinesAsTheMockUp: the mock-up's lists give the mock-up: karvi's
// names first, each transport's others after, the rows either offers
// above the rest; on, off, and -; weak on the three; one prohibited line
// for each kind that has one, wrapped at 80 columns; the keys, the one
// skipped at planning with its reason.
func TestLinesAsTheMockUp(t *testing.T) {
	native, system := fixture(t)
	r := Report{
		Lists: sshalgorithms.Ranked(),
		Transports: []Transport{
			transport("native", "golang.org/x/crypto v0.60.0", native, sshalgorithms.Ranked(), nil, nil),
			transport("system", "OpenSSH_10.2p1", system, sshalgorithms.Ranked(), nil, map[string]KeyAnswer{"/home/operator/.ssh/id_mldsa44": {No, "OpenSSH can't load it"}}),
		},
		Keys: keys,
	}
	if got, want := text(r), golden(t, "base"); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// TestLinesSiteProhibits: a name ssh-algorithms.prohibit names leaves the
// rows, karvi's list too, and joins the prohibited line of each kind a
// transport implements it in, after karvi's own; one no transport
// implements gets a prohibited line of its own after the kinds; one karvi
// prohibits already (ssh-dss) is not shown twice. With no key file
// present, the keys say so.
func TestLinesSiteProhibits(t *testing.T) {
	native, system := fixture(t)
	prohibit := []string{"diffie-hellman-group14-sha1", "ssh-rsa", "umac-128@openssh.com", "made-up@example.com", "ssh-dss"}
	r := Report{
		Lists:    sshalgorithms.Ranked(),
		Prohibit: prohibit,
		Transports: []Transport{
			transport("native", "golang.org/x/crypto v0.60.0", native, sshalgorithms.Ranked(), prohibit, nil),
			transport("system", "OpenSSH_10.2p1", system, sshalgorithms.Ranked(), prohibit, nil),
		},
	}
	if got, want := text(r), golden(t, "prohibit"); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// TestLinesWithoutOpenSSH: an OpenSSH that cannot be found offers and
// implements nothing and is asked about no key: its column is -, its
// header line says why, and a name neither transport has is no row, as in
// the mock-up; native's column is whole.
func TestLinesWithoutOpenSSH(t *testing.T) {
	native, _ := fixture(t)
	r := Report{
		Lists: sshalgorithms.Ranked(),
		Transports: []Transport{
			transport("native", "golang.org/x/crypto v0.60.0", native, sshalgorithms.Ranked(), nil, nil),
			{Name: "system", Problem: "not found"},
		},
		Keys: keys[:1],
	}
	if got, want := text(r), golden(t, "nossh"); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// TestHeaderLines: a transport's line names its version, then its
// problem. A transport whose offer failed offers nothing.
func TestHeaderLines(t *testing.T) {
	native, system := fixture(t)
	failing := transport("native", "golang.org/x/crypto v0.60.0", native, sshalgorithms.Ranked(), nil, nil)
	failing.Problem, failing.Offered = "has no MAC algorithm left to offer", nil
	asked := transport("system", "version unknown", system, sshalgorithms.Ranked(), nil, nil)
	asked.Problem = "/usr/bin/ssh -Q kex failed"
	lines := Report{Lists: sshalgorithms.Ranked(), Transports: []Transport{failing, asked}}.Lines(display.LineStyle{})
	if lines[0] != "native  golang.org/x/crypto v0.60.0  has no MAC algorithm left to offer" || lines[1] != "system  version unknown  /usr/bin/ssh -Q kex failed" {
		t.Fatalf("%q", lines[:2])
	}
	for _, line := range lines {
		if f := strings.Fields(line); len(f) > 1 && f[1] == "on" {
			t.Fatalf("native offers nothing, yet %q", line)
		}
	}
}

// TestKeyNotes: each transport that does not take a key says why, in the
// columns' order; a key a transport was not asked about shows -.
func TestKeyNotes(t *testing.T) {
	native, system := fixture(t)
	p := "/home/operator/.ssh/id_x"
	r := Report{
		Lists: sshalgorithms.Ranked(),
		Transports: []Transport{
			transport("native", "v", native, sshalgorithms.Ranked(), nil, map[string]KeyAnswer{p: {No, "x/crypto can't read it"}}),
			transport("system", "v", system, sshalgorithms.Ranked(), nil, map[string]KeyAnswer{p: {No, "OpenSSH can't load it"}}),
		},
		Keys: []Key{{Shown: "~/.ssh/id_x", Path: p}},
	}
	lines := r.Lines(display.LineStyle{})
	if got := lines[len(lines)-1]; got != "  ~/.ssh/id_x  no      no      x/crypto can't read it; OpenSSH can't load it" {
		t.Fatalf("%q", got)
	}
	r.Transports[1].Keys = nil
	lines = r.Lines(display.LineStyle{})
	if got := lines[len(lines)-1]; got != "  ~/.ssh/id_x  no      -       x/crypto can't read it" {
		t.Fatalf("%q", got)
	}
}

// TestLinesColoured: under colour, the headings take the label colour in
// bold, weak and a skipped key the warning colour, - the muted one, and
// a problem the warning colour; the words and the layout are the plain
// text's. Without colour no escape is written.
func TestLinesColoured(t *testing.T) {
	native, system := fixture(t)
	sys := transport("system", "OpenSSH_10.2p1", system, sshalgorithms.Ranked(), nil, nil)
	sys.Problem = "ssh -G failed"
	r := Report{Lists: sshalgorithms.Ranked(), Transports: []Transport{transport("native", "golang.org/x/crypto v0.60.0", native, sshalgorithms.Ranked(), nil, nil), sys}, Keys: keys}
	style := display.LineStyle{Enabled: true, Label: "blue", Warning: "orange", Muted: "gray"}
	coloured := r.Lines(style)
	plain := r.Lines(display.LineStyle{})
	if len(coloured) != len(plain) {
		t.Fatalf("%d lines, %d plain", len(coloured), len(plain))
	}
	for i := range plain {
		if display.StripANSI(coloured[i]) != plain[i] {
			t.Fatalf("line %d: %q, plain %q", i, display.StripANSI(coloured[i]), plain[i])
		}
		if strings.Contains(plain[i], "\x1b") {
			t.Fatalf("plain line %d: %q", i, plain[i])
		}
	}
	all := strings.Join(coloured, "\n")
	for _, want := range []string{
		display.ANSIStyle("kex", "blue", true, true),
		display.ANSIStyle("native", "blue", true, true),
		display.ANSIStyle("your keys", "blue", true, true),
		display.ANSIStyle("weak", "orange", true, true),
		display.ANSIStyle("skipped: protected by a passphrase", "orange", true, true),
		display.ANSIStyle("ssh -G failed", "orange", true, true),
		display.ANSIStyle("-", "gray", true, false),
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q", want)
		}
	}
}

// TestRowsNeverProhibited: no row is a name karvi or the site prohibits,
// whatever a transport implements or offers.
func TestRowsNeverProhibited(t *testing.T) {
	native, system := fixture(t)
	// A transport that offers what it is given: the rule above it must
	// still leave out what is prohibited.
	careless := transport("system", "v", system, sshalgorithms.Ranked(), nil, nil)
	careless.Offered = system.Implemented
	r := Report{Lists: sshalgorithms.Ranked(), Prohibit: []string{"ssh-rsa"}, Transports: []Transport{transport("native", "v", native, sshalgorithms.Ranked(), nil, nil), careless}}
	for _, line := range r.Lines(display.LineStyle{}) {
		f := strings.Fields(line)
		if len(f) < 3 || !slices.Contains([]string{"on", "off", "-"}, f[1]) {
			continue
		}
		for _, k := range sshalgorithms.Kinds {
			if sshalgorithms.Prohibited(k, f[0]) || f[0] == "ssh-rsa" {
				t.Errorf("row %q", line)
			}
		}
	}
}

// TestRowsOrder: karvi's names first, then each transport's other
// offered names, then its other implemented ones, transports in column
// order; the rows a transport offers above the rest, each group keeping
// that order; a name of the list no transport has is no row.
func TestRowsOrder(t *testing.T) {
	col := func(name string, implemented, offered []string) Transport {
		return Transport{Name: name, Implemented: sshalgorithms.Lists{sshalgorithms.Kex: implemented}, Offered: sshalgorithms.Lists{sshalgorithms.Kex: offered}}
	}
	r := Report{
		Lists: sshalgorithms.Lists{sshalgorithms.Kex: {"a", "b", "z"}},
		Transports: []Transport{
			col("native", []string{"n2", "a", "n1", "x"}, []string{"a", "n1"}),
			col("system", []string{"s2", "b", "s1", "x"}, []string{"b", "s1", "x"}),
		},
	}
	var got []string
	for _, rw := range r.rows(sshalgorithms.Kex) {
		got = append(got, rw.name+":"+strings.Join(rw.states, ","))
	}
	if want := []string{"a:on,-", "b:-,on", "n1:on,-", "s1:-,on", "x:off,on", "n2:off,-", "s2:-,off"}; !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}
