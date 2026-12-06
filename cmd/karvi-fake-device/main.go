// Command karvi-fake-device serves the fake SSH device for the parity suite
// and manual runs of both transports. It prints the listening port on
// stdout; on stderr every received input line and exec request, PTY
// request, key login, login request, signal request, and command left
// running as it arrives, and at the end the counts and the channels per
// connection. Each login request is one line: "login: " and a
// fakedevice.Login as a JSON object, with key, fingerprint, algorithm, and
// reason only when set:
//
//	login: {"method":"publickey","user":"netops","key":"ssh-rsa","fingerprint":"SHA256:...","signature":true,"algorithm":"rsa-sha2-512","result":"accepted"}
//
// The IOS XE persona's "show reset" and "show close" end their connection
// as a device does, by a TCP reset or by a close with no message.
package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
)

func main() {
	opts, err := parse(os.Args[1:])
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(0)
	case errors.Is(err, errFlags):
		os.Exit(2) // the flag package has said why, with the usage
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	srv, err := fakedevice.Start(opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(srv.Port())
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	seenLines, seenPTYs, seenKeys, seenLogins, seenKbd, seenSignals, seenLeft := 0, 0, 0, 0, 0, 0, 0
	report := func() {
		lines := srv.Lines()
		for _, l := range lines[seenLines:] {
			fmt.Fprintf(os.Stderr, "line: %q\n", l)
		}
		seenLines = len(lines)
		ptys := srv.PTYRequests()
		for _, p := range ptys[seenPTYs:] {
			fmt.Fprintf(os.Stderr, "pty: term=%q columns=%d rows=%d mode_bytes=%d\n", p.Term, p.Columns, p.Rows, p.ModeBytes)
		}
		seenPTYs = len(ptys)
		keys := srv.KeyLogins()
		for _, k := range keys[seenKeys:] {
			fmt.Fprintf(os.Stderr, "key: %s\n", k)
		}
		seenKeys = len(keys)
		seenLogins = writeLogins(os.Stderr, srv.Logins(), seenLogins)
		kbd := srv.KbdAnswers()
		for _, k := range kbd[seenKbd:] {
			fmt.Fprintf(os.Stderr, "kbd: %s\n", k)
		}
		seenKbd = len(kbd)
		signals := srv.Signals()
		for _, name := range signals[seenSignals:] {
			fmt.Fprintf(os.Stderr, "signal: %s\n", name)
		}
		seenSignals = len(signals)
		left := srv.LeftRunning()
		for _, l := range left[seenLeft:] {
			fmt.Fprintf(os.Stderr, "left running: %q\n", l)
		}
		seenLeft = len(left)
	}
	for {
		select {
		case <-stop:
			report()
			fmt.Fprintf(os.Stderr, "connections=%d sessions=%d\n", srv.Connections(), srv.Sessions())
			channels := make([]string, 0)
			for _, n := range srv.Channels() {
				channels = append(channels, strconv.Itoa(n))
			}
			fmt.Fprintf(os.Stderr, "channels=%s\n", strings.Join(channels, ","))
			srv.Close()
			return
		case <-time.After(100 * time.Millisecond):
			report()
		}
	}
}

// errFlags marks a flag the flag package refused.
var errFlags = errors.New("flags")

// parse reads the flags into the server's options. A host key file is
// read, or made when absent.
func parse(args []string) (fakedevice.Options, error) {
	fs := flag.NewFlagSet("karvi-fake-device", flag.ContinueOnError)
	persona := fs.String("persona", "iosxe", "iosxe, or linux: exec requests answered from a table and a bash-like shell")
	hostname := fs.String("hostname", "", "prompt stem; default Router, or fake under -persona linux")
	user := fs.String("user", "netops", "accepted username")
	password := fs.String("password", "pw", "accepted password")
	enable := fs.String("enable", "en", "enable secret; empty means none; the Linux persona's sudo password under -sudo-asks (empty: -password)")
	slow := fs.Duration("slow", 3*time.Second, "delay before 'show slow' answers, how long 'show hold' holds its prompt after 'show big's lines, and the Linux persona's 'slow'")
	drip := fs.Duration("drip", time.Second, "wait between the three lines 'show drip' answers")
	loginDelay := fs.Duration("login-delay", 0, "delay before the shell's first prompt")
	enableDelay := fs.Duration("enable-delay", 0, "delay before the Password: prompt that answers 'enable'")
	secretDelay := fs.Duration("secret-delay", 0, "delay before the answer to the enable secret")
	echoSecret := fs.Bool("echo-secret", false, "echo the enable secret as it is typed (a misconfigured device; karvi must still never write it)")
	big := fs.Int("big-lines", 1000, "lines 'show big' produces")
	hostKeyFile := fs.String("host-key-file", "", "file holding the seed every host key comes from; created when absent, so a restart presents the same keys")
	extra := fs.String("extra-host-keys", "", "comma-separated extra host key types (ecdsa256, ecdsa384, ecdsa521, rsa, mldsa44, mldsa65, mldsa87, mldsa44-ed25519)")
	rekey := fs.String("rekey-host-keys", "", "comma-separated host key types (ed25519, or those of -extra-host-keys) that get another key from the same seed; the others keep theirs")
	hostKeyAlgorithms := fs.String("host-key-algorithms", "", "comma-separated host-key algorithms the server offers, in order; it serves only the keys they name")
	rsaSHA1Only := fs.Bool("rsa-sha1-only", false, "serve one RSA host key signing only with ssh-rsa (a legacy device)")
	kex := fs.String("kex", "", "comma-separated key exchanges the server offers (a device with only those)")
	ciphers := fs.String("ciphers", "", "comma-separated ciphers the server offers")
	macs := fs.String("macs", "", "comma-separated MACs the server offers")
	serverVersion := fs.String("server-version", "", "the version line the server sends, such as SSH-2.0-Cisco-1.25; empty sends x/crypto's")
	startPrivileged := fs.Bool("start-privileged", false, "start the shell at the privilege-exec prompt (a device that delivers privilege 15 at login)")
	unsaved := fs.Bool("unsaved", false, "start each shell with the running configuration modified: 'reload' asks to save first, 'copy running-config startup-config' clears it")
	port := fs.Int("port", 0, "127.0.0.1 port to listen on; 0 takes a free one (a restart that is to be the same device, port included)")
	authorizedKeys := fs.String("authorized-keys", "", "authorized_keys file whose keys log in as -user beside the password")
	pubkeyAlgorithms := fs.String("pubkey-algorithms", "", "comma-separated key types the server takes for login and lists in server-sig-algs")
	noKbd := fs.Bool("no-keyboard-interactive", false, "refuse the keyboard-interactive method (a server that takes the password method alone)")
	noPassword := fs.Bool("no-password", false, "refuse the password method")
	noPublicKey := fs.Bool("no-publickey", false, "refuse the publickey method")
	sudoAsks := fs.Bool("sudo-asks", false, "the Linux persona's sudo needs a password (-enable): 'sudo -n' is refused, 'sudo -S' prompts on stderr")
	sudoRS := fs.Bool("sudo-rs", false, "the Linux persona's sudo writes sudo-rs's prompt and messages (Ubuntu 26.04's sudo), not classic sudo's")
	decorations := fs.Bool("decorations", false, "the Linux persona's shell writes bash's decorations (bracketed paste, title, colours)")
	kbdPrompts := fs.String("kbd-prompts", "", "the keyboard-interactive prompts, PROMPT=FIELD separated by |, a new round after ||, FIELD password, username, empty, or other; each answer, and each password-method attempt, is reported by what it held")
	if err := fs.Parse(args); err != nil {
		return fakedevice.Options{}, fmt.Errorf("%w: %w", errFlags, err)
	}
	opts := fakedevice.Options{Persona: *persona, SudoAsks: *sudoAsks, SudoRS: *sudoRS, Decorations: *decorations, Port: *port, Hostname: *hostname, Username: *user, Password: *password, Enable: *enable, Delay: map[string]time.Duration{"show slow": *slow, "slow": *slow, "enable": *enableDelay}, LoginDelay: *loginDelay, SecretDelay: *secretDelay, DripInterval: *drip, EchoSecret: *echoSecret, BigLines: *big, RSASHA1Only: *rsaSHA1Only, StartPrivileged: *startPrivileged, Unsaved: *unsaved, NoKeyboardInteractive: *noKbd, NoPassword: *noPassword, NoPublicKey: *noPublicKey, ServerVersion: *serverVersion}
	split := func(v string) []string {
		if v == "" {
			return nil
		}
		return strings.Split(v, ",")
	}
	opts.KeyExchanges, opts.Ciphers, opts.MACs = split(*kex), split(*ciphers), split(*macs)
	opts.HostKeyAlgorithms, opts.PublicKeyAlgorithms = split(*hostKeyAlgorithms), split(*pubkeyAlgorithms)
	if *kbdPrompts != "" {
		for r, round := range strings.Split(*kbdPrompts, "||") {
			for j, pair := range strings.Split(round, "|") {
				i := strings.LastIndex(pair, "=")
				if i < 0 {
					return fakedevice.Options{}, fmt.Errorf("-kbd-prompts: %q is not PROMPT=FIELD", pair)
				}
				opts.KbdPrompts = append(opts.KbdPrompts, fakedevice.KbdPrompt{Prompt: pair[:i], Want: pair[i+1:], NewRound: r > 0 && j == 0})
			}
		}
	}
	opts.ExtraHostKeys, opts.RekeyHostKeys = split(*extra), split(*rekey)
	if *authorizedKeys != "" {
		data, err := os.ReadFile(*authorizedKeys)
		if err != nil {
			return fakedevice.Options{}, err
		}
		opts.AuthorizedKeys = data
	}
	if *hostKeyFile != "" {
		seed, err := loadSeed(*hostKeyFile)
		if err != nil {
			return fakedevice.Options{}, err
		}
		opts.HostKeySeed = seed
	}
	return opts, nil
}

func loadSeed(path string) ([]byte, error) {
	seed, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		seed = make([]byte, 32)
		if _, err := rand.Read(seed); err != nil {
			return nil, err
		}
		return seed, os.WriteFile(path, seed, 0o600)
	}
	return seed, err
}

// writeLogins writes each login record after the first seen as one line,
// "login: " and the record as JSON, and returns the count written in all.
func writeLogins(w io.Writer, logins []fakedevice.Login, seen int) int {
	for _, l := range logins[seen:] {
		line, _ := json.Marshal(l) // strings and a bool: it cannot fail
		fmt.Fprintf(w, "login: %s\n", line)
	}
	return len(logins)
}
