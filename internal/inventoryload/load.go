// Package inventoryload adapts the configured sources, CSV files and hirdir
// bundles, to the public inventory model. It owns source expansion and
// duplicate/conflict accounting.
package inventoryload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/matching"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/platform"
	"github.com/robert-patrick-texas/karvi/tabular"
	"github.com/robert-patrick-texas/karvi/transform"
)

type Loader struct {
	Config configload.Snapshot
	Home   string
	// Files are the --inventory=FILE values in command-line order, as
	// typed. When any is given they are the whole inventory and the
	// configured sources are unread: each a required source named by its
	// value, a CSV or a bundle by its content (isBundle), read with the
	// loader's defaults, its ~ and glob resolved as a configured path's, and
	// a file reached twice read once, under the first value that reached it.
	Files []string
	Warn  func(string)
}

// logicalFields are the inventory columns the loader reads. `credkeyref`
// is found under its own name or a mapping
// (mappings.credkeyref); it is one word on purpose, so it has no underscore
// or hyphen spelling to confuse.
var logicalFields = []string{"id", "name", "management_address", "addresses", "address_authority", "platform", "transport", "port", "site", "groups", "name_transform", "session_cap", "risk_tier", "deployment_ring", "topology_domain", "credkeyref"}

// defaultAliases are the column aliases beyond the underscore and hyphen
// spellings: `alternate_ips` for the alternates and `dns_authority` for the
// address authority.
var defaultAliases = map[string][]string{
	"addresses":         {"alternate_ips", "alternate-ips"},
	"address_authority": {"dns_authority", "dns-authority"},
}

func (l Loader) Load(ctx context.Context) ([]inventory.Device, inventory.Provenance, error) {
	profiles, err := transform.Names(l.Config.NamedTables("name-transform"))
	if err != nil {
		return nil, inventory.Provenance{}, err
	}
	sources := l.Config.IndexedTables("inventory-source")
	if len(l.Files) > 0 {
		sources = make([]map[string]any, len(l.Files))
		for i, f := range l.Files {
			sources[i] = map[string]any{"name": f, "path": f}
		}
	}
	all := []inventory.Device{}
	prov := inventory.Provenance{}
	seen := map[string]inventory.Device{}  // by ID, folded (matching.FoldKey)
	named := map[string]inventory.Device{} // by full name, folded
	read := map[string]bool{}              // the command-line files read
	for i, src := range sources {
		name, _ := src["name"].(string)
		path, _ := src["path"].(string)
		required := true
		if v, ok := src["required"].(bool); ok {
			required = v
		}
		path, err := osutil.ResolvePath(path, l.Home)
		if err != nil {
			return nil, prov, err
		}
		paths, err := filepath.Glob(path)
		if err != nil {
			return nil, prov, errorcodes.Errorf("inventory_source_pattern_invalid", "inventory source %s path: %w", name, err)
		}
		sort.Strings(paths)
		if len(paths) == 0 {
			if required {
				return nil, prov, errorcodes.Errorf("inventory_missing", "inventory source %s matched no files: %s", name, path)
			}
			l.warning(fmt.Sprintf("optional inventory source %s matched no files", name))
			continue
		}
		for _, file := range paths {
			if len(l.Files) > 0 {
				if read[file] {
					continue
				}
				read[file] = true
			}
			devices, ref, err := l.readFile(ctx, i, name, file, src, profiles)
			if err != nil {
				return nil, prov, err
			}
			prov.Sources = append(prov.Sources, ref)
			for _, d := range devices {
				// IDs compare with case ignored, as a typed ID matches; rows
				// whose IDs differ only in case conflict.
				id := matching.FoldKey(d.ID)
				if prior, ok := seen[id]; ok {
					if sameDevice(prior, d) {
						l.warning(fmt.Sprintf("duplicate inventory device %s coalesced (%s and %s)", d.ID, place(prior), place(d)))
						continue
					}
					return nil, prov, errorcodes.Errorf("inventory_conflict", "inventory conflict for id %s between %s and %s", d.ID, place(prior), place(d))
				}
				// A full name names one device: the target set, the trust
				// store, the records, and crun's files key on it.
				key := matching.FoldKey(d.CanonicalName)
				if prior, ok := named[key]; ok {
					return nil, prov, nameConflict(prior, d)
				}
				named[key] = d
				seen[id] = d
				all = append(all, d)
			}
		}
	}
	if err := idNameConflict(all); err != nil {
		return nil, prov, err
	}
	return all, prov, nil
}

// nameConflict refuses two devices of one full name and different IDs: the
// name, then each device's ID and row stacked.
func nameConflict(a, b inventory.Device) error {
	return errorcodes.Errorf("inventory_name_conflict", "full name %s on two devices%s", a.CanonicalName, stackedRows(a, b))
}

// idNameConflict refuses a device whose ID is another device's name as
// written or full name, case ignored, so that every device's ID names it
// alone; an ID may be its own device's name. It runs once every source is
// read, since the name's device may come before or after the ID's. The
// message names the ID, then the ID's device and the other, stacked.
func idNameConflict(devices []inventory.Device) error {
	holders := map[string][]int{} // the devices holding each folded name
	for i, d := range devices {
		for _, name := range []string{d.Name, d.CanonicalName} {
			key := matching.FoldKey(name)
			holders[key] = append(holders[key], i)
		}
	}
	for i, d := range devices {
		for _, j := range holders[matching.FoldKey(d.ID)] {
			if j != i {
				return errorcodes.Errorf("inventory_name_conflict", "%s: id of first device, name of second%s", d.ID, stackedRows(d, devices[j]))
			}
		}
	}
	return nil
}

// stackedRows is two devices' IDs and rows, one under the other, the IDs
// padded to one width in characters, as fmt pads.
func stackedRows(a, b inventory.Device) string {
	w := max(utf8.RuneCountInString(a.ID), utf8.RuneCountInString(b.ID))
	return fmt.Sprintf("\n  id %-*s  %s\n  id %-*s  %s", w, a.ID, place(a), w, b.ID, place(b))
}

// place is where a device was read: its file, and a CSV row's line. A
// bundle's device has no line: its ID finds it in the file.
func place(d inventory.Device) string {
	if d.Source.Line == 0 {
		return d.Source.Path
	}
	return fmt.Sprintf("%s:%d", d.Source.Path, d.Source.Line)
}

func (l Loader) warning(s string) {
	if l.Warn != nil {
		l.Warn(s)
	}
}
func (l Loader) readFile(ctx context.Context, index int, sourceName, path string, src map[string]any, profiles map[string]transform.Sequence) ([]inventory.Device, inventory.SourceRef, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, inventory.SourceRef{}, errorcodes.Errorf("inventory_source_unreadable", "inventory source %s: %w", sourceName, err)
	}
	// The rows are parsed from the bytes the digest covers, so the source's
	// digest names the content its devices came from.
	sum := sha256.Sum256(data)
	ref := inventory.SourceRef{Name: sourceName, Path: path, Digest: hex.EncodeToString(sum[:])}
	mode, _ := src["mode"].(string)
	var delim rune // 0 and no mode are the reader's defaults
	if s, _ := src["delimiter"].(string); s != "" {
		delim = []rune(s)[0]
	}
	aliases := map[string][]string{}
	numeric := map[string]int{}
	fields := append([]string(nil), logicalFields...)
	for k := range src {
		if field, ok := strings.CutPrefix(k, "mappings."); ok && strings.HasPrefix(field, "attributes.") {
			fields = append(fields, field)
		}
	}
	for _, field := range fields {
		// The mapped headers come first, in their order, then the field's own
		// name, then its shipped aliases: a mapping wins over a column of the
		// field's own name (docs/DESIGN.md).
		mapped := src["mappings."+field]
		if column, ok := mapped.(int64); ok {
			numeric[field] = int(column)
		}
		aliases[field] = append(append(toStrings(mapped), field), defaultAliases[field]...)
	}
	if body := bytes.TrimPrefix(data, []byte("\ufeff")); isBundle(src, body) {
		devices, err := l.readBundle(body, ref, src, fields, aliases, profiles)
		return devices, ref, err
	}
	mandatory := toStrings(src["mandatory-fields"])
	if len(mandatory) == 0 {
		mandatory = []string{"name"}
	}
	it, err := (tabular.CSVReader{}).Read(ctx, bytes.NewReader(data), tabular.Spec{Delimiter: delim, Mode: mode, CommentPrefix: '#', Requested: fields, Aliases: aliases, Mandatory: mandatory, NumericMappings: numeric, Trim: true, MaxPhysicalLineBytes: l.Config.Int("tabular.max-physical-line-bytes"), Warn: func(s string) { l.warning(path + ": " + s) }, CheckHeader: func(column int, header string) error {
		return secretColumn(path, fmt.Sprintf("column %d", column), header)
	}})
	if err != nil {
		return nil, ref, fmt.Errorf("inventory source %s: %w", sourceName, err)
	}
	out := []inventory.Device{}
	for it.Next() {
		row := it.Record()
		d, err := rowDevice(row.Values, splitList(row.Values["groups"], listSeparators), ref, row.Line, src, profiles)
		if err != nil {
			return nil, ref, fmt.Errorf("%s:%d: %w", path, row.Line, err)
		}
		out = append(out, d)
	}
	if err := it.Err(); err != nil {
		return nil, ref, fmt.Errorf("%s: %w", path, err)
	}
	return out, ref, nil
}

// secretColumn refuses an inventory file that carries a secret column: any
// header, mapped or not, whose name equals or ends with a listed word
// (inventory.SecretColumnWord). It is a hard failure with no override; the
// remedy is to move the secrets into a credential CSV and delete the column.
// A bundle is held to it for each field that is read. The message names the
// file, the place (a CSV column by its number, a bundle's field by its name),
// and the word that matched, and never a CSV header's own text or a cell: a
// file without a header row has its first row read as the header, and a first
// row of a file that holds passwords is exactly where a password would be
// printed. The word stays although in that case it is the password's
// own tail: it is one of six public words, and for a real header it is what
// tells the operator why the column was caught. A CSV's caller adds the
// source's name.
func secretColumn(path, where, header string) error {
	word, secret := inventory.SecretColumnWord(header)
	if !secret {
		return nil
	}
	return errorcodes.Errorf("inventory_secret_column", "%s: %s names a secret (ends with %q); move it to a credential CSV", path, where, word)
}

// rowDevice is the device of one row: v is its values by field, groups its
// groups, and line its line, 0 for a bundle's device.
func rowDevice(v map[string]string, groups []string, ref inventory.SourceRef, line int, src map[string]any, profiles map[string]transform.Sequence) (inventory.Device, error) {
	name := v["name"]
	profile := v["name_transform"]
	if profile == "" {
		profile, _ = src["name-transform"].(string)
	}
	if profile == "" {
		profile = "default"
	}
	seq, ok := profiles[profile]
	if !ok {
		return inventory.Device{}, errorcodes.Errorf("inventory_name_transform_unknown", "unknown name transform %q", profile)
	}
	canonical, _, err := seq.Apply(name)
	if err != nil {
		return inventory.Device{}, err
	}
	d := inventory.Device{SchemaVersion: 1, ID: v["id"], Name: name, CanonicalName: canonical, Platform: platform.Normalize(v["platform"]), Transport: strings.ToLower(v["transport"]), AddressAuthority: strings.ToLower(strings.TrimSpace(v["address_authority"])), Site: v["site"], Groups: groups, NameTransform: profile, RiskTier: v["risk_tier"], DeploymentRing: v["deployment_ring"], TopologyDomain: v["topology_domain"], Attributes: map[string]string{}, Source: ref}
	d.Source.Line = line
	if d.AddressAuthority == "" {
		if value, ok := src["defaults.address-authority"].(string); ok {
			d.AddressAuthority = strings.ToLower(strings.TrimSpace(value))
		}
	}
	if d.Platform == "" {
		if value, ok := src["defaults.platform"].(string); ok {
			d.Platform = platform.Normalize(value) // a source default is a name too
		}
	}
	// A row without a platform and without a source default stays blank:
	// not set. The
	// planner resolves it once, at planning (planner.ResolvePlatform); the
	// run selector and the maps never match a blank platform.
	if d.Transport == "" {
		if value, ok := src["defaults.transport"].(string); ok {
			d.Transport = strings.ToLower(value)
		}
	} else {
		d.TransportExplicit = true
	}
	if d.Transport != "" {
		d.TransportExplicit = true
	}
	if d.Transport == "" {
		d.Transport = "native"
	}
	if p := v["port"]; p != "" {
		n, e := strconv.ParseUint(p, 10, 16)
		if e != nil || n < 1 {
			return d, errorcodes.Errorf("inventory_port_invalid", "invalid port %q", p)
		}
		d.Port = uint16(n)
	}
	if c := v["session_cap"]; c != "" {
		n, e := strconv.Atoi(c)
		if e != nil {
			return d, errorcodes.Errorf("inventory_session_cap_invalid", "invalid session_cap %q", c)
		}
		d.SessionCap = &n
	}
	if a := v["management_address"]; a != "" {
		addr, e := netip.ParseAddr(a)
		if e != nil {
			return d, errorcodes.Errorf("inventory_management_address_invalid", "invalid management_address %q", a)
		}
		d.ManagementAddress = addr.Unmap()
		d.Addresses = []inventory.Address{{Address: d.ManagementAddress, Role: inventory.RoleManagement, Source: "inventory"}}
	}
	if list := strings.TrimSpace(v["addresses"]); list != "" {
		if !d.ManagementAddress.IsValid() {
			return d, errorcodes.Errorf("inventory_alternate_without_management", "addresses %q given without a management_address", list)
		}
		seen := map[netip.Addr]bool{d.ManagementAddress: true}
		for _, token := range splitList(list, listSeparators+" ") {
			addr, e := netip.ParseAddr(token)
			if e != nil {
				return d, errorcodes.Errorf("inventory_alternate_address_invalid", "invalid alternate address %q", token)
			}
			addr = addr.Unmap()
			if seen[addr] {
				continue
			}
			seen[addr] = true
			d.Addresses = append(d.Addresses, inventory.Address{Address: addr, Role: inventory.RoleAlternate, Source: "inventory", Preference: len(d.Addresses)})
		}
	}
	// credkeyref pins the device to one credential row. A value must be a
	// legal key, the same literal rule the credential CSV's credkey column
	// obeys (matching.CheckKey): no pattern character, no leading "!". A
	// blank cell is no pin. The message names the column and the fault and
	// never the cell (a misplaced delimiter can put anything in a column);
	// the caller adds the file and the line.
	if ref := strings.TrimSpace(v["credkeyref"]); ref != "" {
		if reason := matching.CheckKey(ref); reason != "" {
			return d, errorcodes.Errorf("inventory_credkeyref_invalid", "column credkeyref: %s", reason)
		}
		d.CredKeyRef = ref
	}
	for k, val := range v {
		if strings.HasPrefix(k, "attributes.") && val != "" {
			d.Attributes[strings.TrimPrefix(k, "attributes.")] = val
		}
	}
	if err := d.Validate(); err != nil {
		return d, err
	}
	return d, hostkey.CheckName(d.CanonicalName)
}

// sameDevice reports whether two rows for one device agree on every field
// the device keeps from a row (the session cap, the attributes, and whether
// the row named its transport included), so that the first can stand for
// both: they may differ only in where they came from. Any other difference
// is a conflict, not a duplicate to coalesce, since the device's values
// would depend on file order. The pins compare folded, as keys do.
func sameDevice(a, b inventory.Device) bool {
	a.Source, b.Source = inventory.SourceRef{}, inventory.SourceRef{}
	a.CredKeyRef, b.CredKeyRef = matching.FoldKey(a.CredKeyRef), matching.FoldKey(b.CredKeyRef)
	return reflect.DeepEqual(a, b)
}

// listSeparators separate the values of a groups or an addresses cell. A space
// does not separate groups: "voice gateway" is one, as a bundle's is.
const listSeparators = ";|,\t"

// splitList is a cell's values, each once and without the spaces around it.
func splitList(s, separators string) []string {
	raw := strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(separators, r) })
	seen := map[string]bool{}
	out := []string{}
	for _, v := range raw {
		if v = strings.TrimSpace(v); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
func toStrings(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		out := []string{}
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
