# Check step 5: post to every destination of the feed, or queue for its
# digest, and sum up the result.

import time

from prss.config.digest_settings import is_digest
from prss.destinations.destination_types import display_label
from prss.scheduler.deliver_to_destination import deliver_to_destination
from prss.scheduler.queue_to_destination import queue_to_destination
from prss.scheduler.stop_flag import STOP
from prss.scheduler.scheduler_log import log


def deliver_feed(feed, articles, seeded, skip_ids, complete):
    """Returns (state fields, delivery_failed). delivery_failed is None when
    nothing was sent, so it says nothing about the destinations.
    `complete` is False when a source failed."""
    if not feed["webhooks"]:
        return {"last_post_status": "No destinations configured", "last_post_ok": 0,
                "last_post_time": time.time()}, None
    digest = is_digest(feed)
    handle = queue_to_destination if digest else deliver_to_destination
    total, failures, seeded_any, waiting = 0, [], False, False
    for hook in feed["webhooks"]:
        if STOP.is_set():
            break
        count, fail, outcome = handle(feed, hook, articles, seeded, skip_ids, complete)
        total += count
        seeded_any = seeded_any or outcome == "seeded"
        waiting = waiting or outcome == "waiting"
        if fail:
            failures.append(f"{display_label(hook)}: {fail}")
    if total:
        log(f"[{feed['name']}] {'queued' if digest else 'posted'} {total}")
    if failures:
        extra = f" (+{len(failures) - 1} more)" if len(failures) > 1 else ""
        return {"last_post_status": failures[0] + extra, "last_post_ok": 0, "last_post_time": time.time()}, True
    if total and digest:
        return {}, None                 # the digest step reports what is waiting
    if total:
        return {"last_post_status": f"Posted {total} article{'s' if total != 1 else ''}",
                "last_post_ok": 1, "last_post_time": time.time()}, False
    if seeded_any:
        return {"last_post_status": "New destination ready; existing articles marked as seen",
                "last_post_ok": 1, "last_post_time": time.time()}, None
    if waiting:
        return {"last_post_status": "New destination waits until every source loads",
                "last_post_ok": None, "last_post_time": time.time()}, None
    return {}, None
