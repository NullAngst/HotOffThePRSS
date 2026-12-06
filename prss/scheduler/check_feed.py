# Checking one feed end to end. This file owns the order of the steps; each
# step lives in its own file.
#
#   1. check_start            mark it as checking, read its state
#   2. source_fetch           download every source
#   3. source_results         record each source, sum up for the feed
#   4. seed_plan              which articles only go into the memory
#   5. feed_delivery          post to every destination
#   6. check_finish           save the result

import time

from prss.articles.article_collect import collect_articles
from prss.scheduler.check_start import start_check
from prss.scheduler.source_fetch import fetch_sources
from prss.scheduler.source_results import record_source_results
from prss.scheduler.seed_plan import seed_only_ids
from prss.scheduler.feed_delivery import deliver_feed
from prss.scheduler.check_finish import finish_check


def check_feed(feed):
    seeded, source_rows, all_seeded = start_check(feed)

    results = fetch_sources(feed, source_rows, all_seeded)
    if results is None:
        return                       # stopping; the flag is cleared at shutdown

    now = time.time()
    state = record_source_results(feed, results, now)

    # Sources that answered 304 have nothing to parse.
    parsed = [(u, sst, r) for u, sst, r in results if not r["error"] and r["parsed"] is not None]
    if parsed:
        articles, ids_by_source = collect_articles(parsed)
        seed_only = seed_only_ids(feed, parsed, ids_by_source, all_seeded, now)
        complete = len(parsed) == len(results)
        state.update(deliver_feed(feed, articles, seeded, seed_only, complete))

    finish_check(feed["id"], state, [u for u, _s, _r in parsed], now)
