package fakedevice

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// A server restarted on Options.Port with the same seed is the same device
// to a trust store. The store keys a device by its name and port and holds
// its host key. So the second server must have the first one's port and
// host keys. A server with another seed must have another key.
func TestStartOnAGivenPort(t *testing.T) {
	seed := make([]byte, 32)
	first, err := Start(Options{HostKeySeed: seed})
	if err != nil {
		t.Fatal(err)
	}
	port, keys := first.Port(), first.HostKeys()
	// The connection left open keeps the port in use after the close, so no
	// other process gets it as a free port. The second Start still binds it:
	// Go's listen sets SO_REUSEADDR, which allows a port whose only other
	// socket is a connection the first listen accepted.
	dial(t, first)
	first.Close()
	second, err := Start(Options{HostKeySeed: seed, Port: port})
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if second.Port() != port {
		t.Fatalf("port %d, want %d", second.Port(), port)
	}
	if got := second.HostKeys(); !slices.Equal(got, keys) {
		t.Fatalf("host keys %q, want %q", got, keys)
	}
	other, err := Start(Options{HostKeySeed: bytes.Repeat([]byte{1}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if other.HostKeys()[0] == keys[0] {
		t.Fatalf("another seed gave the same host key %s", keys[0])
	}
}

// client is one interactive shell on the fake, as a transport would open
// it: password authentication, a PTY, the shell; the test types lines and
// reads until the text it expects has arrived.
type client struct {
	t     *testing.T
	conn  *ssh.Client
	in    io.WriteCloser
	reads chan chunk // the shell's output, one read at a time, in order
	seen  []byte
}

// chunk is one read of the shell's output: its bytes and its error.
type chunk struct {
	data []byte
	err  error
}

func dial(t *testing.T, srv *Server) *client {
	t.Helper()
	conn, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: []ssh.AuthMethod{ssh.Password("pw")}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := conn.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.RequestPty("vt100", 24, 80, ssh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	in, _ := sess.StdinPipe()
	out, _ := sess.StdoutPipe()
	if err := sess.Shell(); err != nil {
		t.Fatal(err)
	}
	c := &client{t: t, conn: conn, in: in, reads: make(chan chunk)}
	// A goroutine reads the output and hands each read to expect, so expect
	// can stop waiting while a read blocks. At cleanup, done ends a hand-over
	// that no expect takes, and the closed connection ends a blocked read.
	done := make(chan struct{})
	t.Cleanup(func() { close(done); conn.Close() })
	go func() {
		for {
			buf := make([]byte, 4096)
			n, err := out.Read(buf)
			select {
			case c.reads <- chunk{buf[:n], err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	return c
}

// expect waits until want has arrived since the last expect. It returns the
// output from where the last expect stopped to the end of the read that
// brought want. Later reads go to the next expect. It fails if the stream
// ends first. It also fails five seconds after the call if want has not
// arrived, even while a read blocks.
func (c *client) expect(want string) string {
	c.t.Helper()
	timeout := time.After(5 * time.Second)
	for !strings.Contains(string(c.seen), want) {
		select {
		case r := <-c.reads:
			c.seen = append(c.seen, r.data...)
			if r.err != nil {
				c.t.Fatalf("stream ended waiting for %q; read %q: %v", want, c.seen, r.err)
			}
		case <-timeout:
			c.t.Fatalf("waiting for %q; read so far %q", want, c.seen)
		}
	}
	got := string(c.seen)
	c.seen = c.seen[:0]
	return got
}

func (c *client) send(text string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, text); err != nil {
		c.t.Fatal(err)
	}
}

// TestCopyRunningConfigIsAValuePrompt:
// the copy asks for the destination with the device's trailing space, takes
// one echoed line, answers [OK], and returns the prompt; the line is
// recorded as <value:TEXT>. A saved configuration's reload goes straight to
// its [confirm].
func TestCopyRunningConfigIsAValuePrompt(t *testing.T) {
	srv, err := Start(Options{StartPrivileged: true})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := dial(t, srv)
	c.expect("Router#")
	c.send("copy running-config startup-config\n")
	c.expect("Destination filename [startup-config]? ")
	c.send("\n")
	if got := c.expect("Router#"); !strings.Contains(got, "Building configuration...\r\n[OK]\r\nRouter#") {
		t.Fatalf("after the default: %q", got)
	}
	c.send("copy running-config startup-config\n")
	c.expect("? ")
	c.send("backup-config\n")
	if got := c.expect("Router#"); !strings.HasPrefix(got, "backup-config\r\n") {
		t.Fatalf("the value is echoed: %q", got)
	}
	c.send("reload\n")
	if got := c.expect("[confirm]"); strings.Contains(got, "Save?") {
		t.Fatalf("a saved configuration asks no save question: %q", got)
	}
	c.send("\n")
	c.expect("\r\n") // the reloading device's last bytes
	want := []string{"copy running-config startup-config", "<value:>", "copy running-config startup-config", "<value:backup-config>", "reload", "<confirm>"}
	if got := srv.Lines(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("lines %q, want %q", got, want)
	}
}

// TestUnsavedReloadAsksToSaveFirst: under Options.Unsaved the reload asks
// "Save? [yes/no]: " before its [confirm]; y or yes saves, n or no skips,
// anything else re-asks; a copy clears the state.
func TestUnsavedReloadAsksToSaveFirst(t *testing.T) {
	srv, err := Start(Options{StartPrivileged: true, Unsaved: true})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := dial(t, srv)
	c.expect("Router#")
	c.send("reload\n")
	c.expect("System configuration has been modified. Save? [yes/no]: ")
	c.send("maybe\n")
	c.expect("Save? [yes/no]: ") // re-asked
	c.send("y\n")
	if got := c.expect("[confirm]"); !strings.Contains(got, "Building configuration...\r\n[OK]\r\nProceed with reload? [confirm]") {
		t.Fatalf("after yes: %q", got)
	}
	c.send("q") // abandon, so the shell goes on
	c.expect("Router#")
	c.send("reload\n")
	if got := c.expect("[confirm]"); strings.Contains(got, "Save?") {
		t.Fatalf("saved by the answer, no second question: %q", got)
	}
	c.send("q")
	c.expect("Router#")

	// A second shell starts unsaved again; no answers skip the save.
	c2 := dial(t, srv)
	c2.expect("Router#")
	c2.send("reload\n")
	c2.expect("Save? [yes/no]: ")
	c2.send("no\n")
	if got := c2.expect("[confirm]"); strings.Contains(got, "[OK]") {
		t.Fatalf("no must not save: %q", got)
	}
	c2.send("q")
	c2.expect("Router#")
	c2.send("copy running-config startup-config\n")
	c2.expect("? ")
	c2.send("\n")
	c2.expect("Router#")
	c2.send("reload\n")
	if got := c2.expect("[confirm]"); strings.Contains(got, "Save?") {
		t.Fatalf("the copy cleared the state: %q", got)
	}
	want := "reload|<value:maybe>|<value:y>|<abandon>|reload|<abandon>|reload|<value:no>|<abandon>|copy running-config startup-config|<value:>|reload"
	if got := strings.Join(srv.Lines(), "|"); got != want {
		t.Fatalf("lines %q, want %q", got, want)
	}
}

// TestConfigurationModeAndTheQualificationShowCommands: the commands the
// device qualification script's rows send (scripts/device-qualification.sh
// D3, D4, D14). "configure terminal" at the privileged prompt gives the
// (config)# prompt, which "end" and "exit" leave, and at the user prompt it
// is invalid input; a line typed in configuration mode is invalid input,
// since no configuration is modelled; "show privilege" names the level and
// "show users" one vty line.
func TestConfigurationModeAndTheQualificationShowCommands(t *testing.T) {
	srv, err := Start(Options{Enable: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := dial(t, srv)
	c.expect("Router>")
	c.send("configure terminal\n")
	if got := c.expect("Router>"); !strings.Contains(got, "% Invalid input") {
		t.Fatalf("configure terminal at the user prompt: %q", got)
	}
	c.send("show privilege\n")
	if got := c.expect("Router>"); !strings.Contains(got, "Current privilege level is 1\r\n") {
		t.Fatalf("show privilege at the user prompt: %q", got)
	}
	c.send("enable\n")
	c.expect("Password: ")
	c.send("en\n")
	c.expect("Router#")
	c.send("show privilege\n")
	if got := c.expect("Router#"); !strings.Contains(got, "Current privilege level is 15\r\n") {
		t.Fatalf("show privilege after enable: %q", got)
	}
	c.send("configure terminal\n")
	if got := c.expect("Router(config)#"); !strings.Contains(got, "Enter configuration commands") {
		t.Fatalf("configure terminal: %q", got)
	}
	c.send("hostname other\n")
	if got := c.expect("Router(config)#"); !strings.Contains(got, "% Invalid input") {
		t.Fatalf("a configuration line: %q", got)
	}
	c.send("end\n")
	c.expect("Router#")
	c.send("configure terminal\n")
	c.expect("Router(config)#")
	c.send("exit\n")
	c.expect("Router#")
	c.send("show users\n")
	if got := c.expect("Router#"); !strings.Contains(got, "vty 0     netops") {
		t.Fatalf("show users: %q", got)
	}
}

// TestRefusalsAreADevices: refusals as real IOS XE devices wrote them, the
// column of the caret included; the host name here is as long as the first of
// those devices'. The caret stands under the first letter not matched,
// counted from the prompt's first column: "show bogus" is matched as far as
// "show bo" at the privileged prompt, a word no command starts with not at
// all. A command cut short is incomplete or ambiguous, the second with no
// empty line after it. A wrong enable secret is refused at once, with no
// second Password: prompt.
func TestRefusalsAreADevices(t *testing.T) {
	const host = "austin-rtr1-lab-switch1"
	srv, err := Start(Options{Hostname: host, Enable: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := dial(t, srv)
	if got := c.expect(host + ">"); got != host+">" {
		t.Fatalf("the shell begins with %q, want the prompt alone", got)
	}
	refused := func(line string, column int, prompt string) {
		t.Helper()
		c.send(line + "\n")
		want := line + "\r\n" + strings.Repeat(" ", column) + "^\r\n% Invalid input detected at '^' marker.\r\n\r\n" + prompt
		if got := c.expect(prompt); got != want {
			t.Fatalf("%s:\n got %q\nwant %q", line, got, want)
		}
	}
	refused("show run", 30, host+">")
	refused("show running-config", 30, host+">")
	refused("show bogus", 30, host+">")
	c.send("enable\n")
	c.expect("Password: ")
	c.send("wrong\n")
	if got, want := c.expect(host+">"), "\r\n% Access denied\r\n\r\n"+host+">"; got != want {
		t.Fatalf("a wrong secret: got %q, want %q", got, want)
	}
	c.send("enable\n")
	c.expect("Password: ")
	c.send("en\n")
	c.expect(host + "#")
	c.send("show running-config\n")
	if got := c.expect(host + "#"); !strings.Contains(got, "\r\nhostname "+host+"\r\n") {
		t.Fatalf("show running-config after enable: %q", got)
	}
	refused("show bogus", 31, host+"#")
	refused(" show bogus", 32, host+"#")
	refused("qzxv", 24, host+"#")
	for line, answer := range map[string]string{
		"show ip": "% Incomplete command.\r\n\r\n",
		"show i":  "% Ambiguous command:  \"show i\"\r\n",
	} {
		c.send(line + "\n")
		if got, want := c.expect(host+"#"), line+"\r\n"+answer+host+"#"; got != want {
			t.Fatalf("%s: got %q, want %q", line, got, want)
		}
	}
	c.send("configure terminal\n")
	c.expect(host + "(config)#")
	refused("interfce Loopback102", 38, host+"(config)#")
}

// TestPromptTimestamps: after "terminal exec prompt timestamp" a show
// command's answer begins with the load and the time, as a real device with
// no time source wrote them; a refusal does not.
func TestPromptTimestamps(t *testing.T) {
	srv, err := Start(Options{StartPrivileged: true})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := dial(t, srv)
	c.expect("Router#")
	c.send("terminal exec prompt timestamp\n")
	c.expect("timestamp\r\nRouter#")
	c.send("show clock\n")
	want := "show clock\r\nLoad for five secs: 1%/0%; one minute: 1%; five minutes: 1%\r\n" +
		"No time source, *10:00:00.000 UTC Tue Sep 15 2026\r\n\r\n*10:00:00.000 UTC Tue Sep 15 2026\r\nRouter#"
	if got := c.expect("Router#"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	c.send("show bogus\n")
	if got := c.expect("Router#"); strings.Contains(got, "Load for") {
		t.Fatalf("a refusal has the load: %q", got)
	}
}

// TestExitSendsAStatus: a session ended by exit sends exit status 0 before
// its channel closes, as every real device did, so ssh ends 0.
func TestExitSendsAStatus(t *testing.T) {
	srv, err := Start(Options{StartPrivileged: true})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	conn, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{User: "netops", Auth: []ssh.AuthMethod{ssh.Password("pw")}, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	sess, err := conn.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	sess.Stdin = strings.NewReader("exit\n")
	if err := sess.Shell(); err != nil {
		t.Fatal(err)
	}
	if err := sess.Wait(); err != nil {
		t.Fatalf("the session ended with %v, want status 0", err)
	}
}

// TestEndEndsConnectionsAsADevice:
// End ends every open connection, by a TCP reset or by a close with no
// message; the shell's "show reset" and "show close" end their own
// connection and leave another open.
func TestEndEndsConnectionsAsADevice(t *testing.T) {
	srv, err := Start(Options{StartPrivileged: true})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	// ended is why the client's connection ended, within five seconds.
	ended := func(c *client) error {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- c.conn.Wait() }()
		select {
		case err := <-done:
			return err
		case <-time.After(5 * time.Second):
			t.Fatal("the connection had not ended in 5s")
			return nil
		}
	}
	check := func(way string, err error) {
		t.Helper()
		switch way {
		case EndReset:
			if !errors.Is(err, syscall.ECONNRESET) {
				t.Errorf("%s: the connection ended %v, want a reset", way, err)
			}
		case EndClose:
			if err != io.EOF {
				t.Errorf("%s: the connection ended %v, want EOF", way, err)
			}
		}
	}
	for _, way := range []string{EndReset, EndClose} {
		a, b := dial(t, srv), dial(t, srv)
		a.expect("Router#")
		b.expect("Router#")
		srv.End(way)
		check(way, ended(a))
		check(way, ended(b))

		own, other := dial(t, srv), dial(t, srv)
		own.expect("Router#")
		other.expect("Router#")
		own.send("show " + way + "\n")
		check(way, ended(own))
		other.send("show clock\n")
		other.expect("Router#")
	}
}

// TestShowHoldHoldsThePrompt: "show hold" writes "show big"'s lines at once
// and its prompt only after "show slow"'s delay. Under a minute's delay the
// lines must come within five seconds of the command. So a server that
// waits five seconds or more of the delay before the lines fails. This
// half asks the host for three short lines within five seconds. The bound
// is expect's five seconds, which start just after the command is sent.
// Under a short delay the prompt comes no sooner than the delay after the
// command went; a slow host only makes that wait longer.
func TestShowHoldHoldsThePrompt(t *testing.T) {
	lines := ""
	for _, n := range []string{"1", "2", "3"} {
		lines += "line 00000" + n + " " + strings.Repeat("x", 60) + "\r\n"
	}
	held, err := Start(Options{BigLines: 3, Delay: map[string]time.Duration{"show slow": time.Minute}})
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	c := dial(t, held)
	c.expect("Router>")
	c.send("show hold\n")
	if got := c.expect(lines); got != "show hold\r\n"+lines {
		t.Fatalf("the lines under a held prompt: %q", got)
	}

	const delay = 200 * time.Millisecond
	srv, err := Start(Options{BigLines: 3, Delay: map[string]time.Duration{"show slow": delay}})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c = dial(t, srv)
	c.expect("Router>")
	sent := time.Now()
	c.send("show hold\n")
	got := c.expect("Router>")
	if took := time.Since(sent); took < delay {
		t.Fatalf("the prompt came after %v, before the %v it is held for", took, delay)
	}
	if got != "show hold\r\n"+lines+"Router>" {
		t.Fatalf("the whole answer: %q", got)
	}
}
