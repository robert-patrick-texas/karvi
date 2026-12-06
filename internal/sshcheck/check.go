// Package sshcheck is karvi ssh check: what one device offers in SSH,
// what each transport would choose from it, its host keys against the
// trust store, and what it allows at login. It stops before any key or
// password is tried, and writes nothing. Gather reads the device; Lines
// lays the answers out.
package sshcheck

import (
	"cmp"
	"slices"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
)

// Report is what ssh check shows of one device.
type Report struct {
	// Device is the device's name as the store holds it
	// (hostkey.Identity): router1, or [router1]:2222 on another port.
	Device string
	// Address is the address and port reached: 192.0.2.10:22.
	Address string
	// Failed says why the device's offer could not be read, in ReadOffer's
	// few words; "" when it was. A report that failed holds nothing more.
	Failed string
	Offer  Offer
	// Transports are native and system, in that order.
	Transports []Transport
	// HostKeys are the keys the device presented against the store
	// (hostkey.Compare), then the stored types it did not present.
	HostKeys []hostkey.KeyRow
	// Unread are the host-key types the device offers that were not read,
	// and why.
	Unread []native.Unread
	// StoreFailed says why a run would refuse the store or why it could
	// not be read, StoreCode its code; "" when neither.
	StoreFailed, StoreCode string
	// User is the user the login probe and --keys asked as.
	User  string
	Login Login
	// KeysAsked is --keys: Keys are then the operator's keys and the
	// device's answers.
	KeysAsked bool
	Keys      []Key
}

// Transport is one transport's offer to the device.
type Transport struct {
	Name string
	// Problem says in few words why the transport offers nothing, such
	// as an OpenSSH not found; "" when it offers.
	Problem string
	// Offered is its offer by kind, the host-key list as the store
	// narrows it for the device.
	Offered sshalgorithms.Lists
	// Refused is the store's refusal of its host-key offer, an error code
	// such as host_key_changed; "" when none.
	Refused string
}

// Login is what the device allows at login: its methods (none among them
// when it takes the none request) and its server-sig-algs (nil when it
// sends none), or the Problem that kept them from being read.
type Login struct {
	Methods, SigAlgs []string
	Problem          string
}

// Key is one of the operator's keys, Shown as configured, and the
// device's answer: takes (with the Algorithm it named), refused, skipped,
// or failed (the query failed), with Why.
type Key struct {
	Shown, Answer, Why, Algorithm string
}

// kinds are the lists in the order SSH negotiates them, with their
// headings.
var kinds = []struct {
	kind    sshalgorithms.Kind
	heading string
}{{sshalgorithms.Kex, "kex"}, {sshalgorithms.HostKey, "host key"}, {sshalgorithms.Ciphers, "cipher"}, {sshalgorithms.MACs, "mac"}}

// The words the report shows of its own.
const (
	noneInCommon = "none in common"
	noMatch      = "no match"
	failedWord   = "failed"
	notSent      = "not sent"
	notRead      = "not read"
	noneFound    = "none found"
	keysTitle    = "your keys"
)

const (
	gap    = 2  // between columns
	indent = 2  // a row under its heading
	wrapAt = 80 // a list's width
)

// Choice is t's choice for kind by SSH's rule: the first name of its
// offer that the device offers too. Under an AEAD cipher the MAC is
// implicit: GCM's or Poly1305's. "" when no name is in common.
func (r Report) Choice(t Transport, kind sshalgorithms.Kind) string {
	if kind == sshalgorithms.MACs {
		switch cipher := r.Choice(t, sshalgorithms.Ciphers); {
		case strings.Contains(cipher, "-gcm"):
			return "implicit (GCM)"
		case strings.HasPrefix(cipher, "chacha20-poly1305"):
			return "implicit (Poly1305)"
		}
	}
	for _, name := range t.Offered[kind] {
		if slices.Contains(r.Offer.Lists[kind], name) {
			return name
		}
	}
	return ""
}

// Matches says whether t can reach the device: it offers, the store takes
// its host keys, and it has a choice on every kind, so each of its rows
// shows plain.
func (r Report) Matches(t Transport) bool {
	for _, k := range kinds {
		if _, role := r.row(t, k.kind); role != "" {
			return false
		}
	}
	return true
}

// NoMatch says that no transport can reach the device.
func (r Report) NoMatch() bool {
	return r.Failed == "" && !slices.ContainsFunc(r.Transports, r.Matches)
}

// Exit is the check's exit status: 0 when nothing shows red, else the
// registry's exit for the code of the first red (firstRed), as a run
// exits for the same failure.
func (r Report) Exit() int {
	if code := r.firstRed(); code != "" {
		e, _ := errorcodes.Lookup(code)
		return e.Exit
	}
	return 0
}

// firstRed is the code of the report's first red, in its order: the
// device line, each kind's rows, the host keys; "" when nothing is red.
// A device not read is connection_open_failed. None in common, or no
// match with no red row (every transport has a problem), is
// ssh_algorithm_negotiation_failed. The store's refusal of a transport's
// host keys is its own code.
func (r Report) firstRed() string {
	if r.Failed != "" {
		return "connection_open_failed"
	}
	for _, k := range kinds {
		for _, t := range r.Transports {
			switch text, role := r.row(t, k.kind); {
			case role != "error":
			case text == noneInCommon:
				return "ssh_algorithm_negotiation_failed"
			default:
				return text
			}
		}
	}
	if r.NoMatch() {
		return "ssh_algorithm_negotiation_failed"
	}
	if r.StoreFailed != "" {
		return cmp.Or(r.StoreCode, "host_key_trust_store_unavailable")
	}
	for _, k := range r.HostKeys {
		if k.State == hostkey.KeyRevoked {
			return "host_key_revoked"
		}
	}
	return ""
}

// row is t's row for kind: its problem, the store's refusal, its choice,
// or none in common, and the role it is shown in.
func (r Report) row(t Transport, kind sshalgorithms.Kind) (text, role string) {
	switch {
	case t.Problem != "":
		return t.Problem, "warning"
	case kind == sshalgorithms.HostKey && t.Refused != "":
		return t.Refused, "error"
	}
	if choice := r.Choice(t, kind); choice != "" {
		return choice, ""
	}
	return noneInCommon, "error"
}

// Lines are the report's lines, each trimmed at its right: the device
// line; for each kind the device's list and each transport's choice; the
// host keys; the login part, the user asked as first; with --keys the
// operator's keys. A list
// wraps at 80 columns under its first name. Every column is as wide as
// its widest cell. Text from the device is made visible (termtext.Visible)
// before it is laid out.
func (r Report) Lines(style display.LineStyle) []string {
	v := termtext.Visible
	var out []string
	render := func(cells ...display.Cell) { out = append(out, style.Cells(cells...)) }
	// word is a cell as wide as its text and a gap.
	word := func(text, role string) display.Cell {
		return display.Cell{Text: text, Width: display.VisibleWidth(text) + gap, Role: role}
	}
	head := []display.Cell{word(v(r.Device), "target"), word(r.Address, "address")}
	if r.Failed != "" {
		render(append(head, word(failedWord, "error"), word(v(r.Failed), "error"))...)
		return out
	}
	if version := v(r.Offer.Version); version != "" {
		head = append(head, word(version, ""))
	}
	if r.NoMatch() {
		head = append(head, word(noMatch, "error"))
	}
	render(head...)

	labelW := max(len("device"), len("methods"), len("keys"))
	for _, t := range r.Transports {
		labelW = max(labelW, display.VisibleWidth(t.Name))
	}
	labelW += gap
	// wrapped is a row of words after label in a column width wide,
	// wrapped at wrapAt under its first word; labelled is one under the
	// rows' label column, the label plain.
	wrapped := func(label string, width int, labelRole string, words []string, role string) {
		for i, line := range display.WrapWords(words, wrapAt-indent-width) {
			if i > 0 {
				label = ""
			}
			render(display.Cell{Width: indent}, display.Cell{Text: label, Width: width, Role: labelRole}, display.Cell{Text: strings.Join(line, " "), Role: role})
		}
	}
	labelled := func(label string, words []string, role string) { wrapped(label, labelW, "", words, role) }
	visible := func(names []string) []string {
		out := make([]string, len(names))
		for i, name := range names {
			out[i] = v(name)
		}
		return out
	}
	for _, k := range kinds {
		render(display.Cell{Text: k.heading, Role: "label"})
		labelled("device", visible(r.Offer.Lists[k.kind]), "")
		for _, t := range r.Transports {
			text, role := r.row(t, k.kind)
			labelled(t.Name, []string{v(text)}, role)
		}
	}

	// table lays rows out under a heading: each column as wide as its
	// widest cell and a gap. A row's last cell is not measured.
	table := func(rows [][]display.Cell) {
		widths := map[int]int{}
		for _, row := range rows {
			for i, c := range row[:len(row)-1] {
				widths[i] = max(widths[i], display.VisibleWidth(c.Text))
			}
		}
		for _, row := range rows {
			for i := range row[:len(row)-1] {
				row[i].Width = widths[i] + gap
			}
			render(append([]display.Cell{{Width: indent}}, row...)...)
		}
	}

	render(display.Cell{Text: "host keys", Role: "label"})
	// A store refused or not read is a line of its own, and compares no
	// key; the types not read follow it.
	if r.StoreFailed != "" {
		wrapped(failedWord, len(failedWord)+gap, "error", strings.Fields(v(r.StoreFailed)), "error")
	}
	var rows [][]display.Cell
	for _, k := range r.HostKeys {
		rows = append(rows, []display.Cell{{Text: k.Type}, {Text: k.Fingerprint}, {Text: string(k.State), Role: stateRole(k.State)}})
	}
	for _, u := range r.Unread {
		rows = append(rows, []display.Cell{{Text: v(u.Type)}, {Text: v(u.Why), Role: "warning"}})
	}
	table(rows)

	render(display.Cell{Text: "login", Role: "label"})
	labelled("user", []string{v(r.User)}, "")
	switch {
	case r.Login.Problem != "":
		// The reason once, wrapped as a list is; neither row was read.
		labelled("methods", strings.Fields(v(r.Login.Problem)), "warning")
		labelled("keys", []string{notRead}, "muted")
	default:
		// A device that sends no list of methods is not sent, never
		// none: a device that takes the none request lists none itself.
		if len(r.Login.Methods) == 0 {
			labelled("methods", []string{notSent}, "muted")
		} else {
			labelled("methods", visible(r.Login.Methods), "")
		}
		if r.Login.SigAlgs == nil {
			labelled("keys", []string{notSent}, "muted")
		} else {
			labelled("keys", visible(r.Login.SigAlgs), "")
		}
	}

	if !r.KeysAsked {
		return out
	}
	render(display.Cell{Text: keysTitle, Role: "label"})
	if len(r.Keys) == 0 {
		render(display.Cell{Width: indent}, display.Cell{Text: noneFound})
		return out
	}
	var keys [][]display.Cell
	for _, k := range r.Keys {
		role, detail := "", k.Why
		if k.Answer == "skipped" || k.Answer == "failed" {
			role = "warning"
		}
		if k.Algorithm != "" {
			detail = k.Algorithm
		}
		keys = append(keys, []display.Cell{{Text: v(k.Shown)}, {Text: k.Answer, Role: role}, {Text: v(detail), Role: role}})
	}
	table(keys)
	return out
}

// stateRole is a host key state's colour: revoked an error's, changed a
// warning's, the others plain.
func stateRole(state hostkey.KeyState) string {
	switch state {
	case hostkey.KeyRevoked:
		return "error"
	case hostkey.KeyChanged:
		return "warning"
	}
	return ""
}
