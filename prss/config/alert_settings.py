# Alert settings: per feed (on by default, after 24 hours of trouble) and the
# ALERTS section of config.json (where alerts go).

from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_key import destination_key

DEFAULT_ALERT_AFTER = 24 * 3600
MIN_ALERT_AFTER = 10 * 60
MAX_ALERT_AFTER = 30 * 86400


def _seconds(value, default):
    try:
        v = int(float(value))
    except (TypeError, ValueError, OverflowError):
        return default
    return max(MIN_ALERT_AFTER, min(MAX_ALERT_AFTER, v))


def normalize_feed_alerts(f, default_after, as_bool):
    """Every feed gets explicit settings, so config.json shows them. Feeds
    from before alerts existed get alerts on, after the default time."""
    f["alert_enabled"] = as_bool(f.get("alert_enabled"), True)
    f["alert_after"] = _seconds(f.get("alert_after"), default_after)


def normalize_alerts_section(raw):
    raw = raw if isinstance(raw, dict) else {}
    hooks, seen = [], set()
    for h in raw.get("destinations") if isinstance(raw.get("destinations"), list) else []:
        d = normalize_destination(h)
        if d is None:
            continue
        d.pop("template", None)                 # alerts have a fixed format
        k = destination_key(d)
        if k not in seen:
            seen.add(k)
            hooks.append(d)
    return {"destinations": hooks,
            "default_after": _seconds(raw.get("default_after"), DEFAULT_ALERT_AFTER)}
