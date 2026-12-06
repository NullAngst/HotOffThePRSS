# The scheduler loop: every few seconds, start a check for each feed that is
# due, a few at a time in parallel.

import os
import time
import threading
from concurrent.futures import ThreadPoolExecutor

from prss.storage import data_paths
from prss.storage.db_connect import db
from prss.storage.scheduler_lock import scheduler_lock
from prss.config.config_store import load_config, ConfigError
from prss.state.feed_state import feed_states, update_feed_state, clear_checking_flags
from prss.state.scheduler_heartbeat import heartbeat
from prss.state.state_prune import prune_state
from prss.migrate.run_migrations import initialize
from prss.scheduler.check_feed import check_feed
from prss.scheduler.stop_flag import STOP
from prss.scheduler.scheduler_log import log

TICK_SECONDS = 3                  # how often the loop looks for due feeds
LOCK_RETRY_SECONDS = 5
WORKERS = max(1, int(os.environ.get("PRSS_WORKERS", "4")))
PRUNE_EVERY = 600
# Minimum gap between two checks of one feed, even when forced or when the
# result could not be written to the database. Stops hot retry loops.
MIN_RECHECK = 5


class FeedScheduler:
    def __init__(self):
        self.stop = STOP
        self.inflight = set()
        self.started = {}                  # feed id -> wall-clock start of its last check
        self.lock = threading.Lock()
        self.pool = ThreadPoolExecutor(max_workers=WORKERS, thread_name_prefix="feed")
        self.last_prune = 0.0

    def _run_one(self, feed, alerts):
        try:
            check_feed(feed, alerts)
        except Exception as e:
            log(f"[{feed.get('name')}] unexpected error: {e!r}")
            try:
                with db() as conn:
                    update_feed_state(conn, feed["id"], checking_since=None, last_checked=time.time(),
                                      error=f"Internal error ({type(e).__name__})")
            except Exception:
                pass
        finally:
            with self.lock:
                self.inflight.discard(feed["id"])

    def _wait_for_lock(self):
        lock = scheduler_lock()
        if lock is None:
            log("Another scheduler is already using this data directory; waiting for it to stop.")
            while lock is None and not self.stop.wait(LOCK_RETRY_SECONDS):
                lock = scheduler_lock()
        return lock

    def run(self):
        initialize()
        lock = self._wait_for_lock()
        if lock is None:
            return
        log(f"Scheduler started. Data dir: {data_paths.DATA_DIR}, workers: {WORKERS}")
        try:
            with db() as conn:
                clear_checking_flags(conn)
            while not self.stop.is_set():
                try:
                    self.tick()
                except Exception as e:
                    log(f"Scheduler tick failed: {e!r}")
                self.stop.wait(TICK_SECONDS)
            self.pool.shutdown(wait=True, cancel_futures=True)
            with db() as conn:
                clear_checking_flags(conn)
        finally:
            lock.close()
        log("Scheduler stopped.")

    def _due(self, feed, st, now):
        if now - self.started.get(feed["id"], 0) < MIN_RECHECK:
            return False
        if st.get("force_requested") or st.get("digest_force"):
            return True
        if st.get("digest_continue") and feed["active"]:
            return True                    # a long digest still catching up
        if not feed["active"]:
            return False
        # The in-memory start time also counts, so a check whose result could
        # not be saved is not retried every few seconds.
        last = max(st.get("last_checked") or 0, self.started.get(feed["id"], 0))
        return now - last >= feed["update_interval"]

    def tick(self):
        try:
            cfg = load_config(strict=True)
        except ConfigError as e:
            # Never prune state from a config that could not be read.
            log(f"config.json unreadable ({e}); skipping this cycle")
            with db() as conn:
                heartbeat(conn)
            return
        with db() as conn:
            heartbeat(conn)
            if time.time() - self.last_prune > PRUNE_EVERY:
                prune_state(conn, cfg)
                self.last_prune = time.time()
            states = feed_states(conn)
        now = time.time()
        for feed in cfg["FEEDS"]:
            if not self._due(feed, states.get(feed["id"], {}), now):
                continue
            with self.lock:
                if feed["id"] in self.inflight:
                    continue
                self.inflight.add(feed["id"])
            self.started[feed["id"]] = now
            self.pool.submit(self._run_one, feed, cfg["ALERTS"])
        if len(self.started) > 2 * len(cfg["FEEDS"]) + 50:
            live = {f["id"] for f in cfg["FEEDS"]}
            self.started = {k: v for k, v in self.started.items() if k in live}
