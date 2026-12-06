# ntfy topics, on ntfy.sh or a self-hosted server.

from urllib.parse import urlparse

from prss.destinations.http_send import send_request
from prss.destinations.message_format import markdown_link_text

TITLE_LIMIT = 250
MESSAGE_LIMIT = 3500        # ntfy's limit is 4096 bytes; this leaves room for multi-byte text


def _post(d, payload, quick):
    p = urlparse(d["url"])
    payload = {"topic": [x for x in p.path.split("/") if x][0], **payload}
    headers = {"Authorization": f"Bearer {d['token']}"} if d.get("token") else {}
    return send_request("POST", f"{p.scheme}://{p.netloc}", json=payload, headers=headers, quick=quick)


def send_ntfy(d, a, quick=False):
    p = urlparse(d["url"])
    topic = [x for x in p.path.split("/") if x][0]
    payload = {"topic": topic, "title": a["title"][:TITLE_LIMIT],
               "message": a.get("summary") or a["feed_name"], "tags": ["newspaper"]}
    if a.get("link"):
        payload["click"] = a["link"]
        payload["actions"] = [{"action": "view", "label": "Open", "url": a["link"]}]
    headers = {"Authorization": f"Bearer {d['token']}"} if d.get("token") else {}
    return send_request("POST", f"{p.scheme}://{p.netloc}", json=payload, headers=headers, quick=quick)


TEXT_ESCAPE = None


def send_ntfy_text(d, text, a, quick=False):
    return _post(d, {"title": a["title"][:TITLE_LIMIT], "message": text[:MESSAGE_LIMIT], "tags": ["newspaper"]}, quick)


DIGEST_BUDGET = 3000


def digest_line(item):
    title = markdown_link_text(item["title"])
    return f"- [{title}]({item['link']})" if item.get("link") else f"- {title}"


def send_ntfy_digest(d, dg, quick=False):
    return _post(d, {"title": dg["header"][:TITLE_LIMIT], "message": "\n".join(dg["lines"])[:MESSAGE_LIMIT],
                     "markdown": True, "tags": ["newspaper"]}, quick)
