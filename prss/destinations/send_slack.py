# Slack incoming webhooks.

from prss.destinations.http_send import send_request

SECTION_LIMIT = 3000
CONTEXT_LIMIT = 300
CONFIG_ERRORS = ("no_service", "channel_not_found", "invalid_token", "no_team")


def _escape(text):
    return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def _link_target(url):
    """`|` and `>` end a Slack link early."""
    return url.replace("|", "%7C").replace("<", "%3C").replace(">", "%3E")


def _payload(a, with_image):
    title = _escape(a["title"]).replace("|", "∣")
    head = f"*<{_link_target(a['link'])}|{title}>*" if a.get("link") else f"*{title}*"
    body = head + (f"\n{_escape(a['summary'])}" if a.get("summary") else "")
    blocks = [{"type": "section", "text": {"type": "mrkdwn", "text": body[:SECTION_LIMIT]}}]
    if with_image and a.get("image"):
        blocks[0]["accessory"] = {"type": "image", "image_url": a["image"], "alt_text": "thumbnail"}
    blocks.append({"type": "context",
                   "elements": [{"type": "mrkdwn", "text": _escape(a["feed_name"])[:CONTEXT_LIMIT]}]})
    fallback = a["title"] + (f" {a['link']}" if a.get("link") else "")
    return {"text": fallback, "blocks": blocks}


def send_slack(d, a, quick=False):
    res = send_request("POST", d["url"], json=_payload(a, True), quick=quick, config_errors=CONFIG_ERRORS)
    if res.ok or not res.permanent or not a.get("image"):
        return res
    # Slack refuses the whole message when it can not load the thumbnail.
    # Send it without one rather than dropping the article.
    return send_request("POST", d["url"], json=_payload(a, False), quick=quick, config_errors=CONFIG_ERRORS)


TEXT_ESCAPE = _escape


def send_slack_text(d, text, a, quick=False):
    return send_request("POST", d["url"], json={"text": text[:SECTION_LIMIT * 10]}, quick=quick,
                        config_errors=CONFIG_ERRORS)


DIGEST_BUDGET = 2900


def digest_line(item):
    title = _escape(item["title"]).replace("|", "\u2223")
    return f"• <{_link_target(item['link'])}|{title}>" if item.get("link") else f"• {title}"


def send_slack_digest(d, dg, quick=False):
    blocks = [{"type": "section", "text": {"type": "mrkdwn", "text": f"*{_escape(dg['header'])}*"}},
              {"type": "section", "text": {"type": "mrkdwn", "text": "\n".join(dg["lines"])[:SECTION_LIMIT]}},
              {"type": "context", "elements": [{"type": "mrkdwn", "text": _escape(dg["feed_name"])[:CONTEXT_LIMIT]}]}]
    return send_request("POST", d["url"], json={"text": dg["header"], "blocks": blocks}, quick=quick,
                        config_errors=CONFIG_ERRORS)
