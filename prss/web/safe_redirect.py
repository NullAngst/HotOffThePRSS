# Where to send someone after sign-in or an expired form, without ever
# sending them to another site.

from urllib.parse import urlsplit

from flask import request


def safe_next(target):
    """Only same-site paths. "//host" and "/\\host" are read by browsers as
    another site, and anything with a scheme or host is rejected outright."""
    target = target or ""
    if not target.startswith("/") or target.startswith(("//", "/\\")) or "\\" in target:
        return None
    parts = urlsplit(target)
    if parts.scheme or parts.netloc or any(ord(c) < 32 for c in target):
        return None
    return target


def same_site_referrer():
    parts = urlsplit(request.referrer or "")
    if parts.netloc and parts.netloc == request.host:
        return safe_next(parts.path + (f"?{parts.query}" if parts.query else ""))
    return None
