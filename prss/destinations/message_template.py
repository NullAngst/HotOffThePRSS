# Optional message templates. A destination with a template sends the
# rendered text instead of its built-in format.
#
# Placeholders: {title} {link} {summary} {feed} {published}. Anything else in
# braces is left as it is. This is plain token replacement, never
# str.format, so a template can not reach into Python objects.

import re
from datetime import datetime, timezone

TEMPLATE_MAX = 2000
PLACEHOLDERS = ("title", "link", "summary", "feed", "published")
_TOKEN = re.compile(r"\{(" + "|".join(PLACEHOLDERS) + r")\}")


def _published(ts):
    if not ts:
        return ""
    return datetime.fromtimestamp(ts, tz=timezone.utc).strftime("%Y-%m-%d %H:%M UTC")


def render_template(template, a, escape=None):
    """`escape` is applied to article values only, never to the template, so
    a service's markup or mentions can come from the template but not from a
    feed's content."""
    values = {"title": a["title"], "link": a.get("link") or "", "summary": a.get("summary") or "",
              "feed": a["feed_name"], "published": _published(a.get("published"))}
    if escape:
        values = {k: escape(v) for k, v in values.items()}
    return _TOKEN.sub(lambda m: values[m.group(1)], template).strip()
