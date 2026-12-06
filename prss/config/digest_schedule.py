# When a feed's next digest is due.
#
# Without a time of day, digests go out every `digest_every` seconds from the
# first check. With one ("08:00" in the browser's time zone, saved with the
# feed), they go out at that time and every `digest_every` from it, so a
# 6-hour digest at 08:00 goes out at 02:00, 08:00, 14:00 and 20:00. The
# clock is followed across daylight saving changes.

from datetime import datetime, timedelta
from zoneinfo import ZoneInfo

from prss.config.digest_settings import DEFAULT_DIGEST_EVERY


def _zone(feed):
    try:
        return ZoneInfo(feed.get("digest_tz") or "UTC")
    except (ValueError, KeyError, OSError):
        return ZoneInfo("UTC")


def next_digest_time(feed, last_digest):
    """The first digest time after `last_digest`, or None before the first
    window has started."""
    if not last_digest:
        return None
    every = int(feed.get("digest_every") or DEFAULT_DIGEST_EVERY)
    at = feed.get("digest_at")
    if not at:
        return last_digest + every
    zone = _zone(feed)
    hh, mm = (int(x) for x in at.split(":"))
    step = timedelta(seconds=every)
    slot = datetime.fromtimestamp(last_digest, zone).replace(hour=hh, minute=mm, second=0, microsecond=0)
    while slot.timestamp() > last_digest:
        slot -= step
    while slot.timestamp() <= last_digest:
        slot += step
    return slot.timestamp()


def latest_slot(feed, last_digest, now):
    """The last digest time at or before `now`. After downtime, the schedule
    skips ahead instead of sending one digest per missed slot."""
    last = last_digest
    nxt = next_digest_time(feed, last)
    while nxt is not None and nxt <= now:
        last, nxt = nxt, next_digest_time(feed, nxt)
    return last
