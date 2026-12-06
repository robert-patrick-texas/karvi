package native

import (
	"slices"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// TestMethodsReadXCrypto: native implements x/crypto's supported and
// insecure names and the names its own defaults send (the libssh alias),
// and no other; its defaults are what x/crypto offers when a list is
// empty, ssh-rsa among the host keys.
func TestMethodsReadXCrypto(t *testing.T) {
	m := Methods()
	for _, c := range []struct {
		kind sshalgorithms.Kind
		name string
		want bool
	}{
		{sshalgorithms.Kex, "mlkem768x25519-sha256", true},
		{sshalgorithms.Kex, "diffie-hellman-group1-sha1", true},
		{sshalgorithms.Kex, "curve25519-sha256@libssh.org", true},
		{sshalgorithms.Kex, "sntrup761x25519-sha512", false},
		{sshalgorithms.Kex, "diffie-hellman-group18-sha512", false},
		{sshalgorithms.HostKey, "ssh-mldsa-87", true},
		{sshalgorithms.HostKey, "ssh-mldsa44-ed25519", true},
		{sshalgorithms.HostKey, "ssh-rsa", true},
		{sshalgorithms.HostKey, "ssh-dss", false},
		{sshalgorithms.Ciphers, "aes128-cbc", true},
		{sshalgorithms.Ciphers, "aes256-cbc", false},
		{sshalgorithms.Ciphers, "aes192-cbc", false},
		{sshalgorithms.MACs, "hmac-sha2-512-etm@openssh.com", true},
		{sshalgorithms.MACs, "umac-128@openssh.com", false},
	} {
		if got := m.Implements(c.kind, c.name); got != c.want {
			t.Errorf("native %s %s: %t", c.kind, c.name, got)
		}
	}
	d := m.Defaults
	if len(d[sshalgorithms.Kex]) == 0 || d[sshalgorithms.Kex][0] != "mlkem768x25519-sha256" || !slices.Contains(d[sshalgorithms.Kex], "diffie-hellman-group14-sha1") ||
		!slices.Contains(d[sshalgorithms.Kex], "curve25519-sha256@libssh.org") || slices.Contains(d[sshalgorithms.Ciphers], "aes128-cbc") || !slices.Contains(d[sshalgorithms.HostKey], "ssh-rsa") || len(d[sshalgorithms.MACs]) == 0 {
		t.Fatalf("defaults %v", d)
	}
	for _, k := range sshalgorithms.Kinds {
		for _, name := range d[k] {
			if !m.Implements(k, name) {
				t.Errorf("default %s %s not implemented", k, name)
			}
		}
	}
}
