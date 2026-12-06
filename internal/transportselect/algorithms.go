package transportselect

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
)

// validateAlgorithmNames refuses a configured SSH algorithm name that no
// transport on this host implements: native's names (x/crypto), else those
// of the OpenSSH of each system slot (systemSlots), asked (ssh -Q) only
// for a name native lacks, one slot at a time until one implements it. A
// name in ssh-algorithms.prohibit may be of any list, and one karvi
// prohibits already is accepted there. When a slot's OpenSSH cannot be
// found, run, or asked, and no other slot implements the name, the
// refusal names that slot's failure, never that the name is unknown.
func validateAlgorithmNames(cfg configload.Snapshot) error {
	nativeMethods := native.Methods()
	var slots []*systemSlot
	for _, list := range cfg.ConfiguredSSHAlgorithms() {
		kinds, what := []sshalgorithms.Kind{list.Kind}, "a "+list.Kind.Label()+" algorithm"
		if list.Kind == "" {
			kinds, what = sshalgorithms.Kinds, "an algorithm"
		}
		for _, name := range list.Names {
			if list.Kind == "" && sshalgorithms.ProhibitedAnyKind(name) {
				continue
			}
			if slices.ContainsFunc(kinds, func(k sshalgorithms.Kind) bool { return nativeMethods.Implements(k, name) }) {
				continue
			}
			if slots == nil {
				slots = systemSlots(cfg)
			}
			implemented, failure := false, error(nil)
			for _, slot := range slots {
				lists, failed := slot.implemented(cfg)
				if slices.ContainsFunc(kinds, func(k sshalgorithms.Kind) bool { return slices.Contains(lists[k], name) }) {
					implemented = true
					break
				}
				for _, k := range kinds {
					if failure == nil {
						failure = failed[k]
					}
				}
			}
			if implemented {
				continue
			}
			if failure != nil {
				failure = errorcodes.Ensure(failure, "transport_system_query_failed")
				return &configload.Error{Code: errorcodes.Of(failure), Message: fmt.Sprintf("cannot check %q: native lacks it, and %s", name, errorcodes.Text(failure)), Key: list.Key, Source: list.Source}
			}
			return &configload.Error{Code: "config_ssh_algorithm_unknown", Message: fmt.Sprintf("%q is not %s any SSH transport implements", name, what), Key: list.Key, Source: list.Source}
		}
	}
	return nil
}

// systemSlot is a slot that runs an OpenSSH, asked at most once.
type systemSlot struct {
	selector string
	asked    bool
	lists    sshalgorithms.Lists
	failed   map[sshalgorithms.Kind]error
}

// systemSlots are the slots that run an OpenSSH: ssh.transports.system,
// then each exec: slot by name.
func systemSlots(cfg configload.Snapshot) []*systemSlot {
	var custom []string
	for selector, value := range cfg.Prefix("ssh.transports") {
		if text, _ := value.(string); selector != KindSystem && strings.HasPrefix(strings.TrimSpace(text), "exec:") {
			custom = append(custom, selector)
		}
	}
	sort.Strings(custom)
	slots := []*systemSlot{{selector: KindSystem}}
	for _, selector := range custom {
		slots = append(slots, &systemSlot{selector: selector})
	}
	return slots
}

// implemented is what the slot's OpenSSH implements, asked with the
// environment the transport gives ssh, and each kind it could not be asked
// about: every kind when the executable cannot be found.
func (s *systemSlot) implemented(cfg configload.Snapshot) (sshalgorithms.Lists, map[sshalgorithms.Kind]error) {
	if s.asked {
		return s.lists, s.failed
	}
	s.asked = true
	selection, err := resolveAlias(cfg, s.selector)
	if err != nil {
		s.failed = map[sshalgorithms.Kind]error{}
		for _, k := range sshalgorithms.Kinds {
			s.failed[k] = err
		}
		return nil, s.failed
	}
	s.lists, s.failed = systemssh.Implemented(cfg, selection.Binary)
	return s.lists, s.failed
}
