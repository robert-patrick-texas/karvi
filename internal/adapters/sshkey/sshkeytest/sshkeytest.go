// Package sshkeytest makes private key files for tests: an Ed25519 key with
// and without a passphrase, an RSA key, and the files no transport signs
// with, a hardware-backed key's and a DSA key's, and keys x/crypto does not
// read, an ML-DSA key and an OpenSSH key of any type. It also makes a
// device's host key (HostKey). Only test binaries import it.
package sshkeytest

import (
	"crypto"
	"crypto/dsa"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"
)

// MLDSA returns an ML-DSA-44 key's file in PKCS#8 as openssl genpkey
// -algorithm ML-DSA-44 writes one by default: the seed and the expanded key
// both (RFC 9881), here random bytes. Go's x509, and so x/crypto, reads
// only the seed form and refuses this one.
func MLDSA(t testing.TB) []byte {
	t.Helper()
	seed, expanded := make([]byte, 32), make([]byte, 2560)
	if _, err := rand.Read(seed); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(expanded); err != nil {
		t.Fatal(err)
	}
	der := func(v any) []byte {
		t.Helper()
		out, err := asn1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	both := der(struct{ Seed, Expanded []byte }{seed, expanded})
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der(struct {
		Version   int
		Algorithm pkix.AlgorithmIdentifier
		Key       []byte
	}{0, pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 17}}, both})})
}

// OpenSSH returns the file of a key of keyType in OpenSSH's format, under a
// passphrase when locked, and its public key's fingerprint. The key's parts
// are random bytes: the file stands for a key of a type x/crypto does not
// know.
func OpenSSH(t testing.TB, keyType string, locked bool) (file []byte, fingerprint string) {
	t.Helper()
	random := make([]byte, 64)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	pub := ssh.Marshal(struct{ Type, Key string }{keyType, string(random[:32])})
	priv := ssh.Marshal(struct {
		Check1, Check2 uint32
		Type, Key      string
		Comment, Pad   string
	}{1, 1, keyType, string(random), "", "\x01\x02\x03"})
	cipher, kdf, options := "none", "none", ""
	if locked {
		cipher, kdf = "aes256-ctr", "bcrypt"
		options = string(ssh.Marshal(struct {
			Salt   string
			Rounds uint32
		}{"0123456789abcdef", 16}))
		priv = random
	}
	body := append([]byte("openssh-key-v1\x00"), ssh.Marshal(struct {
		Cipher, KDF, KDFOptions string
		Keys                    uint32
		Public, Private         string
	}{cipher, kdf, options, 1, string(pub), string(priv)})...)
	sum := sha256.Sum256(pub)
	return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: body}), "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// Ed25519 returns a new key's file, without a passphrase when passphrase
// is empty, and its public key's fingerprint.
func Ed25519(t testing.TB, passphrase string) (file []byte, fingerprint string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	var block *pem.Block
	if passphrase == "" {
		block, err = ssh.MarshalPrivateKey(priv, "")
	} else {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte(passphrase))
	}
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(block), ssh.FingerprintSHA256(signer.PublicKey())
}

// Locked returns the file of an Ed25519 key under a passphrase, made once
// for the test binary: its key derivation takes over a second under -race.
func Locked(t testing.TB) []byte {
	t.Helper()
	lockedOnce.Do(func() { locked, _ = Ed25519(t, "sentinel-passphrase") })
	return locked
}

var (
	lockedOnce sync.Once
	locked     []byte
)

// HostKey returns a new public key of kind: ed25519, p256, p384, or rsa
// (2048 bits).
func HostKey(t testing.TB, kind string) ssh.PublicKey {
	t.Helper()
	var private crypto.Signer
	var err error
	switch kind {
	case "ed25519":
		_, private, err = ed25519.GenerateKey(rand.Reader)
	case "p256":
		private, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case "p384":
		private, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case "rsa":
		private, err = rsa.GenerateKey(rand.Reader, 2048)
	default:
		t.Fatalf("no host key kind %q", kind)
	}
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(private.Public())
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// RSA returns a new 2048-bit key's file, without a passphrase, and its
// public key's fingerprint.
func RSA(t testing.TB) (file []byte, fingerprint string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(block), ssh.FingerprintSHA256(signer.PublicKey())
}

// SK returns the file of an unencrypted sk-ssh-ed25519@openssh.com key as
// ssh-keygen -t ed25519-sk writes it, its handle made up: the key lives in
// its device, and the file names it.
func SK(t testing.TB) []byte {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const algo = "sk-ssh-ed25519@openssh.com"
	pubBlob := ssh.Marshal(struct {
		Algo, Key, Application string
	}{algo, string(pub), "ssh:"})
	priv := ssh.Marshal(struct {
		Check1, Check2                 uint32
		Algo, Key, Application         string
		Flags                          uint8
		Handle, Reserved, Comment, Pad string
	}{1, 1, algo, string(pub), "ssh:", 1, "handle", "", "", "\x01\x02\x03"})
	body := append([]byte("openssh-key-v1\x00"), ssh.Marshal(struct {
		Cipher, KDF, KDFOptions string
		Keys                    uint32
		Public, Private         string
	}{"none", "none", "", 1, string(pubBlob), string(priv)})...)
	return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: body})
}

// DSA returns one new DSA key's file in each form a key file takes, by
// name: "pem" (BEGIN DSA PRIVATE KEY), "openssh" (ssh-keygen's own format),
// and "pkcs8", each also under a passphrase ("pem-locked", "openssh-locked",
// "pkcs8-locked"). A locked form's private part is random bytes.
func DSA(t testing.TB) map[string][]byte {
	t.Helper()
	var k dsa.PrivateKey
	if err := dsa.GenerateParameters(&k.Parameters, rand.Reader, dsa.L1024N160); err != nil {
		t.Fatal(err)
	}
	if err := dsa.GenerateKey(&k, rand.Reader); err != nil {
		t.Fatal(err)
	}
	der := func(v any) []byte {
		t.Helper()
		out, err := asn1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	random := make([]byte, 448)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	legacy := der(struct {
		Version       int
		P, Q, G, Y, X *big.Int
	}{0, k.P, k.Q, k.G, k.Y, k.X})
	pkcs8 := der(struct {
		Version   int
		Algorithm pkix.AlgorithmIdentifier
		Key       []byte
	}{0, pkix.AlgorithmIdentifier{
		Algorithm:  asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1},
		Parameters: asn1.RawValue{FullBytes: der(struct{ P, Q, G *big.Int }{k.P, k.Q, k.G})},
	}, der(k.X)})
	const algo = "ssh-dss"
	pub := ssh.Marshal(struct {
		Algo       string
		P, Q, G, Y *big.Int
	}{algo, k.P, k.Q, k.G, k.Y})
	priv := ssh.Marshal(struct {
		Check1, Check2 uint32
		Algo           string
		P, Q, G, Y, X  *big.Int
		Comment        string
	}{1, 1, algo, k.P, k.Q, k.G, k.Y, k.X, ""})
	for pad := byte(1); len(priv)%8 != 0; pad++ {
		priv = append(priv, pad)
	}
	openssh := func(cipher, kdf, options string, private []byte) []byte {
		body := append([]byte("openssh-key-v1\x00"), ssh.Marshal(struct {
			Cipher, KDF, KDFOptions string
			Keys                    uint32
			Public, Private         string
		}{cipher, kdf, options, 1, string(pub), string(private)})...)
		return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: body})
	}
	bcrypt := string(ssh.Marshal(struct {
		Salt   string
		Rounds uint32
	}{"0123456789abcdef", 16}))
	return map[string][]byte{
		"pem": pem.EncodeToMemory(&pem.Block{Type: "DSA PRIVATE KEY", Bytes: legacy}),
		"pem-locked": pem.EncodeToMemory(&pem.Block{Type: "DSA PRIVATE KEY", Bytes: random,
			Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,000102030405060708090A0B0C0D0E0F"}}),
		"openssh":        openssh("none", "none", "", priv),
		"openssh-locked": openssh("aes256-ctr", "bcrypt", bcrypt, random),
		"pkcs8":          pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}),
		"pkcs8-locked":   pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: random}),
	}
}

// Authorized is a key file's public key as an authorized_keys line.
func Authorized(t testing.TB, file []byte) []byte {
	t.Helper()
	signer, err := ssh.ParsePrivateKey(file)
	if err != nil {
		t.Fatal(err)
	}
	return ssh.MarshalAuthorizedKey(signer.PublicKey())
}
