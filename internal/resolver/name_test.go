package resolver

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"reflect"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/inventory"
)

func TestResolveHonorsAddressFamilyPreference(t *testing.T) {
	for _, tc := range []struct {
		name       string
		preference string
		want       string
		wantCalls  []string
	}{
		{name: "ipv4", preference: "ipv4", want: "192.0.2.8", wantCalls: []string{"ip4"}},
		{name: "ipv6", preference: "ipv6", want: "2001:db8::8", wantCalls: []string{"ip6"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{
				"name.address-family-preference=" + tc.preference,
			}})
			if err != nil {
				t.Fatal(err)
			}
			calls := []string{}
			lookup := func(_ context.Context, network, host string) ([]netip.Addr, error) {
				calls = append(calls, network)
				if host != "dual.example" {
					t.Fatalf("lookup host=%q, want dual.example", host)
				}
				if network == "ip4" {
					return []netip.Addr{netip.MustParseAddr("192.0.2.9"), netip.MustParseAddr("192.0.2.8")}, nil
				}
				return []netip.Addr{netip.MustParseAddr("2001:db8::9"), netip.MustParseAddr("2001:db8::8")}, nil
			}
			d := inventory.Direct("dual.example", "generic", "system", 0)
			got, err := Resolve(context.Background(), cfg, d, Capabilities{IPv4: true, IPv6: true}, lookup)
			if err != nil {
				t.Fatal(err)
			}
			if got.SelectedAddress.String() != tc.want {
				t.Fatalf("selected=%s, want %s", got.SelectedAddress, tc.want)
			}
			if !reflect.DeepEqual(calls, tc.wantCalls) {
				t.Fatalf("lookup order=%v, want %v", calls, tc.wantCalls)
			}
		})
	}
}

func TestResolveFallsBackWhenPreferredFamilyHasNoRecord(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{
		"name.address-family-preference=ipv6",
	}})
	if err != nil {
		t.Fatal(err)
	}
	calls := []string{}
	lookup := func(_ context.Context, network, _ string) ([]netip.Addr, error) {
		calls = append(calls, network)
		if network == "ip6" {
			return nil, nil
		}
		return []netip.Addr{netip.MustParseAddr("192.0.2.10")}, nil
	}
	d := inventory.Direct("fallback.example", "generic", "system", 0)
	got, err := Resolve(context.Background(), cfg, d, Capabilities{IPv4: true, IPv6: true}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if got.SelectedAddress.String() != "192.0.2.10" || !reflect.DeepEqual(calls, []string{"ip6", "ip4"}) {
		t.Fatalf("resolution=%s calls=%v", got.SelectedAddress, calls)
	}
}

// TestResolveAsksTheFallbackFamilyAfterThePreferredOneTimesOut checks that
// name.dns-timeout bounds each family's lookup on its own: a preferred family
// that uses up its timeout leaves the fallback family its own, and the
// fallback's answer is the resolution.
func TestResolveAsksTheFallbackFamilyAfterThePreferredOneTimesOut(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{
		"name.address-family-preference=ipv6",
		"name.dns-timeout=50ms",
	}})
	if err != nil {
		t.Fatal(err)
	}
	calls := []string{}
	lookup := func(ctx context.Context, network, _ string) ([]netip.Addr, error) {
		calls = append(calls, network)
		if network == "ip6" {
			<-ctx.Done()
			return nil, &net.DNSError{Err: "i/o timeout", Name: "router1.example.net", IsTimeout: true}
		}
		if err := ctx.Err(); err != nil {
			return nil, &net.DNSError{Err: err.Error(), Name: "router1.example.net", IsTimeout: true}
		}
		return []netip.Addr{netip.MustParseAddr("192.0.2.10")}, nil
	}
	d := inventory.Direct("router1.example.net", "generic", "system", 0)
	got, err := Resolve(context.Background(), cfg, d, Capabilities{IPv4: true, IPv6: true}, lookup)
	if err != nil {
		t.Fatalf("Resolve: %v (calls %v)", err, calls)
	}
	if got.SelectedAddress.String() != "192.0.2.10" || !reflect.DeepEqual(calls, []string{"ip6", "ip4"}) {
		t.Fatalf("resolution=%s calls=%v, want 192.0.2.10 after [ip6 ip4]", got.SelectedAddress, calls)
	}
}

// TestResolveKeepsTheSetsName: a name transform that changes the name
// changes only the name DNS is asked for. The device keeps the set's name,
// which login keys the trust store, the credential lookup, and its records
// under, as a run does. With a literal address nothing is asked.
func TestResolveKeepsTheSetsName(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{
		`name-transform.default.operations=[{op="add-suffix", suffix=".example.net"}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	asked := []string{}
	lookup := func(_ context.Context, network, host string) ([]netip.Addr, error) {
		asked = append(asked, host)
		if network != "ip4" {
			return nil, nil
		}
		return []netip.Addr{netip.MustParseAddr("192.0.2.10")}, nil
	}
	d := inventory.Direct("router1", "cisco_ios", "system", 0)
	got, err := Resolve(context.Background(), cfg, d, Capabilities{IPv4: true}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if got.Device.CanonicalName != "router1" || got.TransformedName != "router1.example.net" || !reflect.DeepEqual(asked, []string{"router1.example.net"}) {
		t.Errorf("DNS: canonical=%q transformed=%q asked=%v, want router1, router1.example.net, and one lookup of it", got.Device.CanonicalName, got.TransformedName, asked)
	}
	asked = []string{}
	d.ManagementAddress = netip.MustParseAddr("192.0.2.11")
	got, err = Resolve(context.Background(), cfg, d, Capabilities{IPv4: true}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	if got.Device.CanonicalName != "router1" || got.TransformedName != "router1.example.net" || got.SelectedAddress != d.ManagementAddress || len(asked) != 0 {
		t.Errorf("literal: canonical=%q transformed=%q selected=%s asked=%v, want router1, router1.example.net, 192.0.2.11, and no lookup", got.Device.CanonicalName, got.TransformedName, got.SelectedAddress, asked)
	}
}

// TestResolveIsATimeoutWhenEveryFamilyTimesOut checks that a lookup whose
// families each use up their own name.dns-timeout is dns_timeout.
func TestResolveIsATimeoutWhenEveryFamilyTimesOut(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{
		"name.address-family-preference=ipv6",
		"name.dns-timeout=20ms",
	}})
	if err != nil {
		t.Fatal(err)
	}
	calls := []string{}
	lookup := func(ctx context.Context, network, _ string) ([]netip.Addr, error) {
		calls = append(calls, network)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	d := inventory.Direct("router1.example.net", "generic", "system", 0)
	_, err = Resolve(context.Background(), cfg, d, Capabilities{IPv4: true, IPv6: true}, lookup)
	var re *Error
	if !errors.As(err, &re) || re.Code != "dns_timeout" || !reflect.DeepEqual(calls, []string{"ip6", "ip4"}) {
		t.Fatalf("err=%v calls=%v, want dns_timeout after [ip6 ip4]", err, calls)
	}
}
