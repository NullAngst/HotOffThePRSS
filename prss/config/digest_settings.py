# Digest settings for a feed. A feed without "mode": "digest" posts each
# article as it arrives, which is how every feed worked before digests.

import re
from zoneinfo import ZoneInfo

DEFAULT_DIGEST_EVERY = 86400
MIN_DIGEST_EVERY = 3600
MAX_DIGEST_EVERY = 30 * 86400
_TIME_OF_DAY = re.compile(r"^([01]\d|2[0-3]):([0-5]\d)$")
_DIGEST_FIELDS = ("digest_every", "digest_at", "digest_tz")


def is_digest(feed):
    return feed.get("mode") == "digest"


def valid_time_zone(name):
    try:
        ZoneInfo(str(name))
        return True
    except (ValueError, KeyError, OSError):      # ZoneInfoNotFoundError is a KeyError
        return False


def normalize_feed_digest(f):
    if f.get("mode") != "digest":
        f.pop("mode", None)
        for k in _DIGEST_FIELDS:
            f.pop(k, None)
        return
    try:
        every = int(float(f.get("digest_every")))
    except (TypeError, ValueError, OverflowError):
        every = DEFAULT_DIGEST_EVERY
    f["digest_every"] = max(MIN_DIGEST_EVERY, min(MAX_DIGEST_EVERY, every))
    at = str(f.get("digest_at") or "").strip()
    if _TIME_OF_DAY.match(at):
        f["digest_at"] = at
    else:
        f.pop("digest_at", None)
    tz = str(f.get("digest_tz") or "").strip()
    if tz and len(tz) <= 64 and valid_time_zone(tz):
        f["digest_tz"] = tz
    else:
        f.pop("digest_tz", None)
