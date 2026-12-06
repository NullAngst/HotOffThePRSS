# Switching a source to the address it permanently redirects to.

from prss.storage.db_connect import db, transaction
from prss.config.config_store import load_config, edit_config
from prss.config.feed_lookup import find_feed, feed_urls
from prss.state.feed_state import update_feed_state
from prss.state.source_state import redirect_target


class NoRedirect(Exception):
    pass


def adopt_redirect(feed_id, old_url=None):
    """Returns the new address. `old_url` names the source; without it (pages
    from older versions) the first source is meant. Raises LookupError if the
    feed is gone and NoRedirect if there is nothing to switch to."""
    feed = find_feed(load_config(strict=True), feed_id)
    if feed is None:
        raise LookupError(feed_id)
    old_url = old_url or feed["url"]
    with db() as conn:
        new_url = redirect_target(conn, feed_id, old_url)
    if not new_url or old_url not in feed_urls(feed):
        raise NoRedirect(old_url)
    with edit_config() as cfg:
        target = find_feed(cfg, feed_id)
        if target is None:
            raise LookupError(feed_id)
        urls = [new_url if u == old_url else u for u in feed_urls(target)]
        urls = list(dict.fromkeys(urls))           # the new address may already be a source
        target["url"], target["extra_urls"] = urls[0], urls[1:]
    with db() as conn, transaction(conn):
        # Same articles at a new address: move the source's state so it is
        # not treated as a new source, and keep the seen-article memory.
        exists = conn.execute("SELECT 1 FROM source_state WHERE feed_id = ? AND url = ?",
                              (feed_id, new_url)).fetchone()
        if exists:
            conn.execute("DELETE FROM source_state WHERE feed_id = ? AND url = ?", (feed_id, old_url))
        else:
            conn.execute("UPDATE source_state SET url = ?, redirected_to = NULL, redirect_code = NULL, "
                         "etag = NULL, modified = NULL WHERE feed_id = ? AND url = ?", (new_url, feed_id, old_url))
        update_feed_state(conn, feed_id, redirected_to=None, redirect_code=None)
    return new_url
