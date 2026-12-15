package sshcheck

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/robert-patrick-texas/karvi/internal/display"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
)

// The device line's states (more than one device), in the count line's
// order.
const (
	stateOK       = "ok"
	stateEnrolled = "enrolled"
	stateReplaced = "replaced"
	stateChanged  = "changed"
	stateNew      = "new"
	stateRevoked  = "revoked"
	// stateProhibited: the store refuses a transport because every type
	// it holds for the device is prohibited (host_key_type_prohibited), a
	// refusal no other key state names.
	stateProhibited = "prohibited"
	// stateRefused: --enroll or --replace read the device in full, and
	// karvi refused its change (StorePart.Refused).
	stateRefused = "refused"
)

var scopeStates = []string{stateOK, stateEnrolled, stateReplaced, stateChanged, stateNew, stateRevoked, stateProhibited, stateRefused, incompatible, failedWord}

// The bounds of a list on a device's line: the device sends its names.
const (
	maxNames    = 4
	maxNameRune = 64
)

// Update is the store change --enroll (replace false) or --replace asks
// for the device that g read and r judged: its name and port as the store
// keys it, and every key it presented. No type is kept: --replace removes
// every stored line of the device that it did not present, a type
// x/crypto cannot read included. A prohibited type is never added. When
// the device was not read in full, there is no update, and the part says
// why, a failure: its offer or the store was not read, a type it offers
// was not read for a failure, or it offers no host key
// (host_key_not_read).
func (g Reading) Update(r Report, replace bool) (hostkey.Update, *StorePart) {
	switch {
	case r.Failed != "":
		return hostkey.Update{}, &StorePart{Code: "connection_open_failed", Why: "device not read", Failed: true}
	case r.StoreFailed != "":
		return hostkey.Update{}, &StorePart{Code: r.StoreCode, Why: "store failed", Failed: true}
	case len(g.presented) == 0 && len(r.Unread) == 0:
		return hostkey.Update{}, &StorePart{Code: "host_key_not_read", Why: "offers no host key", Failed: true, Line: "offers no host key"}
	}
	var failed []string
	for _, u := range r.Unread {
		if u.Why != native.UnreadCantRead && u.Why != native.UnreadProhibited {
			failed = append(failed, termtext.Visible(u.Type))
		}
	}
	if len(failed) > 0 {
		types := bounded(failed, ", ") + " not read"
		return hostkey.Update{}, &StorePart{Code: "host_key_not_read", Why: "host_key_not_read: " + types, Failed: true, Line: types}
	}
	return hostkey.Update{Host: g.target.Name, Port: g.target.Port, Presented: g.presented, Replace: replace}, nil
}

// Applied is the store part of what Apply did for one device: the keys it
// added and removed, or its refusal, the device's lines left as they
// were: the code, the reason without the store's path, and the reason's
// words on the line: a pattern or a conflicting line's own ("line 5 holds
// a pattern", "line 1 was changed for another device in this command"), a
// changed key's TYPE changed: use --replace, none for a revoked key (the
// detail says it), else the code.
func Applied(o hostkey.Outcome, replace bool) *StorePart {
	if o.Err == nil {
		return &StorePart{Replace: replace, Added: o.Added, Removed: o.Removed}
	}
	code := errorcodes.Of(errorcodes.Ensure(o.Err, "host_key_trust_store_unavailable"))
	reason := storeReason(o.Err)
	line := code
	switch code {
	case "host_key_line_pattern", "host_key_line_conflict":
		line = reason
	case "host_key_changed":
		// Apply's words, "TYPE changed; use --replace".
		line = strings.Replace(reason, "; ", ": ", 1)
	case "host_key_revoked":
		line = ""
	}
	return &StorePart{Code: code, Why: code + ": " + reason, Line: line}
}

// StoreError is the store part of every device when Apply could not make,
// read, or write the store: nothing changed, a failure. Its code alone:
// the error itself is shown once, not on each device.
func StoreError(err error) *StorePart {
	code := errorcodes.Of(errorcodes.Ensure(err, "host_key_trust_store_unavailable"))
	return &StorePart{Code: code, Why: code, Failed: true, Line: code}
}

// scopeState is the device's state on its line and the line's detail: the
// first state that applies (failed, incompatible, revoked, prohibited,
// new, changed, ok). With --enroll or --replace: enrolled or replaced
// where it changed the device's lines; refused where karvi refused the
// change, the reason first, then the device's own detail less what the
// reason says; failed where the device or the store was not read or
// written in full, its words, then store unchanged.
func (r Report) scopeState() (state, detail string) {
	v := termtext.Visible
	var parts []string
	switch {
	case r.Failed != "":
		state, parts = failedWord, []string{v(r.Failed)}
	case r.StoreFailed != "":
		state, parts = failedWord, []string{v(r.StoreFailed)}
	case r.Incompatible():
		state, parts = incompatible, []string{r.incompatibleDetail()}
	default:
		state, parts = r.keyState()
	}
	if r.Store.Changed() {
		state, parts = stateEnrolled, nil
		if r.Store.Replace {
			state = stateReplaced
		}
		if names := changeTypes(r.Store.Added); names != "" {
			parts = append(parts, "added "+names)
		}
		if names := changeTypes(r.Store.Removed); names != "" {
			parts = append(parts, "removed "+names)
		}
	} else if r.Store.Refused() {
		state, parts = stateRefused, refusedParts(r.Store.Line, parts)
	} else if r.Store != nil && r.Store.Code != "" {
		if state != failedWord {
			state, parts = failedWord, []string{r.Store.Line}
		}
		parts = append(parts, "store unchanged")
	}
	return state, strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), "; ")
}

// refusedParts are a refused device's detail: the reason, then the
// device's own detail less each TYPE changed item whose type the reason
// names (ssh-ed25519, ecdsa-sha2-nistp256 changed: use --replace says
// both are changed).
func refusedParts(reason string, parts []string) []string {
	var named []string
	if types, _, ok := strings.Cut(reason, " changed: "); ok {
		named = strings.Split(types, ", ")
	}
	out := []string{reason}
	for _, item := range strings.Split(strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), "; "), "; ") {
		keyType, isChanged := strings.CutSuffix(item, " changed")
		if item != "" && !(isChanged && slices.Contains(named, keyType)) {
			out = append(out, item)
		}
	}
	return out
}

// keyState is the state of a device read and reached by its host keys:
// revoked, prohibited (the store refuses a transport with
// host_key_type_prohibited; ok's detail), new (the store holds no plain
// key for it), changed (a key changed or a stored type is gone); else the
// state a store's refusal of a transport names (refusedState), with ok's
// detail; else ok. A type the scan did not read adds TYPE not read, but
// to revoked.
func (r Report) keyState() (string, []string) {
	var revoked, presented, notOK, added []string
	for _, k := range r.HostKeys {
		keyType := termtext.Visible(k.Type)
		switch k.State {
		case hostkey.KeyRevoked:
			revoked = append(revoked, keyType+" revoked")
		case hostkey.KeyNew:
			added = append(added, keyType+" new")
		}
		if k.State != hostkey.KeyGone {
			presented = append(presented, keyType)
		}
		if k.State != hostkey.KeyOK {
			notOK = append(notOK, keyType+" "+string(k.State))
		}
	}
	if len(revoked) > 0 {
		return stateRevoked, []string{bounded(revoked, "; ")}
	}
	var notRead []string
	for _, u := range r.Unread {
		notRead = append(notRead, termtext.Visible(u.Type)+" not read")
	}
	unread := bounded(notRead, "; ")
	switch {
	case slices.ContainsFunc(r.Transports, func(t Transport) bool { return t.Refused == "host_key_type_prohibited" }):
		return stateProhibited, []string{bounded(added, "; "), unread}
	case !r.Stored:
		offers := ""
		if len(presented) > 0 {
			offers = "offers " + bounded(presented, ", ")
		}
		return stateNew, []string{"no stored keys", offers, unread}
	case slices.ContainsFunc(r.HostKeys, func(k hostkey.KeyRow) bool { return k.State == hostkey.KeyChanged || k.State == hostkey.KeyGone }):
		return stateChanged, []string{bounded(notOK, "; "), unread}
	}
	// Never ok in red: a store's refusal names the state no row does.
	for _, t := range r.Transports {
		if state := refusedState[t.Refused]; state != "" {
			parts := []string{bounded(added, "; "), unread}
			if state == incompatible {
				// The reason leads, as for the lists' incompatible.
				parts = append([]string{r.incompatibleDetail()}, parts...)
			}
			return state, parts
		}
	}
	return stateOK, []string{bounded(added, "; "), unread}
}

// refusedState is the state a store's refusal of a transport names, for a
// device no row gives a state. host_key_revoked and
// host_key_type_prohibited never reach it: a revoked row, and the
// prohibited state, come first. A failed negotiation (a narrowed list
// that leaves out the method of a stored type the device offers), and a
// list with no method for any stored type, fail on methods, not keys:
// incompatible.
var refusedState = map[string]string{
	"host_key_changed":                 stateChanged,
	"host_key_not_enrolled":            stateNew,
	"ssh_algorithm_negotiation_failed": incompatible,
	"ssh_algorithms_unavailable":       incompatible,
}

// incompatibleDetail is why no transport matches the device: the first kind no
// transport that offers has a choice on by the lists, KIND: device offers
// NAME, NAME; else the first red row, KIND: TEXT (a store's refusal, for
// the refusal's incompatible); else the first row that is not plain.
func (r Report) incompatibleDetail() string {
	v := termtext.Visible
	for _, k := range kinds {
		offering, chosen := false, false
		for _, t := range r.Transports {
			if t.Problem != "" {
				continue
			}
			offering = true
			chosen = chosen || r.listChoice(t, k.kind) != ""
		}
		if offering && !chosen {
			names := make([]string, len(r.Offer.Lists[k.kind]))
			for i, name := range r.Offer.Lists[k.kind] {
				names[i] = v(name)
			}
			return k.heading + ": device offers " + bounded(names, ", ")
		}
	}
	for _, red := range []bool{true, false} {
		for _, k := range kinds {
			for _, t := range r.Transports {
				if text, role := r.row(t, k.kind); role == "error" || (!red && role != "") {
					return k.heading + ": " + bounded([]string{v(text)}, "")
				}
			}
		}
	}
	return ""
}

// changeTypes are the changes' key types, joined.
func changeTypes(changes []hostkey.Change) string {
	names := make([]string, len(changes))
	for i, c := range changes {
		names[i] = termtext.Visible(c.Type)
	}
	return bounded(names, ", ")
}

// bounded is names joined by sep: at most maxNames of them, then …, each
// at most maxNameRune characters, cut with ….
func bounded(names []string, sep string) string {
	cut := false
	if len(names) > maxNames {
		names, cut = names[:maxNames], true
	}
	out := make([]string, len(names), len(names)+1)
	for i, name := range names {
		if utf8.RuneCountInString(name) > maxNameRune {
			name = string([]rune(name)[:maxNameRune-1]) + "…"
		}
		out[i] = name
	}
	if cut {
		out = append(out, "…")
	}
	return strings.Join(out, sep)
}

// ScopeLines lay out more than one device's reports: a line each, in their
// order, NAME STATE DETAIL, each column as wide as its widest cell and a
// gap, each line trimmed at its right; then the count line, N devices:
// and each state's count, a zero left out. A line is red when its device
// is red (Report.Exit is not 0); else changed is orange, the rest plain.
func ScopeLines(reports []Report, style display.LineStyle) []string {
	rows := make([][]display.Cell, len(reports))
	counts := map[string]int{}
	for i, r := range reports {
		state, detail := r.scopeState()
		role := ""
		switch {
		case r.Exit() != 0:
			role = "error"
		case state == stateChanged:
			role = "warning"
		}
		rows[i] = []display.Cell{{Text: termtext.Visible(r.Device), Role: role}, {Text: state, Role: role}, {Text: detail, Role: role}}
		counts[state]++
	}
	out := make([]string, 0, len(rows)+1)
	for _, row := range columns(rows) {
		out = append(out, style.Cells(row...))
	}
	var tally []string
	for _, state := range scopeStates {
		if n := counts[state]; n > 0 {
			tally = append(tally, fmt.Sprintf("%d %s", n, state))
		}
	}
	return append(out, fmt.Sprintf("%d devices: %s", len(reports), strings.Join(tally, ", ")))
}

// ScopeExit is more than one device's exit: 0 when no line is red, else
// a partial failure's (101), as a run's.
func ScopeExit(reports []Report) int {
	if slices.ContainsFunc(reports, func(r Report) bool { return r.Exit() != 0 }) {
		return exitcode.ExitPartialFailure
	}
	return 0
}
