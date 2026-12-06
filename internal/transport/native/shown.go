package native

import (
	"os"
	"runtime/debug"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// xcrypto is the module native is built on.
const xcrypto = "golang.org/x/crypto"

// Offered is what native offers for lists, less karvi's and prohibit's
// names: a session's own offer, the aes128-cbc rule and the libssh alias's
// included. A list left empty is its error.
func Offered(lists sshalgorithms.Lists, prohibit []string) (sshalgorithms.Lists, error) {
	offered, _, err := offer(lists, prohibit)
	return offered, err
}

// Library is x/crypto and the version the build recorded,
// "golang.org/x/crypto v0.60.0"; the module alone when the build recorded
// none.
func Library() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == xcrypto {
				return xcrypto + " " + dep.Version
			}
		}
	}
	return xcrypto
}

// cantRead is the words for a key file, or a device's host-key type, of a
// type or form x/crypto does not read.
const cantRead = "x/crypto can't read it"

// KeyPassed is why native passes over the key file at path, read as a
// session reads it (readSigner): "" when native takes the key; cantRead
// for a type or form x/crypto does not read; else a session's own words
// (passReason).
func KeyPassed(path string) string {
	_, err := readSigner(path)
	return passedWhy(err)
}

// passedWhy is KeyPassed's words for readSigner's error.
func passedWhy(err error) string {
	if err == nil {
		return ""
	}
	if reason := passReason(err); reason != "unsupported" {
		return reason
	}
	return cantRead
}

// readSigner reads the key file at path as a session signs with it:
// x/crypto parses the file, and the signer takes its type's algorithms
// (algorithmSigner). The file's bytes are cleared once parsed.
func readSigner(path string) (ssh.MultiAlgorithmSigner, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(data)
	clear(data)
	if err != nil {
		return nil, err
	}
	return algorithmSigner(signer)
}
