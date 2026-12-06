# Posting a feed's new articles to one destination.
#
# Every article is recorded as sent *before* it is posted. A clean failure
# removes the record again so the next check retries it. Anything that goes
# wrong after the post (a crash, a full disk, a locked database) can then
# only lose a post, never repeat it on every check.

import os
import time

from prss.storage.db_connect import db, transaction
from prss.state.sent_memory import mark_sent, unmark_sent
from prss.state.delivery_log import log_delivery
from prss.destinations.destination_key import destination_key
from prss.destinations.destination_types import IDEMPOTENT, display_label
from prss.destinations.send_article import send_article
from prss.articles.article_build import build_article
from prss.articles.entry_identity import short_hash
from prss.scheduler.destination_memory import seed_destination, fresh_articles
from prss.scheduler.hook_locks import hook_lock
from prss.scheduler.stop_flag import STOP

MAX_POSTS_PER_CHECK = max(1, int(os.environ.get("PRSS_MAX_POSTS_PER_CHECK", "20")))
POST_DELAY = 0.4


def deliver_to_destination(feed, hook, articles, seeded, skip_ids=frozenset(), can_seed=True):
    """Returns (posted, failure_message, outcome); outcome is "seeded",
    "waiting" or None."""
    key = destination_key(hook)
    label = display_label(hook)
    now = time.time()
    with hook_lock(key), db() as conn:
        if key not in seeded:
            if not can_seed:
                # A source failed this round. Seeding now would leave its
                # articles out of the memory and post them once it recovers.
                return 0, None, "waiting"
            seed_destination(conn, feed, key, label, articles, now)
            return 0, None, "seeded"

        posted = 0
        for i, a in enumerate(fresh_articles(conn, feed, key, label, articles, skip_ids, now,
                                             MAX_POSTS_PER_CHECK)):
            if STOP.is_set():
                break                              # the rest go out on the next check
            if i:
                time.sleep(POST_DELAY)
            article = build_article(feed, a.entry, a.published, uid=short_hash(f"{key}|{a.aid}"))
            with transaction(conn):
                mark_sent(conn, key, a.keys, time.time())
            res = send_article(hook, article)
            if res.ok or res.permanent:
                log_delivery(conn, feed, label, article["title"], article["link"], res.message, res.ok)
                posted += res.ok
                continue
            if res.uncertain and hook["type"] not in IDEMPOTENT:
                # The request went out but no answer came back, so the post
                # may well be up. Retrying risks a duplicate; keep it recorded.
                msg = f"{res.message}; not retried, so it can not be posted twice"
                log_delivery(conn, feed, label, article["title"], article["link"], msg, False)
                return posted, msg, None
            with transaction(conn):
                unmark_sent(conn, key, a.keys)
            log_delivery(conn, feed, label, article["title"], article["link"], res.message, False)
            return posted, res.message, None
        return posted, None, None
