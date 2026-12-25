// Package sshalgorithms holds the SSH algorithm lists both device transports
// offer: karvi's ranked lists, strongest first; the names karvi prohibits;
// what OpenSSH implements and offers by default (openssh.go; native's are
// in internal/transport/native, which keeps golang.org/x/crypto/ssh out of
// this package); a profile's replace and append forms; the map rule that
// selects a device's profile; and each transport's offer, an order and not
// a gate.
package sshalgorithms

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/matching"
)

// Kind is one algorithm list, named as its configuration key.
type Kind string

const (
	HostKey Kind = "host-key"
	Kex     Kind = "kex"
	Ciphers Kind = "ciphers"
	MACs    Kind = "macs"
)

// Kinds are the lists in configuration order.
var Kinds = []Kind{HostKey, Kex, Ciphers, MACs}

// Label is the list's name in a message.
func (k Kind) Label() string {
	switch k {
	case HostKey:
		return "host key"
	case Kex:
		return "key exchange"
	case Ciphers:
		return "cipher"
	}
	return "MAC"
}

// ranked are karvi's lists, strongest first, post-quantum ahead; AES 256,
// 192, then 128, each GCM, then CTR. The weak names come last, for devices
// that offer nothing stronger: diffie-hellman-group14-sha1, ssh-rsa, and
// aes256-cbc.
var ranked = map[Kind][]string{
	HostKey: {"ssh-mldsa-87", "ssh-mldsa-65", "ssh-mldsa44-ed25519", "ssh-mldsa-44", "ssh-ed25519",
		"ecdsa-sha2-nistp521", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
	Kex: {"mlkem768x25519-sha256", "sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com", "curve25519-sha256",
		"curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256",
		"diffie-hellman-group18-sha512", "diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256",
		"diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
	Ciphers: {"aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes256-ctr", "aes192-ctr",
		"aes128-gcm@openssh.com", "aes128-ctr", "aes256-cbc"},
	MACs: {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512", "hmac-sha2-256", "hmac-sha1"},
}

// weak are the names offered only where a device's list names them
// (Offer); a later release takes them out of karvi's lists (ROADMAP).
var weak = map[Kind][]string{Kex: {"diffie-hellman-group14-sha1"}, HostKey: {"ssh-rsa"}, Ciphers: {"aes256-cbc"}}

// Weak says whether name is one of kind's weak names.
func Weak(kind Kind, name string) bool { return slices.Contains(weak[kind], name) }

// prohibited are names never offered and refused in configuration.
var prohibited = map[Kind][]string{
	HostKey: {"ssh-dss"},
	Ciphers: {"3des-cbc", "blowfish-cbc", "cast128-cbc", "rijndael-cbc@lysator.liu.se", "arcfour", "arcfour128", "arcfour256", "none"},
	MACs: {"hmac-md5", "hmac-md5-etm@openssh.com", "hmac-md5-96", "hmac-md5-96-etm@openssh.com",
		"hmac-sha1-96", "hmac-sha1-96-etm@openssh.com", "umac-64@openssh.com", "umac-64-etm@openssh.com"},
}

// prohibitedForms are the forms karvi prohibits for kind beyond its listed
// names, * standing for any text: every certificate, security-key, and
// webauthn host-key algorithm.
var prohibitedForms = map[Kind][]string{HostKey: {"*-cert", "*-cert-v01@*", "sk-*", "webauthn-*"}}

// Prohibited says whether karvi prohibits name for kind: a name listed,
// or one a form matches (formMatches). Names compare exactly.
func Prohibited(kind Kind, name string) bool {
	return slices.Contains(prohibited[kind], name) || slices.ContainsFunc(prohibitedForms[kind], func(form string) bool {
		return formMatches(form, name)
	})
}

// ProhibitedWith says whether name is out for kind: karvi prohibits it
// (Prohibited), or prohibit (ssh-algorithms.prohibit) names it.
func ProhibitedWith(kind Kind, name string, prohibit []string) bool {
	return Prohibited(kind, name) || slices.Contains(prohibit, name)
}

// formMatches says whether name matches form, each * standing for any
// text, a slash included; every other character compares exactly.
func formMatches(form, name string) bool {
	parts := strings.Split(form, "*")
	if len(parts) == 1 {
		return form == name
	}
	rest, ok := strings.CutPrefix(name, parts[0])
	if !ok {
		return false
	}
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(rest, part)
		if i < 0 {
			return false
		}
		rest = rest[i+len(part):]
	}
	return strings.HasSuffix(rest, parts[len(parts)-1])
}

// ProhibitedAnyKind says whether karvi prohibits name for some kind. A name
// in ssh-algorithms.prohibit may be of any kind; one karvi prohibits
// already is accepted there.
func ProhibitedAnyKind(name string) bool {
	return slices.ContainsFunc(Kinds, func(k Kind) bool { return Prohibited(k, name) })
}

// ValidName says whether name is spelt as SSH spells an algorithm's or a key
// type's name (RFC 4251 section 6): 1 to 64 bytes of printable US-ASCII,
// with no comma and no space.
func ValidName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for i := range len(name) {
		if c := name[i]; c <= ' ' || c > '~' || c == ',' {
			return false
		}
	}
	return true
}

// Lists is one set of the four lists.
type Lists map[Kind][]string

// Ranked is a copy of karvi's ranked lists, the global lists' defaults.
func Ranked() Lists {
	out := Lists{}
	for _, k := range Kinds {
		out[k] = slices.Clone(ranked[k])
	}
	return out
}

// Union is the names of lists, each once, in order.
func Union(lists ...[]string) []string {
	var out []string
	for _, name := range slices.Concat(lists...) {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// Clone is a deep copy.
func (l Lists) Clone() Lists {
	out := Lists{}
	for k, v := range l {
		out[k] = slices.Clone(v)
	}
	return out
}

// Methods is what one transport implements, and its own default lists in
// its own order.
type Methods struct {
	Implemented, Defaults Lists
}

// Implements says whether the transport implements name for kind.
func (m Methods) Implements(kind Kind, name string) bool {
	return slices.Contains(m.Implemented[kind], name)
}

// CheckList validates one configured list, global or a profile's, and
// returns the code of the first failing rule: the list is empty, or names
// one that karvi prohibits, one that prohibit (ssh-algorithms.prohibit)
// names, or one twice. Whether a transport implements a name is
// transportselect's check, which needs the transports.
func CheckList(kind Kind, names, prohibit []string) (string, error) {
	if len(names) == 0 {
		return "config_ssh_algorithm_list_empty", errors.New("the list is empty")
	}
	seen := map[string]bool{}
	for _, name := range names {
		switch {
		case Prohibited(kind, name):
			return "config_ssh_algorithm_forbidden", fmt.Errorf("%q is prohibited", name)
		case slices.Contains(prohibit, name):
			return "config_ssh_algorithm_forbidden", fmt.Errorf("%q is prohibited by ssh-algorithms.prohibit", name)
		case seen[name]:
			return "config_ssh_algorithm_duplicate", fmt.Errorf("%q is listed twice", name)
		}
		seen[name] = true
	}
	return "", nil
}

// CheckProhibit validates ssh-algorithms.prohibit: it may be empty, and
// names no name twice. Whether a transport implements each name is
// transportselect's check.
func CheckProhibit(names []string) (string, error) {
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return "config_ssh_algorithm_duplicate", fmt.Errorf("%q is listed twice", name)
		}
		seen[name] = true
	}
	return "", nil
}

// ProfileError is a profile's failing rule: Field is the list key.
type ProfileError struct {
	Code, Field string
	Err         error
}

func (e *ProfileError) Error() string { return e.Err.Error() }

// CheckProfile validates a [ssh-algorithms-profile.NAME] table against the
// global lists: each list in the replace form or the append form, not
// both; each list's names as CheckList takes them; an appended name not
// already global; and at least one list set.
func CheckProfile(profile map[string]any, global Lists, prohibit []string) error {
	set := false
	for _, k := range Kinds {
		replace, hasReplace := profile[string(k)]
		appended, hasAppend := profile[string(k)+"-append"]
		if hasReplace && hasAppend {
			return &ProfileError{Code: "config_ssh_algorithms_profile_list_conflict", Field: string(k), Err: fmt.Errorf("%s and %s-append are both set", k, k)}
		}
		switch {
		case hasReplace:
			set = true
			if code, err := CheckList(k, matching.Values(replace), prohibit); err != nil {
				return &ProfileError{Code: code, Field: string(k), Err: err}
			}
		case hasAppend:
			set = true
			names := matching.Values(appended)
			if code, err := CheckList(k, names, prohibit); err != nil {
				return &ProfileError{Code: code, Field: string(k) + "-append", Err: err}
			}
			for _, name := range names {
				if slices.Contains(global[k], name) {
					return &ProfileError{Code: "config_ssh_algorithm_duplicate", Field: string(k) + "-append", Err: fmt.Errorf("%q is already in the global %s list", name, k)}
				}
			}
		}
	}
	if !set {
		return &ProfileError{Code: "config_ssh_algorithms_profile_empty", Err: errors.New("the profile sets no list")}
	}
	return nil
}

// Apply is the lists a device matched to profile uses: each list the
// profile replaces, the global list with the profile's appended names after
// it, or the global list.
func Apply(global Lists, profile map[string]any) Lists {
	out := global.Clone()
	for _, k := range Kinds {
		if v, ok := profile[string(k)]; ok {
			out[k] = matching.Values(v)
		} else if v, ok := profile[string(k)+"-append"]; ok {
			out[k] = append(out[k], matching.Values(v)...)
		}
	}
	return out
}

// Selection is a device's lists and where they came from.
type Selection struct {
	Lists   Lists
	Profile string // "" for the global section
	Rule    int    // the map rule's index; -1 for the global section
}

// Describe is the selection for a debug line: the profile and its rule,
// and the device's lists.
func (s Selection) Describe() string {
	where := "profile=global"
	if s.Rule >= 0 {
		where = fmt.Sprintf("profile=%s rule=ssh-algorithms-map.%d", s.Profile, s.Rule)
	}
	return where + " " + s.Lists.Describe()
}

// Select chooses a device's lists: the profile of the map rule the shared
// matcher selects for f, else the global lists. Two address-cidr rules of
// equal longest prefix are ssh_algorithms_map_ambiguous.
func Select(global Lists, profiles map[string]map[string]any, rules []map[string]any, f matching.Fields) (Selection, error) {
	i, err := matching.Select(rules, f)
	if err != nil {
		var ambiguous *matching.AmbiguousError
		if errors.As(err, &ambiguous) {
			refs := make([]string, len(ambiguous.Indices))
			for n, index := range ambiguous.Indices {
				refs[n] = fmt.Sprintf("ssh-algorithms-map.%d", index)
			}
			return Selection{}, errorcodes.Errorf("ssh_algorithms_map_ambiguous", "%s match %s with the same prefix length %d", strings.Join(refs, ", "), f.Name, ambiguous.Prefix)
		}
		return Selection{}, errorcodes.Errorf("config_match_rule_pattern_invalid", "ssh-algorithms-map: %v", err)
	}
	s := Selection{Lists: global.Clone(), Rule: -1}
	if i >= 0 {
		s.Profile, _ = rules[i]["profile"].(string)
		s.Lists, s.Rule = Apply(global, profiles[s.Profile]), i
	}
	return s, nil
}

// Offer is what a transport offers for the device's lists l, an order and
// not a gate: for each list, l's names the transport implements, in l's
// order; then the transport's own defaults not already named, in its
// order, less the weak names (Weak): only l turns one on. Never a name
// karvi prohibits or prohibit (ssh-algorithms.prohibit) names. A list left
// empty is ssh_algorithms_unavailable naming the list and the transport.
func (l Lists) Offer(transport string, implements func(Kind, string) bool, defaults Lists, prohibit []string) (Lists, error) {
	out := Lists{}
	for _, k := range Kinds {
		for i, name := range slices.Concat(l[k], defaults[k]) {
			if implements(k, name) && !ProhibitedWith(k, name, prohibit) && (i < len(l[k]) || !Weak(k, name)) && !slices.Contains(out[k], name) {
				out[k] = append(out[k], name)
			}
		}
		if len(out[k]) == 0 {
			return nil, errorcodes.Errorf("ssh_algorithms_unavailable", "%s has no %s algorithm left to offer: each name of the list (%s) and its own defaults is prohibited, not implemented, or weak and not in the list", transport, k.Label(), strings.Join(l[k], ","))
		}
	}
	return out, nil
}

// Describe is the lists held for a debug line.
func (l Lists) Describe() string {
	parts := make([]string, 0, len(Kinds))
	for _, k := range Kinds {
		if names, held := l[k]; held {
			parts = append(parts, fmt.Sprintf("%s=%s", k, strings.Join(names, ",")))
		}
	}
	return strings.Join(parts, " ")
}

// NegotiationFailed is ssh_algorithm_negotiation_failed for a list the
// device offered nothing of: offered is what karvi offered through the
// transport.
func NegotiationFailed(kind Kind, offered, deviceOffer []string) error {
	return errorcodes.Errorf("ssh_algorithm_negotiation_failed", "no %s algorithm in common: karvi offered %s; the device offered %s", kind.Label(), strings.Join(offered, ","), strings.Join(CleanOffer(deviceOffer), ","))
}

// CleanOffer is a kex list less empty names and the protocol markers, which
// name no method: ext-info-c, ext-info-s (RFC 8308) and kex-strict-*.
func CleanOffer(offer []string) []string {
	var out []string
	for _, name := range offer {
		if name == "" || name == "ext-info-c" || name == "ext-info-s" || strings.HasPrefix(name, "kex-strict-") {
			continue
		}
		out = append(out, name)
	}
	return out
}
