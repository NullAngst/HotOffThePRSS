# Per-feed health and delivery status shown on the dashboard.

import time

from prss.storage.db_connect import db


def feed_states(conn):
    return {r["feed_id"]: dict(r) for r in conn.execute("SELECT * FROM feed_state")}


def update_feed_state(conn, feed_id, **fields):
    """Upsert. Field names come from code, never from a request."""
    if not fields:
        return
    cols = ", ".join(fields)
    marks = ", ".join("?" for _ in fields)
    updates = ", ".join(f"{c} = excluded.{c}" for c in fields)
    conn.execute(
        f"INSERT INTO feed_state(feed_id, {cols}) VALUES (?, {marks}) "
        f"ON CONFLICT(feed_id) DO UPDATE SET {updates}",
        (feed_id, *fields.values()),
    )


def request_force_check(feed_id):
    """The scheduler picks this up on its next tick."""
    with db() as conn:
        update_feed_state(conn, feed_id, force_requested=time.time())


def clear_checking_flags(conn):
    """No check is running when the scheduler starts or stops."""
    conn.execute("UPDATE feed_state SET checking_since = NULL")
