# What the dashboard shows about each feed. The HTML page and the live JSON
# updates both use feed_view(), so they can never disagree.

from prss.http_url import host_of
from prss.config.feed_lookup import feed_urls
from prss.destinations.destination_types import type_name
from prss.destinations.destination_describe import describe_destination
from prss.web.time_format import human_interval


def _status(feed, st):
    if not feed["active"]:
        return "paused", "Paused"
    if st.get("checking_since"):
        return "checking", "Checking"
    if st.get("force_requested"):
        return "queued", "Queued"
    if not st.get("last_checked"):
        return "pending", "Waiting for first check"
    if st.get("error"):
        return "error", st["error"]
    if st.get("redirected_to"):
        return "redirected", f"Moved ({st.get('redirect_code') or 'redirect'})"
    return "ok", "Healthy"


def feed_view(feed, st):
    st = st or {}
    status, label = _status(feed, st)
    delivery_failing = st.get("last_post_ok") == 0 and bool(st.get("last_post_status"))
    last_checked = st.get("last_checked")
    return {
        "id": feed["id"],
        "active": feed["active"],
        "status": status,
        "label": label,
        "attention": status in ("error", "redirected") or (feed["active"] and delivery_failing),
        "failures": st.get("failures") or 0,
        "error": st.get("error"),
        "redirected_to": st.get("redirected_to"),
        "last_checked": last_checked,
        "next_check": (last_checked + feed["update_interval"]) if (feed["active"] and last_checked) else None,
        "last_success": st.get("last_success"),
        "last_post_status": st.get("last_post_status"),
        "last_post_time": st.get("last_post_time"),
        "last_post_ok": st.get("last_post_ok"),
        "delivery_failing": delivery_failing,
    }


def feed_row(feed, st, source_rows):
    """feed_view plus what only the full page needs."""
    v = feed_view(feed, st)
    urls = feed_urls(feed)
    sources = []
    for u in urls:
        s = source_rows.get(u) or {}
        sources.append({"url": u, "error": s.get("error"), "failures": s.get("failures") or 0,
                        "redirected_to": s.get("redirected_to"), "last_success": s.get("last_success"),
                        "checked": bool(s.get("last_checked"))})
    v.update(sources=sources, search_urls=" ".join(urls).lower(),
             name=feed["name"], url=feed["url"], host=host_of(feed["url"]),
             interval=feed["update_interval"], interval_text=human_interval(feed["update_interval"]),
             cookies=bool(feed.get("cookies")),
             hooks=[{"label": h["label"], "type": type_name(h), "masked": describe_destination(h)}
                    for h in feed["webhooks"]])
    return v


def feed_counts(rows):
    return {
        "all": len(rows),
        "ok": sum(1 for f in rows if f["active"] and not f["attention"]),
        "attention": sum(1 for f in rows if f["attention"]),
        "paused": sum(1 for f in rows if not f["active"]),
    }
