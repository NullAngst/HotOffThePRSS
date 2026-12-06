# Posting a feed's new articles to one destination.
#
# Every article is recorded as sent *before* it is posted. A clean failure
# removes the record again so the next check retries it. Anything that goes
# wrong after the post (a crash, a full disk, a locked database) can then
# only lose a post, never repeat it on every check.

import os
import time

from prss.storage.db_connect import db, transaction
from prss.state.sent_memory import mark_sent, unmark_sent, known_ids, mark_seeded
from prss.state.delivery_log import log_delivery
from prss.destinations.destination_key import destination_key
from prss.destinations.destination_types import IDEMPOTENT, display_label
from prss.destinations.send_article import send_article
from prss.articles.article_build import build_article
from prss.articles.entry_identity import short_hash
from prss.scheduler.hook_locks import hook_lock
from prss.scheduler.stop_flag import STOP
from prss.scheduler.scheduler_log import log

RECENT_WINDOW = 24 * 3600         # dated articles older than this are never posted
MAX_POSTS_PER_CHECK = max(1, int(os.environ.get("PRSS_MAX_POSTS_PER_CHECK", "20")))
POST_DELAY = 0.4


def _seed(conn, feed, key, label, articles, now):
    """First time this feed goes to this destination: remember every article
    currently in the feed without posting any of them."""
    with transaction(conn):
        mark_sent(conn, key, [k for a in articles for k in a.keys], now)
        mark_seeded(conn, feed["id"], key, now)
    log(f"[{feed['name']}] seeded {len(articles)} article(s) for {label}")


def _fresh_articles(conn, feed, key, label, articles, seed_only, now):
    """Refresh the memory and return the articles to post, oldest first."""
    known = known_ids(conn, key, [k for a in articles for k in a.keys])
    old = [a for a in articles if not known.isdisjoint(a.keys)]
    new = [a for a in articles if known.isdisjoint(a.keys)]
    with transaction(conn):
        # Refresh "last seen" and record every key of a known article, so it
        # is still recognized if the feed later changes one of them.
        mark_sent(conn, key, [k for a in old for k in a.keys], now)
        mark_sent(conn, key, [k for a in new if a.aid in seed_only for k in a.keys], now)
    cutoff = now - RECENT_WINDOW
    # Undated entries are eligible; the seeded memory keeps them from repeating.
    fresh = sorted((a for a in new if a.aid not in seed_only
                    and (a.published is None or a.published >= cutoff)),
                   key=lambda a: a.published or 0)
    if len(fresh) > MAX_POSTS_PER_CHECK:
        skipped, fresh = fresh[:-MAX_POSTS_PER_CHECK], fresh[-MAX_POSTS_PER_CHECK:]
        with transaction(conn):
            mark_sent(conn, key, [k for a in skipped for k in a.keys], now)
            log_delivery(conn, feed, label, f"{len(skipped)} older article(s) not posted", None,
                         f"Skipped: more than {MAX_POSTS_PER_CHECK} new articles in one check", False)
    return fresh


def deliver_to_destination(feed, hook, articles, seeded, seed_only=frozenset(), can_seed=True):
    """Returns (posted, failure_message, outcome); outcome is "seeded",
    "waiting" or None.

    `seed_only` holds ids from sources that loaded for the first time (or the
    first time in a long while) in this check: they are remembered as seen
    and never posted, so adding a source does not post its backlog."""
    key = destination_key(hook)
    label = display_label(hook)
    now = time.time()
    with hook_lock(key), db() as conn:
        if key not in seeded:
            if not can_seed:
                # A source failed this round. Seeding now would leave its
                # articles out of the memory and post them once it recovers.
                return 0, None, "waiting"
            _seed(conn, feed, key, label, articles, now)
            return 0, None, "seeded"

        posted = 0
        for i, a in enumerate(_fresh_articles(conn, feed, key, label, articles, seed_only, now)):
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
