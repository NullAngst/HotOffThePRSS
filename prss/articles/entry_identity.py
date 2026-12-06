# The keys an article is remembered by.
#
# The primary key is the entry's id, guid or link, unchanged from earlier
# versions so existing memory keeps matching. Aliases pair the title with the
# date or a cleaned-up link, so an article whose id changes on every
# download (fresh tracking parameters, random guids) is still recognized.

import re
import hashlib
from urllib.parse import urlsplit, parse_qsl, urlencode

from prss.http_url import is_http_url
from prss.articles.text_clean import clean_text

TITLE_KEY_LIMIT = 1000

# Query parameters that only track the click. Feeds without a stable guid
# often stamp a fresh value into every link, which used to make the same
# article look new on every check. Add new ones here.
TRACKING_PARAM = re.compile(
    r"^(utm_\w+|fbclid|gclid|gbraid|wbraid|dclid|msclkid|yclid|mc_cid|mc_eid|igshid|"
    r"_hsenc|_hsmi|mkt_tok|ref_src|cmpid|ocid|soc_src|soc_trk|__twitter_impression)$", re.I)


def short_hash(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()[:24]


def entry_id(entry):
    for key in ("id", "guid", "link"):
        v = entry.get(key)
        if v:
            return str(v).strip()
    title = entry.get("title")
    return f"title:{title.strip()}" if title and title.strip() else None


def _norm_link(link):
    """Scheme, www., trailing slashes and tracking parameters dropped."""
    try:
        p = urlsplit(link.strip())
        port = p.port
    except ValueError:
        return None
    host = (p.hostname or "").lower()
    if host.startswith("www."):
        host = host[4:]
    if not host:
        return None
    query = sorted((k, v) for k, v in parse_qsl(p.query, keep_blank_values=True)
                   if not TRACKING_PARAM.match(k))
    port = f":{port}" if port and port not in (80, 443) else ""
    frag = f"#{p.fragment}" if p.fragment else ""
    return f"{host}{port}{p.path.rstrip('/') or '/'}?{urlencode(query)}{frag}"


def entry_aliases(entry, published):
    """Two different articles only share an alias when both the title and the
    date (or the link) match. The link alias is only used for entries without
    a guid of their own: a feed with guids may reuse one title and link for
    different items ("Deal of the day" pointing at the home page), and those
    must not collapse into one."""
    title = clean_text(entry.get("title"), TITLE_KEY_LIMIT).casefold()
    if not title:
        return []
    out = []
    if published:
        out.append("~tp:" + short_hash(f"{title}|{int(published)}"))
    link = entry.get("link")
    if not (entry.get("id") or entry.get("guid")) and is_http_url(link):
        norm = _norm_link(link)
        if norm:
            out.append("~lt:" + short_hash(f"{norm}|{title}"))
    return out
