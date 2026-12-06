package sshkey_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey"
	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
)

// TestInspect: a key under a passphrase, a hardware-backed key, and a DSA
// key in every form that names the type get their reasons, read from the
// file whatever the key's type (PKCS#8 under a passphrase names none and
// gets the passphrase's); every other file is kept, with its fingerprint
// where the file shows it, even one x/crypto does not read; no case returns
// the contents.
func TestInspect(t *testing.T) {
	plain, want := sshkeytest.Ed25519(t, "")
	if fp, reason := sshkey.Inspect(plain); reason != "" || fp != want {
		t.Fatalf("plain: %q %q, want %q", fp, reason, want)
	}
	rsaKey, rsaFP := sshkeytest.RSA(t)
	if fp, reason := sshkey.Inspect(rsaKey); reason != "" || fp != rsaFP {
		t.Fatalf("RSA: %q %q, want %q", fp, reason, rsaFP)
	}
	locked, _ := sshkeytest.Ed25519(t, "lab passphrase")
	if fp, reason := sshkey.Inspect(locked); fp != "" || reason != sshkey.ReasonPassphrase {
		t.Fatalf("passphrase: %q %q", fp, reason)
	}
	if fp, reason := sshkey.Inspect(sshkeytest.SK(t)); fp != "" || reason != sshkey.ReasonHardware {
		t.Fatalf("sk: %q %q", fp, reason)
	}
	// A key in PKCS#8 that x/crypto reads: the fingerprint is x/crypto's.
	_, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edDER, err := x509.MarshalPKCS8PrivateKey(edPriv)
	if err != nil {
		t.Fatal(err)
	}
	edSigner, err := ssh.NewSignerFromKey(edPriv)
	if err != nil {
		t.Fatal(err)
	}
	if fp, reason := sshkey.Inspect(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: edDER})); reason != "" || fp != ssh.FingerprintSHA256(edSigner.PublicKey()) {
		t.Fatalf("PKCS#8 Ed25519: %q %q", fp, reason)
	}

	// Keys x/crypto does not read are kept: an OpenSSH key of a type it
	// does not know with the fingerprint of the header's public key, an
	// ML-DSA key in PKCS#8 without one. Under a passphrase or of a
	// hardware type, the header alone gives the reason.
	unknown, unknownFP := sshkeytest.OpenSSH(t, "lab-key@example.com", false)
	mldsa := sshkeytest.MLDSA(t)
	for name, file := range map[string][]byte{"unknown type": unknown, "ML-DSA": mldsa} {
		if _, err := ssh.ParsePrivateKey(file); err == nil {
			t.Fatalf("%s: x/crypto reads it; the case needs a key it does not", name)
		}
	}
	if fp, reason := sshkey.Inspect(unknown); reason != "" || fp != unknownFP {
		t.Errorf("unknown type: %q %q, want %q", fp, reason, unknownFP)
	}
	if fp, reason := sshkey.Inspect(mldsa); reason != "" || fp != "" {
		t.Errorf("ML-DSA: %q %q", fp, reason)
	}
	lockedUnknown, _ := sshkeytest.OpenSSH(t, "lab-key@example.com", true)
	lockedSK, _ := sshkeytest.OpenSSH(t, "sk-ssh-ed25519@openssh.com", true)
	ecdsaSK, _ := sshkeytest.OpenSSH(t, "sk-ecdsa-sha2-nistp256@openssh.com", false)
	random := make([]byte, 64)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	lockedPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: random,
		Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,000102030405060708090A0B0C0D0E0F"}})
	for name, tc := range map[string]struct {
		file []byte
		want string
	}{
		"an unknown type under a passphrase": {lockedUnknown, sshkey.ReasonPassphrase},
		"an sk key under a passphrase":       {lockedSK, sshkey.ReasonPassphrase},
		"an ECDSA sk key":                    {ecdsaSK, sshkey.ReasonHardware},
		"a PEM key under a passphrase":       {lockedPEM, sshkey.ReasonPassphrase},
	} {
		if fp, reason := sshkey.Inspect(tc.file); fp != "" || reason != tc.want {
			t.Errorf("%s: %q %q, want %q", name, fp, reason, tc.want)
		}
	}

	dsa := sshkeytest.DSA(t)
	if len(dsa) != 6 {
		t.Fatalf("DSA forms: %d", len(dsa))
	}
	// A key's parameters in a block ahead of it, as openssl dsaparam -genkey
	// writes them.
	dsa["parameters first"] = append(pem.EncodeToMemory(&pem.Block{Type: "DSA PARAMETERS", Bytes: []byte{0x30, 0}}), dsa["pem"]...)
	for form, file := range dsa {
		want := sshkey.ReasonDSA
		if form == "pkcs8-locked" {
			want = sshkey.ReasonPassphrase
		}
		if fp, reason := sshkey.Inspect(file); fp != "" || reason != want {
			t.Errorf("DSA %s: %q %q, want %q", form, fp, reason, want)
		}
	}
	// PKCS#8 under a passphrase is a block of that type whole, in any place
	// in the file; text ahead of it and a certificate after it, as a
	// PKCS#12 file's key and certificate are written out, leave the reason;
	// a DSA block after it gives DSA's, which is ahead of the passphrase's.
	locked8 := dsa["pkcs8-locked"]
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{0x30, 0}})
	parameters := pem.EncodeToMemory(&pem.Block{Type: "EC PARAMETERS", Bytes: []byte{0x06, 0}})
	for name, tc := range map[string]struct {
		file []byte
		want string
	}{
		"a block ahead of PKCS#8 under a passphrase": {append(parameters, locked8...), sshkey.ReasonPassphrase},
		"text ahead of PKCS#8 under a passphrase":    {append([]byte("Bag Attributes\n    friendlyName: lab\n"), locked8...), sshkey.ReasonPassphrase},
		"a certificate after it":                     {append(bytes.Clone(locked8), certificate...), sshkey.ReasonPassphrase},
		// The type alone decides: the block's contents are not read.
		"an empty block of the type": {pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY"}), sshkey.ReasonPassphrase},
		"a header line in the block": {pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Headers: map[string]string{"Comment": "lab"}, Bytes: []byte{0x30, 0}}), sshkey.ReasonPassphrase},
		"a DSA key after it":         {append(bytes.Clone(locked8), dsa["pem"]...), sshkey.ReasonDSA},
	} {
		if fp, reason := sshkey.Inspect(tc.file); fp != "" || reason != tc.want {
			t.Errorf("%s: %q %q, want %q", name, fp, reason, tc.want)
		}
	}
	// Kept, without a fingerprint: a type near the passphrase's, the type
	// of a DSA key outside a key file's own places, an OpenSSH header that
	// ends before its key, a PKCS#8 key of a type no transport signs with,
	// and a file that holds no key.
	x25519, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other, err := x509.MarshalPKCS8PrivateKey(x25519)
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{
		"a longer block type":             bytes.Replace(locked8, []byte("ENCRYPTED PRIVATE KEY"), []byte("ENCRYPTED PRIVATE KEYS"), 2),
		"a block type that ends as it":    bytes.Replace(locked8, []byte("ENCRYPTED PRIVATE KEY"), []byte("AN ENCRYPTED PRIVATE KEY"), 2),
		"the block type in small letters": bytes.Replace(locked8, []byte("ENCRYPTED PRIVATE KEY"), []byte("encrypted private key"), 2),
		"the type in a header":            pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEYS", Headers: map[string]string{"Type": "ENCRYPTED PRIVATE KEY"}, Bytes: []byte{0x30, 0}}),
		"a public key line":               []byte("ssh-dss AAAAB3NzaC1kc3M= lab\n"),
		"an OpenSSH header cut":           []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEA\n-----END OPENSSH PRIVATE KEY-----\n"),
		"a PKCS#8 block of no key":        []byte("-----BEGIN PRIVATE KEY-----\nc3NoLWRzcw==\n-----END PRIVATE KEY-----\n"),
		"an X25519 PKCS#8 key":            pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: other}),
		"no key":                          []byte("not a key\n"),
	} {
		if fp, reason := sshkey.Inspect(file); fp != "" || reason != "" {
			t.Errorf("%s: %q %q", name, fp, reason)
		}
	}
}
