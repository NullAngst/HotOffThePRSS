# Check step 6: save the result.

from prss.storage.db_connect import db
from prss.state.feed_state import update_feed_state
from prss.state.source_state import update_source_state
from prss.state.feed_issues import track_issues


def finish_check(feed_id, state, parsed_urls, now, delivery_failed):
    """Recorded last: a source only counts as read once its articles are in
    the memory of every destination that was ready for them."""
    with db() as conn:
        for url in parsed_urls:
            update_source_state(conn, feed_id, url, last_parsed=now)
        update_feed_state(conn, feed_id, **state)
        track_issues(conn, feed_id, now, bool(state.get("error")), delivery_failed)
