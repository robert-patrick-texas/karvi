package jobexec

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robert-patrick-texas/karvi/credentialpackage"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
	"github.com/robert-patrick-texas/karvi/internal/transport/native"
	"github.com/robert-patrick-texas/karvi/internal/transport/systemssh"
	"github.com/robert-patrick-texas/karvi/inventory"
	"github.com/robert-patrick-texas/karvi/platform"
	"github.com/robert-patrick-texas/karvi/records"
)

// TestExerciseRefusesTheAlgorithmsARunRefuses: an exercise gives a run's
// own SSH algorithm refusal, in its words, exactly where a run over the same
// transport, settings and store gives it, and none where the run goes on to
// connect. A list that the transport cannot offer is the transport's
// finding; a stored key that the offer has no algorithm for is the host
// key's. The run is the executor's choice of lists and the transport's own
// session, to a port nothing listens on. A run looks for the askpass helper
// after its offer, so a refused offer is the exercise's word without one too.
func TestExerciseRefusesTheAlgorithmsARunRefuses(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no OpenSSH client")
	}
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := uint16(closed.Addr().(*net.TCPAddr).Port)
	closed.Close()
	quoted := func(names string) string { return `["` + strings.Join(strings.Fields(names), `","`) + `"]` }
	rsa := fmt.Sprintf("[rtr1]:%d ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAAAwEAAQ==\n", port)
	ed := fmt.Sprintf("[rtr1]:%d ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n", port)
	noRSA := []string{"ssh-algorithms.host-key=" + quoted("ssh-ed25519"), "ssh-algorithms.prohibit=" + quoted("rsa-sha2-512 rsa-sha2-256")}
	plain := "hmac-sha2-256 hmac-sha2-512 hmac-sha1 hmac-sha1-96 hmac-md5 hmac-md5-96 umac-64@openssh.com umac-128@openssh.com"
	etm := "hmac-sha2-256-etm@openssh.com hmac-sha2-512-etm@openssh.com hmac-sha1-etm@openssh.com hmac-sha1-96-etm@openssh.com hmac-md5-etm@openssh.com hmac-md5-96-etm@openssh.com umac-64-etm@openssh.com umac-128-etm@openssh.com"
	rule := func(n, profile, match string) []string {
		key := "ssh-algorithms-map." + n
		return []string{key + `.profile="` + profile + `"`, key + "." + match}
	}
	legacy := `ssh-algorithms-profile.legacy.host-key=` + quoted("ssh-rsa")
	const unavailable, ambiguous = "ssh_algorithms_unavailable", "ssh_algorithms_map_ambiguous"
	for _, c := range []struct {
		name, policy, store string
		sets                []string
		native, system      string // "STAGE CODE" of the refusal, "" for none
	}{
		{"no settings", "accept-new", rsa, nil, "", ""},
		{"no algorithm for the stored type", "accept-new", rsa, noRSA, "host_key " + unavailable, "host_key " + unavailable},
		{"the same, secure", "secure", rsa, noRSA, "host_key " + unavailable, "host_key " + unavailable},
		{"the same, insecure", "insecure", rsa, noRSA, "", ""},
		{"the same, a new device", "accept-new", "", noRSA, "", ""},
		{"an algorithm for the stored type in the transport's defaults alone", "accept-new", ed, []string{"ssh-algorithms.host-key=" + quoted("rsa-sha2-512")}, "", ""},
		{"two stored types, an algorithm for one", "accept-new", rsa + ed, noRSA, "", ""},
		{"the device's own profile has the stored type's", "accept-new", rsa, append(append([]string{legacy}, rule("0", "legacy", `name="rtr1"`)...), noRSA...), "", ""},
		{"another device's profile has it", "accept-new", rsa, append(append([]string{legacy}, rule("0", "legacy", `name="rtr2"`)...), noRSA...), "host_key " + unavailable, "host_key " + unavailable},
		{"every MAC prohibited", "accept-new", "", []string{"ssh-algorithms.prohibit=" + quoted(plain+" "+etm)}, "transport " + unavailable, "transport " + unavailable},
		{"every MAC prohibited, a key stored", "accept-new", rsa, []string{"ssh-algorithms.prohibit=" + quoted(plain+" "+etm)}, "transport " + unavailable, "transport " + unavailable},
		{"every MAC prohibited, insecure", "insecure", rsa, []string{"ssh-algorithms.prohibit=" + quoted(plain+" "+etm)}, "transport " + unavailable, "transport " + unavailable},
		// x/crypto's CBC ignores encrypt-then-MAC; OpenSSH's does not.
		{"aes128-cbc and encrypt-then-MAC alone", "accept-new", "", []string{"ssh-algorithms.ciphers=" + quoted("aes128-cbc"), "ssh-algorithms.prohibit=" + quoted(plain)}, "transport " + unavailable, ""},
		{"two rules of one prefix length", "accept-new", "", append(append([]string{legacy}, rule("0", "legacy", `address-cidr="127.0.0.0/8"`)...), rule("1", "legacy", `address-cidr="127.0.0.0/8"`)...), "transport " + ambiguous, "transport " + ambiguous},
	} {
		for transport, want := range map[string]string{"native": c.native, "system": c.system} {
			t.Run(c.name+", "+transport, func(t *testing.T) {
				home := t.TempDir()
				trust := filepath.Join(home, "trust")
				if err := os.Mkdir(trust, 0o700); err != nil {
					t.Fatal(err)
				}
				store := filepath.Join(trust, "known_hosts")
				if err := os.WriteFile(store, []byte(c.store), 0o600); err != nil {
					t.Fatal(err)
				}
				cfg := hostKeyConfig(t, home, store, ssh, c.policy, c.sets...)
				target := executionplan.ExecutionTarget{TargetID: "t1", Device: executionplan.DeviceProjection{CanonicalName: "rtr1", Port: port, Transport: transport, TransportSelector: transport}}
				target.AddressPlan.Selected = netip.MustParseAddr("127.0.0.1")

				judge := func(askpassErr error) (refusal, text, available string) {
					tr := exerciseTarget(Request{Config: cfg, Grants: credentialpackage.CredentialPackage{}}, target, exerciseHostKey(cfg, home, home), askEachOnce(cfg, &[]executionplan.Finding{}), "/bin/true", askpassErr, nil)
					for _, f := range tr.Findings {
						if f.Severity == executionplan.SeverityError && f.Stage != "credential_package" {
							refusal, text = strings.TrimSpace(refusal+" "+f.Stage+" "+f.Code), f.Message
						}
					}
					return refusal, text, tr.IntendedTransport.Available
				}
				got, text, available := judge(nil)
				if got != want {
					t.Errorf("the exercise refuses with %q %q, want %q", got, text, want)
				}
				if strings.HasPrefix(want, "transport ") {
					if available != records.CheckUnavailable {
						t.Errorf("the transport is %s with %q", available, want)
					}
					if got, _, _ := judge(errors.New("no helper")); got != want {
						t.Errorf("without the askpass helper the exercise refuses with %q, want %q", got, want)
					}
				} else if available != records.CheckAvailable {
					t.Errorf("the transport is %s with %q", available, want)
				}

				run := runsRefusal(cfg, target, transport, ssh, home)
				code := errorcodes.Of(run)
				_, wanted, _ := strings.Cut(want, " ")
				switch {
				case want == "" && (code == unavailable || code == ambiguous):
					t.Errorf("a run is refused: %v", run)
				case want != "" && (code != wanted || errorcodes.Text(run) != text):
					t.Errorf("a run gives %v, the exercise %q", run, text)
				}
			})
		}
	}
}

// TestExerciseAsksEachOpenSSHOnce: the devices of a job share each binary's
// answers, the failed ones too, for their offers and their stored keys, and
// no binary gets another's. Each failed binary is one warning for the job.
// The next job asks again for a failed one.
func TestExerciseAsksEachOpenSSHOnce(t *testing.T) {
	home := t.TempDir()
	if err := os.Chmod(home, 0o700); err != nil { // the trust store's folder
		t.Fatal(err)
	}
	one, two, store := filepath.Join(home, "one"), filepath.Join(home, "two"), filepath.Join(home, "known_hosts")
	for _, bin := range []string{one, two} {
		if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >>\"$0.log\"\nexit 1\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cfg := hostKeyConfig(t, home, store, one, "accept-new", `ssh.transports.two="exec:`+two+`"`)
	var lines string
	for n := range 4 { // rtr4 and rtr5 are new devices
		lines += fmt.Sprintf("rtr%d ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8g\n", n)
	}
	if err := os.WriteFile(store, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	for job := 1; job <= 2; job++ {
		var warnings []executionplan.Finding
		openssh := askEachOnce(cfg, &warnings)
		for n := range 6 {
			slot := []string{"system", "two"}[n%2]
			target := executionplan.ExecutionTarget{TargetID: "t1", Device: executionplan.DeviceProjection{CanonicalName: fmt.Sprintf("rtr%d", n), Transport: "system", TransportSelector: slot}}
			target.AddressPlan.Selected = netip.MustParseAddr("192.0.2.1")
			tr := exerciseTarget(Request{Config: cfg, Grants: credentialpackage.CredentialPackage{}}, target, exerciseHostKey(cfg, home, home), openssh, "/bin/true", nil, nil)
			if last := tr.Findings[len(tr.Findings)-1]; last.Code != "host_key_enrollment" || last.Details["enrolled"] != fmt.Sprint(n < 4) {
				t.Fatalf("rtr%d: %+v", n, last)
			}
		}
		for _, bin := range []string{one, two} {
			log, err := os.ReadFile(bin + ".log")
			if err != nil {
				t.Fatal(err)
			}
			if asked := strings.Count(string(log), "\n"); asked != 5*job || strings.Count(string(log), "-Q mac\n") != job {
				t.Errorf("after job %d %s was asked %d times, want each of 5 questions once for a job:\n%s", job, bin, asked, log)
			}
		}
		if len(warnings) != 2 || warnings[0].Details["binary"] != one || warnings[1].Details["binary"] != two {
			t.Errorf("job %d warnings %+v, want one for each binary", job, warnings)
		}
	}
}

// TestExerciseWarnsOnceForAnOpenSSHThatHangs: an OpenSSH that does not
// answer is one warning for the job, naming the binary and why. Each
// device is ready and the exit is 0, as with an OpenSSH that answers.
func TestExerciseWarnsOnceForAnOpenSSHThatHangs(t *testing.T) {
	t.Setenv("KARVI_ASKPASS_PATH", "/bin/true") // located, never run
	hangs := filepath.Join(t.TempDir(), "ssh")
	if err := os.WriteFile(hangs, []byte("#!/bin/sh\nexec sleep 30\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	var devices []inventory.Device
	for _, address := range []string{"192.0.2.11", "192.0.2.12"} {
		d := inventory.Direct(address, "generic", "system", 0)
		d.TransportExplicit = true
		devices = append(devices, d)
	}
	exercise := func(bin string) (ActivityResult, records.PlanReport, []executionplan.Finding) {
		result := Run(context.Background(), exerciseRequestOf(t, devices, fmt.Sprintf("ssh.transports.system=%q", bin)), IO{})
		var report records.PlanReport
		readJSON(t, filepath.Join(result.ArtifactDir, ExerciseReportName), &report)
		var warned []executionplan.Finding
		for _, f := range report.Findings {
			if f.Code == "transport_system_query_failed" {
				warned = append(warned, f)
			}
		}
		for _, tr := range report.Targets {
			for _, f := range tr.Findings {
				if f.Code == "transport_system_query_failed" {
					warned = append(warned, f)
				}
			}
		}
		return result, report, warned
	}
	answers, answered, none := exercise("/bin/true")
	result, report, warned := exercise(hangs)
	if len(none) != 0 || len(warned) != 1 {
		t.Fatalf("warnings %+v, and with an OpenSSH that answers %+v", warned, none)
	}
	if w := warned[0]; w.Severity != executionplan.SeverityWarning || w.TargetID != "" || w.Details["binary"] != hangs || !strings.Contains(w.Message, hangs+" -") || !strings.Contains(w.Message, "timed out") {
		t.Errorf("warning %+v", w)
	}
	if result.ExitCode != 0 || answers.ExitCode != 0 || report.Outcome != answered.Outcome || len(report.Targets) != 2 || len(answered.Targets) != 2 {
		t.Fatalf("exit %d, outcome %s; with an OpenSSH that answers %d, %s", result.ExitCode, report.Outcome, answers.ExitCode, answered.Outcome)
	}
	for i, tr := range report.Targets {
		if tr.Readiness != records.ReadinessReady || answered.Targets[i].Readiness != records.ReadinessReady {
			t.Errorf("%s: %s, with an OpenSSH that answers %s", tr.TargetID, tr.Readiness, answered.Targets[i].Readiness)
		}
	}
}

// runsRefusal is the error a run's session to target ends with: the
// executor's choice of the device's lists, then the transport's Open and
// Prepare.
func runsRefusal(cfg configload.Snapshot, target executionplan.ExecutionTarget, transport, ssh, home string) error {
	chosen, err := executor.SSHAlgorithms(cfg, target.Device, target.AddressPlan.Selected)
	if err != nil {
		return err
	}
	var factory interface {
		Open(context.Context, platform.OpenRequest) (platform.Driver, error)
	} = native.Factory{Config: cfg, Home: home, BaseDir: home, Algorithms: chosen.Lists}
	if transport == "system" {
		factory = systemssh.Factory{Binary: ssh, Config: cfg, Home: home, BaseDir: home, ScratchDir: filepath.Join(home, "scratch"), AskpassPath: "/bin/true", Algorithms: chosen.Lists}
	}
	def, _ := platform.Builtin("linux")
	driver, err := factory.Open(context.Background(), platform.OpenRequest{Address: "127.0.0.1", Port: target.Device.Port, Username: "jsmith", Definition: def, Channel: def.Channel, Metadata: map[string]string{"canonical_name": "rtr1"}})
	if err != nil {
		return err
	}
	defer driver.Close()
	return driver.Prepare(context.Background())
}
