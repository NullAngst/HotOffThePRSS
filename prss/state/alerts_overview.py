# What the Alerts page shows about current problems.

import time

from prss.storage.db_connect import db
from prss.state.feed_state import feed_states
from prss.state.feed_issues import issue_since
from prss.state.alert_log import recent_alerts, active_alert_count


def alerts_overview(cfg):
    now = time.time()
    with db() as conn:
        states = feed_states(conn)
        history = recent_alerts(conn, 100)
    problems = []
    for f in cfg["FEEDS"]:
        st = states.get(f["id"], {})
        since = issue_since(st)
        if not since:
            continue
        raised = st.get("alert_sent_at")
        problems.append({
            "id": f["id"], "name": f["name"], "active": f["active"],
            "since": since, "error": st.get("error") if st.get("error_since") else None,
            "delivery": st.get("last_post_status") if st.get("delivery_error_since") else None,
            "alert_enabled": f.get("alert_enabled", True),
            "raised": raised if raised and raised >= since else None,
            "alert_at": since + f.get("alert_after", 86400),
        })
    problems.sort(key=lambda p: p["since"])
    return {"now": now, "problems": problems, "history": history}


def current_alert_count():
    with db() as conn:
        return active_alert_count(conn)
