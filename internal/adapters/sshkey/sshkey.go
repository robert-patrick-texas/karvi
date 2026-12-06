// Package sshkey reads a private key file's contents for the planner's
// judgement of the operator's keys: whether the key needs a person (a
// passphrase, a hardware device) or is a DSA key, and its public key's
// fingerprint. It reads the file itself and never judges the key's type:
// each transport takes or passes over a key at the run. It is the adapter
// that keeps golang.org/x/crypto/ssh out of the credential code, as
// internal/transport/native keeps it out of the session.
package sshkey

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"slices"
	"strings"

	"golang.org/x/crypto/ssh"
)

// The reasons a key is not used, as operator_key_skipped names them.
const (
	ReasonPassphrase = "protected by a passphrase"
	ReasonDSA        = "a DSA key, no longer used"
	ReasonHardware   = "a hardware-backed (sk-) key"
)

// Inspect reads a private key file's contents. A DSA key, a key under a
// passphrase, and a hardware-backed key give "" and the reason, in that
// order. Every other file gives "" for the reason and its public key's
// SHA-256 fingerprint (SHA256:..., OpenSSH's spelling) where the file shows
// it: an OpenSSH key's header, or a key x/crypto reads; else "". Nothing of
// the contents is kept or returned.
func Inspect(data []byte) (fingerprint, reason string) {
	var blocks []*pem.Block
	for block, rest := pem.Decode(data); block != nil; block, rest = pem.Decode(rest) {
		blocks = append(blocks, block)
	}
	defer func() {
		for _, block := range blocks {
			clear(block.Bytes)
		}
	}()
	// Every block is asked: OpenSSL writes a key's parameters in a block
	// ahead of it, and OpenSSH reads past them to the key.
	switch {
	case slices.ContainsFunc(blocks, isDSABlock):
		// Ahead of the passphrase: without it the key is still not used.
		return "", ReasonDSA
	case slices.ContainsFunc(blocks, isLocked):
		return "", ReasonPassphrase
	case slices.ContainsFunc(blocks, isHardware):
		return "", ReasonHardware
	}
	for _, block := range blocks {
		if header, _, ok := readOpenSSH(block); ok && header.Keys == 1 {
			sum := sha256.Sum256(header.Public)
			return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:]), ""
		}
	}
	if signer, err := ssh.ParsePrivateKey(data); err == nil {
		return ssh.FingerprintSHA256(signer.PublicKey()), ""
	}
	return "", ""
}

// opensshHeader is the part of an OpenSSH key block that a passphrase
// leaves readable: the cipher and KDF, "none" without one, the number of
// keys, and the first public key.
type opensshHeader struct {
	Cipher, KDF, KDFOptions string
	Keys                    uint32
	Public                  []byte
	Rest                    []byte `ssh:"rest"`
}

// readOpenSSH reads an OpenSSH key block's header and its public key's
// type, which needs no knowledge of the type.
func readOpenSSH(block *pem.Block) (opensshHeader, string, bool) {
	if block.Type != "OPENSSH PRIVATE KEY" {
		return opensshHeader{}, "", false
	}
	rest, ok := bytes.CutPrefix(block.Bytes, []byte("openssh-key-v1\x00"))
	if !ok {
		return opensshHeader{}, "", false
	}
	var header opensshHeader
	var public struct {
		Type string
		Rest []byte `ssh:"rest"`
	}
	if ssh.Unmarshal(rest, &header) != nil || ssh.Unmarshal(header.Public, &public) != nil {
		return opensshHeader{}, "", false
	}
	return header, public.Type, true
}

// isLocked reports whether a block holds a key under a passphrase: an
// OpenSSH key whose cipher or KDF is not "none", a PKCS#8 key under one
// (RFC 5958), which names no key type, or a PEM key whose Proc-Type
// header says ENCRYPTED.
func isLocked(block *pem.Block) bool {
	if header, _, ok := readOpenSSH(block); ok {
		return header.Cipher != "none" || header.KDF != "none"
	}
	return block.Type == "ENCRYPTED PRIVATE KEY" || strings.Contains(block.Headers["Proc-Type"], "ENCRYPTED")
}

// isHardware reports whether a block holds a hardware-backed key, an
// OpenSSH key whose type begins sk-: the key lives in its device.
func isHardware(block *pem.Block) bool {
	_, keyType, ok := readOpenSSH(block)
	return ok && strings.HasPrefix(keyType, "sk-")
}

// oidDSA is the DSA algorithm's identifier in a PKCS#8 file (RFC 3279).
var oidDSA = asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1}

// isDSABlock reports whether a block names a DSA key: by its PEM type, by
// the public key's type in an OpenSSH block's header, which a passphrase
// leaves readable, or by a PKCS#8 block's algorithm. A PKCS#8 block under a
// passphrase names no type.
func isDSABlock(block *pem.Block) bool {
	switch block.Type {
	case "DSA PRIVATE KEY":
		return true
	case "OPENSSH PRIVATE KEY":
		_, keyType, ok := readOpenSSH(block)
		return ok && keyType == "ssh-dss"
	case "PRIVATE KEY":
		var file struct {
			Version   int
			Algorithm pkix.AlgorithmIdentifier
			Key       []byte
		}
		_, err := asn1.Unmarshal(block.Bytes, &file)
		return err == nil && file.Algorithm.Algorithm.Equal(oidDSA)
	}
	return false
}
