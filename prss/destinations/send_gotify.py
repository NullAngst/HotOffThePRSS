# Gotify applications.

from prss.destinations.http_send import send_request
from prss.destinations.message_format import markdown_link_text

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


TEXT_ESCAPE = None


def _post(d, payload, quick):
    return send_request("POST", f"{d['url'].rstrip('/')}/message", json=payload,
                        headers={"X-Gotify-Key": d["token"]}, quick=quick)


def send_gotify_text(d, text, a, quick=False):
    return _post(d, {"title": a["title"][:TITLE_LIMIT], "message": text, "priority": PRIORITY,
                     "extras": {"client::display": {"contentType": "text/plain"}}}, quick)


DIGEST_BUDGET = 8000


def digest_line(item):
    title = markdown_link_text(item["title"])
    return f"- [{title}]({item['link']})" if item.get("link") else f"- {title}"


def send_gotify_digest(d, dg, quick=False):
    return _post(d, {"title": dg["header"][:TITLE_LIMIT], "message": "\n".join(dg["lines"]), "priority": PRIORITY,
                     "extras": {"client::display": {"contentType": "text/markdown"}}}, quick)
