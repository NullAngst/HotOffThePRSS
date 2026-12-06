# Deleting a feed. Its destinations' memory is kept for a day (see
# state_prune) in case the feed is restored.

from prss.storage.db_connect import db, transaction
from prss.config.config_store import edit_config
from prss.config.feed_lookup import find_feed


def delete_feed(feed_id):
    """Returns the deleted feed, or None if it did not exist."""
    with edit_config() as cfg:
        removed = find_feed(cfg, feed_id)
        cfg["FEEDS"] = [f for f in cfg["FEEDS"] if f["id"] != feed_id]
    if removed:
        with db() as conn, transaction(conn):
            conn.execute("DELETE FROM feed_state WHERE feed_id = ?", (feed_id,))
            conn.execute("DELETE FROM source_state WHERE feed_id = ?", (feed_id,))
            conn.execute("DELETE FROM seeded WHERE feed_id = ?", (feed_id,))
    return removed
