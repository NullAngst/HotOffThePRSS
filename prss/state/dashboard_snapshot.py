# Everything the dashboard reads from the state database, in one connection.

import time

from prss.storage.db_connect import db
from prss.state.feed_state import feed_states
from prss.state.source_state import source_states
from prss.state.delivery_log import recent_deliveries
from prss.state.scheduler_heartbeat import last_heartbeat, scheduler_status
from prss.state.digest_queue import waiting_counts

LOG_ROWS = 40


def dashboard_snapshot(with_sources=True, deliveries_after=0):
    now = time.time()
    with db() as conn:
        return {
            "now": now,
            "feeds": feed_states(conn),
            "sources": source_states(conn) if with_sources else {},
            "deliveries": recent_deliveries(conn, LOG_ROWS, deliveries_after),
            "scheduler": scheduler_status(last_heartbeat(conn), now),
            "waiting": waiting_counts(conn),
        }


def current_scheduler_status():
    with db() as conn:
        return scheduler_status(last_heartbeat(conn), time.time())
