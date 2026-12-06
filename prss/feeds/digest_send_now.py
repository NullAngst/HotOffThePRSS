# Send digest now: the scheduler sends what is waiting at its next tick.

import time

from prss.storage.db_connect import db
from prss.state.feed_state import update_feed_state


def request_digest_now(feed_id):
    with db() as conn:
        update_feed_state(conn, feed_id, digest_force=1, force_requested=time.time())
