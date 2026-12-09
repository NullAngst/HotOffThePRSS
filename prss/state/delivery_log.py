# The Recent deliveries panel: what was posted where, and what failed.

import time

KEEP = 500


def log_delivery(conn, feed, label, title, link, status, ok):
    conn.execute(
        "INSERT INTO deliveries(ts, feed_id, feed_name, webhook_label, title, link, status, ok) "
        "VALUES (?,?,?,?,?,?,?,?)",
        (time.time(), feed["id"], feed["name"], label, title, link, status, 1 if ok else 0),
    )


def recent_deliveries(conn, limit=40, after=0):
    """Newest first. `after` leaves out rows the page already shows."""
    return [dict(r) for r in conn.execute(
        "SELECT * FROM deliveries WHERE id > ? ORDER BY id DESC LIMIT ?", (after, limit))]


def trim_deliveries(conn):
    conn.execute("DELETE FROM deliveries WHERE id <= (SELECT MAX(id) FROM deliveries) - ?", (KEEP,))
