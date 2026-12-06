# Saving changes to a feed from the edit form.

from prss.storage.db_connect import db, transaction
from prss.config.config_store import edit_config
from prss.config.feed_lookup import find_feed
from prss.state.feed_state import update_feed_state


def edit_feed(feed_id, fields):
    """Returns False if the feed was deleted while it was being edited.

    New or changed source addresses need nothing here: a source's first
    successful load marks its articles as seen by itself. Different cookies
    change what every source shows (a signed-in view has threads a guest
    never saw), so the whole feed is seeded again."""
    with edit_config() as cfg:
        target = find_feed(cfg, feed_id)
        if target is None:
            return False
        reseed = (target.get("cookies") or "") != fields["cookies"]
        target.pop("extra_urls", None)
        target.update(fields)
    if reseed:
        with db() as conn, transaction(conn):
            conn.execute("DELETE FROM seeded WHERE feed_id = ?", (feed_id,))
            conn.execute("UPDATE source_state SET etag = NULL, modified = NULL WHERE feed_id = ?", (feed_id,))
            update_feed_state(conn, feed_id, redirected_to=None, redirect_code=None)
    return True
