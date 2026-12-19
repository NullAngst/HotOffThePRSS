package scheduler

import "sync"

// One lock per destination. Two feeds that share a destination (and
// possibly articles) must not both decide an article is new and post it.
var (
	hookGuard sync.Mutex
	hookLocks = map[string]*sync.Mutex{}
)

func hookLock(key string) *sync.Mutex {
	hookGuard.Lock()
	defer hookGuard.Unlock()
	l := hookLocks[key]
	if l == nil {
		l = &sync.Mutex{}
		hookLocks[key] = l
	}
	return l
}
