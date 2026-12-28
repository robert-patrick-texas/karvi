// Package credcsv implements the credential CSV backend: a device-keyed
// credential file read with the shared tabular reader under the shared
// credential-file rules, whose rows are matched top to bottom, first match
// wins.
//
// The package owns little of its own. The file rules, the availability
// classes, and the read-once cache are credfile's; the parser is
// tabular.CSVReader; a row's selectors are compiled and matched by
// internal/matching. What is here is the load (every row checked once, at
// first use), the three credential_csv_* codes, the selected row's result
// with its env: references read, and its evidence.
//
// No message of this package quotes a cell but the name an env: cell gives,
// which its prefix marks as a variable's name. A misplaced delimiter can
// shift a password into any column, so an error names the backend, the file,
// the line, and the column, and never the text.
package credcsv

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/robert-patrick-texas/karvi/configschema"
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/credfile"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/envindirect"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/matching"
	"github.com/robert-patrick-texas/karvi/internal/secrets"
	"github.com/robert-patrick-texas/karvi/tabular"
)

// headerAliases are the headers a field answers to beside its own name and
// its hyphen spelling: device_name also reads the header name.
var headerAliases = map[string][]string{"device_name": {"name"}}

// Backend reads one credential CSV. The zero value is not usable; New
// builds one from a validated [credential-backend.NAME] table.
type Backend struct {
	Rules credfile.Rules
	Path  string

	// The reader keys. ReadMode is the configuration's mode
	// (header or numeric; Mode is the interface's backend mode). Aliases
	// serves header mode, Columns (one-based) numeric mode.
	ReadMode             string
	Delimiter            rune
	Aliases              map[string][]string
	Columns              map[string]int
	Mandatory            []string
	MaxPhysicalLineBytes int

	cache credfile.Cache[*table]
}

// New builds the backend from its configuration table, which configload
// has validated (validateCredentialCSV): the types asserted here are the
// ones validation admits, and anything else is skipped rather than
// reported, since a table that failed validation never reaches a resolver.
func New(rules credfile.Rules, d map[string]any, maxPhysicalLineBytes int) *Backend {
	b := &Backend{Rules: rules, ReadMode: "header", Delimiter: ',', Aliases: map[string][]string{}, Columns: map[string]int{}, Mandatory: []string{"username"}, MaxPhysicalLineBytes: maxPhysicalLineBytes}
	b.Path, _ = d["path"].(string)
	if mode, _ := d["mode"].(string); mode != "" {
		b.ReadMode = mode
	}
	if s, _ := d["delimiter"].(string); s != "" {
		b.Delimiter = []rune(s)[0]
	}
	for _, field := range configschema.CredentialCSVFields() {
		// The field's own name comes first, then the mapped headers, then the
		// shipped aliases: a file that holds both a mapped header and the
		// field's own name reads the field's own column
		// (docs/CREDENTIAL-CSV.md, section 3). An inventory file reads the
		// mapped one.
		var mapped []string
		switch x := d["mappings."+field].(type) {
		case string:
			mapped = []string{x}
		case []any:
			for _, e := range x {
				if s, ok := e.(string); ok {
					mapped = append(mapped, s)
				}
			}
		case int64:
			b.Columns[field] = int(x)
		}
		b.Aliases[field] = append(append([]string{field}, mapped...), headerAliases[field]...)
	}
	if list, ok := d["mandatory-fields"].([]any); ok && len(list) > 0 {
		b.Mandatory = nil
		for _, e := range list {
			if s, ok := e.(string); ok {
				b.Mandatory = append(b.Mandatory, s)
			}
		}
	}
	return b
}

func (b *Backend) Name() string                { return b.Rules.BackendName }
func (*Backend) Mode() credentials.BackendMode { return credentials.DeviceKeyed }

// table is a loaded file: the compiled selectors and the results, index for
// index, in file order.
type table struct {
	path    string // the canonical path, for evidence and messages
	matches []matching.Row
	rows    []row
}

// row is one data row's result. The secrets leave string form at load:
// a stray print of a row shows <redacted>. A result cell env:NAME is held as
// the variable's name, read when a device selects the row.
type row struct {
	line     int
	label    string // the row's credkey, or BACKEND:LINE for a blank cell
	username string // trimmed; blank means the operator's own name
	password *secrets.Value
	enable   *secrets.Value
	env      map[string]string // result column -> the variable an env: cell names
}

// resultColumns are the three result columns, in the order a selected row's
// fields are read.
var resultColumns = []string{"username", "password", "enable_password"}

// Load reads and checks the file, once, before any device is resolved; nil
// is a file that stands.
func (b *Backend) Load(ctx context.Context) *credentials.BackendResult {
	_, failed := b.load(ctx)
	return failed
}

// load reads and checks the whole file once per backend and caches the
// table or the classified failure. Every row is checked
// here, not when a device happens to reach it, so a bad row fails every run
// the same way whatever targets were named.
func (b *Backend) load(ctx context.Context) (*table, *credentials.BackendResult) {
	path, perr := b.Rules.ExpandPath(b.Path)
	return b.cache.Load(ctx,
		func() (*table, error) {
			if perr != nil {
				return nil, perr
			}
			return b.read(ctx, path)
		},
		func(err error) credentials.BackendResult {
			return b.Rules.Classify(path, err, "credential_csv_malformed")
		})
}

func (b *Backend) read(ctx context.Context, path string) (*table, error) {
	// Open first, then check what was opened; the descriptor
	// checked is the one the reader reads. The permission rules run before
	// a byte is parsed.
	f, canonical, err := b.Rules.Open(path)
	if err != nil {
		if credfile.IsUnavailable(err) {
			return nil, &credfile.UnavailableError{Err: err}
		}
		return nil, err
	}
	defer f.Close()
	// The reader's tabular_* codes are inventory's (category inventory,
	// exit 5). A credential file that fails to parse is a credential error,
	// so every reader failure is reported under credential_csv_malformed
	// with the reader's own reason kept.
	malformed := func(err error) error {
		if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		// The reason is the reader's text without its tabular_* code: one
		// message, one code, and a search for the code finds this cause.
		reason := errorcodes.Text(err)
		// The reader quotes a duplicated header. In a file with no header
		// row read under header mode the "header" is the first credential
		// row, and a row whose username and password are equal would put
		// the password in the message; this one reason is restated.
		if errorcodes.Of(err) == "tabular_header_duplicate" {
			remedy := "a file with no header row needs mode = \"numeric\""
			if b.Rules.Scope == credfile.ScopeOneOff {
				remedy = "the file needs a header row"
			}
			reason = "a header appears twice (" + remedy + ")"
		}
		return errorcodes.Errorf("credential_csv_malformed", "credential backend %s: %s: %s", b.Rules.BackendName, canonical, reason)
	}
	fields := configschema.CredentialCSVFields()
	// Trim is off so a secret keeps its spaces; the selector, key, and
	// username cells are trimmed below. A short row is an error: in a
	// first-match file a skipped row changes which row wins.
	it, err := (tabular.CSVReader{}).Read(ctx, f, tabular.Spec{Delimiter: b.Delimiter, Mode: b.ReadMode, CommentPrefix: '#', Requested: fields, Aliases: b.Aliases, Mandatory: b.Mandatory, NumericMappings: b.Columns, Trim: false, MaxPhysicalLineBytes: b.MaxPhysicalLineBytes, ShortRowPolicy: "error"})
	if err != nil {
		return nil, malformed(err)
	}
	t := &table{path: canonical}
	keys := map[string]int{} // folded key -> line
	for it.Next() {
		rec := it.Record()
		invalid := func(reason string) error {
			return errorcodes.Errorf("credential_csv_row_invalid", "credential backend %s: %s:%d: %s", b.Rules.BackendName, canonical, rec.Line, reason)
		}
		// CompileRow reads the six selector columns, trims them, and
		// refuses a row with no positive selector; its
		// error names the column and never the cell.
		match, err := matching.CompileRow(rec.Values)
		if err != nil {
			return nil, invalid(err.Error())
		}
		// A result cell env:NAME names a variable, whose name is checked
		// here for every row and read only for the row a device selects;
		// the message names the column and never the cell, which may be a
		// password that begins with env:.
		r := row{line: rec.Line, env: map[string]string{}}
		for _, column := range resultColumns {
			name, ref, valid := envindirect.Reference(rec.Values[column])
			// A colleague who may write a one-off file could name a
			// variable of the operator who runs karvi.
			if ref && b.Rules.Scope == credfile.ScopeOneOff {
				return nil, invalid("column " + column + ": env: is refused in this file; write the value")
			}
			if ref && !valid {
				return nil, invalid("column " + column + ": env: is not followed by a variable name (letters, digits, and underscores, not beginning with a digit)")
			}
			if ref {
				r.env[column] = name
				rec.Values[column] = ""
			}
		}
		r.username, r.password, r.enable = strings.TrimSpace(rec.Values["username"]), secretCell(rec.Values["password"]), secretCell(rec.Values["enable_password"])
		if r.username == "" && r.password == nil && r.enable == nil && len(r.env) == 0 {
			return nil, invalid("the row has no result: username, password, and enable_password are all blank")
		}
		r.label = match.Key()
		if r.label == "" {
			r.label = fmt.Sprintf("%s:%d", b.Rules.BackendName, rec.Line)
		} else {
			// A filled key is unique in the file, compared as it is
			// matched, case folded. The message
			// names both lines and not the key.
			folded := matching.FoldKey(match.Key())
			if first, seen := keys[folded]; seen {
				return nil, errorcodes.Errorf("credential_csv_credkey_duplicate", "credential backend %s: %s: lines %d and %d have the same credkey", b.Rules.BackendName, canonical, first, rec.Line)
			}
			keys[folded] = rec.Line
		}
		t.matches = append(t.matches, match)
		t.rows = append(t.rows, r)
	}
	if err := it.Err(); err != nil {
		return nil, malformed(err)
	}
	return t, nil
}

// secretCell keeps a secret cell verbatim, outside string form. A cell of
// nothing but white space is blank: a password of spaces alone is not a
// password anyone sets, and a spreadsheet leaves such cells behind.
func secretCell(cell string) *secrets.Value {
	if strings.TrimSpace(cell) == "" {
		return nil
	}
	return secrets.New(cell)
}

// HonoursCredKey declares the keyed capability (credentials.Keyed; decision
// 4.9): for a pinned device Resolve answers with the row holding the key or
// with NotFound, never with a general row, so the resolver asks this
// backend while it walks a pinned device's sequence.
func (b *Backend) HonoursCredKey() bool { return true }

// Resolve selects the first row that matches the device by its selectors
// alone; that row is the answer, and whether it is complete is the
// resolver's question afterwards. An incomplete row never
// falls through to a later row.
func (b *Backend) Resolve(ctx context.Context, req credentials.ResolveRequest) credentials.BackendResult {
	t, failed := b.load(ctx)
	if failed != nil {
		return *failed
	}
	d := req.Device
	// The device view is the one the policy map is matched against, and
	// CredKeyRef, the inventory's credkeyref, is its sixth field. A pinned
	// device matches only the row whose key equals its reference, that
	// row's other filled cells still applying; Row.Match implements it.
	// Blank means unpinned, for which the key column is ignored and a row
	// needs a positive cell other than its key.
	view := matching.RowFields{Fields: matching.Fields{Name: d.CanonicalName, Address: d.ManagementAddress, Platform: d.Platform, Site: d.Site, Groups: d.Groups}, CredKeyRef: d.CredKeyRef}
	i := matching.FirstRow(t.matches, view)
	if i < 0 {
		return credentials.BackendResult{Outcome: credentials.NotFound}
	}
	r := t.rows[i]

	// The username: an env: cell's variable, the cell, or the operator's own
	// name for a blank cell, as .cloginrc does when no user line matches.
	// The request's operator name has the backend's operator transform
	// applied.
	username := r.username
	if name, ok := r.env["username"]; ok {
		v, missing := envindirect.Read(name, req.LookupEnv)
		if missing != "" {
			return b.envMissing(t, r, "username", missing)
		}
		username = v
	} else if username == "" {
		username = req.Operator.Username
	}

	// The material is a copy of the row's stored values:
	// destroying it after the grant is sealed leaves the cached row whole
	// for the next device.
	material := &secrets.Material{Username: secrets.New(username)}
	for _, f := range []struct {
		column string
		stored *secrets.Value
		into   **secrets.Value
	}{{"password", r.password, &material.Password}, {"enable_password", r.enable, &material.EnablePassword}} {
		v, missing, err := field(f.stored, r.env[f.column], req.LookupEnv)
		if err != nil {
			material.Destroy()
			return credentials.BackendResult{Outcome: credentials.Malformed, ErrorCode: "credential_material_error", Message: fmt.Sprintf("credential backend %s: %v", b.Rules.BackendName, err)}
		}
		if missing != "" {
			material.Destroy()
			return b.envMissing(t, r, f.column, missing)
		}
		*f.into = v
	}
	// The evidence says what matched: the row's filled selectors as
	// written, the file, the line, and the row's key or generated label.
	// It never names the device, so devices that take one row share one
	// grant.
	cred := credentials.Credential{Material: material, Backend: b.Rules.BackendName, Policy: req.Policy, MatchedOn: credentials.Match{Category: "csv_row", Pattern: t.matches[i].String(), Source: t.path, Line: r.line, CredKey: r.label}}
	return credentials.BackendResult{Outcome: credentials.Success, Credential: cred}
}

// field is one secret field of the selected row: the value of the variable
// an env: cell names, read through lookup, or a copy of the stored cell; a
// blank cell gives an unset value. missing names a variable that gives no
// value.
func field(stored *secrets.Value, env string, lookup func(string) (string, bool)) (out *secrets.Value, missing string, err error) {
	if env != "" {
		v, missing := envindirect.Read(env, lookup)
		if missing != "" {
			return nil, missing, nil
		}
		return secrets.New(v), "", nil
	}
	if stored == nil {
		return secrets.New(""), "", nil
	}
	err = stored.WithBytes(func(cell []byte) error {
		out = secrets.NewBytes(cell)
		return nil
	})
	return out, "", err
}

// envMissing is the selected row's failure when a variable an env: cell
// names is unset or empty: credential_env_missing, naming the file, the
// line, the column, and the variable. The device stops here, as at any
// failure of the selected row, and never moves on to a later row or backend.
func (b *Backend) envMissing(t *table, r row, column, missing string) credentials.BackendResult {
	return envindirect.Missing(b.Rules.BackendName, fmt.Sprintf("%s:%d %s", t.path, r.line, column), missing)
}
