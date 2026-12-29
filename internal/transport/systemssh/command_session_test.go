package systemssh

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/testdir"
	"github.com/robert-patrick-texas/karvi/platform"
)

func TestCommandModeUsesOneInteractiveShellAndBypassesControlMaster(t *testing.T) {
	home := t.TempDir()
	scratch := testdir.Short(t)
	bin := filepath.Join(home, "fake-ssh")
	logPath := bin + ".log"
	script := `#!/bin/sh
log="$0.log"
printf 'START:%s\n' "$*" >> "$log"
# The algorithm queries.
case "$1" in -Q|-G) exit 0 ;; esac
case " $* " in
  *" -O check "*|*" -M "*)
    printf 'FORBIDDEN-CONTROLMASTER\n' >> "$log"
    exit 97
    ;;
esac
case " $* " in
  *" ControlPath=none "*) : ;;
  *) printf 'MISSING-CONTROLPATH-NONE\n' >> "$log"; exit 98 ;;
esac
printf 'Model: Cisco C9300\r\n\r\nswitch01#'
while IFS= read -r line; do
  printf 'INPUT:%s\n' "$line" >> "$log"
  case "$line" in
    exit) exit 0 ;;
    'show clock')
      printf 'show clock\r\n01:20:19.849 EDT Thu Sep 10 2026\r\nswitch01#'
      ;;
    'show version')
      printf 'show version\r\nCisco IOS XE Software, Version 17.12\r\nswitch01#'
      ;;
    *)
      printf '%s\r\n%% Invalid input detected\r\nswitch01#' "$line"
      ;;
  esac
done
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	sets := []string{
		"ssh.include-user-config=false",
		"audit.journald-required=false",
		"execution.prompt-timeout=2s",
	}
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: sets})
	if err != nil {
		t.Fatal(err)
	}
	factory := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: scratch, ControlRoot: filepath.Join(home, "control"), AskpassPath: "/bin/true"}
	driver, err := factory.Open(context.Background(), platform.OpenRequest{
		Address: "192.0.2.10", Port: 22, Username: "operator",
		Definition: platform.Definition{Name: "cisco_ios"},
		Metadata:   map[string]string{"canonical_name": "switch01"},
		Password:   func(fn func([]byte) error) error { return fn([]byte("test-only")) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if err := driver.Prepare(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !driver.Usable() {
		t.Fatal("a prepared session must be usable")
	}
	first := driver.Execute(context.Background(), platform.Command{Text: "show clock"})
	second := driver.Execute(context.Background(), platform.Command{Text: "show version"})
	for i, result := range []platform.Result{first, second} {
		if result.Err != nil {
			t.Fatalf("command %d: %v", i+1, result.Err)
		}
		// The first command sent on the connection is not a reuse; the
		// second is.
		if result.ConnectionReused == nil || *result.ConnectionReused != (i > 0) {
			t.Fatalf("command %d connection_reused = %v, want %t", i+1, result.ConnectionReused, i > 0)
		}
		if result.Prompt != "switch01#" || result.PromptObserved == nil || !*result.PromptObserved {
			t.Fatalf("command %d prompt provenance = %q observed=%v", i+1, result.Prompt, result.PromptObserved)
		}
	}
	if got := string(first.Output); got != "01:20:19.849 EDT Thu Sep 10 2026\n" {
		t.Fatalf("first output = %q", got)
	}
	if got := string(second.Output); got != "Cisco IOS XE Software, Version 17.12\n" {
		t.Fatalf("second output = %q", got)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Count(text, "START:-F ") != 1 {
		t.Fatalf("OpenSSH session process count != 1:\n%s", text)
	}
	for _, query := range []string{"-Q kex", "-Q cipher", "-Q mac", "-Q HostKeyAlgorithms", "-G -F none -- example.invalid"} {
		if strings.Count(text, "START:"+query+"\n") != 1 {
			t.Fatalf("ssh %s not run once:\n%s", query, text)
		}
	}
	if strings.Contains(text, "FORBIDDEN-CONTROLMASTER") || strings.Contains(text, "MISSING-CONTROLPATH-NONE") {
		t.Fatalf("command path used an incompatible ControlMaster flow:\n%s", text)
	}
	if strings.Count(text, "INPUT:show ") != 2 {
		t.Fatalf("command count != 2:\n%s", text)
	}
}

// TestShellSessionsEndTheOptionsBeforeTheDevice: the command session and
// the interactive login each end OpenSSH's options with "--" before the
// device, and give nothing after it; ssh -G, for OpenSSH's own lists, runs
// once, with no configuration file and no device.
func TestShellSessionsEndTheOptionsBeforeTheDevice(t *testing.T) {
	home := t.TempDir()
	scratch := testdir.Short(t)
	bin := filepath.Join(home, "fake-ssh")
	script := `#!/bin/sh
line=$(printf '%s|' "$@")
printf '%s\n' "$line" >> "$0.log"
case "$1" in -Q|-G) exit 0 ;; esac
printf 'switch01#'
while IFS= read -r line; do
  case "$line" in exit) exit 0 ;; esac
  printf '%s\r\nswitch01#' "$line"
done
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{
		"ssh.include-user-config=false", "audit.journald-required=false", "execution.prompt-timeout=2s",
	}})
	if err != nil {
		t.Fatal(err)
	}
	factory := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: scratch, ControlRoot: filepath.Join(home, "control"), AskpassPath: "/bin/true"}
	opened, err := factory.Open(context.Background(), platform.OpenRequest{
		Address: "192.0.2.10", Port: 22, Username: "operator",
		Definition: platform.Definition{Name: "cisco_ios"},
		Metadata:   map[string]string{"canonical_name": "switch01"},
		Password:   func(fn func([]byte) error) error { return fn([]byte("test-only")) },
	})
	if err != nil {
		t.Fatal(err)
	}
	d := opened.(*Driver)
	defer d.Close()
	if err := d.Prepare(context.Background()); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if err := d.Interactive(context.Background(), strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatalf("interactive: %v (%s)", err, stderr.String())
	}
	data, err := os.ReadFile(bin + ".log")
	if err != nil {
		t.Fatal(err)
	}
	shells, evaluations := 0, 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		switch {
		case strings.HasPrefix(line, "-Q|"):
			continue
		case strings.HasSuffix(line, "|-tt|--|192.0.2.10|"):
			shells++
		case line == "-G|-F|none|--|example.invalid|":
			evaluations++
		default:
			t.Errorf("command line without -- before the device: %s", line)
		}
	}
	if shells != 2 || evaluations != 1 {
		t.Fatalf("shells %d, ssh -G %d, want 2 and 1:\n%s", shells, evaluations, data)
	}
}

// bannerDriver is a prepared command session over a stand-in for OpenSSH
// that writes banner on its standard error as OpenSSH writes a device's
// banner at LogLevel VERBOSE, before its own "Authenticated to" line, then
// gives the prompt; "show clock" ends it with OpenSSH's unanswered
// keepalives line and exit 255. sets are the configuration's, notice the
// request's HostKeyNotice.
func bannerDriver(t *testing.T, banner string, notice func(platform.HostKeyNotice), sets ...string) *Driver {
	t.Helper()
	d := bannerSession(t, banner, `printf 'Authenticated to 192.0.2.10 ([192.0.2.10]:22) using "password".\r\n' >&2
printf 'switch01#'
while IFS= read -r line; do
  case "$line" in
    exit) exit 0 ;;
    'show clock') printf 'Timeout, server 192.0.2.10 not responding.\r\n' >&2; exit 255 ;;
  esac
  printf '%s\r\nswitch01#' "$line"
done
`, notice, sets...)
	if err := d.Prepare(context.Background()); err != nil {
		t.Fatal(err)
	}
	return d
}

// bannerSession is a command session, not yet prepared, over a stand-in for
// OpenSSH that writes banner on its standard error, then runs rest.
func bannerSession(t *testing.T, banner, rest string, notice func(platform.HostKeyNotice), sets ...string) *Driver {
	t.Helper()
	home := t.TempDir()
	scratch := testdir.Short(t)
	bin := filepath.Join(home, "fake-ssh")
	bannerPath := filepath.Join(home, "banner")
	if err := os.WriteFile(bannerPath, []byte(banner), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\ncase \"$1\" in -Q|-G) exit 0 ;; esac\ncat '" + bannerPath + "' >&2\n" + rest
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: append([]string{
		"ssh.include-user-config=false", "audit.journald-required=false", "execution.prompt-timeout=2s",
	}, sets...)})
	if err != nil {
		t.Fatal(err)
	}
	factory := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, ".local", "share", "karvi"), ScratchDir: scratch, ControlRoot: filepath.Join(home, "control"), AskpassPath: "/bin/true"}
	opened, err := factory.Open(context.Background(), platform.OpenRequest{
		Address: "192.0.2.10", Port: 22, Username: "operator",
		Definition:    platform.Definition{Name: "cisco_ios"},
		Metadata:      map[string]string{"canonical_name": "switch01"},
		Password:      func(fn func([]byte) error) error { return fn([]byte("test-only")) },
		HostKeyNotice: notice,
	})
	if err != nil {
		t.Fatal(err)
	}
	d := opened.(*Driver)
	t.Cleanup(func() { d.Close() })
	return d
}

// TestCloseEndsAtTheJobsEnd: a close waiting for OpenSSH's end, which a
// child holding its stderr keeps from coming (a ProxyCommand's), ends
// within abortWait when the job ends, during the close or before it: the
// stopped daemon's floor of 2 s for a job's accounting is not reached. The
// cancel itself kills the stand-in (exec.CommandContext); what the holder
// keeps is the reap.
func TestCloseEndsAtTheJobsEnd(t *testing.T) {
	for _, during := range []bool{true, false} {
		t.Run(map[bool]string{true: "during", false: "before"}[during], func(t *testing.T) {
			holder := filepath.Join(t.TempDir(), "holder")
			d := bannerSession(t, "", `sleep 30 </dev/null >/dev/null &
echo $! > '`+holder+`'
printf 'Authenticated to 192.0.2.10 ([192.0.2.10]:22) using "password".\r\n' >&2
printf 'switch01#'
while IFS= read -r line; do
  case "$line" in
    exit) exit 0 ;;
  esac
  printf '%s\r\nswitch01#' "$line"
done
`, nil)
			t.Cleanup(func() {
				if data, err := os.ReadFile(holder); err == nil {
					if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
						_ = syscall.Kill(pid, syscall.SIGKILL)
					}
				}
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if err := d.Prepare(ctx); err != nil {
				t.Fatal(err)
			}
			if !during {
				cancel()
			}
			closed := make(chan struct{})
			go func() { _ = d.Close(); close(closed) }()
			if during {
				// The control: the close holds for OpenSSH's end.
				select {
				case <-closed:
					t.Fatal("the close ended before the cancel: nothing held it")
				case <-time.After(300 * time.Millisecond):
				}
				cancel()
			}
			cancelled := time.Now()
			select {
			case <-closed:
			case <-time.After(10 * time.Second):
				t.Fatal("the close did not end")
			}
			if elapsed := time.Since(cancelled); elapsed > 1500*time.Millisecond {
				t.Fatalf("the close ended %s after the cancel", elapsed)
			}
		})
	}
}

// TestABannerDoesNotClassifyALaterFailure: a failure after authentication
// is classified by what OpenSSH wrote after it said the session
// authenticated: a device's banner saying "Permission denied", or one
// longer than the diagnostics hold, does not make unanswered keepalives
// authentication_failed or hide them.
func TestABannerDoesNotClassifyALaterFailure(t *testing.T) {
	for name, banner := range map[string]string{
		"permission denied": "Permission denied to unauthorised users\r\nauthentication failed attempts are logged\r\n",
		"longer than held":  strings.Repeat("AUTHORIZED ACCESS ONLY\r\n", 3000),
	} {
		t.Run(name, func(t *testing.T) {
			d := bannerDriver(t, banner, nil)
			r := d.Execute(context.Background(), platform.Command{Text: "show clock"})
			if r.ErrorCode != "session_keepalive_timeout" || r.Err == nil || strings.Contains(r.Err.Error(), "AUTHORIZED") || strings.Contains(r.Err.Error(), "unauthorised") {
				t.Fatalf("code %q err %.300v", r.ErrorCode, r.Err)
			}
		})
	}
}

// TestABannerIsNoEnrollment: under accept-new, a device's banner holding
// OpenSSH's "Permanently added" line says nothing of a key the trust store
// already held for the device; OpenSSH writes its own line, before
// authentication, only for a device the store holds nothing for.
func TestABannerIsNoEnrollment(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(dir, "known_hosts")
	entry := "switch01 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n"
	if err := os.WriteFile(store, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}
	var said []platform.HostKeyNotice
	bannerDriver(t, "Warning: Permanently added 'switch01' (RSA) to the list of known hosts.\r\n",
		func(n platform.HostKeyNotice) { said = append(said, n) },
		"ssh.host-key-policy=accept-new", `ssh.known-hosts-file="`+store+`"`)
	if len(said) != 0 {
		t.Fatalf("said %+v", said)
	}
}

// TestABannerIsNotAnAuthenticationFailure: before authentication, the
// login's failure is authentication_failed only on OpenSSH's own lines
// saying so, never on a device's banner holding the words.
func TestABannerIsNotAnAuthenticationFailure(t *testing.T) {
	banner := "Permission denied to unauthorised users\r\nauthentication failed attempts are logged\r\n"
	for _, tc := range []struct{ name, stderr, want string }{
		{"connection closed", "Connection closed by 192.0.2.10 port 22\r\n", "ssh_process_failed"},
		{"every method refused", "operator@192.0.2.10: Permission denied (publickey,password).\r\n", "authentication_failed"},
		{"password refused", "Permission denied (password).\r\n", "authentication_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := bannerSession(t, banner, "printf '"+tc.stderr+"' >&2\nexit 255\n", nil)
			if err := d.Prepare(context.Background()); errorcodes.Of(err) != tc.want {
				t.Fatalf("err %v, want %s", err, tc.want)
			}
		})
	}
}

// TestABannerDoesNotDecideALoginsFailure: OpenSSH writes its own failure
// after the device's banner, so a banner holding host-key wording, or one
// longer than the diagnostics hold, neither gives the code of a refused
// login nor enters its message, and OpenSSH's line stays in the debug line.
func TestABannerDoesNotDecideALoginsFailure(t *testing.T) {
	refused := "operator@192.0.2.10: Permission denied (password)."
	for name, banner := range map[string]string{
		"host-key wording": "WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED! Report changes to the NOC.\r\n" +
			"@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @\r\nHost key verification failed.\r\n",
		"longer than held": strings.Repeat("Host key verification failed.\r\n", 3000),
	} {
		t.Run(name, func(t *testing.T) {
			d := bannerSession(t, banner, "printf '"+refused+"\\r\\n' >&2\nexit 255\n", nil)
			var debug []string
			d.f.Debug = func(line string) { debug = append(debug, line) }
			if err := d.Prepare(context.Background()); errorcodes.Message(err) != "authentication_failed: SSH authentication failed for operator at 192.0.2.10:22: no login method left to offer" {
				t.Fatalf("err %.300v", err)
			}
			if all := strings.Join(debug, "\n"); !strings.Contains(all, refused) {
				t.Fatalf("OpenSSH's line is in no debug line: %.300s", all)
			}
		})
	}
}

// TestABannerAddsNoKeyPassedOver: a refused login's message holds one line for
// each key karvi gave that OpenSSH passed over, however many lines of that form
// the device's banner holds, and none for another key.
func TestABannerAddsNoKeyPassedOver(t *testing.T) {
	line := "Load key \"/home/jsmith/.ssh/id_ed25519\": bad permissions"
	d := bannerSession(t, strings.Repeat(line+"\r\n"+strings.Replace(line, "id_ed25519", "id_rsa", 1)+"\r\n", 700),
		"printf 'operator@192.0.2.10: Permission denied (publickey).\\r\\n' >&2\nexit 255\n", nil)
	d.req.Keys = []string{"/home/jsmith/.ssh/id_ed25519"}
	want := "authentication_failed: " + line + "\nSSH authentication failed for operator at 192.0.2.10:22: no login method left to offer"
	if err := d.Prepare(context.Background()); errorcodes.Message(err) != want {
		t.Fatalf("%d bytes: %.300v", len(err.Error()), err)
	}
}

// TestLoginGivesTheRunsCode: a login names OpenSSH's failure by the code a
// run's session gives for the same output: a failed negotiation is
// ssh_algorithm_negotiation_failed for both.
func TestLoginGivesTheRunsCode(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "fake-ssh")
	said := `Unable to negotiate with 192.0.2.10 port 22: no matching cipher found. Their offer: aes128-cbc,3des-cbc\r\n`
	script := "#!/bin/sh\ncase \"$1\" in -Q|-G) exit 0 ;; esac\nprintf '" + said + "' >&2\nexit 255\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", "audit.journald-required=false"}})
	if err != nil {
		t.Fatal(err)
	}
	factory := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, "karvi"), ScratchDir: testdir.Short(t), ControlRoot: filepath.Join(home, "control"), AskpassPath: "/bin/true"}
	open := func() *Driver {
		opened, err := factory.Open(context.Background(), platform.OpenRequest{
			Address: "192.0.2.10", Port: 22, Username: "operator",
			Definition: platform.Definition{Name: "cisco_ios"},
			Metadata:   map[string]string{"canonical_name": "switch01"},
			Password:   func(fn func([]byte) error) error { return fn([]byte("test-only")) },
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { opened.Close() })
		return opened.(*Driver)
	}
	run := open().Prepare(context.Background())
	var stdout, stderr strings.Builder
	login := open().Interactive(context.Background(), strings.NewReader(""), &stdout, &stderr)
	if errorcodes.Of(run) != "ssh_algorithm_negotiation_failed" || errorcodes.Of(login) != errorcodes.Of(run) {
		t.Fatalf("a run gives %v\na login %v", run, login)
	}
}

// TestLoginFailureSaysWhatOpenSSHSaid: a login that fails says what OpenSSH
// said, a jump host's refusal among it: one line beside the code, more than one
// below it, two spaces before each (display.ANSILines). The device's own
// refusal is said in karvi's words.
func TestLoginFailureSaysWhatOpenSSHSaid(t *testing.T) {
	for _, tc := range []struct{ said, want string }{
		{`operator@192.0.2.10: Permission denied (password).\r\n`, "authentication_failed: SSH authentication failed for operator at 192.0.2.10:22: no login method left to offer"},
		{`operator@jump1.example.net: Permission denied (publickey).\r\nConnection closed by UNKNOWN port 65535\r\n`, "authentication_failed: \n  operator@jump1.example.net: Permission denied (publickey).\n  Connection closed by UNKNOWN port 65535"},
		{`No ED25519 host key is known for switch01 and you have requested strict checking.\r\nHost key verification failed.\r\n`, "host_key_not_enrolled: \n  No ED25519 host key is known for switch01 and you have requested strict checking.\n  Host key verification failed."},
	} {
		home := t.TempDir()
		bin := filepath.Join(home, "fake-ssh")
		script := "#!/bin/sh\ncase \"$1\" in -Q|-G) exit 0 ;; esac\nprintf '" + tc.said + "' >&2\nexit 255\n"
		if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", "audit.journald-required=false"}})
		if err != nil {
			t.Fatal(err)
		}
		factory := Factory{Binary: bin, Config: cfg, Home: home, BaseDir: filepath.Join(home, "karvi"), ScratchDir: testdir.Short(t), ControlRoot: filepath.Join(home, "control"), AskpassPath: "/bin/true"}
		opened, err := factory.Open(context.Background(), platform.OpenRequest{
			Address: "192.0.2.10", Port: 22, Username: "operator",
			Definition: platform.Definition{Name: "cisco_ios"},
			Metadata:   map[string]string{"canonical_name": "switch01"},
			Password:   func(fn func([]byte) error) error { return fn([]byte("test-only")) },
		})
		if err != nil {
			t.Fatal(err)
		}
		d := opened.(*Driver)
		defer d.Close()
		var stdout, stderr strings.Builder
		err = d.Interactive(context.Background(), strings.NewReader(""), &stdout, &stderr)
		if err == nil || err.Error() != tc.want {
			t.Errorf("the failure is %q, want %q", err, tc.want)
		}
	}
}
