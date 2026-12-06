// Package testopenssh writes a stand-in OpenSSH for tests: ssh, which
// answers -V, -Q, and -G from the lists a test gives, and ssh-keygen
// beside it, which loads every key file but one whose name ends in
// Refused. Only test binaries import it.
package testopenssh

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Version is the stand-in's ssh -V line.
const Version = "OpenSSH_10.2p1 Ubuntu-2ubuntu3.8, OpenSSL 3.5.5 27 Jan 2026"

// Refused ends the name of a key file the stand-in's ssh-keygen cannot
// load, as OpenSSH cannot load a key type it does not know.
const Refused = "unknown"

// Options shape the stand-in.
type Options struct {
	// Methods are ssh -Q's answers (Implemented) and ssh -G's lists
	// (Defaults).
	Methods sshalgorithms.Methods
	// FailKex makes ssh -Q kex fail: exit 255, a line on standard error.
	FailKex bool
}

// queries are OpenSSH's -Q names for the lists, and defaults ssh -G's.
var (
	queries  = map[sshalgorithms.Kind]string{sshalgorithms.Kex: "kex", sshalgorithms.HostKey: "HostKeyAlgorithms", sshalgorithms.Ciphers: "cipher", sshalgorithms.MACs: "mac"}
	defaults = map[sshalgorithms.Kind]string{sshalgorithms.Kex: "kexalgorithms", sshalgorithms.HostKey: "hostkeyalgorithms", sshalgorithms.Ciphers: "ciphers", sshalgorithms.MACs: "macs"}
)

// Write writes ssh and ssh-keygen into dir and returns ssh's path. ssh
// answers ssh -G -F none -- NAME alone; any other call exits 255.
func Write(t testing.TB, dir string, o Options) string {
	t.Helper()
	var ssh strings.Builder
	ssh.WriteString("#!/bin/sh\ncase \"$1 $2\" in\n")
	ssh.WriteString("  \"-V \") echo '" + Version + "' >&2 ;;\n")
	for _, k := range sshalgorithms.Kinds {
		reply := "printf '%s\\n' " + strings.Join(o.Methods.Implemented[k], " ")
		if k == sshalgorithms.Kex && o.FailKex {
			reply = "echo 'unknown query' >&2; exit 255"
		}
		ssh.WriteString("  \"-Q " + queries[k] + "\") " + reply + " ;;\n")
	}
	ssh.WriteString("  \"-G -F\")\n    [ \"$3 $4\" = \"none --\" ] || exit 255\n")
	for _, k := range sshalgorithms.Kinds {
		ssh.WriteString("    echo '" + defaults[k] + " " + strings.Join(o.Methods.Defaults[k], ",") + "'\n")
	}
	ssh.WriteString("    ;;\n  *) exit 255 ;;\nesac\n")
	keygen := `#!/bin/sh
case "$5" in
  *` + Refused + `) echo "Load key \"$5\": invalid format" >&2; exit 255 ;;
  *) echo "ssh-ed25519 AAAA" ;;
esac
`
	for name, script := range map[string]string{"ssh": ssh.String(), "ssh-keygen": keygen} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "ssh")
}
