package inventoryload

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// bundleSource is a source of bundle.json in DIR, with keys added.
func bundleSource(keys ...string) string {
	return strings.Replace(source("hirdir", "bundle.json", keys...), "\"csv\"", "\"bundle\"", 1)
}

// loadBundle loads body as a bundle source with keys added.
func loadBundle(t *testing.T, body string, keys ...string) ([]inventory.Device, []string, string, error) {
	t.Helper()
	return loadFiles(t, map[string]string{"bundle.json": body}, bundleSource(keys...))
}

// exampleBundle is testdata/bundle.json: eight devices, of which four are
// for karvi, two are a draft and a retired one, one was removed from the
// bundle's audience, and one has no management address. One catalog entry has
// a platform and no hid, and it is no device's.
func exampleBundle(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "bundle.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// oneDevice is a bundle of the device given.
func oneDevice(device string) string {
	return `{"contract":"netops/exchange/1","mode":"full","devices":[` + device + `]}`
}

// facts is what a test compares of each device, one line each.
func facts(devices []inventory.Device) string {
	lines := []string{}
	for _, d := range devices {
		lines = append(lines, fmt.Sprintf("%s|%s|%s|%s|%s|%s", d.Name, d.ManagementAddress, d.Platform, d.Site, strings.Join(d.Groups, ","), d.Attributes["serial"]))
	}
	return strings.Join(lines, "\n")
}

// TestBundleDevices: a bundle's devices are those karvi can connect to, in
// the file's order: the primary address, else the first; the site's code; the
// device's platform, else its catalog entry's, else none; and admin_state as
// the group. The one with no management address is named, the others left out
// are not. A bundle named by --inventory gives the same devices.
func TestBundleDevices(t *testing.T) {
	body := exampleBundle(t)
	const want = "austin-rtr1|192.0.2.1|cisco_ios|AUS|enabled|FCW0000X001\n" +
		"austin-sw1|192.0.2.2|cisco_nxos|AUS|maintenance|\n" +
		"dallas fw 1|2001:db8::3||DAL|enabled|\n" +
		"dallas-wlc1|192.0.2.8|cisco_ios|DAL|enabled|"
	devices, warnings, dir, err := loadBundle(t, body, `mappings.attributes.serial = "serial_number"`)
	if err != nil {
		t.Fatal(err)
	}
	if got := facts(devices); got != want {
		t.Errorf("devices\n%s\nwant\n%s", got, want)
	}
	path := filepath.Join(dir, "bundle.json")
	if want := path + ": no management address, left out (1): dallas-ap1"; len(warnings) != 1 || warnings[0] != want {
		t.Errorf("warnings %q, want %q", warnings, want)
	}
	if d := devices[0]; d.ID != "01a00000-0000-7000-8100-000000000001" || d.Source.Name != "hirdir" || d.Source.Path != path || d.Source.Line != 0 || len(d.Source.Digest) != 64 {
		t.Errorf("the first device's ID or source: %+v", d)
	}
	for name, body := range map[string]string{"as written": body, "after white space": " \r\n\t" + body, "after a byte-order mark": "\xef\xbb\xbf" + body} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		devices, _, err := Loader{Home: dir, Files: []string{path}}.Load(context.Background())
		if got, want := facts(devices), strings.Replace(want, "FCW0000X001", "", 1); err != nil || got != want {
			t.Errorf("--inventory, %s: %v\n%s\nwant\n%s", name, err, got, want)
		}
	}
}

// TestBundleMappings: a mapping names one of the device's text fields, or one
// of the four made for it, and means what it means for a CSV: the first name
// that the file has is read, a null being a blank cell. A group is one value,
// spaces and all, and admin_state is the group of an unmapped source alone.
func TestBundleMappings(t *testing.T) {
	body := exampleBundle(t)
	for _, tc := range []struct {
		name string
		keys []string
		want [4]string // name, platform, site, and groups of each device
	}{
		{"a group with a space", []string{`mappings.groups = "function"`}, [4]string{"austin-rtr1 cisco_ios AUS [edge]", "austin-sw1 cisco_nxos AUS [core]", "dallas fw 1  DAL [voice gateway]", "dallas-wlc1 cisco_ios DAL [wireless controller]"}},
		{"a mapped group that no device has", []string{`mappings.groups = "role"`}, [4]string{"austin-rtr1 cisco_ios AUS []", "austin-sw1 cisco_nxos AUS []", "dallas fw 1  DAL []", "dallas-wlc1 cisco_ios DAL []"}},
		{"a list, a hyphen, a made field", []string{`mappings.site = ["region", "Network"]`, `mappings.groups = "admin-state"`}, [4]string{"austin-rtr1 cisco_ios Management [enabled]", "austin-sw1 cisco_nxos  [maintenance]", "dallas fw 1   [enabled]", "dallas-wlc1 cisco_ios Management [enabled]"}},
		{"a list's first field null on every device", []string{`mappings.site = ["asset_tag", "function"]`}, [4]string{"austin-rtr1 cisco_ios  [enabled]", "austin-sw1 cisco_nxos  [maintenance]", "dallas fw 1   [enabled]", "dallas-wlc1 cisco_ios  [enabled]"}},
		{"the defaults and a transform", []string{`defaults.platform = "generic"`, `name-transform = "a"`, "[name-transform.a]\noperations = [{op = \"uppercase\"}]"}, [4]string{"AUSTIN-RTR1 cisco_ios AUS [enabled]", "AUSTIN-SW1 cisco_nxos AUS [maintenance]", "DALLAS FW 1 generic DAL [enabled]", "DALLAS-WLC1 cisco_ios DAL [enabled]"}},
	} {
		devices, _, _, err := loadBundle(t, body, tc.keys...)
		if err != nil || len(devices) != 4 {
			t.Errorf("%s: %v, %d devices", tc.name, err, len(devices))
			continue
		}
		for i, d := range devices {
			if got := fmt.Sprintf("%s %s %s [%s]", d.CanonicalName, d.Platform, d.Site, strings.Join(d.Groups, ",")); got != tc.want[i] {
				t.Errorf("%s: %q, want %q", tc.name, got, tc.want[i])
			}
		}
	}
}

// TestBundleRefused: a file that is no whole bundle is inventory_bundle_invalid,
// a device's own fault keeps its code and names the device, and a field that
// names a secret is not read. A csv source reads no bundle: the type decides.
func TestBundleRefused(t *testing.T) {
	const router = `{"id":"1","name":"router1","management_addresses":[{"address":"192.0.2.1"}],"snmp_secret":"Hunter2"}`
	whole := oneDevice(router)
	for _, tc := range []struct{ name, body, key, code, want string }{
		{"a CSV", "name,management_address\nrouter1,192.0.2.1\n", "", "inventory_bundle_invalid", "not a JSON bundle"},
		{"a truncated file", whole[:len(whole)-9], "", "inventory_bundle_invalid", "not a JSON bundle"},
		{"no contract", "{}", "", "inventory_bundle_invalid", `contract "", want "netops/exchange/1"`},
		{"another contract", strings.Replace(whole, "exchange/1", "exchange/2", 1), "", "inventory_bundle_invalid", `contract "netops/exchange/2", want "netops/exchange/1"`},
		{"a bundle of changes", strings.Replace(whole, "full", "changes", 1), "", "inventory_bundle_invalid", `mode "changes", want "full"`},
		{"no id", oneDevice(router + `,{"name":"router2"}`), "", "inventory_bundle_invalid", "devices[1] has no id"},
		{"a null name", oneDevice(`{"id":"2","name":null}`), "", "inventory_bundle_invalid", "devices[0] has no name"},
		{"a bad address", strings.Replace(whole, "192.0.2.1", "192.0.2.256", 1), "", "inventory_management_address_invalid", `device "router1": inventory_management_address_invalid: invalid management_address "192.0.2.256"`},
		{"a secret's field", whole, `mappings.attributes.note = "snmp_secret"`, "inventory_secret_column", "field snmp_secret names a secret"},
	} {
		_, _, dir, err := loadBundle(t, tc.body, tc.key)
		if errorcodes.Of(err) != tc.code || !strings.Contains(err.Error(), filepath.Join(dir, "bundle.json")+": ") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %s, %s", tc.name, err, tc.code, tc.want)
		}
	}
	if _, _, _, err := loadFiles(t, map[string]string{"bundle.json": whole}, source("site", "bundle.json")); err == nil || errorcodes.Of(err) == "inventory_bundle_invalid" {
		t.Errorf("a csv source of a bundle: %v, want a CSV's refusal", err)
	}
}

// TestBundleManyWithoutAddress: the warning counts every device without a
// management address and names ten, a control character in a name shown as its
// escape.
func TestBundleManyWithoutAddress(t *testing.T) {
	const ten = "router1, router2, router3, router4, router5, router6, router7, router8, router9, router\\x1b10"
	for n, want := range map[int]string{10: "(10): " + ten, 12: "(12): " + ten + ", and 2 more"} {
		list := make([]map[string]string, n)
		for i := range list {
			list[i] = map[string]string{"id": strconv.Itoa(i + 1), "name": fmt.Sprintf("router%d", i+1)}
		}
		list[9]["name"] = "router\x1b10"
		body, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		devices, warnings, _, err := loadBundle(t, oneDevice(strings.Trim(string(body), "[]")))
		if err != nil || len(devices) != 0 || len(warnings) != 1 || !strings.HasSuffix(warnings[0], ": no management address, left out "+want) {
			t.Errorf("%v, %d devices, warnings %q, want one ending %q", err, len(devices), warnings, want)
		}
	}
}

// TestBundleBesideCSV: a bundle's device and a CSV's row are held to the
// rules any two rows are, and a message names a bundle's device by its file,
// which has no line to give.
func TestBundleBesideCSV(t *testing.T) {
	body := oneDevice(`{"id":"d-1","name":"router1","management_addresses":[{"address":"192.0.2.1"}]}`)
	for _, tc := range []struct{ name, csv, code, want string }{
		{"one ID, two addresses", "id,name,management_address\nd-1,router1,192.0.2.9\n", "inventory_conflict", "between DIR/bundle.json and DIR/more.csv:2"},
		{"one name, two IDs", "id,name,management_address\nd-2,router1,192.0.2.1\n", "inventory_name_conflict", "\n  id d-1  DIR/bundle.json\n  id d-2  DIR/more.csv:2"},
	} {
		_, _, dir, err := loadFiles(t, map[string]string{"bundle.json": body, "more.csv": tc.csv}, bundleSource()+source("more", "more.csv"))
		if errorcodes.Of(err) != tc.code || !strings.HasSuffix(err.Error(), strings.ReplaceAll(tc.want, "DIR", dir)) {
			t.Errorf("%s: %v, want %s ending %q", tc.name, err, tc.code, tc.want)
		}
	}
}
