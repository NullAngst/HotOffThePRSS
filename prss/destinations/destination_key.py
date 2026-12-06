# The stable identity of a destination. Sent-article memory is stored under
# it, and it also spots duplicate destinations within one feed. It never
# contains a secret: everything is hashed.

import hashlib

# Types whose identity is the address alone. Their key is the same hash the
# Discord-only versions used, so memory from those versions still matches.
_URL_KEYED = {"discord", "slack", "mattermost", "ntfy", "webhook"}


def url_key(url):
    return hashlib.sha256(url.strip().encode("utf-8")).hexdigest()[:32]


def destination_key(d):
    t = d["type"]
    if t in _URL_KEYED:
        return url_key(d["url"])
    if t == "matrix":
        return url_key(f"matrix|{d['url'].rstrip('/')}|{d.get('target', '')}")
    if t == "telegram":
        bot = (d.get("token") or "").split(":", 1)[0]
        return url_key(f"telegram|{bot}|{d.get('target', '')}")
    if t == "gotify":
        return url_key(f"gotify|{d['url'].rstrip('/')}|{url_key(d.get('token', ''))}")
    return url_key(f"{t}|{d.get('url', '')}|{d.get('target', '')}")
