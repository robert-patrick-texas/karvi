package jobexec

import (
	"fmt"
	"sync"
)

// maxKeptWarnings bounds what a daemon's job holds and sends of its devices'
// warnings: one cause, a full disk, can give one for each device.
const maxKeptWarnings = 10

// keptWarnings is the warnings that a daemon's job gives while its devices
// run, many of them at one time: the first ones, and the count of the rest,
// which are in the daemon's log with them.
type keptWarnings struct {
	mu    sync.Mutex
	first []string
	more  int
}

func (k *keptWarnings) add(warning string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if len(k.first) == maxKeptWarnings {
		k.more++
		return
	}
	k.first = append(k.first, warning)
}

// list is the first warnings in the order they came, then the line that
// counts the rest; nil when there was none.
func (k *keptWarnings) list() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	switch k.more {
	case 0:
		return k.first
	case 1:
		return append(k.first, "1 more warning is in the daemon's log")
	}
	return append(k.first, fmt.Sprintf("%d more warnings are in the daemon's log", k.more))
}
