package executor

import (
	"context"
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
)

// withAlgorithmConfig reloads the harness's configuration with sets added
// and collects its debug lines.
func (h *gateHarness) withAlgorithmConfig(sets ...string) func() []string {
	h.t.Helper()
	base := h.exec.opts.Config
	all := []string{
		fmt.Sprintf("ssh.transports.system=%q", base.String("ssh.transports.system")), `ssh.host-key-policy="insecure"`,
		fmt.Sprintf("ssh.known-hosts-file=%q", base.String("ssh.known-hosts-file")),
	}
	cfg, err := configload.Load(configload.Options{HomeDir: filepath.Dir(base.String("ssh.known-hosts-file")), SkipAuto: true, Environment: []string{}, Sets: append(all, sets...)})
	if err != nil {
		h.t.Fatal(err)
	}
	h.exec.opts.Config = cfg
	var mu sync.Mutex
	var lines []string
	h.exec.opts.Debug = func(s string) { mu.Lock(); lines = append(lines, s); mu.Unlock() }
	return func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), lines...) }
}

// TestSSHAlgorithmsMapAmbiguityFailsBeforeContact: two address-cidr rules
// of the same prefix fail the device with
// ssh_algorithms_map_ambiguous before capacity and transport.
func TestSSHAlgorithmsMapAmbiguityFailsBeforeContact(t *testing.T) {
	h := newGateHarness(t, nil, nil)
	h.withAlgorithmConfig(
		`ssh-algorithms-profile.a.ciphers-append=["aes128-cbc"]`, `ssh-algorithms-profile.b.kex-append=["diffie-hellman-group1-sha1"]`,
		`ssh-algorithms-map.0.profile="a"`, `ssh-algorithms-map.0.address-cidr="127.0.0.0/8"`,
		`ssh-algorithms-map.1.profile="b"`, `ssh-algorithms-map.1.address-cidr="127.0.0.0/8"`,
	)
	res, recs := h.run(context.Background())
	if res.Success || res.ErrorCode != "ssh_algorithms_map_ambiguous" || h.transportAttempted() {
		t.Fatalf("result %+v transport=%t", res, h.transportAttempted())
	}
	if recs[0].Error == nil || recs[0].Error.Code != "ssh_algorithms_map_ambiguous" || recs[0].Error.Category != "config" || !strings.Contains(recs[0].Error.Message, "ssh-algorithms-map.0, ssh-algorithms-map.1") {
		t.Fatalf("record 1 %+v", recs[0].Error)
	}
	for _, r := range recs[1:] {
		if r.Status != "not_attempted_prior_command_failure" {
			t.Fatalf("later record %s", r.Status)
		}
	}
}

// TestSSHAlgorithmsProfileSelected is the debug line of the selected
// profile, and of the global section when no rule matches.
func TestSSHAlgorithmsProfileSelected(t *testing.T) {
	h := newGateHarness(t, nil, nil)
	debug := h.withAlgorithmConfig(`ssh-algorithms-profile.old.ciphers-append=["aes128-cbc"]`, `ssh-algorithms-map.0.profile="old"`, `ssh-algorithms-map.0.site="branch"`, `ssh-algorithms-map.1.profile="old"`, `ssh-algorithms-map.1.name="127.0.0.1"`)
	if res, _ := h.run(context.Background()); !res.Success {
		t.Fatalf("result %+v", res)
	}
	found := false
	for _, l := range debug() {
		if strings.HasPrefix(l, "device ssh algorithms target=") {
			found = true
			if !strings.Contains(l, "profile=old rule=ssh-algorithms-map.1 ") || !strings.Contains(l, "ciphers=aes256-gcm@openssh.com,chacha20-poly1305@openssh.com,aes256-ctr,aes256-cbc,aes192-ctr,aes128-gcm@openssh.com,aes128-ctr,aes128-cbc ") {
				t.Fatalf("debug line %q", l)
			}
		}
	}
	if !found {
		t.Fatalf("no algorithm debug line in %q", debug())
	}
}

// TestSSHAlgorithmsSelectsByEachField: SSHAlgorithms selects a device's
// profile by each field a map rule names: its name, its address, its
// platform, its site, and its device group; a device none selects takes
// the global lists.
func TestSSHAlgorithmsSelectsByEachField(t *testing.T) {
	sets := []string{}
	for i, rule := range []string{`name="router1"`, `address-cidr="198.51.100.0/24"`, `platform="linux"`, `site="austin"`, `device-group="legacy"`} {
		profile := fmt.Sprintf("p%d", i)
		sets = append(sets, fmt.Sprintf(`ssh-algorithms-profile.%s.kex=["curve25519-sha256"]`, profile), fmt.Sprintf("ssh-algorithms-map.%d.profile=%q", i, profile), fmt.Sprintf("ssh-algorithms-map.%d.%s", i, rule))
	}
	cfg, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	address := netip.MustParseAddr("192.0.2.10")
	for want, c := range map[string]struct {
		d       executionplan.DeviceProjection
		address netip.Addr
	}{
		"p0":     {executionplan.DeviceProjection{CanonicalName: "router1"}, address},
		"p1":     {executionplan.DeviceProjection{CanonicalName: "router2"}, netip.MustParseAddr("198.51.100.7")},
		"p2":     {executionplan.DeviceProjection{CanonicalName: "router2", Platform: "linux"}, address},
		"p3":     {executionplan.DeviceProjection{CanonicalName: "router2", Site: "austin"}, address},
		"p4":     {executionplan.DeviceProjection{CanonicalName: "router2", Groups: []string{"core", "legacy"}}, address},
		"global": {executionplan.DeviceProjection{CanonicalName: "router2", Site: "dallas", Groups: []string{"core"}}, address},
	} {
		s, err := SSHAlgorithms(cfg, c.d, c.address)
		if err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		if got := s.Profile; got != want && !(want == "global" && got == "" && s.Rule == -1) {
			t.Errorf("%+v: profile %q rule %d, want %s", c.d, got, s.Rule, want)
		}
	}
}
