package hostkey

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// lockLimit is how long a writer waits on the store's lock while another
// process holds it; tests shorten it.
var lockLimit = 5 * time.Second

// lockPoll is how often that writer tries the lock again.
const lockPoll = 10 * time.Millisecond

// What openLocked calls, which tests replace: the wait between two tries,
// and the look at the file at the path.
var (
	pauseLock = time.Sleep
	statFile  = os.Stat
)

// lockQueue is where this process's writers of one store wait for each
// other. The one that has the turn is at the front: it alone waits on the
// file, and it keeps its place until it has let the lock go. So the limit
// counts only a wait on another process.
type lockQueue struct {
	// turn holds one value while a writer is at the front. A channel gives the
	// turn to the writer that has waited longest; a mutex would let a new one
	// pass it.
	turn chan struct{}
	// refusals counts the writers that gave up at the front: each writer
	// that was behind one gives up with it.
	refusals atomic.Int64
	// since is when these writers began to take the lock one after another,
	// released when the last of them let it go.
	since, released time.Time
}

// share leaves the lock free for two polls once this process's writers have
// taken it one after another for a twentieth of the limit. The next writer
// takes it within microseconds of the last, a gap that another process's
// poll can miss until its limit.
func (q *lockQueue) share() {
	if free := time.Since(q.released); free < 2*lockPoll {
		if time.Since(q.since) < lockLimit/20 {
			return
		}
		time.Sleep(2*lockPoll - free)
	}
	q.since = time.Now()
}

// lockQueues holds a *lockQueue for each store's path. A store reached by two
// paths has two queues, which share the lock as two processes do.
var lockQueues sync.Map

// openLocked opens the store with flag and takes its exclusive lock, after
// this process's writers ahead in the queue. release lets the lock and the
// place in the queue go. A lock another process holds past lockLimit is
// host_key_enrollment_lock_failed for the whole queue at once.
func openLocked(file, host string, flag int) (f *os.File, release func(), err error) {
	entry, _ := lockQueues.LoadOrStore(file, &lockQueue{turn: make(chan struct{}, 1)})
	queue := entry.(*lockQueue)
	refusals := queue.refusals.Load()
	queue.turn <- struct{}{}
	if queue.refusals.Load() != refusals {
		err = lockHeld(file, host)
	} else {
		queue.share()
		f, err = queue.lockStore(file, host, flag)
	}
	if err != nil {
		<-queue.turn
		return nil, nil, err
	}
	return f, func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
		queue.released = time.Now()
		<-queue.turn
	}, nil
}

// lockStore opens the store and tries its lock, again every lockPoll while
// another process holds it. With the lock, it checks that the open file is
// still the one at the path (device and inode): another process's Apply may
// have renamed a new store over it between the two. If so, it tries again.
// Past lockLimit it gives up, for the whole queue.
func (q *lockQueue) lockStore(file, host string, flag int) (*os.File, error) {
	for deadline := time.Now().Add(lockLimit); ; pauseLock(lockPoll) {
		f, err := os.OpenFile(file, flag, 0o600)
		if err != nil {
			return nil, &Error{Code: "host_key_enrollment_open_failed", Host: host, Path: file, Err: err}
		}
		locked := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if locked == nil {
			opened, err := f.Stat()
			if err == nil {
				var current os.FileInfo
				if current, err = statFile(file); err == nil && os.SameFile(opened, current) {
					return f, nil
				}
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				f.Close()
				return nil, &Error{Code: "host_key_enrollment_open_failed", Host: host, Path: file, Err: err}
			}
		}
		f.Close()
		if locked != nil && !errors.Is(locked, syscall.EWOULDBLOCK) && !errors.Is(locked, syscall.EINTR) {
			return nil, &Error{Code: "host_key_enrollment_lock_failed", Host: host, Path: file, Err: locked}
		}
		if !time.Now().Before(deadline) {
			q.refusals.Add(1)
			return nil, lockHeld(file, host)
		}
	}
}

// lockHeld is the refusal of a writer when the limit has passed.
func lockHeld(file, host string) error {
	return &Error{Code: "host_key_enrollment_lock_failed", Host: host, Path: file, Err: fmt.Errorf("another process holds the trust store's lock; gave up after %s", lockLimit)}
}
