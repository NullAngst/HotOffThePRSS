# A short display string for a destination, with secrets removed.

from urllib.parse import urlparse


def describe_destination(d):
    t, url = d["type"], d.get("url") or ""
    p = urlparse(url)
    host = p.netloc or url
    if t == "discord":
        parts = [x for x in p.path.split("/") if x]
        if len(parts) >= 4 and parts[0] == "api" and parts[1] == "webhooks":
            return f"{host}/api/webhooks/{parts[2]}/{parts[3][:4]}…"
        return f"{host}/…"
    if t in ("slack", "mattermost", "webhook"):
        return f"{host}/…"
    if t == "matrix":
        return f"{d.get('target', '')} on {host}"
    if t == "telegram":
        return f"chat {d.get('target', '')}"
    if t == "ntfy":
        return f"{host}{p.path}"
    return host
