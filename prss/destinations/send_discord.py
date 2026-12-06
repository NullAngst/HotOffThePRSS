# Discord webhooks.

from prss.http_url import is_http_url
from prss.destinations.http_send import send_request
from prss.destinations.message_format import iso_time

EMBED_COLOR = 0x58B9FF
TITLE_LIMIT = 256
DESCRIPTION_LIMIT = 4096
FOOTER_LIMIT = 2048
CONTENT_LIMIT = 2000
NO_MENTIONS = {"parse": []}


def discord_embed(a):
    embed = {"title": a["title"][:TITLE_LIMIT] or "Untitled article", "color": EMBED_COLOR,
             "footer": {"text": (a["feed_name"] or "RSS")[:FOOTER_LIMIT]}}
    if is_http_url(a.get("link")):
        embed["url"] = a["link"]          # Discord rejects the whole embed on an invalid url
    if a.get("summary"):
        embed["description"] = a["summary"]
    if a.get("published"):
        embed["timestamp"] = iso_time(a["published"])
    if a.get("image"):
        embed["thumbnail"] = {"url": a["image"]}
    return embed


def _plain_embed(a):
    link = "\n\n" + a["link"] if a.get("link") else ""
    embed = {"title": a["title"][:TITLE_LIMIT] or "Untitled article", "color": EMBED_COLOR,
             "description": ((a.get("summary") or "") + link)[:DESCRIPTION_LIMIT] or None,
             "footer": {"text": (a["feed_name"] or "RSS")[:FOOTER_LIMIT]}}
    return {k: v for k, v in embed.items() if v}


def send_discord(d, a, quick=False):
    res = send_request("POST", d["url"], json={"allowed_mentions": NO_MENTIONS, "embeds": [discord_embed(a)]},
                       quick=quick)
    if res.ok or not res.permanent:
        return res
    # Discord rejects the whole message when one embed field is invalid (an
    # unusual image address, an over-long link). Fall back to plainer forms
    # rather than dropping the article.
    text = a["title"] + (f"\n{a['link']}" if a.get("link") else "")
    for fallback in ({"allowed_mentions": NO_MENTIONS, "embeds": [_plain_embed(a)]},
                     {"allowed_mentions": NO_MENTIONS, "content": text[:CONTENT_LIMIT]}):
        retry = send_request("POST", d["url"], json=fallback, quick=quick)
        if retry.ok or not retry.permanent:
            return retry
    return res
