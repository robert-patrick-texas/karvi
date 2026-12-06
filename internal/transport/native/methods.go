package native

import (
	"slices"

	"golang.org/x/crypto/ssh"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Methods is native's methods, read from the vendored
// golang.org/x/crypto/ssh. It implements x/crypto's SupportedAlgorithms and
// InsecureAlgorithms, and every name x/crypto's own defaults send:
// SetDefaults sends curve25519-sha256@libssh.org, which neither list
// names. Its defaults are what x/crypto offers when a list is empty:
// Config.SetDefaults' key exchanges, ciphers, and MACs; for host keys,
// which no exported call gives, every name it implements, as its own
// default list holds each of them.
func Methods() sshalgorithms.Methods {
	supported, insecure := ssh.SupportedAlgorithms(), ssh.InsecureAlgorithms()
	var config ssh.Config
	config.SetDefaults()
	hostKeys := slices.Concat(supported.HostKeys, insecure.HostKeys)
	return sshalgorithms.Methods{
		Implemented: sshalgorithms.Lists{
			sshalgorithms.HostKey: hostKeys,
			sshalgorithms.Kex:     union(supported.KeyExchanges, insecure.KeyExchanges, config.KeyExchanges),
			sshalgorithms.Ciphers: union(supported.Ciphers, insecure.Ciphers, config.Ciphers),
			sshalgorithms.MACs:    union(supported.MACs, insecure.MACs, config.MACs),
		},
		Defaults: sshalgorithms.Lists{
			sshalgorithms.HostKey: slices.Clone(hostKeys),
			sshalgorithms.Kex:     slices.Clone(config.KeyExchanges),
			sshalgorithms.Ciphers: slices.Clone(config.Ciphers),
			sshalgorithms.MACs:    slices.Clone(config.MACs),
		},
	}
}

// union is the names of lists, each once, in order.
func union(lists ...[]string) []string {
	var out []string
	for _, name := range slices.Concat(lists...) {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}
