# Gotify applications.

from prss.destinations.http_send import send_request

TITLE_LIMIT = 250
PRIORITY = 5


def send_gotify(d, a, quick=False):
    msg = a.get("summary") or ""
    if a.get("link"):
        msg = (msg + "\n\n" if msg else "") + a["link"]
    payload = {"title": a["title"][:TITLE_LIMIT], "message": msg or a["feed_name"], "priority": PRIORITY,
               "extras": {"client::display": {"contentType": "text/plain"}}}
    if a.get("link"):
        payload["extras"]["client::notification"] = {"click": {"url": a["link"]}}
    return send_request("POST", f"{d['url'].rstrip('/')}/message", json=payload,
                        headers={"X-Gotify-Key": d["token"]}, quick=quick)
