# The web UI's Preview: load an address once and summarize it.

from prss.fetch.feed_download import fetch_feed
from prss.articles.text_clean import clean_text
from prss.articles.entry_time import entry_time

PREVIEW_TIMEOUT = 15
PREVIEW_ITEMS = 5
FEED_TITLE_LIMIT = 120
ITEM_TITLE_LIMIT = 160


def preview_feed(url, cookies=None, user_agent=None):
    res = fetch_feed(url, timeout=PREVIEW_TIMEOUT, cookies=cookies, user_agent=user_agent)
    out = {"ok": not res["error"], "error": res["error"], "status": res["status"],
           "redirected_to": res["redirected_to"], "title": None, "items": [], "count": 0}
    p = res["parsed"]
    if p is None:
        return out
    out["title"] = clean_text(p.feed.get("title"), FEED_TITLE_LIMIT) or None
    out["count"] = len(p.entries)
    out["items"] = [{"title": clean_text(e.get("title"), ITEM_TITLE_LIMIT) or "Untitled",
                     "published": entry_time(e)} for e in p.entries[:PREVIEW_ITEMS]]
    if not p.entries:
        out["ok"] = False
        out["error"] = "The feed loaded but contains no articles."
    return out
