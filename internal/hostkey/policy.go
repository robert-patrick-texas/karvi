// Package hostkey owns karvi's single SSH host-key policy and trust-store
// selection. System OpenSSH and native SSH adapters consume this package so
// login, command, and run cannot drift into different security behavior.
package hostkey

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

// Mode is the operator-selected host-key verification approach.
type Mode string

const (
	// AcceptNew accepts and persists a key when a host is first seen, then
	// rejects any later mismatch. It is the default policy.
	AcceptNew Mode = "accept-new"
	// Insecure accepts unknown and changed keys. Callers must emit warnings.
	Insecure Mode = "insecure"
	// Secure requires a matching entry to exist before the connection starts.
	Secure Mode = "secure"
)

// Error is a stable, classifiable host-key setup or verification failure.
type Error struct {
	Code string
	Host string
	Path string
	Err  error
}

func (e *Error) Error() string {
	parts := []string{e.Code}
	if e.Host != "" {
		parts = append(parts, "host="+e.Host)
	}
	if e.Path != "" {
		parts = append(parts, "known_hosts="+e.Path)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}
func (e *Error) Unwrap() error { return e.Err }

// ErrorCode returns the registered error code.
func (e *Error) ErrorCode() string { return e.Code }

// Policy is the normalized effective policy used by adapters.
type Policy struct {
	Mode           Mode
	KnownHostsFile string
	// Implements says whether the transport implements a host-key
	// algorithm. It decides which stored key types the transport reads
	// (Reads). Each transport sets it from its own lists. With none set,
	// every type is read, so a stored key never makes a device new.
	Implements func(algorithm string) bool
	// Prohibit is ssh-algorithms.prohibit: with karvi's own prohibitions,
	// it decides which stored key types no key can match (Prohibits).
	Prohibit []string
}

// Parse normalizes a configured mode: accept-new (also empty), secure, or
// insecure, case and surrounding space ignored; any other value is an error.
func Parse(value string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "accept-new":
		return AcceptNew, nil
	case "insecure":
		return Insecure, nil
	case "secure":
		return Secure, nil
	default:
		return "", fmt.Errorf("ssh host-key policy must be accept-new, secure, or insecure; got %q", value)
	}
}

// Resolve selects and validates the karvi-owned trust store at StorePath:
// under "auto" <base>/known_hosts, in the operator's private root, whose
// directory the path resolver makes at its own mode (0750), which the
// directory rule accepts; an explicit path is taken as given. accept-new
// creates a missing store, secure requires one, and insecure creates none.
func Resolve(modeValue, configuredPath, home, base string) (Policy, error) {
	mode, err := Parse(modeValue)
	if err != nil {
		return Policy{}, &Error{Code: "host_key_policy_invalid", Err: err}
	}
	path, err := StorePath(configuredPath, home, base)
	if err != nil {
		return Policy{}, err
	}
	p := Policy{Mode: mode, KnownHostsFile: path}
	switch mode {
	case Insecure:
		// Insecure mode may use a missing file only for best-effort mismatch
		// comparison; the actual SSH connection does not trust this file.
		if _, statErr := os.Lstat(path); errors.Is(statErr, os.ErrNotExist) {
			return p, nil
		}
	case Secure:
		// Report the policy condition before validating the parent directory.
		// Operators selecting secure mode need the actionable answer that the
		// host-key store has not been enrolled, even when its directory has not
		// been created yet.
		if _, statErr := os.Lstat(path); errors.Is(statErr, os.ErrNotExist) {
			return Policy{}, &Error{Code: "host_key_not_enrolled", Path: path, Err: fmt.Errorf("secure mode requires a pre-populated known_hosts file")}
		} else if statErr != nil {
			return Policy{}, &Error{Code: "host_key_trust_store_unavailable", Path: path, Err: statErr}
		}
	case AcceptNew:
		if err := ensureTrustFile(path); err != nil {
			return Policy{}, err
		}
		return p, nil
	}
	if err := validateTrustFile(path, mode); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// StoreUsesBase says whether a configured ssh.known-hosts-file places the
// store in the private root: "auto", in any case, or empty.
func StoreUsesBase(configuredPath string) bool {
	v := strings.TrimSpace(configuredPath)
	return v == "" || strings.EqualFold(v, "auto")
}

// StorePath names the trust store without creating or checking anything:
// under "auto" (or empty) <base>/known_hosts, base the operator's private
// root (osutil.ResolveBaseDir, or osutil.BaseDirPath where nothing may be
// made); an explicit path by osutil.ResolvePath, ~ the home and a relative
// path from the working directory, refused when making its folder would
// make a place setup shared makes. `config show --explain
// ssh.known-hosts-file` names it.
func StorePath(configuredPath, home, base string) (string, error) {
	if !StoreUsesBase(configuredPath) {
		explicit := strings.TrimSpace(configuredPath)
		if strings.HasPrefix(explicit, "~") && strings.TrimSpace(home) == "" {
			return "", &Error{Code: "host_key_home_unavailable", Err: fmt.Errorf("the operator's home is unknown, so %s cannot be resolved", explicit)}
		}
		path, err := osutil.ResolvePath(explicit, home)
		if err != nil {
			return "", err
		}
		if err := osutil.CheckSetupPlaces(filepath.Dir(path), "ssh.known-hosts-file"); err != nil {
			return "", err
		}
		return path, nil
	}
	if strings.TrimSpace(base) == "" {
		return "", &Error{Code: "host_key_trust_store_unavailable", Err: fmt.Errorf("no private root to hold the trust store")}
	}
	return filepath.Join(base, "known_hosts"), nil
}

// OpenSSHSettings maps the normalized policy to managed ssh_config values.
func (p Policy) OpenSSHSettings() (strict, userKnownHosts, globalKnownHosts string) {
	switch p.Mode {
	case Secure:
		return "yes", p.KnownHostsFile, "/dev/null"
	case Insecure:
		return "no", "/dev/null", "/dev/null"
	default:
		return "accept-new", p.KnownHostsFile, "/dev/null"
	}
}

// ensureTrustFile prepares the store for accept-new. karvi sets permissions
// only on what it creates: a missing store is created 0600, and a store that
// exists is validated and never changed, so one whose mode is not 0600 is
// refused with host_key_trust_store_permission.
func ensureTrustFile(path string) error {
	dir := filepath.Dir(path)
	if err := ensurePrivateDirectory(dir, path); err != nil {
		return err
	}
	// O_EXCL tells a store this call made from one it found; O_NOFOLLOW keeps
	// a symbolic link at path from being created through.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0o600)
	if errors.Is(err, os.ErrExist) {
		// The store exists: the operator's, an earlier run's, or a concurrent
		// first enrollment's, which created it 0600 a moment ago.
		return validateTrustFile(path, AcceptNew)
	}
	if err != nil {
		return &Error{Code: "host_key_trust_store_create_failed", Path: path, Err: err}
	}
	// The mode is applied to the file just made, through its handle, so the
	// umask cannot narrow it and no path is resolved a second time.
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return &Error{Code: "host_key_trust_store_chmod_failed", Path: path, Err: err}
	}
	if closeErr := f.Close(); closeErr != nil {
		return &Error{Code: "host_key_trust_store_close_failed", Path: path, Err: closeErr}
	}
	return validateTrustFile(path, AcceptNew)
}

func ensurePrivateDirectory(dir, path string) error {
	if err := osutil.MakeDirectories(dir, 0o700); err != nil {
		if errorcodes.Of(err) == "shared_directory_absent" {
			return err
		}
		return &Error{Code: "host_key_directory_invalid", Path: path, Err: err}
	}
	return validatePrivateDirectory(dir, path)
}

// validatePrivateDirectory checks the trust-store directory for path; each
// failed rule has its own code.
func validatePrivateDirectory(dir, path string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return &Error{Code: "host_key_directory_invalid", Path: path, Err: err}
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return &Error{Code: "host_key_directory_not_real", Path: path, Err: fmt.Errorf("directory must be a real directory, not a symlink")}
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok && int(stat.Uid) != os.Getuid() {
		return &Error{Code: "host_key_directory_owner", Path: path, Err: fmt.Errorf("directory is owned by UID %d, expected %d", stat.Uid, os.Getuid())}
	}
	// The operator's own root is created 0750 by the path resolver and the
	// store's file is 0600, so the rule is that group and others cannot
	// write the directory, not that its mode is exactly 0700.
	if info.Mode().Perm()&0o022 != 0 {
		return &Error{Code: "host_key_directory_permission", Path: path, Err: fmt.Errorf("directory mode is %04o; group or others must not write it", info.Mode().Perm())}
	}
	return nil
}

// CheckStore applies a session's rules to p's store (Resolve), creating
// and changing nothing. A store that exists: its folder, its type, its
// owner, and under accept-new and secure its mode (validateTrustFile). A
// missing store under accept-new: its folder, where the run would make
// it, when that folder exists (validatePrivateDirectory); a missing
// folder passes, as the run makes it. Insecure makes no store, and
// secure's refusal of a device it holds no key for is the caller's.
// karvi ssh check uses it.
func CheckStore(p Policy) error {
	if _, err := os.Lstat(p.KnownHostsFile); errors.Is(err, os.ErrNotExist) {
		dir := filepath.Dir(p.KnownHostsFile)
		if _, err := os.Lstat(dir); p.Mode != AcceptNew || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return validatePrivateDirectory(dir, p.KnownHostsFile)
	}
	return validateTrustFile(p.KnownHostsFile, p.Mode)
}

// validateTrustFile checks an existing store and changes nothing. accept-new
// and secure take their trust from the store and require mode 0600; insecure
// takes none (it reads the store only to warn of a mismatch), so it continues
// whatever the file's mode. The directory, the file's type, and its owner are
// checked under every policy.
func validateTrustFile(path string, mode Mode) error {
	if err := validatePrivateDirectory(filepath.Dir(path), path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		code := "host_key_trust_store_unavailable"
		if errors.Is(err, os.ErrNotExist) {
			code = "host_key_not_enrolled"
		}
		return &Error{Code: code, Path: path, Err: err}
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return &Error{Code: "host_key_trust_store_invalid", Path: path, Err: fmt.Errorf("known_hosts must be a regular non-symlink file")}
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok && int(stat.Uid) != os.Getuid() {
		return &Error{Code: "host_key_trust_store_owner", Path: path, Err: fmt.Errorf("file is owned by UID %d, expected %d", stat.Uid, os.Getuid())}
	}
	if mode != Insecure && info.Mode().Perm() != 0o600 {
		return &Error{Code: "host_key_trust_store_permission", Path: path, Err: fmt.Errorf("file mode is %04o; run chmod 600 %s", info.Mode().Perm(), path)}
	}
	return nil
}
