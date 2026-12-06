package sshcheck

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/sshmethods"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
)

// Target is the device as karvi command finds it.
type Target struct {
	// Name is the device's canonical name, the store's name for it.
	Name    string
	Address string
	Port    int
	// User is the user the login probe and --keys name.
	User string
	// Lists are the device's lists: its profile's, else the global ones.
	Lists sshalgorithms.Lists
}

// Options are what Gather takes beside the device.
type Options struct {
	Config   configload.Snapshot
	Operator credentials.Operator
	// Policy is the host-key policy's mode and store. Gather reads the
	// store and never writes it.
	Policy hostkey.Policy
	// Keys is --keys: ask the device about the operator's keys.
	Keys bool
	// Timeout bounds each read of the device.
	Timeout time.Duration
	// Debug receives the --debug lines; nil for none.
	Debug  func(string)
	Probes Probes
}

// Probes are Gather's reads of the device: Real's in a run, a test's own
// in a test.
type Probes struct {
	ReadOffer    func(ctx context.Context, address string, port int, timeout time.Duration) (Offer, error)
	ScanHostKeys func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread)
	LoginOffer   func(ctx context.Context, cfg configload.Snapshot, binary, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error)
	KeysTaken    func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer
}

// Real are the probes of a run.
func Real() Probes {
	return Probes{ReadOffer: ReadOffer, ScanHostKeys: native.ScanHostKeys, LoginOffer: systemssh.LoginOffer, KeysTaken: native.KeysTaken}
}

// Gather reads the device in turn: its offer (a failure ends the check
// there), each transport's offer to it, its host keys against the store,
// what OpenSSH learns of its login, and with o.Keys its answer for each
// of the operator's keys. Every read offers every method a transport
// implements less karvi's and the site's prohibited names; none sends a
// key's signature or a password.
func Gather(ctx context.Context, t Target, o Options) Report {
	debug := o.Debug
	if debug == nil {
		debug = func(string) {}
	}
	r := Report{Device: hostkey.Identity(t.Name, t.Port), Address: net.JoinHostPort(t.Address, strconv.Itoa(t.Port)), User: t.User, KeysAsked: o.Keys}
	debug(fmt.Sprintf("ssh check target=%q address=%s port=%d user=%q host_key_policy=%s known_hosts=%s", t.Name, t.Address, t.Port, t.User, o.Policy.Mode, o.Policy.KnownHostsFile))
	offer, err := o.Probes.ReadOffer(ctx, t.Address, t.Port, o.Timeout)
	if err != nil {
		debug(fmt.Sprintf("ssh check offer error=%q", err.Error()))
		r.Failed = err.Error()
		return r
	}
	r.Offer = offer
	debug(fmt.Sprintf("ssh check offer version=%q %s", offer.Version, offer.Lists.Describe()))
	prohibit := o.Config.SSHAlgorithmsProhibit()

	device := offer.Lists[sshalgorithms.HostKey]
	nativeT := Transport{Name: "native"}
	if offered, err := native.Offered(t.Lists, prohibit); err != nil {
		nativeT.Problem = sshmethods.FirstWords("native", err)
	} else {
		nativeT.Offered, nativeT.Refused = narrowed(offered, native.HostKeyPolicy(o.Policy, prohibit), r.Device, device)
	}
	systemT, binary := Transport{Name: "system"}, ""
	if selection, err := transportselect.Resolve(o.Config, "command", transportselect.KindSystem); err != nil {
		systemT.Problem = sshmethods.Unusable(err)
	} else {
		binary = selection.Binary
		_, offered, failed, err := systemssh.Offered(o.Config, binary, t.Lists)
		for _, f := range failed {
			debug(fmt.Sprintf("ssh check system query failed error=%q", f.Error()))
		}
		if err != nil {
			systemT.Problem = sshmethods.FirstWords("system", err)
		} else {
			systemT.Offered, systemT.Refused = narrowed(offered, systemssh.HostKeyPolicy(o.Policy, o.Config, binary), r.Device, device)
		}
	}
	r.Transports = []Transport{nativeT, systemT}
	for _, tr := range r.Transports {
		debug(fmt.Sprintf("ssh check %s offer problem=%q refused=%q %s", tr.Name, tr.Problem, tr.Refused, tr.Offered.Describe()))
	}

	presented, unread := o.Probes.ScanHostKeys(ctx, t.Address, t.Port, device, prohibit, o.Timeout)
	r.Unread = unread
	// A store a run would refuse (hostkey.CheckStore) compares no key.
	var rows []hostkey.KeyRow
	if err = hostkey.CheckStore(o.Policy); err == nil {
		rows, err = hostkey.Compare(o.Policy, t.Name, t.Port, presented)
	}
	if err != nil {
		r.StoreCode = errorcodes.Of(errorcodes.Ensure(err, "host_key_trust_store_unavailable"))
		r.StoreFailed = r.StoreCode + ": " + storeReason(err)
	} else {
		// A stored type the device offers but the scan did not read is not
		// gone: it shows as not read.
		for _, k := range rows {
			if k.State != hostkey.KeyGone || !slices.ContainsFunc(unread, func(u native.Unread) bool { return u.Type == k.Type }) {
				r.HostKeys = append(r.HostKeys, k)
			}
		}
		chosenKeys(&r, o.Policy.Mode)
	}
	debug(fmt.Sprintf("ssh check host keys presented=%d unread=%d store_error=%q", len(presented), len(unread), r.StoreFailed))

	if binary == "" {
		r.Login.Problem = "OpenSSH " + systemT.Problem
	} else if login, err := o.Probes.LoginOffer(ctx, o.Config, binary, t.Address, t.Port, t.User, prohibit, o.Timeout); err != nil {
		debug(fmt.Sprintf("ssh check login error=%q", err.Error()))
		r.Login.Problem = loginFailure(err)
	} else {
		r.Login = Login{Methods: login.Methods, SigAlgs: login.SigAlgs}
	}

	if o.Keys {
		r.Keys = keys(ctx, t, o, prohibit)
	}
	return r
}

// narrowed is offered, the transport's own copy, with its host-key list
// as the store narrows it for the device (Policy.HostKeyAlgorithms), and
// the code a run over the transport would fail with on host keys, ""
// for none: the store's refusal (the list is then empty); under secure, a
// device the transport reads no stored key of, host_key_not_enrolled; a
// narrowed list the device's host-key list holds none of,
// host_key_changed (hostkey.TypesNotOffered at a run).
func narrowed(offered sshalgorithms.Lists, policy hostkey.Policy, identity string, device []string) (sshalgorithms.Lists, string) {
	hostKeys, err := policy.HostKeyAlgorithms(offered[sshalgorithms.HostKey], identity)
	offered[sshalgorithms.HostKey] = hostKeys
	if err != nil {
		return offered, errorcodes.Of(errorcodes.Ensure(err, "host_key_trust_store_unavailable"))
	}
	if policy.Mode == hostkey.Insecure {
		return offered, ""
	}
	// HostKeyAlgorithms read the same store without fault.
	read, _, _ := policy.StoredTypes(identity)
	switch {
	case len(read) == 0 && policy.Mode == hostkey.Secure:
		return offered, "host_key_not_enrolled"
	case len(read) > 0 && !slices.ContainsFunc(hostKeys, func(name string) bool { return slices.Contains(device, name) }):
		return offered, "host_key_changed"
	}
	return offered, ""
}

// keys are the operator's keys (sshmethods.Keys) and the device's answer
// for each: one planning skips keeps planning's reason and is not asked
// about; the device is asked about the others as t.User.
func keys(ctx context.Context, t Target, o Options, prohibit []string) []Key {
	files := sshmethods.Keys(o.Config, o.Operator)
	var paths []string
	for _, f := range files {
		if f.Skipped == "" {
			paths = append(paths, f.Path)
		}
	}
	answers := map[string]native.KeyAnswer{}
	if len(paths) > 0 {
		for _, a := range o.Probes.KeysTaken(ctx, t.Address, t.Port, t.User, paths, prohibit, o.Timeout) {
			answers[a.Path] = a
		}
	}
	out := make([]Key, 0, len(files))
	for _, f := range files {
		if f.Skipped != "" {
			out = append(out, Key{Shown: f.Shown, Answer: "skipped", Why: f.Skipped})
			continue
		}
		a := answers[f.Path]
		out = append(out, Key{Shown: f.Shown, Answer: a.Answer, Why: a.Why, Algorithm: a.Algorithm})
	}
	return out
}

// afterPort is OpenSSH's failure line after its "HOST port N: ": what
// failed, and the device's offer where OpenSSH gives it.
var afterPort = regexp.MustCompile(` port \d+: (.+)$`)

// loginFailure is why the login probe ended without the device's answer:
// OpenSSH's own words after the host and port ("no matching cipher found.
// Their offer: 3des-cbc"), else the failure's whole text. The device's
// offer, one word of names joined by commas, becomes its names, the
// protocol markers left out (sshalgorithms.CleanOffer), so it wraps as a
// list does.
func loginFailure(err error) string {
	text := errorcodes.Text(err)
	if m := afterPort.FindStringSubmatch(text); m != nil {
		text = m[1]
	}
	if before, names, ok := strings.Cut(text, theirOffer); ok {
		text = before + theirOffer + strings.Join(sshalgorithms.CleanOffer(strings.Split(names, ",")), " ")
	}
	return text
}

// theirOffer begins the device's list in OpenSSH's negotiation failure.
const theirOffer = "Their offer: "

// storeReason is why a run would refuse the store, or why it could not be
// read, in few words, without the store's path: a file's own words, else
// the store's rule (hostkey.Error's cause).
func storeReason(err error) string {
	var path *fs.PathError
	if errors.As(err, &path) {
		return path.Err.Error()
	}
	var store *hostkey.Error
	if errors.As(err, &store) && store.Err != nil {
		return store.Err.Error()
	}
	return errorcodes.Text(err)
}

// chosenKeys names, on each transport's host-key row, the code a run over
// it fails with on the key of the type it chooses (hostkey.KeyType of its
// host-key choice): host_key_changed when the store holds another key of
// that type, except under insecure, which accepts it; host_key_revoked
// when the store marks the key revoked, under every policy. A row that
// already names a fault keeps it.
func chosenKeys(r *Report, mode hostkey.Mode) {
	for i, t := range r.Transports {
		if t.Problem != "" || t.Refused != "" {
			continue
		}
		keyType := hostkey.KeyType(r.Choice(t, sshalgorithms.HostKey))
		for _, k := range r.HostKeys {
			switch {
			case k.Type != keyType:
			case k.State == hostkey.KeyRevoked:
				r.Transports[i].Refused = "host_key_revoked"
			case k.State == hostkey.KeyChanged && mode != hostkey.Insecure:
				r.Transports[i].Refused = "host_key_changed"
			}
		}
	}
}
