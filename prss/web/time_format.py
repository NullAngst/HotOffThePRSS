# How times and intervals are written on the pages.

import time

from prss.duration_text import duration_text

INTERVAL_UNITS = {"seconds": 1, "minutes": 60, "hours": 3600}


def ago(ts, future=False):
    if not ts:
        return "never"
    d = (ts - time.time()) if future else (time.time() - ts)
    if d < 0:
        return "due now" if future else "just now"
    for size, unit in ((86400, "d"), (3600, "h"), (60, "m")):
        if d >= size:
            n = f"{int(d // size)}{unit}"
            return f"in {n}" if future else f"{n} ago"
    return "in under a minute" if future else "just now"


def iso(ts):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(ts)) if ts else ""


def human_interval(seconds):
    seconds = int(seconds)
    if seconds % 86400 == 0:
        n, unit = seconds // 86400, "day"
    elif seconds % 3600 == 0:
        n, unit = seconds // 3600, "hour"
    elif seconds % 60 == 0:
        n, unit = seconds // 60, "minute"
    else:
        n, unit = seconds, "second"
    return f"every {unit}" if n == 1 else f"every {n} {unit}s"


def interval_parts(seconds):
    """(value, unit) for the interval fields of a form."""
    if seconds % 3600 == 0:
        return seconds // 3600, "hours"
    if seconds % 60 == 0:
        return seconds // 60, "minutes"
    return seconds, "seconds"


def hours_or_days(seconds):
    """(value, unit) for the hours/days fields of the digest and alert forms."""
    seconds = int(seconds)
    if seconds % 86400 == 0:
        return seconds // 86400, "days"
    if seconds % 3600 == 0:
        return seconds // 3600, "hours"
    return round(seconds / 3600, 2), "hours"


def parse_interval(form):
    """Seconds from the interval fields, or 0 when the input is unusable."""
    try:
        value = float(form.get("interval_value") or 0)
        return int(value * INTERVAL_UNITS.get(form.get("interval_unit"), 60))
    except (TypeError, ValueError, OverflowError):     # "nan", "inf"
        return 0


def register(app):
    app.jinja_env.filters["ago"] = ago
    app.jinja_env.filters["iso"] = iso
    app.jinja_env.filters["duration"] = duration_text
