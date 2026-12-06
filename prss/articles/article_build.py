# The platform-neutral article handed to a sender.

from prss.http_url import is_http_url
from prss.articles.text_clean import clean_text

TITLE_MAX = 256
FEED_NAME_MAX = 200
SUMMARY_LEN = 350


def _entry_image(entry):
    for m in entry.get("media_thumbnail") or []:
        if isinstance(m, dict) and is_http_url(m.get("url")):
            return m["url"]
    for m in entry.get("media_content") or []:
        if isinstance(m, dict) and is_http_url(m.get("url")):
            kind = str(m.get("medium") or m.get("type") or "")
            if kind.startswith("image"):
                return m["url"]
    for link in entry.get("links") or []:
        if (link.get("rel") == "enclosure" and str(link.get("type", "")).startswith("image")
                and is_http_url(link.get("href"))):
            return link["href"]
    return None


def build_article(feed, entry, published, uid=None):
    """`uid` is stable per (destination, article), so services that accept
    an idempotency key (Matrix) drop a repeat of the same post."""
    link = entry.get("link")
    return {
        "title": clean_text(entry.get("title"), TITLE_MAX) or "Untitled article",
        "link": link if is_http_url(link) else None,
        "summary": clean_text(entry.get("summary") or entry.get("description"), SUMMARY_LEN),
        "published": published,
        "image": _entry_image(entry),
        "feed_name": clean_text(feed["name"], FEED_NAME_MAX) or "RSS",
        "uid": uid,
    }
