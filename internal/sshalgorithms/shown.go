package sshalgorithms

import (
	"slices"
	"time"
)

// weak are the names kept on for devices that offer nothing stronger; a
// later release turns them off (ROADMAP).
var weak = map[Kind][]string{Kex: {"diffie-hellman-group14-sha1"}, HostKey: {"ssh-rsa"}, Ciphers: {"aes256-cbc"}}

// Weak says whether name is one of kind's weak names.
func Weak(kind Kind, name string) bool { return slices.Contains(weak[kind], name) }

// ProhibitedNames are the names karvi prohibits for kind as a person reads
// them: the listed names, then the forms.
func ProhibitedNames(kind Kind) []string {
	return slices.Concat(prohibited[kind], prohibitedForms[kind])
}

// AskTimeout bounds each question karvi puts to an OpenSSH executable:
// ssh -Q and ssh -G here, ssh -V and ssh-keygen -y for ssh methods.
func AskTimeout() time.Duration { return opensshTimeout }
