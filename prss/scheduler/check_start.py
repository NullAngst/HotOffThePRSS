# Check step 1: mark the feed as being checked and read what the check needs
# to know about it.

import time

from prss.storage.db_connect import db
from prss.state.feed_state import update_feed_state
from prss.state.source_state import source_states
from prss.state.sent_memory import seeded_keys
from prss.destinations.destination_key import destination_key


def start_check(feed):
    """Returns (seeded, source_rows, all_seeded). all_seeded is True when
    every destination of the feed has already been seeded."""
    with db() as conn:
        update_feed_state(conn, feed["id"], checking_since=time.time(), force_requested=None)
        seeded = seeded_keys(conn, feed["id"])
        source_rows = source_states(conn, feed["id"])
    keys = [destination_key(h) for h in feed["webhooks"]]
    return seeded, source_rows, bool(keys) and all(k in seeded for k in keys)
