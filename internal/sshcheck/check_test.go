package sshcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
)

// The .golden files are laid out by a copy of the mock-up's script
// (mock.py) with each case's data, not by this package: the mock case is
// the mock-up's first block, byte for byte.

func list(names string) []string { return strings.Fields(names) }

// offered is a transport's offer as karvi's ranked lists give it, the
// host-key list as a store narrows it.
func offered(hostKey string) sshalgorithms.Lists {
	ranked := sshalgorithms.Ranked()
	return lists(ranked[sshalgorithms.Kex], list(hostKey), ranked[sshalgorithms.Ciphers], ranked[sshalgorithms.MACs])
}

const (
	fpEd    = "SHA256:feXn+DGd+aQgxfTsxHqBRPNRu5BlPV5nu7ja0NLUXBM"
	fpECDSA = "SHA256:TXXMEfDzzaU9Qf5KK3klUa3qGQhuvRxxa/Rz5l6P5ZI"
	fpRSA   = "SHA256:EczK4mf8BsoGvHT1S1BBFhcK471KJTSnlg9/OidcYs0"
	fp384   = "SHA256:q4f6+7DLt0z4b7OqTn0x9Qd7lsGg3yEoVbXk5Wm1cRk"
	sigAlgs = "ssh-ed25519 ecdsa-sha2-nistp256 ecdsa-sha2-nistp384 ecdsa-sha2-nistp521 sk-ssh-ed25519@openssh.com sk-ecdsa-sha2-nistp256@openssh.com rsa-sha2-512 rsa-sha2-256"
)

// cases are the goldens' reports.
func cases() map[string]Report {
	return map[string]Report{
		"mock": {
			Device: "router1", Address: "192.0.2.10:22",
			Offer: Offer{Version: "OpenSSH_10.2p1", Lists: lists(list("mlkem768x25519-sha256"), list("rsa-sha2-512 rsa-sha2-256 ecdsa-sha2-nistp256 ssh-ed25519"), list("aes256-gcm@openssh.com"), list("hmac-sha2-512-etm@openssh.com"))},
			Transports: []Transport{
				{Name: "native", Offered: offered("ssh-ed25519 ecdsa-sha2-nistp256")},
				{Name: "system", Offered: offered("ssh-ed25519 ecdsa-sha2-nistp256")},
			},
			HostKeys: []hostkey.KeyRow{{Type: "ssh-ed25519", Fingerprint: fpEd, State: hostkey.KeyOK}, {Type: "ecdsa-sha2-nistp256", Fingerprint: fpECDSA, State: hostkey.KeyOK}, {Type: "ssh-rsa", Fingerprint: fpRSA, State: hostkey.KeyNew}},
			User:     "jsmith",
			Login:    Login{Methods: list("publickey"), SigAlgs: list(sigAlgs)},
		},
		"wide": {
			Device: "[router2]:2222", Address: "192.0.2.20:2222",
			Offer: Offer{Version: "Cisco-1.25", Lists: lists(
				list("mlkem768x25519-sha256 sntrup761x25519-sha512 sntrup761x25519-sha512@openssh.com curve25519-sha256 curve25519-sha256@libssh.org ecdh-sha2-nistp256 ecdh-sha2-nistp384 ecdh-sha2-nistp521 diffie-hellman-group-exchange-sha256 diffie-hellman-group16-sha512 diffie-hellman-group18-sha512 diffie-hellman-group14-sha256"),
				list("ssh-ed25519 ecdsa-sha2-nistp256 sk-ssh-ed25519@openssh.com rsa-sha2-512 rsa-sha2-256"),
				list("chacha20-poly1305@openssh.com aes256-ctr"),
				list("hmac-sha2-256-etm@openssh.com hmac-sha2-256"))},
			Transports: []Transport{
				{Name: "native", Offered: offered("ecdsa-sha2-nistp256 ssh-ed25519")},
				{Name: "system", Problem: "not found"},
			},
			HostKeys:  []hostkey.KeyRow{{Type: "ssh-ed25519", Fingerprint: fpEd, State: hostkey.KeyChanged}, {Type: "ecdsa-sha2-nistp256", Fingerprint: fpECDSA, State: hostkey.KeyOK}, {Type: "ssh-rsa", Fingerprint: fpRSA, State: hostkey.KeyRevoked}, {Type: "ecdsa-sha2-nistp384", Fingerprint: fp384, State: hostkey.KeyGone}},
			Unread:    []native.Unread{{Type: "sk-ssh-ed25519@openssh.com", Why: "prohibited"}},
			User:      "jsmith",
			Login:     Login{Problem: "OpenSSH not found"},
			KeysAsked: true,
			Keys: []Key{
				{Shown: "~/.ssh/id_ed25519", Answer: "takes", Algorithm: "ssh-ed25519"},
				{Shown: "~/.ssh/id_rsa", Answer: "refused"},
				{Shown: "~/.ssh/id_locked", Answer: "skipped", Why: "protected by a passphrase"},
				{Shown: "~/.ssh/id_ecdsa", Answer: "failed", Why: "closed by the device"},
			},
		},
		"failed": {Device: "router3", Address: "192.0.2.30:22", Failed: "connect: timed out"},
		"incompatible": {
			Device: "router4", Address: "[2001:db8::4]:22",
			Offer: Offer{Version: "Cisco-1.25", Lists: lists(list("diffie-hellman-group1-sha1"), list("ssh-rsa"), list("aes128-cbc aes256-ctr"), list("hmac-sha1"))},
			Transports: []Transport{
				{Name: "native", Offered: lists(list("curve25519-sha256"), list("rsa-sha2-512 rsa-sha2-256 ssh-rsa"), list("aes256-gcm@openssh.com chacha20-poly1305@openssh.com"), list("hmac-sha2-256 hmac-sha1"))},
				{Name: "system", Offered: lists(list("curve25519-sha256"), list("rsa-sha2-512 ssh-rsa"), list("aes256-gcm@openssh.com aes256-ctr"), list("hmac-sha2-256 hmac-sha1"))},
			},
			StoreFailed: "host_key_trust_store_permission: file mode is 0644",
			StoreCode:   "host_key_trust_store_permission",
			Unread:      []native.Unread{{Type: "ssh-dss", Why: "prohibited"}},
			User:        "netops",
			Login:       Login{Methods: list("password keyboard-interactive")},
			KeysAsked:   true,
		},
	}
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

// TestLinesAsTheGoldens: each case lays out as its golden: the device
// line, each kind's device list wrapped at 80 columns and each
// transport's choice, the host keys with their states and the types not
// read, the login part, and with --keys the keys and the device's
// answers. A failed device is its line alone.
func TestLinesAsTheGoldens(t *testing.T) {
	for name, r := range cases() {
		if got, want := text(r), golden(t, name); got != want {
			t.Errorf("%s: got\n%s\nwant\n%s", name, got, want)
		}
	}
}

// TestChoiceRule: a transport chooses by SSH's rule, the first name of its
// own list the device also offers, whatever the device's order; under an
// AEAD cipher the MAC is implicit, GCM's or Poly1305's, and under any other
// the list decides; no name in common is no choice.
func TestChoiceRule(t *testing.T) {
	r := Report{Offer: Offer{Lists: lists(list("b a"), list("ssh-rsa"), list("aes128-gcm@openssh.com aes256-ctr chacha20-poly1305@openssh.com"), list("hmac-sha1 hmac-sha2-256"))}}
	for _, c := range []struct {
		client sshalgorithms.Lists
		kind   sshalgorithms.Kind
		want   string
	}{
		{lists(list("a b"), nil, nil, nil), sshalgorithms.Kex, "a"},
		{lists(list("x b a"), nil, nil, nil), sshalgorithms.Kex, "b"},
		{lists(list("x y"), nil, nil, nil), sshalgorithms.Kex, ""},
		{lists(nil, list("rsa-sha2-512 ssh-rsa"), nil, nil), sshalgorithms.HostKey, "ssh-rsa"},
		{lists(nil, nil, list("aes128-gcm@openssh.com"), list("hmac-sha2-256")), sshalgorithms.MACs, "implicit (GCM)"},
		{lists(nil, nil, list("chacha20-poly1305@openssh.com"), list("hmac-sha2-256")), sshalgorithms.MACs, "implicit (Poly1305)"},
		{lists(nil, nil, list("aes256-ctr aes128-gcm@openssh.com"), list("hmac-sha2-256 hmac-sha1")), sshalgorithms.MACs, "hmac-sha2-256"},
		{lists(nil, nil, list("aes256-cbc"), list("hmac-sha2-256 hmac-sha1")), sshalgorithms.MACs, "hmac-sha2-256"},
		{lists(nil, nil, list("aes256-ctr"), list("hmac-md5")), sshalgorithms.MACs, ""},
	} {
		if got := r.Choice(Transport{Offered: c.client}, c.kind); got != c.want {
			t.Errorf("%v %s: %q, want %q", c.client, c.kind, got, c.want)
		}
	}
}

// TestExit: red means non-zero, and the first red in the report's order
// decides the exit, karvi's for the same failure in a run: a device not
// read 110 (a connection's failure); none in common 110
// (ssh_algorithm_negotiation_failed); a store that refuses a transport's
// host keys its code's, 109; a store not read and a revoked key 109. An
// incompatible device takes its first red row's exit, else 110.
// changed, new, gone, a key type not read, a transport not found beside
// one that matches, and a login part not read exit 0.
func TestExit(t *testing.T) {
	base := cases()["mock"]
	with := func(change func(r *Report)) Report {
		r := base
		r.Transports = append([]Transport(nil), base.Transports...)
		r.HostKeys = append([]hostkey.KeyRow(nil), base.HostKeys...)
		change(&r)
		return r
	}
	oneKind := func(r *Report) { r.Transports[0].Offered = offered("ssh-dss") }
	revoked := func(r *Report) { r.HostKeys[0].State = hostkey.KeyRevoked }
	for name, c := range map[string]struct {
		r    Report
		want int
	}{
		"mock":      {base, 0},
		"changed":   {with(func(r *Report) { r.HostKeys[0].State = hostkey.KeyChanged }), 0},
		"gone":      {with(func(r *Report) { r.HostKeys[1].State = hostkey.KeyGone }), 0},
		"unread":    {with(func(r *Report) { r.Unread = []native.Unread{{Type: "ssh-mldsa-44", Why: "handshake failed"}} }), 0},
		"not found": {with(func(r *Report) { r.Transports[1] = Transport{Name: "system", Problem: "not found"} }), 0},
		"login":     {with(func(r *Report) { r.Login = Login{Problem: "OpenSSH not found"} }), 0},
		"keys":      {with(func(r *Report) { r.KeysAsked, r.Keys = true, []Key{{Shown: "k", Answer: "failed", Why: "timed out"}} }), 0},
		"failed":    {cases()["failed"], 110},
		"incompatible, every transport a problem": {with(func(r *Report) {
			r.Transports = []Transport{{Name: "native", Problem: "x"}, {Name: "system", Problem: "not found"}}
		}), 110},
		"one kind": {with(oneKind), 110},
		"refused":  {with(func(r *Report) { r.Transports[1].Refused = "host_key_changed" }), 109},
		"refused by the store": {with(func(r *Report) {
			r.Transports[0].Refused, r.Transports[1].Refused = "host_key_type_prohibited", "host_key_type_prohibited"
		}), 109},
		"store": {with(func(r *Report) { r.StoreFailed, r.StoreCode = "permission denied", "host_key_trust_store_unavailable" }), 109},
		"store file": {with(func(r *Report) {
			r.StoreFailed, r.StoreCode = "host_key_directory_permission: ...", "host_key_directory_permission"
		}), 109},
		"not enrolled": {with(func(r *Report) { r.Transports[1].Refused = "host_key_not_enrolled" }), 109},
		"no algorithm for the stored type": {with(func(r *Report) {
			r.Transports[0].Refused, r.Transports[1].Refused = "ssh_algorithms_unavailable", "ssh_algorithms_unavailable"
		}), 2},
		"revoked": {with(revoked), 109},
		// The first red decides: a kind's row comes before the host keys.
		"kind, then revoked": {with(func(r *Report) { oneKind(r); revoked(r) }), 110},
		"incompatible":       {cases()["incompatible"], 110},
		"wide":               {cases()["wide"], 109},
	} {
		if got := c.r.Exit(); got != c.want {
			t.Errorf("%s: exit %d, want %d", name, got, c.want)
		}
	}
	// Each code the report can end on has its exit in the registry.
	for _, code := range []string{"connection_open_failed", "ssh_algorithm_negotiation_failed", "ssh_algorithms_unavailable", "host_key_changed", "host_key_not_enrolled", "host_key_type_prohibited", "host_key_trust_store_unavailable", "host_key_trust_store_permission", "host_key_trust_store_invalid", "host_key_trust_store_owner", "host_key_directory_permission", "host_key_directory_not_real", "host_key_directory_owner", "host_key_trust_store_entry_invalid", "host_key_revoked"} {
		if e, ok := errorcodes.Lookup(code); !ok || e.Exit == 0 {
			t.Errorf("%s: %+v %t", code, e, ok)
		}
	}
}

// colours is the style the colour tests read.
var colours = display.LineStyle{Enabled: true, Label: "blue", Warning: "orange", Error: "red", Muted: "gray", Target: "cyan", Address: "green"}

// TestLinesColoured: each colour rule. Red, bold: incompatible, failed and
// its reason, none in common, a store's refusal of a transport's host
// keys, revoked, and a store that could not be read. Orange, bold:
// changed, a transport's problem, the login part's, a key type not read,
// and a key skipped or whose query failed. Muted: no server-sig-algs. The headings take the
// label colour in bold, the device the target's, its address the
// address's. The words and the layout are the plain text's, with no
// escape written without colour.
func TestLinesColoured(t *testing.T) {
	refused := cases()["mock"]
	refused.Transports = []Transport{{Name: "native", Offered: offered("ssh-ed25519")}, {Name: "system", Refused: "host_key_changed"}}
	all := map[string]Report{"refused": refused}
	for name, r := range cases() {
		all[name] = r
	}
	red := func(s string) string { return display.ANSIStyle(s, "red", true, true) }
	orange := func(s string) string { return display.ANSIStyle(s, "orange", true, true) }
	wants := map[string][]string{
		"mock":         {display.ANSIStyle("router1", "cyan", true, true), display.ANSIStyle("192.0.2.10:22", "green", true, true), display.ANSIStyle("kex", "blue", true, true), display.ANSIStyle("host keys", "blue", true, true), display.ANSIStyle("login", "blue", true, true)},
		"failed":       {red("failed"), red("connect: timed out")},
		"incompatible": {red("incompatible"), red("none in common"), red("failed"), red("host_key_trust_store_permission: file mode is 0644"), orange("prohibited"), display.ANSIStyle("not sent", "gray", true, false), display.ANSIStyle("your keys", "blue", true, true)},
		"wide":         {orange("changed"), red("revoked"), orange("not found"), orange("OpenSSH not found"), display.ANSIStyle("not read", "gray", true, false), orange("prohibited"), orange("skipped"), orange("protected by a passphrase"), orange("failed"), orange("closed by the device")},
		"refused":      {red("host_key_changed")},
	}
	for name, r := range all {
		coloured, plain := r.Lines(colours), r.Lines(display.LineStyle{})
		if len(coloured) != len(plain) {
			t.Fatalf("%s: %d lines, %d plain", name, len(coloured), len(plain))
		}
		for i := range plain {
			if display.StripANSI(coloured[i]) != plain[i] || strings.Contains(plain[i], "\x1b") {
				t.Fatalf("%s line %d: %q, plain %q", name, i, coloured[i], plain[i])
			}
		}
		joined := strings.Join(coloured, "\n")
		for _, want := range wants[name] {
			if !strings.Contains(joined, want) {
				t.Errorf("%s: no %q in\n%s", name, want, joined)
			}
		}
		// Red means non-zero, and only red does.
		if hasRed := strings.Contains(joined, display.ANSIPrefix("red", true)); hasRed != (r.Exit() != 0) {
			t.Errorf("%s: red %t, exit %d", name, hasRed, r.Exit())
		}
		for _, plainWord := range []string{"ok", "new", "gone", "takes", "refused"} {
			if strings.Contains(joined, "m"+plainWord+"\x1b") {
				t.Errorf("%s: %s coloured", name, plainWord)
			}
		}
	}
}

// TestDeviceTextVisible: what the device or another program sends is shown
// with its control characters written out, so a line stays one line and
// acts on nothing: the version, the lists, the login part and its problem,
// a type not read, a transport's problem, a key's answer, the user, and
// the failure of a device not read.
func TestDeviceTextVisible(t *testing.T) {
	control := func(line string) bool {
		return strings.ContainsFunc(line, func(c rune) bool { return c < 0x20 || c == 0x7f })
	}
	r := cases()["mock"]
	r.Offer.Version = "Evil\x1b[2J"
	r.Offer.Lists = r.Offer.Lists.Clone()
	r.Offer.Lists[sshalgorithms.Kex] = []string{"mlkem768x25519-sha256", "x\ny"}
	r.Login = Login{Methods: []string{"publickey\a"}, SigAlgs: []string{"a\x1b]0;t\a"}}
	r.Unread = []native.Unread{{Type: "t\x7f", Why: "w\r"}}
	r.Transports = []Transport{r.Transports[0], {Name: "system", Problem: "ssh -Q\x1b[31m failed"}}
	r.User = "j\x1bsmith"
	r.KeysAsked, r.Keys = true, []Key{{Shown: "k\n", Answer: "failed", Why: "closed\x1b[2J"}, {Shown: "k2", Answer: "takes", Algorithm: "ssh-ed25519\a"}}
	problem := r
	problem.Login = Login{Problem: "no matching cipher\x1b[2J found"}
	failed := Report{Device: "router1", Address: "192.0.2.10:22", Failed: "version line: SSH-2.0-\x1b[2J"}
	for _, rr := range []Report{r, problem, failed} {
		for _, line := range rr.Lines(display.LineStyle{}) {
			if control(line) {
				t.Errorf("%q", line)
			}
		}
	}
	if got := r.Lines(display.LineStyle{})[0]; got != `router1  192.0.2.10:22  Evil\x1b[2J` {
		t.Errorf("%q", got)
	}
	for _, want := range []string{`closed\x1b[2J`, `no matching cipher\x1b[2J found`, `version line: SSH-2.0-\x1b[2J`, `ssh -Q\x1b[31m failed`, `j\x1bsmith`} {
		if !strings.Contains(text(r)+text(problem)+text(failed), want) {
			t.Errorf("no %q", want)
		}
	}
}

// TestRefusedHostKeysOnly: the store's refusal of a transport's host keys
// is its host-key row alone: its other kinds still show their choices.
func TestRefusedHostKeysOnly(t *testing.T) {
	r := cases()["mock"]
	r.Transports = []Transport{{Name: "native", Offered: offered(""), Refused: "host_key_changed"}, r.Transports[1]}
	out := text(r)
	for _, want := range []string{"kex\n  device   mlkem768x25519-sha256\n  native   mlkem768x25519-sha256\n", "host key\n  device   rsa-sha2-512 rsa-sha2-256 ecdsa-sha2-nistp256 ssh-ed25519\n  native   host_key_changed\n", "cipher\n  device   aes256-gcm@openssh.com\n  native   aes256-gcm@openssh.com\n", "  native   implicit (GCM)\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
}

// TestLoginLines: a device that takes the none request lists none as a
// method, plain; a device that sends no list shows not sent, muted, as
// one that sends no server-sig-algs.
func TestLoginLines(t *testing.T) {
	r := cases()["mock"]
	r.Login = Login{Methods: list("none"), SigAlgs: list("ssh-ed25519")}
	lines := r.Lines(colours)
	if got := lines[len(lines)-3:]; got[0] != "  user     jsmith" || got[1] != "  methods  none" || got[2] != "  keys     ssh-ed25519" {
		t.Fatalf("%q", got)
	}
	r.Login = Login{}
	lines = r.Lines(colours)
	muted := display.ANSIStyle("not sent", "gray", true, false)
	if got := lines[len(lines)-2:]; got[0] != "  methods  "+muted || got[1] != "  keys     "+muted {
		t.Fatalf("%q", got)
	}
}

// TestUserUnknownLines: a user not found is unknown and its code, orange,
// on the user row; the methods are still shown, and each key is skipped
// as other skipped keys are. Nothing turns red: the exit is the known
// user's.
func TestUserUnknownLines(t *testing.T) {
	r := cases()["mock"]
	r.UserUnknown = "credential_username_missing"
	r.Login = Login{Methods: list("password publickey keyboard-interactive")}
	r.KeysAsked, r.Keys = true, []Key{{Shown: "/home/jsmith/.ssh/id_ed25519", Answer: "skipped", Why: "user unknown"}}
	want := "\nlogin\n  user     unknown  credential_username_missing\n  methods  password publickey keyboard-interactive\n  keys     not sent\nyour keys\n  /home/jsmith/.ssh/id_ed25519  skipped  user unknown\n"
	if got := text(r); !strings.HasSuffix(got, want) {
		t.Fatalf("got\n%s\nwant the end\n%s", got, want)
	}
	orange := func(s string) string { return display.ANSIStyle(s, "orange", true, true) }
	coloured := r.Lines(colours)
	if got, want := coloured[len(coloured)-5], "  user     "+orange("unknown")+"  "+orange("credential_username_missing"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got, want := coloured[len(coloured)-1], "  /home/jsmith/.ssh/id_ed25519  "+orange("skipped")+"  "+orange("user unknown"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
	known := cases()["mock"]
	if r.Exit() != 0 || r.Exit() != known.Exit() || strings.Contains(strings.Join(coloured, "\n"), display.ANSIPrefix("red", true)) {
		t.Errorf("exit %d, the known user's %d", r.Exit(), known.Exit())
	}
	// A login part not read still names the user unknown.
	r.Login = Login{Problem: "OpenSSH not found"}
	if got, want := text(r), "\nlogin\n  user     unknown  credential_username_missing\n  methods  OpenSSH not found\n  keys     not read\n"; !strings.Contains(got, want) {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
