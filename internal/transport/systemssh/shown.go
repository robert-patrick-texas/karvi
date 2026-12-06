package systemssh

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
)

// Offered is what the OpenSSH at binary implements and offers for lists,
// asked as a session asks it (methods): implemented holds ssh -Q's
// answers, a kind it did not answer left out; offered is a session's list
// offer (listOffer), before the trust store filters the host-key list,
// which needs a device. failed holds each query that failed; err is the
// offer's, a list left empty.
func Offered(cfg configload.Snapshot, binary string, lists sshalgorithms.Lists) (implemented, offered sshalgorithms.Lists, failed []error, err error) {
	m, failed := methods(cfg, binary, nil)
	offered, err = Factory{Config: cfg, Algorithms: lists}.listOffer(m)
	return m.Implemented, offered, failed, err
}

// Version is the release of the OpenSSH at binary, ssh -V's first word
// run with the transport's environment: "OpenSSH_10.2p1". It is "" when
// ssh -V fails, names nothing, or does not end in time.
func Version(cfg configload.Snapshot, binary string) string {
	ctx, cancel := context.WithTimeout(context.Background(), sshalgorithms.AskTimeout())
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-V")
	cmd.Env = childEnvironment(cfg)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSuffix(fields[0], ",")
}

// LoadsKey says whether the OpenSSH at binary loads the key file at path,
// as a session's IdentityFile. It asks the ssh-keygen beside binary to
// print the key's public half (-y) under the empty passphrase (-P ""),
// with the transport's environment, nothing on standard input, and in a
// session of its own: no terminal to ask on, whatever the file. asked is
// false when no ssh-keygen is there or it does not end in time; why says
// so, or that OpenSSH refused the key, in few words.
func LoadsKey(cfg configload.Snapshot, binary, path string) (loads, asked bool, why string) {
	keygen := filepath.Join(filepath.Dir(binary), "ssh-keygen")
	if fi, err := os.Stat(keygen); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
		return false, false, "no ssh-keygen beside ssh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), sshalgorithms.AskTimeout())
	defer cancel()
	cmd := exec.CommandContext(ctx, keygen, "-y", "-P", "", "-f", path)
	cmd.Env = childEnvironment(cfg)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true, true, ""
	case ctx.Err() != nil:
		return false, false, "ssh-keygen timed out"
	case errors.As(err, &exit):
		return false, true, "OpenSSH can't load it"
	}
	return false, false, "ssh-keygen did not run"
}
