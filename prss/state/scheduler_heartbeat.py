# The scheduler writes a heartbeat every tick; the web UI and /healthz read
# it to tell whether the scheduler is running.

import time

from prss.storage.meta_store import get_meta, set_meta

STALE_AFTER = 45


def heartbeat(conn):
    set_meta(conn, "scheduler_heartbeat", time.time())


def last_heartbeat(conn):
    try:
        return float(get_meta(conn, "scheduler_heartbeat", "0") or 0) or None
    except ValueError:
        return None


def scheduler_status(beat, now):
    if not beat:
        return {"state": "down", "age": None, "label": "Scheduler has not started"}
    age = now - beat
    if age > STALE_AFTER:
        return {"state": "down", "age": age, "label": "Scheduler is not running"}
    return {"state": "up", "age": age, "label": "Scheduler running"}
