# Checking one feed end to end. This file owns the order of the steps; each
# step lives in its own file.
#
#   1.  check_start            mark it as checking, read its state
#   2.  source_fetch           download every source
#   3.  source_results         record each source, sum up for the feed
#   4.  seed_plan              which articles only go into the memory
#   4b. article_filter_step    which articles the keyword filters leave out
#   5.  feed_delivery          post to every destination, or queue for the digest
#   5b. digest_send            send the digest when it is due
#   6.  check_finish           save the result and when problems started
#   7.  alert_check            raise or clear an alert

import time

from prss.articles.article_collect import collect_articles
from prss.scheduler.check_start import start_check
from prss.scheduler.source_fetch import fetch_sources
from prss.scheduler.source_results import record_source_results
from prss.scheduler.seed_plan import seed_only_ids
from prss.scheduler.article_filter_step import filter_skip_ids
from prss.scheduler.feed_delivery import deliver_feed
from prss.scheduler.digest_send import send_digest_if_due
from prss.scheduler.check_finish import finish_check
from prss.scheduler.alert_check import check_alerts


def _combine(a, b):
    """Two delivery results: a failure wins, then a success, then unknown."""
    if a or b:
        return True
    if a is False or b is False:
        return False
    return None


def check_feed(feed, alerts=None):
    seeded, source_rows, all_seeded = start_check(feed)

    results = fetch_sources(feed, source_rows, all_seeded)
    if results is None:
        return                       # stopping; the flag is cleared at shutdown

    now = time.time()
    state = record_source_results(feed, results, now)
    delivery_failed = None

    # Sources that answered 304 have nothing to parse.
    parsed = [(u, sst, r) for u, sst, r in results if not r["error"] and r["parsed"] is not None]
    if parsed:
        articles, ids_by_source = collect_articles(parsed)
        skip = seed_only_ids(feed, parsed, ids_by_source, all_seeded, now) | filter_skip_ids(feed, articles)
        complete = len(parsed) == len(results)
        fields, delivery_failed = deliver_feed(feed, articles, seeded, skip, complete)
        state.update(fields)

    fields, digest_failed = send_digest_if_due(feed, now)
    state.update(fields)
    delivery_failed = _combine(delivery_failed, digest_failed)

    finish_check(feed["id"], state, [u for u, _s, _r in parsed], now, delivery_failed)
    check_alerts(feed, now, alerts)
