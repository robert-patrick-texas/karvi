package sshcheck

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
)

// The store-*.golden and scope*.golden files are laid out by a script
// from each case's data, not by this package: scope and scope-replace are
// the mock-up's two scope blocks, byte for byte.

// row is a host-key row.
func row(keyType, fp string, state hostkey.KeyState) hostkey.KeyRow {
	return hostkey.KeyRow{Type: keyType, Fingerprint: fp, State: state}
}

// reached is a device every transport reaches, as the mock's router1, with
// rows as its host keys; Stored as rows say.
func reached(device string, rows ...hostkey.KeyRow) Report {
	r := cases()["mock"]
	r.Device, r.HostKeys = device, rows
	for _, k := range rows {
		r.Stored = r.Stored || (k.State != hostkey.KeyNew && k.State != hostkey.KeyRevoked)
	}
	return r
}

// refused is r with each transport's host keys refused by the store with
// code; by its own host-key list each still matches the device.
func refused(r Report, code string) Report {
	own := list("ssh-ed25519 ecdsa-sha2-nistp256")
	r.Transports = []Transport{{Name: "native", Offered: offered(""), HostKeyOffer: own, Refused: code}, {Name: "system", Offered: offered(""), HostKeyOffer: own, Refused: code}}
	return r
}

func storeCases() map[string]Report {
	enrolled := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyOK))
	enrolled.Store = &StorePart{Added: []hostkey.Change{{Type: "ssh-rsa", Fingerprint: fpRSA}}}
	replaced := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyOK))
	replaced.Store = &StorePart{Replace: true, Added: []hostkey.Change{{Type: "ssh-rsa", Fingerprint: fpRSA}}, Removed: []hostkey.Change{{Type: "ecdsa-sha2-nistp256", Fingerprint: fpECDSA}}}
	unchanged := refused(reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyChanged), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyOK)), "host_key_changed")
	unchanged.Transports[0].Offered, unchanged.Transports[1].Offered = offered("ssh-ed25519"), offered("ssh-ed25519")
	unchanged.Store = Applied(hostkey.Outcome{Err: &hostkey.Error{Code: "host_key_changed", Host: "router1", Path: "/srv/kh", Err: errors.New("ssh-ed25519 changed; use --replace")}}, false)
	nochange := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyOK))
	nochange.Store = &StorePart{Replace: true}
	failed := cases()["failed"]
	failed.Store = &StorePart{Code: "connection_open_failed", Why: "device not read"}
	return map[string]Report{"store-enrolled": enrolled, "store-replaced": replaced, "store-unchanged": unchanged, "store-nochange": nochange, "store-failed": failed}
}

// TestStorePartAsTheGoldens: with --enroll or --replace one device's
// report ends with the store part: a row for each key added and removed,
// or unchanged and why, or no change. A device not read is its line, then
// the store part.
func TestStorePartAsTheGoldens(t *testing.T) {
	for name, r := range storeCases() {
		if got, want := text(r), golden(t, name); got != want {
			t.Errorf("%s: got\n%s\nwant\n%s", name, got, want)
		}
	}
}

// TestStorePartColoured: unchanged and its reason red, no change muted,
// the heading the label's; added and removed plain.
func TestStorePartColoured(t *testing.T) {
	c := storeCases()
	red := func(s string) string { return display.ANSIStyle(s, "red", true, true) }
	for name, want := range map[string]string{
		"store-unchanged": red("unchanged") + "  " + red("host_key_changed: ssh-ed25519 changed; use --replace"),
		"store-nochange":  display.ANSIStyle("no change", "gray", true, false),
		"store-replaced":  display.ANSIStyle("store", "blue", true, true) + "\n  added    ssh-rsa",
	} {
		if joined := strings.Join(c[name].Lines(colours), "\n"); !strings.Contains(joined, want) {
			t.Errorf("%s: no %q in\n%s", name, want, joined)
		}
	}
}

// TestStoreExit: a store part that left the lines as they were is red,
// and sets the exit when nothing before it is red: its code's. A store
// part that changed them, or needed no change, exits as the report does.
func TestStoreExit(t *testing.T) {
	c := storeCases()
	for name, want := range map[string]int{"store-enrolled": 0, "store-replaced": 0, "store-nochange": 0, "store-unchanged": 109, "store-failed": 110} {
		if got := c[name].Exit(); got != want {
			t.Errorf("%s: exit %d, want %d", name, got, want)
		}
	}
	notRead := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	notRead.Store = &StorePart{Code: "host_key_not_read", Why: "host_key_not_read: ssh-rsa not read"}
	shared := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	shared.Store = &StorePart{Code: "host_key_line_shared"}
	for r, want := range map[*Report]int{&notRead: 110, &shared: 109} {
		if got := r.Exit(); got != want {
			t.Errorf("%s: exit %d, want %d", r.Store.Code, got, want)
		}
	}
}

func scopeCases() map[string][]Report {
	ok := func(name string) Report { return reached(name, row("ssh-ed25519", fpEd, hostkey.KeyOK)) }
	router2 := reached("router2", row("ssh-ed25519", fpEd, hostkey.KeyNew), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyGone))
	router2.Transports = []Transport{{Name: "native", Offered: offered(""), Refused: "host_key_changed"}, {Name: "system", Offered: offered("ssh-ed25519")}}
	router3 := reached("router3", row("ssh-ed25519", fpEd, hostkey.KeyNew), row("ssh-rsa", fpRSA, hostkey.KeyNew))
	router4 := reached("router4", row("ssh-rsa", fpRSA, hostkey.KeyOK))
	router4.Offer = Offer{Version: "Cisco-1.25", Lists: lists(list("diffie-hellman-group1-sha1"), list("ssh-rsa"), list("aes256-ctr"), list("hmac-sha2-256"))}
	router4.Transports = []Transport{{Name: "native", Offered: offered("ssh-rsa")}, {Name: "system", Offered: offered("ssh-rsa")}}
	router5 := Report{Device: "router5", Address: "192.0.2.15:22", Failed: "connect: timed out"}
	scope := []Report{ok("router1"), router2, router3, router4, router5}

	replace := func(r Report, part StorePart) Report {
		part.Replace = true
		r.Store = &part
		return r
	}
	replaced2 := reached("router2", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	replaced3 := reached("router3", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyOK))
	scopeReplace := []Report{
		replace(ok("router1"), StorePart{}),
		replace(replaced2, StorePart{Added: []hostkey.Change{{Type: "ssh-ed25519", Fingerprint: fpEd}}, Removed: []hostkey.Change{{Type: "ecdsa-sha2-nistp256", Fingerprint: fpECDSA}}}),
		replace(replaced3, StorePart{Added: []hostkey.Change{{Type: "ssh-ed25519", Fingerprint: fpEd}, {Type: "ssh-rsa", Fingerprint: fpRSA}}}),
		replace(router4, StorePart{}),
		replace(router5, StorePart{Code: "connection_open_failed", Why: "device not read"}),
	}

	enrolled := reached("[router1]:2222", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyOK))
	enrolled.Store = &StorePart{Added: []hostkey.Change{{Type: "ssh-rsa", Fingerprint: fpRSA}}}
	// A revoked or changed key of a type no transport chooses: a transport
	// still reaches the device. (Where each refuses it, the line is no
	// match, its detail the code.)
	revoked := reached("router2", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyRevoked))
	revoked.Store = Applied(hostkey.Outcome{Err: &hostkey.Error{Code: "host_key_revoked", Err: errors.New("presented=ssh-rsa " + fpRSA)}}, false)
	notRead := reached("router3", row("ssh-rsa", fpRSA, hostkey.KeyNew))
	notRead.Unread = []native.Unread{{Type: "ssh-ed25519", Why: "handshake failed"}}
	changed := reached("router4", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyChanged))
	changed.Store = Applied(hostkey.Outcome{Err: &hostkey.Error{Code: "host_key_changed", Err: errors.New("ecdsa-sha2-nistp256 changed; use --replace")}}, false)
	okNew := reached("router5", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ssh-rsa", fpRSA, hostkey.KeyNew))
	okNew.Unread = []native.Unread{{Type: "sk-ssh-ed25519@openssh.com", Why: native.UnreadProhibited}}
	okNew.Store = &StorePart{}
	storeFailed := reached("router6")
	storeFailed.StoreFailed, storeFailed.StoreCode = "host_key_trust_store_permission: file mode is 0644", "host_key_trust_store_permission"
	prohibited := refused(reached("router7", row("ssh-ed25519", fpEd, hostkey.KeyNew)), "host_key_type_prohibited")
	prohibited.Stored, prohibited.Unread, prohibited.Store = true, []native.Unread{{Type: "ssh-dss", Why: native.UnreadProhibited}}, &StorePart{}
	noCipher := reached("router8", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	noCipher.Offer.Lists = noCipher.Offer.Lists.Clone()
	noCipher.Offer.Lists[sshalgorithms.Ciphers] = list("3des-cbc")
	noCipher.Store = &StorePart{}
	states := []Report{enrolled, revoked, notRead, changed, okNew, storeFailed, prohibited, noCipher}
	// The parts --enroll gives a device it does not update.
	for _, i := range []int{2, 5} {
		_, part := Reading{}.Update(states[i], false)
		states[i].Store = part
	}
	return map[string][]Report{"scope": scope, "scope-replace": scopeReplace, "scope-states": states}
}

func scopeText(reports []Report) string {
	return strings.Join(ScopeLines(reports, display.LineStyle{}), "\n") + "\n"
}

// TestScopeLinesAsTheGoldens: more than one device is a line each, in the
// reports' order, NAME STATE DETAIL, each column as wide as its widest
// cell and a gap, then the count line: mock.txt's two scope blocks byte
// for byte, and the other states.
func TestScopeLinesAsTheGoldens(t *testing.T) {
	for name, reports := range scopeCases() {
		if got, want := scopeText(reports), golden(t, name); got != want {
			t.Errorf("%s: got\n%s\nwant\n%s", name, got, want)
		}
	}
}

// TestScopeState: the state is the first that applies, and its detail.
func TestScopeState(t *testing.T) {
	ed := row("ssh-ed25519", fpEd, hostkey.KeyOK)
	noOffer := reached("router1")
	noOffer.Unread = []native.Unread{{Type: "ssh-mldsa-44", Why: native.UnreadCantRead}}
	gone := reached("router1", ed, row("ssh-rsa", fpRSA, hostkey.KeyGone))
	gone.Unread = []native.Unread{{Type: "ssh-mldsa-44", Why: native.UnreadCantRead}}
	// A stored type the scan did not read keeps the device from new.
	storedUnread := reached("router1", row("ssh-rsa", fpRSA, hostkey.KeyNew))
	storedUnread.Stored = true
	twoRevoked := reached("router1", row("ssh-rsa", fpRSA, hostkey.KeyRevoked), row("ssh-ed25519", fpEd, hostkey.KeyRevoked))
	failedFirst := cases()["failed"]
	// No match: the first kind no transport has a choice on, past a
	// transport that offers nothing.
	cipher := reached("router1", ed)
	cipher.Offer.Lists = cipher.Offer.Lists.Clone()
	cipher.Offer.Lists[sshalgorithms.Ciphers] = list("3des-cbc blowfish-cbc")
	cipher.Transports[1] = Transport{Name: "system", Problem: "not found"}
	// Neither transport offers: the first row that is not plain.
	neither := reached("router1", ed)
	neither.Transports = []Transport{{Name: "native", Problem: "x"}, {Name: "system", Problem: "not found"}}
	for _, c := range []struct {
		r             Report
		state, detail string
	}{
		{noOffer, "new", "no stored keys; ssh-mldsa-44 not read"},
		{gone, "changed", "ssh-rsa gone; ssh-mldsa-44 not read"},
		{storedUnread, "ok", "ssh-rsa new"},
		{twoRevoked, "revoked", "ssh-rsa revoked; ssh-ed25519 revoked"},
		{failedFirst, "failed", "connect: timed out"},
		{cipher, "no match", "cipher: device offers 3des-cbc, blowfish-cbc"},
		{neither, "no match", "kex: x"},
	} {
		if state, detail := c.r.scopeState(); state != c.state || detail != c.detail {
			t.Errorf("%q %q, want %q %q", state, detail, c.state, c.detail)
		}
	}
}

// TestScopeLinesColoured: a line is red when its device is red (its
// report exits non-zero, a store left unchanged among the reasons);
// otherwise changed is orange and the rest plain. The count line is
// plain; without colour no escape is written.
func TestScopeLinesColoured(t *testing.T) {
	changed := reached("router8", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyChanged))
	reports := append(scopeCases()["scope-states"], changed)
	coloured, plain := ScopeLines(reports, colours), ScopeLines(reports, display.LineStyle{})
	for i, r := range reports {
		line := coloured[i]
		if display.StripANSI(line) != plain[i] || strings.Contains(plain[i], "\x1b") {
			t.Fatalf("line %d: %q, plain %q", i, line, plain[i])
		}
		red, orange := display.ANSIPrefix("red", true), display.ANSIPrefix("orange", true)
		switch state, _ := r.scopeState(); {
		case r.Exit() != 0:
			if !strings.HasPrefix(line, red) || strings.Contains(line, orange) {
				t.Errorf("%s: not red: %q", r.Device, line)
			}
		case state == "changed":
			if !strings.HasPrefix(line, orange) || strings.Contains(line, red) {
				t.Errorf("%s: not orange: %q", r.Device, line)
			}
		default:
			if strings.Contains(line, "\x1b") {
				t.Errorf("%s: coloured: %q", r.Device, line)
			}
		}
	}
	if last := coloured[len(coloured)-1]; strings.Contains(last, "\x1b") || !strings.HasPrefix(last, "9 devices: ") {
		t.Errorf("count line %q", last)
	}
}

// TestScopeDeviceTextVisible: what the device sends is shown with its
// control characters written out, and a list it sends is cut: at most
// four names, each at most 64 characters.
func TestScopeDeviceTextVisible(t *testing.T) {
	failed := Report{Device: "router1", Address: "192.0.2.10:22", Failed: "version line: SSH-2.0-\x1b[2J"}
	many := reached("router2")
	many.Unread = nil
	for _, name := range []string{"a\x1b", "b", "c", "d", "e", strings.Repeat("x", 100)} {
		many.Unread = append(many.Unread, native.Unread{Type: name, Why: native.UnreadCantRead})
	}
	nomatch := reached("router3", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	nomatch.Offer.Lists = nomatch.Offer.Lists.Clone()
	nomatch.Offer.Lists[sshalgorithms.Kex] = list("k1 k2 k3 k4 k5")
	lines := ScopeLines([]Report{failed, many, nomatch}, display.LineStyle{})
	for _, line := range lines {
		if strings.ContainsFunc(line, func(c rune) bool { return c < 0x20 || c == 0x7f }) {
			t.Errorf("%q", line)
		}
	}
	for i, want := range []string{
		`router1  failed    version line: SSH-2.0-\x1b[2J`,
		`router2  new       no stored keys; a\x1b not read; b not read; c not read; d not read; …`,
		"router3  no match  kex: device offers k1, k2, k3, k4, …",
	} {
		if lines[i] != want {
			t.Errorf("line %d: %q, want %q", i, lines[i], want)
		}
	}
	if got := bounded([]string{strings.Repeat("x", 100)}, ", "); got != strings.Repeat("x", 63)+"…" {
		t.Errorf("%q", got)
	}
}

// TestUpdate: the store change asked of a device: its name and port as
// the store keys it, every key it presented, and --replace or not; no
// type is kept (choice 6, revised: --replace removes every stored line of
// the device, a type x/crypto cannot read included). A device whose offer
// or store was not read, a type not read for a failure, or a device whose
// scan read no key and left no type unread asks none: the part says why.
func TestUpdate(t *testing.T) {
	presented := []hostkey.Presented{{Type: "ssh-ed25519", Wire: []byte("e")}}
	g := Reading{target: router1, presented: presented}
	r := reached("[router1]:2222", row("ssh-ed25519", fpEd, hostkey.KeyNew))
	r.Unread = []native.Unread{{Type: "ssh-mldsa-44", Why: native.UnreadCantRead}, {Type: "ssh-dss", Why: native.UnreadProhibited}, {Type: "ssh-mldsa-65", Why: native.UnreadCantRead}}
	for _, replace := range []bool{false, true} {
		u, part := g.Update(r, replace)
		want := hostkey.Update{Host: "router1", Port: 2222, Presented: presented, Replace: replace}
		if part != nil || !reflect.DeepEqual(u, want) {
			t.Errorf("replace %t: %+v %+v", replace, u, part)
		}
	}
	// Nothing presented but a type x/crypto cannot read: --replace still
	// asks, and removes the device's lines.
	cantRead := Reading{target: router1}
	if u, part := cantRead.Update(r, true); part != nil || !reflect.DeepEqual(u, hostkey.Update{Host: "router1", Port: 2222, Replace: true}) {
		t.Errorf("can't read: %+v %+v", u, part)
	}
	notRead := r
	notRead.Unread = append(append([]native.Unread(nil), r.Unread...), native.Unread{Type: "ssh-rsa", Why: "handshake failed"}, native.Unread{Type: "ecdsa-sha2-nistp256", Why: "closed by the device"})
	storeFailed := r
	storeFailed.StoreFailed, storeFailed.StoreCode = "host_key_trust_store_permission: file mode is 0644", "host_key_trust_store_permission"
	noKey := r
	noKey.HostKeys, noKey.Unread = nil, nil
	for _, c := range []struct {
		g    Reading
		r    Report
		want StorePart
	}{
		{g, cases()["failed"], StorePart{Code: "connection_open_failed", Why: "device not read"}},
		{g, storeFailed, StorePart{Code: "host_key_trust_store_permission", Why: "store failed"}},
		{g, notRead, StorePart{Code: "host_key_not_read", Why: "host_key_not_read: ssh-rsa, ecdsa-sha2-nistp256 not read"}},
		{Reading{target: router1}, noKey, StorePart{Code: "host_key_not_read", Why: "no key read"}},
	} {
		if u, part := c.g.Update(c.r, true); part == nil || !reflect.DeepEqual(*part, c.want) || !reflect.DeepEqual(u, hostkey.Update{}) {
			t.Errorf("%+v %+v, want %+v", u, part, c.want)
		}
	}
}

// TestApplied: what Apply did is the store part: the keys added and
// removed; a refusal its code, the reason without the store's path, and
// on the line a few words; a store Apply could not make, read, or write
// is every device's code alone (the error prints once).
func TestApplied(t *testing.T) {
	added := []hostkey.Change{{Type: "ssh-rsa", Fingerprint: fpRSA}}
	if part := Applied(hostkey.Outcome{Added: added}, true); !reflect.DeepEqual(*part, StorePart{Replace: true, Added: added}) || !part.Changed() {
		t.Errorf("%+v", part)
	}
	if part := Applied(hostkey.Outcome{}, false); !reflect.DeepEqual(*part, StorePart{}) || part.Changed() {
		t.Errorf("%+v", part)
	}
	for code, short := range map[string]string{"host_key_changed": "use --replace", "host_key_line_shared": "shared line", "host_key_revoked": "", "host_key_enrollment_empty": "host_key_enrollment_empty"} {
		part := Applied(hostkey.Outcome{Err: &hostkey.Error{Code: code, Host: "router1", Path: "/srv/karvi/known_hosts", Err: errors.New("why")}}, false)
		if !reflect.DeepEqual(*part, StorePart{Code: code, Why: code + ": why", Short: short}) {
			t.Errorf("%s: %+v", code, part)
		}
	}
	err := &hostkey.Error{Code: "host_key_trust_store_permission", Path: "/srv/karvi/known_hosts", Err: errors.New("file mode is 0644")}
	if part := StoreError(err); !reflect.DeepEqual(*part, StorePart{Code: "host_key_trust_store_permission", Why: "host_key_trust_store_permission"}) {
		t.Errorf("%+v", part)
	}
	if part := StoreError(errors.New("plain")); part.Code != "host_key_trust_store_unavailable" {
		t.Errorf("%+v", part)
	}
	for _, code := range []string{"host_key_line_shared", "host_key_not_read", "connection_open_failed"} {
		if _, ok := errorcodes.Lookup(code); !ok {
			t.Errorf("%s not registered", code)
		}
	}
}

// TestNoMatchIsTheLists: no match means the algorithm lists, never the
// store (choice 12). A device whose host keys every transport's store
// refuses still matches by its lists: the refusal stays a red row with its
// code and exit, and the device line shows the key state, red: on the one
// device's first line in place of no match, and on the scope line.
func TestNoMatchIsTheLists(t *testing.T) {
	for _, c := range []struct {
		code, state string
		rows        []hostkey.KeyRow
	}{
		{"host_key_changed", "changed", []hostkey.KeyRow{row("ssh-ed25519", fpEd, hostkey.KeyNew), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyGone)}},
		{"host_key_revoked", "revoked", []hostkey.KeyRow{row("ssh-ed25519", fpEd, hostkey.KeyRevoked)}},
		{"host_key_not_enrolled", "new", []hostkey.KeyRow{row("ssh-ed25519", fpEd, hostkey.KeyNew)}},
		// Every stored type prohibited: no key state of its own, never ok
		// in red.
		{"host_key_type_prohibited", "prohibited", []hostkey.KeyRow{row("ssh-ed25519", fpEd, hostkey.KeyNew)}},
	} {
		r := reached("router1", c.rows...)
		if c.code == "host_key_type_prohibited" {
			r.Stored, r.Unread = true, []native.Unread{{Type: "ssh-dss", Why: native.UnreadProhibited}}
		}
		// The store narrows each host-key list to nothing the device offers;
		// the transports' own lists hold its ssh-ed25519.
		r.Transports = []Transport{
			{Name: "native", Offered: offered("ecdsa-sha2-nistp256"), HostKeyOffer: list("ssh-ed25519 ecdsa-sha2-nistp256"), Refused: c.code},
			{Name: "system", Offered: offered("ecdsa-sha2-nistp256"), HostKeyOffer: list("ssh-ed25519 ecdsa-sha2-nistp256"), Refused: c.code},
		}
		if !r.Matches(r.Transports[0]) || r.NoMatch() || r.Exit() != 109 {
			t.Errorf("%s: matches %t, no match %t, exit %d", c.code, r.Matches(r.Transports[0]), r.NoMatch(), r.Exit())
		}
		lines := r.Lines(colours)
		if want := display.ANSIStyle("router1", "cyan", true, true) + "  " + display.ANSIStyle("192.0.2.10:22", "green", true, true) + "  OpenSSH_10.2p1  " + display.ANSIStyle(c.state, "red", true, true); lines[0] != want {
			t.Errorf("%s: head %q, want %q", c.code, lines[0], want)
		}
		if !strings.Contains(strings.Join(lines, "\n"), "\n  native   "+display.ANSIStyle(c.code, "red", true, true)+"\n") {
			t.Errorf("%s: no red row\n%s", c.code, strings.Join(lines, "\n"))
		}
		if state, _ := r.scopeState(); state != c.state {
			t.Errorf("%s: state %q", c.code, state)
		}
		if c.code == "host_key_type_prohibited" {
			if _, detail := r.scopeState(); detail != "ssh-ed25519 new; ssh-dss not read" {
				t.Errorf("%s: detail %q", c.code, detail)
			}
		}
		if line := ScopeLines([]Report{r, r}, colours)[0]; !strings.HasPrefix(line, display.ANSIPrefix("red", true)) {
			t.Errorf("%s: line %q not red", c.code, line)
		}
	}
	// One transport refused as prohibited beside one the store takes: the
	// head shows no state; the line is prohibited, red.
	one := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	one.Transports[1].Refused = "host_key_type_prohibited"
	if head := one.Lines(display.LineStyle{})[0]; head != "router1  192.0.2.10:22  OpenSSH_10.2p1" {
		t.Errorf("head %q", head)
	}
	if line := ScopeLines([]Report{one, one}, colours)[0]; !strings.HasPrefix(line, display.ANSIPrefix("red", true)) || display.StripANSI(line) != "router1  prohibited" {
		t.Errorf("line %q", line)
	}
	// One transport the store refuses beside one it takes: the head shows
	// no state.
	r := reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyChanged))
	r.Transports[1].Refused = "host_key_changed"
	if head := r.Lines(display.LineStyle{})[0]; head != "router1  192.0.2.10:22  OpenSSH_10.2p1" {
		t.Errorf("head %q", head)
	}
	// No match by the lists still is: the device offers no cipher either
	// transport has, whatever the store says.
	r = reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyOK))
	r.Offer.Lists = r.Offer.Lists.Clone()
	r.Offer.Lists[sshalgorithms.Ciphers] = list("3des-cbc")
	if !r.NoMatch() || r.Lines(display.LineStyle{})[0] != "router1  192.0.2.10:22  OpenSSH_10.2p1  no match" {
		t.Errorf("no match %t %q", r.NoMatch(), r.Lines(display.LineStyle{})[0])
	}
}

// TestStateFromTheRefusal: never ok in red (Reviewer 1, finding 1). Where
// no key state applies but the store refuses a transport, the state is the
// refusal's: host_key_changed changed, host_key_not_enrolled new;
// host_key_type_prohibited is prohibited by its own rule. The detail
// stays ok's, the line red, and where every transport that matches is
// refused the first line shows it too.
func TestStateFromTheRefusal(t *testing.T) {
	for code, state := range map[string]string{"host_key_changed": "changed", "host_key_not_enrolled": "new", "host_key_type_prohibited": "prohibited"} {
		// The site prohibits ssh-rsa, the store holds an RSA key the scan
		// could not read, and the device presents a new ed25519 key.
		r := refused(reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyNew)), code)
		r.Stored, r.Unread = true, []native.Unread{{Type: "ssh-rsa", Why: native.UnreadProhibited}}
		if got, detail := r.scopeState(); got != state || detail != "ssh-ed25519 new; ssh-rsa not read" {
			t.Errorf("%s: %q %q", code, got, detail)
		}
		if line := ScopeLines([]Report{r, r}, colours)[0]; !strings.HasPrefix(line, display.ANSIPrefix("red", true)) {
			t.Errorf("%s: %q not red", code, line)
		}
		if head := r.Lines(display.LineStyle{})[0]; head != "router1  192.0.2.10:22  OpenSSH_10.2p1  "+state {
			t.Errorf("%s: head %q", code, head)
		}
	}
}

// TestProhibitedBeforeChanged: the state order decides (M05): a device the
// store refuses as prohibited that also has a changed or a gone row is
// prohibited, its detail ok's.
func TestProhibitedBeforeChanged(t *testing.T) {
	for _, k := range []hostkey.KeyRow{row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyChanged), row("ecdsa-sha2-nistp256", fpECDSA, hostkey.KeyGone)} {
		r := refused(reached("router1", row("ssh-ed25519", fpEd, hostkey.KeyNew), k), "host_key_type_prohibited")
		if state, detail := r.scopeState(); state != "prohibited" || detail != "ssh-ed25519 new" {
			t.Errorf("%s: %q %q", k.State, state, detail)
		}
	}
}

// TestBoundedFour: a list of exactly four names shows whole, with no
// ellipsis (M07); a fifth is cut.
func TestBoundedFour(t *testing.T) {
	if got := bounded(list("a b c d"), ", "); got != "a, b, c, d" {
		t.Errorf("%q", got)
	}
	if got := bounded(list("a b c d e"), ", "); got != "a, b, c, d, …" {
		t.Errorf("%q", got)
	}
}
