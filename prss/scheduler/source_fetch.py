# Check step 2: download every source of the feed.

import time

from prss.config.feed_lookup import feed_urls
from prss.fetch.feed_download import fetch_feed
from prss.scheduler.stop_flag import STOP

# A source is downloaded in full (no If-None-Match / If-Modified-Since) at
# least this often. A source that only ever answers 304 would otherwise never
# refresh its articles' "last seen" time, and its memory would be pruned.
FULL_FETCH_EVERY = 6 * 3600


def fetch_sources(feed, source_rows, all_seeded):
    """Returns [(url, source_row, fetch_result)], or None if the scheduler
    is stopping. No conditional download while a destination still needs
    seeding: a 304 would leave that source's articles out of the seed and
    post them later."""
    started = time.time()
    results = []
    for url in feed_urls(feed):
        if STOP.is_set():
            return None
        sst = source_rows.get(url, {})
        conditional = all_seeded and started - (sst.get("last_parsed") or 0) < FULL_FETCH_EVERY
        res = fetch_feed(url,
                         sst.get("etag") if conditional else None,
                         sst.get("modified") if conditional else None,
                         cookies=feed.get("cookies"), user_agent=feed.get("user_agent"))
        results.append((url, sst, res))
    return results
