package transportselect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// fakeOpenSSH writes a stand-in for the system transport's OpenSSH, named
// ssh in a folder of its own: ssh -Q kex lists the two sntrup761 names
// beside curve25519-sha256, ssh -Q mac lists umac-128@openssh.com beside
// hmac-sha1, and nothing else answers. It logs each call to calls beside
// it, and runs no other command, so a PATH of its folder alone serves.
func fakeOpenSSH(t *testing.T) (bin, calls string) {
	t.Helper()
	dir := t.TempDir()
	bin, calls = filepath.Join(dir, "ssh"), filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho \"$*\" >>\"${0%/*}/calls\"\ncase \"$1 $2\" in\n" +
		"  \"-Q kex\") printf 'curve25519-sha256\\nsntrup761x25519-sha512\\nsntrup761x25519-sha512@openssh.com\\n' ;;\n" +
		"  \"-Q mac\") printf 'hmac-sha1\\numac-128@openssh.com\\n' ;;\n" +
		"esac\nexit 0\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, calls
}

// standIn writes script as an OpenSSH stand-in named ssh, in a folder of
// its own, and returns its path.
func standIn(t *testing.T, script string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// loadChecked loads sets and checks the configured transports, as config
// check and every activity do.
func loadChecked(t *testing.T, sets ...string) error {
	t.Helper()
	cfg, err := configload.Load(configload.Options{HomeDir: t.TempDir(), SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		return err
	}
	return ValidateConfigured(cfg)
}

// TestSSHAlgorithmNamesChecked: a configured name, in a global list, a
// profile's list, or ssh-algorithms.prohibit, is refused when neither
// transport implements it: native's from x/crypto, system's from the
// OpenSSH that ssh.transports.system names (here a stand-in, named by its
// path or found on PATH by "default"). A name karvi prohibits may stand in
// prohibit.
func TestSSHAlgorithmNamesChecked(t *testing.T) {
	bin, _ := fakeOpenSSH(t)
	system := fmt.Sprintf("ssh.transports.system=%q", bin)
	for _, tc := range []struct {
		name, set, key, message string
	}{
		{"unknown cipher", `ssh-algorithms.ciphers=["aes256-gcm"]`, "ssh-algorithms.ciphers", `"aes256-gcm" is not a cipher algorithm any SSH transport implements`},
		{"a made-up key exchange", `ssh-algorithms.kex=["curve25519-sha256", "made-up-kex@example.com"]`, "ssh-algorithms.kex", ""},
		{"a cipher in kex", `ssh-algorithms.kex=["aes256-ctr"]`, "ssh-algorithms.kex", ""},
		{"profile unknown", `ssh-algorithms-profile.old.macs=["made-up-mac@example.com"]`, "ssh-algorithms-profile.old.macs", ""},
		{"profile append unknown", `ssh-algorithms-profile.old.kex-append=["made-up-kex@example.com"]`, "ssh-algorithms-profile.old.kex-append", ""},
		{"a typo in prohibit", `ssh-algorithms.prohibit=["hmac-sha1", "hmac-shaa1"]`, "ssh-algorithms.prohibit", `"hmac-shaa1" is not an algorithm any SSH transport implements`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := loadChecked(t, system, tc.set)
			var ce *configload.Error
			if !errors.As(err, &ce) || ce.Code != "config_ssh_algorithm_unknown" || ce.Key != tc.key || (tc.message != "" && ce.Message != tc.message) || ce.Source.Layer != "set" {
				t.Fatalf("err=%v, want config_ssh_algorithm_unknown at %q %s", err, tc.key, tc.message)
			}
		})
	}
	valid := []string{
		`ssh-algorithms.kex=["sntrup761x25519-sha512", "curve25519-sha256"]`, `ssh-algorithms.host-key=["ssh-mldsa-87", "ssh-ed25519"]`,
		`ssh-algorithms-profile.old.macs-append=["umac-128@openssh.com"]`, `ssh-algorithms-profile.old.ciphers=["aes128-cbc"]`,
		`ssh-algorithms.prohibit=["sntrup761x25519-sha512@openssh.com", "hmac-sha1", "ssh-dss", "3des-cbc", "ssh-ed25519-cert-v01@openssh.com"]`,
	}
	if err := loadChecked(t, append([]string{system}, valid...)...); err != nil {
		t.Fatalf("valid configuration refused: %v", err)
	}
	// "default" is the ssh on PATH.
	t.Setenv("PATH", filepath.Dir(bin))
	if err := loadChecked(t, append([]string{`ssh.transports.system="default"`}, valid...)...); err != nil {
		t.Fatalf("default: %v", err)
	}
}

// TestSSHAlgorithmNamesNativeFirst: a name native implements, one its own
// defaults send among them (curve25519-sha256@libssh.org), runs no ssh.
func TestSSHAlgorithmNamesNativeFirst(t *testing.T) {
	bin, calls := fakeOpenSSH(t)
	err := loadChecked(t, fmt.Sprintf("ssh.transports.system=%q", bin), `ssh-algorithms.kex=["curve25519-sha256@libssh.org", "mlkem768x25519-sha256"]`,
		`ssh-algorithms-profile.old.ciphers-append=["aes128-cbc"]`, `ssh-algorithms.prohibit=["ssh-rsa", "hmac-sha1"]`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(calls); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ssh ran for native's names: %v", err)
	}
}

// TestSSHAlgorithmNamesAnyOpenSSH: a name native lacks is accepted when
// the OpenSSH of any system slot implements it: ssh.transports.system's or
// an exec: slot's. A slot that cannot be asked does not stop a name another
// implements. When none implements a name, the refusal names the first
// slot that could not be asked. A slot mapped to "default" runs no OpenSSH
// and is not asked.
func TestSSHAlgorithmNamesAnyOpenSSH(t *testing.T) {
	const brokenScript = "#!/bin/sh\necho 'ssh: error while loading shared libraries: libcrypto.so.3' >&2\nexit 127\n"
	system, _ := fakeOpenSSH(t) // umac-128@openssh.com, not umac-128-etm
	alt := standIn(t, "#!/bin/sh\n[ \"$1 $2\" = \"-Q mac\" ] && printf 'hmac-sha1\\numac-128-etm@openssh.com\\n'\nexit 0\n")
	broken, broken2 := standIn(t, brokenScript), standIn(t, brokenScript)
	slot := func(name, bin string) string { return fmt.Sprintf("ssh.transports.%s=%q", name, "exec:"+bin) }
	withSystem := fmt.Sprintf("ssh.transports.system=%q", system)
	const etm, madeUp = `ssh-algorithms-profile.p.macs=["umac-128-etm@openssh.com"]`, `ssh-algorithms-profile.p.macs=["made-up-mac@example.com"]`
	for _, tc := range []struct {
		name string
		sets []string
		code string
		part string
	}{
		{"an exec: slot implements it", []string{withSystem, slot("alt", alt), etm}, "", ""},
		{"beside a slot that cannot be asked", []string{withSystem, slot("a-bad", broken), slot("alt", alt), etm}, "", ""},
		{"system cannot be asked", []string{fmt.Sprintf("ssh.transports.system=%q", broken), slot("alt", alt), etm}, "", ""},
		{"no slot implements it", []string{withSystem, etm}, "config_ssh_algorithm_unknown", `"umac-128-etm@openssh.com" is not a MAC algorithm any SSH transport implements`},
		{"none implements it", []string{withSystem, slot("alt", alt), madeUp}, "config_ssh_algorithm_unknown", `"made-up-mac@example.com" is not a MAC algorithm`},
		{"none that answered implements it", []string{withSystem, slot("alt", alt), slot("a-bad", broken), madeUp}, "transport_system_query_failed",
			`cannot check "made-up-mac@example.com": native lacks it, and ` + broken + " -Q mac failed: exit status 127: ssh: error while loading shared libraries"},
		{"none can be asked", []string{fmt.Sprintf("ssh.transports.system=%q", broken), slot("a-bad", broken2), madeUp}, "transport_system_query_failed",
			"native lacks it, and " + broken + " -Q mac failed"},
		{"a slot mapped to default", []string{withSystem, `ssh.transports.spare="default"`, madeUp}, "config_ssh_algorithm_unknown",
			`"made-up-mac@example.com" is not a MAC algorithm any SSH transport implements`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := loadChecked(t, tc.sets...)
			if tc.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			var ce *configload.Error
			if !errors.As(err, &ce) || ce.Code != tc.code || ce.Key != "ssh-algorithms-profile.p.macs" || !strings.Contains(ce.Message, tc.part) {
				t.Fatalf("err=%v, want %s naming %q", err, tc.code, tc.part)
			}
		})
	}
}

// TestSSHAlgorithmNamesSlotRuns: the check asks ssh.transports.system,
// then each exec: slot in name order, one slot at a time, and stops at the
// first that has the name: no slot after it runs. A slot is asked once
// for all the names of a load, and slots on one OpenSSH share its answers.
// Each stand-in writes its label to one log for each ssh -Q it runs. The
// configuration's map order is random: three loads of seven exec: slots,
// each load with new stand-ins, make an order other than by name show.
func TestSSHAlgorithmNamesSlotRuns(t *testing.T) {
	const answers = "[ \"$1 $2\" = \"-Q mac\" ] && printf 'hmac-sha1\\numac-128@openssh.com\\numac-128-etm@openssh.com\\n'\nexit 0\n"
	slot := func(name, bin string) string { return fmt.Sprintf("ssh.transports.%s=%q", name, "exec:"+bin) }
	for range 3 {
		runs := filepath.Join(t.TempDir(), "runs")
		logged := func(label, rest string) string {
			return standIn(t, fmt.Sprintf("#!/bin/sh\necho \"%s $1 $2\" >>'%s'\n%s", label, runs, rest))
		}
		lacks := logged("lacks", "[ \"$1 $2\" = \"-Q mac\" ] && printf 'hmac-sha1\\n'\nexit 0\n")
		sets := []string{fmt.Sprintf("ssh.transports.system=%q", lacks), slot("a-same", lacks),
			`ssh-algorithms-profile.p.macs=["umac-128-etm@openssh.com", "umac-128@openssh.com"]`}
		for _, name := range []string{"b-bad", "c-bad", "d-bad", "e-bad"} {
			sets = append(sets, slot(name, logged(name, "exit 127\n")))
		}
		for _, name := range []string{"f-has", "g-later", "h-later"} {
			sets = append(sets, slot(name, logged(name, answers)))
		}
		if err := loadChecked(t, sets...); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(runs)
		if err != nil {
			t.Fatal(err)
		}
		// Each slot asked is one LABEL:N, N the ssh -Q it ran; a-same runs
		// none, as system has asked its OpenSSH.
		var asked []string
		last, n := "", 0
		for line := range strings.Lines(string(data)) {
			label, _, _ := strings.Cut(line, " ")
			if label != last && n > 0 {
				asked = append(asked, fmt.Sprintf("%s:%d", last, n))
				n = 0
			}
			last, n = label, n+1
		}
		asked = append(asked, fmt.Sprintf("%s:%d", last, n))
		if got, want := strings.Join(asked, " "), "lacks:4 b-bad:4 c-bad:4 d-bad:4 e-bad:4 f-has:4"; got != want {
			t.Fatalf("slots asked %s, want %s; runs:\n%s", got, want, data)
		}
	}
}

// TestSSHAlgorithmNamesWithoutOpenSSH: when the OpenSSH that
// ssh.transports.system names cannot be found, run, or asked, a name native
// lacks is refused with what failed: the executable and why, never as a bad
// name. A name native implements needs no OpenSSH.
func TestSSHAlgorithmNamesWithoutOpenSSH(t *testing.T) {
	const sntrup = `ssh-algorithms.kex=["sntrup761x25519-sha512"]`
	refused := func(t *testing.T, err error, code, key string, parts ...string) {
		t.Helper()
		var ce *configload.Error
		if !errors.As(err, &ce) || ce.Code != code || ce.Key != key {
			t.Fatalf("err=%v, want %s at %s", err, code, key)
		}
		for _, part := range parts {
			if !strings.Contains(ce.Message, part) {
				t.Fatalf("message %q lacks %q", ce.Message, part)
			}
		}
	}
	t.Run("no ssh on PATH", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		refused(t, loadChecked(t, sntrup), "transport_system_executable_unavailable", "ssh-algorithms.kex", `"sntrup761x25519-sha512"`, `ssh.transports.system="ssh"`, "executable file not found")
		refused(t, loadChecked(t, `ssh-algorithms.prohibit=["umac-128@openssh.com"]`), "transport_system_executable_unavailable", "ssh-algorithms.prohibit", `"umac-128@openssh.com"`)
		if err := loadChecked(t, `ssh-algorithms.kex=["mlkem768x25519-sha256"]`, `ssh-algorithms.prohibit=["ssh-rsa", "3des-cbc"]`); err != nil {
			t.Fatalf("native's names: %v", err)
		}
	})
	t.Run("a typo in ssh.transports.system", func(t *testing.T) {
		typo := filepath.Join(t.TempDir(), "opensssh", "bin", "ssh")
		err := loadChecked(t, fmt.Sprintf("ssh.transports.system=%q", typo), sntrup)
		if errorcodes.Of(err) != "transport_system_executable_unavailable" || !strings.Contains(err.Error(), typo) {
			t.Fatalf("typo: %v", err)
		}
	})
	t.Run("ssh -Q fails", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "ssh")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 'ssh: error while loading shared libraries: libcrypto.so.3' >&2\nexit 127\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		refused(t, loadChecked(t, fmt.Sprintf("ssh.transports.system=%q", bin), sntrup), "transport_system_query_failed", "ssh-algorithms.kex",
			`"sntrup761x25519-sha512"`, bin+" -Q kex failed: exit status 127: ssh: error while loading shared libraries: libcrypto.so.3")
	})
}

// TestSSHAlgorithmNamesAskWithTheChildEnvironment: the check's ssh -Q runs
// with the environment the system transport gives ssh: the
// child-environment allow-list, not this process's whole environment.
func TestSSHAlgorithmNamesAskWithTheChildEnvironment(t *testing.T) {
	t.Setenv("KARVI_TEST_ALLOWED", "kept")
	t.Setenv("KARVI_TEST_DENIED", "dropped")
	bin := filepath.Join(t.TempDir(), "ssh")
	script := "#!/bin/sh\nenv >\"${0%/*}/env.$1$2\"\n[ \"$1 $2\" = \"-Q kex\" ] && printf 'curve25519-sha256\\nsntrup761x25519-sha512\\n'\nexit 0\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	err := loadChecked(t, fmt.Sprintf("ssh.transports.system=%q", bin), `ssh-algorithms.kex=["sntrup761x25519-sha512"]`, `security.child-environment-allowlist=["KARVI_TEST_ALLOWED"]`)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(bin), "env.-Qkex"))
	if env := "\n" + string(data); err != nil || !strings.Contains(env, "\nKARVI_TEST_ALLOWED=kept\n") || strings.Contains(env, "KARVI_TEST_DENIED") {
		t.Fatalf("ssh -Q kex environment: %v\n%s", err, data)
	}
}
