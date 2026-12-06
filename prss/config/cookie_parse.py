# Reading the cookies a user pastes for a feed behind a login.

import json

_ATTRIBUTES = ("path", "domain", "expires", "max-age", "secure", "httponly", "samesite")


def _dedupe(pairs):
    """Last value wins, first position is kept."""
    seen, out = {}, []
    for name, value in pairs:
        if name in seen:
            out[seen[name]] = (name, value)
        else:
            seen[name] = len(out)
            out.append((name, value))
    return out


def _from_json(text):
    """The JSON array that browser cookie-editor extensions export."""
    out = []
    for c in json.loads(text):
        if isinstance(c, dict) and c.get("name"):
            out.append((str(c["name"]).strip(), str(c.get("value", ""))))
    return out


def parse_cookies(text):
    """Returns a list of (name, value).

    Accepts a Cookie header ("a=1; b=2", optionally prefixed "Cookie:"), one
    name=value per line, a Netscape cookies.txt export, or a cookie-editor
    JSON export. Values are kept exactly as pasted (no URL-decoding), since
    that is how the browser sends them."""
    text = (text or "").strip()
    if not text:
        return []
    if text.startswith("["):
        try:
            return _dedupe(_from_json(text))
        except (ValueError, TypeError):
            pass
    out = []
    for line in text.splitlines():
        line = line.strip()
        if not line or (line.startswith("#") and not line.startswith("#HttpOnly_")):
            continue
        cols = line.split("\t")
        if len(cols) == 7:                      # Netscape cookies.txt
            out.append((cols[5].strip(), cols[6].strip()))
            continue
        if line.lower().startswith("cookie:"):
            line = line[7:]
        for part in line.split(";"):
            name, sep, value = part.partition("=")
            name = name.strip()
            if sep and name and name.lower() not in _ATTRIBUTES:
                out.append((name, value.strip()))
    return _dedupe(out)
