package sshalgorithms

import (
	"slices"
	"testing"
)

// TestProhibitedNamesAgree: the names shown as prohibited are Prohibited's
// rule: a name is prohibited exactly when it is one shown or a shown form
// (* any text, a slash too) matches it, for every name either transport implements and
// the certificate and security-key names besides; and each form matches
// some name.
func TestProhibitedNamesAgree(t *testing.T) {
	extra := []string{"ssh-dss", "ssh-dss-cert-v01@openssh.com", "sk-ecdsa-sha2-nistp256@openssh.com", "ssh-mldsa-44-cert-v01@golang.org",
		"webauthn-sk-ecdsa-sha2-nistp256@openssh.com", "ssh-ed25519-cert", "none", "blowfish-cbc", "cast128-cbc", "rijndael-cbc@lysator.liu.se",
		"sk-a/b", "webauthn-a/b", "a/b-cert", "a/b-cert-v01@openssh.com", "a/b"}
	for _, k := range Kinds {
		shown := ProhibitedNames(k)
		used := map[string]bool{}
		for _, name := range slices.Concat(xcryptoLike.Implemented[k], opensshLike.Implemented[k], extra) {
			matched := false
			for _, form := range shown {
				if formMatches(form, name) {
					matched, used[form] = true, true
				}
			}
			if matched != Prohibited(k, name) {
				t.Errorf("%s %q: shown %t, Prohibited %t", k, name, matched, Prohibited(k, name))
			}
		}
		for _, form := range shown {
			if !used[form] {
				t.Errorf("%s: %q matches no name", k, form)
			}
		}
	}
	if got := ProhibitedNames(HostKey); !slices.Equal(got, []string{"ssh-dss", "*-cert", "*-cert-v01@*", "sk-*", "webauthn-*"}) {
		t.Errorf("host key: %q", got)
	}
	if len(ProhibitedNames(Kex)) != 0 {
		t.Errorf("kex: %q", ProhibitedNames(Kex))
	}
}
