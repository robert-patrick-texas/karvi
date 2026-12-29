package app

import (
	"context"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/internal/planner"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/records"
)

func invDevice(name, site, platform string, groups ...string) inventory.Device {
	d := inventory.Direct(name, platform, "", 0)
	d.ID = "inv:" + strings.ToLower(name)
	d.Site = site
	d.Groups = append([]string{}, groups...)
	d.Source = inventory.SourceRef{Name: "test", Path: "inventory.csv"}
	return d
}

// setPlatformAsIs is the matching rule under the default configuration:
// the set platform as named, blank for not set (planner.SetPlatformFunc).
var setPlatformAsIs = planner.SetPlatformFunc(configload.Snapshot{})

// testRules are the target rules the tests assemble under: the default
// targets.max-created-names, targets.inventory-only false.
var testRules = targetRules{maxCreated: 1000}

func names(devices []inventory.Device) []string {
	out := []string{}
	for _, d := range devices {
		out = append(out, d.CanonicalName)
	}
	return out
}

var testInventory = []inventory.Device{
	invDevice("Core-1", "hq", "cisco_ios", "core"),
	invDevice("core-2", "hq", "cisco_ios", "core"),
	invDevice("edge-1", "branch", "cisco_ios", "edge"),
	invDevice("lab-1", "lab", "generic", "lab"),
}

// TestAssembleKeepsCommandLineOrder covers the assembly order: every
// input contributes at its position, inventory matches in inventory order.
func TestAssembleKeepsCommandLineOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inputs []records.TargetInput
		want   []string
	}{
		// An inventory device keeps its inventory spelling (Core-1); its
		// identity is the lowercase form.
		{"direct before selector (defect fixed)",
			[]records.TargetInput{{Kind: "target", Value: "r9"}, {Kind: "site", Value: "hq"}, {Kind: "target", Value: "r8"}},
			[]string{"r9", "Core-1", "core-2", "r8"}},
		{"glob at its position, inventory order",
			[]records.TargetInput{{Kind: "target", Value: "edge-1"}, {Kind: "target", Value: "CORE-*"}},
			[]string{"edge-1", "Core-1", "core-2"}},
		{"file names at the file's position",
			[]records.TargetInput{{Kind: "names", Names: []string{"B", "a"}, Source: "list.txt"}, {Kind: "target", Value: "c"}},
			[]string{"b", "a", "c"}},
		{"device-group then platform then all",
			[]records.TargetInput{{Kind: "device-group", Value: "edge"}, {Kind: "platform", Value: "gen*"}, {Kind: "all"}},
			[]string{"edge-1", "lab-1", "Core-1", "core-2"}},
		{"a later spelling of an inventory device is the same device",
			[]records.TargetInput{{Kind: "target", Value: "CORE-1"}, {Kind: "site", Value: "hq"}, {Kind: "target", Value: "core-1"}},
			[]string{"Core-1", "core-2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(testInventory, tc.inputs, nil, setPlatformAsIs, testRules)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("order=%q, want %q", names(got), tc.want)
			}
		})
	}
}

// TestAssembleIdentityIsLowercase covers device identity:
// names are lowercase, the first occurrence keeps its position, and the token
// as supplied survives for input_target.
func TestAssembleIdentityIsLowercase(t *testing.T) {
	got, err := assemble(testInventory, []records.TargetInput{
		{Kind: "target", Value: "R9"}, {Kind: "names", Names: []string{"r9", "Edge-1"}}, {Kind: "target", Value: "EDGE-1"}, {Kind: "target", Value: " r9 "},
	}, nil, setPlatformAsIs, testRules)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names(got), []string{"r9", "edge-1"}) {
		t.Fatalf("names=%q", names(got))
	}
	if got[0].Name != "r9" || got[0].ID != "name:r9" || got[0].SuppliedName() != "R9" {
		t.Fatalf("direct device is lowercase and keeps the supplied token: %+v", got[0])
	}
	if got[1].SuppliedName() != "edge-1" {
		t.Fatalf("inventory device reports its inventory name: %q", got[1].SuppliedName())
	}
	if got[1].ID != "inv:edge-1" || got[1].Site != "branch" {
		t.Fatalf("an exact inventory match uses the inventory device: %+v", got[1])
	}
}

// TestAssembleExcludeAppliesToWholeList: --exclude removes
// direct targets too, after duplicate removal, without regard to letter case.
func TestAssembleExcludeAppliesToWholeList(t *testing.T) {
	got, err := assemble(testInventory, []records.TargetInput{
		{Kind: "target", Value: "r9"}, {Kind: "target", Value: "r8"}, {Kind: "site", Value: "hq"},
	}, []string{"R8", "core-1"}, setPlatformAsIs, testRules)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names(got), []string{"r9", "core-2"}) {
		t.Fatalf("names=%q", names(got))
	}
	got, err = assemble(testInventory, []records.TargetInput{{Kind: "all"}}, []string{"core-*", "edge-?"}, setPlatformAsIs, testRules)
	if err != nil || !reflect.DeepEqual(names(got), []string{"lab-1"}) {
		t.Fatalf("glob exclude: %q %v", names(got), err)
	}
}

// TestAssembleSelectorGrammar covers the selector grammar:
// every selector folds case and uses the shared grammar, and a value
// beginning with "!" removes the devices whose field matches wherever it
// stands but never selects.
func TestAssembleSelectorGrammar(t *testing.T) {
	inv := append(append([]inventory.Device{}, testInventory...),
		invDevice("NYC-1", "NYC", "cisco_ios", "Edge"),
		invDevice("nyc-2", "nyc/dc1", "CISCO_IOS", "edge", "lab"),
	)
	for _, tc := range []struct {
		name     string
		inputs   []records.TargetInput
		excludes []string
		want     []string
	}{
		{"site folds case", []records.TargetInput{{Kind: "site", Value: "nyc"}}, nil, []string{"NYC-1"}},
		{"group folds case", []records.TargetInput{{Kind: "device-group", Value: "EDGE"}}, nil, []string{"edge-1", "NYC-1", "nyc-2"}},
		{"* spans /", []records.TargetInput{{Kind: "site", Value: "nyc*"}}, nil, []string{"NYC-1", "nyc-2"}},
		{"class negation", []records.TargetInput{{Kind: "site", Value: "[!bh]*"}}, nil, []string{"lab-1", "NYC-1", "nyc-2"}},
		{"group less a site", []records.TargetInput{{Kind: "device-group", Value: "edge"}, {Kind: "site", Value: "!nyc*"}}, nil, []string{"edge-1"}},
		{"a not selector before the selector", []records.TargetInput{{Kind: "site", Value: "!NYC"}, {Kind: "device-group", Value: "edge"}}, nil, []string{"edge-1", "nyc-2"}},
		{"a not group removes on any group", []records.TargetInput{{Kind: "all"}, {Kind: "device-group", Value: "!lab"}}, nil, []string{"Core-1", "core-2", "edge-1", "NYC-1"}},
		{"a not platform", []records.TargetInput{{Kind: "site", Value: "nyc*"}, {Kind: "platform", Value: "!cisco_*"}}, nil, nil},
		{"a platform by spelling", []records.TargetInput{{Kind: "platform", Value: "cisco_iosxe"}, {Kind: "site", Value: "!nyc*"}}, nil, []string{"Core-1", "core-2", "edge-1"}},
		{"a not platform by spelling", []records.TargetInput{{Kind: "site", Value: "nyc*"}, {Kind: "platform", Value: "!Cisco_XE"}}, nil, nil},
		{"a not target removes by name", []records.TargetInput{{Kind: "target", Value: "r9"}, {Kind: "site", Value: "hq"}, {Kind: "target", Value: "!CORE-1"}}, nil, []string{"r9", "core-2"}},
		{"a direct target has no site to remove", []records.TargetInput{{Kind: "target", Value: "r9"}, {Kind: "site", Value: "hq"}, {Kind: "site", Value: "!*"}}, nil, []string{"r9"}},
		{"file names skip ! comments", []records.TargetInput{{Kind: "names", Names: []string{"r8", "!core-2"}, Source: "list.txt"}, {Kind: "site", Value: "hq"}}, nil, []string{"r8", "Core-1", "core-2"}},
		{"escaped ! is literal", []records.TargetInput{{Kind: "all"}}, []string{`\!x`, "nyc-?"}, []string{"Core-1", "core-2", "edge-1", "lab-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, tc.excludes, setPlatformAsIs, testRules)
			if tc.want == nil {
				if errorcodes.Of(err) != "target_set_empty" {
					t.Fatalf("got %q %v, want target_set_empty", names(got), err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("names=%q err=%v, want %q", names(got), err, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		inputs   []records.TargetInput
		excludes []string
	}{
		{[]records.TargetInput{{Kind: "site", Value: "ny[c"}}, nil},
		{[]records.TargetInput{{Kind: "target", Value: "^core"}}, nil},
		{[]records.TargetInput{{Kind: "names", Names: []string{"core$"}, Source: "list.txt"}}, nil},
		{[]records.TargetInput{{Kind: "all"}}, []string{"!core-1"}},
	} {
		if _, err := assemble(inv, tc.inputs, tc.excludes, setPlatformAsIs, testRules); errorcodes.Of(err) != "target_selector_pattern_invalid" {
			t.Errorf("%+v %q: %v", tc.inputs, tc.excludes, err)
		}
	}
	_, err := assembleTargets(context.Background(), CommonOptions{}, []records.TargetInput{{Kind: "site", Value: "!nyc"}, {Kind: "target", Value: " !r1"}}, nil, io.Discard)
	if errorcodes.Of(err) != "inventory_positive_selector_missing" {
		t.Fatalf("only not selectors: %v", err)
	}
}

// TestAssembleNumericRange: --site, --device-group, --exclude, and a "!"
// target holding a numeric range select the inventory's devices among the
// names the range spells: --site 'pod[1-12]' takes pod10 to pod12 as well as
// pod1 to pod9, which a one-character class would miss. (A --target holding
// a range spells its names: TestAssembleCreatesRangeNames.)
func TestAssembleNumericRange(t *testing.T) {
	var inv []inventory.Device
	for _, n := range []string{"1", "2", "3", "9", "10", "11", "12", "13"} {
		inv = append(inv, invDevice("router"+n, "pod"+n, "cisco_ios", "ring"+n))
	}
	inv = append(inv, invDevice("router01", "pod01", "cisco_ios", "ring01"))
	for _, tc := range []struct {
		name   string
		inputs []records.TargetInput
		want   []string
	}{
		{"site pod[1-12]", []records.TargetInput{{Kind: "site", Value: "pod[1-12]"}}, []string{"router1", "router2", "router3", "router9", "router10", "router11", "router12"}},
		{"site pod[01-03]", []records.TargetInput{{Kind: "site", Value: "pod[01-03]"}}, []string{"router01"}},
		{"group ring[10,13]", []records.TargetInput{{Kind: "device-group", Value: "ring[10,13]"}}, []string{"router10", "router13"}},
		{"target router[10-12]", []records.TargetInput{{Kind: "target", Value: "router[10-12]"}}, []string{"router10", "router11", "router12"}},
		{"a not target range", []records.TargetInput{{Kind: "all"}, {Kind: "target", Value: "!router[2-12]"}}, []string{"router1", "router13", "router01"}},
		{"a not site range", []records.TargetInput{{Kind: "site", Value: "pod*"}, {Kind: "site", Value: "!pod[1-11]"}}, []string{"router12", "router13", "router01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, nil, setPlatformAsIs, testRules)
			if err != nil || !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("names=%q err=%v, want %q", names(got), err, tc.want)
			}
		})
	}
	if got, err := assemble(inv, []records.TargetInput{{Kind: "all"}}, []string{"router[1-11]"}, setPlatformAsIs, testRules); err != nil || !reflect.DeepEqual(names(got), []string{"router12", "router13", "router01"}) {
		t.Errorf("--exclude router[1-11]: %q %v", names(got), err)
	}
	for _, v := range []string{"pod[1-]", "pod[12-1]"} {
		if _, err := assemble(inv, []records.TargetInput{{Kind: "site", Value: v}}, nil, setPlatformAsIs, testRules); errorcodes.Of(err) != "target_selector_pattern_invalid" {
			t.Errorf("--site %s: %v", v, err)
		}
	}
}

// TestAssembleEmptyCodes covers the empty-set codes and the more specific
// inventory_empty_selection.
func TestAssembleEmptyCodes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		inputs   []records.TargetInput
		excludes []string
		code     string
	}{
		{"no inputs", nil, nil, "inventory_positive_selector_missing"},
		{"selectors match nothing", []records.TargetInput{{Kind: "site", Value: "nowhere"}, {Kind: "target", Value: "zz-*"}}, nil, "inventory_empty_selection"},
		{"everything excluded", []records.TargetInput{{Kind: "target", Value: "r9"}}, []string{"r9"}, "target_set_empty"},
		{"selector matched then excluded", []records.TargetInput{{Kind: "site", Value: "lab"}}, []string{"lab-*"}, "target_set_empty"},
		{"blank name", []records.TargetInput{{Kind: "names", Names: []string{"  "}}}, nil, "device_name_blank"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.inputs == nil {
				// The no-input rule runs before configuration or inventory is touched.
				_, err = assembleTargets(context.Background(), CommonOptions{}, nil, nil, io.Discard)
			} else {
				_, err = assemble(testInventory, tc.inputs, tc.excludes, setPlatformAsIs, testRules)
			}
			if errorcodes.Of(err) != tc.code {
				t.Fatalf("code=%q err=%v, want %s", errorcodes.Of(err), err, tc.code)
			}
		})
	}
}

// TestApplyManagementAddress covers the literal --management-address.
func TestApplyManagementAddress(t *testing.T) {
	set := TargetSet{Devices: []inventory.Device{invDevice("a", "", ""), invDevice("b", "", "")}}
	if err := applyManagementAddress(&set, "192.0.2.1"); errorcodes.Of(err) != "management_address_scope_error" {
		t.Fatalf("two devices: %v", err)
	}
	set = TargetSet{Devices: []inventory.Device{invDevice("a", "", "")}}
	if err := applyManagementAddress(&set, "not-an-ip"); errorcodes.Of(err) != "management_address_invalid" {
		t.Fatalf("bad address: %v", err)
	}
	if err := applyManagementAddress(&set, "::ffff:192.0.2.1"); err != nil || set.Devices[0].ManagementAddress.String() != "192.0.2.1" || set.Devices[0].Addresses[0].Source != "cli" {
		t.Fatalf("address not applied: %v %+v", err, set.Devices[0])
	}
	if err := applyManagementAddress(&set, ""); err != nil {
		t.Fatal(err)
	}
}

// TestFirstDeviceOverrides covers the direct-mode overrides: --platform names the
// definition, --transport and --port replace the device's own values.
func TestFirstDeviceOverrides(t *testing.T) {
	set := TargetSet{Devices: []inventory.Device{invDevice("core-1", "hq", "cisco_ios"), invDevice("core-2", "hq", "cisco_ios")}}
	d := firstDevice(set, "", "", 0)
	if d.CanonicalName != "core-1" || d.Platform != "cisco_ios" || d.TransportExplicit {
		t.Fatalf("%+v", d)
	}
	d = firstDevice(set, "Generic", "Telnet", 2323)
	if d.Platform != "generic" || d.Transport != "telnet" || !d.TransportExplicit || d.Port != 2323 {
		t.Fatalf("%+v", d)
	}
	if set.CandidateCount() != 2 {
		t.Fatalf("candidates=%d", set.CandidateCount())
	}
}

// TestOverridePlatform covers run's --platform: every device of the set
// runs as the named platform,
// an inventory row and a direct target alike, and an empty name changes
// nothing.
func TestOverridePlatform(t *testing.T) {
	set := TargetSet{Devices: []inventory.Device{invDevice("core-1", "hq", "cisco_ios"), invDevice("direct-1", "", "")}}
	overridePlatform(&set, "")
	if set.Devices[0].Platform != "cisco_ios" || set.Devices[1].Platform != "" {
		t.Fatalf("an empty override changed the set: %+v", set.Devices)
	}
	overridePlatform(&set, "Cisco_NXOS")
	for _, d := range set.Devices {
		if d.Platform != "cisco_nxos" {
			t.Fatalf("%s runs as %q, want cisco_nxos", d.CanonicalName, d.Platform)
		}
	}
}

// TestResolveOrder covers dispatch.order and its recorded values:
// the alias is canonical, the key is present only for shuffle and random,
// and random uses the epoch seconds at planning time.
func TestResolveOrder(t *testing.T) {
	load := func(sets ...string) configload.Snapshot {
		snap, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: sets})
		if err != nil {
			t.Fatal(err)
		}
		return snap
	}
	fixed := func() time.Time { return time.Unix(1757800000, 0) }
	for _, tc := range []struct {
		sets  []string
		order string
		key   *string
	}{
		{nil, "default", nil},
		{[]string{`dispatch.order="name"`}, "sorted", nil},
		{[]string{`dispatch.order="sorted"`}, "sorted", nil},
		{[]string{`dispatch.order="shuffle"`}, "shuffle", ptr("")},
		{[]string{`dispatch.order="shuffle"`, `dispatch.shuffle-key="k"`}, "shuffle", ptr("k")},
		{[]string{`dispatch.order="random"`, `dispatch.shuffle-key="ignored"`}, "random", ptr("1757800000")},
	} {
		order, key := resolveOrder(load(tc.sets...), fixed)
		if order != tc.order || (key == nil) != (tc.key == nil) || (key != nil && *key != *tc.key) {
			t.Fatalf("%v: order=%s key=%v, want %s %v", tc.sets, order, deref(key), tc.order, deref(tc.key))
		}
	}
}

func ptr(s string) *string { return &s }
func deref(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// TestV0100AuthorityOverridesAndLiteralAlternates covers run's
// TARGET=client|daemon values against the assembled set, and the
// command-line literal keeping the inventory alternates behind it.
func TestV0100AuthorityOverridesAndLiteralAlternates(t *testing.T) {
	core := inventory.Device{Name: "Core-A", ManagementAddress: netip.MustParseAddr("127.0.0.1"), Addresses: []inventory.Address{{Address: netip.MustParseAddr("10.0.0.2"), Role: inventory.RoleAlternate}}}
	edge := inventory.Device{Name: "edge-b", ManagementAddress: netip.MustParseAddr("127.0.0.1")}
	for _, d := range []*inventory.Device{&core, &edge} {
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	set := TargetSet{Devices: []inventory.Device{core, edge}}
	overrides, err := applyAuthorityOverrides(&set, []string{"CORE-A=daemon", " name:edge-b\t=Client", "core-a=client"})
	if err != nil {
		t.Fatal(err)
	}
	if overrides["name:core-a"] != "client" || overrides["name:edge-b"] != "client" || set.Devices[0].AddressAuthority != "client" || set.Devices[1].AddressAuthority != "client" {
		t.Fatalf("overrides=%v devices=%+v", overrides, set.Devices)
	}
	for _, tc := range []struct{ value, code string }{
		{"ghost=daemon", "address_authority_target_unknown"},
		{"core-*=daemon", "address_authority_target_unknown"},
		{"core-a", "cli_option_value_invalid"},
		{"core-a=bogus", "cli_option_value_invalid"},
		{"core-a=", "cli_option_value_invalid"},
		{"=daemon", "cli_option_value_invalid"},
		{" =daemon", "cli_option_value_invalid"},
		{"core-a= daemon", "cli_option_value_invalid"},
		{"core-a=daemon ", "cli_option_value_invalid"},
		{"core-a=\tclient", "cli_option_value_invalid"},
		{"core-a=client\n", "cli_option_value_invalid"},
		{"core-a=b=daemon", "cli_option_value_invalid"},
		// U+0130, whose lower case is an ASCII i.
		{"core-a=cl" + string(rune(0x130)) + "ent", "cli_option_value_invalid"},
	} {
		_, err := applyAuthorityOverrides(&set, []string{tc.value})
		if errorcodes.Of(err) != tc.code {
			t.Errorf("%q: code=%q err=%v, want %s", tc.value, errorcodes.Of(err), err, tc.code)
		}
		// The refusal shows the value as typed.
		want := fmt.Sprintf("--address-authority %q must be TARGET=client|daemon", tc.value)
		if got := errorcodes.Text(err); tc.code == "cli_option_value_invalid" && got != want {
			t.Errorf("%q: %s, want %s", tc.value, got, want)
		}
	}
	single := TargetSet{Devices: []inventory.Device{core}}
	if err := applyManagementAddress(&single, "192.0.2.5"); err != nil {
		t.Fatal(err)
	}
	d := single.Devices[0]
	if d.ManagementAddress != netip.MustParseAddr("192.0.2.5") || len(d.Alternates()) != 1 || d.Alternates()[0] != netip.MustParseAddr("10.0.0.2") || d.Addresses[0].Source != "cli" {
		t.Fatalf("literal applied: %+v", d)
	}
}

// TestAssemblePlatformSelectorKnown: a --select-platform selector must
// reach a known platform, checked
// in the assembly before the inventory is read. A literal must be a known
// name after normalisation, a glob must match at least one known name, and a
// "!" value is held to the same rule; the refusal is platform_selector_unknown
// (usage, exit 4) naming the value and the known platforms. With no
// inventory source configured, a value that passes reaches
// the loader and fails there, under a different code.
func TestAssemblePlatformSelectorKnown(t *testing.T) {
	cfg, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{`platform.C9300.driver="cisco_ios"`}})
	if err != nil {
		t.Fatal(err)
	}
	known := "generic, cisco_ios, cisco_xr, cisco_nxos, juniper_junos, arista_eos, linux, linux_shell, c9300"
	for _, tc := range []struct {
		value   string
		refused bool
	}{
		{"cisco_ios", false},
		{"C9300", false},       // the alias, whatever the table's spelling
		{" Cisco_IOS ", false}, // normalised before the lookup
		{"cisco_iosxe", false}, // a built-in's other spelling
		{"!CISCO_XE", false},
		{"cisco*", false},
		{"!cisco*", false}, // a not value over a known set
		{"[cg]*", false},
		{"cisco_iosx", true},
		{"nexus*", true},
		{"!cisco_iosx", true},
		{"!nexus*", true},
		{`\!c9300`, true}, // an escaped "!" is a literal rune of a glob matching no name
	} {
		t.Run(tc.value, func(t *testing.T) {
			inputs := []records.TargetInput{{Kind: "all"}, {Kind: "platform", Value: tc.value}}
			err := checkPlatformSelectors(cfg, inputs)
			_, assembled := assembleTargets(context.Background(), CommonOptions{Config: cfg}, inputs, nil, io.Discard)
			if !tc.refused {
				if err != nil || errorcodes.Of(assembled) == "platform_selector_unknown" {
					t.Fatalf("refused: %v / %v", err, assembled)
				}
				return
			}
			msg := errorcodes.Message(err)
			if errorcodes.Of(err) != "platform_selector_unknown" || !strings.Contains(msg, fmt.Sprintf("--select-platform %q", tc.value)) || !strings.Contains(msg, "known platforms: "+known) || errorcodes.ExitAt(err, "platform_selector_unknown") != 4 {
				t.Fatalf("%v", err)
			}
			if errorcodes.Of(assembled) != "platform_selector_unknown" {
				t.Fatalf("assembly: %v", assembled)
			}
		})
	}
	// A malformed pattern keeps its own code, and a selector on another
	// field is not checked against the platforms.
	if err := checkPlatformSelectors(cfg, []records.TargetInput{{Kind: "platform", Value: "cis[co"}}); errorcodes.Of(err) != "target_selector_pattern_invalid" {
		t.Fatalf("malformed: %v", err)
	}
	if err := checkPlatformSelectors(cfg, []records.TargetInput{{Kind: "site", Value: "nexus*"}, {Kind: "target", Value: "cisco_iosx"}}); err != nil {
		t.Fatalf("other kinds: %v", err)
	}
}

// TestAssemblePlatformNotSet: a direct target from the target list has no
// platform, and a device
// whose platform is blank is never matched by a --select-platform selector, generic
// included, while it stays reachable by name and --all.
func TestAssemblePlatformNotSet(t *testing.T) {
	blank := invDevice("blank-1", "lab", "")
	generic := invDevice("gen-1", "lab", "generic")
	inv := []inventory.Device{blank, generic}
	got, err := assemble(inv, []records.TargetInput{{Kind: "target", Value: "r9"}, {Kind: "platform", Value: "generic"}, {Kind: "platform", Value: "*"}}, nil, setPlatformAsIs, testRules)
	if err != nil || !reflect.DeepEqual(names(got), []string{"r9", "gen-1"}) {
		t.Fatalf("names=%q err=%v", names(got), err)
	}
	if got[0].Platform != "" {
		t.Fatalf("direct target platform %q, want blank", got[0].Platform)
	}
	got, err = assemble(inv, []records.TargetInput{{Kind: "all"}, {Kind: "platform", Value: "!*"}}, nil, setPlatformAsIs, testRules)
	if err != nil || !reflect.DeepEqual(names(got), []string{"blank-1"}) {
		t.Fatalf("a not selector removes only set platforms: names=%q err=%v", names(got), err)
	}
	got, err = assemble(inv, []records.TargetInput{{Kind: "target", Value: "blank-1"}}, nil, setPlatformAsIs, testRules)
	if err != nil || len(got) != 1 || got[0].Platform != "" {
		t.Fatalf("by name: %+v %v", got, err)
	}
}

// TestAssemblePlatformFallbackNotMatched: a row naming an unknown
// platform is set as
// named under on-unknown = "fail", so a selector reaches it (and planning
// refuses it), and is not set for matching under "warn", so no --select-platform
// value selects or removes it; it stays reachable by name and --all.
func TestAssemblePlatformFallbackNotMatched(t *testing.T) {
	inv := []inventory.Device{invDevice("sw-ios", "lab", "cisco_ios"), invDevice("sw-typo", "lab", "cisco_iosx"), invDevice("sw-c9300", "lab", "c9300")}
	fail, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{`platform.c9300.driver="cisco_ios"`}})
	if err != nil {
		t.Fatal(err)
	}
	warn, err := configload.Load(configload.Options{InternalOnly: true, Environment: []string{}, Sets: []string{`platform.c9300.driver="cisco_ios"`, `platform-resolution.on-unknown="warn"`}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		cfg    configload.Snapshot
		inputs []records.TargetInput
		want   []string
	}{
		{"cisco* under fail", fail, []records.TargetInput{{Kind: "platform", Value: "cisco*"}}, []string{"sw-ios", "sw-typo"}},
		{"cisco* under warn", warn, []records.TargetInput{{Kind: "platform", Value: "cisco*"}}, []string{"sw-ios"}},
		{"* under warn", warn, []records.TargetInput{{Kind: "platform", Value: "*"}}, []string{"sw-ios", "sw-c9300"}},
		{"not cisco* under warn", warn, []records.TargetInput{{Kind: "all"}, {Kind: "platform", Value: "!cisco*"}}, []string{"sw-typo", "sw-c9300"}},
		{"by name under warn", warn, []records.TargetInput{{Kind: "target", Value: "sw-typo"}}, []string{"sw-typo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, nil, planner.SetPlatformFunc(tc.cfg), testRules)
			if err != nil || !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("names=%q err=%v, want %q", names(got), err, tc.want)
			}
			for _, d := range got {
				if d.CanonicalName == "sw-typo" && d.Platform != "cisco_iosx" {
					t.Fatalf("the set platform changed: %q", d.Platform)
				}
			}
		})
	}
}

// TestAssembleCreatesRangeNames: a target name holding a numeric range
// stands for the words it spells, in written order, each as if typed in its
// place: an inventory device, a direct target recorded under the word as
// typed (input_target), or, for a word holding a glob, the inventory's
// matches; duplicates go, and "!" and --exclude still match.
func TestAssembleCreatesRangeNames(t *testing.T) {
	var inv []inventory.Device
	for _, n := range []string{"router01", "router02", "router03", "router05", "router10", "router11", "router12"} {
		inv = append(inv, invDevice(n, "nyc", "cisco_ios"))
	}
	direct := func(names ...string) map[string]bool {
		out := map[string]bool{}
		for _, n := range names {
			out[n] = true
		}
		return out
	}
	for _, tc := range []struct {
		name     string
		inputs   []records.TargetInput
		excludes []string
		want     []string
		supplied []string // SuppliedName, the records' input_target
		direct   map[string]bool
	}{
		{"switch0[1-3]", []records.TargetInput{{Kind: "target", Value: "switch0[1-3]"}}, nil,
			[]string{"switch01", "switch02", "switch03"}, []string{"switch01", "switch02", "switch03"}, direct("switch01", "switch02", "switch03")},
		{"the typed case kept", []records.TargetInput{{Kind: "target", Value: " Switch0[1-2] "}}, nil,
			[]string{"switch01", "switch02"}, []string{"Switch01", "Switch02"}, direct("switch01", "switch02")},
		{"router[1-12]", []records.TargetInput{{Kind: "target", Value: "router[1-12]"}}, nil,
			[]string{"router1", "router2", "router3", "router4", "router5", "router6", "router7", "router8", "router9", "router10", "router11", "router12"},
			[]string{"router1", "router2", "router3", "router4", "router5", "router6", "router7", "router8", "router9", "router10", "router11", "router12"},
			direct("router1", "router2", "router3", "router4", "router5", "router6", "router7", "router8", "router9")},
		{"inventory names among them", []records.TargetInput{{Kind: "target", Value: "ROUTER0[1-5]"}}, nil,
			[]string{"router01", "router02", "router03", "router04", "router05"}, []string{"router01", "router02", "router03", "ROUTER04", "router05"}, direct("router04")},
		{"a list, written order", []records.TargetInput{{Kind: "target", Value: "router[4,1]"}}, nil,
			[]string{"router4", "router1"}, []string{"router4", "router1"}, direct("router4", "router1")},
		{"a word holding a glob selects", []records.TargetInput{{Kind: "target", Value: "router[1,0]?"}}, nil,
			[]string{"router10", "router11", "router12", "router01", "router02", "router03", "router05"}, nil, direct()},
		{"duplicates removed", []records.TargetInput{{Kind: "target", Value: "r[1-2,2]"}, {Kind: "target", Value: "r1"}}, nil,
			[]string{"r1", "r2"}, nil, direct("r1", "r2")},
		{"a target file entry", []records.TargetInput{{Kind: "names", Names: []string{"edge[1-2]", "router10"}, Source: "f.txt"}}, nil,
			[]string{"edge1", "edge2", "router10"}, nil, direct("edge1", "edge2")},
		{"! and --exclude match", []records.TargetInput{{Kind: "target", Value: "router[1-12]"}, {Kind: "target", Value: "!router[2-9]"}}, []string{"router[10-11]"},
			[]string{"router1", "router12"}, nil, direct("router1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, tc.excludes, setPlatformAsIs, testRules)
			if err != nil || !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("names=%q err=%v, want %q", names(got), err, tc.want)
			}
			for i, d := range got {
				if tc.supplied != nil && d.SuppliedName() != tc.supplied[i] {
					t.Errorf("%s: input_target %q, want %q", d.CanonicalName, d.SuppliedName(), tc.supplied[i])
				}
				if isDirect := d.IsDirect(); isDirect != tc.direct[d.CanonicalName] {
					t.Errorf("%s: direct %v, want %v", d.CanonicalName, isDirect, !isDirect)
				}
			}
		})
	}
}

// TestCreatedNamesLimit: targets.max-created-names bounds the words one
// target name spells, brackets multiplying, counted without spelling them;
// the refusal names the value, stacks the count over the limit, and says
// what --i does; a "!" name, a name without a range, and a selector option
// create nothing.
func TestCreatedNamesLimit(t *testing.T) {
	err := CheckCreatedNames("--tl", "box[78000-99999]", 1000)
	const want = "--tl box[78000-99999] creates too many names\n  names: 22000\n  limit: 1000 (targets.max-created-names)\n  with --i it selects from the inventory"
	if errorcodes.Of(err) != "target_created_names_exceeded" || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("CheckCreatedNames = %v, want target_created_names_exceeded ending %q", err, want)
	}
	for _, tc := range []struct {
		value string
		limit int
		ok    bool
	}{
		{"box[1-1000]", 1000, true},
		{"box[1-1001]", 1000, false},
		{"r[1-10][0-100]", 1000, false}, // 10 x 101
		{"r[1-10][1-100]", 1000, true},
		{"box[0-99999999999999999999999]", 100000, false},
		{"!box[1-99999]", 1, true},
		{"box*", 1, true},
		{"box01", 1, true},
		{"box[1-", 1, true}, // the selector check refuses it
	} {
		err := CheckCreatedNames("DEVICE", tc.value, tc.limit)
		if (err == nil) != tc.ok {
			t.Errorf("CheckCreatedNames(%q, %d) = %v, want ok %v", tc.value, tc.limit, err, tc.ok)
		}
	}
	if _, err := assemble(testInventory, []records.TargetInput{{Kind: "target", Value: "box[1-6]"}}, nil, setPlatformAsIs, targetRules{maxCreated: 5}); errorcodes.Of(err) != "target_created_names_exceeded" || !strings.Contains(err.Error(), "--target box[1-6] creates too many names") {
		t.Errorf("assemble over the limit: %v", err)
	}
	if got, err := assemble(testInventory, []records.TargetInput{{Kind: "target", Value: "box[1-5]"}}, nil, setPlatformAsIs, targetRules{maxCreated: 5}); err != nil || len(got) != 5 {
		t.Errorf("assemble at the limit: %q %v", names(got), err)
	}
	if _, err := assemble(testInventory, []records.TargetInput{{Kind: "names", Names: []string{"box[1-6]"}, Source: "f.txt"}}, nil, setPlatformAsIs, targetRules{maxCreated: 5}); !strings.Contains(fmt.Sprint(err), "target file f.txt entry box[1-6] creates too many names") {
		t.Errorf("a target file entry over the limit: %v", err)
	}
	if got, err := assemble(testInventory, []records.TargetInput{{Kind: "all"}, {Kind: "target", Value: "!core-[1-99]"}, {Kind: "site", Value: "pod[1-99]"}}, []string{"x[1-99]"}, setPlatformAsIs, targetRules{maxCreated: 5}); err != nil || len(got) != 2 {
		t.Errorf("matchers under a limit of 5: %q %v", names(got), err)
	}
}

// TestAssembleInventoryOnly: under targets.inventory-only nothing is made. A
// name holding a range or a glob selects the inventory's devices it matches,
// in inventory order as a glob does, by number and at any size (the limit
// not applied); a plain name the
// inventory lacks is gathered, once, as first typed, from every input, and
// after every input the gathered names refuse the set,
// target_not_in_inventory, before any empty-set code. A "!" name and
// --exclude only remove. Without the key the same names are direct targets
// (TestAssembleCreatesRangeNames).
func TestAssembleInventoryOnly(t *testing.T) {
	var inv []inventory.Device
	for _, n := range []string{"router01", "router02", "router03", "router05", "router10", "router11", "router12"} {
		inv = append(inv, invDevice(n, "nyc", "cisco_ios"))
	}
	only := targetRules{maxCreated: 5, inventoryOnly: true}
	for _, tc := range []struct {
		name     string
		inputs   []records.TargetInput
		excludes []string
		want     []string
	}{
		{"a range selects among its names", []records.TargetInput{{Kind: "target", Value: "router0[1-5]"}}, nil, []string{"router01", "router02", "router03", "router05"}},
		{"by number and width", []records.TargetInput{{Kind: "target", Value: "ROUTER[1-12]"}}, nil, []string{"router10", "router11", "router12"}},
		{"at any size", []records.TargetInput{{Kind: "target", Value: "router[1-99999999]"}}, nil, []string{"router10", "router11", "router12"}},
		{"in inventory order, as a glob", []records.TargetInput{{Kind: "target", Value: "router[11,5,01,10]"}}, nil, []string{"router01", "router10", "router11"}},
		{"a range and a glob", []records.TargetInput{{Kind: "target", Value: "router[1,0]?"}}, nil, []string{"router01", "router02", "router03", "router05", "router10", "router11", "router12"}},
		{"a plain inventory name", []records.TargetInput{{Kind: "names", Names: []string{"Router05", "router01"}, Source: "f.txt"}}, nil, []string{"router05", "router01"}},
		{"! and --exclude are not checked", []records.TargetInput{{Kind: "target", Value: "router0[1-3]"}, {Kind: "target", Value: "!router04"}, {Kind: "target", Value: "!router02"}}, []string{"router09", "router03"}, []string{"router01"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, tc.excludes, setPlatformAsIs, only)
			if err != nil || !reflect.DeepEqual(names(got), tc.want) {
				t.Fatalf("names=%q err=%v, want %q", names(got), err, tc.want)
			}
			for _, d := range got {
				if d.IsDirect() {
					t.Errorf("%s is a direct target", d.CanonicalName)
				}
			}
		})
	}
	twelve := []string{}
	for i := 1; i <= 12; i++ {
		twelve = append(twelve, fmt.Sprintf("b%d", i))
	}
	// The long s folds to s; the dotted capital I is "i" only in lower case.
	longS, dottedI := string(rune(0x17f)), string(rune(0x130))
	if longS != "\xc5\xbf" || dottedI != "\xc4\xb0" {
		t.Fatalf("premise: % x, % x", longS, dottedI)
	}
	for _, tc := range []struct {
		name   string
		inputs []records.TargetInput
		code   string
		want   string
	}{
		{"absent names, every input", []records.TargetInput{{Kind: "target", Value: "router04"}, {Kind: "target", Value: "router01"}, {Kind: "names", Names: []string{"Router07", "router04"}, Source: "f.txt"}}, "target_not_in_inventory",
			"2 target names are not in the inventory (targets.inventory-only)\n  router04\n  Router07"},
		{"one name, as first typed", []records.TargetInput{{Kind: "target", Value: "Router04"}, {Kind: "target", Value: "ROUTER04"}}, "target_not_in_inventory",
			"1 target name is not in the inventory (targets.inventory-only)\n  Router04"},
		{"one name as a typed name matches", []records.TargetInput{{Kind: "target", Value: longS + "w1"}, {Kind: "target", Value: "sw1"}}, "target_not_in_inventory",
			"1 target name is not in the inventory (targets.inventory-only)\n  " + longS + "w1"},
		{"two names, one in lower case", []records.TargetInput{{Kind: "target", Value: dottedI + "rtr1"}, {Kind: "target", Value: "irtr1"}}, "target_not_in_inventory",
			"2 target names are not in the inventory (targets.inventory-only)\n  " + dottedI + "rtr1\n  irtr1"},
		{"after ten, the count left", []records.TargetInput{{Kind: "names", Names: twelve, Source: "f.txt"}}, "target_not_in_inventory",
			"12 target names are not in the inventory (targets.inventory-only)\n  b1\n  b2\n  b3\n  b4\n  b5\n  b6\n  b7\n  b8\n  b9\n  b10\n  and 2 more"},
		{"before an empty selection", []records.TargetInput{{Kind: "target", Value: "router04"}, {Kind: "site", Value: "nowhere"}}, "target_not_in_inventory",
			"1 target name is not in the inventory (targets.inventory-only)\n  router04"},
		{"a range matching none", []records.TargetInput{{Kind: "target", Value: "switch0[1-3]"}}, "inventory_empty_selection", "the target selectors matched no devices"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := assemble(inv, tc.inputs, nil, setPlatformAsIs, only)
			if errorcodes.Of(err) != tc.code || !strings.HasSuffix(fmt.Sprint(err), tc.want) {
				t.Fatalf("names=%q err=%v, want %s ending %q", names(got), err, tc.code, tc.want)
			}
		})
	}
}

// loaded is an inventory device as the loader makes it from a row: name as
// written, full the name after its transform, id the id column (blank for
// none, the ID then made from the full name).
func loaded(name, full, id string) inventory.Device {
	d := inventory.Device{Name: name, CanonicalName: full, ID: id, Source: inventory.SourceRef{Name: "test", Path: "/srv/inv.csv"}}
	if err := d.Validate(); err != nil {
		panic(err)
	}
	return d
}

// TestAssemblePlainNameNamesOneDevice: a plain name that more than one
// inventory device matches, by name as written, full name, or ID, is
// refused, target_name_ambiguous, from every input that names a device:
// --target, a spelled range, a target file or standard input, and under
// targets.inventory-only. The refusal stacks, for each device, the word
// that names it alone in the inventory (SoleNames), and each such word,
// typed, selects that one device. A glob selects every match; "!" and
// --exclude remove every match.
func TestAssemblePlainNameNamesOneDevice(t *testing.T) {
	edge := loaded("edge1", "edge1", "")
	for _, tc := range []struct {
		name  string
		inv   []inventory.Device
		words []string // the refusal's lines, in inventory order
		glob  []string // what router1* selects
		rest  []string // what --all less router1 keeps
	}{
		{"two transforms",
			[]inventory.Device{loaded("router1", "router1.example.net", ""), loaded("router1", "router1.example.com", ""), edge},
			[]string{"router1.example.net", "router1.example.com"},
			[]string{"router1.example.net", "router1.example.com"}, []string{"edge1"}},
		{"a transform and none",
			[]inventory.Device{loaded("router1", "router1.example.net", ""), loaded("router1", "router1", ""), edge},
			[]string{"router1.example.net", "name:router1"},
			[]string{"router1.example.net", "router1"}, []string{"edge1"}},
		{"an ID is another row's name",
			[]inventory.Device{loaded("core9", "core9", "router1"), loaded("router1", "router1", "202"), edge},
			[]string{"core9", "202"},
			[]string{"core9", "router1"}, []string{"edge1"}},
		{"a name in another case",
			[]inventory.Device{loaded("Router1", "Router1.example.net", ""), loaded("router1", "router1", ""), edge},
			[]string{"Router1.example.net", "name:router1"},
			[]string{"Router1.example.net", "router1"}, []string{"edge1"}},
		{"a third device's ID is a full name",
			[]inventory.Device{loaded("router1", "router1.example.net", ""), loaded("router1", "router1.example.com", ""), loaded("core9", "core9", "router1.example.net"), edge},
			[]string{"name:router1.example.net", "router1.example.com"},
			[]string{"router1.example.net", "router1.example.com", "core9"}, []string{"core9", "edge1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusal := "router1 names " + fmt.Sprint(len(tc.words)) + " devices\n  " + strings.Join(tc.words, "\n  ")
			for _, in := range []struct {
				what   string
				inputs []records.TargetInput
				rules  targetRules
			}{
				{"--target", []records.TargetInput{{Kind: "target", Value: "router1"}}, testRules},
				{"another case", []records.TargetInput{{Kind: "target", Value: "Router1"}}, testRules},
				{"a range", []records.TargetInput{{Kind: "target", Value: "router[1,2]"}}, testRules},
				{"a target file", []records.TargetInput{{Kind: "names", Names: []string{"edge1", "router1"}, Source: "f.txt"}}, testRules},
				{"standard input", []records.TargetInput{{Kind: "names", Names: []string{"router1"}, Source: "-"}}, testRules},
				{"inventory-only", []records.TargetInput{{Kind: "target", Value: "router1"}}, targetRules{maxCreated: 1000, inventoryOnly: true}},
			} {
				got, err := assemble(tc.inv, in.inputs, nil, setPlatformAsIs, in.rules)
				want := refusal
				if in.what == "another case" {
					want = "R" + want[1:]
				}
				if errorcodes.Of(err) != "target_name_ambiguous" || !strings.HasSuffix(fmt.Sprint(err), want) {
					t.Errorf("%s: names=%q err=%v, want target_name_ambiguous ending %q", in.what, names(got), err, want)
				}
			}
			chosen := []string{}
			for _, word := range tc.words {
				got, err := assemble(tc.inv, []records.TargetInput{{Kind: "target", Value: word}}, nil, setPlatformAsIs, testRules)
				if err != nil || len(got) != 1 {
					t.Errorf("%s: names=%q err=%v, want one device", word, names(got), err)
					continue
				}
				chosen = append(chosen, got[0].CanonicalName)
			}
			if !reflect.DeepEqual(chosen, tc.glob[:len(tc.words)]) {
				t.Errorf("the listed words select %q, want %q", chosen, tc.glob[:len(tc.words)])
			}
			if got, err := assemble(tc.inv, []records.TargetInput{{Kind: "target", Value: "router1*"}}, nil, setPlatformAsIs, testRules); err != nil || !reflect.DeepEqual(names(got), tc.glob) {
				t.Errorf("router1*: names=%q err=%v, want %q", names(got), err, tc.glob)
			}
			if got, err := assemble(tc.inv, []records.TargetInput{{Kind: "all"}, {Kind: "target", Value: "!router1"}}, nil, setPlatformAsIs, testRules); err != nil || !reflect.DeepEqual(names(got), tc.rest) {
				t.Errorf("!router1: names=%q err=%v, want %q", names(got), err, tc.rest)
			}
			if got, err := assemble(tc.inv, []records.TargetInput{{Kind: "all"}}, []string{"router1"}, setPlatformAsIs, testRules); err != nil || !reflect.DeepEqual(names(got), tc.rest) {
				t.Errorf("--exclude router1: names=%q err=%v, want %q", names(got), err, tc.rest)
			}
			if got, err := assemble(tc.inv, []records.TargetInput{{Kind: "all"}}, nil, setPlatformAsIs, testRules); err != nil || len(got) != len(tc.inv) {
				t.Errorf("--all: names=%q err=%v, want every device", names(got), err)
			}
		})
	}
}

// TestAListedIDIsTypedAsShown: the ID made from a name with a letter beyond
// ASCII holds a backslash. Typed as a refusal lists it, it selects its device,
// and "!" and --exclude remove that device alone.
func TestAListedIDIsTypedAsShown(t *testing.T) {
	const name = "rtr\u00e91"
	inv := []inventory.Device{loaded(name, name+".example.net", ""), loaded(name, name, "")}
	id, all := SoleNames(inv)[1], records.TargetInput{Kind: "all"}
	for _, tc := range []struct {
		what     string
		inputs   []records.TargetInput
		excludes []string
		want     string
	}{
		{"--target", []records.TargetInput{{Kind: "target", Value: id}}, nil, name},
		{"!", []records.TargetInput{all, {Kind: "target", Value: "!" + id}}, nil, name + ".example.net"},
		{"--exclude", []records.TargetInput{all}, []string{strings.ToUpper(id)}, name + ".example.net"},
	} {
		got, err := assemble(inv, tc.inputs, tc.excludes, setPlatformAsIs, testRules)
		if err != nil || !reflect.DeepEqual(names(got), []string{tc.want}) {
			t.Errorf("%s %s: names=%q err=%v, want %q alone", tc.what, id, names(got), err, tc.want)
		}
	}
}

// TestSoleNames: each device's word is its name as written, else its full
// name, else its ID, the first no other device's name, full name, or ID
// equals, case ignored; its ID when none is alone.
func TestSoleNames(t *testing.T) {
	for _, tc := range []struct {
		name string
		inv  []inventory.Device
		want []string
	}{
		{"unique names", []inventory.Device{loaded("Core-1", "core-1.example.net", ""), loaded("edge1", "edge1", "e-1")}, []string{"Core-1", "edge1"}},
		{"a shared name", []inventory.Device{loaded("router1", "router1.example.net", ""), loaded("ROUTER1", "router1.example.com", "")}, []string{"router1.example.net", "router1.example.com"}},
		{"none alone", []inventory.Device{loaded("a", "a", "b"), loaded("b", "b", "a")}, []string{"b", "a"}},
	} {
		if got := SoleNames(tc.inv); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestSetKeysAsTheLoader: the target set keys on the full name under the
// matcher's case folding (matching.FoldKey), as the loader does, so two
// devices the loader keeps apart both stay in --all. The dotted capital I
// is "i" in lower case but folds to nothing else: "İrtr1" and "irtr1".
func TestSetKeysAsTheLoader(t *testing.T) {
	dottedI := string(rune(0x130))
	if dottedI != "\xc4\xb0" || strings.ToLower(dottedI+"rtr1") != "irtr1" {
		t.Fatalf("premise: % x, lower case %q", dottedI, strings.ToLower(dottedI+"rtr1"))
	}
	inv := []inventory.Device{loaded(dottedI+"rtr1", dottedI+"rtr1", "a-1"), loaded("irtr1", "irtr1", "b-2")}
	got, err := assemble(inv, []records.TargetInput{{Kind: "all"}}, nil, setPlatformAsIs, testRules)
	if err != nil || !reflect.DeepEqual(names(got), []string{dottedI + "rtr1", "irtr1"}) {
		t.Fatalf("--all: names=%q err=%v, want both devices", names(got), err)
	}
}

// TestDirectNameIsNoOtherName: a name the inventory lacks, whose lower case
// is another name to the matcher, makes no direct target. The dotted capital
// I is "i" in lower case, so "İrtr1" was made the direct target "irtr1", and
// the inventory's irtr1 was dropped for it. Of every letter, that one alone
// is refused; an inventory device so named is selected as any other.
func TestDirectNameIsNoOtherName(t *testing.T) {
	dotted := string(rune(0x130)) + "rtr1"
	assembled := func(inv []inventory.Device, typed ...string) ([]string, error) {
		got, err := assemble(inv, []records.TargetInput{{Kind: "names", Names: typed}}, nil, setPlatformAsIs, testRules)
		ids := []string{}
		for _, d := range got {
			ids = append(ids, d.ID)
		}
		return ids, err
	}
	listed := []inventory.Device{loaded("irtr1", "irtr1", "b-2")}
	const want = "device_name_letter_unsupported: the target's lower case is another name\n  \xc4\xb0rtr1\n  irtr1"
	for _, typed := range [][]string{{dotted}, {dotted, "irtr1"}, {"irtr1", dotted}, {string(rune(0x130)) + "rtr[1-2]"}} {
		if ids, err := assembled(listed, typed...); err == nil || err.Error() != want {
			t.Errorf("%+q: ids=%+q err=%v, want %q", typed, ids, err, want)
		}
	}
	if _, err := assembled(nil, dotted+"\x1b]0;x\a"); errorcodes.Of(err) != "device_name_control_character" {
		t.Errorf("a control character beside it: %v, want device_name_control_character", err)
	}
	if ids, err := assembled(listed, "IRTR1", "irtr1"); err != nil || !reflect.DeepEqual(ids, []string{"b-2"}) {
		t.Errorf("another case: ids=%+q err=%v, want the inventory's", ids, err)
	}
	if ids, err := assembled([]inventory.Device{loaded(dotted, dotted, "")}, dotted); err != nil || !reflect.DeepEqual(ids, []string{"name:irtr1"}) {
		t.Errorf("an inventory device: ids=%+q err=%v, want name:irtr1", ids, err)
	}
	for r := rune(0x80); r <= unicode.MaxRune; r++ {
		if !unicode.IsLetter(r) {
			continue
		}
		_, err := assembled(nil, "r"+string(r)+"1")
		if refused := errorcodes.Of(err) == "device_name_letter_unsupported"; refused != (r == 0x130) {
			t.Errorf("U+%04X: refused %v: %v", r, refused, err)
		}
	}
}

// TestADirectTargetIsNotMisread: a direct target whose name OpenSSH would
// misread is refused as the inventory refuses it (hostkey.CheckName), before
// any plan; the other names of a target are taken.
func TestADirectTargetIsNotMisread(t *testing.T) {
	direct := func(name string) error {
		_, err := assemble(nil, []records.TargetInput{{Kind: "target", Value: "rtr0"}, {Kind: "names", Names: []string{name}}}, nil, setPlatformAsIs, testRules)
		return err
	}
	for _, name := range []string{"rtr 1", "rtr,1", "rtr!1", "rtr]1", "@rtr1", "#rtr1", "|rtr1"} {
		want := fmt.Sprintf("host_key_identity_invalid: device name %q would be misread by OpenSSH", name)
		if err := direct(name); err == nil || err.Error() != want || errorcodes.ExitFor(err, 0) != exitcode.ExitInventoryError {
			t.Errorf("%v, want %s", err, want)
		}
	}
	for _, name := range []string{"rtr_1", "rtr/1", "rtr:1", "rtr@1", "2001:db8::1", "192.0.2.2", "rtr1.example.net"} {
		if err := direct(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
}

// TestAuthorityTargetNamesOneDevice: an --address-authority TARGET matches
// the set's devices as a plain target name does, by name as written, full
// name, or ID, case ignored and without globs; a TARGET that more than one
// device of the set matches is refused, target_name_ambiguous, listing
// each device's word counted over the set.
func TestAuthorityTargetNamesOneDevice(t *testing.T) {
	set := func() *TargetSet {
		return &TargetSet{Devices: []inventory.Device{loaded("router1", "router1.example.net", ""), loaded("router1", "router1.example.com", ""), loaded("edge1", "edge1", "")}}
	}
	s := set()
	_, err := applyAuthorityOverrides(s, []string{"router1=daemon"})
	const want = "--address-authority router1=daemon: router1 names 2 devices\n  router1.example.net\n  router1.example.com"
	if errorcodes.Of(err) != "target_name_ambiguous" || !strings.HasSuffix(fmt.Sprint(err), want) {
		t.Fatalf("err=%v, want target_name_ambiguous ending %q", err, want)
	}
	s = set()
	overrides, err := applyAuthorityOverrides(s, []string{"ROUTER1.example.net=daemon"})
	if err != nil || !reflect.DeepEqual(overrides, map[string]string{"name:router1.example.net": "daemon"}) {
		t.Fatalf("overrides=%v err=%v", overrides, err)
	}
	if a, b := s.Devices[0].AddressAuthority, s.Devices[1].AddressAuthority; a != "daemon" || b != "" {
		t.Fatalf("authority %q and %q, want daemon and none", a, b)
	}
	if _, err := applyAuthorityOverrides(set(), []string{"router1*=daemon"}); errorcodes.Of(err) != "address_authority_target_unknown" {
		t.Fatalf("a glob: %v, want address_authority_target_unknown", err)
	}
}

// ambiguousInventory is a configuration file in dir whose two sources list
// router1 under the transforms to .example.net and .example.com.
func ambiguousInventory(t *testing.T, dir string) string {
	t.Helper()
	toml := ""
	for _, s := range []struct{ name, address, suffix string }{{"tenant-a", "192.0.2.11", ".example.net"}, {"tenant-b", "192.0.2.22", ".example.com"}} {
		csv := filepath.Join(dir, s.name+".csv")
		if err := os.WriteFile(csv, []byte("name,management_address,platform\nrouter1,"+s.address+",linux\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		toml += fmt.Sprintf("[[inventory-source]]\nname = %q\ntype = \"csv\"\npath = %q\nrequired = true\nname-transform = %q\n[name-transform.%s]\noperations = [{op = \"add-suffix\", suffix = %q}]\n", s.name, csv, s.name, s.name, s.suffix)
	}
	config := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(config, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	return config
}

// TestLoginAndRunRefuseAnAmbiguousName: login and a run assemble their
// targets alike, so router1, which two tenants list, is refused by both,
// target_name_ambiguous (exit 5), before OpenSSH runs or a job folder is
// made.
func TestLoginAndRunRefuseAnAmbiguousName(t *testing.T) {
	const want = "target_name_ambiguous: router1 names 2 devices\n  router1.example.net\n  router1.example.com"
	dir := testsocket.Dir(t)
	ran := filepath.Join(dir, "ran")
	common := loginCommon(t, dir, fakeSSH(t, dir, fmt.Sprintf("touch %q\nexit 1\n", ran)), []string{ambiguousInventory(t, dir)})
	targets := []records.TargetInput{{Kind: "target", Value: "router1"}}
	streams := IO{Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: io.Discard}
	login := ExecuteLogin(context.Background(), LoginOptions{CommonOptions: common, Targets: targets, Transport: "system"}, streams)
	run := ExecuteRunLocal(context.Background(), RunOptions{CommonOptions: common, Targets: targets, Commands: []string{"show clock"}}, streams)
	for what, result := range map[string]ActivityResult{"login": login, "run": run} {
		if result.ExitCode != 5 || result.Error != want {
			t.Errorf("%s: exit %d error %q, want 5 and %q", what, result.ExitCode, result.Error, want)
		}
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("OpenSSH ran")
	}
	if jobs, _ := filepath.Glob(filepath.Join(dir, "base", "jobs", "*", "*")); len(jobs) != 0 {
		t.Errorf("job folders %q", jobs)
	}
}
