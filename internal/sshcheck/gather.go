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

// Target is a device as a run's draft resolves it.
type Target struct {
	// Name is the device's canonical name, the store's name for it.
	Name    string
	Address string
	Port    int
	// User is the user the login probe and --keys ask as: the user a run
	// logs in as, or the operator's login name when that is unknown.
	User string
	// UserUnknown is the code of why the user a run logs in as is
	// unknown; "" when it is known. --keys then asks nothing.
	UserUnknown string
	// Lists are the device's lists: its profile's, else the global ones.
	Lists sshalgorithms.Lists
}

// Options are what Read takes beside the device.
type Options struct {
	Config   configload.Snapshot
	Operator credentials.Operator
	// Policy is the host-key policy's mode and store. Judge reads the
	// store and never writes it.
	Policy hostkey.Policy
	// Keys is --keys: ask the device about the operator's keys.
	Keys bool
	// Timeout bounds each read of the device.
	Timeout time.Duration
	// Ask is what each OpenSSH answers (systemssh.AskEachOnce), asked once
	// for the check.
	Ask func(binary string) (sshalgorithms.Methods, []error)
	// Debug receives the --debug lines; nil for none.
	Debug  func(string)
	Probes Probes
}

// Probes are Read's reads of the device: Real's in a run, a test's own
// in a test.
type Probes struct {
	ReadOffer    func(ctx context.Context, address string, port int, timeout time.Duration) (Offer, error)
	ScanHostKeys func(ctx context.Context, address string, port int, deviceHostKey, prohibit []string, timeout time.Duration) ([]hostkey.Presented, []native.Unread)
	LoginOffer   func(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (systemssh.Login, error)
	KeysTaken    func(ctx context.Context, address string, port int, user string, paths, prohibit []string, timeout time.Duration) []native.KeyAnswer
}

// Real are the probes of a run.
func Real() Probes {
	return Probes{ReadOffer: ReadOffer, ScanHostKeys: native.ScanHostKeys, LoginOffer: systemssh.LoginOffer, KeysTaken: native.KeysTaken}
}

// Reading is one device's reads (Read), before the store judges them
// (Judge). The store can change between the two: --enroll and --replace
// write it, and Judge reads it again.
type Reading struct {
	// target is the device read.
	target Target
	// presented are the host keys the device presented, in its order.
	presented []hostkey.Presented
	// report is what was read, its store parts empty: each transport's
	// offer before the store narrows its host keys.
	report Report
	// policies are each transport's host-key policy, in report.Transports'
	// order; a transport with a problem has none.
	policies []hostkey.Policy
	policy   hostkey.Policy
	debug    func(string)
}

// Gather reads the device (Read) and judges what it read against the
// store (Judge).
func Gather(ctx context.Context, t Target, o Options) Report {
	return Read(ctx, t, o).Judge()
}

// Read reads the device in turn: its offer (a failure ends the check
// there), each transport's offer to it, its host keys, what OpenSSH learns
// of its login, and with o.Keys its answer for each of the operator's
// keys. Every read offers every method a transport implements less karvi's
// and the site's prohibited names; none sends a key's signature or a
// password. The store is not read here.
func Read(ctx context.Context, t Target, o Options) Reading {
	debug := o.Debug
	if debug == nil {
		debug = func(string) {}
	}
	g := Reading{target: t, policy: o.Policy, debug: debug}
	r := Report{Device: hostkey.Identity(t.Name, t.Port), Address: net.JoinHostPort(t.Address, strconv.Itoa(t.Port)), User: t.User, UserUnknown: t.UserUnknown, KeysAsked: o.Keys}
	debug(fmt.Sprintf("ssh check target=%q address=%s port=%d user=%q host_key_policy=%s known_hosts=%s", t.Name, t.Address, t.Port, t.User, o.Policy.Mode, o.Policy.KnownHostsFile))
	offer, err := o.Probes.ReadOffer(ctx, t.Address, t.Port, o.Timeout)
	if err != nil {
		debug(fmt.Sprintf("ssh check target=%q offer error=%q", t.Name, err.Error()))
		r.Failed = err.Error()
		g.report = r
		return g
	}
	r.Offer = offer
	debug(fmt.Sprintf("ssh check target=%q offer version=%q %s", t.Name, offer.Version, offer.Lists.Describe()))
	prohibit := o.Config.SSHAlgorithmsProhibit()

	nativeT, nativeP := Transport{Name: "native"}, hostkey.Policy{}
	if offered, err := native.Offered(t.Lists, prohibit); err != nil {
		nativeT.Problem = sshmethods.FirstWords("native", err)
	} else {
		nativeT.Offered, nativeP = offered, native.HostKeyPolicy(o.Policy, prohibit)
	}
	systemT, systemP, binary := Transport{Name: "system"}, hostkey.Policy{}, ""
	var m sshalgorithms.Methods
	var failed []error
	if selection, err := transportselect.Resolve(o.Config, "command", transportselect.KindSystem); err != nil {
		systemT.Problem = sshmethods.Unusable(err)
	} else {
		binary = selection.Binary
		m, failed = o.Ask(binary)
		for _, f := range failed {
			debug(fmt.Sprintf("ssh check target=%q system query failed error=%q", t.Name, f.Error()))
		}
		if offered, err := systemssh.Offer(o.Config, m, t.Lists); err != nil {
			systemT.Problem = sshmethods.FirstWords("system", err)
		} else {
			systemT.Offered, systemP = offered, systemssh.HostKeyPolicy(o.Policy, o.Config, m)
		}
	}
	r.Transports, g.policies = []Transport{nativeT, systemT}, []hostkey.Policy{nativeP, systemP}
	for _, tr := range r.Transports {
		debug(fmt.Sprintf("ssh check target=%q %s offer problem=%q %s", t.Name, tr.Name, tr.Problem, tr.Offered.Describe()))
	}

	g.presented, r.Unread = o.Probes.ScanHostKeys(ctx, t.Address, t.Port, offer.Lists[sshalgorithms.HostKey], prohibit, o.Timeout)
	debug(fmt.Sprintf("ssh check target=%q host keys presented=%d unread=%d", t.Name, len(g.presented), len(r.Unread)))

	if binary == "" {
		r.Login.Problem = "OpenSSH " + systemT.Problem
	} else if login, err := o.Probes.LoginOffer(ctx, o.Config, binary, m, failed, t.Address, t.Port, t.User, prohibit, o.Timeout); err != nil {
		debug(fmt.Sprintf("ssh check target=%q login error=%q", t.Name, err.Error()))
		r.Login.Problem = loginFailure(err)
	} else {
		r.Login = Login{Methods: login.Methods, SigAlgs: login.SigAlgs}
	}

	if o.Keys {
		r.Keys = keys(ctx, t, o, prohibit)
	}
	g.report = r
	return g
}

// Judge is the report of what g read, judged against the store as it is
// now: each transport's host-key offer as the store narrows it and the
// code a run over it would fail with, and the host keys against the
// store. A store a run would refuse (hostkey.CheckStore), or one that
// cannot be read, compares no key. A device not read is its failure
// alone.
func (g Reading) Judge() Report {
	r := g.report
	if r.Failed != "" {
		return r
	}
	device := r.Offer.Lists[sshalgorithms.HostKey]
	r.Transports = slices.Clone(r.Transports)
	for i, t := range r.Transports {
		if t.Problem == "" {
			r.Transports[i].HostKeyOffer = t.Offered[sshalgorithms.HostKey]
			r.Transports[i].Offered, r.Transports[i].Refused = narrowed(t.Offered.Clone(), g.policies[i], r.Device, device)
		}
	}
	var rows []hostkey.KeyRow
	err := hostkey.CheckStore(g.policy)
	if err == nil {
		rows, err = hostkey.Compare(g.policy, g.target.Name, g.target.Port, g.presented)
	}
	if err != nil {
		r.StoreCode = errorcodes.Of(errorcodes.Ensure(err, "host_key_trust_store_unavailable"))
		r.StoreFailed = r.StoreCode + ": " + storeReason(err)
	} else {
		// A stored type the device offers but the scan did not read is not
		// gone: it shows as not read.
		for _, k := range rows {
			r.Stored = r.Stored || k.State == hostkey.KeyOK || k.State == hostkey.KeyChanged || k.State == hostkey.KeyGone
			if k.State != hostkey.KeyGone || !slices.ContainsFunc(r.Unread, func(u native.Unread) bool { return u.Type == k.Type }) {
				r.HostKeys = append(r.HostKeys, k)
			}
		}
		chosenKeys(&r, g.policy.Mode)
	}
	for _, tr := range r.Transports {
		g.debug(fmt.Sprintf("ssh check target=%q %s host keys refused=%q offered=%s", g.target.Name, tr.Name, tr.Refused, strings.Join(tr.Offered[sshalgorithms.HostKey], ",")))
	}
	g.debug(fmt.Sprintf("ssh check target=%q store rows=%d store_error=%q", g.target.Name, len(r.HostKeys), r.StoreFailed))
	return r
}

// narrowed is offered, the transport's own copy, with its host-key list
// as the store narrows it for the device (Policy.HostKeyAlgorithms), and
// the code a run over the transport would fail with on host keys, ""
// for none: the store's refusal (the list is then empty); under secure, a
// device the transport reads no stored key of, host_key_not_enrolled; a
// narrowed list the device's host-key list holds none of, the code
// hostkey.TypesNotOffered gives at a run: ssh_algorithm_negotiation_failed
// when the device offers a method of a stored type, else host_key_changed.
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
		return offered, errorcodes.Of(hostkey.TypesNotOffered(policy, identity, hostKeys, device))
	}
	return offered, ""
}

// keys are the operator's keys (sshmethods.Keys) and the device's answer
// for each: one planning skips keeps planning's reason and is not asked
// about; the device is asked about the others as t.User. With the user
// unknown none is asked about: each is skipped, user unknown.
func keys(ctx context.Context, t Target, o Options, prohibit []string) []Key {
	files := sshmethods.Keys(o.Config, o.Operator)
	var paths []string
	for _, f := range files {
		if f.Skipped == "" {
			paths = append(paths, f.Path)
		}
	}
	answers := map[string]native.KeyAnswer{}
	if len(paths) > 0 && t.UserUnknown == "" {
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
		if t.UserUnknown != "" {
			out = append(out, Key{Shown: f.Shown, Answer: "skipped", Why: userUnknown})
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
