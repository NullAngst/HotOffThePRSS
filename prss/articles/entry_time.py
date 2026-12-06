# When a feed entry was published.

import calendar


def entry_time(entry):
    """UTC epoch seconds, or None.

    feedparser normalizes *_parsed to UTC, so calendar.timegm is the correct
    inverse; time.mktime would apply the server's local offset."""
    for key in ("published_parsed", "updated_parsed", "created_parsed"):
        t = entry.get(key)
        if t:
            try:
                return float(calendar.timegm(t))
            except (OverflowError, ValueError, TypeError):
                continue
    return None
