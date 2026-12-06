# Generic webhooks: a plain JSON object for n8n, Node-RED, Home Assistant.

from prss.destinations.http_send import send_request
from prss.destinations.message_format import iso_time


def send_webhook(d, a, quick=False):
    payload = {"feed": a["feed_name"], "title": a["title"], "link": a.get("link"),
               "summary": a.get("summary"), "published": iso_time(a.get("published")),
               "image": a.get("image")}
    return send_request("POST", d["url"], json=payload, quick=quick)
