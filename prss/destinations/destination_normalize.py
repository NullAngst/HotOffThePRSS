# Cleaning one destination dict from config.json or the feed form.

from urllib.parse import urlparse

from prss.destinations.destination_types import TYPES
from prss.destinations.message_template import TEMPLATE_MAX


def guess_type(url):
    """Type for a destination saved before types existed."""
    host = (urlparse(url or "").hostname or "").lower()
    return "slack" if host == "hooks.slack.com" else "discord"


def normalize_destination(raw, fallback_label=""):
    """Returns the cleaned dict, or None when nothing usable was entered."""
    if isinstance(raw, str):
        raw = {"url": raw}
    if not isinstance(raw, dict):
        return None
    url = str(raw.get("url") or "").strip()
    dtype = str(raw.get("type") or "").strip().lower()
    if dtype not in TYPES:
        dtype = guess_type(url)
    fields = TYPES[dtype]["fields"]
    d = {"type": dtype, "label": str(raw.get("label") or fallback_label or "").strip(),
         "url": url if "url" in fields else ""}
    for k in ("target", "token"):
        v = str(raw.get(k) or "").strip()
        if v and k in fields:
            d[k] = v
    if not any(d.get(k) for k in fields):
        return None
    # Optional; a destination without one uses the built-in format.
    template = str(raw.get("template") or "").replace("\r\n", "\n").strip()[:TEMPLATE_MAX]
    if template:
        d["template"] = template
    return d
