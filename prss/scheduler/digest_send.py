# Check step 5b: send the digest when it is due, when Send digest now was
# pressed, or while a long digest is still catching up. A feed that was
# switched from digest back to instant posting sends what was still waiting.

import time

from prss.storage.db_connect import db
from prss.state.feed_issues import feed_state_row
from prss.state.digest_queue import waiting_counts
from prss.config.digest_settings import is_digest
from prss.config.digest_schedule import next_digest_time, latest_slot
from prss.destinations.destination_types import display_label
from prss.scheduler.digest_to_destination import send_destination_digest
from prss.scheduler.scheduler_log import log


def _waiting_status(waiting):
    return f"{waiting} article{'s' if waiting != 1 else ''} waiting for the next digest"


def send_digest_if_due(feed, now):
    """Returns (state fields, delivery_failed)."""
    with db() as conn:
        st = feed_state_row(conn, feed["id"])
        waiting = waiting_counts(conn).get(feed["id"], 0)
    digest = is_digest(feed)
    if not digest and not waiting:
        return {}, None
    last = st.get("last_digest")
    if digest and not last:
        return {"last_digest": now}, None          # the first window starts now
    nxt = next_digest_time(feed, last) if digest else now
    due = nxt is not None and nxt <= now
    if not (due or st.get("digest_force") or st.get("digest_continue")):
        return ({"last_post_status": _waiting_status(waiting), "last_post_ok": 1} if waiting else {}), None

    fields = {"digest_force": 0, "digest_continue": 0}
    if due and digest:
        fields["last_digest"] = latest_slot(feed, last, now)
    articles = parts = 0
    failures, more = [], False
    for hook in feed["webhooks"]:
        a, p, fail, left = send_destination_digest(feed, hook)
        articles, parts, more = articles + a, parts + p, more or left
        if fail:
            failures.append(f"{display_label(hook)}: {fail}")
    # Carry on at the next check only after a clean round. After a failure
    # the unsent articles stay queued for the next digest time, instead of
    # retrying a broken destination every few seconds.
    fields["digest_continue"] = 1 if more and not failures else 0
    if failures:
        fields.update(last_post_status=failures[0], last_post_ok=0, last_post_time=time.time())
        return fields, True
    if articles:
        log(f"[{feed['name']}] digest sent: {articles} article(s) in {parts} message(s)")
        status = f"Sent a digest of {articles} article{'s' if articles != 1 else ''}"
        if parts > 1:
            status += f" in {parts} messages"
        if more:
            status += "; more parts follow"
        fields.update(last_post_status=status, last_post_ok=1, last_post_time=time.time())
        return fields, False
    if due:
        fields.update(last_post_status="Digest due, nothing new to send", last_post_ok=1)
    return fields, None
