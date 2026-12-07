package sshalgorithms

import (
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/matching"
)

// xcryptoLike is a transport as x/crypto v0.60.0 is: what it implements
// (its supported and insecure names, and the alias its defaults send) and
// its own defaults.
var xcryptoLike = Methods{
	Implemented: Lists{
		Kex: {"mlkem768x25519-sha256", "curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp256", "ecdh-sha2-nistp384", "ecdh-sha2-nistp521",
			"diffie-hellman-group14-sha256", "diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256",
			"diffie-hellman-group14-sha1", "diffie-hellman-group1-sha1", "diffie-hellman-group-exchange-sha1"},
		HostKey: {"rsa-sha2-256-cert-v01@openssh.com", "ssh-ed25519-cert-v01@openssh.com", "ssh-mldsa44-ed25519-cert",
			"rsa-sha2-256", "rsa-sha2-512", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521", "ssh-ed25519",
			"ssh-mldsa-44", "ssh-mldsa-65", "ssh-mldsa-87", "ssh-mldsa44-ed25519", "ssh-rsa", "ssh-rsa-cert-v01@openssh.com"},
		Ciphers: {"aes128-gcm@openssh.com", "aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes128-ctr", "aes192-ctr", "aes256-ctr",
			"aes128-cbc", "3des-cbc", "arcfour256", "arcfour128", "arcfour"},
		MACs: {"hmac-sha2-256-etm@openssh.com", "hmac-sha2-512-etm@openssh.com", "hmac-sha2-256", "hmac-sha2-512", "hmac-sha1", "hmac-sha1-96"},
	},
	Defaults: Lists{
		Kex: {"mlkem768x25519-sha256", "curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp256", "ecdh-sha2-nistp384",
			"ecdh-sha2-nistp521", "diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
		HostKey: {"rsa-sha2-256-cert-v01@openssh.com", "ssh-ed25519-cert-v01@openssh.com", "ecdsa-sha2-nistp256", "rsa-sha2-256",
			"ssh-rsa", "ssh-ed25519", "ssh-mldsa-44"},
		Ciphers: {"aes128-gcm@openssh.com", "aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes128-ctr", "aes192-ctr", "aes256-ctr"},
		MACs:    {"hmac-sha2-256-etm@openssh.com", "hmac-sha2-512-etm@openssh.com", "hmac-sha2-256", "hmac-sha2-512", "hmac-sha1", "hmac-sha1-96"},
	},
}

// opensshLike is a transport as OpenSSH 10.2 is: ssh -Q's names and
// ssh -G's lists.
var opensshLike = Methods{
	Implemented: Lists{
		Kex: {"diffie-hellman-group1-sha1", "diffie-hellman-group14-sha1", "diffie-hellman-group14-sha256", "diffie-hellman-group16-sha512",
			"diffie-hellman-group18-sha512", "diffie-hellman-group-exchange-sha1", "diffie-hellman-group-exchange-sha256",
			"ecdh-sha2-nistp256", "ecdh-sha2-nistp384", "ecdh-sha2-nistp521", "curve25519-sha256", "curve25519-sha256@libssh.org",
			"sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com", "mlkem768x25519-sha256"},
		HostKey: {"ssh-ed25519", "ssh-ed25519-cert-v01@openssh.com", "sk-ssh-ed25519@openssh.com", "ecdsa-sha2-nistp256",
			"ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521", "webauthn-sk-ecdsa-sha2-nistp256@openssh.com", "ssh-rsa",
			"rsa-sha2-256", "rsa-sha2-512", "rsa-sha2-512-cert-v01@openssh.com"},
		Ciphers: {"3des-cbc", "aes128-cbc", "aes192-cbc", "aes256-cbc", "aes128-ctr", "aes192-ctr", "aes256-ctr",
			"aes128-gcm@openssh.com", "aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com"},
		MACs: {"hmac-sha1", "hmac-sha1-96", "hmac-sha2-256", "hmac-sha2-512", "hmac-md5", "hmac-md5-96", "umac-64@openssh.com",
			"umac-128@openssh.com", "hmac-sha1-etm@openssh.com", "hmac-sha1-96-etm@openssh.com", "hmac-sha2-256-etm@openssh.com",
			"hmac-sha2-512-etm@openssh.com", "hmac-md5-etm@openssh.com", "hmac-md5-96-etm@openssh.com", "umac-64-etm@openssh.com",
			"umac-128-etm@openssh.com"},
	},
	Defaults: Lists{
		Kex: {"mlkem768x25519-sha256", "sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com", "curve25519-sha256",
			"curve25519-sha256@libssh.org", "ecdh-sha2-nistp256", "ecdh-sha2-nistp384", "ecdh-sha2-nistp521",
			"diffie-hellman-group-exchange-sha256", "diffie-hellman-group16-sha512", "diffie-hellman-group18-sha512",
			"diffie-hellman-group14-sha256"},
		HostKey: {"ssh-ed25519-cert-v01@openssh.com", "rsa-sha2-512-cert-v01@openssh.com", "ssh-ed25519", "ecdsa-sha2-nistp256",
			"ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521", "sk-ssh-ed25519@openssh.com", "rsa-sha2-512", "rsa-sha2-256"},
		Ciphers: {"chacha20-poly1305@openssh.com", "aes128-gcm@openssh.com", "aes256-gcm@openssh.com", "aes128-ctr", "aes192-ctr", "aes256-ctr"},
		MACs: {"umac-64-etm@openssh.com", "umac-128-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512-etm@openssh.com",
			"hmac-sha1-etm@openssh.com", "umac-64@openssh.com", "umac-128@openssh.com", "hmac-sha2-256", "hmac-sha2-512", "hmac-sha1"},
	},
}

// TestRankedStrongestFirst: karvi's ranked lists, post-quantum first, AES
// 256 then 192 then 128 and GCM, CTR, CBC; Ranked is a copy.
func TestRankedStrongestFirst(t *testing.T) {
	want := Lists{
		HostKey: {"ssh-mldsa-87", "ssh-mldsa-65", "ssh-mldsa44-ed25519", "ssh-mldsa-44", "ssh-ed25519",
			"ecdsa-sha2-nistp521", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
		Kex: {"mlkem768x25519-sha256", "sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com", "curve25519-sha256",
			"curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256",
			"diffie-hellman-group18-sha512", "diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256",
			"diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
		Ciphers: {"aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes256-ctr", "aes256-cbc", "aes192-ctr",
			"aes128-gcm@openssh.com", "aes128-ctr"},
		MACs: {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512", "hmac-sha2-256", "hmac-sha1"},
	}
	r := Ranked()
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("ranked %v", r)
	}
	r[Ciphers][0] = "changed"
	if Ranked()[Ciphers][0] != "aes256-gcm@openssh.com" {
		t.Fatal("Ranked shares its slices")
	}
	for _, k := range Kinds {
		if code, err := CheckList(k, Ranked()[k], nil); err != nil {
			t.Fatalf("%s ranked: %s %v", k, code, err)
		}
	}
}

// TestOfferIsAnOrder: each transport offers karvi's ranked names it
// implements in karvi's order, then its own other defaults in its own
// order, less every prohibited name; the states match the methods
// mock-up's "on" rows for this host.
func TestOfferIsAnOrder(t *testing.T) {
	for _, c := range []struct {
		transport string
		m         Methods
		want      Lists
	}{
		{"native", xcryptoLike, Lists{
			Kex: {"mlkem768x25519-sha256", "curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256",
				"diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256", "diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
			HostKey: {"ssh-mldsa-87", "ssh-mldsa-65", "ssh-mldsa44-ed25519", "ssh-mldsa-44", "ssh-ed25519",
				"ecdsa-sha2-nistp521", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
			Ciphers: {"aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes256-ctr", "aes192-ctr", "aes128-gcm@openssh.com", "aes128-ctr"},
			MACs:    {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512", "hmac-sha2-256", "hmac-sha1"},
		}},
		{"system", opensshLike, Lists{
			Kex: {"mlkem768x25519-sha256", "sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com", "curve25519-sha256",
				"curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256",
				"diffie-hellman-group18-sha512", "diffie-hellman-group16-sha512", "diffie-hellman-group-exchange-sha256",
				"diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"},
			HostKey: {"ssh-ed25519", "ecdsa-sha2-nistp521", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp256", "rsa-sha2-512", "rsa-sha2-256", "ssh-rsa"},
			Ciphers: {"aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com", "aes256-ctr", "aes256-cbc", "aes192-ctr",
				"aes128-gcm@openssh.com", "aes128-ctr"},
			MACs: {"hmac-sha2-512-etm@openssh.com", "hmac-sha2-256-etm@openssh.com", "hmac-sha2-512", "hmac-sha2-256", "hmac-sha1",
				"umac-128-etm@openssh.com", "hmac-sha1-etm@openssh.com", "umac-128@openssh.com"},
		}},
	} {
		got, err := Ranked().Offer(c.transport, c.m.Implements, c.m.Defaults, nil)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s offered %v %v\nwant %v", c.transport, got, err, c.want)
		}
	}
}

// TestWeakNames: the three names kept on for old devices, each of its own
// kind alone.
// TestUnion: each name once, at its first place, in order.
func TestUnion(t *testing.T) {
	for _, c := range []struct {
		lists [][]string
		want  []string
	}{
		{nil, nil},
		{[][]string{{"a", "b"}, {"c"}}, []string{"a", "b", "c"}},
		{[][]string{{"b", "a", "b"}, {"c", "a"}}, []string{"b", "a", "c"}},
	} {
		if got := Union(c.lists...); !slices.Equal(got, c.want) {
			t.Errorf("Union(%q) = %q, want %q", c.lists, got, c.want)
		}
	}
}

func TestWeakNames(t *testing.T) {
	want := map[Kind]string{Kex: "diffie-hellman-group14-sha1", HostKey: "ssh-rsa", Ciphers: "aes256-cbc"}
	for _, k := range Kinds {
		for _, name := range slices.Concat(xcryptoLike.Implemented[k], opensshLike.Implemented[k], ranked[k]) {
			if got := Weak(k, name); got != (want[k] == name) {
				t.Errorf("Weak(%s, %q) = %t", k, name, got)
			}
		}
	}
	if Weak(Ciphers, "ssh-rsa") || Weak(MACs, "aes256-cbc") {
		t.Error("a weak name counted under another kind")
	}
}

// TestWeakNamesOffered: the three names kept for compatibility are on
// under karvi's lists.
func TestWeakNamesOffered(t *testing.T) {
	for _, c := range []struct {
		m     Methods
		kind  Kind
		name  string
		where string
	}{
		{xcryptoLike, Kex, "diffie-hellman-group14-sha1", "native"},
		{opensshLike, Kex, "diffie-hellman-group14-sha1", "system"},
		{xcryptoLike, HostKey, "ssh-rsa", "native"},
		{opensshLike, HostKey, "ssh-rsa", "system"},
		{opensshLike, Ciphers, "aes256-cbc", "system"},
	} {
		got, err := Ranked().Offer(c.where, c.m.Implements, c.m.Defaults, nil)
		if err != nil || !slices.Contains(got[c.kind], c.name) {
			t.Errorf("%s: %s not offered: %v %v", c.where, c.name, got[c.kind], err)
		}
	}
}

// TestWeakOnlyFromTheList: a transport's own defaults never add a weak
// name. One is offered only where the device's list names it, at the
// list's place and once, for each kind that has one.
func TestWeakOnlyFromTheList(t *testing.T) {
	all := func(Kind, string) bool { return true }
	for _, c := range []struct {
		kind                Kind
		weak, strong, other string
	}{
		{Kex, "diffie-hellman-group14-sha1", "curve25519-sha256", "ecdh-sha2-nistp256"},
		{HostKey, "ssh-rsa", "ssh-ed25519", "rsa-sha2-512"},
		{Ciphers, "aes256-cbc", "aes256-ctr", "aes128-ctr"},
	} {
		for _, row := range []struct {
			name                 string
			list, defaults, want []string
		}{
			{"the defaults alone", []string{c.strong}, []string{c.weak, c.other}, []string{c.strong, c.other}},
			{"the list alone", []string{c.strong, c.weak}, []string{c.other}, []string{c.strong, c.weak, c.other}},
			{"both", []string{c.strong, c.weak}, []string{c.weak, c.other}, []string{c.strong, c.weak, c.other}},
		} {
			lists := Lists{Kex: {"curve25519-sha256"}, HostKey: {"ssh-ed25519"}, Ciphers: {"aes256-ctr"}, MACs: {"hmac-sha2-256"}}
			lists[c.kind] = row.list
			got, err := lists.Offer("t", all, Lists{c.kind: row.defaults}, nil)
			if err != nil || !slices.Equal(got[c.kind], row.want) {
				t.Errorf("%s, %s in %s: offered %q %v, want %q", c.kind, c.weak, row.name, got[c.kind], err, row.want)
			}
		}
	}
}

// TestCBCOnlyWhenConfigured: aes128-cbc and aes192-cbc, implemented and
// in no default list, are off until a profile names them; a named one
// follows the device's other names, before the transport's own.
func TestCBCOnlyWhenConfigured(t *testing.T) {
	for _, m := range []Methods{xcryptoLike, opensshLike} {
		got, err := Ranked().Offer("t", m.Implements, m.Defaults, nil)
		if err != nil || slices.Contains(got[Ciphers], "aes128-cbc") || slices.Contains(got[Ciphers], "aes192-cbc") {
			t.Fatalf("defaults offered %v %v", got[Ciphers], err)
		}
	}
	lists := Apply(Ranked(), map[string]any{"ciphers-append": []any{"aes128-cbc"}})
	got, err := lists.Offer("native", xcryptoLike.Implements, xcryptoLike.Defaults, nil)
	if err != nil || strings.Join(got[Ciphers], ",") != "aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr,aes192-ctr,aes128-gcm@openssh.com,aes128-ctr,aes128-cbc" {
		t.Fatalf("appended offered %v %v", got[Ciphers], err)
	}
	// A replaced list leads; the transport's other defaults follow it.
	lists = Apply(Ranked(), map[string]any{"ciphers": []any{"aes128-cbc", "aes192-cbc"}})
	got, err = lists.Offer("system", opensshLike.Implements, opensshLike.Defaults, nil)
	if err != nil || strings.Join(got[Ciphers], ",") != "aes128-cbc,aes192-cbc,chacha20-poly1305@openssh.com,aes128-gcm@openssh.com,aes256-gcm@openssh.com,aes128-ctr,aes192-ctr,aes256-ctr" {
		t.Fatalf("replaced offered %v %v", got[Ciphers], err)
	}
	// A transport passes over a configured name it lacks.
	got, err = lists.Offer("native", xcryptoLike.Implements, xcryptoLike.Defaults, nil)
	if err != nil || got[Ciphers][0] != "aes128-cbc" || slices.Contains(got[Ciphers], "aes192-cbc") {
		t.Fatalf("native offered %v %v", got[Ciphers], err)
	}
}

// TestOfferNothingToOffer: a list the transport implements none of, with
// no defaults of its own, or a weak one alone, is
// ssh_algorithms_unavailable.
func TestOfferNothingToOffer(t *testing.T) {
	_, err := Lists{HostKey: {"ssh-ed25519"}, Kex: {"curve25519-sha256"}, Ciphers: {"aes256-cbc"}, MACs: {"hmac-sha1"}}.Offer("native", xcryptoLike.Implements, nil, nil)
	if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.HasSuffix(err.Error(), "native has no cipher algorithm left to offer: each name of the list (aes256-cbc) and its own defaults is prohibited, not implemented, or weak and not in the list") {
		t.Fatalf("unavailable: %v", err)
	}
	_, err = Lists{HostKey: {"x509v3-ssh-rsa"}, Kex: {"curve25519-sha256"}, Ciphers: {"aes256-ctr"}, MACs: {"hmac-sha1"}}.Offer("native", xcryptoLike.Implements, Lists{HostKey: {"ssh-rsa"}}, nil)
	if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.HasSuffix(err.Error(), "native has no host key algorithm left to offer: each name of the list (x509v3-ssh-rsa) and its own defaults is prohibited, not implemented, or weak and not in the list") {
		t.Fatalf("a weak default alone: %v", err)
	}
}

func TestProhibited(t *testing.T) {
	for _, c := range []struct {
		kind Kind
		name string
		want bool
	}{
		{HostKey, "ssh-dss", true},
		{HostKey, "ssh-ed25519-cert-v01@openssh.com", true},
		{HostKey, "ssh-mldsa-65-cert-v01@golang.org", true},
		{HostKey, "ssh-mldsa44-ed25519-cert", true},
		{HostKey, "sk-ssh-ed25519@openssh.com", true},
		{HostKey, "webauthn-sk-ecdsa-sha2-nistp256@openssh.com", true},
		{HostKey, "sk-a/b", true},
		{HostKey, "webauthn-a/b", true},
		{HostKey, "a/b-cert", true},
		{HostKey, "a/b-cert-v01@openssh.com", true},
		{HostKey, "a/b-cert-v01", false},
		{HostKey, "ssh-mldsa44-ed25519", false},
		{HostKey, "ssh-rsa", false},
		{Ciphers, "3des-cbc", true},
		{Ciphers, "arcfour128", true},
		{Ciphers, "none", true},
		{Ciphers, "aes128-cbc", false},
		{MACs, "hmac-md5-96-etm@openssh.com", true},
		{MACs, "umac-64@openssh.com", true},
		{MACs, "umac-128@openssh.com", false},
		{Kex, "diffie-hellman-group1-sha1", false},
	} {
		if got := Prohibited(c.kind, c.name); got != c.want {
			t.Errorf("%s %s: %t", c.kind, c.name, got)
		}
	}
}

// TestProhibitedWith: a name is out when karvi prohibits it for its kind or
// ssh-algorithms.prohibit names it, whatever its kind there.
func TestProhibitedWith(t *testing.T) {
	prohibit := []string{"ssh-rsa", "aes128-ctr"}
	for _, c := range []struct {
		kind Kind
		name string
		want bool
	}{
		{HostKey, "ssh-dss", true},       // karvi's
		{HostKey, "sk-a/b", true},        // karvi's form
		{HostKey, "ssh-rsa", true},       // the site's
		{Ciphers, "aes128-ctr", true},    // the site's
		{HostKey, "rsa-sha2-512", false}, // neither
		{Ciphers, "ssh-rsa", true},       // the site's list holds names of any kind
		{MACs, "ssh-dss", false},         // karvi's for host keys alone
		{Ciphers, "aes256-ctr", false},   // neither
	} {
		if got := ProhibitedWith(c.kind, c.name, prohibit); got != c.want {
			t.Errorf("%s %s: %t, want %t", c.kind, c.name, got, c.want)
		}
	}
}

// TestCheckList: a configured list may name any name a transport may
// implement; an empty list, a name karvi prohibits, one the site prohibits,
// and a name twice are refused. Whether a transport implements a name is
// transportselect's check.
func TestCheckList(t *testing.T) {
	cases := []struct {
		kind     Kind
		names    []string
		prohibit []string
		code     string
	}{
		{Ciphers, nil, nil, "config_ssh_algorithm_list_empty"},
		{Ciphers, []string{"aes256-gcm@openssh.com", "aes256-gcm@openssh.com"}, nil, "config_ssh_algorithm_duplicate"},
		{Ciphers, []string{"3des-cbc"}, nil, "config_ssh_algorithm_forbidden"},
		{HostKey, []string{"ssh-ed25519", "ssh-rsa"}, []string{"ssh-rsa"}, "config_ssh_algorithm_forbidden"},
		{Kex, []string{"sntrup761x25519-sha512"}, []string{"ssh-rsa"}, ""},
		{HostKey, []string{"ssh-mldsa-87"}, nil, ""},
		{Ciphers, []string{"aes128-ctr", "aes128-cbc", "aes192-cbc"}, nil, ""},
		{Kex, []string{"diffie-hellman-group1-sha1"}, nil, ""},
		{MACs, []string{"umac-128@openssh.com"}, nil, ""},
	}
	for _, c := range cases {
		code, err := CheckList(c.kind, c.names, c.prohibit)
		if code != c.code || (c.code == "") != (err == nil) {
			t.Errorf("%s %q: code %q err %v, want %q", c.kind, c.names, code, err, c.code)
		}
	}
}

func TestCheckProfileAndApply(t *testing.T) {
	global := Ranked()
	ok := map[string]any{"kex-append": []any{"diffie-hellman-group1-sha1"}, "ciphers": []any{"aes128-ctr", "aes128-cbc"}}
	if err := CheckProfile(ok, global, nil); err != nil {
		t.Fatal(err)
	}
	got := Apply(global, ok)
	if kex := got[Kex]; kex[len(kex)-1] != "diffie-hellman-group1-sha1" || len(kex) != len(global[Kex])+1 {
		t.Fatalf("kex %q", kex)
	}
	if !reflect.DeepEqual(got[Ciphers], []string{"aes128-ctr", "aes128-cbc"}) || !reflect.DeepEqual(got[MACs], global[MACs]) {
		t.Fatalf("applied %v", got)
	}
	if !reflect.DeepEqual(global, Ranked()) {
		t.Fatal("Apply changed the global lists")
	}
	for _, c := range []struct {
		profile map[string]any
		code    string
	}{
		{map[string]any{}, "config_ssh_algorithms_profile_empty"},
		{map[string]any{"kex": []any{"curve25519-sha256"}, "kex-append": []any{"diffie-hellman-group1-sha1"}}, "config_ssh_algorithms_profile_list_conflict"},
		{map[string]any{"ciphers-append": []any{"aes128-ctr"}}, "config_ssh_algorithm_duplicate"},
		{map[string]any{"ciphers-append": []any{"3des-cbc"}}, "config_ssh_algorithm_forbidden"},
		{map[string]any{"kex-append": []any{"diffie-hellman-group1-sha1"}}, "config_ssh_algorithm_forbidden"},
		{map[string]any{"macs": []any{}}, "config_ssh_algorithm_list_empty"},
	} {
		err := CheckProfile(c.profile, global, []string{"diffie-hellman-group1-sha1"})
		pe, isProfile := err.(*ProfileError)
		if !isProfile || pe.Code != c.code {
			t.Errorf("%v: %v, want %s", c.profile, err, c.code)
		}
	}
}

func TestSelect(t *testing.T) {
	global := Ranked()
	profiles := map[string]map[string]any{
		"old":  {"ciphers-append": []any{"aes128-cbc"}},
		"lab":  {"kex-append": []any{"diffie-hellman-group1-sha1"}},
		"lab2": {"macs-append": []any{"umac-128@openssh.com"}},
	}
	rules := []map[string]any{
		{"profile": "old", "device-group": "legacy"},
		{"profile": "lab", "address-cidr": "192.0.2.0/24"},
		{"profile": "lab2", "address-cidr": "192.0.2.0/25"},
	}
	f := matching.Fields{Name: "r1", Address: netip.MustParseAddr("198.51.100.1"), Groups: []string{"core"}}
	s, err := Select(global, profiles, rules, f)
	if err != nil || s.Profile != "" || s.Rule != -1 || !reflect.DeepEqual(s.Lists, global) {
		t.Fatalf("unmatched: %+v %v", s, err)
	}
	if got := s.Describe(); got != "profile=global host-key="+strings.Join(global[HostKey], ",")+" kex="+strings.Join(global[Kex], ",")+" ciphers="+strings.Join(global[Ciphers], ",")+" macs="+strings.Join(global[MACs], ",") {
		t.Fatalf("describe %q", got)
	}
	f.Groups = []string{"legacy"}
	if s, err = Select(global, profiles, rules, f); err != nil || s.Profile != "old" || s.Rule != 0 || s.Lists[Ciphers][len(s.Lists[Ciphers])-1] != "aes128-cbc" {
		t.Fatalf("group rule: %+v %v", s, err)
	}
	if !strings.HasPrefix(s.Describe(), "profile=old rule=ssh-algorithms-map.0 host-key=") {
		t.Fatalf("describe %q", s.Describe())
	}
	f.Groups, f.Address = nil, netip.MustParseAddr("192.0.2.10")
	if s, err = Select(global, profiles, rules, f); err != nil || s.Profile != "lab2" {
		t.Fatalf("longest prefix: %+v %v", s, err)
	}
	rules = append(rules, map[string]any{"profile": "lab", "address-cidr": "192.0.2.0/25"})
	if _, err = Select(global, profiles, rules, f); errorcodes.Of(err) != "ssh_algorithms_map_ambiguous" || !strings.Contains(err.Error(), "ssh-algorithms-map.2, ssh-algorithms-map.3") {
		t.Fatalf("ambiguous: %v", err)
	}
}

func TestNegotiationFailed(t *testing.T) {
	err := NegotiationFailed(Kex, []string{"curve25519-sha256"}, []string{"diffie-hellman-group1-sha1", "kex-strict-s-v00@openssh.com"})
	if errorcodes.Of(err) != "ssh_algorithm_negotiation_failed" || !strings.HasSuffix(err.Error(), "no key exchange algorithm in common: karvi offered curve25519-sha256; the device offered diffie-hellman-group1-sha1") {
		t.Fatalf("%v", err)
	}
}

// prohibitedNames are the names karvi prohibits, written out here, so a
// name dropped from the package's own list fails: the listed names, and
// examples of each host-key pattern (*-cert-v01@*, *-cert, sk-*,
// webauthn-*).
var prohibitedNames = Lists{
	HostKey: {"ssh-dss", "ssh-ed25519-cert-v01@openssh.com", "rsa-sha2-512-cert-v01@openssh.com", "ssh-mldsa-65-cert-v01@golang.org",
		"ssh-mldsa44-ed25519-cert", "sk-ssh-ed25519@openssh.com", "sk-ecdsa-sha2-nistp256@openssh.com", "webauthn-sk-ecdsa-sha2-nistp256@openssh.com"},
	Ciphers: {"3des-cbc", "blowfish-cbc", "cast128-cbc", "rijndael-cbc@lysator.liu.se", "arcfour", "arcfour128", "arcfour256", "none"},
	MACs: {"hmac-md5", "hmac-md5-etm@openssh.com", "hmac-md5-96", "hmac-md5-96-etm@openssh.com",
		"hmac-sha1-96", "hmac-sha1-96-etm@openssh.com", "umac-64@openssh.com", "umac-64-etm@openssh.com"},
}

// TestProhibitedNamesNeverPass: CheckList refuses, and Offer drops, every
// name karvi prohibits, from a configured list and from a transport's own
// defaults alike, even where the transport implements it.
func TestProhibitedNamesNeverPass(t *testing.T) {
	all := func(Kind, string) bool { return true }
	for kind, names := range prohibitedNames {
		for _, name := range names {
			code, err := CheckList(kind, []string{name}, nil)
			if code != "config_ssh_algorithm_forbidden" || err == nil || err.Error() != fmt.Sprintf("%q is prohibited", name) {
				t.Errorf("%s %s: %q %v", kind, name, code, err)
			}
			lists := Ranked()
			lists[kind] = append(lists[kind], name)
			offered, err := lists.Offer("t", all, Lists{kind: {name}}, nil)
			if err != nil || slices.Contains(offered[kind], name) {
				t.Errorf("%s %s offered: %v %v", kind, name, offered[kind], err)
			}
		}
	}
}

// TestSiteProhibitions: a name in ssh-algorithms.prohibit, of any list, is
// refused in a configured list with a message that names the setting, and
// never offered, from the device's lists or the transport's own defaults.
// Nothing left to offer is ssh_algorithms_unavailable.
func TestSiteProhibitions(t *testing.T) {
	prohibit := []string{"hmac-sha1", "ssh-rsa", "curve25519-sha256"}
	if code, err := CheckList(MACs, []string{"hmac-sha2-256", "hmac-sha1"}, prohibit); code != "config_ssh_algorithm_forbidden" || err.Error() != `"hmac-sha1" is prohibited by ssh-algorithms.prohibit` {
		t.Fatalf("site: %q %v", code, err)
	}
	if code, err := CheckList(Ciphers, []string{"3des-cbc"}, []string{"3des-cbc"}); code != "config_ssh_algorithm_forbidden" || err.Error() != `"3des-cbc" is prohibited` {
		t.Fatalf("karvi's own first: %q %v", code, err)
	}
	for _, m := range []Methods{xcryptoLike, opensshLike} {
		got, err := Ranked().Offer("t", m.Implements, m.Defaults, prohibit)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range Kinds {
			for _, name := range prohibit {
				if slices.Contains(got[k], name) {
					t.Errorf("%s %s offered: %v", k, name, got[k])
				}
			}
		}
	}
	_, err := Lists{HostKey: {"ssh-rsa"}, Kex: {"curve25519-sha256"}, Ciphers: {"aes256-ctr"}, MACs: {"hmac-sha1"}}.Offer("native", xcryptoLike.Implements, Lists{MACs: {"hmac-sha1"}}, prohibit)
	if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.HasSuffix(err.Error(), "native has no host key algorithm left to offer: each name of the list (ssh-rsa) and its own defaults is prohibited, not implemented, or weak and not in the list") {
		t.Fatalf("unavailable: %v", err)
	}
	if code, err := CheckProhibit(nil); code != "" || err != nil {
		t.Fatalf("empty: %q %v", code, err)
	}
	if code, err := CheckProhibit([]string{"ssh-rsa", "hmac-sha1", "ssh-rsa"}); code != "config_ssh_algorithm_duplicate" || err == nil {
		t.Fatalf("twice: %q %v", code, err)
	}
	for name, want := range map[string]bool{"3des-cbc": true, "umac-64@openssh.com": true, "sk-ssh-ed25519@openssh.com": true, "ssh-rsa": false, "hmac-sha1": false} {
		if ProhibitedAnyKind(name) != want {
			t.Errorf("ProhibitedAnyKind(%s) != %t", name, want)
		}
	}
}

// TestValidName: a name as SSH spells one (RFC 4251 section 6) is 1 to 64
// bytes of printable US-ASCII, with no comma and no space.
func TestValidName(t *testing.T) {
	for _, name := range []string{"ssh-ed25519", "mlkem768x25519-sha256", "aes256-gcm@openssh.com", "!", "~", strings.Repeat("a", 64)} {
		if !ValidName(name) {
			t.Errorf("%q refused", name)
		}
	}
	for _, name := range []string{"", strings.Repeat("a", 65), "ssh-rsa x", "ssh-rsa,ssh-dss", "ssh-rsa\n", "\tssh-rsa", "ssh-rsa\x7f", "ssh-rsa\x00", "ssh-rsaé"} {
		if ValidName(name) {
			t.Errorf("%q taken", name)
		}
	}
}
