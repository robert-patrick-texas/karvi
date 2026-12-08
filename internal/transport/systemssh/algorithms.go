package systemssh

import (
	"regexp"
	"strings"
	"sync"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Implemented is what the OpenSSH at binary implements, from ssh -Q run
// with the environment the transport gives ssh, and each kind whose query
// failed: the configuration check's question
// (sshalgorithms.OpenSSHImplemented).
func Implemented(cfg configload.Snapshot, binary string) (sshalgorithms.Lists, map[sshalgorithms.Kind]error) {
	return sshalgorithms.OpenSSHImplemented(binary, childEnvironment(cfg))
}

// methods is what the OpenSSH at binary implements and its own defaults
// (sshalgorithms.OpenSSH), ssh -Q and ssh -G run with the environment the
// transport gives ssh. failed holds each query that failed, and each is a
// debug line naming it and why.
func methods(cfg configload.Snapshot, binary string, debug func(string)) (m sshalgorithms.Methods, failed []error) {
	m, failed = sshalgorithms.OpenSSH(binary, childEnvironment(cfg))
	if debug != nil {
		for _, err := range failed {
			debug("system SSH query " + errorcodes.Text(err))
		}
	}
	return m, failed
}

// implementsBy is m.Implements, but a list the binary did not answer -Q
// for passes as written: every real OpenSSH answers, and a stand-in that
// does not is given the device's list.
func implementsBy(m sshalgorithms.Methods) func(sshalgorithms.Kind, string) bool {
	return func(kind sshalgorithms.Kind, name string) bool {
		if _, answered := m.Implemented[kind]; !answered {
			return true
		}
		return m.Implements(kind, name)
	}
}

// HostKeyPolicy is policy as system reads a device's stored keys: through
// the host-key algorithms the OpenSSH at binary implements (implementsBy:
// every one when ssh -Q does not answer), with ssh-algorithms.prohibit beside
// karvi's own prohibitions. Open and the dry run both use it. OpenSSH is
// asked only when a stored key needs it, so a dry run of a device with
// none runs no OpenSSH.
func HostKeyPolicy(policy hostkey.Policy, cfg configload.Snapshot, binary string) hostkey.Policy {
	var once sync.Once
	var implements func(sshalgorithms.Kind, string) bool
	policy.Implements = func(algorithm string) bool {
		once.Do(func() {
			m, _ := methods(cfg, binary, nil)
			implements = implementsBy(m)
		})
		return implements(sshalgorithms.HostKey, algorithm)
	}
	policy.Prohibit = cfg.SSHAlgorithmsProhibit()
	return policy
}

var negotiationDiagnostic = regexp.MustCompile(`no matching (key exchange method|cipher|MAC|host key type) found\. Their offer: (\S+)`)

// negotiationFailure reads OpenSSH's "Unable to negotiate ... no matching X
// found. Their offer: ..." into ssh_algorithm_negotiation_failed, naming the
// list offered holds; the host key case under a filtered list is the
// caller's (hostkey.TypesNotOffered).
func negotiationFailure(diagnostic string, offered sshalgorithms.Lists) (sshalgorithms.Kind, error, bool) {
	m := negotiationDiagnostic.FindStringSubmatch(diagnostic)
	if m == nil {
		return "", nil, false
	}
	kind := map[string]sshalgorithms.Kind{"key exchange method": sshalgorithms.Kex, "cipher": sshalgorithms.Ciphers, "MAC": sshalgorithms.MACs, "host key type": sshalgorithms.HostKey}[m[1]]
	return kind, sshalgorithms.NegotiationFailed(kind, offered[kind], strings.Split(m[2], ",")), true
}
