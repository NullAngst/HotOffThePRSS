# Digest feeds: putting new articles in a destination's digest queue instead
# of posting them. Queued articles are recorded as sent in the same
# transaction, so an article is queued once and only ever sent with a digest.

import time

from prss.storage.db_connect import db, transaction
from prss.state.sent_memory import mark_sent
from prss.state.digest_queue import queue_articles
from prss.destinations.destination_key import destination_key
from prss.destinations.destination_types import display_label
from prss.articles.article_build import build_article
from prss.scheduler.destination_memory import seed_destination, fresh_articles
from prss.scheduler.hook_locks import hook_lock

# Digests are for busy feeds, so far more new articles per check are normal.
MAX_QUEUE_PER_CHECK = 1000


def queue_to_destination(feed, hook, articles, seeded, skip_ids=frozenset(), can_seed=True):
    """Same return shape as deliver_to_destination: (queued, None, outcome)."""
    key = destination_key(hook)
    label = display_label(hook)
    now = time.time()
    with hook_lock(key), db() as conn:
        if key not in seeded:
            if not can_seed:
                return 0, None, "waiting"
            seed_destination(conn, feed, key, label, articles, now)
            return 0, None, "seeded"
        fresh = fresh_articles(conn, feed, key, label, articles, skip_ids, now, MAX_QUEUE_PER_CHECK)
        if not fresh:
            return 0, None, None
        items = []
        for a in fresh:
            art = build_article(feed, a.entry, a.published)
            items.append({"article_id": a.aid, "title": art["title"], "link": art["link"],
                          "published": a.published})
        with transaction(conn):
            mark_sent(conn, key, [k for a in fresh for k in a.keys], now)
            queue_articles(conn, key, feed["id"], items, now)
        return len(items), None, None
