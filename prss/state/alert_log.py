# The Alerts page's history: every problem and recovery notice.

import time

KEEP = 500


def log_alert(conn, feed, kind, message, status, ok):
    conn.execute("INSERT INTO alerts(ts, feed_id, feed_name, kind, message, status, ok) VALUES (?,?,?,?,?,?,?)",
                 (time.time(), feed["id"], feed["name"], kind, message, status, 1 if ok else 0))


def recent_alerts(conn, limit=100):
    return [dict(r) for r in conn.execute("SELECT * FROM alerts ORDER BY id DESC LIMIT ?", (limit,))]


def trim_alerts(conn):
    conn.execute("DELETE FROM alerts WHERE id <= (SELECT MAX(id) FROM alerts) - ?", (KEEP,))


def active_alert_count(conn):
    return conn.execute("SELECT COUNT(*) FROM feed_state WHERE alert_sent_at IS NOT NULL").fetchone()[0]
