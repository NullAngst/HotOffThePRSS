# Pausing and resuming one feed.

from prss.config.config_store import edit_config
from prss.config.feed_lookup import find_feed


def toggle_pause(feed_id):
    """Returns the feed after the change, or None if it does not exist."""
    with edit_config() as cfg:
        feed = find_feed(cfg, feed_id)
        if feed:
            feed["active"] = not feed["active"]
    return feed
