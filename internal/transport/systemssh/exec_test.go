package systemssh

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/adapters/sshkey/sshkeytest"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/testsocket"
	"github.com/robert-patrick-texas/karvi/platform"
)

// The master's lines as OpenSSH 9.6 writes them at DEBUG1 (captured against
// the fake): the method, each command's request and end, the refusal's one
// sign, and the debug lines dropped while every other line reaches the
// diagnostics.
func TestMasterLines(t *testing.T) {
	var diagnostics synchronizedBuffer
	m := newMasterLines(&diagnostics)
	var labels []string
	m.enrolled = func(label string) { labels = append(labels, label) }
	write := func(text string) {
		t.Helper()
		if _, err := m.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	write("debug1: Server host key: ssh-ed25519 SHA256:x\nWarning: Permanently added '[127.0.0.1]:45853' (ED25519) to the list of known hosts.\r\n")
	write("debug1: Server accepts key: /tmp/k ED25519 SHA256:x explicit\nAuthenticated to 127.0.0.1 ([127.0.0.1]:45853) using \"publickey\".\n")
	if len(labels) != 1 || labels[0] != "ED25519" || strings.Contains(diagnostics.String(), "Permanently added") {
		t.Fatalf("enrolled %q, diagnostics %q", labels, diagnostics.String())
	}
	command := func(lines ...string) commandLines {
		t.Helper()
		m.begin()
		write("debug1: multiplexing control connection\ndebug1: channel 1: new mux-control [mux-control] (inactive timeout: 0)\n")
		write("debug1: channel 2: new session [client-session] (inactive timeout: 0)\ndebug1: Sending command: x\n")
		for _, l := range lines {
			write(l + "\n")
		}
		// A line arrives in pieces.
		write("debug1: channel 2: free: cli")
		write("ent-session, nchannels 3\ndebug1: channel 1: free: mux-control, nchannels 2\n")
		return m.settle(time.Second)
	}
	if c := command("debug1: client_input_channel_req: channel 2 rtype eow@openssh.com reply 0", "debug1: client_input_channel_req: channel 2 rtype exit-status reply 0"); !c.status || c.signal || c.refused || !c.freed {
		t.Fatalf("exit-status: %+v", c)
	}
	if c := command("debug1: client_input_channel_req: channel 2 rtype exit-signal reply 0"); c.status || !c.signal || !c.freed {
		t.Fatalf("exit-signal: %+v", c)
	}
	if c := command(); c.status || c.signal || c.refused || !c.freed {
		t.Fatalf("neither: %+v", c)
	}
	if c := command("channel 2: chan_read_failed for istate 3"); !c.refused {
		t.Fatalf("refused: %+v", c)
	}
	// A late line of another channel is not the command's.
	if c := command("debug1: client_input_channel_req: channel 3 rtype exit-status reply 0"); c.status {
		t.Fatalf("another channel's status: %+v", c)
	}
	write("Connection to 127.0.0.1 closed by remote host.\nTransferred: sent 2152, received 1404 bytes, in 1.0 seconds\ndebug1: Exit status -1")
	m.begin()
	m.end()
	if c := m.settle(time.Second); c.freed || c.channel != "" {
		t.Fatalf("after the end: %+v", c)
	}
	if m.Method() != "publickey" {
		t.Fatalf("method %q", m.Method())
	}
	if got := diagnostics.String(); got != "Connection to 127.0.0.1 closed by remote host.\nTransferred: sent 2152, received 1404 bytes, in 1.0 seconds\n" {
		t.Fatalf("diagnostics %q", got)
	}
}

// execDriver is a prepared exec driver over this host's OpenSSH client to
// the fake, logging in by a key the fake authorizes.
func execDriver(t *testing.T, opts fakedevice.Options) (*Driver, *fakedevice.Server) {
	d, srv, _ := execDriverRelayed(t, opts)
	return d, srv
}

// execDriverRelayed is execDriver through a TCP relay whose cut ends every
// connection, as a device gone does.
func execDriverRelayed(t *testing.T, opts fakedevice.Options) (*Driver, *fakedevice.Server, func()) {
	return execDriverVia(t, opts, nil)
}

// execDriverVia is execDriverRelayed running wrap(OpenSSH's path) in place
// of OpenSSH when wrap is not nil.
func execDriverVia(t *testing.T, opts fakedevice.Options, wrap func(ssh string) string) (*Driver, *fakedevice.Server, func()) {
	t.Helper()
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	if wrap != nil {
		ssh = wrap(ssh)
	}
	key, _ := sshkeytest.Ed25519(t, "")
	opts.AuthorizedKeys = sshkeytest.Authorized(t, key)
	srv, err := fakedevice.Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	port, cut := relay(t, srv.Port())
	dir := testsocket.Dir(t)
	keyPath := filepath.Join(dir, "k")
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		t.Fatal(err)
	}
	control := filepath.Join(dir, "c")
	if err := os.Mkdir(control, 0o700); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", "audit.journald-required=false", "ssh.host-key-policy=accept-new", `ssh.known-hosts-file="` + filepath.Join(dir, "kh") + `"`}})
	if err != nil {
		t.Fatal(err)
	}
	def, _ := platform.Builtin("linux")
	factory := Factory{Binary: ssh, Config: cfg, Home: home, BaseDir: home, ScratchDir: dir, ControlRoot: control, AskpassPath: "/bin/true"}
	opened, err := factory.Open(context.Background(), platform.OpenRequest{
		Address: "127.0.0.1", Port: uint16(port), Username: "netops", Keys: []string{keyPath},
		Definition: def, Channel: platform.ChannelExec,
		Metadata: map[string]string{"canonical_name": "fake"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := opened.(*Driver)
	t.Cleanup(func() { d.Close() })
	if err := d.Prepare(context.Background()); err != nil {
		t.Fatal(err)
	}
	return d, srv, cut
}

// TestMasterCloseEndsAtTheJobsEnd: a master that outlives SIGTERM is
// killed abortWait after it once the job has ended. Ended before the close,
// the close asks nothing of it (no ssh -O exit); ended during the close's
// wait after -O exit, the close goes on to the kill at once. Either way the
// stopped daemon's floor of 2 s for a job's accounting is not reached.
func TestMasterCloseEndsAtTheJobsEnd(t *testing.T) {
	for _, during := range []bool{true, false} {
		t.Run(map[bool]string{true: "during", false: "before"}[during], func(t *testing.T) {
			dir := t.TempDir()
			client := filepath.Join(dir, "ssh")
			if err := os.WriteFile(client, []byte("#!/bin/sh\necho \"$*\" >> '"+dir+"/control'\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			// The master: notes each SIGTERM and goes on.
			cmd := exec.Command("/bin/sh", "-c", "trap 'echo term >> \""+dir+"/term\"' TERM; : > \""+dir+"/ready\"; while :; do sleep 0.05; done")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			jobEnded := make(chan struct{})
			m := &execMaster{binary: client, socket: filepath.Join(dir, "s"), address: "192.0.2.10", cmd: cmd, done: make(chan struct{}), jobEnded: jobEnded}
			go func() {
				err := cmd.Wait()
				m.mu.Lock()
				m.waitErr = err
				m.mu.Unlock()
				close(m.done)
			}()
			t.Cleanup(func() { _ = cmd.Process.Kill(); <-m.done })
			for deadline := time.Now().Add(5 * time.Second); ; {
				if _, err := os.Stat(filepath.Join(dir, "ready")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("the master did not set its trap")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if !during {
				close(jobEnded)
			}
			closed := make(chan struct{})
			go func() { m.close(); close(closed) }()
			if during {
				// The control: the close holds for the master's exit.
				select {
				case <-closed:
					t.Fatal("the close ended before the cancel: nothing held it")
				case <-time.After(300 * time.Millisecond):
				}
				close(jobEnded)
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
			select {
			case <-m.done:
			case <-time.After(time.Second):
				t.Fatal("the master outlived its close")
			}
			if _, err := os.Stat(filepath.Join(dir, "term")); err != nil {
				t.Fatalf("the master was not sent SIGTERM: %v", err)
			}
			asked, err := os.ReadFile(filepath.Join(dir, "control"))
			if during != (err == nil) || during && !strings.Contains(string(asked), "-O exit") {
				t.Fatalf("ssh -O asked %q (%v), want -O exit only when the job ended during the close", asked, err)
			}
		})
	}
}

// relay forwards a local port to the fake's; cut closes every connection
// through it.
func relay(t *testing.T, to int) (int, func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			in, err := l.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", to))
			if err != nil {
				in.Close()
				continue
			}
			mu.Lock()
			conns = append(conns, in, out)
			mu.Unlock()
			go func() { _, _ = io.Copy(out, in); out.Close() }()
			go func() { _, _ = io.Copy(in, out); in.Close() }()
		}
	}()
	cut := func() {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			c.Close()
		}
	}
	t.Cleanup(func() { l.Close(); cut() })
	return l.Addr().(*net.TCPAddr).Port, cut
}

// TestExecThroughTheMaster: the exec table through one master, a client per
// command and no PTY or shell; a 255 decided by the master's lines: the
// command's own, a signal (unnamed), a channel closed without a status. The
// method is the master's, and its socket goes at the end.
func TestExecThroughTheMaster(t *testing.T) {
	d, srv := execDriver(t, fakedevice.Options{Persona: fakedevice.PersonaLinux})
	if d.AuthMethod() != "publickey" {
		t.Fatalf("auth %q", d.AuthMethod())
	}
	for _, tc := range []struct {
		command, code, stdout, stderr, signal string
		status                                int // -1 for none
	}{
		{"uname -snrm", "", "Linux fake 6.8.0-0-generic x86_64\n", "", "", 0},
		{"both", "", "to stdout\n", "to stderr\n", "", 0},
		{"fail 3", "command_exit_nonzero", "", "failing with 3\n", "", 3},
		{"fail 255", "command_exit_nonzero", "", "failing with 255\n", "", 255},
		{"signal TERM", "command_exit_signal", "", "", "unnamed", -1},
		{"nostatus", "command_exit_missing", "", "", "", -1},
		{"ls /nonexistent", "command_exit_nonzero", "", "sh: 1: ls: not found\n", "", 127},
	} {
		r := d.Execute(context.Background(), platform.Command{Text: tc.command, Timeout: 5 * time.Second})
		status := -1
		if r.Exec != nil && r.Exec.ExitStatus != nil {
			status = *r.Exec.ExitStatus
		}
		if r.ErrorCode != tc.code || string(r.Output) != tc.stdout || r.Exec == nil || string(r.Exec.Stderr) != tc.stderr || r.Exec.ExitSignal != tc.signal || status != tc.status {
			t.Errorf("%s: code %q stdout %q exec %+v status %d err %v", tc.command, r.ErrorCode, r.Output, r.Exec, status, r.Err)
		}
	}
	if !d.Usable() {
		t.Fatal("the session is not usable")
	}
	socket := d.master.socket
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(socket); !os.IsNotExist(err) {
		t.Fatalf("the socket is left: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for srv.Connections() != 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := srv.Channels(); len(got) != 1 || got[0] != 7 || len(srv.PTYRequests()) != 0 || srv.Sessions() != 0 {
		t.Fatalf("channels %v ptys %d shells %d", got, len(srv.PTYRequests()), srv.Sessions())
	}
}

// TestExecTimeoutThroughTheMaster: at the command timeout the client is
// killed with the notice remote_command_not_stopped: no signal reaches the
// device, the command is left running, and the master serves the next.
func TestExecTimeoutThroughTheMaster(t *testing.T) {
	d, srv := execDriver(t, fakedevice.Options{Persona: fakedevice.PersonaLinux, Delay: map[string]time.Duration{"slow": time.Minute}})
	r := d.Execute(context.Background(), platform.Command{Text: "slow", Timeout: 300 * time.Millisecond})
	if r.ErrorCode != "command_timeout" || len(r.Notices) != 1 || r.Notices[0].Code != "remote_command_not_stopped" {
		t.Fatalf("slow: %q %v %+v", r.ErrorCode, r.Err, r.Notices)
	}
	if r := d.Execute(context.Background(), platform.Command{Text: "uname -snrm", Timeout: 5 * time.Second}); r.Err != nil || !strings.HasPrefix(string(r.Output), "Linux fake") {
		t.Fatalf("the next command: %q %v", r.Output, r.Err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(srv.LeftRunning()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := srv.LeftRunning(); len(got) != 1 || got[0] != "slow" || len(srv.Signals()) != 0 {
		t.Fatalf("left running %q signals %q", got, srv.Signals())
	}
}

// TestExecRefusedThroughTheMaster: a device that refuses the exec request
// (the IOS XE persona) is ssh_session_channel_refused, and the session
// ends, as on the native transport.
func TestExecRefusedThroughTheMaster(t *testing.T) {
	d, _ := execDriver(t, fakedevice.Options{StartPrivileged: true})
	r := d.Execute(context.Background(), platform.Command{Text: "show version", Timeout: 5 * time.Second})
	if r.ErrorCode != "ssh_session_channel_refused" || d.Usable() {
		t.Fatalf("code %q err %v usable %t", r.ErrorCode, r.Err, d.Usable())
	}
}

// TestExecConnectionLost: the device gone under a command ends the master;
// the session's code is the connection's, and the session ends.
func TestExecConnectionLost(t *testing.T) {
	d, _, cut := execDriverRelayed(t, fakedevice.Options{Persona: fakedevice.PersonaLinux, Delay: map[string]time.Duration{"slow": time.Minute}})
	go func() {
		time.Sleep(300 * time.Millisecond)
		cut()
	}()
	r := d.Execute(context.Background(), platform.Command{Text: "slow", Timeout: 10 * time.Second})
	if r.ErrorCode != "command_session_lost" || d.Usable() {
		t.Fatalf("code %q err %v usable %t", r.ErrorCode, r.Err, d.Usable())
	}
}

// loggingSSH is a stand-in for OpenSSH at ssh that writes each command line
// to its log, one line per run (one write, as runs overlap) with each
// argument followed by "|", then runs ssh with it.
func loggingSSH(t *testing.T, ssh string) (bin, log string) {
	t.Helper()
	dir := t.TempDir()
	bin, log = filepath.Join(dir, "ssh"), filepath.Join(dir, "argv.log")
	script := "#!/bin/sh\nline=$(printf '%s|' \"$@\")\nprintf '%s\\n' \"$line\" >> '" + log + "'\nexec '" + ssh + "' \"$@\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

// TestExecSendsACommandThatBeginsWithADash: the master, its -O checks, and
// each client end OpenSSH's options with "--" before the device, so a
// command beginning with "-" is the device's to run, never an option of the
// local client (here -E, which would append the client's log to a file).
func TestExecSendsACommandThatBeginsWithADash(t *testing.T) {
	var log string
	d, _, _ := execDriverVia(t, fakedevice.Options{Persona: fakedevice.PersonaLinux}, func(ssh string) string {
		var bin string
		bin, log = loggingSSH(t, ssh)
		return bin
	})
	local := filepath.Join(t.TempDir(), "client.log")
	r := d.Execute(context.Background(), platform.Command{Text: "-E " + local, Timeout: 5 * time.Second})
	status, stderr := -1, ""
	if r.Exec != nil && r.Exec.ExitStatus != nil {
		status, stderr = *r.Exec.ExitStatus, string(r.Exec.Stderr)
	}
	if r.ErrorCode != "command_exit_nonzero" || stderr != "sh: 1: -E: not found\n" || status != 127 {
		t.Errorf("code %q stdout %q stderr %q status %d err %v", r.ErrorCode, r.Output, stderr, status, r.Err)
	}
	if _, err := os.Lstat(local); !os.IsNotExist(err) {
		t.Errorf("the client took the command as its own -E option: %v", err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"|-N|-n|--|127.0.0.1|\n",
		"|-O|check|--|127.0.0.1|\n",
		"|-n|-T|--|127.0.0.1|-E " + local + "|\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("no command line ending %q in\n%s", want, text)
		}
	}
}

// TestMasterDiagnosticsStartAtAuthentication: what the master wrote before
// OpenSSH said the session authenticated, a device's banner among it, is
// not what classifies the master's later failure, however long it was.
func TestMasterDiagnosticsStartAtAuthentication(t *testing.T) {
	diagnostics := synchronizedBuffer{maxBytes: 64 << 10}
	m := newMasterLines(&diagnostics)
	login := "debug1: SSH2_MSG_SERVICE_ACCEPT received\nPermission denied to unauthorised users\n" + strings.Repeat("AUTHORIZED ACCESS ONLY\n", 3000) +
		"debug1: Authentications that can continue: password\nAuthenticated to 192.0.2.10 ([192.0.2.10]:22) using \"password\".\n"
	if _, err := m.Write([]byte(login + "Timeout, server 192.0.2.10 not responding.\n")); err != nil {
		t.Fatal(err)
	}
	if got := diagnostics.String(); got != "Timeout, server 192.0.2.10 not responding.\n" {
		t.Fatalf("diagnostics %.200q", got)
	}
	if _, code := lastFailure(diagnostics.String()); code != "session_keepalive_timeout" {
		t.Fatalf("code %s", code)
	}
}

// TestKeysOpenSSHPassesOver: every key planning kept is an IdentityFile in
// its order, the keys x/crypto does not read among them; OpenSSH passes over
// a key it cannot load and logs in by the next, on the exec channel and the
// shell alike. A refused login is authentication_failed in native's words,
// below OpenSSH's line for each key it passed over: the device refused the key
// left, or no key was, or it takes no key at all. OpenSSH's own refusal is in a
// debug line.
func TestKeysOpenSSHPassesOver(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	held, heldFP := sshkeytest.Ed25519(t, "")
	lab, _ := sshkeytest.OpenSSH(t, "lab-key@example.com", false)
	dir := testsocket.Dir(t)
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	other, _ := sshkeytest.Ed25519(t, "")
	heldPath, mldsaPath, labPath, otherPath := write("held", held), write("mldsa", sshkeytest.MLDSA(t)), write("lab", lab), write("other", other)
	// OpenSSH's line writes the last letter of an absent key's name in octal.
	gonePath, goneSaid := filepath.Join(dir, "gon\xc3\xa9"), `gon\303\251`
	for _, tc := range []struct {
		platform, channel string
		opts              fakedevice.Options
	}{
		{"linux", platform.ChannelExec, fakedevice.Options{Persona: fakedevice.PersonaLinux}},
		{"cisco_ios", platform.ChannelShell, fakedevice.Options{StartPrivileged: true}},
	} {
		t.Run(tc.channel, func(t *testing.T) {
			tc.opts.AuthorizedKeys = sshkeytest.Authorized(t, held)
			srv, err := fakedevice.Start(tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(srv.Close)
			tc.opts.NoPublicKey = true
			passwordOnly, err := fakedevice.Start(tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(passwordOnly.Close)
			control := filepath.Join(dir, "c-"+tc.channel)
			if err := os.Mkdir(control, 0o700); err != nil {
				t.Fatal(err)
			}
			home := t.TempDir()
			cfg, err := configload.Load(configload.Options{HomeDir: home, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", "audit.journald-required=false", "ssh.host-key-policy=accept-new", `ssh.known-hosts-file="` + filepath.Join(dir, "kh-"+tc.channel) + `"`}})
			if err != nil {
				t.Fatal(err)
			}
			def, _ := platform.Builtin(tc.platform)
			var debug []string
			factory := Factory{Binary: ssh, Config: cfg, Home: home, BaseDir: home, ScratchDir: dir, ControlRoot: control, AskpassPath: "/bin/true", Debug: func(line string) { debug = append(debug, line) }}
			open := func(to *fakedevice.Server, keys ...string) *Driver {
				t.Helper()
				opened, err := factory.Open(context.Background(), platform.OpenRequest{
					Address: "127.0.0.1", Port: uint16(to.Port()), Username: "netops", Keys: keys,
					Definition: def, Channel: tc.channel,
					Metadata: map[string]string{"canonical_name": "fake"},
				})
				if err != nil {
					t.Fatal(err)
				}
				return opened.(*Driver)
			}
			d := open(srv, mldsaPath, labPath, heldPath)
			rendered, err := os.ReadFile(d.configPath)
			if err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("  IdentityFile %q\n  IdentityFile %q\n  IdentityFile %q\n", mldsaPath, labPath, heldPath)
			if !strings.Contains(string(rendered), want) {
				t.Fatalf("the config lacks %q:\n%s", want, rendered)
			}
			if err := d.Prepare(context.Background()); err != nil {
				t.Fatalf("prepare: %v", err)
			}
			d.Close()
			if got := srv.KeyLogins(); len(got) != 1 || got[0] != heldFP {
				t.Fatalf("key logins %v, want %s", got, heldFP)
			}
			for _, c := range []struct {
				to           *fakedevice.Server
				keys, passed []string
				why          string
			}{
				{srv, []string{otherPath}, nil, "device refused key"},
				{srv, []string{mldsaPath, otherPath}, []string{mldsaPath}, "device refused key"},
				{srv, []string{mldsaPath, labPath, gonePath}, []string{mldsaPath, labPath, goneSaid}, "no login method left to offer"},
				{passwordOnly, []string{otherPath}, nil, "no login method left to offer"},
			} {
				debug = nil
				d := open(c.to, c.keys...)
				err := d.Prepare(context.Background())
				d.Close()
				said := strings.Split(errorcodes.Text(err), "\n")
				want := fmt.Sprintf("SSH authentication failed for netops at 127.0.0.1:%d: %s", c.to.Port(), c.why)
				if errorcodes.Of(err) != "authentication_failed" || len(said) != len(c.passed)+1 || said[len(said)-1] != want {
					t.Fatalf("keys %q: %v", c.keys, err)
				}
				for i, name := range c.passed {
					if !strings.Contains(said[i], name) {
						t.Fatalf("line %d names no %s: %v", i, name, err)
					}
				}
				if all := strings.Join(debug, "\n"); !strings.Contains(all, "Permission denied (") {
					t.Fatalf("OpenSSH's words are in no debug line:\n%s", all)
				}
			}
		})
	}
}
