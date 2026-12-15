package native

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/fakedevice"
	"github.com/robert-patrick-texas/karvi/internal/hostkey"
	"github.com/robert-patrick-texas/karvi/internal/sshalgorithms"
	"github.com/robert-patrick-texas/karvi/platform"
)

// unreadKey stands for a stored key of a type x/crypto cannot read and
// nothing prohibits, as a later tool may write; no real one exists today.
const unreadKey = "ssh-slhdsa-sha2-128s AAAAFHNzaC1zbGhkc2Etc2hhMi0xMjhzAAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g"

// TestDialNewToNative: a store holding only a key native cannot read,
// of a type nothing prohibits, makes the device new to native. accept-new
// learns the key it presents, keeps the stored one, and says so with the
// unread key's label; the next open matches it. secure refuses it as
// host_key_not_enrolled, the store unchanged; insecure goes on as before,
// the difference its notice. A store that also holds a key native reads,
// of another value, is host_key_changed: accept-new never learns a
// changed key.
func TestDialNewToNative(t *testing.T) {
	srv := startFake(t, fakedevice.Options{})
	stored := entry(srv, unreadKey)
	presented := strings.TrimSuffix(entry(srv, srv.HostKeys()[0]), "\n")

	t.Run("accept-new", func(t *testing.T) {
		file := trustStore(t, stored)
		var notices []platform.HostKeyNotice
		req := dialRequest(srv, hostkey.AcceptNew, file)
		req.HostKeyNotice = func(n platform.HostKeyNotice) { notices = append(notices, n) }
		s, err := Dial(context.Background(), req)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		s.(*connection).Abort()
		if after, _ := os.ReadFile(file); string(after) != stored+presented+" karvi-auto-enrolled\n" {
			t.Fatalf("store after the open:\n%s", after)
		}
		if len(notices) != 1 || notices[0].Code != platform.HostKeyEnrolled || notices[0].Label != "ED25519" || strings.Join(notices[0].Unread, ",") != "SSH-SLHDSA-SHA2-128S" {
			t.Fatalf("notices %+v", notices)
		}
		s, err = Dial(context.Background(), req)
		if err != nil {
			t.Fatalf("second open: %v", err)
		}
		s.(*connection).Abort()
		if len(notices) != 1 {
			t.Fatalf("the learned key said again: %+v", notices)
		}
	})
	t.Run("secure", func(t *testing.T) {
		file := trustStore(t, stored)
		before := srv.Sessions()
		_, err := Dial(context.Background(), dialRequest(srv, hostkey.Secure, file))
		if errorcodes.Of(err) != "host_key_not_enrolled" || !strings.Contains(err.Error(), "cannot read stored key type ssh-slhdsa-sha2-128s") {
			t.Fatalf("secure: %v", err)
		}
		if after, _ := os.ReadFile(file); string(after) != stored {
			t.Fatalf("store changed: %q", after)
		}
		if srv.Sessions() != before {
			t.Fatal("a shell started under secure")
		}
	})
	t.Run("insecure", func(t *testing.T) {
		file := trustStore(t, stored)
		var notices []platform.HostKeyNotice
		req := dialRequest(srv, hostkey.Insecure, file)
		req.HostKeyNotice = func(n platform.HostKeyNotice) { notices = append(notices, n) }
		s, err := Dial(context.Background(), req)
		if err != nil {
			t.Fatalf("insecure: %v", err)
		}
		s.(*connection).Abort()
		if len(notices) != 1 || notices[0].Code != platform.HostKeyMismatchAccepted {
			t.Fatalf("insecure notices %+v", notices)
		}
		if after, _ := os.ReadFile(file); string(after) != stored {
			t.Fatalf("store changed: %q", after)
		}
	})
	t.Run("a read key changed", func(t *testing.T) {
		other := startFake(t, fakedevice.Options{})
		content := stored + entry(srv, other.HostKeys()[0])
		for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
			file := trustStore(t, content)
			_, err := Dial(context.Background(), dialRequest(srv, mode, file))
			if errorcodes.Of(err) != "host_key_changed" {
				t.Fatalf("%s: %v", mode, err)
			}
			if after, _ := os.ReadFile(file); string(after) != content {
				t.Fatalf("%s: store changed: %q", mode, after)
			}
		}
	})
	t.Run("no host-key method in common", func(t *testing.T) {
		// A device new to native that offers only a method karvi does not:
		// a failed negotiation, not a changed key.
		legacy := startFake(t, fakedevice.Options{RSASHA1Only: true})
		file := trustStore(t, entry(legacy, unreadKey))
		req := dialRequest(legacy, hostkey.AcceptNew, file)
		req.Prohibit = []string{"ssh-rsa"}
		_, err := Dial(context.Background(), req)
		if errorcodes.Of(err) != "ssh_algorithm_negotiation_failed" || !strings.Contains(err.Error(), "no host key algorithm in common") {
			t.Fatalf("%v", err)
		}
	})
}

// TestDialStoredTypeProhibited: a store whose keys are all of types every
// algorithm of which is prohibited fails before any connection with
// host_key_type_prohibited, naming the type and the remedy: by
// ssh-algorithms.prohibit (RSA), or by karvi itself (a security key, which
// x/crypto parses, and DSA). The device is known, no key can match, and
// none is learned. The store is unchanged. insecure offers no stored type,
// so it connects.
func TestDialStoredTypeProhibited(t *testing.T) {
	srv := startFake(t, fakedevice.Options{ExtraHostKeys: []string{"rsa"}})
	for _, c := range []struct {
		name, content, keyType string
		prohibit               []string
	}{
		{"RSA, by the site", entry(srv, srv.HostKeys()[1]), "ssh-rsa", []string{"ssh-rsa", "rsa-sha2-256", "rsa-sha2-512"}},
		{"a security key", entry(srv, "sk-ssh-ed25519@openssh.com AAAAGnNrLXNzaC1lZDI1NTE5QG9wZW5zc2guY29tAAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gAAAABHNzaDo="), "sk-ssh-ed25519@openssh.com", nil},
		{"DSA", entry(srv, "ssh-dss AAAAB3NzaC1kc3MAAAABAQ=="), "ssh-dss", nil},
	} {
		before := srv.Connections()
		for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
			file := trustStore(t, c.content)
			req := dialRequest(srv, mode, file)
			req.Prohibit = c.prohibit
			_, err := Dial(context.Background(), req)
			if errorcodes.Of(err) != "host_key_type_prohibited" || !strings.Contains(err.Error(), "stored key type "+c.keyType+" prohibited; use karvi ssh check --replace") {
				t.Fatalf("%s, %s: %v", c.name, mode, err)
			}
			if after, _ := os.ReadFile(file); string(after) != c.content {
				t.Fatalf("%s, %s: store changed: %q", c.name, mode, after)
			}
		}
		if srv.Connections() != before {
			t.Fatalf("%s: connections=%d, want none", c.name, srv.Connections()-before)
		}
		req := dialRequest(srv, hostkey.Insecure, trustStore(t, c.content))
		req.Prohibit = c.prohibit
		s, err := Dial(context.Background(), req)
		if err != nil {
			t.Fatalf("%s, insecure: %v", c.name, err)
		}
		s.(*connection).Abort()
	}
}

// TestDialNoAlgorithmForTheStoredType: an RSA key stored, its SHA-2
// methods prohibited, and a list without ssh-rsa: native has no host-key
// algorithm to offer for the stored type. It fails before any connection
// with ssh_algorithms_unavailable, never host_key_changed: no key was
// seen. The store is unchanged.
func TestDialNoAlgorithmForTheStoredType(t *testing.T) {
	srv := startFake(t, fakedevice.Options{ExtraHostKeys: []string{"rsa"}})
	content := entry(srv, srv.HostKeys()[1])
	for _, mode := range []hostkey.Mode{hostkey.AcceptNew, hostkey.Secure} {
		file := trustStore(t, content)
		req := dialRequest(srv, mode, file)
		req.Algorithms = sshalgorithms.Apply(sshalgorithms.Ranked(), map[string]any{"host-key": []any{"ssh-ed25519"}})
		req.Prohibit = []string{"rsa-sha2-256", "rsa-sha2-512"}
		_, err := Dial(context.Background(), req)
		if errorcodes.Of(err) != "ssh_algorithms_unavailable" || !strings.Contains(err.Error(), "no host-key algorithm to offer for stored key type ssh-rsa; use karvi ssh check --enroll") {
			t.Fatalf("%s: %v", mode, err)
		}
		if after, _ := os.ReadFile(file); string(after) != content {
			t.Fatalf("%s: store changed: %q", mode, after)
		}
	}
	if srv.Connections() != 0 {
		t.Fatalf("connections=%d, want none", srv.Connections())
	}
}
