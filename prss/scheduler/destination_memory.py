# What a destination has already seen, shared by posting and by queueing
# for a digest: seeding a new destination, and picking out the new articles.

from prss.storage.db_connect import transaction
from prss.state.sent_memory import mark_sent, known_ids, mark_seeded
from prss.state.delivery_log import log_delivery
from prss.scheduler.scheduler_log import log

RECENT_WINDOW = 24 * 3600         # dated articles older than this are never posted


def seed_destination(conn, feed, key, label, articles, now):
    """First time this feed goes to this destination: remember every article
    currently in the feed without sending any of them."""
    with transaction(conn):
        mark_sent(conn, key, [k for a in articles for k in a.keys], now)
        mark_seeded(conn, feed["id"], key, now)
    log(f"[{feed['name']}] seeded {len(articles)} article(s) for {label}")


def fresh_articles(conn, feed, key, label, articles, skip_ids, now, cap):
    """Refresh the memory and return the articles to send, oldest first.
    `skip_ids` are remembered as seen and never sent (new sources, keyword
    filters). Beyond `cap` the oldest are skipped and logged, which guards
    against a feed that suddenly changes every article's id."""
    known = known_ids(conn, key, [k for a in articles for k in a.keys])
    old = [a for a in articles if not known.isdisjoint(a.keys)]
    new = [a for a in articles if known.isdisjoint(a.keys)]
    with transaction(conn):
        # Refresh "last seen" and record every key of a known article, so it
        # is still recognized if the feed later changes one of them.
        mark_sent(conn, key, [k for a in old for k in a.keys], now)
        mark_sent(conn, key, [k for a in new if a.aid in skip_ids for k in a.keys], now)
    cutoff = now - RECENT_WINDOW
    # Undated entries are eligible; the seeded memory keeps them from repeating.
    fresh = sorted((a for a in new if a.aid not in skip_ids
                    and (a.published is None or a.published >= cutoff)),
                   key=lambda a: a.published or 0)
    if len(fresh) > cap:
        skipped, fresh = fresh[:-cap], fresh[-cap:]
        with transaction(conn):
            mark_sent(conn, key, [k for a in skipped for k in a.keys], now)
            log_delivery(conn, feed, label, f"{len(skipped)} older article(s) not posted", None,
                         f"Skipped: more than {cap} new articles in one check", False)
    return fresh
