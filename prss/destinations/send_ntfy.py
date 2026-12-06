# ntfy topics, on ntfy.sh or a self-hosted server.

from urllib.parse import urlparse

from prss.destinations.http_send import send_request

TITLE_LIMIT = 250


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
