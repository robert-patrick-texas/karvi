package configload

import (
	"maps"
	"slices"

	"github.com/robert-patrick-texas/karvi/internal/matching"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// SSHAlgorithms is the global algorithm lists of [ssh-algorithms]; a
// snapshot that holds none (not loaded from the registry) has karvi's
// ranked lists.
func (s Snapshot) SSHAlgorithms() sshalgorithms.Lists {
	out := sshalgorithms.Ranked()
	for _, k := range sshalgorithms.Kinds {
		if list := s.Strings("ssh-algorithms." + string(k)); len(list) > 0 {
			out[k] = list
		}
	}
	return out
}

// SSHAlgorithmsProhibit is ssh-algorithms.prohibit: the names, of any
// kind, that the site prohibits beside karvi's own.
func (s Snapshot) SSHAlgorithmsProhibit() []string {
	return s.Strings("ssh-algorithms.prohibit")
}

// SelectSSHAlgorithms is a device's lists: the profile of the
// [[ssh-algorithms-map]] rule that selects it, else the global lists.
func (s Snapshot) SelectSSHAlgorithms(f matching.Fields) (sshalgorithms.Selection, error) {
	return sshalgorithms.Select(s.SSHAlgorithms(), s.NamedTables("ssh-algorithms-profile"), s.IndexedTables("ssh-algorithms-map"), f)
}

// SSHAlgorithmList is one algorithm list the configuration sets: its key,
// its kind ("" for ssh-algorithms.prohibit, whose names may be of any
// kind), its names, and where it is set.
type SSHAlgorithmList struct {
	Key    string
	Kind   sshalgorithms.Kind
	Names  []string
	Source SourceRef
}

// ConfiguredSSHAlgorithms are the algorithm lists the configuration sets,
// not karvi's defaults: ssh-algorithms.prohibit, each global list, then
// each profile's lists, profiles by name, lists in Kinds order.
func (s Snapshot) ConfiguredSSHAlgorithms() []SSHAlgorithmList {
	var out []SSHAlgorithmList
	add := func(key string, kind sshalgorithms.Kind) {
		if v, ok := s.Values[key]; ok && v.Source.Layer != "builtin" {
			out = append(out, SSHAlgorithmList{Key: key, Kind: kind, Names: matching.Values(v.Data), Source: v.Source})
		}
	}
	add("ssh-algorithms.prohibit", "")
	for _, k := range sshalgorithms.Kinds {
		add("ssh-algorithms."+string(k), k)
	}
	profiles := s.NamedTables("ssh-algorithms-profile")
	for _, name := range slices.Sorted(maps.Keys(profiles)) {
		for _, k := range sshalgorithms.Kinds {
			add("ssh-algorithms-profile."+name+"."+string(k), k)
			add("ssh-algorithms-profile."+name+"."+string(k)+"-append", k)
		}
	}
	return out
}
