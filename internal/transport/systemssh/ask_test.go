package systemssh

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/platform"
)

// TestOpenAsksOpenSSHOnce: a session asks its binary each question once,
// for its offer and for the device's stored keys together, though the binary
// fails every one: a failed answer is not kept, and one that hangs takes its
// whole timeout each time it is asked.
func TestOpenAsksOpenSSHOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin, store := filepath.Join(dir, "ssh"), filepath.Join(dir, "known_hosts")
	for path, content := range map[string]string{
		bin:   "#!/bin/sh\necho \"$*\" >>\"$0.log\"\nexit 1\n",
		store: "router1 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, err := configload.Load(configload.Options{HomeDir: dir, SkipAuto: true, Environment: []string{}, Sets: []string{"ssh.include-user-config=false", `ssh.known-hosts-file="` + store + `"`}})
	if err != nil {
		t.Fatal(err)
	}
	f := Factory{Binary: bin, Config: cfg, Home: dir, BaseDir: dir, ScratchDir: filepath.Join(dir, "scratch")}
	driver, err := f.Open(context.Background(), platform.OpenRequest{Address: "192.0.2.10", Port: 22, Username: "jsmith", Metadata: map[string]string{"canonical_name": "router1"}})
	if err != nil {
		t.Fatal(err)
	}
	driver.Close()
	log, err := os.ReadFile(bin + ".log")
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Split(strings.TrimSpace(string(log)), "\n")
	slices.Sort(asked)
	if want := []string{"-G -F none -- example.invalid", "-Q HostKeyAlgorithms", "-Q cipher", "-Q kex", "-Q mac"}; !slices.Equal(asked, want) {
		t.Errorf("the binary was asked %q, want %q", asked, want)
	}
}
