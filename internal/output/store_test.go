package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/ipc"
	"github.com/robert-patrick-texas/karvi/internal/osutil"
	"github.com/robert-patrick-texas/karvi/internal/osutil/osutiltest"
	"github.com/robert-patrick-texas/karvi/platform"
	"github.com/robert-patrick-texas/karvi/records"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestAppend(t *testing.T) {
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", Fsync: true, MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	r := records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", ActivityType: "command", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "d", Name: "d", CanonicalName: "d", Groups: []string{}}, InputTarget: "d", TransformedName: "d", DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "generic", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: 1, CommandCount: 1, CommandKind: "requested", Command: "x", Status: "success", Output: "ok", OutputEncoding: "utf-8", OutputSHA256: "x", Prompt: "", PromptSource: "", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()}, Error: nil}
	n, err := appendRecord(s, &r)
	if err != nil {
		t.Fatal(err)
	}
	if n.Sequence != 1 {
		t.Fatal(n)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(s.Paths().CommandsJSONL)
	if len(b) == 0 {
		t.Fatal("empty")
	}
}

// TestFailedDevicesFollowRequestedRecords: errors.jsonl takes every
// non-succeeded record of either kind;
// failed-devices.txt lists a device only for a non-succeeded requested one.
func TestFailedDevicesFollowRequestedRecords(t *testing.T) {
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	record := func(device, kind, status string) records.CommandRecord {
		r := records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "run", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "name:" + device, Name: device, CanonicalName: device, Groups: []string{}}, InputTarget: device, TransformedName: device, DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "cisco_ios", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: 1, CommandCount: 1, CommandKind: kind, SessionInitProfile: "p", Command: "x", Status: status, OutputEncoding: "utf-8", OutputSHA256: "x", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()}}
		if status != "success" {
			r.Error = &records.StructuredError{Code: "device_command_error", Category: "device", Message: "m", Operation: "execute_command"}
		}
		return r
	}
	for _, r := range []records.CommandRecord{
		record("continued", "session_init", "device_error"), record("continued", "requested", "success"),
		record("stopped", "session_init", "device_error"), record("stopped", "requested", "device_error"),
	} {
		if _, err := appendRecord(s, &r); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	failed, _ := os.ReadFile(s.Paths().FailedDevices)
	if string(failed) != "stopped\n" {
		t.Errorf("failed-devices.txt %q, want only the device with a failed requested record", failed)
	}
	errs, _ := os.ReadFile(s.Paths().ErrorsJSONL)
	if n := len(strings.Split(strings.TrimSpace(string(errs)), "\n")); n != 3 {
		t.Errorf("errors.jsonl has %d lines, want 3", n)
	}
}

// TestFailedDevicesInNaturalOrder: failed-devices.txt lists its devices as
// --order sorted dispatches them and a gathered header's fold lists them
// (natural.Compare), so a rerun from it with --tf goes in that order:
// router2 before router10, edge1 before edge01.
func TestFailedDevicesInNaturalOrder(t *testing.T) {
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range []string{"router2", "router10", "Router3", "edge01", "edge1", "router1"} {
		r := records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "run", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "name:" + device, Name: device, CanonicalName: device, Groups: []string{}}, InputTarget: device, TransformedName: device, DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "cisco_ios", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: 1, CommandCount: 1, CommandKind: "requested", Command: "x", Status: "device_error", OutputEncoding: "utf-8", OutputSHA256: "x", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()},
			Error: &records.StructuredError{Code: "device_command_error", Category: "device", Message: "m", Operation: "execute_command"}}
		if _, err := appendRecord(s, &r); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	failed, _ := os.ReadFile(s.Paths().FailedDevices)
	if want := "edge1\nedge01\nrouter1\nrouter2\nRouter3\nrouter10\n"; string(failed) != want {
		t.Errorf("failed-devices.txt %q, want %q", failed, want)
	}
}

// TestTextFilePerDevice: each device's
// records go to its own output.TARGET.txt, the header once, a block per
// record in the device's order, whatever the order the devices' records
// reach the store in; the file is closed after each block, 0640 like the
// job's other files, and never written through a symbolic link. A block
// that cannot be written is a notice, once for the device, and not a
// failed append: the record is the authority and the job goes on.
//
// A device's set-up lines, given before its first record, are written once
// between the header and the first block; lines given for a device whose
// file exists are dropped.
func TestTextFilePerDevice(t *testing.T) {
	root := t.TempDir()
	var warnings []string
	s, err := Create(Options{Folder: osutiltest.Claim(t, root), ID: "id", MaxJobBytes: 1 << 20, Warn: func(m string) { warnings = append(warnings, m) }})
	if err != nil {
		t.Fatal(err)
	}
	record := func(device, before, command, output string) records.CommandRecord {
		return records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "run", Device: records.DeviceProjection{CanonicalName: device}, CommandKind: "requested", PromptBefore: before, Command: command, Status: "success", Output: output, OutputEncoding: "utf-8"}
	}
	s.SetTextSetup("r1", []platform.SetupLine{{PromptBefore: "r1>", Statement: "enable", Output: "Password:\n"}, {PromptBefore: "r1#", Statement: "terminal length 0"}})
	s.SetTextSetup("r7", nil) // a driver with no set-up holds nothing
	for _, r := range []records.CommandRecord{
		record("r1", "r1#", "show clock", "10:00\n"),
		record("2001:db8::10", "sw#", "show clock", "10:01\n"),
		record("r1", "r1#", "configure terminal", "Enter configuration commands.\n"),
		record("r1", "r1(config)#", "end", ""),
	} {
		if _, err := appendRecord(s, &r); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]string{
		"output.r1.txt":           "! ### r1 ###\nr1>enable\nPassword:\nr1#terminal length 0\nr1#show clock\n10:00\nr1#configure terminal\nEnter configuration commands.\nr1(config)#end\n",
		"output.2001-db8--10.txt": "! ### 2001:db8::10 ###\nsw#show clock\n10:01\n",
	} {
		got, err := os.ReadFile(root + "/" + name)
		if err != nil || string(got) != want {
			t.Fatalf("%s: %q (%v), want %q", name, got, err, want)
		}
		if info, _ := os.Stat(root + "/" + name); info.Mode().Perm() != 0o640 {
			t.Fatalf("%s: mode %v", name, info.Mode().Perm())
		}
	}
	if len(s.setups) != 0 {
		t.Fatalf("set-up lines still held after the first records: %v", s.setups)
	}
	s.SetTextSetup("2001:db8::10", []platform.SetupLine{{PromptBefore: "sw#", Statement: "late"}})
	// A link put at a device's path after its first block is not followed.
	if err := os.Remove(root + "/output.r1.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root+"/elsewhere", root+"/output.r1.txt"); err != nil {
		t.Fatal(err)
	}
	for _, r := range []records.CommandRecord{
		record("r1", "r1#", "show version", "v\n"),
		record("r1", "r1#", "show users", "u\n"),
		record("2001:db8::10", "sw#", "show version", "v\n"),
	} {
		if n, err := appendRecord(s, &r); err != nil || n.Sequence == 0 {
			t.Fatalf("the append failed with its text file: %v", err)
		}
	}
	if _, err := os.Stat(root + "/elsewhere"); !os.IsNotExist(err) {
		t.Fatalf("the link's target exists: %v", err)
	}
	if len(warnings) != 1 || !strings.HasPrefix(warnings[0], "output_text_write_failed: output.r1.txt is not written from record 5 on: ") {
		t.Fatalf("warnings: %q", warnings)
	}
	// The other device's file goes on, and all seven lines are in commands.jsonl.
	if got, _ := os.ReadFile(root + "/output.2001-db8--10.txt"); !strings.HasSuffix(string(got), "sw#show version\nv\n") || strings.Contains(string(got), "late") {
		t.Fatalf("the other device's file: %q", got)
	}
	if lines, _ := os.ReadFile(s.Paths().CommandsJSONL); strings.Count(string(lines), "\n") != 7 {
		t.Fatalf("commands.jsonl has %d lines", strings.Count(string(lines), "\n"))
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestSkippedFiles: a skipped file is not created and the store is
// otherwise the same. With every file
// skipped (`cmd --nof`) no root is needed and no folder is created, and a
// record is still validated and given its sequence; its notice locates no
// line. With some skipped, the others are written as ever.
func TestSkippedFiles(t *testing.T) {
	record := func(status string) records.CommandRecord {
		return records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "command", Device: records.DeviceProjection{CanonicalName: "r1"}, CommandKind: "requested", PromptBefore: "r1#", Command: "show clock", Status: status, Output: "10:00\n", OutputEncoding: "utf-8"}
	}
	writeAll := func(s *Store) {
		t.Helper()
		if err := s.WriteCommands(&executionplan.ExecutionPlan{Commands: []string{"show clock"}}); err != nil {
			t.Fatal(err)
		}
		for _, write := range []func(any) error{s.WriteManifest, s.WriteMetrics, s.WriteSummary} {
			if err := write(map[string]any{"k": "v"}); err != nil {
				t.Fatal(err)
			}
		}
		for i, status := range []string{"success", "device_error"} {
			r := record(status)
			n, err := appendRecord(s, &r)
			if err != nil || n.Sequence != int64(i+1) || r.Sequence != int64(i+1) {
				t.Fatalf("append %d: notice %+v, record sequence %d, %v", i+1, n, r.Sequence, err)
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	names := func(dir string) string {
		entries, _ := os.ReadDir(dir)
		var got []string
		for _, e := range entries {
			got = append(got, e.Name())
		}
		return strings.Join(got, " ")
	}

	parent := t.TempDir()
	root := parent + "/job"
	s, err := Create(Options{Skip: AllFiles, ID: "id"})
	if err != nil {
		t.Fatal(err)
	}
	writeAll(s)
	if got := names(parent); got != "" || s.Paths() != (Paths{}) || s.Bytes() != 0 {
		t.Fatalf("every file skipped: created %q, paths %+v, bytes %d", got, s.Paths(), s.Bytes())
	}
	bad := record("success")
	bad.CommandKind = "other"
	if s2, _ := Create(Options{Skip: AllFiles, ID: "id"}); s2 != nil {
		if _, err := appendRecord(s2, &bad); err == nil {
			t.Fatal("a record that is not valid was accepted with every file skipped")
		}
	}

	s, err = Create(Options{Skip: FileSet{ErrorsJSONL: true, OutputTxt: true, MetricsJSON: true}, Folder: osutiltest.Claim(t, root), ID: "id", MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	writeAll(s)
	if got, want := names(root), "commands.jsonl commands.txt failed-devices.txt manifest.json summary.json"; got != want {
		t.Fatalf("three files skipped: the folder holds %q, want %q", got, want)
	}
	if got, _ := os.ReadFile(root + "/failed-devices.txt"); string(got) != "r1\n" {
		t.Fatalf("failed-devices.txt %q: a device is listed whether or not errors.jsonl is written", got)
	}
	// Paths names the files that are written and no other: the summary's
	// "paths" is made from it.
	p := s.Paths()
	if p.ErrorsJSONL != "" || p.Metrics != "" {
		t.Fatalf("paths %+v name a skipped file", p)
	}
	for _, written := range []string{p.CommandsJSONL, p.CommandsText, p.FailedDevices, p.Manifest, p.Summary} {
		if _, err := os.Stat(written); written == "" || err != nil {
			t.Fatalf("paths %+v: %q is not a written file (%v)", p, written, err)
		}
	}
}

// TestJobLimitCountsTheText: the
// limit is on what the store appends of the devices' output, the lines and
// the text blocks together. The record decides: a text block that would pass
// the limit is left out with the notice and the job goes on; a line that
// would pass it fails the append, and the store keeps that error and lists
// the device, since the device's result reaches no operator by itself.
func TestJobLimitCountsTheText(t *testing.T) {
	record := func() records.CommandRecord {
		return records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "a", JobID: "a", ActivityType: "command", Device: records.DeviceProjection{CanonicalName: "r1"}, CommandKind: "requested", PromptBefore: "r1#", Command: "show big", Status: "success", Output: strings.Repeat("x", 1000) + "\n", OutputEncoding: "utf-8"}
	}
	appendOne := func(s *Store) error { r := record(); _, err := appendRecord(s, &r); return err }
	create := func(skip FileSet, limit int64, warn func(string)) (*Store, string) {
		t.Helper()
		root := t.TempDir() + "/job"
		s, err := Create(Options{Skip: skip, Folder: osutiltest.Claim(t, root), ID: "id", MaxJobBytes: limit, Warn: warn})
		if err != nil {
			t.Fatal(err)
		}
		return s, root
	}
	unlimited, _ := create(FileSet{}, 0, nil)
	if err := appendOne(unlimited); err != nil {
		t.Fatal(err)
	}
	line := unlimited.Bytes() // one record's line; its text block is over 1000 bytes

	// The line fits and the text does not: the record is kept, the text is
	// not written, one notice; the next line does not fit either.
	var notices []string
	s, root := create(FileSet{}, line+500, func(m string) { notices = append(notices, m) })
	if err := appendOne(s); err != nil || s.Err() != nil {
		t.Fatalf("the line fits the limit: %v, %v", err, s.Err())
	}
	if _, err := os.Stat(root + "/output.r1.txt"); err == nil {
		t.Fatal("a text block that passes the limit was written")
	}
	if len(notices) != 1 || !strings.Contains(notices[0], "output_text_write_failed") || !strings.Contains(notices[0], "output_job_limit_exceeded") || !strings.Contains(notices[0], "derived from commands.jsonl") {
		t.Fatalf("notices %q", notices)
	}
	err := appendOne(s)
	if errorcodes.Of(err) != "output_job_limit_exceeded" {
		t.Fatalf("a line past the limit: %v", err)
	}
	if got := s.Err(); got == nil || errorcodes.Of(got) != "output_job_limit_exceeded" || !strings.Contains(got.Error(), "device r1") {
		t.Fatalf("the store's error %v does not carry the code and the device", got)
	}
	s.Close()
	if got, _ := os.ReadFile(root + "/failed-devices.txt"); string(got) != "r1\n" {
		t.Fatalf("failed-devices.txt %q: the device whose record was not written is not listed", got)
	}

	// With the text switched off the old arithmetic is back: two lines fit
	// a limit that, with the text, holds one.
	for _, c := range []struct {
		skip FileSet
		fits bool
	}{{FileSet{OutputTxt: true}, true}, {FileSet{}, false}} {
		s, _ := create(c.skip, 2*line+10, nil)
		first, second := appendOne(s), appendOne(s)
		if first != nil || (second == nil) != c.fits {
			t.Fatalf("skip %+v, limit of two lines: %v, %v", c.skip, first, second)
		}
		s.Close()
	}

	// Text only: the text is what counts, and a notice cannot point at a
	// commands.jsonl that is not written.
	notices = nil
	s, _ = create(FileSet{CommandsJSONL: true}, 500, func(m string) { notices = append(notices, m) })
	if err := appendOne(s); err != nil {
		t.Fatal(err)
	}
	if len(notices) != 1 || strings.Contains(notices[0], "derived") || !strings.Contains(notices[0], "is not kept") {
		t.Fatalf("notices %q", notices)
	}
	s.Close()
}

// TestFinishedSizeCountsTheCopies: the job limit's estimate counts the
// copies, and the output root's copies are the files it writes.
func TestFinishedSizeCountsTheCopies(t *testing.T) {
	for _, c := range []struct {
		skip FileSet
		want int64
	}{{FileSet{}, 30000}, {FileSet{OutputTxt: true}, 15000}, {FileSet{CommandsJSONL: true}, 15000}, {FileSet{CommandsJSONL: true, OutputTxt: true}, 0}} {
		if got := FinishedSize(1000, 10, c.skip.OutputCopies(), 1.5); got != c.want {
			t.Errorf("skip %+v: %d bytes, want %d", c.skip, got, c.want)
		}
	}
	if got := FinishedSize(262144, 10, 2, 0); got != 6553600 {
		t.Errorf("the default multiplier: %d", got)
	}
}

// TestNoticesLeaveInSequence: the daemon's followers refuse a stream whose
// notice does not follow the one before (ipc_result_malformed), so the
// store hands each notice over under its lock, before the record's text
// block is written. Handed over by the caller after AppendRecord returned,
// a device with a large text block was overtaken by one with a small one:
// at width 32 every output-scale run failed.
func TestNoticesLeaveInSequence(t *testing.T) {
	var got []int64 // written under the store's lock, which is the point
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()+"/job"), ID: "id", OnDurable: func(_ *records.CommandRecord, n Notice) { got = append(got, n.Sequence) }})
	if err != nil {
		t.Fatal(err)
	}
	const devices = 16
	var wg sync.WaitGroup
	for i := 0; i < devices; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Every other device has a text block of 4 MiB, the rest of a line.
			size := 10
			if i%2 == 0 {
				size = 4 << 20
			}
			name := fmt.Sprintf("r%02d", i)
			r := records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: name, ActivityID: "a", JobID: "a", ActivityType: "run", Device: records.DeviceProjection{CanonicalName: name}, CommandKind: "requested", PromptBefore: name + "#", Command: "show big", Status: "success", Output: strings.Repeat("x", size) + "\n", OutputEncoding: "utf-8"}
			if _, err := appendRecord(s, &r); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	s.Close()
	if len(got) != devices {
		t.Fatalf("%d notices, want %d", len(got), devices)
	}
	for i, sequence := range got {
		if sequence != int64(i+1) {
			t.Fatalf("notices left in the order %v", got)
		}
	}
}

// TestWriteCommands: the job folder's copies of what each device is sent
// (EXAMPLES chapter 79), each a --cf file, one statement per line with its
// blind returns written back as trailing \r, the sleep before it as a
// --sleep line, and a root command as --sudo TEXT (chapter 96):
// commands.txt for one list,
// commands.PLATFORM.txt per platform, commands/NAME per target (NAME as a
// --cf folder's, cropped); Paths names commands.txt only when it is
// written, and nothing is written when commands.txt is switched off.
func TestWriteCommands(t *testing.T) {
	dir := t.TempDir()
	read := func(path string) string {
		t.Helper()
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}
	create := func(name string, skip FileSet) *Store {
		t.Helper()
		s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, name)), ID: "260924-020000-00", CropNames: true, Skip: skip})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	one := create("one", FileSet{})
	if err := one.WriteCommands(&executionplan.ExecutionPlan{Commands: []string{"copy running-config startup-config", "show clock", "reload", "systemctl restart nginx"}, BlindReturns: []int{1, 0, 2, 0}, SleepsNS: []int64{0, int64(2 * time.Second), 0, 0}, Sudo: []bool{false, false, false, true}}); err != nil {
		t.Fatal(err)
	}
	if got := read(one.Paths().CommandsText); got != "copy running-config startup-config\\r\n--sleep 2s\nshow clock\nreload\\r\\r\n--sudo systemctl restart nginx\n" {
		t.Fatalf("one list: %q", got)
	}
	platforms := create("platforms", FileSet{})
	if err := platforms.WriteCommands(&executionplan.ExecutionPlan{PlatformCommands: map[string]executionplan.CommandList{"cisco_ios": {Commands: []string{"show running-config", "copy running-config startup-config"}, BlindReturns: []int{0, 1}}, "juniper_junos": executionplan.NewCommandList([]string{"show configuration"})}}); err != nil {
		t.Fatal(err)
	}
	if got := read(filepath.Join(dir, "platforms", "commands.cisco_ios.txt")); got != "show running-config\ncopy running-config startup-config\\r\n" {
		t.Fatalf("cisco_ios: %q", got)
	}
	if got := read(filepath.Join(dir, "platforms", "commands.juniper_junos.txt")); got != "show configuration\n" {
		t.Fatalf("juniper_junos: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "platforms", "commands.txt")); !os.IsNotExist(err) || platforms.Paths().CommandsText != "" {
		t.Fatalf("lists alone: commands.txt %v, named %q", err, platforms.Paths().CommandsText)
	}
	target := func(id, name string) executionplan.ExecutionTarget {
		return executionplan.ExecutionTarget{TargetID: id, Device: executionplan.DeviceProjection{CanonicalName: name}}
	}
	targets := create("targets", FileSet{})
	plan := &executionplan.ExecutionPlan{
		Targets: []executionplan.ExecutionTarget{target("a", "core-nyc-01.example.net"), target("b", "10.1.2.3")},
		TargetCommands: map[string]executionplan.CommandList{
			"a": {Commands: []string{"show clock", "copy running-config startup-config"}, BlindReturns: []int{0, 1}, SleepsNS: []int64{0, int64(90 * time.Second)}},
			"b": {Commands: []string{"show version", "iptables-save"}, Sudo: []bool{false, true}},
		},
	}
	if err := targets.WriteCommands(plan); err != nil {
		t.Fatal(err)
	}
	if got := read(filepath.Join(dir, "targets", "commands", "core-nyc-01")); got != "show clock\n--sleep 1m30s\ncopy running-config startup-config\\r\n" {
		t.Fatalf("core-nyc-01: %q", got)
	}
	if got := read(filepath.Join(dir, "targets", "commands", "10-1-2-3")); got != "show version\n--sudo iptables-save\n" {
		t.Fatalf("10-1-2-3: %q", got)
	}
	if targets.Paths().CommandsText != "" {
		t.Fatalf("target lists name commands.txt: %q", targets.Paths().CommandsText)
	}
	off := create("off", FileSet{CommandsTxt: true})
	if err := off.WriteCommands(plan); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"commands.txt", "commands"} {
		if _, err := os.Stat(filepath.Join(dir, "off", name)); !os.IsNotExist(err) {
			t.Fatalf("commands.txt off, %s: %v", name, err)
		}
	}
}

// TestCollectionFiles covers the collection files in the store: a
// device whose records all passed (a rejected statement among them) has
// its file renamed into place at the mode, its blocks under markers with a
// blank line before every marker but the first and no error line; a
// device not reached keeps its previous file and leaves no temporary; a
// stale temporary of a device is swept; a device still open at the close
// is kept; the summary counts both; no output.NAME.txt is involved.
func TestCollectionFiles(t *testing.T) {
	dir := t.TempDir()
	coll := filepath.Join(dir, "crun")
	if err := os.MkdirAll(coll, 0o770); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coll, "r2"), []byte("old r2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coll, ".r1.260924-000000-00"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	var warnings []string
	s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: "260924-020000-00", Skip: FileSet{OutputTxt: true}, CropNames: true,
		Collection: &CollectionOptions{Directory: coll, FileMode: 0o660}, Warn: func(m string) { warnings = append(warnings, m) }})
	if err != nil {
		t.Fatal(err)
	}
	rec := func(device, command, status, code, out string, index int) *records.CommandRecord {
		r := &records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "260924-020000-00", JobID: "260924-020000-00", ActivityType: "run", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "name:" + device, Name: device, CanonicalName: device, Groups: []string{}}, InputTarget: device, TransformedName: device, DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "cisco_ios", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: index, CommandCount: 2, CommandKind: "requested", Command: command, Status: status, Output: out, OutputEncoding: "utf-8", OutputSHA256: "x", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()}}
		if status != "success" {
			r.Error = &records.StructuredError{Code: code, Category: "device", Message: "m", Operation: "command"}
		}
		return r
	}
	// r1.example.net: a rejected statement, then a success: replaced.
	for _, r := range []*records.CommandRecord{rec("r1.example.net", "show running-config", "device_error", "device_command_error", "     ^\n% Invalid input detected at '^' marker.\n", 1), rec("r1.example.net", "show clock", "success", "", "*10:00:00.000 UTC Tue Sep 15 2026\n", 2)} {
		if _, err := appendRecord(s, r); err != nil {
			t.Fatal(err)
		}
	}
	s.EndDevice("r1.example.net")
	got, err := os.ReadFile(filepath.Join(coll, "r1"))
	if err != nil || string(got) != "! show running-config\n     ^\n% Invalid input detected at '^' marker.\n\n! show clock\n*10:00:00.000 UTC Tue Sep 15 2026\n" {
		t.Fatalf("r1: %q %v", got, err)
	}
	if fi, _ := os.Stat(filepath.Join(coll, "r1")); fi.Mode().Perm() != 0o660 {
		t.Fatalf("r1 mode %o", fi.Mode().Perm())
	}
	if stale, _ := filepath.Glob(filepath.Join(coll, ".r1.*")); len(stale) != 0 {
		t.Fatalf("temporaries left: %v", stale)
	}
	// r2: not reached, then not attempted: kept, nothing left behind.
	for _, r := range []*records.CommandRecord{rec("r2", "show running-config", "connection_error", "native_session_open_failed", "", 1), rec("r2", "show clock", "not_attempted_prior_command_failure", "", "", 2)} {
		if _, err := appendRecord(s, r); err != nil {
			t.Fatal(err)
		}
	}
	s.EndDevice("r2")
	if got, _ := os.ReadFile(filepath.Join(coll, "r2")); string(got) != "old r2\n" {
		t.Fatalf("r2 was touched: %q", got)
	}
	// r3: one success and no end before the close: kept.
	if _, err := appendRecord(s, rec("r3", "show clock", "success", "", "x\n", 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(coll, "r3")); !os.IsNotExist(err) {
		t.Fatalf("r3 written without its end: %v", err)
	}
	entries, _ := os.ReadDir(coll)
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 2 || names[0] != "r1" || names[1] != "r2" {
		t.Fatalf("directory holds %v", names)
	}
	c := s.CollectionSummary()
	if c == nil || c.Directory != coll || c.Replaced != 1 || c.Kept != 2 || c.Devices["r1.example.net"] != (records.CollectionDevice{File: "r1", Outcome: "replace"}) || c.Devices["r2"].Outcome != "keep" || c.Devices["r3"].Outcome != "keep" {
		t.Fatalf("summary %+v", c)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings %q", warnings)
	}
	if _, err := os.Stat(filepath.Join(dir, "job", "output.r1.txt")); !os.IsNotExist(err) {
		t.Fatal("a text file was written")
	}
}

// TestCollectionWriteFailureListsTheDevice: a device whose collection file
// cannot be written (a block, or the rename at its end) is warned of once and
// listed for a rerun; a good device and one the close interrupts are not.
func TestCollectionWriteFailureListsTheDevice(t *testing.T) {
	dir := t.TempDir()
	coll := filepath.Join(dir, "crun")
	const id = "261224-020000-00"
	// A folder that holds a file blocks r10's rename, r2's temporary, and the
	// rename r4 never comes to.
	for _, name := range []string{"r10", ".r2." + id, "r4"} {
		if err := os.MkdirAll(filepath.Join(coll, name, "x"), 0o770); err != nil {
			t.Fatal(err)
		}
	}
	var warnings []string
	s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: id,
		Collection: &CollectionOptions{Directory: coll, FileMode: 0o660}, Warn: func(m string) { warnings = append(warnings, m) }})
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range []string{"r10", "r2", "r3", "r4"} {
		for range 2 {
			r := appendable(device, "x\n")
			if _, err := appendRecord(s, &r); err != nil {
				t.Fatal(err)
			}
		}
		if device != "r4" {
			s.EndDevice(device)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(s.Paths().FailedDevices); err != nil || string(got) != "r2\nr10\n" {
		t.Errorf("failed-devices.txt %q %v, want r2 and r10", got, err)
	}
	if got, err := os.ReadFile(s.Paths().ErrorsJSONL); err != nil || len(got) != 0 {
		t.Errorf("errors.jsonl %q %v, want it empty", got, err)
	}
	if len(warnings) != 2 || !strings.HasPrefix(warnings[0], "collection_write_failed: r10 is not collected: rename ") || !strings.HasPrefix(warnings[1], "collection_write_failed: r2 is not collected from record 3 on: open ") {
		t.Errorf("warnings %q", warnings)
	}
	if c := s.CollectionSummary(); c.Replaced != 1 || c.Kept != 3 || c.Devices["r3"].Outcome != records.CollectionReplace {
		t.Errorf("summary %+v", c)
	}
}

// TestCollectionPassesOverSetUp: a session set-up command that failed does not
// decide a device's collection file. The requested commands do: all came back
// (on-error = "continue") and the file is replaced; none was sent
// (fail-device), or one failed after a good one, and the previous file is kept.
func TestCollectionPassesOverSetUp(t *testing.T) {
	coll := t.TempDir()
	for _, name := range []string{"went-on", "stopped", "cut-short"} {
		if err := os.WriteFile(filepath.Join(coll, name), []byte("old\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(t.TempDir(), "job")), ID: "261225-020000-00",
		Collection: &CollectionOptions{Directory: coll, FileMode: 0o660}})
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range []string{"went-on", "stopped", "cut-short"} {
		setUp, requested := appendable(device, "set-up output\n"), appendable(device, "x\n")
		setUp.CommandKind, setUp.SessionInitProfile, setUp.Status = "session_init", "first", "timeout"
		setUp.Error = &records.StructuredError{Code: "command_timeout", Category: "timeout", Message: "m", Operation: "session_init"}
		if device == "stopped" {
			requested.Status, requested.Output = "not_attempted_session_init_failure", ""
		}
		all := []*records.CommandRecord{&setUp, &requested}
		if device == "cut-short" {
			late := requested
			late.Status, late.Output, late.Error = "timeout", "", setUp.Error
			all = append(all, &late)
		}
		for _, r := range all {
			if _, err := appendRecord(s, r); err != nil {
				t.Fatal(err)
			}
		}
		s.EndDevice(device)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"went-on": "! show clock\nx\n", "stopped": "old\n", "cut-short": "old\n"} {
		if got, err := os.ReadFile(filepath.Join(coll, name)); err != nil || string(got) != want {
			t.Errorf("%s: %q %v, want %q", name, got, err, want)
		}
	}
	if got, err := os.ReadFile(s.Paths().FailedDevices); err != nil || string(got) != "cut-short\nstopped\n" {
		t.Errorf("failed-devices.txt %q %v, want cut-short and stopped", got, err)
	}
}

// TestCollectionExecBlocks: under exec a block is the marker, stdout, then
// stderr, a root command's marker ! --sudo TEXT; a non-zero exit leaves its
// error text in the block and the file is replaced, the status staying in
// the record; a command ended by a signal keeps the previous file.
func TestCollectionExecBlocks(t *testing.T) {
	dir := t.TempDir()
	coll := filepath.Join(dir, "crun")
	if err := os.MkdirAll(coll, 0o770); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coll, "s2"), []byte("old s2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: "260924-020000-00", Skip: FileSet{OutputTxt: true},
		Collection: &CollectionOptions{Directory: coll, FileMode: 0o660}})
	if err != nil {
		t.Fatal(err)
	}
	rec := func(device, command, code, out, stderr string, index int, status *int, signal *string) *records.CommandRecord {
		r := &records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "260924-020000-00", JobID: "260924-020000-00", ActivityType: "run", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "name:" + device, Name: device, CanonicalName: device, Groups: []string{}}, InputTarget: device, TransformedName: device, DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "linux", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: index, CommandCount: 3, CommandKind: "requested", Command: command, Status: "success", Output: out, OutputEncoding: "utf-8", OutputSHA256: "x", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()},
			Channel: records.ChannelExec, ExitStatus: status, ExitSignal: signal, PromptSource: "none"}
		encoding, size, sum := "utf-8", int64(len(stderr)), "x"
		r.Stderr, r.StderrEncoding, r.StderrBytes, r.StderrSHA256 = &stderr, &encoding, &size, &sum
		if code != "" {
			r.Status, r.Error = "device_error", &records.StructuredError{Code: code, Category: "device", Message: "m", Operation: "command"}
		}
		return r
	}
	zero, one := 0, 1
	root := rec("s1", "systemctl list-unit-files", "command_exit_nonzero", "", "System has not been booted with systemd as init system (PID 1). Can't operate.\n", 3, &one, nil)
	root.Privilege = records.PrivilegeSudo
	for _, r := range []*records.CommandRecord{
		rec("s1", "uname -snrm", "", "Linux s1 6.8.0 x86_64\n", "", 1, &zero, nil),
		rec("s1", "both", "", "to stdout\n", "to stderr", 2, &zero, nil),
		root,
	} {
		if _, err := appendRecord(s, r); err != nil {
			t.Fatal(err)
		}
	}
	s.EndDevice("s1")
	want := "! uname -snrm\nLinux s1 6.8.0 x86_64\n\n! both\nto stdout\nto stderr\n\n! --sudo systemctl list-unit-files\nSystem has not been booted with systemd as init system (PID 1). Can't operate.\n"
	if got, err := os.ReadFile(filepath.Join(coll, "s1")); err != nil || string(got) != want {
		t.Fatalf("s1: %q %v", got, err)
	}
	unnamed := "unnamed"
	if _, err := appendRecord(s, rec("s2", "uname -snrm", "command_exit_signal", "", "", 1, nil, &unnamed)); err != nil {
		t.Fatal(err)
	}
	s.EndDevice("s2")
	if got, _ := os.ReadFile(filepath.Join(coll, "s2")); string(got) != "old s2\n" {
		t.Fatalf("s2 was touched: %q", got)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if c := s.CollectionSummary(); c == nil || c.Replaced != 1 || c.Kept != 1 {
		t.Fatalf("summary %+v", c)
	}
}

// appendRecord appends r with its output where the record carries it, the
// form every test here needs.
func appendRecord(s *Store, r *records.CommandRecord) (Notice, error) {
	return s.AppendRecord(r, FromRecord(r))
}

// TestCollectionSuffixAndSweep: a suffix goes on the file and its
// temporary and into the summary; the sweep removes only .FILE. and a job
// ID's form, so another suffix's temporary, a temporary of another form,
// and a name holding a glob's metacharacters are left alone.
func TestCollectionSuffixAndSweep(t *testing.T) {
	for _, suffix := range []string{".cfg", "[x]*"} {
		dir := t.TempDir()
		coll := filepath.Join(dir, "crun")
		if err := os.MkdirAll(coll, 0o770); err != nil {
			t.Fatal(err)
		}
		keep := []string{".r1.260924-000000-00", ".r1" + suffix + ".notajob", ".r1.other" + suffix + ".260924-000002-00", "r1"}
		for _, name := range append([]string{".r1" + suffix + ".260924-000001-00"}, keep...) {
			if err := os.WriteFile(filepath.Join(coll, name), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: "260924-020000-00", Skip: FileSet{OutputTxt: true},
			Collection: &CollectionOptions{Directory: coll, FileMode: 0o660, Suffix: suffix}})
		if err != nil {
			t.Fatal(err)
		}
		r := &records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: "r", ActivityID: "260924-020000-00", JobID: "260924-020000-00", ActivityType: "run", Operator: records.Operator{Username: "u"}, Device: records.DeviceProjection{ID: "name:r1", Name: "r1", CanonicalName: "r1", Groups: []string{}}, InputTarget: "r1", TransformedName: "r1", DNSSuffixAction: "add-suffix:none", AddressCandidates: []string{}, Platform: "cisco_ios", Transport: "system", Port: 22, Dispatch: records.DispatchContext{Mode: "serial"}, CommandIndex: 1, CommandCount: 1, CommandKind: "requested", Command: "show clock", Status: "success", Output: "*10:00\n", OutputEncoding: "utf-8", OutputSHA256: "x", Notices: []records.Notice{}, Timing: records.Timing{QueuedAt: time.Now(), EndedAt: time.Now()}}
		if _, err := appendRecord(s, r); err != nil {
			t.Fatal(err)
		}
		s.EndDevice("r1")
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(coll, "r1"+suffix)); err != nil || string(got) != "! show clock\n*10:00\n" {
			t.Fatalf("%q: r1%s: %q %v", suffix, suffix, got, err)
		}
		entries, _ := os.ReadDir(coll)
		names := map[string]bool{}
		for _, e := range entries {
			names[e.Name()] = true
		}
		if names[".r1"+suffix+".260924-000001-00"] || len(names) != len(keep)+1 {
			t.Fatalf("%q: the directory holds %v", suffix, names)
		}
		for _, k := range keep {
			if !names[k] {
				t.Fatalf("%q: %s was swept", suffix, k)
			}
		}
		if d := s.CollectionSummary().Devices["r1"]; d.File != "r1"+suffix || d.Outcome != "replace" {
			t.Fatalf("%q: summary %+v", suffix, d)
		}
	}
}

// appendable is a record the store takes for the device: a requested
// statement that succeeded, with its output.
func appendable(device, output string) records.CommandRecord {
	return records.CommandRecord{SchemaVersion: records.CommandSchemaVersion, RecordID: device, ActivityID: "a", JobID: "a", ActivityType: "run", Device: records.DeviceProjection{CanonicalName: device}, CommandKind: "requested", PromptBefore: device + "#", Command: "show clock", Status: "success", Output: output, OutputEncoding: "utf-8"}
}

// rejected is appendable's record as the device rejected it, which
// errors.jsonl takes too.
func rejected(device, output string) records.CommandRecord {
	r := appendable(device, output)
	r.Status, r.Error = "device_error", &records.StructuredError{Code: "device_command_error", Category: "device", Message: "m", Operation: "execute_command"}
	return r
}

// follow checks the store's notices as the daemon's follower takes them:
// each line read from commands.jsonl at its notice's offset and length,
// whole and carrying the notice's sequence, and each frame's sequence
// following the one before (ipc.RecordFrame.Validate); then the file as a
// catch-up reads it from its start, every line whole JSON and the
// sequences 1 to the last, one line for each notice.
func follow(path string, notices []Notice) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	type head struct {
		Sequence int64 `json:"sequence"`
	}
	var cursor int64
	for _, n := range notices {
		if n.LineOffset < 0 || n.LineLength < 1 || n.LineOffset+n.LineLength > int64(len(b)) {
			return fmt.Errorf("notice %+v lies outside commands.jsonl's %d bytes", n, len(b))
		}
		line := b[n.LineOffset : n.LineOffset+n.LineLength]
		var h head
		if line[len(line)-1] != '\n' || json.Unmarshal(line, &h) != nil || h.Sequence != n.Sequence {
			return fmt.Errorf("commands.jsonl holds %.80q at offset %d where sequence %d was noticed", line, n.LineOffset, n.Sequence)
		}
		frame := ipc.RecordFrame{Sequence: n.Sequence, Record: line[:len(line)-1]}
		if err := frame.Validate(cursor); err != nil {
			return err
		}
		cursor = n.Sequence
	}
	lines := strings.SplitAfter(string(b), "\n")
	if last := lines[len(lines)-1]; last != "" {
		return fmt.Errorf("commands.jsonl ends in part of a line: %.80q", last)
	}
	lines = lines[:len(lines)-1]
	for i, line := range lines {
		var h head
		if err := json.Unmarshal([]byte(line), &h); err != nil {
			return fmt.Errorf("commands.jsonl line %d is not a record (%v): %.80q", i+1, err, line)
		}
		if h.Sequence != int64(i+1) {
			return fmt.Errorf("commands.jsonl line %d carries sequence %d", i+1, h.Sequence)
		}
	}
	if len(lines) != len(notices) {
		return fmt.Errorf("commands.jsonl holds %d lines for %d notices", len(lines), len(notices))
	}
	return nil
}

// TestFailedAppendTakesNoSequence: a record the store cannot append takes
// no sequence and leaves commands.jsonl as it was, so the next record
// follows the last one appended, as a follower checks it
// (ipc_result_malformed otherwise) and as a catch-up reads the file. The
// record is refused at the job's byte limit, or by its spool's digest, or
// fails at its write or its sync.
func TestFailedAppendTakesNoSequence(t *testing.T) {
	isCode := func(code string) func(error) bool {
		return func(err error) bool { return errorcodes.Of(err) == code }
	}
	for _, c := range []struct {
		name    string
		refused func(error) bool
		src     func(*testing.T, *Store, *records.CommandRecord) Source
	}{
		{"the job limit", isCode("output_job_limit_exceeded"), func(_ *testing.T, _ *Store, r *records.CommandRecord) Source {
			r.Output = strings.Repeat("x", 8192) + "\n"
			return FromRecord(r)
		}},
		{"a spool that does not match its digest", isCode("output_spool_mismatch"), func(t *testing.T, _ *Store, r *records.CommandRecord) Source {
			src, enc := spoolOf(t, []byte("Cisco IOS XE Software\n"))
			r.OutputEncoding = enc
			return FromSpool(src.path, strings.Repeat("0", 64), enc)
		}},
		{"a write that fails partway", isENOSPC, func(_ *testing.T, s *Store, r *records.CommandRecord) Source {
			fault(&s.commands).cut = 40
			r.Output = "10:00\n"
			return FromRecord(r)
		}},
		{"a sync that fails", isEIO, func(_ *testing.T, s *Store, r *records.CommandRecord) Source {
			fault(&s.commands).syncErr = syscall.EIO
			r.Output = "10:00\n"
			return FromRecord(r)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var notices []Notice
			s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()+"/job"), ID: "id", Skip: FileSet{OutputTxt: true}, Fsync: true, MaxJobBytes: 4096, OnDurable: func(_ *records.CommandRecord, n Notice) { notices = append(notices, n) }})
			if err != nil {
				t.Fatal(err)
			}
			first := appendable("router1", "10:00\n")
			if _, err := appendRecord(s, &first); err != nil {
				t.Fatal(err)
			}
			refused := appendable("switch1", "")
			if _, err := s.AppendRecord(&refused, c.src(t, s, &refused)); !c.refused(err) {
				t.Fatalf("the refused record: %v", err)
			}
			next := appendable("austin-rtr1", "10:01\n")
			n, err := appendRecord(s, &next)
			if err != nil {
				t.Fatal(err)
			}
			if n.Sequence != 2 || next.Sequence != 2 {
				t.Errorf("the record after the refused one has sequence %d (notice %d), want 2", next.Sequence, n.Sequence)
			}
			if err := follow(s.Paths().CommandsJSONL, notices); err != nil {
				t.Error(err)
			}
			s.Close()
		})
	}
}

// TestAppendFailureKeepsThePreviousCollection: a crun device whose record
// cannot be appended is a failed device, so it keeps its previous file
// whatever blocks its temporary holds by then, leaves no temporary, and is
// counted kept.
func TestAppendFailureKeepsThePreviousCollection(t *testing.T) {
	dir := t.TempDir()
	coll := filepath.Join(dir, "crun")
	if err := os.MkdirAll(coll, 0o770); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coll, "router1"), []byte("old router1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Create(Options{Folder: osutiltest.Claim(t, filepath.Join(dir, "job")), ID: "261101-020000-00", Skip: FileSet{OutputTxt: true}, MaxJobBytes: 4096,
		Collection: &CollectionOptions{Directory: coll, FileMode: 0o660}})
	if err != nil {
		t.Fatal(err)
	}
	first := appendable("router1", "*10:00:00.000 UTC Sun Nov 1 2026\n")
	if _, err := appendRecord(s, &first); err != nil {
		t.Fatal(err)
	}
	refused := appendable("router1", strings.Repeat("x", 8192)+"\n")
	refused.Command = "show running-config"
	if _, err := appendRecord(s, &refused); errorcodes.Of(err) != "output_job_limit_exceeded" {
		t.Fatalf("the refused record: %v", err)
	}
	s.EndDevice("router1")
	if got, _ := os.ReadFile(filepath.Join(coll, "router1")); string(got) != "old router1\n" {
		t.Fatalf("router1's previous file was replaced with %q", got)
	}
	if left, _ := filepath.Glob(filepath.Join(coll, ".router1.*")); len(left) != 0 {
		t.Fatalf("temporaries left: %v", left)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if c := s.CollectionSummary(); c.Replaced != 0 || c.Kept != 1 || c.Devices["router1"].Outcome != records.CollectionKeep {
		t.Fatalf("summary %+v", c)
	}
}

// faultyFile is a .jsonl file of the store's whose next write fails with
// ENOSPC once cut more bytes have reached it, as when the disk fills
// partway through a line: the bytes before the cut are in the file.
// syncErr fails the next sync, truncateErr every truncate.
type faultyFile struct {
	*os.File
	cut                  int64 // 0: the writes pass
	syncErr, truncateErr error
}

func (f *faultyFile) Write(p []byte) (int, error) {
	if f.cut == 0 || int64(len(p)) < f.cut {
		n, err := f.File.Write(p)
		if f.cut > 0 {
			f.cut -= int64(n)
		}
		return n, err
	}
	n, _ := f.File.Write(p[:f.cut])
	f.cut = 0
	return n, syscall.ENOSPC
}

func (f *faultyFile) Sync() error {
	if err := f.syncErr; err != nil {
		f.syncErr = nil
		return err
	}
	return f.File.Sync()
}

func (f *faultyFile) Truncate(size int64) error {
	if f.truncateErr != nil {
		return f.truncateErr
	}
	return f.File.Truncate(size)
}

// fault puts a faultyFile, passing every call until a test arms it, in
// the place of the store's commands.jsonl or errors.jsonl.
func fault(file *jsonlFile) *faultyFile {
	f := &faultyFile{File: (*file).(*os.File)}
	*file = f
	return f
}

func isENOSPC(err error) bool { return errors.Is(err, syscall.ENOSPC) }
func isEIO(err error) bool    { return errors.Is(err, syscall.EIO) }

// wholeLines checks that a .jsonl file holds whole lines alone, each a
// JSON object, and reports how many.
func wholeLines(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(b), "\n")
	if last := lines[len(lines)-1]; last != "" {
		t.Fatalf("%s ends in part of a line: %.80q", filepath.Base(path), last)
	}
	for i, line := range lines[:len(lines)-1] {
		var v map[string]any
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			t.Fatalf("%s line %d is not whole (%v): %.80q", filepath.Base(path), i+1, err, line)
		}
	}
	return len(lines) - 1
}

// TestFailedLineIsCutBack: a line that fails partway through its write,
// or at its sync, is cut back out of its file, commands.jsonl or
// errors.jsonl, so neither holds part of a line, the store's count is
// commands.jsonl's size, and the next line's notice locates it. A record
// whose commands.jsonl line is written is durable: its errors.jsonl line
// failing after fails the append, and still the record goes to the
// followers with its sequence.
func TestFailedLineIsCutBack(t *testing.T) {
	for _, c := range []struct {
		name    string
		errors  bool // the fault is errors.jsonl's
		arm     func(*faultyFile)
		refused func(error) bool
	}{
		{"commands.jsonl, a write that fails partway", false, func(f *faultyFile) { f.cut = 40 }, isENOSPC},
		{"commands.jsonl, a sync that fails", false, func(f *faultyFile) { f.syncErr = syscall.EIO }, isEIO},
		{"errors.jsonl, a write that fails partway", true, func(f *faultyFile) { f.cut = 40 }, isENOSPC},
		{"errors.jsonl, a sync that fails", true, func(f *faultyFile) { f.syncErr = syscall.EIO }, isEIO},
	} {
		t.Run(c.name, func(t *testing.T) {
			var notices []Notice
			s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()+"/job"), ID: "id", Skip: FileSet{OutputTxt: true}, Fsync: true, OnDurable: func(_ *records.CommandRecord, n Notice) { notices = append(notices, n) }})
			if err != nil {
				t.Fatal(err)
			}
			first := rejected("router1", "% Invalid input detected at '^' marker.\n")
			if _, err := appendRecord(s, &first); err != nil {
				t.Fatal(err)
			}
			file := &s.commands
			if c.errors {
				file = &s.errs
			}
			c.arm(fault(file))
			failing := rejected("switch1", "% Invalid input detected at '^' marker.\n")
			if _, err := appendRecord(s, &failing); !c.refused(err) {
				t.Fatalf("the failing record: %v", err)
			}
			next := rejected("austin-rtr1", "% Invalid input detected at '^' marker.\n")
			if _, err := appendRecord(s, &next); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if err := follow(s.Paths().CommandsJSONL, notices); err != nil {
				t.Error(err)
			}
			info, err := os.Stat(s.Paths().CommandsJSONL)
			if err != nil {
				t.Fatal(err)
			}
			if info.Size() != s.Bytes() {
				t.Errorf("commands.jsonl holds %d bytes, the store's count %d", info.Size(), s.Bytes())
			}
			// A record whose errors.jsonl line is cut is in commands.jsonl,
			// and its followers have it.
			want := 2
			if c.errors {
				want = 3
			}
			if len(notices) != want {
				t.Errorf("%d records reached the followers, want %d", len(notices), want)
			}
			if n := wholeLines(t, s.Paths().ErrorsJSONL); n != 2 {
				t.Errorf("errors.jsonl holds %d lines, want 2", n)
			}
		})
	}
}

// TestFailedCutRefusesLaterAppends: a line that cannot be cut back leaves
// part of it in its file, so the store refuses every later record
// (output_write_failed) and writes nothing after the part, a record whose
// commands.jsonl line was written going to the followers all the same.
func TestFailedCutRefusesLaterAppends(t *testing.T) {
	for _, errorsFile := range []bool{false, true} {
		var notices []Notice
		s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()+"/job"), ID: "id", Skip: FileSet{OutputTxt: true}, OnDurable: func(_ *records.CommandRecord, n Notice) { notices = append(notices, n) }})
		if err != nil {
			t.Fatal(err)
		}
		first := rejected("router1", "% Invalid input detected at '^' marker.\n")
		if _, err := appendRecord(s, &first); err != nil {
			t.Fatal(err)
		}
		file, name := &s.commands, "commands.jsonl"
		if errorsFile {
			file, name = &s.errs, "errors.jsonl"
		}
		f := fault(file)
		f.cut, f.truncateErr = 40, syscall.EIO
		before := map[string]int64{}
		failing := rejected("switch1", "% Invalid input detected at '^' marker.\n")
		if _, err := appendRecord(s, &failing); errorcodes.Of(err) != "output_write_failed" || !isENOSPC(err) || !isEIO(err) {
			t.Fatalf("%s: the failing record: %v", name, err)
		}
		for _, p := range []string{s.Paths().CommandsJSONL, s.Paths().ErrorsJSONL} {
			info, _ := os.Stat(p)
			before[p] = info.Size()
		}
		next := rejected("austin-rtr1", "% Invalid input detected at '^' marker.\n")
		if _, err := appendRecord(s, &next); errorcodes.Of(err) != "output_write_failed" {
			t.Fatalf("%s: the record after: %v", name, err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		for p, size := range before {
			if info, _ := os.Stat(p); info.Size() != size {
				t.Errorf("%s: %s grew from %d to %d bytes after the part of a line", name, filepath.Base(p), size, info.Size())
			}
		}
		want := 1
		if errorsFile {
			want = 2 // the record whose commands.jsonl line was written
		}
		if len(notices) != want {
			t.Errorf("%s: %d records reached the followers, want %d", name, len(notices), want)
		}
	}
}

// TestCommandsReaderReadsTheFileTheStoreWrote: the store hands over, once,
// commands.jsonl opened read-only at its creation: it reads the line the
// store appends after the file was renamed away and another put at its
// name, and stays open after the store's Close. A store that writes no
// commands.jsonl hands over none.
func TestCommandsReaderReadsTheFileTheStoreWrote(t *testing.T) {
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	r := s.CommandsReader()
	if r == nil {
		t.Fatal("no reader")
	}
	defer r.Close()
	if again := s.CommandsReader(); again != nil {
		t.Fatal("the reader was handed over twice")
	}
	path := s.Paths().CommandsJSONL
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"sequence":1,"record_id":"forged"}`+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	rec := appendable("router1", "*10:00\n")
	n, err := appendRecord(s, &rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(path + ".moved")
	if err != nil {
		t.Fatal(err)
	}
	line := make([]byte, n.LineLength)
	if _, err := r.ReadAt(line, n.LineOffset); err != nil || string(line) != string(written) {
		t.Fatalf("the reader read %q (%v), want the store's line %q", line, err, written)
	}
	skipped, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", Skip: FileSet{CommandsJSONL: true}})
	if err != nil {
		t.Fatal(err)
	}
	if r := skipped.CommandsReader(); r != nil {
		t.Fatal("a store without commands.jsonl handed over a reader")
	}
	if err := skipped.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestCreateRefusesAnotherFileAtCommandsJSONL: a store whose
// commands.jsonl is renamed away, and another file put at its name, before
// the reader is opened beside the writer is refused, the reader never
// another file than the one the store writes.
func TestCreateRefusesAnotherFileAtCommandsJSONL(t *testing.T) {
	openRegular = func(folder osutil.Folder, name string) (*os.File, os.FileInfo, error) {
		path := filepath.Join(folder.Path(), name)
		if err := os.Rename(path, path+".moved"); err != nil {
			return nil, nil, err
		}
		if err := os.WriteFile(path, nil, 0o640); err != nil {
			return nil, nil, err
		}
		return folder.OpenRegularFile(name)
	}
	t.Cleanup(func() { openRegular = osutil.Folder.OpenRegularFile })
	root := filepath.Join(t.TempDir(), "job")
	if _, err := Create(Options{Folder: osutiltest.Claim(t, root), ID: "id"}); err == nil || err.Error() != filepath.Join(root, "commands.jsonl")+" is not the file the store created" {
		t.Fatalf("create: %v", err)
	}
}

// TestCloseClosesItsFilesWhenFailedDevicesFails: a failed-devices.txt that
// cannot be put in place (a folder at its name) is Close's error, and
// every file the store holds is closed all the same: commands.jsonl's
// writer and reader and errors.jsonl's writer, none left open for the
// daemon's life.
func TestCloseClosesItsFilesWhenFailedDevicesFails(t *testing.T) {
	s, err := Create(Options{Folder: osutiltest.Claim(t, t.TempDir()), ID: "id", Fsync: true, MaxJobBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	p := s.Paths()
	if open := osutiltest.OpenPaths(t, p.CommandsJSONL, p.ErrorsJSONL); len(open) != 3 {
		t.Fatalf("before the close: %v", open)
	}
	if err := os.MkdirAll(filepath.Join(p.FailedDevices, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err == nil || !strings.Contains(err.Error(), "failed-devices.txt") {
		t.Fatalf("Close: %v", err)
	}
	if open := osutiltest.OpenPaths(t, p.CommandsJSONL, p.ErrorsJSONL); len(open) != 0 {
		t.Fatalf("after the close: %v still open", open)
	}
}
