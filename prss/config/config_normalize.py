# Bring config.json from any earlier version to the current shape.
#
# Runs on every load and is idempotent. Missing ids are derived from the feed
# address and position, so a normalization that was never written back still
# gives the same ids on the next load.

import json
import uuid

from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_key import destination_key
from prss.config.alert_settings import normalize_feed_alerts, normalize_alerts_section
from prss.config.digest_settings import normalize_feed_digest
from prss.config.filter_settings import normalize_feed_filters

# 2: normalized ids and webhooks.  3: destination types (Discord, Slack,
# Matrix, ...), per-feed cookies and User-Agent.  4: extra source addresses
# per feed ("extra_urls").  5: alerts (ALERTS section, alert_enabled and
# alert_after per feed), digests, keyword filters, message templates.
CONFIG_VERSION = 5
MAX_SOURCES = 20

MIN_INTERVAL = 30
MAX_INTERVAL = 86400 * 30
DEFAULT_INTERVAL = 300


def _as_bool(value, default=True):
    if isinstance(value, bool):
        return value
    if value is None:
        return default
    if isinstance(value, (int, float)):
        return bool(value)
    return str(value).strip().lower() not in ("false", "0", "no", "off", "")


def _as_interval(value):
    try:
        v = int(float(value))
    except (TypeError, ValueError, OverflowError):     # OverflowError: Infinity
        return DEFAULT_INTERVAL
    return max(MIN_INTERVAL, min(MAX_INTERVAL, v))


def _legacy_webhooks(feed):
    """Destinations from every shape a feed has carried over the versions:
    "webhooks" (dicts or plain URLs), "webhook_urls" and "webhook_url"."""
    out = []
    hooks = feed.get("webhooks")
    if isinstance(hooks, list):
        for h in hooks:
            if isinstance(h, dict):
                out.append(dict(h))
            elif isinstance(h, str):
                out.append({"url": h, "label": ""})
    urls = feed.get("webhook_urls")
    if isinstance(urls, list):
        out.extend({"url": u, "label": ""} for u in urls if isinstance(u, str))
    single = feed.get("webhook_url")
    if isinstance(single, str):
        out.append({"url": single, "label": feed.get("name") or ""})
    return out


def _feed_id(feed, url, idx, seen_ids):
    fid = str(feed.get("id") or "").strip()
    if fid and fid not in seen_ids:
        return fid
    fid = str(uuid.uuid5(uuid.NAMESPACE_URL, f"{url}#{idx}"))
    n = 0
    while fid in seen_ids:
        n += 1
        fid = str(uuid.uuid5(uuid.NAMESPACE_URL, f"{url}#{idx}#{n}"))
    return fid


def _destinations(feed):
    hooks, seen = [], set()
    for raw in _legacy_webhooks(feed):
        d = normalize_destination(raw)
        if d is None:
            continue
        k = destination_key(d)
        if k not in seen:
            seen.add(k)
            hooks.append(d)
    return hooks


def _extra_urls(feed, url):
    """Additional source addresses. "url" stays the first source, so a feed
    with one source looks exactly as it did before, and an older version
    reading the file still fetches the first source."""
    raw = feed.get("extra_urls")
    if isinstance(raw, str):
        raw = [raw]
    extra, seen = [], {url}
    for u in raw if isinstance(raw, list) else []:
        u = str(u or "").strip()
        if u and u not in seen and u.startswith(("http://", "https://")):
            seen.add(u)
            extra.append(u)
    return extra[:MAX_SOURCES - 1]


def normalize_config(data):
    """Return (config, changed)."""
    original = json.dumps(data, sort_keys=True, default=str)
    if not isinstance(data, dict):
        data = {}
    feeds_in = data.get("FEEDS")
    if not isinstance(feeds_in, list):
        feeds_in = []

    alerts = normalize_alerts_section(data.get("ALERTS"))
    seen_ids, feeds = set(), []
    for idx, feed in enumerate(feeds_in):
        if not isinstance(feed, dict):
            continue
        url = str(feed.get("url") or "").strip()
        if not url:
            continue
        f = dict(feed)
        f["id"] = _feed_id(feed, url, idx, seen_ids)
        seen_ids.add(f["id"])
        f["url"] = url
        f["name"] = str(f.get("name") or "").strip() or url
        f["update_interval"] = _as_interval(f.get("update_interval"))
        f["active"] = _as_bool(f.get("active"), True)
        f["webhooks"] = _destinations(feed)
        f.pop("webhook_urls", None)
        f.pop("webhook_url", None)
        extra = _extra_urls(f, url)
        if extra:
            f["extra_urls"] = extra
        else:
            f.pop("extra_urls", None)
        # Optional fetch settings, stored only when set.
        for opt in ("cookies", "user_agent"):
            v = f.get(opt)
            v = str(v).strip() if isinstance(v, (str, int, float)) else ""
            if v:
                f[opt] = v
            else:
                f.pop(opt, None)
        normalize_feed_alerts(f, alerts["default_after"], _as_bool)
        normalize_feed_digest(f)
        normalize_feed_filters(f)
        feeds.append(f)

    out = dict(data)
    out["FEEDS"] = feeds
    out["ALERTS"] = alerts
    out["version"] = CONFIG_VERSION
    changed = json.dumps(out, sort_keys=True, default=str) != original
    return out, changed
