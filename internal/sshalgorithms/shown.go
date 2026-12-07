package sshalgorithms

import (
	"slices"
	"time"
)

// ProhibitedNames are the names karvi prohibits for kind as a person reads
// them: the listed names, then the forms.
func ProhibitedNames(kind Kind) []string {
	return slices.Concat(prohibited[kind], prohibitedForms[kind])
}

// AskTimeout bounds each question karvi puts to an OpenSSH executable:
// ssh -Q and ssh -G here, ssh -V and ssh-keygen -y for ssh methods.
func AskTimeout() time.Duration { return opensshTimeout }
