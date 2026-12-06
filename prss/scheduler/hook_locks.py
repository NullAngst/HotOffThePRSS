# One lock per destination. Two feeds that share a destination (and possibly
# articles) must not both decide an article is new and post it.

import threading

_locks = {}
_guard = threading.Lock()


def hook_lock(key):
    with _guard:
        lock = _locks.get(key)
        if lock is None:
            lock = _locks[key] = threading.Lock()
        return lock
