// Package askpass implements the authenticated local callback that delivers
// the session's already-resolved username and password to OpenSSH, each at
// most once, and in a login the operator's answer to a prompt it does not
// answer itself.
package askpass

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
)

const (
	SocketEnv = "KARVI_ASKPASS_SOCKET"
	TokenEnv  = "KARVI_ASKPASS_TOKEN"
	// LoginEnv, set to 1, tells the helper it serves a login, where an
	// operator may be typing the answer: it waits on the broker without the
	// exchange's bound.
	LoginEnv = "KARVI_ASKPASS_LOGIN"
)

// exchangeTimeout bounds one exchange on both sides, except an operator's
// answer in a login; a variable the tests shorten.
var exchangeTimeout = 10 * time.Second

// ErrNoOperator is an Operator hook's answer where there is no terminal to
// ask: the prompt is answered as in a command session.
var ErrNoOperator error = noOperator{}

type noOperator struct{}

func (noOperator) Error() string { return "no terminal to ask the operator" }

type request struct {
	Token  string `json:"token"`
	Prompt string `json:"prompt"`
}
type response struct {
	// Secret is encoded as base64 by encoding/json. Keeping it as bytes lets
	// both sides wipe their explicit working copy after the exchange.
	Secret []byte `json:"secret,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Material is what the broker answers from: the login's username and
// password, the two fields OpenSSH asks for.
type Material interface {
	UsernameSet() bool
	PasswordSet() bool
	WithUsername(func([]byte) error) error
	WithPassword(func([]byte) error) error
}

// Hooks are a broker's calls into the transport it serves, each optional.
type Hooks struct {
	// Requested is called when a request bearing the token arrives, before
	// it is answered: OpenSSH asks only once key exchange is done, so a
	// login reads the trust store then (Driver.Interactive).
	Requested func()
	// End is called when the broker ends the connection it serves (Err),
	// before its refusal goes back, and ends OpenSSH, which is then waiting
	// on the helper: refused, OpenSSH would send the device an empty answer
	// and go on to the password method. End must not call Close.
	End func()
	// Operator, set in a login, asks the operator at the terminal OpenSSH's
	// prompt as it was given and returns the line typed, which goes to
	// OpenSSH and is then wiped: a change prompt, a prompt no list matches,
	// and a field already answered go to it, the operator taking as long as
	// the operator takes.
	// ErrNoOperator answers the prompt as a command session does; another
	// error ends the connection (Err).
	Operator func(prompt string) ([]byte, error)
}

type Broker struct {
	socket, token string
	listener      net.Listener
	material      Material
	hooks         Hooks
	done          chan struct{}
	once          sync.Once
	// answered holds the fields given to OpenSSH (FieldUsername,
	// FieldPassword); serve alone writes it.
	answered map[string]bool
	mu       sync.Mutex // err, and answered outside serve
	err      error      // why the broker ended the connection, once it has
	// ending serializes an end with Close: once closed, the login it
	// served is over, and a request still in hand ends nothing.
	ending sync.Mutex
	closed bool
}

// Start serves OpenSSH's askpass helper on a socket in dir until Close,
// five minutes at most, calling hooks as it goes: the username and the
// password each at most once, and a request that would have either a second
// time, a change prompt, or a request without the token ends the connection
// (Err), except that in a login (Hooks.Operator) the operator answers a
// second ask, a change prompt, and a prompt no list matches.
func Start(dir string, material Material, hooks Hooks) (*Broker, error) {
	if material == nil {
		return nil, errorcodes.Errorf("askpass_material_missing", "credential material is nil")
	}
	// dir is the scratch directory, which as a rule exists already and may be
	// the operator's own (tempdir). karvi sets permissions only on what it
	// creates, so a missing directory is made 0700 and an existing one is left
	// as it is; the socket below is 0600 and answers only to the token.
	if err := osutil.MakeDirectories(dir, 0700); err != nil {
		return nil, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(raw)
	socket := filepath.Join(dir, osutil.AskpassSocketName(token[:16]))
	ln, err := net.Listen("unix", socket)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(socket, 0600); err != nil {
		ln.Close()
		os.Remove(socket)
		return nil, err
	}
	b := &Broker{socket: socket, token: token, listener: ln, material: material, hooks: hooks, done: make(chan struct{}), answered: map[string]bool{}}
	go b.serve()
	return b, nil
}
func (b *Broker) Environment() []string {
	env := []string{SocketEnv + "=" + b.socket, TokenEnv + "=" + b.token}
	if b.hooks.Operator != nil {
		env = append(env, LoginEnv+"=1")
	}
	return env
}
func (b *Broker) Close() {
	b.once.Do(func() {
		b.ending.Lock()
		b.closed = true
		b.ending.Unlock()
		if b.listener != nil {
			b.listener.Close()
		}
		os.Remove(b.socket)
		close(b.done)
	})
}
func (b *Broker) Wait(timeout time.Duration) {
	select {
	case <-b.done:
	case <-time.After(timeout):
		b.Close()
	}
}

// serve answers the helper's requests one at a time, in OpenSSH's order,
// until Close, the five minutes, or a request that ends the connection.
func (b *Broker) serve() {
	defer b.Close()
	_ = b.listener.(*net.UnixListener).SetDeadline(time.Now().Add(5 * time.Minute))
	for {
		conn, err := b.listener.Accept()
		if err != nil {
			return
		}
		ended := b.answer(conn)
		conn.Close()
		if ended {
			return
		}
	}
}

// answer serves one request on conn, within the exchange's ten seconds
// (an operator's answer aside), and reports whether it ended the
// connection.
func (b *Broker) answer(conn net.Conn) bool {
	_ = conn.SetDeadline(time.Now().Add(exchangeTimeout))
	var req request
	if err := json.NewDecoder(io.LimitReader(bufio.NewReader(conn), 64*1024)).Decode(&req); err != nil {
		return b.end(conn, errorcodes.Errorf("askpass_request_invalid", "the askpass broker cannot decode a request"))
	}
	expected, _ := hex.DecodeString(b.token)
	got, err := hex.DecodeString(req.Token)
	if err != nil || len(got) != len(expected) || subtle.ConstantTimeCompare(got, expected) != 1 {
		return b.end(conn, errorcodes.Errorf("askpass_auth_failed", "a request to the askpass broker bears the wrong token"))
	}
	if b.hooks.Requested != nil {
		b.hooks.Requested()
	}
	words, asked := openSSHWords(req.Prompt)
	if !asked {
		return refuse(conn, "askpass_prompt_unrecognized")
	}
	field := Field(words)
	stored := field == FieldUsername || field == FieldPassword
	if !stored || b.answered[field] {
		// A change prompt, one no list matches, or a field already
		// answered: the operator's in a login.
		if ended, asked := b.operator(conn, req.Prompt); asked {
			return ended
		}
		switch {
		case field == FieldChange:
			return b.end(conn, ChangeRequested(words))
		case stored:
			return b.end(conn, AskedAgain(field))
		default:
			return refuse(conn, "askpass_prompt_unrecognized")
		}
	}
	var secret []byte
	collect := func(v []byte) error { secret = append(secret, v...); return nil }
	// A field that does not resolve is refused as one unset, and is not
	// answered.
	if field == FieldUsername {
		if !b.material.UsernameSet() || b.material.WithUsername(collect) != nil {
			wipe(secret)
			return refuse(conn, "askpass_username_unset")
		}
	} else {
		if !b.material.PasswordSet() || b.material.WithPassword(collect) != nil {
			wipe(secret)
			return refuse(conn, "askpass_password_unset")
		}
	}
	b.mu.Lock()
	b.answered[field] = true
	b.mu.Unlock()
	_ = json.NewEncoder(conn).Encode(response{Secret: secret})
	wipe(secret)
	return false
}

// operator asks the Operator hook for prompt and sends the line typed, the
// exchange's bound, which passes while the operator types (the connection
// idle), renewed for the answer; asked is false where there is no operator
// (no hook, or no terminal), the prompt then answered as in a command
// session.
func (b *Broker) operator(conn net.Conn, prompt string) (ended, asked bool) {
	if b.hooks.Operator == nil {
		return false, false
	}
	typed, err := b.hooks.Operator(prompt)
	defer wipe(typed)
	_ = conn.SetDeadline(time.Now().Add(exchangeTimeout))
	if errors.Is(err, ErrNoOperator) {
		return false, false
	}
	if err != nil {
		return b.end(conn, err), true
	}
	_ = json.NewEncoder(conn).Encode(response{Secret: typed})
	return false, true
}

// refuse sends code as the request's refusal, OpenSSH then sending the
// device an empty answer; the broker serves on.
func refuse(conn net.Conn, code string) bool {
	_ = json.NewEncoder(conn).Encode(response{Error: code})
	return false
}

// end records err as why the broker ended the connection, calls the End
// hook, and sends err's code as the refusal; once closed it records nothing
// and calls no hook: the login is over.
func (b *Broker) end(conn net.Conn, err error) bool {
	b.ending.Lock()
	if !b.closed {
		b.mu.Lock()
		b.err = err
		b.mu.Unlock()
		if b.hooks.End != nil {
			b.hooks.End()
		}
	}
	b.ending.Unlock()
	_ = json.NewEncoder(conn).Encode(response{Error: errorcodes.Of(err)})
	return true
}

// Err returns why the broker ended the connection it serves, once it has: a
// change prompt (ChangeRequested), a field asked a second time
// (AskedAgain), a request without the token (askpass_auth_failed,
// askpass_request_invalid), or the Operator hook's error; or nil.
func (b *Broker) Err() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err
}

// PasswordSent says whether OpenSSH was given the password.
func (b *Broker) PasswordSent() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.answered[FieldPassword]
}

// ChangeRequested is the error a change prompt ends the connection with, on
// both SSH transports; prompt is the prompt's own words.
func ChangeRequested(prompt string) error {
	return errorcodes.Errorf("authentication_change_requested", "the device asks to change a secret: %q", prompt)
}

// AskedAgain is the error a prompt asking for a field already answered
// (FieldUsername, FieldPassword) ends the connection with, on both SSH
// transports: the device refused it, and karvi does not try again.
func AskedAgain(field string) error {
	return errorcodes.Errorf("authentication_failed", "device refused %s", field)
}

// Refused is the message of a login to target that the device ended with no
// second ask, on both SSH transports: it refused the password sent or the keys
// offered, or karvi had no method to offer it.
func Refused(username, target string, passwordSent, keyOffered bool) string {
	why := "no login method left to offer"
	switch {
	case passwordSent:
		why = "device refused password"
	case keyOffered:
		why = "device refused key"
	}
	return fmt.Sprintf("SSH authentication failed for %s at %s: %s", username, target, why)
}

// RefusedDisconnect is the pattern that begins a device's own words when its
// disconnect refuses the login, on both SSH transports. Any other disconnect
// ends the connection, not the login. A server written with x/crypto begins
// the second in lower case.
const RefusedDisconnect = `(Authentication failed|[Tt]oo many authentication failures)\b`

// openSSHPrefix is the user@host OpenSSH puts before a device's prompt, the
// host being the HostKeyAlias: "user@host's " in its password method's
// prompt and "(user@host) " before a keyboard-interactive server's. Neither
// name holds a space; a user may hold an @, a host none.
var openSSHPrefix = regexp.MustCompile(`^(?:\S*@[^@\s]*'s |\(\S*@[^@\s()]*\) )`)

// openSSHWords returns a prompt's own words, the user@host before them cut,
// and whether OpenSSH asks it for a device. OpenSSH's own questions begin
// otherwise: a key's passphrase, a FIDO or PKCS#11 PIN, user presence, the
// host key, and a password change ("Enter user@host's old password: ").
func openSSHWords(prompt string) (string, bool) {
	at := openSSHPrefix.FindStringIndex(prompt)
	if at == nil {
		return "", false
	}
	return prompt[at[1]:], true
}

// What a prompt asks for (Field).
const (
	FieldChange   = "change"
	FieldUsername = "username"
	FieldPassword = "password"
)

// promptPatterns are the RE2 patterns Field matches a prompt against,
// case-insensitively, list by list in this order. Each is a word of its own
// (promptEdgeStart, promptEdgeEnd), so a device named in a prompt (pin-gw1, repeater1,
// new-rtr1) is not a field's word; user alone is found inside a word.
var promptPatterns = []struct {
	field    string
	patterns []string
}{
	// A new, next, or confirmed secret, or a yes/no question in setting one.
	{FieldChange, []string{`new`, `next`, `re-?enter(ed)?`, `re-?typed?`, `(re)?confirm(ed)?`, `verify`, `repeat(ed)?`, `again`, `once more`, `chang(e|ed|es|ing)`, `renew(ed)?`, `generat(e|es|ed|ing)`, `creat(e|ed)`, `\(y/n\)`, `\[y/n\]`, `yes/no`}},
	// Any prompt naming user ("Password for user jsmith:" among them), a
	// login, or a name.
	{FieldUsername, []string{`[\w-]*user[\w-]*`, `log ?[io]n`, `name\s*:`}},
	// A password, passcode, passphrase, PIN, token, code, or OTP.
	{FieldPassword, []string{`passw\w*`, `passcode`, `passphrase`, `pass\s*:`, `pin`, `token(code)?`, `code`, `otp`}},
}

// promptEdgeStart and promptEdgeEnd make a pattern a word of its own:
// where its match's own first or last character is an ASCII letter, digit,
// or underscore, the character beside it is none of those and no hyphen,
// which would join the match to a longer word (pin-gw1, repeater1); a
// bracket or colon at a match's end stands as it is (PIN(y/n)?, Name:x).
// Before the match: the start, a character neither, a word character with
// a boundary after it, or a hyphen with none; after it, the same mirrored.
const promptEdgeStart, promptEdgeEnd = `(?:^|[^\w-]|\w\b|-\B)`, `(?:$|[^\w-]|\b\w|\B-)`

// promptList is one of promptPatterns' lists, compiled as one expression.
type promptList struct {
	field string
	re    *regexp.Regexp
}

var promptLists = func() []promptList {
	lists := make([]promptList, len(promptPatterns))
	for i, l := range promptPatterns {
		words := make([]string, len(l.patterns))
		for j, p := range l.patterns {
			words[j] = promptEdgeStart + `(?:` + p + `)` + promptEdgeEnd
		}
		lists[i] = promptList{field: l.field, re: regexp.MustCompile(`(?i)(?:` + strings.Join(words, `|`) + `)`)}
	}
	return lists
}()

// Field names what a device's prompt asks for, by the first of
// promptPatterns' lists to match it: FieldChange, a change of a secret,
// which karvi does not answer (in a login the operator does);
// FieldUsername; FieldPassword; or "" for no list, an empty answer (in a
// login the operator's). Both SSH transports answer by it, the broker here
// (the prompt's words, OpenSSH's user@host cut) and the native transport's
// keyboard-interactive. The enable secret is never an answer: a command
// session sends it in-band, and a login leaves it to the operator.
func Field(prompt string) string {
	for _, l := range promptLists {
		if l.re.MatchString(prompt) {
			return l.field
		}
	}
	return ""
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// HelperMain is the complete karvi-askpass process implementation.
func HelperMain(args []string) int {
	prompt := ""
	if len(args) > 0 {
		prompt = args[0]
	}
	return helper(os.Getenv(SocketEnv), os.Getenv(TokenEnv), os.Getenv(LoginEnv) == "1", prompt, os.Stdout)
}

// helper asks the broker at socket for prompt and writes its answer and a
// newline to out, the exit status 0; in a login it waits on the broker
// without the exchange's bound, an operator perhaps typing.
func helper(socket, token string, login bool, prompt string, out io.Writer) int {
	if socket == "" || token == "" {
		return 2
	}
	conn, err := net.DialTimeout("unix", socket, 5*time.Second)
	if err != nil {
		return 3
	}
	defer conn.Close()
	if !login {
		_ = conn.SetDeadline(time.Now().Add(exchangeTimeout))
	}
	if err := json.NewEncoder(conn).Encode(request{Token: token, Prompt: prompt}); err != nil {
		return 4
	}
	var resp response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil || resp.Error != "" {
		return 5
	}
	defer wipe(resp.Secret)
	if _, err := out.Write(resp.Secret); err != nil {
		return 6
	}
	if _, err := out.Write([]byte{'\n'}); err != nil {
		return 6
	}
	return 0
}
