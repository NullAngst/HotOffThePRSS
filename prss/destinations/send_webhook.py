# Generic webhooks: a plain JSON object for n8n, Node-RED, Home Assistant.

import json

from prss.destinations.http_send import send_request
from prss.destinations.message_format import iso_time


def _payload(a):
    return {"feed": a["feed_name"], "title": a["title"], "link": a.get("link"),
            "summary": a.get("summary"), "published": iso_time(a.get("published")),
            "image": a.get("image")}


def send_webhook(d, a, quick=False):
    return send_request("POST", d["url"], json=_payload(a), quick=quick)


TEXT_ESCAPE = None


def send_webhook_text(d, text, a, quick=False):
    """The usual fields plus "text", the rendered template."""
    return send_request("POST", d["url"], json={**_payload(a), "text": text}, quick=quick)


# Measured in JSON characters; a receiver gets at most this much per post.
DIGEST_BUDGET = 60000


def digest_line(item):
    return json.dumps({"title": item["title"], "link": item.get("link"),
                       "published": iso_time(item.get("published"))})


def send_webhook_digest(d, dg, quick=False):
    payload = {"feed": dg["feed_name"], "digest": True, "title": dg["header"], "part": dg["part"],
               "parts": dg["parts"], "items": [json.loads(line) for line in dg["lines"]]}
    return send_request("POST", d["url"], json=payload, quick=quick)
