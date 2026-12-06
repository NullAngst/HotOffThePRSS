# Mattermost incoming webhooks (Rocket.Chat accepts the same).

from prss.destinations.http_send import send_request
from prss.destinations.message_format import markdown_message, markdown_link_text, no_mentions

TEXT_LIMIT = 16000
DIGEST_BUDGET = 12000
TEXT_ESCAPE = no_mentions


def send_mattermost(d, a, quick=False):
    return send_request("POST", d["url"], json={"text": markdown_message(a)}, quick=quick)


def send_mattermost_text(d, text, a, quick=False):
    return send_request("POST", d["url"], json={"text": text[:TEXT_LIMIT]}, quick=quick)


def digest_line(item):
    title = markdown_link_text(item["title"])
    return f"- [{title}]({item['link']})" if item.get("link") else f"- {title}"


def send_mattermost_digest(d, dg, quick=False):
    text = f"#### {no_mentions(dg['header'])}\n" + "\n".join(dg["lines"])
    return send_request("POST", d["url"], json={"text": text[:TEXT_LIMIT]}, quick=quick)
