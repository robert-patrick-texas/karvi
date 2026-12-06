// Package sshmethods is karvi ssh methods: this host's SSH methods for
// each transport, in karvi's order, the names karvi and the site
// prohibit, and whether each transport takes each of the operator's keys.
// It contacts no device, starts no daemon, and makes no state. Gather asks
// the transports; Lines lays the answers out.
package sshmethods

import (
	"slices"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
)

// Answer is a transport's answer for one key: Yes, No, or NotAsked.
type Answer string

const (
	Yes      Answer = "yes"
	No       Answer = "no"
	NotAsked Answer = "-"
)

// KeyAnswer is a transport's answer for one key and, for No or NotAsked,
// why in few words.
type KeyAnswer struct {
	Answer Answer
	Why    string
}

// Transport is one transport's column.
type Transport struct {
	Name string
	// Version is its library or executable and version, "version
	// unknown" when it would not say; "" when it was not found.
	Version string
	// Problem says, in few words, why it could not be asked or offers
	// nothing; "" when none.
	Problem string
	// Implemented and Offered are by kind; Offered is the transport's own
	// offer for the report's lists, nil when it offers nothing.
	Implemented, Offered sshalgorithms.Lists
	// Keys are its answers by Key.Path; a key not here was not asked.
	Keys map[string]KeyAnswer
}

// Key is one file of ssh.identities that exists: Shown as configured,
// Path resolved, and Skipped, planning's reason when it skips the file.
type Key struct {
	Shown, Path, Skipped string
}

// Report is what ssh methods shows: the global lists, the site's
// prohibited names (ssh-algorithms.prohibit), the transports in column
// order, and the keys.
type Report struct {
	Lists      sshalgorithms.Lists
	Prohibit   []string
	Transports []Transport
	Keys       []Key
}

// A method's column: offered, implemented but not offered (a profile can
// turn it on), or not implemented.
const (
	on   = "on"
	off  = "off"
	none = "-"
)

// kinds are the lists in the order SSH negotiates them, with their
// headings.
var kinds = []struct {
	kind    sshalgorithms.Kind
	heading string
}{{sshalgorithms.Kex, "kex"}, {sshalgorithms.HostKey, "host key"}, {sshalgorithms.Ciphers, "cipher"}, {sshalgorithms.MACs, "mac"}}

const (
	gap        = 2  // between columns
	indent     = 2  // a row under its heading
	wrapAt     = 80 // a prohibited line's width
	prohibited = "prohibited"
	keysTitle  = "your keys"
)

// cell is a piece of a line: its text, then fill spaces to width, which
// stay plain; role colours the text (display.LineStyle's), bold for a
// heading and a warning.
type cell struct {
	text  string
	width int
	role  string
}

// row is one method of a kind: its column words and whether it is weak.
type row struct {
	name   string
	states []string
	weak   bool
}

// Lines are the report's lines, each trimmed at its right: a line per
// transport, a table per kind, a prohibited line of their own for the
// site's names no transport implements (so none is hidden), and the keys.
// Every column is as wide as its widest cell; a prohibited line wraps at
// 80 columns. Text from outside karvi is made visible (termtext.Visible)
// before it is laid out.
func (r Report) Lines(style display.LineStyle) []string {
	v := termtext.Visible
	var out []string
	render := func(cells ...cell) { out = append(out, renderLine(cells, style)) }

	nameW := 0
	for _, t := range r.Transports {
		nameW = max(nameW, display.VisibleWidth(v(t.Name)))
	}
	for _, t := range r.Transports {
		cells := []cell{{v(t.Name), nameW + gap, "label"}}
		if version := v(t.Version); version != "" {
			cells = append(cells, cell{version, display.VisibleWidth(version) + gap, ""})
		}
		if t.Problem != "" {
			cells = append(cells, cell{v(t.Problem), 0, "warning"})
		}
		render(cells...)
	}

	colW := 0
	for _, w := range []string{on, off, none, string(Yes), string(No)} {
		colW = max(colW, len(w))
	}
	for _, t := range r.Transports {
		colW = max(colW, display.VisibleWidth(v(t.Name)))
	}
	colW += gap
	titles := func(first cell) []cell {
		cells := []cell{first}
		for _, t := range r.Transports {
			cells = append(cells, cell{v(t.Name), colW, "label"})
		}
		return cells
	}

	tables := make([][]row, len(kinds))
	firstW := 0
	for i, k := range kinds {
		tables[i] = r.rows(k.kind)
		firstW = max(firstW, display.VisibleWidth(k.heading)+gap)
		for _, rw := range tables[i] {
			firstW = max(firstW, indent+display.VisibleWidth(v(rw.name))+gap)
		}
	}
	placed := map[string]bool{}
	for i, k := range kinds {
		render(titles(cell{k.heading, firstW, "label"})...)
		for _, rw := range tables[i] {
			cells := []cell{{"", indent, ""}, {v(rw.name), firstW - indent, ""}}
			for _, s := range rw.states {
				cells = append(cells, stateCell(s, colW))
			}
			if rw.weak {
				cells = append(cells, cell{"weak", 0, "warning"})
			}
			render(cells...)
		}
		names := sshalgorithms.ProhibitedNames(k.kind)
		for _, name := range r.Prohibit {
			if !sshalgorithms.Prohibited(k.kind, name) && r.implemented(k.kind, name) {
				names, placed[name] = append(names, name), true
			}
		}
		out = append(out, wrapped(indent, names, style)...)
	}
	var rest []string
	for _, name := range r.Prohibit {
		if !placed[name] && !sshalgorithms.ProhibitedAnyKind(name) {
			rest = append(rest, name)
		}
	}
	out = append(out, wrapped(indent, rest, style)...)

	if len(r.Keys) == 0 {
		render(cell{keysTitle, 0, "label"})
		render(cell{"", indent, ""}, cell{"none found", 0, ""})
		return out
	}
	keyW := display.VisibleWidth(keysTitle) + gap
	for _, k := range r.Keys {
		keyW = max(keyW, indent+display.VisibleWidth(v(k.Shown))+gap)
	}
	render(titles(cell{keysTitle, keyW, "label"})...)
	for _, k := range r.Keys {
		cells := []cell{{"", indent, ""}, {v(k.Shown), keyW - indent, ""}}
		if k.Skipped != "" {
			render(append(cells, cell{"skipped: " + v(k.Skipped), 0, "warning"})...)
			continue
		}
		var why []string
		for _, t := range r.Transports {
			a, ok := t.Keys[k.Path]
			if !ok {
				a = KeyAnswer{Answer: NotAsked}
			}
			cells = append(cells, stateCell(string(a.Answer), colW))
			if a.Why != "" {
				why = append(why, v(a.Why))
			}
		}
		render(append(cells, cell{strings.Join(why, "; "), 0, ""})...)
	}
	return out
}

// rows are kind's methods in karvi's order: the list's names, then each
// transport's other offered names, then each one's other implemented
// names, transports in column order; the rows some transport offers
// above the rest, each group in that order. A name karvi or the site
// prohibits is no row, nor one no transport implements or offers.
func (r Report) rows(kind sshalgorithms.Kind) []row {
	var order []string
	add := func(names []string) {
		for _, name := range names {
			if !slices.Contains(order, name) {
				order = append(order, name)
			}
		}
	}
	add(r.Lists[kind])
	for _, t := range r.Transports {
		add(t.Offered[kind])
	}
	for _, t := range r.Transports {
		add(t.Implemented[kind])
	}
	var offered, rest []row
	for _, name := range order {
		if sshalgorithms.Prohibited(kind, name) || slices.Contains(r.Prohibit, name) {
			continue
		}
		rw := row{name: name, weak: sshalgorithms.Weak(kind, name)}
		for _, t := range r.Transports {
			state := none
			switch {
			case slices.Contains(t.Offered[kind], name):
				state = on
			case slices.Contains(t.Implemented[kind], name):
				state = off
			}
			rw.states = append(rw.states, state)
		}
		switch {
		case slices.Contains(rw.states, on):
			offered = append(offered, rw)
		case slices.Contains(rw.states, off):
			rest = append(rest, rw)
		}
	}
	return append(offered, rest...)
}

// implemented says whether some transport implements name for kind.
func (r Report) implemented(kind sshalgorithms.Kind, name string) bool {
	return slices.ContainsFunc(r.Transports, func(t Transport) bool { return slices.Contains(t.Implemented[kind], name) })
}

// stateCell is a column word: - muted, the others plain.
func stateCell(word string, width int) cell {
	if word == none {
		return cell{word, width, "muted"}
	}
	return cell{word, width, ""}
}

// wrapped is a prohibited line at depth spaces, the names wrapped at
// wrapAt under the first; none when names is empty. A name wider than the
// line stands alone on its own.
func wrapped(depth int, names []string, style display.LineStyle) []string {
	if len(names) == 0 {
		return nil
	}
	head := depth + len(prohibited) + gap
	var lines [][]string
	width := 0
	for _, name := range names {
		name = termtext.Visible(name)
		w := display.VisibleWidth(name)
		if len(lines) == 0 || width+1+w > wrapAt-head {
			lines, width = append(lines, []string{name}), w
			continue
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], name)
		width += 1 + w
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		label := cell{"", head - depth, ""}
		if i == 0 {
			label = cell{prohibited, head - depth, "label"}
		}
		out[i] = renderLine([]cell{{"", depth, ""}, label, {strings.Join(l, " "), 0, ""}}, style)
	}
	return out
}

// renderLine writes cells in turn, each text in its role's colour and
// its fill plain, and trims the line at its right.
func renderLine(cells []cell, style display.LineStyle) string {
	var b strings.Builder
	for _, c := range cells {
		b.WriteString(display.ANSIStyle(c.text, roleColour(c.role, style), style.Enabled, c.role == "label" || c.role == "warning"))
		if fill := c.width - display.VisibleWidth(c.text); fill > 0 {
			b.WriteString(strings.Repeat(" ", fill))
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// roleColour is a role's colour in style; "" for plain.
func roleColour(role string, style display.LineStyle) string {
	switch role {
	case "label":
		return style.Label
	case "warning":
		return style.Warning
	case "muted":
		return style.Muted
	}
	return ""
}
