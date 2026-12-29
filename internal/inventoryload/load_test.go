package inventoryload

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/exitcode"
	"github.com/robert-patrick-texas/karvi/inventory"
)

// loadCSV writes one inventory source with the given CSV and source keys and
// loads it through the configured loader.
func loadCSV(t *testing.T, csv string, sourceKeys ...string) ([]inventory.Device, error) {
	t.Helper()
	devices, _, err := loadCSVWarned(t, csv, sourceKeys...)
	return devices, err
}

// loadCSVWarned is loadCSV with the loader's warnings.
func loadCSVWarned(t *testing.T, csv string, sourceKeys ...string) (devices []inventory.Device, warnings []string, err error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "inv.csv"), []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	toml := "[[inventory-source]]\nname = \"t\"\ntype = \"csv\"\npath = \"" + filepath.Join(dir, "inv.csv") + "\"\nrequired = true\n" + strings.Join(sourceKeys, "\n") + "\n"
	cfgPath := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(cfgPath, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: []string{cfgPath}, HomeDir: dir, SkipAuto: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	devices, _, err = Loader{Config: cfg, Home: dir, Warn: func(s string) { warnings = append(warnings, s) }}.Load(context.Background())
	return devices, warnings, err
}

func addrs(list ...string) []netip.Addr {
	out := []netip.Addr{}
	for _, s := range list {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// TestV0100AddressAuthorityAndAlternatesColumns covers the address
// authority and alternates columns: the column under its alias, the source
// default beside the
// platform default, and the alternates column parsed in row order.
func TestV0100AddressAuthorityAndAlternatesColumns(t *testing.T) {
	devices, err := loadCSV(t,
		"name,management_address,alternate_ips,dns_authority,site\n"+
			"Core-A,127.0.0.1,\"10.0.0.3;10.0.0.2;127.0.0.1;10.0.0.3\",Daemon,hq\n"+
			"edge-b,127.0.0.1,,,branch\n",
		`defaults.address-authority = "client"`, `defaults.platform = "generic"`)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 2 {
		t.Fatalf("devices=%d", len(devices))
	}
	core, edge := devices[0], devices[1]
	if core.AddressAuthority != inventory.AuthorityDaemon || edge.AddressAuthority != inventory.AuthorityClient {
		t.Fatalf("authority core=%q edge=%q", core.AddressAuthority, edge.AddressAuthority)
	}
	if got, want := core.Alternates(), addrs("10.0.0.3", "10.0.0.2"); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("alternates=%v, want %v (row order, management and duplicates dropped)", got, want)
	}
	if len(edge.Alternates()) != 0 || edge.ManagementAddress != netip.MustParseAddr("127.0.0.1") {
		t.Fatalf("edge-b: %+v", edge)
	}
	if core.Platform != "generic" {
		t.Fatalf("platform default not applied: %q", core.Platform)
	}
	// The underscore spellings load too, and an explicit column beats the default.
	devices, err = loadCSV(t, "name,management_address,addresses,address_authority\nr1,192.0.2.1,192.0.2.9,client\nr2,192.0.2.2,,\n", `defaults.address-authority = "daemon"`)
	if err != nil {
		t.Fatal(err)
	}
	if devices[0].AddressAuthority != "client" || devices[1].AddressAuthority != "daemon" || len(devices[0].Alternates()) != 1 {
		t.Fatalf("%+v %+v", devices[0], devices[1])
	}
}

// TestGroupsCell: a semicolon, a pipe, a comma, or a tab separates groups; a
// space is part of a name, and the spaces around a name are not. An address
// holds no space, so one still separates addresses.
func TestGroupsCell(t *testing.T) {
	for _, tc := range []struct {
		cell string
		want []string
	}{
		{"voice gateway", []string{"voice gateway"}},
		{"access; voice gateway |core,lab\tedge", []string{"access", "voice gateway", "core", "lab", "edge"}},
		{"access;;access ; ", []string{"access"}},
		{" ", []string{}},
	} {
		devices, err := loadCSV(t, "name,management_address,groups,addresses\nr1,192.0.2.1,\""+tc.cell+"\",192.0.2.2 192.0.2.3\n")
		if err != nil || len(devices) != 1 {
			t.Errorf("%q: %v, %d devices", tc.cell, err, len(devices))
			continue
		}
		if d := devices[0]; !slices.Equal(d.Groups, tc.want) || len(d.Addresses) != 3 {
			t.Errorf("%q: groups %q, %d addresses, want %q and 3", tc.cell, d.Groups, len(d.Addresses), tc.want)
		}
	}
}

func TestV0100AlternatesAndAuthorityRefusals(t *testing.T) {
	for _, tc := range []struct{ name, csv, code string }{
		{"alternates without management", "name,addresses\nr1,10.0.0.2\n", "inventory_alternate_without_management"},
		{"bad alternate", "name,management_address,addresses\nr1,10.0.0.1,not-an-ip\n", "inventory_alternate_address_invalid"},
		{"bad authority", "name,address_authority\nr1,bogus\n", "inventory_address_authority_invalid"},
	} {
		_, err := loadCSV(t, tc.csv)
		if errorcodes.Of(err) != tc.code {
			t.Errorf("%s: code=%q err=%v, want %s", tc.name, errorcodes.Of(err), err, tc.code)
		}
	}
	// A bad source default is refused the same way.
	if _, err := loadCSV(t, "name\nr1\n", `defaults.address-authority = "bogus"`); errorcodes.Of(err) != "inventory_address_authority_invalid" {
		t.Errorf("bad default: %v", err)
	}
}

// TestV0100DuplicateRowsCompareAuthorityAndAlternates: two rows for one device
// that differ only in authority or alternates are an inventory_conflict;
// identical rows coalesce as before.
func TestV0100DuplicateRowsCompareAuthorityAndAlternates(t *testing.T) {
	for _, tc := range []struct{ name, rows, code string }{
		{"same", "r1,10.0.0.1,10.0.0.2,client\nr1,10.0.0.1,10.0.0.2,client\n", ""},
		{"authority differs", "r1,10.0.0.1,10.0.0.2,client\nr1,10.0.0.1,10.0.0.2,daemon\n", "inventory_conflict"},
		{"alternates differ", "r1,10.0.0.1,10.0.0.2,client\nr1,10.0.0.1,10.0.0.3,client\n", "inventory_conflict"},
	} {
		devices, err := loadCSV(t, "name,management_address,addresses,address_authority\n"+tc.rows)
		if errorcodes.Of(err) != tc.code {
			t.Errorf("%s: code=%q err=%v, want %q", tc.name, errorcodes.Of(err), err, tc.code)
		}
		if tc.code == "" && len(devices) != 1 {
			t.Errorf("%s: devices=%d, want 1", tc.name, len(devices))
		}
	}
}

// TestDuplicateRowsAgreeOnEveryField: two rows for one device become one
// only when they agree on every field the device keeps; a row that differs
// from the other in one field alone (a set field against a blank one
// included) is an inventory_conflict.
func TestDuplicateRowsAgreeOnEveryField(t *testing.T) {
	const header = "name,management_address,name_transform,transport,session_cap,risk_tier,deployment_ring,topology_domain,owner\n"
	const row = "router1,10.0.0.1,lower,native,4,high,canary,east,team-a\n"
	keys := []string{`mappings.attributes.owner = "owner"`, "[name-transform.lower]\noperations = [{op = \"lowercase\"}]"}
	for _, tc := range []struct{ name, second string }{
		{"session_cap differs", "router1,10.0.0.1,lower,native,8,high,canary,east,team-a\n"},
		{"session_cap against a blank one", "router1,10.0.0.1,lower,native,,high,canary,east,team-a\n"},
		{"name differs, canonical name the same", "Router1,10.0.0.1,lower,native,4,high,canary,east,team-a\n"},
		{"name_transform differs", "router1,10.0.0.1,default,native,4,high,canary,east,team-a\n"},
		{"transport named against the mode default", "router1,10.0.0.1,lower,,4,high,canary,east,team-a\n"},
		{"risk_tier differs", "router1,10.0.0.1,lower,native,4,low,canary,east,team-a\n"},
		{"deployment_ring differs", "router1,10.0.0.1,lower,native,4,high,general,east,team-a\n"},
		{"topology_domain differs", "router1,10.0.0.1,lower,native,4,high,canary,west,team-a\n"},
		{"an attribute differs", "router1,10.0.0.1,lower,native,4,high,canary,east,team-b\n"},
		{"an attribute against a blank one", "router1,10.0.0.1,lower,native,4,high,canary,east,\n"},
	} {
		devices, err := loadCSV(t, header+row+tc.second, keys...)
		if errorcodes.Of(err) != "inventory_conflict" {
			t.Errorf("%s: code=%q err=%v devices=%d, want inventory_conflict", tc.name, errorcodes.Of(err), err, len(devices))
			continue
		}
		if msg := err.Error(); !strings.Contains(msg, "inv.csv:2") || !strings.Contains(msg, "inv.csv:3") {
			t.Errorf("%s: the message does not name both lines: %s", tc.name, msg)
		}
	}
	devices, err := loadCSV(t, header+row+row, keys...)
	if err != nil || len(devices) != 1 {
		t.Fatalf("identical rows: err=%v devices=%d, want one device", err, len(devices))
	}
	if d := devices[0]; d.SessionCap == nil || *d.SessionCap != 4 || d.Attributes["owner"] != "team-a" || d.CanonicalName != "router1" {
		t.Fatalf("identical rows: %+v", d)
	}
}

// TestDigestAndRowsComeFromOneRead: the source's digest is the digest of
// the bytes its devices were parsed from, even when the path names other
// content once the file has been opened. The path is a symlink to a FIFO;
// once the loader has opened it, the symlink is moved to a regular file and
// only then is the FIFO's content written, so a second open of the path
// would read the other file.
func TestDigestAndRowsComeFromOneRead(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "first.fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	first := "name\nrouter1\n"
	later := filepath.Join(dir, "later.csv")
	if err := os.WriteFile(later, []byte("name\nswitch1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "inv.csv")
	if err := os.Symlink(fifo, path); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		f, err := os.OpenFile(fifo, os.O_WRONLY, 0) // returns once a reader has opened the FIFO
		if err != nil {
			done <- err
			return
		}
		moved := filepath.Join(dir, "inv.csv.new")
		if err = os.Symlink(later, moved); err == nil {
			err = os.Rename(moved, path)
		}
		if _, werr := f.WriteString(first); err == nil {
			err = werr
		}
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		done <- err
	}()
	cfgPath := filepath.Join(dir, "karvi.toml")
	toml := "[[inventory-source]]\nname = \"t\"\ntype = \"csv\"\npath = \"" + path + "\"\nrequired = true\n"
	if err := os.WriteFile(cfgPath, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: []string{cfgPath}, HomeDir: dir, SkipAuto: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	devices, prov, loadErr := Loader{Config: cfg, Home: dir}.Load(context.Background())
	// A writer still waiting for its reader (a load that failed before it
	// opened the file) is released by one that opens without blocking.
	release, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	_ = release.Close()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	sum := sha256.Sum256([]byte(first))
	if len(prov.Sources) != 1 || prov.Sources[0].Digest != hex.EncodeToString(sum[:]) {
		t.Fatalf("digest %+v, want the first content's %x", prov.Sources, sum)
	}
	if len(devices) != 1 || devices[0].Name != "router1" {
		t.Fatalf("devices %+v, want router1 alone, from the bytes the digest covers", devices)
	}
}

// TestPlatformNamesNormalise: a
// row's platform and a source's defaults.platform are trimmed and lowercased
// on loading, so the record's platform is the one spelling every check
// compares.
func TestPlatformNamesNormalise(t *testing.T) {
	devices, err := loadCSV(t,
		"name,management_address,platform\n"+
			"a,192.0.2.1, Cisco_IOS \n"+
			"b,192.0.2.2,\n"+
			"c,192.0.2.3,cisco_iosxe\n",
		`defaults.platform = " Juniper_JUNOS "`)
	if err != nil {
		t.Fatal(err)
	}
	if devices[0].Platform != "cisco_ios" || devices[1].Platform != "juniper_junos" || devices[2].Platform != "cisco_ios" {
		t.Fatalf("platforms %q, %q, %q", devices[0].Platform, devices[1].Platform, devices[2].Platform)
	}
	if devices, err = loadCSV(t, "name,management_address,platform\na,192.0.2.1,\n", `defaults.platform = "Cisco_IOSXR"`); err != nil || devices[0].Platform != "cisco_xr" {
		t.Fatalf("a source default by spelling: %v, %v", devices, err)
	}
}

// TestPlatformNotSetStaysBlank: a row
// without a platform and without a source default loads blank (not set), a
// source default sets it, and a row's own value beats the default.
func TestPlatformNotSetStaysBlank(t *testing.T) {
	devices, err := loadCSV(t, "name,management_address,platform\nr1,192.0.2.1,\nr2,192.0.2.2,cisco_ios\n")
	if err != nil {
		t.Fatal(err)
	}
	if devices[0].Platform != "" || devices[1].Platform != "cisco_ios" {
		t.Fatalf("platforms %q, %q", devices[0].Platform, devices[1].Platform)
	}
	devices, err = loadCSV(t, "name,management_address,platform\nr1,192.0.2.1,\nr2,192.0.2.2,cisco_ios\n", `defaults.platform = "Generic"`)
	if err != nil {
		t.Fatal(err)
	}
	if devices[0].Platform != "generic" || devices[1].Platform != "cisco_ios" {
		t.Fatalf("with a default: %q, %q", devices[0].Platform, devices[1].Platform)
	}
}

// TestMappedHeaderWins: a field reads the first header of its mapping that
// the file has, also beside a column of the field's own name; with none of
// them in the file, or no mapping, it reads its own name's column.
func TestMappedHeaderWins(t *testing.T) {
	const body = "id,hid,name,fqdn,management_address,platform,model,alternate_ips,spare\n" +
		"1,h1,r1,r1.example.net,192.0.2.1,cisco_ios,linux,192.0.2.2,192.0.2.3\n"
	for _, tc := range []struct {
		name, mapping string
		want          [4]string // ID, name, platform, first alternate
	}{
		{"no mapping", "", [4]string{"1", "r1", "cisco_ios", "192.0.2.2"}},
		{"name", `mappings.name = "fqdn"`, [4]string{"1", "r1.example.net", "cisco_ios", "192.0.2.2"}},
		{"another case", `mappings.name = "FQDN"`, [4]string{"1", "r1.example.net", "cisco_ios", "192.0.2.2"}},
		{"id", `mappings.id = "hid"`, [4]string{"h1", "r1", "cisco_ios", "192.0.2.2"}},
		{"platform", `mappings.platform = ["model"]`, [4]string{"1", "r1", "linux", "192.0.2.2"}},
		{"a list, the first in the file", `mappings.name = ["hostname", "fqdn", "name"]`, [4]string{"1", "r1.example.net", "cisco_ios", "192.0.2.2"}},
		{"a list, the field's own first", `mappings.name = ["name", "fqdn"]`, [4]string{"1", "r1", "cisco_ios", "192.0.2.2"}},
		{"none in the file", `mappings.name = ["hostname", "host"]`, [4]string{"1", "r1", "cisco_ios", "192.0.2.2"}},
		{"beside a shipped alias", `mappings.addresses = "spare"`, [4]string{"1", "r1", "cisco_ios", "192.0.2.3"}},
	} {
		var keys []string
		if tc.mapping != "" {
			keys = append(keys, tc.mapping)
		}
		devices, err := loadCSV(t, body, keys...)
		if err != nil || len(devices) != 1 || len(devices[0].Addresses) == 0 {
			t.Errorf("%s: %v %+v", tc.name, err, devices)
			continue
		}
		d := devices[0]
		if got := [4]string{d.ID, d.Name, d.Platform, d.Addresses[len(d.Addresses)-1].Address.String()}; got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	// A field's own name goes before its shipped alias.
	devices, err := loadCSV(t, "name,management_address,alternate_ips,addresses\nr1,192.0.2.1,192.0.2.2,192.0.2.3\n")
	if err != nil || devices[0].Addresses[len(devices[0].Addresses)-1].Address.String() != "192.0.2.3" {
		t.Errorf("its own name beside a shipped alias: %v %+v", err, devices)
	}
	// An attribute: its mapped header, else its own name's.
	for header, want := range map[string]string{"attributes.role,function": "edge", "attributes.role,spare": "core"} {
		devices, err := loadCSV(t, "name,"+header+"\nr1,core,edge\n", `mappings.attributes.role = ["function"]`)
		if err != nil || devices[0].Attributes["role"] != want {
			t.Errorf("an attribute under %s: %v %+v, want %s", header, err, devices, want)
		}
	}
}

// TestDelimiter: a source's delimiter splits its rows, and a comma is then text.
func TestDelimiter(t *testing.T) {
	devices, err := loadCSV(t, "name;site\nr1;Austin, TX\n", `delimiter = ";"`)
	if err != nil || len(devices) != 1 || devices[0].Site != "Austin, TX" {
		t.Errorf("%v %+v", err, devices)
	}
}

// TestAttributeColumnNumbers: in a file with no header row, an attribute's
// mapping is a column number as any field's is, and a mandatory attribute has
// its column. A row without that column is skipped with a warning.
func TestAttributeColumnNumbers(t *testing.T) {
	keys := []string{`mode = "numeric"`, `mandatory-fields = ["name", "attributes.owner"]`, `mappings.name = 1`, `mappings.site = 3`, `mappings.attributes.owner = 4`, `mappings.attributes.rack = 2`}
	devices, warnings, err := loadCSVWarned(t, "r1,b12,nyc,team-a\nr2,b14,iad, team-b \nr3,b15,iad\n", keys...)
	if err != nil || len(devices) != 2 {
		t.Fatalf("%v %+v", err, devices)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "inv.csv: short CSV row at line 3") {
		t.Errorf("warnings: %q", warnings)
	}
	for i, want := range []map[string]string{{"owner": "team-a", "rack": "b12"}, {"owner": "team-b", "rack": "b14"}} {
		if got := devices[i].Attributes; got["owner"] != want["owner"] || got["rack"] != want["rack"] {
			t.Errorf("%s: %v, want %v", devices[i].Name, got, want)
		}
	}
}

// TestCredKeyRefColumn: credkeyref is a read
// inventory field, found under its own name without a mapping or under a
// mapped header, trimmed, kept as written (the comparison folds case, the
// device does not), and blank for a row that pins nothing.
func TestCredKeyRefColumn(t *testing.T) {
	devices, err := loadCSV(t, "name,management_address,credkeyref\nsw-nyc-01,10.1.2.3, NYC-Core \nsw-nyc-02,10.1.2.4,\n")
	if err != nil {
		t.Fatal(err)
	}
	if devices[0].CredKeyRef != "NYC-Core" || devices[1].CredKeyRef != "" {
		t.Fatalf("credkeyref %q, %q", devices[0].CredKeyRef, devices[1].CredKeyRef)
	}
	// A mapped header, and numeric mode with a column number.
	devices, err = loadCSV(t, "name,management_address,Cred Pin\nsw-nyc-01,10.1.2.3,nyc-core\n", `mappings.credkeyref = "Cred Pin"`)
	if err != nil || devices[0].CredKeyRef != "nyc-core" {
		t.Fatalf("mapped header: %v %+v", err, devices)
	}
	devices, err = loadCSV(t, "sw-nyc-01,10.1.2.3,nyc-core\n", `mode = "numeric"`, `mappings.name = 1`, `mappings.management_address = 2`, `mappings.credkeyref = 3`)
	if err != nil || devices[0].CredKeyRef != "nyc-core" {
		t.Fatalf("numeric mode: %v %+v", err, devices)
	}
}

// TestCredKeyRefLeavesAnUnpinnedDeviceUnchanged:
// a blank credkeyref is not encoded on the device, and a set one is.
func TestCredKeyRefLeavesAnUnpinnedDeviceUnchanged(t *testing.T) {
	blank, err := loadCSV(t, "name,management_address,credkeyref\nr1,192.0.2.1,\n")
	if err != nil {
		t.Fatal(err)
	}
	pinned, err := loadCSV(t, "name,management_address,credkeyref\nr1,192.0.2.1,lab\n")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(blank[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "credkeyref") {
		t.Fatalf("a blank pin is encoded: %s", encoded)
	}
	if encoded, _ = json.Marshal(pinned[0]); !strings.Contains(string(encoded), `"credkeyref":"lab"`) {
		t.Fatalf("a pin is not encoded: %s", encoded)
	}
}

// TestCredKeyRefInvalid: a value that is not a legal key
// (matching.CheckKey, the credential CSV's own rule for credkey) fails the
// load with inventory_credkeyref_invalid, naming the file, the line, and
// the column, and never the cell.
func TestCredKeyRefInvalid(t *testing.T) {
	for _, cell := range []string{"nyc-*", "lab?", "[ab]", `a\b`, "!lab"} {
		_, err := loadCSV(t, "name,management_address,credkeyref\nr1,192.0.2.1,ok\nr2,192.0.2.2,"+cell+"\n")
		if errorcodes.Of(err) != "inventory_credkeyref_invalid" {
			t.Errorf("%q: code=%q err=%v", cell, errorcodes.Of(err), err)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "inv.csv:3:") || !strings.Contains(msg, "column credkeyref") {
			t.Errorf("%q: the message does not name the file, the line, and the column: %s", cell, msg)
		}
		if strings.Contains(msg, cell) {
			t.Errorf("%q: the message quotes the cell: %s", cell, msg)
		}
	}
}

// TestCredKeyRefDuplicateRows: two rows for one device coalesce when their
// pins are one key (keys compare without regard to case) and
// conflict when they differ, a pin against no pin included.
func TestCredKeyRefDuplicateRows(t *testing.T) {
	for _, tc := range []struct{ name, rows, code string }{
		{"same key, case differs", "r1,10.0.0.1,Lab\nr1,10.0.0.1,lab\n", ""},
		{"keys differ", "r1,10.0.0.1,lab\nr1,10.0.0.1,core\n", "inventory_conflict"},
		{"a pin and no pin", "r1,10.0.0.1,lab\nr1,10.0.0.1,\n", "inventory_conflict"},
	} {
		devices, err := loadCSV(t, "name,management_address,credkeyref\n"+tc.rows)
		if errorcodes.Of(err) != tc.code {
			t.Errorf("%s: code=%q err=%v, want %q", tc.name, errorcodes.Of(err), err, tc.code)
		}
		if tc.code == "" && len(devices) != 1 {
			t.Errorf("%s: devices=%d, want 1", tc.name, len(devices))
		}
	}
}

// TestSecretColumnRefused: an inventory file with a header that names a
// secret, mapped or
// not, fails the load with inventory_secret_column. The message names the
// source, the file, the column's number, and the word, and never the
// header's text or a cell.
func TestSecretColumnRefused(t *testing.T) {
	for _, tc := range []struct{ name, csv, column, word string }{
		{"an unmapped password column", "name,management_address,password\nr1,192.0.2.1,Hunter2-cell\n", "column 3", `"password"`},
		{"a suffix, hyphen spelling, any case", "name,Enable-Password,site\nr1,Hunter2-cell,nyc\n", "column 2", `"password"`},
		{"a token", "name,site,api_token\nr1,nyc,Hunter2-cell\n", "column 3", `"token"`},
		{"a private key", "ssh_private_key,name\nHunter2-cell,r1\n", "column 1", `"private_key"`},
		// No header row: the first device row is read as the header, and a
		// password that ends with a listed word must not be printed.
		{"no header row", "r1,192.0.2.1,admin,TopSecret\nr2,192.0.2.2,admin,TopSecret\n", "column 4", `"secret"`},
	} {
		_, err := loadCSV(t, tc.csv)
		if errorcodes.Of(err) != "inventory_secret_column" {
			t.Errorf("%s: code=%q err=%v", tc.name, errorcodes.Of(err), err)
			continue
		}
		msg := err.Error()
		for _, want := range []string{"inventory source t", "inv.csv", tc.column, tc.word, "credential CSV"} {
			if !strings.Contains(msg, want) {
				t.Errorf("%s: the message lacks %q: %s", tc.name, want, msg)
			}
		}
		for _, never := range []string{"Hunter2-cell", "TopSecret", "Enable-Password", "api_token"} {
			if strings.Contains(msg, never) {
				t.Errorf("%s: the message quotes %q: %s", tc.name, never, msg)
			}
		}
	}
	// A mapped header is refused like any other: mapping a secret column to
	// an innocent field does not make the file acceptable.
	if _, err := loadCSV(t, "name,password\nr1,nyc\n", `mappings.site = "password"`); errorcodes.Of(err) != "inventory_secret_column" {
		t.Errorf("a mapped secret header: %v", err)
	}
	// Names that hold a listed word elsewhere than at the end, and the pin
	// column, load.
	devices, err := loadCSV(t, "name,token_ring,password_age,credkeyref\nr1,yes,30,lab\n")
	if err != nil || len(devices) != 1 || devices[0].CredKeyRef != "lab" {
		t.Errorf("innocent headers: %v %+v", err, devices)
	}
	// Numeric mode has no headers to check; a first row that looks like
	// one is data.
	if _, err := loadCSV(t, "r1,192.0.2.1,password\n", `mode = "numeric"`, `mappings.name = 1`, `mappings.management_address = 2`); err != nil {
		t.Errorf("numeric mode: %v", err)
	}
}

// TestLoaderFiles: the --inventory files are the whole inventory, the
// configured sources unread (a required source matching nothing is not an
// error beside them); each is a source named as typed, its ~ resolved from
// the operator's home and its path recorded resolved; a file reached twice,
// by name and by a glob, is read once, under the first value, with no
// coalesce warning.
func TestLoaderFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "inv"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"a.csv": "name,management_address\nbox01,127.0.0.1\n", "b.csv": "name,management_address\npod01,127.0.0.1\n"} {
		if err := os.WriteFile(filepath.Join(dir, "inv", name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(cfgPath, []byte("[[inventory-source]]\nname = \"site\"\ntype = \"csv\"\npath = \""+filepath.Join(dir, "absent.csv")+"\"\nrequired = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: []string{cfgPath}, HomeDir: dir, SkipAuto: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	devices, prov, err := Loader{Config: cfg, Home: dir, Files: []string{"~/inv/a.csv", filepath.Join(dir, "inv", "*.csv")}, Warn: func(s string) { warnings = append(warnings, s) }}.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, d := range devices {
		got = append(got, d.Name+" "+d.Source.Name+" "+d.Source.Path)
	}
	want := []string{
		"box01 ~/inv/a.csv " + filepath.Join(dir, "inv", "a.csv"),
		"pod01 " + filepath.Join(dir, "inv", "*.csv") + " " + filepath.Join(dir, "inv", "b.csv"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("devices\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(prov.Sources) != 2 || len(warnings) != 0 {
		t.Fatalf("provenance %+v, warnings %q: want two sources, no warning", prov.Sources, warnings)
	}
	if _, _, err := (Loader{Config: cfg, Home: dir}).Load(context.Background()); errorcodes.Of(err) != "inventory_missing" {
		t.Fatalf("without files the configured source is read: %v, want inventory_missing", err)
	}
}

// loadFiles writes files into a new folder and loads the configuration
// toml, each DIR in it naming that folder. It returns the devices, the
// warnings, the folder, and the error.
func loadFiles(t *testing.T, files map[string]string, toml string) ([]inventory.Device, []string, string, error) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath := filepath.Join(dir, "karvi.toml")
	if err := os.WriteFile(cfgPath, []byte(strings.ReplaceAll(toml, "DIR", dir)), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{ExplicitRoots: []string{cfgPath}, HomeDir: dir, SkipAuto: true, Environment: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	devices, _, err := Loader{Config: cfg, Home: dir, Warn: func(s string) { warnings = append(warnings, s) }}.Load(context.Background())
	return devices, warnings, dir, err
}

// source is one [[inventory-source]] table of file in DIR, with keys added.
func source(name, file string, keys ...string) string {
	return "[[inventory-source]]\nname = \"" + name + "\"\ntype = \"csv\"\npath = \"DIR/" + file + "\"\nrequired = true\n" + strings.Join(keys, "\n") + "\n"
}

// twoTransforms are the name transforms the tenant sources apply.
const twoTransforms = "[name-transform.a]\noperations = [{op = \"add-suffix\", suffix = \".example.net\"}]\n[name-transform.b]\noperations = [{op = \"add-suffix\", suffix = \".example.com\"}]\n"

// TestAMisreadNameIsRefused: one device whose full name OpenSSH would misread
// (hostkey.CheckName) refuses the whole load, host_key_identity_invalid and
// exit 5, the message naming the CSV's file and line, or the bundle's file
// and device. The name after the transform is judged, whatever the port, and
// any other name loads.
func TestAMisreadNameIsRefused(t *testing.T) {
	// load loads a device so named beside router1, from a CSV and a bundle.
	load := func(name string, keys ...string) map[string]error {
		text, err := json.Marshal(name)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]error{}
		for file, body := range map[string]string{
			"a.csv":       "id,name,management_address,port\n1,router1,192.0.2.1,\n2,\"" + strings.ReplaceAll(name, `"`, `""`) + "\",192.0.2.2,2222\n",
			"bundle.json": oneDevice(`{"id":"1","name":"router1","management_addresses":[{"address":"192.0.2.1"}]},{"id":"2","name":` + string(text) + `,"management_addresses":[{"address":"192.0.2.2"}]}`),
		} {
			toml := source("a", file, keys...)
			if file == "bundle.json" {
				toml = bundleSource(keys...)
			}
			devices, _, dir, err := loadFiles(t, map[string]string{file: body}, toml)
			if err == nil && len(devices) != 2 {
				t.Errorf("%s, %q: %d devices", file, name, len(devices))
			}
			if err != nil {
				if exit := errorcodes.ExitFor(err, 0); exit != exitcode.ExitInventoryError {
					t.Errorf("%s, %q: exit %d", file, name, exit)
				}
				got[file] = errors.New(strings.ReplaceAll(err.Error(), dir, "DIR"))
			}
		}
		return got
	}
	swap := func(from, to string) []string {
		return []string{`name-transform = "a"`, "[name-transform.a]\noperations = [{op = \"replace-chars\", pairs = [{from = \"" + from + "\", to = \"" + to + "\"}]}]"}
	}
	for _, tc := range []struct {
		name, full string
		keys       []string
	}{
		{"rtr 1", "rtr 1", nil}, {"rtr\u00a01", "rtr\u00a01", nil}, {"rtr,1", "rtr,1", nil}, {"rtr*1", "rtr*1", nil}, {"rtr?1", "rtr?1", nil}, {"rtr!1", "rtr!1", nil},
		{"rtr[1", "rtr[1", nil}, {"rtr]1", "rtr]1", nil}, {`rtr\1`, `rtr\1`, nil}, {"@rtr1", "@rtr1", nil}, {"#rtr1", "#rtr1", nil}, {"|rtr1", "|rtr1", nil}, {"[rtr1]:2222", "[rtr1]:2222", nil},
		{"rtr-1", "rtr 1", swap("-", " ")},
	} {
		got := load(tc.name, tc.keys...)
		refusal := fmt.Sprintf("host_key_identity_invalid: device name %q would be misread by OpenSSH", tc.full)
		for file, want := range map[string]string{"a.csv": "DIR/a.csv:3: " + refusal, "bundle.json": fmt.Sprintf("DIR/bundle.json: device %q: %s", tc.name, refusal)} {
			if err := got[file]; err == nil || err.Error() != want {
				t.Errorf("%s: %v, want %s", file, err, want)
			}
		}
	}
	for _, name := range []string{"rtr_1", "rtr/1", "rtr:1", "rtr@1", "rtr#1", "rtr|1", `rtr"1`, "rtr%1", "rtr\u00e91", "2001:db8::1", "192.0.2.2", "rtr1.example.net"} {
		if got := load(name); len(got) != 0 {
			t.Errorf("%q: %v", name, got)
		}
	}
	if got := load("rtr 1", swap(" ", "-")...); len(got) != 0 {
		t.Errorf("a transform that takes the space out: %v", got)
	}
}

// TestFullNameNamesOneDevice: two devices whose full names are the same,
// case ignored, and whose IDs differ are refused at load,
// inventory_name_conflict, across sources and within one; the message
// names the full name, then each device's ID and row stacked. Rows of one
// ID still merge when they agree, and two devices of one name as written
// under different transforms load.
func TestFullNameNamesOneDevice(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		toml  string
		want  string
	}{
		{"an id column in two sources",
			map[string]string{"a.csv": "id,name,management_address\na-101,router1,192.0.2.11\n", "b.csv": "id,name,management_address\nb-202,router1,192.0.2.22\n"},
			source("custA", "a.csv") + source("custB", "b.csv"),
			"full name router1 on two devices\n  id a-101  DIR/a.csv:2\n  id b-202  DIR/b.csv:2"},
		{"an id column, two sites in one source",
			map[string]string{"one.csv": "id,name,management_address,site\n101,router1,192.0.2.11,austin\n202,router1,192.0.2.22,dallas\n"},
			source("all", "one.csv"),
			"full name router1 on two devices\n  id 101  DIR/one.csv:2\n  id 202  DIR/one.csv:3"},
		{"a transform gives another row's full name",
			map[string]string{"a.csv": "id,name,management_address\na-101,router1,192.0.2.11\n", "b.csv": "name,management_address\nrouter1.example.net,192.0.2.22\n"},
			source("tenant-a", "a.csv", `name-transform = "a"`) + source("fqdn", "b.csv") + twoTransforms,
			"full name router1.example.net on two devices\n  id a-101                     DIR/a.csv:2\n  id name:router1.example.net  DIR/b.csv:2"},
		{"the same name in another case",
			map[string]string{"a.csv": "id,name,management_address\na-101,Router1,192.0.2.11\n", "b.csv": "id,name,management_address\nb-202,router1,192.0.2.22\n"},
			source("custA", "a.csv") + source("custB", "b.csv"),
			"full name Router1 on two devices\n  id a-101  DIR/a.csv:2\n  id b-202  DIR/b.csv:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			devices, _, dir, err := loadFiles(t, tc.files, tc.toml)
			want := strings.ReplaceAll(tc.want, "DIR", dir)
			if errorcodes.Of(err) != "inventory_name_conflict" || !strings.HasSuffix(err.Error(), want) {
				t.Fatalf("devices=%d err=%v, want inventory_name_conflict ending %q", len(devices), err, want)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		toml  string
		want  []string // each device's ID and full name
		warns int
	}{
		{"identical rows in two sources merge",
			map[string]string{"a.csv": "name,management_address\nrouter1,192.0.2.11\n", "b.csv": "name,management_address\nrouter1,192.0.2.11\n"},
			source("a", "a.csv") + source("b", "b.csv"),
			[]string{"name:router1 router1"}, 1},
		{"identical rows of one id merge",
			map[string]string{"a.csv": "id,name,management_address\na-101,router1,192.0.2.11\na-101,router1,192.0.2.11\n"},
			source("a", "a.csv"),
			[]string{"a-101 router1"}, 1},
		{"one name, two transforms",
			map[string]string{"a.csv": "name,management_address\nrouter1,192.0.2.11\n", "b.csv": "name,management_address\nrouter1,192.0.2.22\n"},
			source("tenant-a", "a.csv", `name-transform = "a"`) + source("tenant-b", "b.csv", `name-transform = "b"`) + twoTransforms,
			[]string{"name:router1.example.net router1.example.net", "name:router1.example.com router1.example.com"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			devices, warnings, _, err := loadFiles(t, tc.files, tc.toml)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, d := range devices {
				got = append(got, d.ID+" "+d.CanonicalName)
			}
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") || len(warnings) != tc.warns {
				t.Fatalf("devices %q warnings %q, want %q and %d warnings", got, warnings, tc.want, tc.warns)
			}
		})
	}
}

// TestIDsCompareWithCaseIgnored: two rows whose IDs differ only in case
// name one device, as a typed ID matches both: rows that agree but for the
// ID's case, or that differ more, are an inventory_conflict naming both
// lines, never two devices or one merged device.
func TestIDsCompareWithCaseIgnored(t *testing.T) {
	for _, tc := range []struct{ name, rows string }{
		{"only the ID's case differs", "A-1,router1,192.0.2.11\na-1,router1,192.0.2.11\n"},
		{"the names differ too", "A-1,router1,192.0.2.11\na-1,core9,192.0.2.22\n"},
	} {
		devices, err := loadCSV(t, "id,name,management_address\n"+tc.rows)
		if errorcodes.Of(err) != "inventory_conflict" || !strings.Contains(err.Error(), "inv.csv:2") || !strings.Contains(err.Error(), "inv.csv:3") {
			t.Errorf("%s: devices=%d err=%v, want inventory_conflict naming both lines", tc.name, len(devices), err)
		}
	}
}

// transformB adds .example.com to a source's names.
const transformB = "[name-transform.b]\noperations = [{op = \"add-suffix\", suffix = \".example.com\"}]\n"

// TestIDIsNoOtherDevicesName: a device whose ID is another device's name as
// written or full name, case ignored, is refused at load,
// inventory_name_conflict, in one source or across sources, whichever is
// read first; the message names the ID, then the ID's device and the other
// device, each ID and row stacked. A device whose ID is its own name or full
// name loads, and identical rows still merge and count once.
func TestIDIsNoOtherDevicesName(t *testing.T) {
	// router1 in a and in b, edge1 in a: no word named edge1's ID's device alone.
	shared := map[string]string{
		"a.csv": "id,name,management_address\nedge1,router1,192.0.2.11\nw1,edge1,192.0.2.12\n",
		"b.csv": "name,management_address\nrouter1,192.0.2.22\n",
	}
	sharedToml := source("a", "a.csv") + source("b", "b.csv", `name-transform = "b"`) + transformB
	split := map[string]string{
		"x.csv": "id,name,management_address\nedge1,router1,192.0.2.11\n",
		"w.csv": "id,name,management_address\nw1,edge1,192.0.2.12\n",
	}
	const splitWant = "edge1: id of first device, name of second\n  id edge1  DIR/x.csv:2\n  id w1     DIR/w.csv:2"
	for _, tc := range []struct {
		name  string
		files map[string]string
		toml  string
		want  string
	}{
		{"an ID is another device's name", shared, sharedToml,
			"edge1: id of first device, name of second\n  id edge1  DIR/a.csv:2\n  id w1     DIR/a.csv:3"},
		{"an ID is another device's full name",
			map[string]string{"a.csv": "id,name,management_address\nrouter1.example.com,core9,192.0.2.11\n", "b.csv": "name,management_address\nrouter1,192.0.2.22\n"},
			sharedToml,
			"router1.example.com: id of first device, name of second\n  id router1.example.com       DIR/a.csv:2\n  id name:router1.example.com  DIR/b.csv:2"},
		{"the name in another case",
			map[string]string{"a.csv": "id,name,management_address\nEDGE1,router1,192.0.2.11\nw1,edge1,192.0.2.12\n"},
			source("a", "a.csv"),
			"EDGE1: id of first device, name of second\n  id EDGE1  DIR/a.csv:2\n  id w1     DIR/a.csv:3"},
		{"the ID's device read first", split, source("x", "x.csv") + source("w", "w.csv"), splitWant},
		{"the name's device read first", split, source("w", "w.csv") + source("x", "x.csv"), splitWant},
		{"a name two devices hold, the ID's device one of them",
			map[string]string{"a.csv": "id,name,management_address\nrouter1,router1,192.0.2.11\n", "b.csv": "name,management_address\nrouter1,192.0.2.22\n"},
			sharedToml,
			"router1: id of first device, name of second\n  id router1                   DIR/a.csv:2\n  id name:router1.example.com  DIR/b.csv:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			devices, _, dir, err := loadFiles(t, tc.files, tc.toml)
			want := strings.ReplaceAll(tc.want, "DIR", dir)
			if errorcodes.Of(err) != "inventory_name_conflict" || !strings.HasSuffix(err.Error(), want) {
				t.Fatalf("devices=%d err=%v, want inventory_name_conflict ending %q", len(devices), err, want)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		toml  string
		want  []string // each device's ID and full name
		warns int
	}{
		{"an ID that is its own name or its own full name",
			map[string]string{"a.csv": "id,name,management_address\nrouter1,router1,192.0.2.11\n", "b.csv": "id,name,management_address\nrouter2.example.com,router2,192.0.2.22\n"},
			source("a", "a.csv") + source("b", "b.csv", `name-transform = "b"`) + transformB,
			[]string{"router1 router1", "router2.example.com router2.example.com"}, 0},
		{"identical rows of an ID that is its own name, in two sources",
			map[string]string{"a.csv": "id,name,management_address\nrouter1,router1,192.0.2.11\n", "b.csv": "id,name,management_address\nrouter1,router1,192.0.2.11\n"},
			source("a", "a.csv") + source("b", "b.csv"),
			[]string{"router1 router1"}, 1},
		{"a shared name, no ID another device's name",
			map[string]string{"a.csv": "id,name,management_address\ne-1,router1,192.0.2.11\nw1,edge1,192.0.2.12\n", "b.csv": shared["b.csv"]},
			sharedToml,
			[]string{"e-1 router1", "w1 edge1", "name:router1.example.com router1.example.com"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			devices, warnings, _, err := loadFiles(t, tc.files, tc.toml)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, d := range devices {
				got = append(got, d.ID+" "+d.CanonicalName)
			}
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") || len(warnings) != tc.warns {
				t.Fatalf("devices %q warnings %q, want %q and %d warnings", got, warnings, tc.want, tc.warns)
			}
		})
	}
}

// TestNamesAndIDsFoldAsTheMatcher: the loader compares full names and IDs
// under the matcher's case folding (matching.FoldKey), not lower case. The
// long s folds to s but is its own lower case: full names "ſw1" and "sw1"
// are one full name, inventory_name_conflict; IDs "ſ-1" and "s-1" are one
// ID, inventory_conflict; an ID "ſw1" is the name "sw1", the IDs padded by
// characters, not bytes. The dotted capital I is "i" in lower case but
// folds to nothing else: "İrtr1" and "irtr1" are two devices.
func TestNamesAndIDsFoldAsTheMatcher(t *testing.T) {
	longS, dottedI := string(rune(0x17f)), string(rune(0x130))
	if longS != "\xc5\xbf" || dottedI != "\xc4\xb0" || strings.ToLower(longS) == "s" || strings.ToLower(dottedI) != "i" {
		t.Fatalf("premise: % x and % x, lower case %q and %q", longS, dottedI, strings.ToLower(longS), strings.ToLower(dottedI))
	}
	for _, tc := range []struct {
		name, rows, code string
		want             []string // in the message
	}{
		{"full names", "a-1," + longS + "w1,192.0.2.11\nb-2,sw1,192.0.2.12\n", "inventory_name_conflict",
			[]string{"full name " + longS + "w1 on two devices", "id a-1", "inv.csv:2", "id b-2", "inv.csv:3"}},
		{"IDs", longS + "-1,router1,192.0.2.11\ns-1,router2,192.0.2.12\n", "inventory_conflict",
			[]string{"inv.csv:2", "inv.csv:3"}},
		{"an ID and another device's name", longS + "w1,core9,192.0.2.11\nw2,sw1,192.0.2.12\n", "inventory_name_conflict",
			[]string{longS + "w1: id of first device, name of second", "id " + longS + "w1  /", "inv.csv:2", "id w2   /", "inv.csv:3"}},
	} {
		devices, err := loadCSV(t, "id,name,management_address\n"+tc.rows)
		if errorcodes.Of(err) != tc.code {
			t.Errorf("%s: devices=%d err=%v, want %s", tc.name, len(devices), err, tc.code)
			continue
		}
		for _, want := range tc.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the message lacks %q: %s", tc.name, want, err)
			}
		}
	}
	devices, err := loadCSV(t, "id,name,management_address\na-1,"+dottedI+"rtr1,192.0.2.11\nb-2,irtr1,192.0.2.12\n")
	if err != nil || len(devices) != 2 {
		t.Fatalf("%srtr1 and irtr1: devices=%d err=%v, want two devices", dottedI, len(devices), err)
	}
}
