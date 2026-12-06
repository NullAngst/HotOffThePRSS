# Keyword filter settings for a feed, stored only when set:
#
#   "filters": {"include": ["linux", "/kernel \\d+/"], "exclude": ["sponsored"]}

MAX_TERMS = 50
MAX_TERM_LEN = 200


def clean_terms(raw):
    if isinstance(raw, str):
        raw = raw.splitlines()
    out = []
    for t in raw if isinstance(raw, list) else []:
        t = str(t or "").strip()[:MAX_TERM_LEN]
        if t and t not in out:
            out.append(t)
    return out[:MAX_TERMS]


def normalize_feed_filters(f):
    raw = f.get("filters") if isinstance(f.get("filters"), dict) else {}
    filters = {k: clean_terms(raw.get(k)) for k in ("include", "exclude")}
    filters = {k: v for k, v in filters.items() if v}
    if filters:
        f["filters"] = filters
    else:
        f.pop("filters", None)
