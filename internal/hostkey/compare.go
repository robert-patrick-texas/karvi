package hostkey

import (
	"encoding/base64"
	"errors"
	"os"
	"slices"
)

// Presented is one host key a device presented: its SSH type and wire encoding.
type Presented struct {
	Type string
	Wire []byte
}

// KeyState is a host key's state against the store.
type KeyState string

const (
	KeyOK      KeyState = "ok"      // the store holds this key for its type
	KeyNew     KeyState = "new"     // the store holds no key of its type
	KeyChanged KeyState = "changed" // the store holds another key of its type
	KeyRevoked KeyState = "revoked" // the store marks this key @revoked
	KeyGone    KeyState = "gone"    // a stored type the device did not present
)

// KeyRow is one line of the check's host keys part.
type KeyRow struct {
	Type        string // the key type: ssh-ed25519, ecdsa-sha2-nistp256, ssh-rsa
	Fingerprint string // "SHA256:..." (the stored key's, for gone)
	State       KeyState
}

// Compare is presented against the store's lines for host and port
// (Identity(host, port)), all types alike, whatever a transport reads: a row
// per presented key in the order given, then one row per stored key of a
// type none presented (gone), in file order. A missing store holds none.
// err is the store's read error, coded host_key_trust_store_unavailable.
//
// The store's lines are read as Verify reads them (storeKeys): a key a line
// marks @revoked is revoked even beside a plain line of it, and a marker
// line is no stored key, so it is never gone. Compare writes nothing.
func Compare(p Policy, host string, port int, presented []Presented) ([]KeyRow, error) {
	// A missing store leaves both lists nil: it holds none.
	enrolled, revoked, err := storeKeys(p.KnownHostsFile, []string{Identity(host, port)})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errorCode(err, "host_key_trust_store_unavailable", host, p.KnownHostsFile)
	}
	rows := make([]KeyRow, 0, len(presented))
	for _, key := range presented {
		live := keyRecord{Type: key.Type, Blob: base64.StdEncoding.EncodeToString(key.Wire)}
		row := KeyRow{Type: key.Type, Fingerprint: fingerprint(live), State: KeyNew}
		switch {
		case sameKey(revoked, live):
			row.State = KeyRevoked
		case sameKey(enrolled, live):
			row.State = KeyOK
		case slices.ContainsFunc(enrolled, func(stored keyRecord) bool { return stored.Type == key.Type }):
			row.State = KeyChanged
		}
		rows = append(rows, row)
	}
	for _, stored := range enrolled {
		if !slices.ContainsFunc(presented, func(key Presented) bool { return key.Type == stored.Type }) {
			rows = append(rows, KeyRow{Type: stored.Type, Fingerprint: fingerprint(stored), State: KeyGone})
		}
	}
	return rows, nil
}
