# Check step 5: post to every destination of the feed and sum up the result.

import time

from prss.destinations.destination_types import display_label
from prss.scheduler.deliver_to_destination import deliver_to_destination
from prss.scheduler.stop_flag import STOP
from prss.scheduler.scheduler_log import log


def deliver_feed(feed, articles, seeded, seed_only, complete):
    """Returns the last_post_* fields for the feed's state, or {} when there
    is nothing new to report. `complete` is False when a source failed."""
    if not feed["webhooks"]:
        return {"last_post_status": "No destinations configured", "last_post_ok": 0,
                "last_post_time": time.time()}
    total, failures, seeded_any, waiting = 0, [], False, False
    for hook in feed["webhooks"]:
        if STOP.is_set():
            break
        posted, fail, outcome = deliver_to_destination(feed, hook, articles, seeded, seed_only, complete)
        total += posted
        seeded_any = seeded_any or outcome == "seeded"
        waiting = waiting or outcome == "waiting"
        if fail:
            failures.append(f"{display_label(hook)}: {fail}")
    if total:
        log(f"[{feed['name']}] posted {total}")
    if failures:
        extra = f" (+{len(failures) - 1} more)" if len(failures) > 1 else ""
        return {"last_post_status": failures[0] + extra, "last_post_ok": 0, "last_post_time": time.time()}
    if total:
        return {"last_post_status": f"Posted {total} article{'s' if total != 1 else ''}",
                "last_post_ok": 1, "last_post_time": time.time()}
    if seeded_any:
        return {"last_post_status": "New destination ready; existing articles marked as seen",
                "last_post_ok": 1, "last_post_time": time.time()}
    if waiting:
        return {"last_post_status": "New destination waits until every source loads",
                "last_post_ok": None, "last_post_time": time.time()}
    return {}
