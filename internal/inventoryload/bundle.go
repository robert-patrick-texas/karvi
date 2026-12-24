package inventoryload

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/resolver"
	"github.com/robert-patrick-texas/karvi/internal/termtext"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/tabular"
	"github.com/robert-patrick-texas/karvi/transform"
)

// bundleContract is the one format of a bundle that the loader reads.
const bundleContract = "netops/exchange/1"

// bundle is what the loader reads of a hirdir bundle, one JSON file in the
// format of netops-contract. Every other field is passed over, as the
// contract asks of a reader.
type bundle struct {
	Contract string `json:"contract"`
	Mode     string `json:"mode"`
	Audience string `json:"audience"`
	Sites    []struct {
		ID   string `json:"id"`
		Code string `json:"code"`
	} `json:"sites"`
	Catalog []struct {
		ID       string `json:"id"`
		HID      string `json:"hid"`
		Platform string `json:"platform"`
	} `json:"catalog_entries"`
	// Devices keep every field, since a mapping may name any that holds text.
	Devices []map[string]any `json:"devices"`
}

// isBundle reports whether a source's file is read as a bundle: a configured
// source by its type alone; an --inventory file, which has none, when it
// begins with "{", as no CSV inventory does.
func isBundle(src map[string]any, data []byte) bool {
	if typ, ok := src["type"].(string); ok {
		return typ == "bundle"
	}
	return bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("{"))
}

// bundleDevices returns the devices of a bundle that karvi can connect to, in
// the file's order, and the names of those with no management address. The
// rules are those of netops-contract's `contract.py devices`. A device that
// is not active, or was removed from the bundle's audience, is left out. Four
// of a device's fields are made here: management_address and network, from
// its primary address, else its first; site, its site's code; and platform,
// its own, else its catalog entry's.
func bundleDevices(data []byte) (devices []map[string]any, unreachable []string, err error) {
	var b bundle
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, nil, errorcodes.Errorf("inventory_bundle_invalid", "not a JSON bundle: %w", err)
	}
	if b.Contract != bundleContract {
		return nil, nil, errorcodes.Errorf("inventory_bundle_invalid", "contract %q, want %q", b.Contract, bundleContract)
	}
	if b.Mode != "full" {
		return nil, nil, errorcodes.Errorf("inventory_bundle_invalid", "mode %q, want \"full\"", b.Mode)
	}
	sites := map[string]string{}
	for _, s := range b.Sites {
		sites[s.ID] = s.Code
	}
	platforms := map[string]string{}
	for _, c := range b.Catalog {
		platforms[c.ID], platforms[c.HID] = c.Platform, c.Platform
	}
	delete(platforms, "") // the entries with no hid
	for i, d := range b.Devices {
		for _, key := range []string{"id", "name"} {
			if text(d[key]) == "" {
				return nil, nil, errorcodes.Errorf("inventory_bundle_invalid", "devices[%d] has no %s", i, key)
			}
		}
		if leftOut(d, b.Audience) {
			continue
		}
		address := managementAddress(d)
		if text(address["address"]) == "" {
			unreachable = append(unreachable, text(d["name"]))
			continue
		}
		d["management_address"], d["network"] = address["address"], address["network"]
		d["site"] = sites[text(d["site_id"])]
		if text(d["platform"]) == "" {
			d["platform"] = platforms[text(d["catalog_entry_hid"])]
		}
		devices = append(devices, d)
	}
	return devices, unreachable, nil
}

// leftOut reports whether a device is not for karvi: a draft, a retired
// device, or one removed from the bundle's audience.
func leftOut(device map[string]any, audience string) bool {
	if status := text(device["record_status"]); status != "" && status != "active" {
		return true
	}
	return slices.ContainsFunc(objects(device["registrations"]), func(r map[string]any) bool {
		return text(r["system"]) == audience && text(r["status"]) == "removed"
	})
}

// managementAddress is a device's primary address, else its first, nil when
// it has none.
func managementAddress(device map[string]any) map[string]any {
	addresses := objects(device["management_addresses"])
	for _, a := range addresses {
		if a["primary"] == true {
			return a
		}
	}
	if len(addresses) == 0 {
		return nil
	}
	return addresses[0]
}

// text is a JSON value's text, trimmed as a CSV's cell is, "" for null, a
// missing field, and a value that is not text.
func text(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

// objects are the objects of a JSON list.
func objects(v any) []map[string]any {
	list, _ := v.([]any)
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		if o, ok := e.(map[string]any); ok {
			out = append(out, o)
		}
	}
	return out
}

// readBundle reads a bundle's devices as rows, the names of their text fields
// the header: the file has a field that one of its devices has, a null read as
// a blank cell.
func (l Loader) readBundle(data []byte, ref inventory.SourceRef, src map[string]any, fields []string, aliases map[string][]string, profiles map[string]transform.Sequence) ([]inventory.Device, error) {
	rows, unreachable, err := bundleDevices(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ref.Path, err)
	}
	if n := len(unreachable); n > 0 {
		more := ""
		if n > resolver.ListedFailures {
			unreachable, more = unreachable[:resolver.ListedFailures], fmt.Sprintf(", and %d more", n-resolver.ListedFailures)
		}
		l.warning(fmt.Sprintf("%s: no management address, left out (%d): %s%s", ref.Path, n, termtext.Visible(strings.Join(unreachable, ", ")), more))
	}
	if src["mappings.groups"] == nil {
		aliases["groups"] = []string{"admin_state"}
	}
	has := map[string]bool{}
	for _, row := range rows {
		for name, v := range row {
			switch v.(type) {
			case string, nil:
				has[name] = true
			}
		}
	}
	header := slices.Sorted(maps.Keys(has))
	columns := tabular.Columns(header, fields, aliases)
	for _, i := range slices.Sorted(maps.Values(columns)) {
		if err := secretColumn(ref.Path, "field "+header[i], header[i]); err != nil {
			return nil, err
		}
	}
	out := make([]inventory.Device, 0, len(rows))
	for _, row := range rows {
		values := make(map[string]string, len(columns))
		for field, i := range columns {
			values[field] = text(row[header[i]])
		}
		// A group is one value of the site's, which may hold a space: not a
		// CSV cell's list.
		d, err := rowDevice(values, []string{values["groups"]}, ref, 0, src, profiles)
		if err != nil {
			return nil, fmt.Errorf("%s: device %q: %w", ref.Path, text(row["name"]), err)
		}
		out = append(out, d)
	}
	return out, nil
}
