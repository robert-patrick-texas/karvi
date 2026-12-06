package sshmethods

import (
	"errors"
	"io/fs"
	"os/exec"
	"strings"

	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/operatorkeys"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/internal/transportselect"
)

// Gather asks each transport about cfg's global lists and the operator's
// keys (Keys): native in this process, and the OpenSSH of
// ssh.transports.system as a session asks it, with ssh -V and ssh-keygen
// -y besides. A key planning skips is asked about no further.
func Gather(cfg configload.Snapshot, operator credentials.Operator) Report {
	r := Report{Lists: cfg.SSHAlgorithms(), Prohibit: cfg.SSHAlgorithmsProhibit(), Keys: Keys(cfg, operator)}
	r.Transports = []Transport{nativeColumn(r), systemColumn(cfg, r)}
	return r
}

// Keys are the files of ssh.identities in order, judged as planning
// judges them (operatorkeys.Judge): an absent file is left out, and a
// skipped one keeps planning's reason. karvi ssh check asks the device
// about the same keys.
func Keys(cfg configload.Snapshot, operator credentials.Operator) []Key {
	var keys []Key
	rules := credentialbackend.OperatorKeyRules(cfg, operator)
	// The load made each path absolute; a path under the home is shown
	// with ~/ again, as the default list writes it.
	for _, shown := range cfg.Strings("ssh.identities") {
		judged := operatorkeys.Judge(rules, []string{shown})
		switch {
		case len(judged.Keys) == 1:
			keys = append(keys, Key{Shown: homeShort(shown, operator.Home), Path: judged.Keys[0].Path})
		case len(judged.Skipped) == 1:
			keys = append(keys, Key{Shown: homeShort(shown, operator.Home), Path: judged.Skipped[0].Path, Skipped: judged.Skipped[0].Reason})
		}
	}
	return keys
}

// homeShort is path with home written ~, when path lies under it.
func homeShort(path, home string) string {
	if home == "" || home == "/" {
		return path
	}
	if rest, ok := strings.CutPrefix(path, strings.TrimSuffix(home, "/")+"/"); ok {
		return "~/" + rest
	}
	return path
}

// nativeColumn is native's column: x/crypto's names, a session's offer,
// and the keys as a session reads them.
func nativeColumn(r Report) Transport {
	t := Transport{Name: "native", Version: native.Library(), Implemented: native.Methods().Implemented, Keys: map[string]KeyAnswer{}}
	offered, err := native.Offered(r.Lists, r.Prohibit)
	if err != nil {
		t.Problem = FirstWords(t.Name, err)
	} else {
		t.Offered = offered
	}
	for _, k := range r.Keys {
		if k.Skipped != "" {
			continue
		}
		t.Keys[k.Path] = KeyAnswer{Answer: Yes}
		if why := native.KeyPassed(k.Path); why != "" {
			t.Keys[k.Path] = KeyAnswer{Answer: No, Why: why}
		}
	}
	return t
}

// systemColumn is the configured OpenSSH's column. One that cannot be
// found or run has no version, offer, or key answers, only its problem;
// one whose ssh -Q or ssh -G fails names the first failure, and its offer
// is still a session's.
func systemColumn(cfg configload.Snapshot, r Report) Transport {
	t := Transport{Name: "system"}
	selection, err := transportselect.Resolve(cfg, "command", transportselect.KindSystem)
	if err != nil {
		t.Problem = Unusable(err)
		return t
	}
	binary := selection.Binary
	if t.Version = systemssh.Version(cfg, binary); t.Version == "" {
		t.Version = "version unknown"
	}
	implemented, offered, failed, err := systemssh.Offered(cfg, binary, r.Lists)
	t.Implemented = implemented
	var problems []string
	if len(failed) > 0 {
		problems = append(problems, FirstWords(t.Name, failed[0]))
	}
	if err != nil {
		problems = append(problems, FirstWords(t.Name, err))
	} else {
		t.Offered = offered
	}
	t.Problem = strings.Join(problems, "; ")
	t.Keys = map[string]KeyAnswer{}
	for _, k := range r.Keys {
		if k.Skipped != "" {
			continue
		}
		switch loads, asked, why := systemssh.LoadsKey(cfg, binary, k.Path); {
		case loads:
			t.Keys[k.Path] = KeyAnswer{Answer: Yes}
		case asked:
			t.Keys[k.Path] = KeyAnswer{Answer: No, Why: why}
		default:
			t.Keys[k.Path] = KeyAnswer{Answer: NotAsked, Why: why}
		}
	}
	return t
}

// Unusable is why the configured OpenSSH cannot be used, in few words.
func Unusable(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, exec.ErrNotFound):
		return "not found"
	case errorcodes.Of(err) == "transport_executable_not_regular":
		return "not a regular file"
	case errorcodes.Of(err) == "transport_executable_not_executable":
		return "not executable"
	}
	return FirstWords("system", err)
}

// FirstWords is err's text up to its first ": ", which names the failure
// before its detail, without a leading transport name.
func FirstWords(transport string, err error) string {
	text, _, _ := strings.Cut(errorcodes.Text(err), ": ")
	return strings.TrimPrefix(text, transport+" ")
}
