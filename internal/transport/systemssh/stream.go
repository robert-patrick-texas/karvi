package systemssh

import (
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/devsession"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// processStream is one interactive OpenSSH process as a devsession.Stream:
// its stdout is the device's output, its stdin the device's input, its
// stderr the bounded diagnostics that classify a failure. Cisco IOS XE and
// several other network SSH servers permit only one session channel per
// SSH transport, so this one shell is the device's whole session and no
// exec channel is ever requested.
type processStream struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr *synchronizedBuffer
	// auth holds the method OpenSSH said authenticated.
	auth     *authFilter
	done     chan struct{}
	cancel   func()
	failures sessionFailure
	// jobEnded is closed when the job the session serves ends (the
	// context Prepare was given: a stop or a cancel); Close then waits no
	// more for the device's logout.
	jobEnded <-chan struct{}

	stateMu sync.Mutex
	waitErr error

	closeOnce sync.Once
}

// Read returns the device's output. When the process has ended, the error
// carries the code OpenSSH's diagnostics classify to (host_key_changed,
// authentication_failed, connection_refused, ...).
func (p *processStream) Read(b []byte) (int, error) {
	n, err := p.stdout.Read(b)
	if err == nil {
		return n, nil
	}
	select {
	case <-p.done:
	case <-time.After(2 * time.Second):
	}
	p.stateMu.Lock()
	waitErr := p.waitErr
	p.stateMu.Unlock()
	if waitErr == nil && errors.Is(err, io.EOF) {
		// The remote logout OpenSSH reports as a clean exit.
		return n, io.EOF
	}
	cause := waitErr
	if cause == nil {
		cause = err
	}
	return n, p.failures.classify(p.stderr.String(), cause)
}

// sessionFailure is what an OpenSSH process's diagnostics are classified
// against when it ends a session: the shell's process or an exec device's
// master.
type sessionFailure struct {
	// typesNotOffered, set when the offered host-key algorithms were
	// filtered to the stored key types system reads, is the failure of a
	// device offering none of them (hostkey.TypesNotOffered): the
	// negotiation's, or a changed key.
	typesNotOffered func(deviceOffer []string) error
	// offered are the algorithm lists the generated configuration offers,
	// for a failed negotiation's message.
	offered sshalgorithms.Lists
	// aliveInterval and aliveCountMax are the generated configuration's
	// ServerAliveInterval and ServerAliveCountMax, for the keepalive
	// timeout's message.
	aliveInterval time.Duration
	aliveCountMax int
	// refused is the message of a login the device refused (Driver.refused).
	refused func(diagnostic string) string
}

// classify is the session's end under the code OpenSSH's diagnostics
// classify to (host_key_changed, authentication_failed,
// connection_refused, ...); a failed negotiation is read from OpenSSH's
// last failure line alone (lastFailure).
func (f sessionFailure) classify(diagnostic string, cause error) error {
	line, code := lastFailure(diagnostic)
	if f.typesNotOffered != nil {
		if offered, ok := hostKeyTypesOffered(line); ok {
			return f.typesNotOffered(offered)
		}
	}
	if _, failure, ok := negotiationFailure(line, f.offered); ok {
		return failure
	}
	if code == "session_keepalive_timeout" {
		return devsession.KeepaliveTimeout(f.aliveCountMax, f.aliveInterval, "OpenSSH: "+safeDiagnostic(diagnostic, cause))
	}
	return errorcodes.Errorf(code, "%s", f.said(diagnostic, cause))
}

// said is what a failure's message says: karvi's words for a login the device
// refused, else OpenSSH's.
func (f sessionFailure) said(diagnostic string, cause error) string {
	if text := f.refused(diagnostic); text != "" {
		return text
	}
	return safeDiagnostic(diagnostic, cause)
}

func (p *processStream) Write(b []byte) (int, error) { return p.stdin.Write(b) }

// Close ends the process: stdin is closed so a remote logout the session
// already sent completes, then the process is killed if it lingers, or at
// once when the job has ended (Abort's end).
func (p *processStream) Close() error {
	p.closeOnce.Do(func() {
		_ = p.stdin.Close()
		select {
		case <-p.done:
		case <-p.jobEnded:
			p.kill()
		case <-time.After(2 * time.Second):
			p.kill()
		}
		if p.cancel != nil {
			p.cancel()
		}
	})
	return nil
}

// Abort kills the process at once: the session it served has failed.
func (p *processStream) Abort() {
	p.closeOnce.Do(func() {
		p.kill()
		_ = p.stdin.Close()
	})
}

// abortWait bounds a wait for an OpenSSH process's end once it is killed,
// and an exec master's after SIGTERM once the job has ended: a child of
// OpenSSH (a ProxyCommand's) may keep its stderr open, and Wait follows the
// copy.
const abortWait = 500 * time.Millisecond

// kill kills the process and waits for its end up to abortWait.
func (p *processStream) kill() {
	p.terminate()
	select {
	case <-p.done:
	case <-time.After(abortWait):
	}
}

func (p *processStream) terminate() {
	if p.cancel != nil {
		p.cancel()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

// Diagnostics is what OpenSSH wrote to stderr so far.
func (p *processStream) Diagnostics() string { return p.stderr.String() }

// hostKeyTypesOffered reads OpenSSH's "no matching host key type found.
// Their offer: A,B" diagnostic.
func hostKeyTypesOffered(diagnostic string) ([]string, bool) {
	const marker = "no matching host key type found. Their offer: "
	i := strings.Index(diagnostic, marker)
	if i < 0 {
		return nil, false
	}
	rest := diagnostic[i+len(marker):]
	if j := strings.IndexAny(rest, "\r\n"); j >= 0 {
		rest = rest[:j]
	}
	return strings.Split(strings.TrimSpace(rest), ","), true
}
