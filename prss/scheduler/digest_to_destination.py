# Sending one destination's waiting articles as a digest: a list of
# headlines, split into as many messages as the service's length limit
# needs. Each part's articles leave the queue as soon as that part is sent,
# so a failure halfway only resends what was not sent.

import time

from prss.storage.db_connect import db, transaction
from prss.state.digest_queue import queued_items, remove_items
from prss.state.delivery_log import log_delivery
from prss.destinations.destination_key import destination_key
from prss.destinations.destination_types import IDEMPOTENT, display_label
from prss.destinations.send_article import digest_format, send_digest_part
from prss.destinations.digest_parts import split_lines, digest_header
from prss.articles.entry_identity import short_hash
from prss.articles.text_clean import clean_text
from prss.articles.article_build import FEED_NAME_MAX
from prss.scheduler.hook_locks import hook_lock
from prss.scheduler.stop_flag import STOP

# Parts sent per round. A digest longer than this carries on at the next
# check, minutes later, until it has caught up.
MAX_PARTS_PER_ROUND = 25
PART_DELAY = 1.0


def _parts(hook, items):
    line_for, budget = digest_format(hook)
    lines = [line_for(i) for i in items]
    groups, start = [], 0
    for chunk in split_lines(lines, budget):
        groups.append((items[start:start + len(chunk)], chunk))
        start += len(chunk)
    return groups


def send_destination_digest(feed, hook):
    """Returns (articles_sent, parts_sent, failure_message, more_waiting)."""
    key = destination_key(hook)
    label = display_label(hook)
    feed_name = clean_text(feed["name"], FEED_NAME_MAX) or "RSS"
    with hook_lock(key), db() as conn:
        items = queued_items(conn, key, feed["id"])
        if not items:
            return 0, 0, None, False
        groups = _parts(hook, items)
        total = len(items)
        sent_articles = sent_parts = 0
        for n, (part_items, lines) in enumerate(groups[:MAX_PARTS_PER_ROUND], start=1):
            if STOP.is_set():
                return sent_articles, sent_parts, None, True
            if n > 1:
                time.sleep(PART_DELAY)
            ids = [i["article_id"] for i in part_items]
            digest = {"header": digest_header(feed_name, total, n, len(groups)), "lines": lines,
                      "items": part_items, "feed_name": feed_name, "part": n, "parts": len(groups),
                      "uid": short_hash(f"{key}|digest|{'|'.join(ids)}")}
            res = send_digest_part(hook, digest)
            title = f"Digest: {len(part_items)} article{'s' if len(part_items) != 1 else ''}" + (
                f" (part {n} of {len(groups)})" if len(groups) > 1 else "")
            uncertain = res.uncertain and hook["type"] not in IDEMPOTENT
            if res.ok or res.permanent or uncertain:
                # Sent, refused for good, or maybe sent: either way it must
                # not be sent again.
                with transaction(conn):
                    remove_items(conn, key, feed["id"], ids)
                msg = res.message if not uncertain else f"{res.message}; not retried, so it can not be posted twice"
                log_delivery(conn, feed, label, title, None, msg, res.ok)
                if res.ok:
                    sent_articles += len(part_items)
                    sent_parts += 1
                    continue
                return sent_articles, sent_parts, msg, len(groups) > n
            log_delivery(conn, feed, label, title, None, res.message, False)
            return sent_articles, sent_parts, res.message, True
        return sent_articles, sent_parts, None, len(groups) > MAX_PARTS_PER_ROUND
