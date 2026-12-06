// Package native is karvi's native SSH transport: its own x/crypto
// connection, with the host-key policy in the handshake (dial.go), or an exec
// device's, a channel per command (exec.go), under karvi's device session,
// which the system transport shares. Core execution depends only on
// platform.Driver.
package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/devsession"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/platform"
)

// admits is the base platforms the native transport admits.
var admits = []string{"generic", "cisco_ios", "cisco_xr", "cisco_nxos", "juniper_junos", "arista_eos", "linux"}

// Admits refuses a platform whose base driver the native transport does not
// admit (native_platform_not_qualified); the label is never read.
func Admits(def platform.Definition) error {
	for _, base := range admits {
		if base == def.Base {
			return nil
		}
	}
	return errorcodes.Errorf("native_platform_not_qualified", "the native transport does not admit platform %q (base driver %s); it admits %s", def.Name, def.Base, strings.Join(admits, ", "))
}

// Factory opens a device over the native transport.
type Factory struct {
	Config configload.Snapshot
	Home   string
	// BaseDir is the operator's private root, which holds the trust store
	// under ssh.known-hosts-file "auto".
	BaseDir        string
	MaxOutputBytes int64
	// Spool is the session's spool: the directory,
	// the threshold, and the activity; the device is filled per session.
	Spool devsession.Spool
	Debug func(string)
	// Algorithms are the device's SSH algorithm lists; empty means the
	// configuration's global lists.
	Algorithms sshalgorithms.Lists
}

// Open resolves the host-key policy; the connection and the device session
// open in Prepare.
func (f Factory) Open(_ context.Context, req platform.OpenRequest) (platform.Driver, error) {
	policy, err := hostkey.Resolve(f.Config.String("ssh.host-key-policy"), f.Config.String("ssh.known-hosts-file"), f.Home, f.BaseDir)
	if err != nil {
		return nil, err
	}
	if f.MaxOutputBytes <= 0 {
		f.MaxOutputBytes = f.Config.Int64("output.max-command-bytes")
	}
	return &driver{f: f, req: req, policy: policy}, nil
}

// driver is one device over the native transport: karvi's connection and
// karvi's device session, as the system transport's driver is.
type driver struct {
	f       Factory
	req     platform.OpenRequest
	policy  hostkey.Policy
	session *devsession.Session
	// exec is the exec device's session in place of the shell's: one
	// connection, a channel per command.
	exec *devsession.ExecSession
	// auth is the connection's own account of how it authenticated.
	auth platform.AuthReporter
}

func (d *driver) debugf(format string, args ...any) {
	if d.f.Debug != nil {
		d.f.Debug(fmt.Sprintf(format, args...))
	}
}

// Prepare dials, runs the handshake, starts the shell, and opens the device
// session: the first prompt, privilege, and paging.
func (d *driver) Prepare(ctx context.Context) error {
	host := d.req.Metadata["canonical_name"]
	if host == "" {
		host = d.req.Address
	}
	promptTimeout := durationOr(d.f.Config.Duration("execution.prompt-timeout"), 10*time.Second)
	d.debugf("native SSH session starting target=%q address=%q port=%d host_key_policy=%s host_key_identity=%q channel=%s", host, d.req.Address, d.req.Port, d.policy.Mode, hostkey.Identity(host, int(d.req.Port)), d.channel())
	dial := DialRequest{
		Host: host, Address: d.req.Address, Port: int(d.req.Port), Username: d.req.Username,
		Password:         d.req.Password,
		Keys:             d.req.Keys,
		Policy:           d.policy,
		ConnectTimeout:   durationOr(d.f.Config.Duration("native-ssh.connect-timeout"), 10*time.Second),
		HandshakeTimeout: durationOr(d.f.Config.Duration("native-ssh.handshake-timeout"), 10*time.Second),
		// As the system transport's managed configuration.
		NoKeyboardInteractive: !d.f.Config.Bool("ssh.keyboard-interactive-authentication"),
		NoPassword:            !d.f.Config.Bool("ssh.password-authentication"),
		// As ssh.server-alive-* on the system transport: zero sends none.
		KeepaliveInterval: d.f.Config.Duration("native-ssh.keepalive-interval"),
		KeepaliveCountMax: d.f.Config.Int("native-ssh.keepalive-count-max"),
		Term:              terminalType(d.f.Config.Strings("security.child-environment-allowlist")),
		Algorithms:        d.f.Algorithms,
		Prohibit:          d.f.Config.SSHAlgorithmsProhibit(),
		Debug:             d.f.Debug,
		HostKeyNotice:     d.req.HostKeyNotice,
	}
	if d.channel() == platform.ChannelExec {
		// Ready once authenticated: no first prompt, privilege, or paging.
		conn, err := DialExec(ctx, dial)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			d.debugf("native SSH session open failed target=%q code=%s", host, errorcodes.Of(err))
			return err
		}
		d.auth = conn
		d.exec = devsession.OpenExec(conn, devsession.ExecOptions{Definition: d.req.Definition, MaxOutputBytes: d.f.MaxOutputBytes, Spool: d.f.Spool.ForRequest(d.req), InFlightBytes: d.req.InFlightBytes, Debug: d.f.Debug, Live: d.req.Live, SudoPassword: d.req.EnablePassword})
		d.debugf("native SSH session ready target=%q channel=exec", host)
		return nil
	}
	stream, err := Dial(ctx, dial)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		d.debugf("native SSH session open failed target=%q code=%s", host, errorcodes.Of(err))
		return err
	}
	d.auth, _ = stream.(platform.AuthReporter)
	session, err := devsession.Open(ctx, stream, devsession.Options{
		Definition: d.req.Definition, EnableSecret: d.req.EnablePassword, MaxOutputBytes: d.f.MaxOutputBytes, Spool: d.f.Spool.ForRequest(d.req), InFlightBytes: d.req.InFlightBytes,
		LoginTimeout: promptTimeout, EnableTimeout: durationOr(d.f.Config.Duration("execution.enable-timeout"), 10*time.Second), PromptTimeout: promptTimeout,
		Debug: d.f.Debug, Live: d.req.Live,
	})
	if err != nil {
		return err
	}
	d.session = session
	d.debugf("native SSH session ready target=%q prompt=%q level=%q", host, session.Prompt(), session.Level())
	return session.Prepare(ctx)
}

// channel is the target's channel, shell when the request names none.
func (d *driver) channel() string {
	if d.req.Channel == platform.ChannelExec {
		return platform.ChannelExec
	}
	return platform.ChannelShell
}

// Usable is the prepared session's answer; a driver never prepared is not
// usable.
func (d *driver) Usable() bool {
	if d.exec != nil {
		return d.exec.Usable()
	}
	return d.session != nil && d.session.Usable()
}

// The executor finds the set-up lines by a type assertion, which a renamed
// method would fail silently; this fails the build instead.
var _ platform.SetupReporter = (*driver)(nil)

// SetupLines is the session's set-up as it was sent (platform.SetupReporter);
// an exec device sends none.
func (d *driver) SetupLines() []platform.SetupLine {
	if d.session == nil {
		return nil
	}
	return d.session.SetupLines()
}

var _ platform.AuthReporter = (*driver)(nil)

// AuthMethod is the method that authenticated karvi's connection
// (platform.AuthReporter).
func (d *driver) AuthMethod() string {
	if d.auth == nil {
		return ""
	}
	return d.auth.AuthMethod()
}

// Execute sends one command through the prepared session.
func (d *driver) Execute(ctx context.Context, c platform.Command) platform.Result {
	if c.Timeout <= 0 {
		c.Timeout, c.TimeoutSource = durationOr(d.f.Config.Duration("execution.command-timeout"), 120*time.Second), platform.SessionTimeout
	}
	if d.exec != nil {
		return d.exec.Execute(ctx, c)
	}
	if d.session == nil {
		now := time.Now()
		return platform.Result{StartedAt: now, EndedAt: now, ErrorCode: "command_session_lost", ErrorCategory: "connection", External: true, Err: errors.New("the device session was not prepared")}
	}
	return d.session.Execute(ctx, c)
}

// Close sends the platform's exit commands on a usable session and closes
// the connection; an exec device's connection closes with no command.
func (d *driver) Close() error {
	if d.exec != nil {
		return d.exec.Close()
	}
	if d.session == nil {
		return nil
	}
	return d.session.Close()
}

func durationOr(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}

// terminalType is TERM from this process's environment when the child
// environment allowlist passes it, as the system transport's ssh -tt sends
// it.
func terminalType(allowlist []string) string {
	for _, name := range allowlist {
		if name == "TERM" {
			return os.Getenv("TERM")
		}
	}
	return ""
}
