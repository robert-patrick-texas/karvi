package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
)

// helperEnv, set to 1 in a child's environment, makes the test binary the
// command: TestMain runs main, which reads the child's arguments.
const helperEnv = "KARVI_FAKE_DEVICE_TEST_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// TestFlagsSetTheOptions: each flag `karvi ssh check`'s suites use reaches
// its option, and the host key file holds the one seed every key comes
// from, made when absent and read after.
func TestFlagsSetTheOptions(t *testing.T) {
	seedFile := filepath.Join(t.TempDir(), "hostkey")
	opts, err := parse([]string{
		"-host-key-file", seedFile,
		"-extra-host-keys", "rsa,mldsa65,mldsa44-ed25519",
		"-rekey-host-keys", "ed25519,rsa",
		"-host-key-algorithms", "ssh-mldsa-65,rsa-sha2-256,ssh-ed25519",
		"-pubkey-algorithms", "ssh-ed25519,rsa-sha2-512",
		"-kex", "mlkem768x25519-sha256",
		"-server-version", "SSH-2.0-Cisco-1.25",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opts.ExtraHostKeys, []string{"rsa", "mldsa65", "mldsa44-ed25519"}) {
		t.Errorf("extra host keys %q", opts.ExtraHostKeys)
	}
	if !slices.Equal(opts.RekeyHostKeys, []string{"ed25519", "rsa"}) {
		t.Errorf("rekeyed host keys %q", opts.RekeyHostKeys)
	}
	if !slices.Equal(opts.HostKeyAlgorithms, []string{"ssh-mldsa-65", "rsa-sha2-256", "ssh-ed25519"}) {
		t.Errorf("host key algorithms %q", opts.HostKeyAlgorithms)
	}
	if !slices.Equal(opts.PublicKeyAlgorithms, []string{"ssh-ed25519", "rsa-sha2-512"}) {
		t.Errorf("public key algorithms %q", opts.PublicKeyAlgorithms)
	}
	if !slices.Equal(opts.KeyExchanges, []string{"mlkem768x25519-sha256"}) {
		t.Errorf("key exchanges %q", opts.KeyExchanges)
	}
	if opts.ServerVersion != "SSH-2.0-Cisco-1.25" {
		t.Errorf("server version %q", opts.ServerVersion)
	}
	seed, err := os.ReadFile(seedFile)
	if err != nil || len(seed) != 32 || !slices.Equal(seed, opts.HostKeySeed) {
		t.Errorf("the seed file holds %x (%v), the options %x", seed, err, opts.HostKeySeed)
	}
	again, err := parse([]string{"-host-key-file", seedFile})
	if err != nil || !slices.Equal(again.HostKeySeed, seed) {
		t.Errorf("a restart read seed %x (%v), want %x", again.HostKeySeed, err, seed)
	}

	// The defaults: today's fake.
	opts, err = parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.HostKeyAlgorithms != nil || opts.PublicKeyAlgorithms != nil || opts.ExtraHostKeys != nil || opts.RekeyHostKeys != nil || opts.HostKeySeed != nil || opts.ServerVersion != "" || opts.NoPassword || opts.NoPublicKey || opts.NoKeyboardInteractive {
		t.Errorf("the defaults set an option: %+v", opts)
	}
	if opts.Username != "netops" || opts.Password != "pw" || opts.Enable != "en" {
		t.Errorf("the default login: %q %q %q", opts.Username, opts.Password, opts.Enable)
	}
	if _, err := parse([]string{"-no-such-flag"}); err == nil {
		t.Error("an unknown flag was taken")
	}
}

// TestNoMethodFlags: each -no-* flag turns off its own login method and no
// other.
func TestNoMethodFlags(t *testing.T) {
	for _, tc := range []struct {
		flag                string
		password, key, kbdi bool
	}{
		{"-no-password", true, false, false},
		{"-no-publickey", false, true, false},
		{"-no-keyboard-interactive", false, false, true},
	} {
		opts, err := parse([]string{tc.flag})
		if err != nil {
			t.Fatal(err)
		}
		if opts.NoPassword != tc.password || opts.NoPublicKey != tc.key || opts.NoKeyboardInteractive != tc.kbdi {
			t.Errorf("%s: password off %v, publickey off %v, keyboard-interactive off %v", tc.flag, opts.NoPassword, opts.NoPublicKey, opts.NoKeyboardInteractive)
		}
	}
}

// TestWriteLogins: the command writes each login record once, as "login: "
// and one JSON object, however often it looks at the log.
func TestWriteLogins(t *testing.T) {
	log := []fakedevice.Login{
		{Method: "none", User: "netops", Result: "refused"},
		{Method: "publickey", User: "netops", Key: "ssh-rsa", Fingerprint: "SHA256:abc", Result: "accepted"},
	}
	var b strings.Builder
	seen := writeLogins(&b, log, 0)
	seen = writeLogins(&b, log, seen)
	log = append(log, fakedevice.Login{Method: "publickey", User: "netops", Key: "ssh-rsa", Fingerprint: "SHA256:abc", Signature: true, Algorithm: "rsa-sha2-512", Result: "accepted"})
	seen = writeLogins(&b, log, seen)
	want := `login: {"method":"none","user":"netops","signature":false,"result":"refused"}
login: {"method":"publickey","user":"netops","key":"ssh-rsa","fingerprint":"SHA256:abc","signature":false,"result":"accepted"}
login: {"method":"publickey","user":"netops","key":"ssh-rsa","fingerprint":"SHA256:abc","signature":true,"algorithm":"rsa-sha2-512","result":"accepted"}
`
	if b.String() != want {
		t.Errorf("wrote\n%s\nwant\n%s", b.String(), want)
	}
	if seen != len(log) {
		t.Errorf("seen %d, want %d", seen, len(log))
	}
}

// TestExitCodes: the command exits 0 for help, 2 for a flag the flag
// package refuses, and 1 for another error, in parse or in Start. Each
// says why on stderr.
func TestExitCodes(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"-h"}, 0},
		{[]string{"-help"}, 0},
		{[]string{"-no-such-flag"}, 2},
		{[]string{"-port", "x"}, 2},
		{[]string{"-kbd-prompts", "x"}, 1},
		{[]string{"-persona", "x"}, 1},
	} {
		// The limit only ends a child that started to serve.
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], tc.args...)
		cmd.Env = append(os.Environ(), helperEnv+"=1")
		var stderr strings.Builder
		cmd.Stderr = &stderr
		err := cmd.Run()
		cancel()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tc.want || stderr.Len() == 0 {
			t.Errorf("%q: exit %d, want %d; stderr %q", tc.args, code, tc.want, stderr.String())
		}
	}
}
