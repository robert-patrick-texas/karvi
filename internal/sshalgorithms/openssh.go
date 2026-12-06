package sshalgorithms

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// opensshQueries are OpenSSH's -Q names for the lists.
var opensshQueries = map[Kind]string{HostKey: "HostKeyAlgorithms", Kex: "kex", Ciphers: "cipher", MACs: "mac"}

// opensshDefaults are ssh -G's names for the lists.
var opensshDefaults = map[string]Kind{"hostkeyalgorithms": HostKey, "kexalgorithms": Kex, "ciphers": Ciphers, "macs": MACs}

// opensshTimeout bounds each ssh -Q and ssh -G.
var opensshTimeout = 3 * time.Second

// opensshAnswers is what one binary, run with one environment, has
// answered: the names of each -Q reply that ended well, by kind, and ssh
// -G's lists once it ended well.
type opensshAnswers struct {
	replies  map[Kind][]string
	defaults Lists
	read     bool
}

var opensshCache = struct {
	sync.Mutex
	byRun map[string]opensshAnswers
}{byRun: map[string]opensshAnswers{}}

// OpenSSH is the methods of the OpenSSH client at binary, for a session.
// It implements what `ssh -Q` lists for each kind (OpenSSHImplemented). Its
// defaults are the lists `ssh -G -F none` prints: OpenSSH's compiled-in
// lists, which no configuration file changes. A query that fails leaves its
// kind out, or the defaults empty; failed holds its error, naming the
// command and why: each -Q in the order of Kinds, then -G.
func OpenSSH(binary string, env []string) (m Methods, failed []error) {
	answers, queries, defaultsFailed := askOpenSSH(binary, env, true)
	for _, kind := range Kinds {
		if err := queries[kind]; err != nil {
			failed = append(failed, err)
		}
	}
	if defaultsFailed != nil {
		failed = append(failed, defaultsFailed)
	}
	return Methods{Implemented: answered(answers.replies), Defaults: answers.defaults}, failed
}

// OpenSSHImplemented is what the OpenSSH client at binary implements, from
// `ssh -Q` alone. binary runs with env as its whole environment: the system
// transport's child environment. Each answer is kept for the life of the
// process, one per binary and environment; a query that fails (it cannot
// start, exits non-zero, or runs past its timeout) is not kept, and the
// next call asks again. A kind whose reply names none of karvi's ranked
// names has no entry: every real OpenSSH names some, a stand-in may not.
// failed holds each kind whose query failed, its error naming the command
// and why (transport_system_query_failed).
func OpenSSHImplemented(binary string, env []string) (implemented Lists, failed map[Kind]error) {
	answers, failed, _ := askOpenSSH(binary, env, false)
	return answered(answers.replies), failed
}

// askOpenSSH runs each -Q not yet answered, and ssh -G when defaults is set
// and it has not ended well, all at once; failed holds each -Q that failed,
// and defaultsFailed ssh -G's failure.
func askOpenSSH(binary string, env []string, defaults bool) (answers opensshAnswers, failed map[Kind]error, defaultsFailed error) {
	opensshCache.Lock()
	defer opensshCache.Unlock()
	key := binary + "\x00" + strings.Join(env, "\x00")
	cached := opensshCache.byRun[key]
	// A new value, never the cached one changed: earlier callers hold it.
	answers = opensshAnswers{replies: maps.Clone(cached.replies), defaults: cached.defaults, read: cached.read}
	if answers.replies == nil {
		answers.replies = map[Kind][]string{}
	}
	failed = map[Kind]error{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for kind, query := range opensshQueries {
		if _, ok := cached.replies[kind]; ok {
			continue
		}
		wg.Go(func() {
			out, err := runOpenSSH(binary, env, "-Q", query)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed[kind] = err
				return
			}
			var names []string
			scanner := bufio.NewScanner(bytes.NewReader(out))
			for scanner.Scan() {
				if name := strings.TrimSpace(scanner.Text()); name != "" {
					names = append(names, name)
				}
			}
			answers.replies[kind] = names
		})
	}
	if defaults && !answers.read {
		wg.Go(func() {
			out, err := runOpenSSH(binary, env, "-G", "-F", "none", "--", "example.invalid")
			if err != nil {
				defaultsFailed = err
				return
			}
			lists := Lists{}
			scanner := bufio.NewScanner(bytes.NewReader(out))
			for scanner.Scan() {
				key, value, _ := strings.Cut(scanner.Text(), " ")
				if kind, ok := opensshDefaults[key]; ok {
					lists[kind] = strings.Split(value, ",")
				}
			}
			mu.Lock()
			answers.defaults, answers.read = lists, true
			mu.Unlock()
		})
	}
	wg.Wait()
	opensshCache.byRun[key] = answers
	return answers, failed, defaultsFailed
}

// answered are the replies that name one of karvi's ranked names.
func answered(replies map[Kind][]string) Lists {
	out := Lists{}
	for kind, names := range replies {
		if slices.ContainsFunc(names, func(name string) bool { return slices.Contains(ranked[kind], name) }) {
			out[kind] = names
		}
	}
	return out
}

// runOpenSSH is binary's standard output for args, run with env as its
// whole environment, within opensshTimeout. Its error names the command and
// why: it could not start, it exited non-zero (with the first line it wrote
// to standard error), or it timed out.
func runOpenSSH(binary string, env []string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opensshTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = append([]string{}, env...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err == nil {
		return out, nil
	}
	command := binary + " " + strings.Join(args, " ")
	if ctx.Err() != nil {
		return nil, errorcodes.Errorf("transport_system_query_failed", "%s timed out after %s", command, opensshTimeout)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if line, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n"); line != "" {
			return nil, errorcodes.Errorf("transport_system_query_failed", "%s failed: %v: %s", command, err, line)
		}
	}
	return nil, errorcodes.Errorf("transport_system_query_failed", "%s failed: %v", command, err)
}
