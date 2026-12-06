# Check step 7: raise an alert when a feed's problem has lasted longer than
# its alert time, and send a recovery notice once it is fixed. One alert per
# problem, never one per check. With no alert destination configured the
# alert is still listed on the Alerts page; nothing is sent and nothing fails.

import time

from prss.storage.db_connect import db
from prss.config.config_store import load_config
from prss.state.feed_issues import feed_state_row, issue_since
from prss.state.feed_state import update_feed_state
from prss.state.alert_log import log_alert
from prss.destinations.send_article import send_article
from prss.destinations.destination_types import display_label
from prss.scheduler.scheduler_log import log
from prss.duration_text import duration_text

ALERT_FEED_NAME = "Hot Off The PRSS alerts"


def _problem(st):
    parts = []
    if st.get("error_since") and st.get("error"):
        parts.append(f"Checking the feed fails: {st['error']}")
    if st.get("delivery_error_since") and st.get("last_post_status"):
        parts.append(f"Posting fails: {st['last_post_status']}")
    return ". ".join(parts) or "The feed has a problem"


def _send(destinations, title, summary):
    """Returns (status text, all ok)."""
    if not destinations:
        return "Not sent: no alert destination is set", False
    article = {"title": title, "link": None, "summary": summary, "published": time.time(),
               "image": None, "feed_name": ALERT_FEED_NAME, "uid": None}
    results = [(display_label(d), send_article(d, article)) for d in destinations]
    ok = all(r.ok for _, r in results)
    return "; ".join(f"{name}: {r.message}" for name, r in results), ok


def check_alerts(feed, now, alerts=None):
    alerts = alerts if alerts is not None else load_config()["ALERTS"]
    with db() as conn:
        st = feed_state_row(conn, feed["id"])
    since = issue_since(st)
    raised = st.get("alert_sent_at")
    if not since:
        if raised:
            # Fixed. Only a feed that had an alert gets a recovery notice.
            title = f"Feed working again: {feed['name']}"
            summary = f"Back to normal after {duration_text(now - raised)} since the alert."
            status, ok = _send(alerts["destinations"], title, summary)
            with db() as conn:
                update_feed_state(conn, feed["id"], alert_sent_at=None)
                log_alert(conn, feed, "recovered", summary, status, ok)
            log(f"[{feed['name']}] recovered; {status}")
        return
    if raised and raised >= since:
        return                                     # already alerted for this problem
    if not feed.get("alert_enabled", True) or now - since < feed.get("alert_after", 86400):
        return
    title = f"Feed problem: {feed['name']}"
    summary = f"{_problem(st)}. Going on for {duration_text(now - since)}."
    status, ok = _send(alerts["destinations"], title, summary)
    with db() as conn:
        update_feed_state(conn, feed["id"], alert_sent_at=now)
        log_alert(conn, feed, "problem", summary, status, ok)
    log(f"[{feed['name']}] alert raised; {status}")
