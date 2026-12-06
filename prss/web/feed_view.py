# What the dashboard shows about each feed. The HTML page and the live JSON
# updates both use feed_view(), so they can never disagree.

from prss.http_url import host_of
from prss.config.feed_lookup import feed_urls
from prss.destinations.destination_types import type_name
from prss.destinations.destination_describe import describe_destination
from prss.config.digest_settings import is_digest
from prss.config.digest_schedule import next_digest_time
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


def feed_view(feed, st, waiting=0):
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
        "digest": is_digest(feed),
        "digest_waiting": waiting,
        "digest_next": next_digest_time(feed, st.get("last_digest")) if is_digest(feed) else None,
    }


def digest_text(feed):
    every = human_interval(feed.get("digest_every") or 86400).replace("every ", "")
    at = feed.get("digest_at")
    return f"Digest every {every}" + (f" at {at} ({feed.get('digest_tz') or 'UTC'})" if at else "")


def feed_row(feed, st, source_rows, waiting=0):
    """feed_view plus what only the full page needs."""
    v = feed_view(feed, st, waiting)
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
             cookies=bool(feed.get("cookies")), filtered=bool(feed.get("filters")),
             alert_enabled=feed.get("alert_enabled", True), alert_after=feed.get("alert_after", 86400),
             digest_text=digest_text(feed) if is_digest(feed) else None,
             hooks=[{"label": h["label"], "type": type_name(h), "masked": describe_destination(h),
                     "template": bool(h.get("template"))} for h in feed["webhooks"]])
    return v


def feed_counts(rows):
    return {
        "all": len(rows),
        "ok": sum(1 for f in rows if f["active"] and not f["attention"]),
        "attention": sum(1 for f in rows if f["attention"]),
        "paused": sum(1 for f in rows if not f["active"]),
    }
