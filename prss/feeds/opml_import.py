# Importing feeds from an OPML file exported by any feed reader.
#
# The upload is parsed with defusedxml, which refuses entity expansion and
# external entities, so a crafted file can not exhaust memory or read files.

import uuid

import defusedxml.ElementTree as SafeET
from defusedxml import DefusedXmlException

from prss.http_url import is_http_url, host_of
from prss.config.config_store import edit_config
from prss.config.config_normalize import MAX_SOURCES
from prss.config.feed_lookup import feed_urls

MAX_IMPORT = 500
NAME_LIMIT = 120


class OpmlError(Exception):
    pass


def _name(node, url):
    return (node.get("title") or node.get("text") or "").strip()[:NAME_LIMIT] or host_of(url)


def _walk(node, out):
    for o in node.findall("outline"):
        url = (o.get("xmlUrl") or "").strip()
        if url:
            out.append({"name": _name(o, url), "urls": [url]})
        elif o.get("prssFeed") == "1":
            urls = [(c.get("xmlUrl") or "").strip() for c in o.findall("outline")]
            urls = list(dict.fromkeys(u for u in urls if u))[:MAX_SOURCES]
            if urls:
                out.append({"name": _name(o, urls[0]), "urls": urls})
        else:
            _walk(o, out)                 # a folder from another reader


def parse_opml(data):
    """[{"name", "urls"}] in file order. Raises OpmlError."""
    try:
        root = SafeET.fromstring(data)
    except (SafeET.ParseError, DefusedXmlException, ValueError) as e:
        raise OpmlError(f"That file is not valid OPML ({e}).")
    body = root.find("body") if root.tag == "opml" else None
    if body is None:
        raise OpmlError("That file has no OPML body, so it is not an OPML export.")
    found = []
    _walk(body, found)
    feeds = []
    for f in found:
        f["urls"] = [u for u in f["urls"] if is_http_url(u)]
        if f["urls"]:
            feeds.append(f)
    return feeds


def import_feeds(found, destinations, interval, active, digest=None):
    """Adds the feeds whose address is not already used. Returns (added,
    skipped). `destinations` are full destination dicts chosen server side."""
    added = skipped = 0
    with edit_config() as cfg:
        known = {u for f in cfg["FEEDS"] for u in feed_urls(f)}
        default_after = cfg["ALERTS"]["default_after"]
        for f in found[:MAX_IMPORT]:
            if any(u in known for u in f["urls"]):
                skipped += 1
                continue
            known.update(f["urls"])
            feed = {"id": str(uuid.uuid4()), "name": f["name"], "url": f["urls"][0], "extra_urls": f["urls"][1:],
                    "update_interval": interval, "active": active, "webhooks": [dict(d) for d in destinations],
                    "alert_enabled": True, "alert_after": default_after}
            if digest:
                feed.update(digest)
            cfg["FEEDS"].append(feed)
            added += 1
    return added, skipped + max(0, len(found) - MAX_IMPORT)
