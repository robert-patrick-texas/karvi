package hostkey

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" // OpenSSH known_hosts hashing is defined as HMAC-SHA1.
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Comparison describes a live host key compared with enrolled keys.
type Comparison string

const (
	Unknown  Comparison = "unknown"
	Match    Comparison = "match"
	Mismatch Comparison = "mismatch"
)

// Inspection contains only public-key fingerprints, never credential data.
type Inspection struct {
	Comparison            Comparison
	PresentedFingerprints []string
	EnrolledFingerprints  []string
	Presented             []keyRecord
}

type keyRecord struct {
	Type string
	Blob string
}

// KeyMismatch is a key accepted under insecure that differs from the one the
// store holds for the device: the stored and the presented keys' public
// fingerprints, the presented key's only record, since insecure stores
// nothing.
type KeyMismatch struct {
	Enrolled, Presented []string
}

// NotCompared is an insecure comparison that could not complete, the
// connection going on uncompared: Cause the terminal's short word for it
// (one of the NotCompared* causes), Reason the whole of it for the record
// and the audit.
type NotCompared struct {
	Cause, Reason string
}

// The causes of a comparison that could not complete.
const (
	NotComparedNoScanner   = "ssh-keyscan not installed"
	NotComparedTimedOut    = "ssh-keyscan timed out"
	NotComparedScanFailed  = "ssh-keyscan failed"
	NotComparedNoKey       = "no usable key"
	NotComparedStoreUnread = "trust store unreadable"
)

// CompareInsecure compares, under insecure, the keys a device presents with
// the ones the store holds for it, by an ssh-keyscan beside the system
// transport's connection (OpenSSH itself is given /dev/null as its store
// under insecure): host_key_revoked, which refuses the connection, when a
// presented key is one the store marks @revoked for the device; a
// KeyMismatch when they differ; a NotCompared when the comparison could not
// complete; none of them under another policy, when the store holds no line
// for the device, or when a presented key matches.
func CompareInsecure(ctx context.Context, p Policy, host, address string, port int) (*KeyMismatch, *NotCompared, error) {
	if p.Mode != Insecure {
		return nil, nil, nil
	}
	if enrolled, revoked, err := storeKeys(p.KnownHostsFile, []string{Identity(host, port)}); err != nil || len(enrolled)+len(revoked) == 0 {
		return nil, nil, nil
	}
	inspection, err := InspectRemote(ctx, p.KnownHostsFile, host, address, port, 5*time.Second)
	if errorcodes.Of(err) == "host_key_revoked" {
		return nil, nil, err
	}
	if err != nil {
		return nil, &NotCompared{Cause: notComparedCause(err), Reason: err.Error()}, nil
	}
	if inspection.Comparison == Mismatch {
		return &KeyMismatch{Enrolled: inspection.EnrolledFingerprints, Presented: inspection.PresentedFingerprints}, nil, nil
	}
	return nil, nil, nil
}

// notComparedCause is the short cause of an InspectRemote failure.
func notComparedCause(err error) string {
	var timedOut scanTimedOut
	switch {
	case errorcodes.Of(err) == "dependency_ssh_keyscan_unavailable":
		return NotComparedNoScanner
	case errorcodes.Of(err) == "host_key_scan_empty":
		return NotComparedNoKey
	case errorcodes.Of(err) == "host_key_trust_store_unavailable":
		return NotComparedStoreUnread
	case errors.As(err, &timedOut):
		return NotComparedTimedOut
	}
	return NotComparedScanFailed
}

// scanTimedOut is an ssh-keyscan that ended without a key at or past its
// bound: it reports a timeout as it does a refusal (exit 1, no output,
// nothing on standard error), so the time taken tells them apart.
type scanTimedOut struct{ after time.Duration }

func (e scanTimedOut) Error() string {
	return fmt.Sprintf("ssh-keyscan timed out: no key within %s", e.after)
}

// MismatchPhrase is the host_key_mismatch_accepted notice's: insecure
// accepted a key differing from the stored one.
func MismatchPhrase() Phrase {
	return Phrase{Before: "ssh host-key mismatch ", After: " proceeding at risk"}
}

// NotComparedPhrase is the host_key_not_compared notice's, with its short
// cause.
func NotComparedPhrase(cause string) Phrase {
	return Phrase{Before: "ssh host-key ", After: " not compared: " + cause}
}

func mismatchDescription(host string, i Inspection) string {
	return fmt.Sprintf("SSH host key mismatch for %s: enrolled=%s presented=%s", host, strings.Join(i.EnrolledFingerprints, ","), strings.Join(i.PresentedFingerprints, ","))
}

// InspectRemote obtains public host keys with ssh-keyscan and compares them
// numerically/by key blob against matching OpenSSH known_hosts entries; a
// scanned key the store marks @revoked for the device is host_key_revoked.
func InspectRemote(ctx context.Context, knownHostsFile, host, address string, port int, timeout time.Duration) (Inspection, error) {
	scanner, err := exec.LookPath("ssh-keyscan")
	if err != nil {
		return Inspection{}, errorcodes.Errorf("dependency_ssh_keyscan_unavailable", "ssh-keyscan unavailable: %w", err)
	}
	return inspectRemoteWithBinary(ctx, scanner, knownHostsFile, host, address, port, timeout)
}

func inspectRemoteWithBinary(ctx context.Context, scanner, knownHostsFile, host, address string, port int, timeout time.Duration) (Inspection, error) {
	if port == 0 {
		port = 22
	}
	seconds := int((timeout + time.Second - 1) / time.Second)
	if seconds < 1 {
		seconds = 5
	}
	args := []string{"-T", strconv.Itoa(seconds), "-p", strconv.Itoa(port), address}
	cmd := exec.CommandContext(ctx, scanner, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	started := time.Now()
	output, err := cmd.Output()
	presented, parseErr := parseScannedKeys(output)
	if parseErr != nil {
		return Inspection{}, parseErr
	}
	if len(presented) == 0 {
		if err != nil {
			if bound := time.Duration(seconds) * time.Second; time.Since(started) >= bound {
				return Inspection{}, scanTimedOut{after: bound}
			}
			detail := strings.TrimSpace(stderr.String())
			if detail == "" {
				detail = err.Error()
			}
			return Inspection{}, fmt.Errorf("ssh-keyscan failed: %s", detail)
		}
		return Inspection{}, errorcodes.Errorf("host_key_scan_empty", "ssh-keyscan returned no usable host keys")
	}

	enrolled, revoked, readErr := storeKeys(knownHostsFile, []string{Identity(host, port)})
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return Inspection{}, errorcodes.Ensure(readErr, "host_key_trust_store_unavailable")
	}
	if revokedErr := revokedError(host, knownHostsFile, presented, revoked); revokedErr != nil {
		return Inspection{}, revokedErr
	}
	result := Inspection{Presented: presented, PresentedFingerprints: fingerprints(presented), EnrolledFingerprints: fingerprints(enrolled)}
	if len(enrolled) == 0 {
		result.Comparison = Unknown
		return result, nil
	}
	for _, live := range presented {
		for _, stored := range enrolled {
			if live.Type == stored.Type && live.Blob == stored.Blob {
				result.Comparison = Match
				return result, nil
			}
		}
	}
	result.Comparison = Mismatch
	return result, nil
}

func parseScannedKeys(data []byte) ([]keyRecord, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	out := []keyRecord{}
	seen := map[string]bool{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		rec := keyRecord{Type: fields[1], Blob: fields[2]}
		if _, err := base64.StdEncoding.DecodeString(rec.Blob); err != nil {
			return nil, errorcodes.Errorf("host_key_scan_key_invalid", "invalid key data from ssh-keyscan: %w", err)
		}
		key := rec.Type + " " + rec.Blob
		if !seen[key] {
			seen[key] = true
			out = append(out, rec)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Type == out[j].Type {
			return out[i].Blob < out[j].Blob
		}
		return out[i].Type < out[j].Type
	})
	return out, nil
}

// matchingKeys is the keys the store enrolls under a candidate: those of
// its plain lines (storeKeys).
func matchingKeys(file string, candidates []string) ([]keyRecord, error) {
	enrolled, _, err := storeKeys(file, candidates)
	return enrolled, err
}

// storeKeys reads the store's lines whose host field matches a candidate
// (readStoreLine): enrolled the keys of plain lines, revoked those of lines
// marked @revoked, each once, in file order. A line it cannot read (over 4
// MiB) ends the read: the keys read before it come with the error. A
// matching line whose key is not base64 gives the error alone.
func storeKeys(file string, candidates []string) (enrolled, revoked []keyRecord, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	enrolled, revoked = []keyRecord{}, []keyRecord{}
	seen := map[string]bool{}
	var invalid error
	err = eachStoreLine(f, func(raw []byte) error {
		line, ok, err := readStoreLine(raw, candidates)
		if err != nil {
			invalid = err
			return err
		}
		if !ok {
			return nil
		}
		key := line.Marker + " " + line.Key.Type + " " + line.Key.Blob
		if seen[key] {
			return nil
		}
		seen[key] = true
		if line.Marker == "@revoked" {
			revoked = append(revoked, line.Key)
		} else {
			enrolled = append(enrolled, line.Key)
		}
		return nil
	})
	if invalid != nil {
		return nil, nil, invalid
	}
	return enrolled, revoked, err
}

// storeLine is a store line whose host field matches a candidate: Marker
// "" for a plain line or "@revoked", Hosts its host field, Key its key, and
// KeyAt where the key's base64 starts and ends in the line's bytes.
type storeLine struct {
	Marker string
	Hosts  string
	Key    keyRecord
	KeyAt  [2]int
}

// eachStoreLine calls fn with each line of the store r, its newline
// included, so that a rewrite gives back the bytes it read. raw is valid
// only during the call. A line over 4 MiB is an error.
func eachStoreLine(r io.Reader, fn func(raw []byte) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	scanner.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			return i + 1, data[:i+1], nil
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	for scanner.Scan() {
		if err := fn(scanner.Bytes()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// readStoreLine reads one line of the store for candidates. ok is false
// for a blank line, a comment, a line of fewer than three fields, a line
// whose host field matches no candidate, and a line with a marker other
// than @revoked: @cert-authority holds no key of the device (the native
// transport takes no certificates, and OpenSSH reads such lines itself),
// and OpenSSH reads any other marker as invalid. A matching line whose key
// is not base64 is an error. As OpenSSH, it reads a line up to its newline,
// and its key without the \r, \v and \f that OpenSSH's base64 decoder
// skips; KeyAt ends before those at the key's end, so an edit keeps them.
// A line whose key is empty then, or whose type is no SSH name, is not
// read either: OpenSSH skips it.
func readStoreLine(raw []byte, candidates []string) (line storeLine, ok bool, err error) {
	text, _, _ := strings.Cut(string(raw), "\n")
	spans := fieldSpans(text)
	field := func(i int) string { return text[spans[i][0]:spans[i][1]] }
	if len(spans) == 0 || strings.HasPrefix(field(0), "#") {
		return storeLine{}, false, nil
	}
	if strings.HasPrefix(field(0), "@") {
		line.Marker, spans = field(0), spans[1:]
	}
	if line.Marker != "" && line.Marker != "@revoked" {
		return storeLine{}, false, nil
	}
	if len(spans) < 3 || !hostFieldMatches(field(0), candidates) {
		return storeLine{}, false, nil
	}
	blob := field(2)
	line.Hosts, line.KeyAt = field(0), spans[2]
	line.KeyAt[1] = line.KeyAt[0] + len(strings.TrimRight(blob, "\r\v\f"))
	line.Key = keyRecord{Type: field(1), Blob: strings.NewReplacer("\r", "", "\v", "", "\f", "").Replace(blob)}
	if line.Key.Blob == "" || !sshalgorithms.ValidName(line.Key.Type) {
		return storeLine{}, false, nil
	}
	if _, err := base64.StdEncoding.DecodeString(line.Key.Blob); err != nil {
		return storeLine{}, false, errorcodes.Errorf("host_key_trust_store_entry_invalid", "matching known_hosts entry contains invalid key data: %w", err)
	}
	return line, true, nil
}

// fieldSpans are where each field of s starts and ends: the runs of bytes
// other than space and tab, the only separators OpenSSH reads in a store
// line.
func fieldSpans(s string) [][2]int {
	var spans [][2]int
	start := -1
	for i := 0; i < len(s); i++ {
		blank := s[i] == ' ' || s[i] == '\t'
		switch {
		case blank && start >= 0:
			spans = append(spans, [2]int{start, i})
			start = -1
		case !blank && start < 0:
			start = i
		}
	}
	if start >= 0 {
		spans = append(spans, [2]int{start, len(s)})
	}
	return spans
}

// revokedError is host_key_revoked for host when any of the presented keys
// is among revoked, naming those keys' fingerprints; nil when none is.
func revokedError(host, file string, presented, revoked []keyRecord) error {
	var hit []keyRecord
	for _, key := range presented {
		if sameKey(revoked, key) {
			hit = append(hit, key)
		}
	}
	if len(hit) == 0 {
		return nil
	}
	return &Error{Code: "host_key_revoked", Host: host, Path: file, Err: fmt.Errorf("presented=%s", strings.Join(fingerprints(hit), ","))}
}

// hostFieldMatches says whether a host field names a candidate, as OpenSSH
// reads the field. One that begins with | is one hashed name, compared
// whole (hashNames). Any other is a comma list of patterns
// (patternMatches), where |1| is plain text; a candidate that a token
// after ! matches is refused.
func hostFieldMatches(field string, candidates []string) bool {
	if strings.HasPrefix(field, "|") {
		for _, candidate := range candidates {
			if hashNames(field, candidate) {
				return true
			}
		}
		return false
	}
	positive := false
	for _, token := range strings.Split(field, ",") {
		negated := strings.HasPrefix(token, "!")
		if negated {
			token = strings.TrimPrefix(token, "!")
		}
		matched := false
		for _, candidate := range candidates {
			if patternMatches(token, candidate) {
				matched = true
				break
			}
		}
		if matched && negated {
			return false
		}
		if matched {
			positive = true
		}
	}
	return positive
}

// patternMatches says whether name matches a host field's token as
// OpenSSH's match_pattern reads it: * matches any run of bytes, none
// included, ? one byte, and every other byte only itself, ASCII case
// aside. [, ] and \ are not special.
func patternMatches(pattern, name string) bool {
	pattern, name = lowerASCII(pattern), lowerASCII(name)
	// star is the last * met and from where in name its run ends, so a
	// later mismatch can give the * one more byte and try again.
	p, n, star, from := 0, 0, -1, 0
	for n < len(name) {
		switch {
		case p < len(pattern) && pattern[p] == '*':
			star, from = p, n
			p++
		case p < len(pattern) && (pattern[p] == '?' || pattern[p] == name[n]):
			p++
			n++
		case star >= 0:
			from++
			p, n = star+1, from
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}

// lowerASCII is s with A to Z in lower case, as OpenSSH folds a host name;
// every other byte stays.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// hashNames says whether a hashed host field (OpenSSH's HashKnownHosts,
// |1|SALT|HASH) is the hash of candidate in lower case, as ssh looks a
// name up. As OpenSSH, it takes a 20-byte salt alone and compares the
// field with the text it would write.
func hashNames(field, candidate string) bool {
	rest, ok := strings.CutPrefix(field, "|1|")
	if !ok {
		return false
	}
	salt64, _, _ := strings.Cut(rest, "|")
	salt, err := base64.StdEncoding.DecodeString(salt64)
	if err != nil || len(salt) != sha1.Size {
		return false
	}
	mac := hmac.New(sha1.New, salt)
	_, _ = mac.Write([]byte(lowerASCII(candidate)))
	return field == "|1|"+base64.StdEncoding.EncodeToString(salt)+"|"+base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Identity is the name a device's host key is enrolled and checked under on
// both transports: the canonical name on port
// 22, [canonical]:PORT on any other port, since another port may be another
// SSH server with another key. It keeps every character of the name: rtr1]
// is not rtr1, and a name a store line would misread meets CheckIdentity.
// A name in the [name]:PORT form takes that form on port 22 too
// ([[rtr1]:2222]:22), so it is not read as that port's identity. The system
// transport passes it to OpenSSH as HostKeyAlias.
func Identity(host string, port int) string {
	if port == 0 {
		port = 22
	}
	if port == 22 && portFormName(host) == host {
		return host
	}
	return "[" + host + "]:" + strconv.Itoa(port)
}

func fingerprints(keys []keyRecord) []string {
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		if sum := fingerprint(key); sum != "" {
			out = append(out, key.Type+" "+sum)
		}
	}
	sort.Strings(out)
	return out
}

// fingerprint is key's SHA256 fingerprint as OpenSSH prints it: "SHA256:"
// and the unpadded base64 of its blob's digest; "" for a blob that is not
// base64.
func fingerprint(key keyRecord) string {
	blob, err := base64.StdEncoding.DecodeString(key.Blob)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(blob)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// Enroll safely appends presented keys to the store (p.KnownHostsFile)
// under the device's identity if it remains new to the transport, by the
// stored keys' rule (known). It rereads the file while holding an
// exclusive advisory lock on the file still at the path (openLocked), so
// that a store Apply renamed into place meanwhile gets the key, not the
// file it replaced. It refuses a key the store marks @revoked for the
// device (host_key_revoked), never replaces or rewrites other lines, and
// ends a last line that lacks its newline before appending. wrote is false
// when another process enrolled the same key meanwhile: this call stored
// nothing.
func Enroll(p Policy, host string, port int, presented []keyRecord) (wrote bool, err error) {
	file := p.KnownHostsFile
	if len(presented) == 0 {
		return false, &Error{Code: "host_key_enrollment_empty", Host: host, Path: file}
	}
	// The lines first: a name a store line would misread writes nothing.
	var lines strings.Builder
	for _, key := range presented {
		text, err := keyLine(Identity(host, port), key, "karvi-auto-enrolled")
		if err != nil {
			return false, err
		}
		lines.WriteString(text)
	}
	f, err := openLocked(file, host, os.O_CREATE|os.O_RDWR|os.O_APPEND)
	if err != nil {
		return false, err
	}
	defer f.Close()
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	keys, revoked, err := storeKeys(file, []string{Identity(host, port)})
	if err != nil {
		return false, &Error{Code: "host_key_enrollment_read_failed", Host: host, Path: file, Err: err}
	}
	if err := revokedError(host, file, presented, revoked); err != nil {
		return false, err
	}
	enrolled, _, err := p.known(Identity(host, port), keys)
	if err != nil {
		return false, err
	}
	if len(enrolled) > 0 {
		for _, live := range presented {
			for _, stored := range enrolled {
				if live.Type == stored.Type && live.Blob == stored.Blob {
					return false, nil
				}
			}
		}
		return false, &Error{Code: "host_key_changed_during_enrollment", Host: host, Path: file, Err: errors.New("enrolled key changed during acceptance")}
	}
	ended, err := endsInNewline(f)
	if err != nil {
		return false, &Error{Code: "host_key_enrollment_read_failed", Host: host, Path: file, Err: err}
	}
	text := lines.String()
	if !ended {
		text = "\n" + text
	}
	if _, err := f.WriteString(text); err != nil {
		return false, &Error{Code: "host_key_enrollment_write_failed", Host: host, Path: file, Err: err}
	}
	if err := f.Sync(); err != nil {
		return false, &Error{Code: "host_key_enrollment_sync_failed", Host: host, Path: file, Err: err}
	}
	return true, nil
}

// keyLine is the store line for key under identity, with comment. An
// identity a host field would misread (CheckIdentity) writes no line.
func keyLine(identity string, key keyRecord, comment string) (string, error) {
	if err := CheckIdentity(identity); err != nil {
		return "", err
	}
	return identity + " " + key.Type + " " + key.Blob + " " + comment + "\n", nil
}

// CheckIdentity is host_key_identity_invalid for an identity that a
// known_hosts host field would read as more than one name, a pattern, a
// negation, a marker, a comment or a hashed name: one that holds a space
// of any kind, a comma, *, ? or !, or begins with @, # or |. Its name (the
// identity, or the part between [ and ]:PORT) must not be empty or hold
// [ or ], which would blur the port form (portFormName), or \: the system
// transport passes the identity as -o HostKeyAlias, and OpenSSH's option
// parser reads \\ as \ (so rtr\\1 would reach it as rtr\1). The
// [name]:port form Identity makes stays valid.
func CheckIdentity(identity string) error {
	name := portFormName(identity)
	if name == "" || strings.ContainsAny(name, `[]\`) || strings.ContainsAny(identity, ",*?!") || strings.ContainsFunc(identity, unicode.IsSpace) || strings.ContainsAny(identity[:1], "@#|") {
		return identityInvalid(identity)
	}
	return nil
}

// CheckAlias is host_key_identity_invalid for an identity OpenSSH's option
// parser would read as another name in -o HostKeyAlias: one that holds
// white space, a quote (" or ') or \ (" rtr1" and "rtr1" in quotes both
// reach it as rtr1). The system transport checks it under every policy.
func CheckAlias(identity string) error {
	if strings.ContainsFunc(identity, unicode.IsSpace) || strings.ContainsAny(identity, `"'\`) {
		return identityInvalid(identity)
	}
	return nil
}

// identityInvalid is the host_key_identity_invalid error for identity.
func identityInvalid(identity string) error {
	return &Error{Code: "host_key_identity_invalid", Err: fmt.Errorf("device name %q would be misread by OpenSSH", identity)}
}

// portFormName is the name inside OpenSSH's port form, [name]:PORT (the
// part between [ and the last ]:), or token itself in any other form.
func portFormName(token string) string {
	if rest, ok := strings.CutPrefix(token, "["); ok {
		if i := strings.LastIndex(rest, "]:"); i >= 0 {
			return rest[:i]
		}
	}
	return token
}

// openLocked opens the store with flag and takes its exclusive lock. Then it
// checks that the open file is still the one at the path (device and
// inode): while this process waited on the lock, Apply may have renamed a
// new store over the file it opened. If so, it opens the path again.
// Closing the file releases the lock.
func openLocked(file, host string, flag int) (*os.File, error) {
	for {
		f, err := os.OpenFile(file, flag, 0o600)
		if err != nil {
			return nil, &Error{Code: "host_key_enrollment_open_failed", Host: host, Path: file, Err: err}
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
			f.Close()
			return nil, &Error{Code: "host_key_enrollment_lock_failed", Host: host, Path: file, Err: err}
		}
		opened, err := f.Stat()
		if err == nil {
			var current os.FileInfo
			if current, err = os.Stat(file); err == nil && os.SameFile(opened, current) {
				return f, nil
			}
		}
		f.Close()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, &Error{Code: "host_key_enrollment_open_failed", Host: host, Path: file, Err: err}
		}
	}
}

// endsInNewline says whether f is empty or its last byte is a newline, so
// that a line appended to it starts a line of its own.
func endsInNewline(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return err == nil, err
	}
	last := make([]byte, 1)
	if _, err := f.ReadAt(last, info.Size()-1); err != nil {
		return false, err
	}
	return last[0] == '\n', nil
}
