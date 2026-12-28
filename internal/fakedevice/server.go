// Package fakedevice is an in-process SSH server, the engineering fixture for
// both transports, with two personas sharing its host keys, algorithms,
// keepalives, and recording. The IOS XE persona, the default, answers like a
// Cisco IOS XE device: password authentication, a PTY shell, the user-exec
// and privilege-exec prompts, enable with a secret, paging commands, a few
// show commands, the device's "% Invalid input" line, the [confirm] and value
// prompts of a few interactive commands, and exit; it refuses exec requests,
// as a device session never makes one (contract rule 1). The Linux persona
// (linux.go) answers exec requests from a fixed table, sudo among them in
// either sudo's form (sudo.go), and has a bash-like shell for linux_shell.
// Both record every input line and exec request, every PTY request, the
// session channels per connection, every signal request, and every login
// request, so a test can assert what a transport asked for. It needs
// golang.org/x/crypto/ssh, which go.mod and vendor/ carry for the native
// transport.
package fakedevice

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
)

// The personas.
const (
	PersonaIOSXE = "iosxe" // the default
	PersonaLinux = "linux"
)

// The ways a connection is ended (End, and the shell's "show reset" and
// "show close").
const (
	EndReset = "reset" // a TCP reset
	EndClose = "close" // the SSH connection closed with no message: a TCP close
)

// Options configure a server.
type Options struct {
	// Persona is PersonaIOSXE (also "") or PersonaLinux.
	Persona  string
	Hostname string // prompt stem; default "Router", or "fake" under PersonaLinux
	Username string // default "netops"
	Password string // default "pw"
	// Enable is the enable secret; "" means enable needs no secret. Under
	// PersonaLinux it is sudo's password with SudoAsks; "" means the login
	// password, as sudo's own default.
	Enable string
	// Delay holds per-command delays before the response is written.
	// Delay["show slow"] is also how long "show hold" holds its prompt
	// after its lines.
	Delay map[string]time.Duration
	// LoginDelay is the wait before the shell's first prompt; SecretDelay the
	// wait before the answer to the enable secret. Delay["enable"] is the
	// wait before the Password: prompt.
	LoginDelay, SecretDelay time.Duration
	// DripInterval is the wait between the three lines "show drip" answers,
	// output that arrives while the command runs (a live view's case);
	// DripGate, when given, is received from in its place, once before
	// each line after the first.
	DripInterval time.Duration
	DripGate     <-chan struct{}
	// EchoSecret echoes the enable secret as it is typed, as a misconfigured
	// device or terminal server may: the case that proves the secret reaches
	// no output file even then.
	EchoSecret bool
	// BigLines is the line count "show big" produces.
	BigLines int
	// StartPrivileged starts the shell at the privilege-exec prompt.
	StartPrivileged bool
	// Unsaved starts each shell with the running configuration modified, so
	// "reload" first asks "System configuration has been modified. Save?
	// [yes/no]: " and "copy running-config startup-config" clears the state.
	Unsaved bool
	// Port is the 127.0.0.1 port to listen on; zero takes a free one. A
	// host-key identity holds the port, so a restarted server that is to
	// be the same device listens where it did.
	Port int
	// HostKeySeed is the 32-byte seed every host key comes from: it is the
	// ed25519 key's own seed, and each other key comes from it and the
	// key's kind. The same seed gives the same keys; empty takes a random
	// seed, so a restarted server presents changed keys. RekeyHostKeys
	// changes chosen keys.
	HostKeySeed []byte
	// ExtraHostKeys adds host keys beside the ed25519 one: "ecdsa256",
	// "ecdsa384", "ecdsa521", "rsa", "mldsa44", "mldsa65", "mldsa87", and
	// "mldsa44-ed25519" (ML-DSA-44 and Ed25519 together).
	ExtraHostKeys []string
	// RekeyHostKeys gives each kind it names, "ed25519" or a kind of
	// ExtraHostKeys, another key from the same seed; every other kind keeps
	// its key. So a test can change one key of a device. Start refuses a
	// kind the server does not serve.
	RekeyHostKeys []string
	// HostKeyAlgorithms are the host-key algorithms the server offers, in
	// order; empty offers every key's. The server then serves only the
	// keys they name, and each key signs with only the names given. x/crypto
	// offers a key's names together, and an RSA key's in its own order
	// (rsa-sha2-256, rsa-sha2-512, ssh-rsa), so Start refuses a list in
	// another order.
	HostKeyAlgorithms []string
	// RSASHA1Only replaces every host key with one RSA key that signs only
	// with ssh-rsa (SHA-1): a legacy device. It is HostKeyAlgorithms
	// ["ssh-rsa"] with the RSA key alone, so the two are not set together.
	RSASHA1Only bool
	// ServerVersion is the version line the server sends, such as
	// "SSH-2.0-Cisco-1.25"; empty sends x/crypto's, "SSH-2.0-Go". Start
	// refuses a line no client could read (checkVersion).
	ServerVersion string
	// KeyExchanges, Ciphers, and MACs limit what the server offers, as a
	// device with only those algorithms; empty keeps x/crypto's defaults.
	// Start refuses a name x/crypto does not implement. x/crypto adds
	// curve25519-sha256@libssh.org after curve25519-sha256 when the list
	// lacks it, and its strict-kex marker at the end of the kex list.
	KeyExchanges, Ciphers, MACs []string
	// AuthorizedKeys, in authorized_keys form, are the public keys that log
	// in as Username beside the password; empty accepts no key.
	AuthorizedKeys []byte
	// PublicKeyAlgorithms limits the signature algorithms a key may log in
	// with, as a server whose PubkeyAcceptedAlgorithms holds only those
	// (OpenSSH's default leaves out ssh-rsa); empty keeps x/crypto's defaults.
	// It is also the list the server sends in server-sig-algs. Start
	// refuses a name x/crypto does not implement.
	PublicKeyAlgorithms []string
	// NoKeyboardInteractive refuses the keyboard-interactive method, as a
	// server that takes the password method alone. NoPassword and
	// NoPublicKey refuse those methods. The server does not list a method
	// it refuses. At least one method stays on.
	NoKeyboardInteractive, NoPassword, NoPublicKey bool
	// KbdPrompts are the keyboard-interactive prompts, each with the field
	// it takes, in one round or, where a prompt begins one (NewRound), in
	// several, asked in turn; a round passes when every answer is its
	// field's, and the method when every round does. Empty asks "Password: "
	// for the password and records nothing; set, each answer, and each
	// password-method attempt, is recorded by what it held (KbdAnswers).
	KbdPrompts []KbdPrompt
	// SudoAsks makes the Linux persona's sudo need a password (Enable):
	// sudo -n is refused and sudo -S prompts on stderr. Without it every
	// sudo command runs as root with none asked, as under NOPASSWD.
	SudoAsks bool
	// SudoRS gives the Linux persona's sudo sudo-rs's prompt and messages
	// (Ubuntu 26.04's sudo), classic sudo's (sudo.ws) otherwise.
	SudoRS bool
	// Decorations gives the Linux persona's shell bash's: the bracketed-paste
	// switches, the window title, and the coloured prompt.
	Decorations bool
}

// PTYRequest is one pty-req a client sent.
type PTYRequest struct {
	Term          string
	Columns, Rows uint32
	ModeBytes     int
}

// KbdPrompt is a keyboard-interactive prompt and the field it takes:
// "password", "username", "empty", an empty answer, or "other", an answer
// none of those (one an operator typed). NewRound begins a
// round after the one before it has passed, as a SecurID server asks for a
// new PIN once the passcode is taken.
type KbdPrompt struct {
	Prompt, Want string
	NewRound     bool
}

// Login is one record of the login log (Logins). The command writes each
// as one JSON line.
type Login struct {
	// Method is the request's method: "none", "password",
	// "keyboard-interactive", "publickey", or another a client named.
	Method string `json:"method"`
	User   string `json:"user"`
	// Key and Fingerprint are a publickey record's key type and SHA256
	// fingerprint.
	Key         string `json:"key,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	// Signature is true for a publickey record of a signature that
	// verified. Algorithm is then the algorithm the client signed with:
	// rsa-sha2-512 or ssh-rsa, for example, for an RSA key.
	Signature bool   `json:"signature"`
	Algorithm string `json:"algorithm,omitempty"`
	// Result is "accepted" or "refused".
	Result string `json:"result"`
	// Reason is x/crypto's, for a publickey request it refused before the
	// server saw the key.
	Reason string `json:"reason,omitempty"`
}

// The login log's results.
const (
	LoginAccepted = "accepted"
	LoginRefused  = "refused"
)

// errKeyRefused is the server's answer to a key it does not take, so the
// login log can tell it from x/crypto's own refusals.
var errKeyRefused = errors.New("key refused")

// Server is a running fake.
type Server struct {
	opts     Options
	listener net.Listener
	keys     []ssh.PublicKey
	config   *ssh.ServerConfig

	mu          sync.Mutex
	authorized  map[string]bool // fingerprints of the authorized keys
	logins      []Login         // the login log
	keyLogins   []string        // fingerprints of the keys that logged in
	kbdAnswers  []string        // under KbdPrompts: "PROMPT FIELD" per answer, "password-method FIELD" per attempt
	connections int
	sessions    int
	lines       []string
	ptys        []PTYRequest
	channels    []int    // session channels per authenticated connection
	signals     []string // signal requests, "NAME" each
	leftRunning []string // exec lines whose channel closed while they ran
	wg          sync.WaitGroup
	// muted, set by "show mute", is a peer gone silent with the connection
	// up: nothing more is answered, keepalive requests included.
	muted      atomic.Bool
	keepalives atomic.Int64
	// links are the open authenticated connections, for End.
	links map[*link]struct{}
}

// link is one authenticated connection: its socket and the SSH connection
// on it.
type link struct {
	raw  net.Conn
	conn *ssh.ServerConn
}

// end ends the connection as a device does: EndReset, or EndClose.
func (l *link) end(way string) {
	if tcp, ok := l.raw.(*net.TCPConn); ok && way == EndReset {
		_ = tcp.SetLinger(0)
		_ = tcp.Close()
		return
	}
	_ = l.conn.Close()
}

// End ends every open connection as a device does: EndReset, a TCP reset,
// or EndClose, the SSH connection closed with no message. The shell's "show
// reset" and "show close" end their own connection the same ways.
func (s *Server) End(way string) {
	s.mu.Lock()
	links := make([]*link, 0, len(s.links))
	for l := range s.links {
		links = append(links, l)
	}
	s.mu.Unlock()
	for _, l := range links {
		l.end(way)
	}
}

// Start listens on 127.0.0.1 and serves until Close.
func Start(opts Options) (*Server, error) {
	switch opts.Persona {
	case "":
		opts.Persona = PersonaIOSXE
	case PersonaIOSXE, PersonaLinux:
	default:
		return nil, fmt.Errorf("unknown persona %q", opts.Persona)
	}
	for _, p := range opts.KbdPrompts {
		switch p.Want {
		case "password", "username", "empty", "other":
		default:
			return nil, fmt.Errorf("keyboard-interactive prompt %q: field %q is not password, username, empty, or other", p.Prompt, p.Want)
		}
	}
	if opts.NoKeyboardInteractive && opts.NoPassword && opts.NoPublicKey {
		return nil, errors.New("no login method left: NoKeyboardInteractive, NoPassword, and NoPublicKey are all set")
	}
	if err := checkVersion(opts.ServerVersion); err != nil {
		return nil, err
	}
	if err := checkAlgorithms(opts); err != nil {
		return nil, err
	}
	if opts.Hostname == "" {
		opts.Hostname = "Router"
		if opts.Persona == PersonaLinux {
			opts.Hostname = "fake"
		}
	}
	if opts.Username == "" {
		opts.Username = "netops"
	}
	if opts.Password == "" {
		opts.Password = "pw"
	}
	if opts.BigLines == 0 {
		opts.BigLines = 1000
	}
	s := &Server{opts: opts, authorized: map[string]bool{}}
	for rest := opts.AuthorizedKeys; len(bytes.TrimSpace(rest)) > 0; {
		key, _, _, next, err := ssh.ParseAuthorizedKey(rest)
		if err != nil {
			return nil, fmt.Errorf("authorized keys: %w", err)
		}
		s.authorized[ssh.FingerprintSHA256(key)] = true
		rest = next
	}
	s.config = &ssh.ServerConfig{
		// x/crypto asks once per key offered and caches the answer for the
		// signature that follows; the key that logged in is the connection's
		// permission, recorded once the handshake ends.
		PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			fingerprint := ssh.FingerprintSHA256(key)
			s.mu.Lock()
			defer s.mu.Unlock()
			taken := meta.User() == opts.Username && s.authorized[fingerprint]
			login := Login{Method: "publickey", User: meta.User(), Key: key.Type(), Fingerprint: fingerprint, Result: LoginRefused}
			if taken {
				login.Result = LoginAccepted
			}
			s.logins = append(s.logins, login)
			if taken {
				return &ssh.Permissions{Extensions: map[string]string{"key": fingerprint}}, nil
			}
			return nil, fmt.Errorf("%w: %s for %q", errKeyRefused, fingerprint, meta.User())
		},
		// x/crypto calls this once a signature from a key the server takes
		// has verified.
		VerifiedPublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey, permissions *ssh.Permissions, algorithm string) (*ssh.Permissions, error) {
			s.recordLogin(Login{Method: "publickey", User: meta.User(), Key: key.Type(), Fingerprint: ssh.FingerprintSHA256(key), Signature: true, Algorithm: algorithm, Result: LoginAccepted})
			return permissions, nil
		},
		// x/crypto calls this after every request but a key query the
		// server takes. The two callbacks above record the server's own
		// publickey answers; this records every other request.
		AuthLogCallback: func(meta ssh.ConnMetadata, method string, err error) {
			login := Login{Method: method, User: meta.User(), Result: LoginAccepted}
			switch {
			case method == "publickey" && (err == nil || errors.Is(err, errKeyRefused)):
				return
			case method == "publickey":
				login.Result, login.Reason = LoginRefused, err.Error()
			case err != nil:
				login.Result = LoginRefused
			}
			s.recordLogin(login)
		},
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if len(opts.KbdPrompts) > 0 {
				s.mu.Lock()
				s.kbdAnswers = append(s.kbdAnswers, "password-method "+s.held(string(password)))
				s.mu.Unlock()
			}
			if meta.User() == opts.Username && string(password) == opts.Password {
				return nil, nil
			}
			return nil, fmt.Errorf("password rejected for %q", meta.User())
		},
		KeyboardInteractiveCallback: func(meta ssh.ConnMetadata, client ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
			if len(opts.KbdPrompts) > 0 {
				return s.kbdMethod(meta, client)
			}
			answers, err := client("", "", []string{"Password: "}, []bool{false})
			if err != nil {
				return nil, err
			}
			if meta.User() == opts.Username && len(answers) == 1 && answers[0] == opts.Password {
				return nil, nil
			}
			return nil, fmt.Errorf("password rejected for %q", meta.User())
		},
		ServerVersion: opts.ServerVersion,
	}
	if opts.NoKeyboardInteractive {
		s.config.KeyboardInteractiveCallback = nil
	}
	if opts.NoPassword {
		s.config.PasswordCallback = nil
	}
	if opts.NoPublicKey {
		s.config.PublicKeyCallback = nil
	}
	s.config.Config.KeyExchanges = opts.KeyExchanges
	s.config.Config.Ciphers = opts.Ciphers
	s.config.Config.MACs = opts.MACs
	s.config.PublicKeyAuthAlgorithms = opts.PublicKeyAlgorithms
	signers, err := hostSigners(opts)
	if err != nil {
		return nil, err
	}
	for _, signer := range signers {
		s.config.AddHostKey(signer)
		s.keys = append(s.keys, signer.PublicKey())
	}
	s.listener, err = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(opts.Port)))
	if err != nil {
		return nil, err
	}
	s.wg.Add(1)
	go s.serve()
	return s, nil
}

// checkVersion refuses a version line no client could read (RFC 4253
// section 4.2): every connection would fail. Empty sends x/crypto's.
func checkVersion(version string) error {
	switch {
	case version == "":
		return nil
	case !strings.HasPrefix(version, "SSH-"):
		return fmt.Errorf("server version %q does not start with SSH-", version)
	case len(version) > 253:
		return fmt.Errorf("server version is %d bytes, over 253", len(version))
	case strings.ContainsFunc(version, func(r rune) bool { return r < 32 || r == 127 }):
		return fmt.Errorf("server version %q holds a control character", version)
	}
	return nil
}

// checkAlgorithms refuses a name in the algorithm lists that x/crypto does
// not implement. x/crypto would leave it out of the offer without a word,
// and a test would then pass for the wrong reason.
func checkAlgorithms(opts Options) error {
	supported, insecure := ssh.SupportedAlgorithms(), ssh.InsecureAlgorithms()
	// x/crypto implements the libssh name of curve25519-sha256 but does not
	// list it.
	kex := slices.Concat(supported.KeyExchanges, insecure.KeyExchanges, []string{"curve25519-sha256@libssh.org"})
	for _, list := range []struct {
		what         string
		names, known []string
	}{
		{"key exchange", opts.KeyExchanges, kex},
		{"cipher", opts.Ciphers, slices.Concat(supported.Ciphers, insecure.Ciphers)},
		{"MAC", opts.MACs, slices.Concat(supported.MACs, insecure.MACs)},
		{"public key algorithm", opts.PublicKeyAlgorithms, slices.Concat(supported.PublicKeyAuths, insecure.PublicKeyAuths)},
	} {
		for _, name := range list.names {
			if !slices.Contains(list.known, name) {
				return fmt.Errorf("%s %q: x/crypto does not implement it", list.what, name)
			}
		}
	}
	return nil
}

// hostSigners makes the host keys from the seed: the ed25519 key, then
// each extra kind's. Under HostKeyAlgorithms it keeps the keys the list
// names, in its order, each signing with only the names given.
func hostSigners(opts Options) ([]ssh.Signer, error) {
	seed := opts.HostKeySeed
	switch {
	case len(seed) == 0:
		seed = make([]byte, ed25519.SeedSize)
		if _, err := rand.Read(seed); err != nil {
			return nil, err
		}
	case len(seed) != ed25519.SeedSize:
		return nil, fmt.Errorf("host key seed must be %d bytes", ed25519.SeedSize)
	}
	kinds, algorithms := append([]string{"ed25519"}, opts.ExtraHostKeys...), opts.HostKeyAlgorithms
	if opts.RSASHA1Only {
		if len(algorithms) > 0 {
			return nil, errors.New("RSASHA1Only and HostKeyAlgorithms are both set")
		}
		kinds, algorithms = []string{"rsa"}, []string{ssh.KeyAlgoRSA}
	}
	signers := make([]ssh.Signer, 0, len(kinds))
	for i, kind := range kinds {
		if slices.Contains(kinds[:i], kind) {
			return nil, fmt.Errorf("host key type %q is given twice", kind)
		}
		key, err := hostKey(seed, kind, slices.Contains(opts.RekeyHostKeys, kind))
		if err != nil {
			return nil, err
		}
		signer, err := ssh.NewSignerFromKey(key)
		if err != nil {
			return nil, err
		}
		signers = append(signers, signer)
	}
	served := signers
	if len(algorithms) > 0 {
		var err error
		if served, err = offered(signers, algorithms); err != nil {
			return nil, err
		}
	}
	// A kind rekeyed but not served would change nothing, and a test would
	// pass for the wrong reason.
	for i, kind := range opts.RekeyHostKeys {
		if slices.Contains(opts.RekeyHostKeys[:i], kind) {
			return nil, fmt.Errorf("rekeyed host key type %q is given twice", kind)
		}
		j := slices.Index(kinds, kind)
		if j < 0 || !slices.ContainsFunc(served, func(s ssh.Signer) bool { return s.PublicKey().Type() == signers[j].PublicKey().Type() }) {
			return nil, fmt.Errorf("rekeyed host key type %q: the server does not serve it", kind)
		}
	}
	return served, nil
}

// hostKey makes the private key of kind. The ed25519 key is the seed's
// own. Each other key comes from a key derived from the seed and the kind,
// so each kind has its own key and the same seed gives the same keys. A
// rekeyed kind's label also holds "rekeyed", so its key is another one
// that the same seed gives again. ML-DSA needs Go 1.27 and a build without
// the fips140v1.0 tag; x/crypto refuses it otherwise, and so does Start.
func hostKey(seed []byte, kind string, rekeyed bool) (crypto.Signer, error) {
	if kind == "ed25519" && !rekeyed {
		return ed25519.NewKeyFromSeed(seed), nil
	}
	label := "karvi fake device host key " + kind
	if rekeyed {
		label += " rekeyed"
	}
	// 256 bytes cover every kind: an RSA key's two primes take 128 each.
	material, err := hkdf.Key(sha256.New, seed, nil, label, 256)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "ed25519":
		return ed25519.NewKeyFromSeed(material[:ed25519.SeedSize]), nil
	case "ecdsa256":
		return ecdsaKey(elliptic.P256(), material)
	case "ecdsa384":
		return ecdsaKey(elliptic.P384(), material)
	case "ecdsa521":
		return ecdsaKey(elliptic.P521(), material)
	case "rsa":
		return rsaKey(material)
	case "mldsa44":
		return mldsa.NewPrivateKey(mldsa.MLDSA44(), material[:mldsa.PrivateKeySize])
	case "mldsa65":
		return mldsa.NewPrivateKey(mldsa.MLDSA65(), material[:mldsa.PrivateKeySize])
	case "mldsa87":
		return mldsa.NewPrivateKey(mldsa.MLDSA87(), material[:mldsa.PrivateKeySize])
	case "mldsa44-ed25519":
		return ssh.NewCompositePrivateKey(ssh.KeyAlgoMLDSA44Ed25519, material[:mldsa.PrivateKeySize+ed25519.SeedSize])
	}
	return nil, fmt.Errorf("unknown host key type %q", kind)
}

// ecdsaKey makes an ECDSA key on curve from material: its scalar is the
// material, as a number, brought into the range 1 to N-1.
func ecdsaKey(curve elliptic.Curve, material []byte) (*ecdsa.PrivateKey, error) {
	size := (curve.Params().BitSize + 7) / 8
	one := big.NewInt(1)
	d := new(big.Int).SetBytes(material[:size+16])
	d.Mod(d, new(big.Int).Sub(curve.Params().N, one)).Add(d, one)
	return ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, size)))
}

// rsaKey makes a 2048-bit RSA key from 256 bytes of material: each prime is
// the first one after a 1024-bit number made from half of it. crypto/rsa
// cannot do this: it ignores the random source it is given.
func rsaKey(material []byte) (*rsa.PrivateKey, error) {
	const e = 65537
	one, two := big.NewInt(1), big.NewInt(2)
	prime := func(half []byte) *big.Int {
		p := new(big.Int).SetBytes(half)
		// The top two bits make the product 2048 bits long.
		p.SetBit(p, 1023, 1)
		p.SetBit(p, 1022, 1)
		p.SetBit(p, 0, 1)
		for {
			if p.ProbablyPrime(20) && new(big.Int).Mod(new(big.Int).Sub(p, one), big.NewInt(e)).Sign() != 0 {
				return p
			}
			p.Add(p, two)
		}
	}
	p, q := prime(material[:128]), prime(material[128:256])
	if p.Cmp(q) == 0 {
		return nil, errors.New("RSA host key: the two primes are equal")
	}
	phi := new(big.Int).Mul(new(big.Int).Sub(p, one), new(big.Int).Sub(q, one))
	key := &rsa.PrivateKey{
		PublicKey: rsa.PublicKey{N: new(big.Int).Mul(p, q), E: e},
		D:         new(big.Int).ModInverse(big.NewInt(e), phi),
		Primes:    []*big.Int{p, q},
	}
	key.Precompute()
	if err := key.Validate(); err != nil {
		return nil, fmt.Errorf("RSA host key: %w", err)
	}
	return key, nil
}

// offered keeps the signers that algorithms name, in the order the list
// first names each key, each signing with only its names. It refuses a name
// no key signs with, and a list in an order x/crypto does not offer: it
// offers each key's names together, and an RSA key's in its own order.
func offered(signers []ssh.Signer, algorithms []string) ([]ssh.Signer, error) {
	type served struct {
		signer ssh.Signer
		names  []string
	}
	var kept []*served
	for _, name := range algorithms {
		keyType := name
		if name == ssh.KeyAlgoRSASHA256 || name == ssh.KeyAlgoRSASHA512 {
			keyType = ssh.KeyAlgoRSA
		}
		i := slices.IndexFunc(kept, func(k *served) bool { return k.signer.PublicKey().Type() == keyType })
		if i < 0 {
			j := slices.IndexFunc(signers, func(s ssh.Signer) bool { return s.PublicKey().Type() == keyType })
			if j < 0 {
				return nil, fmt.Errorf("host key algorithm %q: no host key of that type", name)
			}
			kept = append(kept, &served{signer: signers[j]})
			i = len(kept) - 1
		}
		kept[i].names = append(kept[i].names, name)
	}
	out := make([]ssh.Signer, 0, len(kept))
	var offer []string
	for _, k := range kept {
		keyType := k.signer.PublicKey().Type()
		names := []string{keyType}
		if keyType == ssh.KeyAlgoRSA {
			names = slices.DeleteFunc([]string{ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSA}, func(n string) bool { return !slices.Contains(k.names, n) })
		}
		signer, err := ssh.NewSignerWithAlgorithms(k.signer.(ssh.AlgorithmSigner), names)
		if err != nil {
			return nil, err
		}
		out = append(out, signer)
		offer = append(offer, names...)
	}
	if !slices.Equal(offer, algorithms) {
		return nil, fmt.Errorf("host key algorithms %s: the server can offer these only as %s", strings.Join(algorithms, ","), strings.Join(offer, ","))
	}
	return out, nil
}

// Addr is the listening address, host:port.
func (s *Server) Addr() string { return s.listener.Addr().String() }

// Port is the listening port.
func (s *Server) Port() int { return s.listener.Addr().(*net.TCPAddr).Port }

// HostKeys are the server's public host keys in authorized-keys form, in
// the order it offers them: the ed25519 key first unless HostKeyAlgorithms
// says otherwise.
func (s *Server) HostKeys() []string {
	out := make([]string, 0, len(s.keys))
	for _, key := range s.keys {
		out = append(out, strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))))
	}
	return out
}

// Connections is the number of TCP connections accepted so far.
func (s *Server) Connections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connections
}

// Keepalives is how many keepalive@openssh.com requests arrived, answered
// or not.
func (s *Server) Keepalives() int { return int(s.keepalives.Load()) }

// Sessions is the number of shells started so far.
func (s *Server) Sessions() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions
}

// Lines returns every input line the shells received, in order; a hidden
// (secret) line is recorded as "<secret>", as is each password line the
// Linux persona's sudo read on an exec channel, and an exec request, refused
// or run, as "exec: TEXT".
func (s *Server) Lines() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.lines...)
}

// kbdMethod asks KbdPrompts round by round, a round only once the one before
// it has passed, and records each answer by what it held: the password, the
// username, empty, or other; never the value.
func (s *Server) kbdMethod(meta ssh.ConnMetadata, client ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
	for _, round := range kbdRounds(s.opts.KbdPrompts) {
		questions := make([]string, len(round))
		for i, p := range round {
			questions[i] = p.Prompt
		}
		answers, err := client("", "", questions, make([]bool, len(questions)))
		if err != nil {
			return nil, err
		}
		pass := meta.User() == s.opts.Username && len(answers) == len(questions)
		s.mu.Lock()
		for i, a := range answers {
			held := s.held(a)
			s.kbdAnswers = append(s.kbdAnswers, fmt.Sprintf("%q %s", questions[i], held))
			if i < len(questions) && held != round[i].Want {
				pass = false
			}
		}
		s.mu.Unlock()
		if !pass {
			return nil, fmt.Errorf("keyboard-interactive answers rejected for %q", meta.User())
		}
	}
	return nil, nil
}

// kbdRounds splits prompts into rounds, a new one at each NewRound.
func kbdRounds(prompts []KbdPrompt) [][]KbdPrompt {
	var rounds [][]KbdPrompt
	for i, p := range prompts {
		if i == 0 || p.NewRound {
			rounds = append(rounds, nil)
		}
		rounds[len(rounds)-1] = append(rounds[len(rounds)-1], p)
	}
	return rounds
}

// held names what an answer held: the password, the username, empty, or
// other; never the value.
func (s *Server) held(answer string) string {
	switch answer {
	case s.opts.Password:
		return "password"
	case s.opts.Username:
		return "username"
	case "":
		return "empty"
	}
	return "other"
}

// KbdAnswers returns, under KbdPrompts, each keyboard-interactive answer as
// "PROMPT FIELD", the prompt quoted and FIELD what the answer held, and
// each password-method attempt as "password-method FIELD".
func (s *Server) KbdAnswers() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.kbdAnswers...)
}

// KeyLogins returns the fingerprint of each key that logged in, in order.
func (s *Server) KeyLogins() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.keyLogins...)
}

// Logins returns the login log, in order. Each "none", password, and
// keyboard-interactive request is one record. For publickey, the server
// records each key it checks (Signature false), then each signature that
// verifies (Signature true, with its Algorithm). x/crypto checks a key once
// for a query and the signed request after it, and checks it again only
// after another key. So the server cannot tell whether a key it refused
// came with a signature. A request x/crypto refuses itself, such as one
// with a key type the server does not take, has no key and x/crypto's
// Reason. A log with no publickey record means no key was tried.
func (s *Server) Logins() []Login {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Login(nil), s.logins...)
}

func (s *Server) recordLogin(l Login) {
	s.mu.Lock()
	s.logins = append(s.logins, l)
	s.mu.Unlock()
}

// Channels returns the session channels each authenticated connection
// opened, in the order the connections authenticated.
func (s *Server) Channels() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int(nil), s.channels...)
}

// Signals returns the name of every signal request received, in order.
func (s *Server) Signals() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.signals...)
}

// LeftRunning returns each exec line whose channel closed while the command
// still ran (a slow command no signal ended), in order.
func (s *Server) LeftRunning() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.leftRunning...)
}

// PTYRequests returns every pty-req received, in order.
func (s *Server) PTYRequests() []PTYRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]PTYRequest(nil), s.ptys...)
}

// Close stops listening and waits for the accept loop.
func (s *Server) Close() {
	s.listener.Close()
	s.wg.Wait()
}

func (s *Server) serve() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.connections++
		s.mu.Unlock()
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	serverConn, chans, reqs, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return // a key scan or a failed authentication
	}
	defer serverConn.Close()
	l := &link{raw: conn, conn: serverConn}
	defer func() {
		s.mu.Lock()
		delete(s.links, l)
		s.mu.Unlock()
	}()
	s.mu.Lock()
	if s.links == nil {
		s.links = map[*link]struct{}{}
	}
	s.links[l] = struct{}{}
	if serverConn.Permissions != nil && serverConn.Permissions.Extensions["key"] != "" {
		s.keyLogins = append(s.keyLogins, serverConn.Permissions.Extensions["key"])
	}
	index := len(s.channels)
	s.channels = append(s.channels, 0)
	s.mu.Unlock()
	go func() {
		for req := range reqs {
			if req.Type == "keepalive@openssh.com" {
				s.keepalives.Add(1)
			}
			if s.muted.Load() {
				continue // a peer gone silent: keepalive requests go unanswered
			}
			if req.WantReply {
				req.Reply(false, nil)
			}
		}
	}()
	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "session only")
			continue
		}
		channel, requests, err := newChannel.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.channels[index]++
		s.mu.Unlock()
		go s.channelRequests(l, channel, requests)
	}
}

func (s *Server) channelRequests(l *link, channel ssh.Channel, requests <-chan *ssh.Request) {
	// signals carries the channel's signal requests to its exec command;
	// gone closes when the channel closes, from either end, or the
	// connection ends.
	signals := make(chan string, 8)
	gone := make(chan struct{})
	defer close(gone)
	for req := range requests {
		switch req.Type {
		case "exec":
			line := sshString(req.Payload)
			s.record("exec: " + line)
			if s.opts.Persona != PersonaLinux {
				reply(req, false)
				continue
			}
			reply(req, true)
			go s.exec(channel, line, signals, gone)
		case "signal":
			name := sshString(req.Payload)
			s.mu.Lock()
			s.signals = append(s.signals, name)
			s.mu.Unlock()
			select {
			case signals <- name:
			default:
			}
			reply(req, true)
		case "pty-req":
			s.recordPTY(req.Payload)
			reply(req, true)
		case "shell":
			reply(req, true)
			s.mu.Lock()
			s.sessions++
			s.mu.Unlock()
			if s.opts.Persona == PersonaLinux {
				go s.linuxShell(channel)
			} else {
				go s.shell(l, channel)
			}
		case "env", "window-change":
			reply(req, true)
		default:
			reply(req, false)
		}
	}
}

// reply answers a request that wants an answer.
func reply(req *ssh.Request, ok bool) {
	if req.WantReply {
		req.Reply(ok, nil)
	}
}

// sshString decodes an SSH string at the start of payload.
func sshString(payload []byte) string {
	if len(payload) < 4 {
		return ""
	}
	n := binary.BigEndian.Uint32(payload)
	if int(n) > len(payload)-4 {
		return ""
	}
	return string(payload[4 : 4+n])
}

func (s *Server) recordPTY(payload []byte) {
	term := sshString(payload)
	rest := payload[min(len(payload), 4+len(term)):]
	var p PTYRequest
	p.Term = term
	if len(rest) >= 16 {
		p.Columns = binary.BigEndian.Uint32(rest[0:4])
		p.Rows = binary.BigEndian.Uint32(rest[4:8])
		modes := rest[16:]
		if len(modes) >= 4 {
			p.ModeBytes = int(binary.BigEndian.Uint32(modes))
		}
	}
	s.mu.Lock()
	s.ptys = append(s.ptys, p)
	s.mu.Unlock()
}

func (s *Server) record(line string) {
	s.mu.Lock()
	s.lines = append(s.lines, line)
	s.mu.Unlock()
}

// The command lines the shell knows: at every prompt, at the privileged
// prompt and below it, and in configuration mode. caret alone reads them, so
// they also hold "show boot", which the shell refuses and a device has, and
// not "quit", which it takes: IOS XE puts the caret of a word like "qzxv"
// under its first letter.
var (
	execCommands = []string{
		"clear counters", "copy running-config startup-config", "disable", "enable", "end", "exit", "logout", "reload",
		"show big", "show clock", "show close", "show drip", "show hold", "show mute", "show privilege", "show reset", "show slow", "show users", "show version",
		"terminal exec prompt timestamp", "terminal length 0", "terminal width 511", "terminal width 512",
	}
	privilegedCommands = []string{"configure terminal", "show boot", "show running-config"}
	configCommands     = []string{"interface "}
)

// caret is the column of the caret under a refused line, from the prompt's
// first column as a device counts it: the first letter that no command known
// at the prompt has there.
func caret(prompt, text string) int {
	known := execCommands
	if strings.HasSuffix(prompt, "#") {
		known = slices.Concat(known, privilegedCommands)
	}
	if strings.HasSuffix(prompt, "(config)#") {
		known = slices.Concat(known, configCommands)
	}
	typed := strings.TrimLeft(text, " ")
	matched := 0
	for _, command := range known {
		n := 0
		for n < min(len(command), len(typed)) && command[n] == typed[n] {
			n++
		}
		matched = max(matched, n)
	}
	return len(prompt) + len(text) - len(typed) + matched
}

// answer is the device's response body to one command line typed at prompt,
// without the prompt that follows.
func (s *Server) answer(prompt, text string) string {
	switch strings.TrimSpace(text) {
	case "", "terminal length 0", "terminal width 512", "terminal width 511":
		return ""
	case "show clock":
		return "*10:00:00.000 UTC Tue Sep 15 2026\r\n"
	case "show version":
		return "Cisco IOS XE Software, Version 17.09.04a\r\nfake-iosxe uptime is 1 day\r\n"
	case "show running-config":
		if strings.HasSuffix(prompt, ">") {
			break // refused below, as a device refuses it at the user prompt
		}
		// A small configuration for the collection run: a hostname, one
		// interface, and the two lines the volatile-line filter will want
		// to remove.
		return "Building configuration...\r\n\r\nCurrent configuration : 512 bytes\r\n!\r\n! Last configuration change at 10:00:00 UTC Tue Sep 15 2026\r\n!\r\nversion 17.9\r\nhostname " + s.opts.Hostname + "\r\n!\r\ninterface GigabitEthernet1\r\n ip address 192.0.2.1 255.255.255.0\r\n!\r\nntp clock-period 17179869\r\nend\r\n"
	case "show big":
		var sb strings.Builder
		for i := 1; i <= s.opts.BigLines; i++ {
			fmt.Fprintf(&sb, "line %06d %s\r\n", i, strings.Repeat("x", 60))
		}
		return sb.String()
	case "show slow":
		return "slow output\r\n"
	case "show ip":
		return "% Incomplete command.\r\n\r\n"
	case "show i":
		return "% Ambiguous command:  \"show i\"\r\n" // no empty line follows
	case "show users":
		return "    Line       User       Host(s)              Idle       Location\r\n*  1 vty 0     " + s.opts.Username + "     idle                 00:00:00 127.0.0.1\r\n"
	}
	return strings.Repeat(" ", caret(prompt, text)) + "^\r\n% Invalid input detected at '^' marker.\r\n\r\n"
}

func (s *Server) shell(l *link, ch ssh.Channel) {
	defer ch.Close()
	privileged := s.opts.StartPrivileged
	// config is global configuration mode, entered by "configure terminal"
	// at the privileged prompt and left by "end" or "exit": the (config)#
	// prompt level the device qualification's configuration row observes.
	// One configuration line is modelled, "interface NAME": accepted with no
	// answer but the next prompt, (config-if)#, as a device accepts a
	// configuration line. Any other line typed there is invalid input.
	config, configIf := false, false
	prompt := func() string {
		if configIf {
			return s.opts.Hostname + "(config-if)#"
		}
		if config {
			return s.opts.Hostname + "(config)#"
		}
		if privileged {
			return s.opts.Hostname + "#"
		}
		return s.opts.Hostname + ">"
	}
	w := func(text string) bool {
		_, err := io.WriteString(ch, text)
		return err == nil
	}
	time.Sleep(s.opts.LoginDelay)
	if !w(prompt()) { // no banner, so nothing before the prompt
		return
	}
	reader := bufio.NewReader(ch)
	var line []byte
	hidden := false // reading the enable secret
	confirm := ""   // the command waiting at its [confirm] for one key
	// value is the command waiting at a value prompt for one echoed line:
	// "copy" at "Destination filename [startup-config]? ",
	// "reload" at "System configuration has been modified. Save? [yes/no]: ".
	// The line is recorded as <value:TEXT>, <value:> for an empty line that
	// takes the prompt's default.
	value := ""
	unsaved := s.opts.Unsaved // the running configuration is modified
	stamps := ""              // what "terminal exec prompt timestamp" puts before a show command's answer
	// reloadPrompt writes the D3 [confirm] of reload and enters that state.
	reloadPrompt := func() bool {
		confirm = "reload"
		return w("\r\nProceed with reload? [confirm]")
	}
	lastCR := false
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return
		}
		if b == '\n' && lastCR {
			lastCR = false
			continue
		}
		lastCR = b == '\r'
		if confirm != "" {
			// [confirm] takes one key, unechoed: a return or y confirms, any
			// other abandons the command.
			command := confirm
			confirm = ""
			if b != '\r' && b != '\n' && b != 'y' && b != 'Y' {
				s.record("<abandon>")
				if !w("\r\n" + prompt()) {
					return
				}
				continue
			}
			s.record("<confirm>")
			if command == "reload" {
				// A reloading device: nothing more is written and the prompt
				// never returns; what arrives is discarded.
				w("\r\n")
				for {
					if _, err := reader.ReadByte(); err != nil {
						return
					}
				}
			}
			if !w("\r\n" + prompt()) {
				return
			}
			continue
		}
		if b != '\n' && b != '\r' {
			line = append(line, b)
			if (!hidden || s.opts.EchoSecret) && !w(string(b)) { // the terminal echo
				return
			}
			continue
		}
		text := string(line)
		line = line[:0]
		if hidden {
			hidden = false
			s.record("<secret>")
			time.Sleep(s.opts.SecretDelay)
			if s.opts.Enable == "" || text == s.opts.Enable {
				privileged = true
				if !w("\r\n" + prompt()) {
					return
				}
			} else if !w("\r\n% Access denied\r\n\r\n" + prompt()) {
				return
			}
			continue
		}
		if value != "" {
			// A value prompt takes the whole line, echoed as it was typed.
			s.record("<value:" + text + ">")
			switch value {
			case "copy":
				// Any name, or the default, is accepted: the fake has one
				// startup configuration.
				value = ""
				unsaved = false
				if !w("\r\nBuilding configuration...\r\n[OK]\r\n" + prompt()) {
					return
				}
			case "reload":
				switch strings.ToLower(strings.TrimSpace(text)) {
				case "y", "yes":
					value = ""
					unsaved = false
					if !w("\r\nBuilding configuration...\r\n[OK]") || !reloadPrompt() {
						return
					}
				case "n", "no":
					value = ""
					if !reloadPrompt() {
						return
					}
				default:
					// As the device: anything else re-asks.
					if !w("\r\nSystem configuration has been modified. Save? [yes/no]: ") {
						return
					}
				}
			}
			continue
		}
		s.record(text)
		if d := s.opts.Delay[strings.TrimSpace(text)]; d > 0 {
			time.Sleep(d)
		}
		switch strings.TrimSpace(text) {
		case "":
			if !w("\r\n" + prompt()) {
				return
			}
		case "enable":
			if privileged || s.opts.Enable == "" {
				privileged = true
				if !w("\r\n" + prompt()) {
					return
				}
				continue
			}
			hidden = true
			if !w("\r\nPassword: ") {
				return
			}
		case "clear counters":
			confirm = "clear counters"
			if !w("\r\nClear \"show interface\" counters on all interfaces [confirm]") {
				return
			}
		case "reload":
			// An unsaved running configuration is offered for saving first,
			// a value prompt; then the [confirm].
			if unsaved {
				value = "reload"
				if !w("\r\nSystem configuration has been modified. Save? [yes/no]: ") {
					return
				}
				continue
			}
			if !reloadPrompt() {
				return
			}
		case "copy running-config startup-config":
			// The device's value prompt, with its trailing space; an empty
			// line takes the default in the brackets.
			value = "copy"
			if !w("\r\nDestination filename [startup-config]? ") {
				return
			}
		case "show drip":
			if !w("\r\ndrip 1\r\n") {
				return
			}
			for i := 2; i <= 3; i++ {
				if s.opts.DripGate != nil {
					<-s.opts.DripGate
				} else {
					time.Sleep(s.opts.DripInterval)
				}
				if !w(fmt.Sprintf("drip %d\r\n", i)) {
					return
				}
			}
			if !w(prompt()) {
				return
			}
		case "show hold":
			// "show big"'s lines at once, then the prompt held for "show
			// slow"'s delay: a response still open that long after its last
			// line, so a shorter command timeout cuts it on a host of any
			// speed.
			if !w("\r\n" + s.answer(prompt(), "show big")) {
				return
			}
			time.Sleep(s.opts.Delay["show slow"])
			if !w(prompt()) {
				return
			}
		case "show mute":
			s.muted.Store(true)
			select {}
		case "show reset", "show close":
			// The device ends the connection during the command.
			l.end(strings.TrimPrefix(strings.TrimSpace(text), "show "))
			return
		case "terminal exec prompt timestamp":
			stamps = "Load for five secs: 1%/0%; one minute: 1%; five minutes: 1%\r\nNo time source, *10:00:00.000 UTC Tue Sep 15 2026\r\n\r\n"
			if !w("\r\n" + prompt()) {
				return
			}
		case "disable":
			privileged = false
			if !w("\r\n" + prompt()) {
				return
			}
		case "configure terminal":
			if !privileged {
				if !w("\r\n" + s.answer(prompt(), text) + prompt()) {
					return
				}
				continue
			}
			config = true
			if !w("\r\nEnter configuration commands, one per line.  End with CNTL/Z.\r\n" + prompt()) {
				return
			}
		case "end":
			config, configIf = false, false
			if !w("\r\n" + prompt()) {
				return
			}
		case "show privilege":
			level := 1
			if privileged {
				level = 15
			}
			if !w(fmt.Sprintf("\r\nCurrent privilege level is %d\r\n%s", level, prompt())) {
				return
			}
		case "exit", "logout", "quit":
			if config && strings.TrimSpace(text) == "exit" {
				// One level out: (config-if)# to (config)#, (config)# to exec.
				if configIf {
					configIf = false
				} else {
					config = false
				}
				if !w("\r\n" + prompt()) {
					return
				}
				continue
			}
			w("\r\n")
			// The device ends the session with status 0, so ssh does too.
			_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
			return
		default:
			if config && strings.HasPrefix(strings.TrimSpace(text), "interface ") {
				configIf = true
				if !w("\r\n" + prompt()) {
					return
				}
				continue
			}
			answer := s.answer(prompt(), text)
			if strings.HasPrefix(text, "show ") && !strings.Contains(answer, "% ") {
				answer = stamps + answer
			}
			if !w("\r\n" + answer + prompt()) {
				return
			}
		}
	}
}
