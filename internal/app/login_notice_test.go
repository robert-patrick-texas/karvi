package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/jobexec"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/records"
)

// sshWatch is login's standard error. It keeps apart each write made after
// the stand-in OpenSSH first ran, which makes the file ran.
type sshWatch struct {
	buf  bytes.Buffer
	ran  string
	late []string
}

func (w *sshWatch) Write(p []byte) (int, error) {
	if _, err := os.Stat(w.ran); err == nil {
		w.late = append(w.late, string(p))
	}
	return w.buf.Write(p)
}

func (w *sshWatch) String() string { return w.buf.String() }

// noticeLogin logs in to targets with the families caps and lookup, under
// sets, without --debug. The stand-in OpenSSH makes the file ran and exits
// 1, so no device is reached.
func noticeLogin(t *testing.T, targets []records.TargetInput, caps resolver.Capabilities, lookup resolver.LookupFunc, roots []string, sets ...string) (CommonOptions, ActivityResult, *sshWatch) {
	t.Helper()
	t.Setenv("NETUSER", "jsmith")
	t.Setenv("NETPASS", "S3cret")
	dir := testsocket.Dir(t)
	ran := filepath.Join(dir, "ran")
	common := loginCommon(t, dir, fakeSSH(t, dir, fmt.Sprintf("touch %q\nexit 1\n", ran)), roots, sets...)
	stderr := &sshWatch{ran: ran}
	streams := IO{Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: stderr}
	result := ExecuteLogin(context.Background(), LoginOptions{CommonOptions: common, Targets: targets, Transport: "system", Lookup: lookup, Capabilities: &caps}, streams)
	return common, result, stderr
}

// answer is a lookup that gives host's IPv4 addresses and nothing else.
func answer(host string, addrs ...string) resolver.LookupFunc {
	return func(_ context.Context, network, name string) ([]netip.Addr, error) {
		if network != "ip4" || name != host {
			return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
		}
		var out []netip.Addr
		for _, a := range addrs {
			out = append(out, netip.MustParseAddr(a))
		}
		return out, nil
	}
}

// TestLoginWritesARunsResolutionNotices: login writes the name lookup's
// notices as a run does: the same warning lines on standard error, each
// once, before OpenSSH runs, with no --debug. A lookup that gives a run no
// notice gives login none. The run's lines are the planner's warnings for
// the same device, configuration, address families and lookup, written as
// a run writes them.
func TestLoginWritesARunsResolutionNotices(t *testing.T) {
	v4 := resolver.Capabilities{IPv4: true}
	dual := resolver.Capabilities{IPv4: true, IPv6: true}
	const notice = "resolution_notice: router1: preferred address family ipv6 is unavailable; using ipv4"
	for _, c := range []struct {
		what   string
		caps   resolver.Capabilities
		lookup resolver.LookupFunc
		set    string
		want   []string // the run's warnings
	}{
		{"preferred family unavailable", v4, answer("router1", "127.0.0.1"), `display.color="never"`, []string{notice}},
		{"in colour", v4, answer("router1", "127.0.0.1"), `display.color="always"`, []string{notice}},
		{"a name transform", v4, answer("router1.example.net", "127.0.0.1"), suffixDefault, []string{notice}},
		{"two addresses", dual, answer("router1", "127.0.0.2", "127.0.0.1"), `display.color="never"`, nil},
		{"one address", dual, answer("router1", "127.0.0.1"), `display.color="never"`, nil},
	} {
		t.Run(c.what, func(t *testing.T) {
			targets := []records.TargetInput{{Kind: "target", Value: "router1"}}
			common, _, stderr := noticeLogin(t, targets, c.caps, c.lookup, nil, `name.address-family-preference="ipv6"`, c.set)
			if _, err := os.Stat(stderr.ran); err != nil {
				t.Fatalf("the login did not run OpenSSH; stderr %q", stderr.String())
			}
			for _, w := range stderr.late {
				if strings.Contains(w, "resolution_notice") {
					t.Errorf("notice after OpenSSH ran: %q", w)
				}
			}
			var login strings.Builder
			for _, line := range strings.SplitAfter(stderr.String(), "\n") {
				if strings.Contains(line, "resolution_notice") {
					login.WriteString(line)
				}
			}

			// The run: the planner's warnings, written as a run writes them.
			cfg := common.Config
			set, err := assembleTargets(context.Background(), common, targets, nil, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			var warnings []string
			if _, err := planner.PlanAddresses(context.Background(), cfg, set.Devices, planner.AddressOptions{Capabilities: &c.caps, Lookup: c.lookup, Warn: func(s string) { warnings = append(warnings, s) }}); err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Fatalf("the run warns %q, want %q", warnings, c.want)
			}
			var run bytes.Buffer
			for _, s := range warnings {
				jobexec.WriteWarning(&run, cfg, s)
			}
			if login.String() != run.String() {
				t.Errorf("login writes %q, a run %q; stderr %q", login.String(), run.String(), stderr.String())
			}
			if c.set == `display.color="always"` && !strings.Contains(login.String(), "\x1b[") {
				t.Errorf("login's notice not coloured: %q", login.String())
			}
		})
	}
}

// TestLoginRefusesALiteralOfAFamilyWithNoSockets: a run records a literal
// address whatever its family. Login connects to it, so it refuses a literal
// of a family that has no sockets, before OpenSSH runs.
func TestLoginRefusesALiteralOfAFamilyWithNoSockets(t *testing.T) {
	for _, c := range []struct {
		literal string
		caps    resolver.Capabilities
	}{
		{"127.0.0.1", resolver.Capabilities{IPv6: true}},
		{"::1", resolver.Capabilities{IPv4: true}},
	} {
		t.Run(c.literal, func(t *testing.T) {
			targets := []records.TargetInput{{Kind: "target", Value: c.literal}}
			_, result, stderr := noticeLogin(t, targets, c.caps, nil, nil)
			if want := "address_family_unavailable: literal management address uses an unavailable family (" + c.literal + ")"; !strings.HasPrefix(result.Error, want) {
				t.Errorf("error %q, want %q", result.Error, want)
			}
			if _, err := os.Stat(stderr.ran); err == nil {
				t.Errorf("the login ran OpenSSH; stderr %q", stderr.String())
			}
		})
	}
}

// TestLoginMatchesTheCredentialMapsOnTheFoundAddress: a lookup's address
// becomes the device's own before the credential maps are matched, so a map
// by address picks its policy for a name login looked up.
func TestLoginMatchesTheCredentialMapsOnTheFoundAddress(t *testing.T) {
	t.Setenv("NETUSER", "jsmith")
	t.Setenv("NETPASS", "S3cret")
	dir := testsocket.Dir(t)
	common := loginCommon(t, dir, fakeSSH(t, dir, "exit 1\n"), nil,
		`credential-policy.lab.username-template="bob"`, `credential-policy-map.0.policy="lab"`, `credential-policy-map.0.address-cidr="127.0.0.9/32"`,
		`credential-policy-map.1.policy="default"`, `credential-policy-map.1.name="*"`)
	common.Debug = true
	var stderr strings.Builder
	caps := resolver.Capabilities{IPv4: true}
	targets := []records.TargetInput{{Kind: "target", Value: "router1"}}
	ExecuteLogin(context.Background(), LoginOptions{CommonOptions: common, Targets: targets, Transport: "system", Lookup: answer("router1", "127.0.0.9"), Capabilities: &caps}, IO{Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: &stderr})
	if !strings.Contains(stderr.String(), `policy="lab"`) {
		t.Errorf("the login did not use the policy lab; stderr %q", stderr.String())
	}
}

// TestLoginRefusesAnUnknownPlatformBeforeTheNotice: a run resolves the
// platforms before the addresses, so an inventory row's unknown platform
// refuses it with no resolution notice. Login does the same.
func TestLoginRefusesAnUnknownPlatformBeforeTheNotice(t *testing.T) {
	dir := t.TempDir()
	csv, config := filepath.Join(dir, "inv.csv"), filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(csv, []byte("name,platform\nrouter1,nosuch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(fmt.Sprintf("[[inventory-source]]\nname = \"lab\"\ntype = \"csv\"\npath = %q\nrequired = true\n", csv)), 0o600); err != nil {
		t.Fatal(err)
	}
	targets := []records.TargetInput{{Kind: "target", Value: "router1"}}
	_, result, stderr := noticeLogin(t, targets, resolver.Capabilities{IPv4: true}, answer("router1", "127.0.0.1"), []string{config}, `name.address-family-preference="ipv6"`)
	if !strings.HasPrefix(result.Error, "platform_unknown") {
		t.Errorf("error %q, want platform_unknown; stderr %q", result.Error, stderr.String())
	}
	if strings.Contains(stderr.String(), "resolution_notice") {
		t.Errorf("a notice before the refusal; stderr %q", stderr.String())
	}
}
