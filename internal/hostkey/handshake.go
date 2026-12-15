package hostkey

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// KeyType is the key type a host-key or signature algorithm verifies:
// ssh-rsa for rsa-sha2-512 and rsa-sha2-256, else the algorithm itself.
func KeyType(algorithm string) string {
	switch algorithm {
	case "rsa-sha2-512", "rsa-sha2-256":
		return "ssh-rsa"
	}
	return algorithm
}

// algorithmsOf are the algorithms that verify a key of keyType: KeyType
// read the other way.
func algorithmsOf(keyType string) []string {
	if keyType == "ssh-rsa" {
		return []string{"rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"}
	}
	return []string{keyType}
}

// Reads says whether the transport reads a stored key of keyType: it
// implements an algorithm that verifies one (an RSA key's rsa-sha2-512,
// rsa-sha2-256, or ssh-rsa).
func (p Policy) Reads(keyType string) bool {
	return p.Implements == nil || slices.ContainsFunc(algorithmsOf(keyType), p.Implements)
}

// Prohibits says whether every algorithm that verifies a key of keyType is
// prohibited, by karvi (sshalgorithms.Prohibited) or by
// ssh-algorithms.prohibit (Prohibit), whatever a transport parses: ssh-dss,
// the sk- and certificate types, or RSA with its three names prohibited.
// No key of such a type can match, and the type never makes a device new.
func (p Policy) Prohibits(keyType string) bool {
	return !slices.ContainsFunc(algorithmsOf(keyType), func(algorithm string) bool {
		return !sshalgorithms.ProhibitedWith(sshalgorithms.HostKey, algorithm, p.Prohibit)
	})
}

// StoredTypes is what the store holds under identity (its plain lines,
// matchingKeys) as the transport sees it (known): read, the types of the
// keys the device must present one of; unread, the types the transport
// cannot read, which make the device new to it when read is empty. Each in
// file order without repeats. A missing store holds none. err is
// host_key_type_prohibited for a store of only prohibited and unread types,
// or the store's read error.
func (p Policy) StoredTypes(identity string) (read, unread []string, err error) {
	keys, err := matchingKeys(p.KnownHostsFile, []string{identity})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	readable, unread, err := p.known(identity, keys)
	for _, key := range readable {
		if !slices.Contains(read, key.Type) {
			read = append(read, key.Type)
		}
	}
	return read, unread, err
}

// known is the one rule for the stored keys of a device, on both
// transports: read, the keys of types the transport reads that are not
// prohibited (Reads, Prohibits), of which the device must present one.
// With none read, a prohibited type stored is host_key_type_prohibited:
// the device is known, no key can match, and none is learned. With none
// prohibited either, the device is new to the transport; unread are the
// types it cannot read. Types in file order without repeats.
func (p Policy) known(identity string, keys []keyRecord) (read []keyRecord, unread []string, err error) {
	var prohibited []string
	for _, key := range keys {
		switch {
		case p.Prohibits(key.Type):
			if !slices.Contains(prohibited, key.Type) {
				prohibited = append(prohibited, key.Type)
			}
		case p.Reads(key.Type):
			read = append(read, key)
		case !slices.Contains(unread, key.Type):
			unread = append(unread, key.Type)
		}
	}
	if len(read) == 0 && len(prohibited) > 0 {
		return nil, unread, &Error{Code: "host_key_type_prohibited", Host: identity, Path: p.KnownHostsFile, Err: fmt.Errorf("%s prohibited; use karvi ssh check --replace", storedTypesPhrase(prohibited))}
	}
	return read, unread, nil
}

// storedTypesPhrase names stored key types in a message: "stored key type
// T", or "stored key types T, U" for two or more.
func storedTypesPhrase(types []string) string {
	if len(types) == 1 {
		return "stored key type " + types[0]
	}
	return "stored key types " + strings.Join(types, ", ")
}

// HostKeyAlgorithms is the device's host-key list (the configured list a
// transport offers) as offered to a device known under identity: the list
// for its stored types (AlgorithmsFor), under insecure the whole list, the
// store not read. A store of prohibited types is host_key_type_prohibited,
// before any connection.
func (p Policy) HostKeyAlgorithms(list []string, identity string) ([]string, error) {
	if p.Mode == Insecure || identity == "" {
		return slices.Clone(list), nil
	}
	types, _, err := p.StoredTypes(identity)
	if err != nil {
		return nil, errorCode(err, "host_key_trust_store_unavailable", identity, p.KnownHostsFile)
	}
	return p.AlgorithmsFor(list, types, identity)
}

// AlgorithmsFor is list as offered to a device whose stored keys are of
// types, those the transport reads (StoredTypes): under insecure, or with
// none, the whole list; otherwise the list filtered to types, so a match is
// decided on a key the store knows. A list with no algorithm for any of
// them is ssh_algorithms_unavailable, before any connection: no key was
// seen, so none changed.
func (p Policy) AlgorithmsFor(list, types []string, identity string) ([]string, error) {
	if p.Mode == Insecure || len(types) == 0 {
		return slices.Clone(list), nil
	}
	var out []string
	for _, algorithm := range list {
		if containsString(types, KeyType(algorithm)) {
			out = append(out, algorithm)
		}
	}
	if len(out) == 0 {
		return nil, &Error{Code: "ssh_algorithms_unavailable", Host: identity, Path: p.KnownHostsFile, Err: fmt.Errorf("no host-key algorithm to offer for %s; use karvi ssh check --enroll", storedTypesPhrase(types))}
	}
	return out, nil
}

// Verdict is what Verify found beside its error: Stored when this call
// stored the key under accept-new (false when another process stored the
// same key under the lock meanwhile), Unread then the stored key types the
// transport cannot read, Mismatch when insecure accepted a key different
// from the stored one. The caller says either, on the device's first
// record (EnrolledPhrase, MismatchPhrase).
type Verdict struct {
	Stored   bool
	Unread   []string
	Mismatch *KeyMismatch
}

// Verify applies the policy to the one host key a handshake presents:
// keyType is its SSH name (ssh-ed25519, ecdsa-sha2-nistp256, ssh-rsa) and
// wire its wire encoding. A key the store marks @revoked for the device is
// host_key_revoked under every policy. accept-new and secure judge it by
// the stored keys' rule (known): a store of prohibited types refuses it,
// and with no read key the device is new to the transport. accept-new
// enrolls a new device under the file lock and rejects a changed key;
// secure rejects both; insecure accepts both, a key differing from any
// stored one reported in the Verdict.
func Verify(p Policy, host string, port int, keyType string, wire []byte) (Verdict, error) {
	presented := []keyRecord{{Type: keyType, Blob: base64.StdEncoding.EncodeToString(wire)}}
	enrolled, revoked, err := storeKeys(p.KnownHostsFile, []string{Identity(host, port)})
	if errors.Is(err, os.ErrNotExist) {
		enrolled, revoked, err = nil, nil, nil
	}
	if err != nil {
		if p.Mode != Insecure {
			return Verdict{}, errorCode(err, "host_key_trust_store_unavailable", host, p.KnownHostsFile)
		}
		enrolled, revoked = nil, nil
	}
	if err := revokedError(host, p.KnownHostsFile, presented, revoked); err != nil {
		return Verdict{}, err
	}
	var unread []string
	if p.Mode != Insecure {
		if enrolled, unread, err = p.known(Identity(host, port), enrolled); err != nil {
			return Verdict{}, err
		}
	}
	inspection := Inspection{Presented: presented, PresentedFingerprints: fingerprints(presented), EnrolledFingerprints: fingerprints(enrolled)}
	switch {
	case len(enrolled) == 0:
		inspection.Comparison = Unknown
	case sameKey(enrolled, presented[0]):
		inspection.Comparison = Match
	default:
		inspection.Comparison = Mismatch
	}
	if p.Mode == Insecure {
		if inspection.Comparison == Mismatch {
			return Verdict{Mismatch: &KeyMismatch{Enrolled: inspection.EnrolledFingerprints, Presented: inspection.PresentedFingerprints}}, nil
		}
		return Verdict{}, nil
	}
	switch inspection.Comparison {
	case Match:
		return Verdict{}, nil
	case Mismatch:
		return Verdict{}, &Error{Code: "host_key_changed", Host: host, Path: p.KnownHostsFile, Err: errors.New(mismatchDescription(host, inspection))}
	}
	if p.Mode == Secure {
		reason := "secure mode requires a matching key before access"
		if len(unread) > 0 {
			reason += "; this transport cannot read " + storedTypesPhrase(unread)
		}
		return Verdict{}, &Error{Code: "host_key_not_enrolled", Host: host, Path: p.KnownHostsFile, Err: errors.New(reason)}
	}
	stored, err := Enroll(p, host, port, presented)
	return Verdict{Stored: stored, Unread: unread}, err
}

// TypeLabel is OpenSSH's name for a key of the SSH type keyType, the one its
// "Permanently added" line gives: ED25519, ECDSA, RSA, DSA, ED25519-SK,
// ECDSA-SK; an unknown type in capitals.
func TypeLabel(keyType string) string {
	switch {
	case keyType == "ssh-ed25519":
		return "ED25519"
	case strings.HasPrefix(keyType, "ecdsa-sha2-"):
		return "ECDSA"
	case keyType == "ssh-rsa" || strings.HasPrefix(keyType, "rsa-sha2-"):
		return "RSA"
	case keyType == "ssh-dss":
		return "DSA"
	case keyType == "sk-ssh-ed25519@openssh.com":
		return "ED25519-SK"
	case keyType == "sk-ecdsa-sha2-nistp256@openssh.com":
		return "ECDSA-SK"
	}
	return strings.ToUpper(keyType)
}

// Phrase is a host-key line's words around the device's name, so that a
// terminal draws the name in its own colour: the notice's message is
// Text(device), and a client's line "! " and the same.
type Phrase struct {
	Before, After string
}

// Text is the phrase around the device's name.
func (p Phrase) Text(device string) string { return p.Before + device + p.After }

// TypeLabels are the TypeLabel of each type.
func TypeLabels(types []string) []string {
	var out []string
	for _, keyType := range types {
		out = append(out, TypeLabel(keyType))
	}
	return out
}

// EnrolledPhrase is the host_key_enrolled notice's: this session stored the
// device's key of OpenSSH's type label, and could not read the stored keys
// of the unread labels, if any.
func EnrolledPhrase(label string, unread []string) Phrase {
	after := " (" + label + ")"
	if len(unread) > 0 {
		after += "; cannot read stored " + strings.Join(unread, ", ")
	}
	return Phrase{Before: "ssh accepted new host-key ", After: after}
}

// TypesNotOffered is the failure of a handshake that offered only the
// stored key types the transport reads under identity (offered, the list
// HostKeyAlgorithms gave) to a device whose host-key list, deviceOffer,
// holds none of its algorithms. A device that offers an algorithm of one of
// those types (KeyType) that the list left out, such as ssh-rsa for an RSA
// key, failed the negotiation: its key may be unchanged. A device that
// offers no algorithm of those types: the key changed.
func TypesNotOffered(p Policy, identity string, offered, deviceOffer []string) error {
	host := identity
	stored, _ := matchingKeys(p.KnownHostsFile, []string{identity})
	enrolled, _, _ := p.known(identity, stored)
	if slices.ContainsFunc(deviceOffer, func(algorithm string) bool {
		return slices.ContainsFunc(enrolled, func(k keyRecord) bool { return k.Type == KeyType(algorithm) })
	}) {
		return sshalgorithms.NegotiationFailed(sshalgorithms.HostKey, offered, deviceOffer)
	}
	return &Error{Code: "host_key_changed", Host: host, Path: p.KnownHostsFile, Err: fmt.Errorf("SSH host key mismatch for %s: enrolled=%s; the device offers no key of the enrolled types (offered: %s)", host, strings.Join(fingerprints(enrolled), ","), strings.Join(deviceOffer, ","))}
}

func sameKey(keys []keyRecord, key keyRecord) bool {
	for _, k := range keys {
		if k.Type == key.Type && k.Blob == key.Blob {
			return true
		}
	}
	return false
}

func containsString(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

func errorCode(err error, code, host, path string) error {
	if errorcodes.Of(err) != "" {
		return err
	}
	return &Error{Code: code, Host: host, Path: path, Err: err}
}
