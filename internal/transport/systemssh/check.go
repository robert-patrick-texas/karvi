package systemssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Login is what the device says of logging in: Methods, the methods it allows
// (its answer to the "none" request), and SigAlgs, its server-sig-algs, each in
// its order; SigAlgs is nil when the device sends no server-sig-algs.
type Login struct{ Methods, SigAlgs []string }

// OpenSSH's -v lines LoginOffer reads, as OpenSSH 10.2 writes them: the
// device's server-sig-algs, after the name of the function that parses it
// (kex_ext_info_client_parse there; older releases name another kex_
// function); its answer to the "none" request; and the login a device
// gives on "none". Each is matched from its line's start: OpenSSH writes a
// device's own text (its version comment, debug and disconnect messages)
// only after its own words, such as "debug1: Remote: ".
var (
	sigAlgsLine = regexp.MustCompile(`^debug1: kex_\w+: server-sig-algs=<([^>]*)>$`)
	methodsLine = regexp.MustCompile(`^debug1: Authentications that can continue: (\S*)$`)
	noneLine    = regexp.MustCompile(`^Authenticated to .+ using "none"\.$`)
)

// answerLines are the forms readLogin reads; loginLines keeps the first
// line of each.
var answerLines = [...]*regexp.Regexp{sigAlgsLine, methodsLine, noneLine}

// What LoginOffer keeps of OpenSSH's output, whose size the device decides
// (its debug messages, its banner): of a line, its last lineSize bytes; of
// the lines that are no answer, and of standard error, the last tailSize
// bytes, for loginFailure.
const (
	lineSize = 64 << 10
	tailSize = 64 << 10
)

// LoginOffer runs the OpenSSH at binary once against address:port as user,
// with -v, the transport's environment (childEnvironment), BatchMode, no
// identity, no agent, and no password, so it stops after the "none" request;
// every method OpenSSH implements less karvi's prohibited names and prohibit
// (m and failed: Ask's answers, which the caller asked); no store read or
// written (the check reads keys, it trusts none, and sends no secret). It
// reads the debug lines kex_ext_info_client_parse: server-sig-algs=<...> and
// Authentications that can continue: .... timeout bounds the run.
//
// A device that takes "none" lets the login in: the run ends there, and
// Methods is "none". A failed ssh -Q or ssh -G that leaves a list empty is
// the error, and ssh does not run. A run that ends without the answer gives
// OpenSSH's line saying why; a timeout wraps context.DeadlineExceeded.
func LoginOffer(ctx context.Context, cfg configload.Snapshot, binary string, m sshalgorithms.Methods, failed []error, address string, port int, user string, prohibit []string, timeout time.Duration) (Login, error) {
	// OpenSSH's own order first, then every other name it implements, all
	// as the list: Offer takes a weak name only from the list.
	every := sshalgorithms.Lists{}
	for _, k := range sshalgorithms.Kinds {
		every[k] = sshalgorithms.Union(m.Defaults[k], m.Implemented[k])
	}
	offer, err := every.Offer("system", implementsBy(m), nil, prohibit)
	if err != nil {
		if len(failed) > 0 {
			return Login{}, failed[0]
		}
		return Login{}, err
	}
	// The log on standard output (-E): the device's banner, which OpenSSH
	// writes on standard error as it comes, newlines and all, is read for
	// no answer. No configuration file, so none adds a key, an agent, a
	// jump host, or a store. Both known-hosts files /dev/null: any key taken, none stored.
	// Every login method off, no command (-N), and never a question.
	args := []string{"-v", "-E", "/dev/stdout", "-F", "none", "-N",
		"-o", "BatchMode=yes",
		"-o", "UserKnownHostsFile=/dev/null", "-o", "GlobalKnownHostsFile=/dev/null",
		"-o", "StrictHostKeyChecking=no", "-o", "UpdateHostKeys=no",
		"-o", "IdentityFile=none", "-o", "IdentityAgent=none",
		"-o", "PubkeyAuthentication=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no",
		"-o", "HostbasedAuthentication=no", "-o", "GSSAPIAuthentication=no",
		"-o", "HostKeyAlgorithms=" + strings.Join(offer[sshalgorithms.HostKey], ","),
		"-o", "KexAlgorithms=" + strings.Join(offer[sshalgorithms.Kex], ","),
		"-o", "Ciphers=" + strings.Join(offer[sshalgorithms.Ciphers], ","),
		"-o", "MACs=" + strings.Join(offer[sshalgorithms.MACs], ","),
		"-p", strconv.Itoa(port),
	}
	if user != "" {
		args = append(args, "-l", user)
	}
	// A caller's deadline before timeout is the bound, and it is not named.
	timedOut := "timed out after " + timeout.String()
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < timeout {
		timedOut = "timed out"
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, append(args, "--", address)...)
	cmd.Env = childEnvironment(cfg)
	// A session of its own, and /dev/null on standard input: no terminal
	// to ask on.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = time.Second
	log := &loginLines{loggedIn: cancel}
	var stderr tail
	cmd.Stdout, cmd.Stderr = log, &stderr
	runErr := cmd.Run()
	// Run returns after the last write to either, WaitDelay or not.
	if login, answered := readLogin(log.answer()); answered {
		return login, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Login{}, fmt.Errorf("%s: %w", timedOut, context.DeadlineExceeded)
	}
	if ctx.Err() != nil {
		return Login{}, ctx.Err()
	}
	// Standard error holds why only when ssh failed before its log opened.
	text := log.rest()
	if strings.TrimSpace(text) == "" {
		text = string(stderr)
	}
	return Login{}, loginFailure(text, cmd.ProcessState, runErr)
}

// loginLines keeps what LoginOffer reads of OpenSSH's log as it arrives,
// each line once it ends: the first line of each answer form
// (answerLines), and the last of the other lines (tail). Every line, and
// the line not yet ended (partial), is cut to its last lineSize bytes, so
// what it holds is bounded whatever the device sends. Once OpenSSH says a
// device took the "none" request it calls loggedIn, which ends the run:
// the login is in, and nothing is to follow. Only os/exec's copy of
// standard output writes to it.
type loginLines struct {
	answers  []string
	found    [len(answerLines)]bool
	tail     tail
	partial  []byte
	loggedIn func()
}

func (l *loginLines) Write(p []byte) (int, error) {
	n := len(p)
	for {
		end := bytes.IndexByte(p, '\n')
		if end < 0 {
			break
		}
		l.line(lastBytes(append(l.partial, p[:end]...), lineSize))
		l.partial, p = l.partial[:0], p[end+1:]
	}
	l.partial = append(l.partial, p...)
	if len(l.partial) > 2*lineSize {
		l.partial = append(l.partial[:0], lastBytes(l.partial, lineSize)...)
	}
	return n, nil
}

// line keeps one ended line: as an answer when it is the first of its
// form, else at the tail's end.
func (l *loginLines) line(text []byte) {
	text = bytes.TrimSuffix(text, []byte("\r"))
	for i, form := range answerLines {
		if !l.found[i] && form.Match(text) {
			l.found[i] = true
			l.answers = append(l.answers, string(text))
			if form == noneLine {
				l.loggedIn()
			}
			return
		}
	}
	l.tail.Write(append(text, '\n'))
}

// answer is the answer lines and the line not ended, for readLogin.
func (l *loginLines) answer() string {
	return strings.Join(l.answers, "\n") + "\n" + string(l.partial)
}

// rest is the tail and the line not ended, for loginFailure.
func (l *loginLines) rest() string { return string(l.tail) + string(l.partial) }

// tail keeps the last tailSize to twice tailSize bytes written to it.
type tail []byte

func (t *tail) Write(p []byte) (int, error) {
	*t = append(*t, p...)
	if len(*t) > 2*tailSize {
		*t = append((*t)[:0], lastBytes(*t, tailSize)...)
	}
	return len(p), nil
}

// lastBytes is b's last n bytes, or b.
func lastBytes(b []byte, n int) []byte { return b[max(len(b)-n, 0):] }

// readLogin reads the device's answer from OpenSSH's -v lines: the first
// server-sig-algs line, and the first "Authentications that can continue"
// line, the answer to the "none" request, or a login by "none", the method
// none. answered is false when neither of the last two is there.
func readLogin(text string) (login Login, answered bool) {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := sigAlgsLine.FindStringSubmatch(line); m != nil && login.SigAlgs == nil {
			login.SigAlgs = names(m[1])
		}
		if m := methodsLine.FindStringSubmatch(line); m != nil {
			login.Methods = names(m[1])
			return login, true
		}
		if noneLine.MatchString(line) {
			login.Methods = []string{"none"}
			return login, true
		}
	}
	return Login{}, false
}

// names splits a comma-separated name-list; an empty one holds none.
func names(list string) []string {
	if list == "" {
		return []string{}
	}
	return strings.Split(list, ",")
}

// loginFailure is why a run ended without the device's answer: OpenSSH's
// own line for it (lastFailure), else its last line that is no debug line,
// else how ssh ended (state, or runErr when it did not start or end well).
func loginFailure(text string, state *os.ProcessState, runErr error) error {
	if line, _ := lastFailure(text); line != "" {
		return errors.New(line)
	}
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" && !strings.HasPrefix(line, "debug") {
			return errors.New(line)
		}
	}
	if runErr != nil {
		return fmt.Errorf("ssh: %w", runErr)
	}
	return errors.New("ssh: " + state.String())
}
