package hostkey

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
)

// shortLimit makes the lock's limit d for one test.
func shortLimit(t *testing.T, d time.Duration) {
	t.Helper()
	limit := lockLimit
	t.Cleanup(func() { lockLimit = limit })
	lockLimit = d
}

// holdLock takes the store's lock as another process does, on an open file
// of its own, and returns what lets it go.
func holdLock(t *testing.T, file string) (letGo func()) {
	t.Helper()
	holder, err := os.OpenFile(file, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { holder.Close() })
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_UN); err != nil {
			t.Fatal(err)
		}
	}
}

// watchLock makes blocked, which waits until a writer that started since
// found the store's lock held and waits to try it again; ended says the
// writer returned early.
func watchLock(t *testing.T) (blocked func(ended func() bool)) {
	t.Helper()
	pause := pauseLock
	t.Cleanup(func() { pauseLock = pause })
	var held atomic.Int64
	pauseLock = func(d time.Duration) {
		held.Add(1)
		pause(d)
	}
	return func(ended func() bool) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for held.Load() == 0 {
			if ended() {
				t.Fatal("ended while the lock was held")
			}
			if time.Now().After(deadline) {
				t.Fatal("never waited on the lock")
			}
			time.Sleep(time.Millisecond)
		}
	}
}

// asAnotherProcess is the store's path written another way: its writers
// queue apart from those of file, as another process's do.
func asAnotherProcess(file string) string {
	return filepath.Dir(file) + "/./" + filepath.Base(file)
}

// enroll is Enroll of a key of its own for router N of the store file.
func enroll(p Policy, n int) error {
	_, err := Enroll(p, fmt.Sprintf("router%d", n), 22, []keyRecord{{Type: "ssh-ed25519", Blob: fakeKey(2)}})
	return err
}

// slowStore is a new store and a policy under which each Enroll holds its
// lock for d: the store's one line gives every device a key of a type that
// the transport cannot read, and the transport takes d to say so.
func slowStore(t *testing.T, d time.Duration) Policy {
	t.Helper()
	return Policy{KnownHostsFile: store(t, "* ssh-mldsa-65 "+fakeKey(1)+"\n"), Implements: func(string) bool {
		time.Sleep(d)
		return false
	}}
}

// enrollAll runs n Enrolls at once under each policy and returns their
// errors. One that has not ended after bound fails the test.
func enrollAll(t *testing.T, n int, bound time.Duration, policies ...Policy) []error {
	t.Helper()
	ended := make(chan error, n*len(policies))
	for i, p := range policies {
		for j := range n {
			go func() { ended <- enroll(p, i*n+j) }()
		}
	}
	var errs []error
	timeout := time.After(bound)
	for range cap(ended) {
		select {
		case err := <-ended:
			errs = append(errs, err)
		case <-timeout:
			t.Fatalf("%d of %d writers ended in %s", len(errs), cap(ended), bound)
		}
	}
	return errs
}

// assertAllEnrolled checks that no writer was refused and that the store
// holds a line for each.
func assertAllEnrolled(t *testing.T, file string, errs []error) {
	t.Helper()
	var refused []error
	for _, err := range errs {
		if err != nil {
			refused = append(refused, err)
		}
	}
	if len(refused) > 0 {
		t.Fatalf("%d of %d refused, the first: %v", len(refused), len(errs), refused[0])
	}
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(content), " karvi-auto-enrolled\n"); got != len(errs) {
		t.Fatalf("%d lines enrolled, want %d", got, len(errs))
	}
}

// TestAHeldLockIsRefused: a writer that finds the store's lock held by
// another process, and never let go, gives up at the limit. It names the
// store, the limit and why, changes nothing, and leaves no file open. The
// next writer, the lock let go, is not refused.
func TestAHeldLockIsRefused(t *testing.T) {
	ed := sshKey("ssh-ed25519", 1)
	before := line("router2", sshKey("ssh-ed25519", 2)) + "\n"
	for name, change := range map[string]func(file string) error{
		"Enroll": func(file string) error { return enroll(Policy{KnownHostsFile: file}, 1) },
		"Apply": func(file string) error {
			_, err := Apply(Policy{KnownHostsFile: file}, []Update{{Host: "router1", Presented: []Presented{ed}}})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			const limit = 200 * time.Millisecond
			shortLimit(t, limit)
			file := store(t, before)
			inode := inodeOf(t, file)
			letGo := holdLock(t, file)
			started := time.Now()
			ended := make(chan error, 1)
			go func() { ended <- change(file) }()
			var err error
			select {
			case err = <-ended:
			case <-time.After(10 * limit):
				t.Fatalf("still waiting after %s, limit %s", 10*limit, limit)
			}
			if took := time.Since(started); took < limit {
				t.Errorf("gave up after %s, before the limit", took)
			}
			if codeOf(err) != "host_key_enrollment_lock_failed" || !strings.HasSuffix(err.Error(), ": known_hosts="+file+": another process holds the trust store's lock; gave up after 200ms") {
				t.Errorf("%v", err)
			}
			assertUntouched(t, file, before, inode)
			if open := openFlags(t, file); len(open) != 1 {
				t.Errorf("%d files open on the store, want the holder's alone", len(open))
			}
			letGo()
			if err := change(file); err != nil {
				t.Errorf("after the release: %v", err)
			}
			// The holder's, or none: Apply puts a new store at the path.
			if open := openFlags(t, file); len(open) > 1 {
				t.Errorf("%d files open on the store after a change", len(open))
			}
		})
	}
}

// TestAQueueOfWritersIsNotRefused: the writers of one process wait for each
// other, however long: their own queue is no fault. Here each holds the lock
// past the limit.
func TestAQueueOfWritersIsNotRefused(t *testing.T) {
	shortLimit(t, 50*time.Millisecond)
	p := slowStore(t, 70*time.Millisecond)
	assertAllEnrolled(t, p.KnownHostsFile, enrollAll(t, 12, 30*time.Second, p))
}

// TestAHeldLockRefusesTheQueueAtOnce: every writer that waits behind a held
// lock gives up with the first, not one limit after another.
func TestAHeldLockRefusesTheQueueAtOnce(t *testing.T) {
	const limit = 200 * time.Millisecond
	shortLimit(t, limit)
	file := store(t, "")
	holdLock(t, file)
	for _, err := range enrollAll(t, 50, 3*limit, Policy{KnownHostsFile: file}) {
		if codeOf(err) != "host_key_enrollment_lock_failed" {
			t.Fatalf("%v", err)
		}
	}
	assertContent(t, file, "")
}

// TestNewWritersDoNotPassTheQueue: the writers that wait behind a held lock
// give up with the first, also while new ones arrive: a new writer never
// takes the front ahead of one that waits.
func TestNewWritersDoNotPassTheQueue(t *testing.T) {
	const limit = 300 * time.Millisecond
	shortLimit(t, limit)
	file := store(t, "")
	holdLock(t, file)
	var longest atomic.Int64
	var writers sync.WaitGroup
	arrive := func(n int) {
		writers.Go(func() {
			started := time.Now()
			if err := enroll(Policy{KnownHostsFile: file}, n); codeOf(err) != "host_key_enrollment_lock_failed" {
				t.Errorf("%v", err)
			}
			took := int64(time.Since(started))
			for most := longest.Load(); took > most && !longest.CompareAndSwap(most, took); most = longest.Load() {
			}
		})
	}
	for n := range 200 {
		arrive(n)
	}
	for n := range 1200 {
		time.Sleep(time.Millisecond)
		arrive(200 + n)
	}
	writers.Wait()
	if took := time.Duration(longest.Load()); took > limit*8/5 {
		t.Errorf("a writer waited %s, limit %s", took, limit)
	}
}

// TestTheLimitIsAsDocumented: the code's text in the registry, and so in
// docs/ERROR-CODES.md, names the limit.
func TestTheLimitIsAsDocumented(t *testing.T) {
	entry, _ := errorcodes.Lookup("host_key_enrollment_lock_failed")
	if want := fmt.Sprintf(" %d seconds", lockLimit/time.Second); !strings.Contains(entry.Cause, want) {
		t.Errorf("the registry's text does not say%s: %s", want, entry.Cause)
	}
}

// TestTwoQueuesShareTheLock: two processes that each enroll many devices in
// one store take turns. Neither keeps the lock from the other past the limit.
func TestTwoQueuesShareTheLock(t *testing.T) {
	shortLimit(t, 300*time.Millisecond)
	p := slowStore(t, 10*time.Millisecond)
	other := p
	other.KnownHostsFile = asAnotherProcess(p.KnownHostsFile)
	assertAllEnrolled(t, p.KnownHostsFile, enrollAll(t, 100, 30*time.Second, p, other))
}

// TestAStoreReplacedAgainAndAgainIsRefused: a store that is another file at
// each look, renamed over the one just locked, ends at the limit too.
func TestAStoreReplacedAgainAndAgainIsRefused(t *testing.T) {
	const limit = 100 * time.Millisecond
	shortLimit(t, limit)
	file := store(t, "")
	stat := statFile
	t.Cleanup(func() { statFile = stat })
	var once sync.Once
	stop := make(chan struct{})
	t.Cleanup(func() { once.Do(func() { close(stop) }) })
	statFile = func(name string) (os.FileInfo, error) {
		select {
		case <-stop:
			return stat(name)
		default:
		}
		next := name + ".next"
		if err := os.WriteFile(next, nil, 0o600); err != nil {
			return nil, err
		}
		if err := os.Rename(next, name); err != nil {
			return nil, err
		}
		return stat(name)
	}
	ended := make(chan error, 1)
	go func() { ended <- enroll(Policy{KnownHostsFile: file}, 1) }()
	select {
	case err := <-ended:
		if codeOf(err) != "host_key_enrollment_lock_failed" {
			t.Fatalf("%v", err)
		}
	case <-time.After(20 * limit):
		once.Do(func() { close(stop) })
		t.Fatalf("still trying after %s, limit %s; then %v", 20*limit, limit, <-ended)
	}
	assertContent(t, file, "")
}
