# Drops state for feeds, sources and destinations that no longer exist, and
# trims the logs. The scheduler runs this every few minutes.

import time

from prss.storage.db_connect import transaction
from prss.config.feed_lookup import feed_urls
from prss.destinations.destination_key import destination_key
from prss.state.delivery_log import trim_deliveries
from prss.state.login_throttle import forget_old_failures
from prss.state.alert_log import trim_alerts
from prss.state.digest_queue import drop_orphans

# Sent-article memory is pruned by "last time the article was in the feed",
# not by when it was sent. Anything still in a feed is never pruned, which is
# what stops undated or long-lived items from being posted again.
SENT_RETENTION_SECONDS = 30 * 86400
# Grace period before the memory of a destination removed from every feed is
# dropped. Covers an accidental delete followed by a re-add or restore.
ORPHAN_GRACE_SECONDS = 86400


def prune_state(conn, cfg):
    now = time.time()
    feed_ids = {f["id"] for f in cfg["FEEDS"]}
    pairs = {(f["id"], destination_key(h)) for f in cfg["FEEDS"] for h in f["webhooks"]}
    sources = {(f["id"], u) for f in cfg["FEEDS"] for u in feed_urls(f)}
    live_hooks = {k for _, k in pairs}
    with transaction(conn):
        for r in conn.execute("SELECT feed_id FROM feed_state").fetchall():
            if r["feed_id"] not in feed_ids:
                conn.execute("DELETE FROM feed_state WHERE feed_id = ?", (r["feed_id"],))
        for r in conn.execute("SELECT feed_id, url FROM source_state").fetchall():
            if (r["feed_id"], r["url"]) not in sources:
                conn.execute("DELETE FROM source_state WHERE feed_id = ? AND url = ?", (r["feed_id"], r["url"]))
        for r in conn.execute("SELECT feed_id, webhook FROM seeded").fetchall():
            if (r["feed_id"], r["webhook"]) not in pairs:
                conn.execute("DELETE FROM seeded WHERE feed_id = ? AND webhook = ?", (r["feed_id"], r["webhook"]))
        conn.execute("DELETE FROM sent WHERE last_seen < ?", (now - SENT_RETENTION_SECONDS,))
        for r in conn.execute("SELECT DISTINCT webhook FROM sent").fetchall():
            if r["webhook"] not in live_hooks:
                conn.execute("DELETE FROM sent WHERE webhook = ? AND last_seen < ?",
                             (r["webhook"], now - ORPHAN_GRACE_SECONDS))
        drop_orphans(conn, pairs)
        trim_deliveries(conn)
        trim_alerts(conn)
        forget_old_failures(conn, now)
