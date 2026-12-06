# Text forms of an article shared by several senders.
#
# Every sender gets the same article dict, built by the scheduler:
#   title, link (or None), summary, published (epoch or None), image (or None),
#   feed_name, uid (stable per destination and article, or None)

import html
from datetime import datetime, timezone


def iso_time(ts):
    return datetime.fromtimestamp(ts, tz=timezone.utc).isoformat() if ts else None


def markdown_message(a):
    title = a["title"].replace("\\", "\\\\").replace("[", "\\[").replace("]", "\\]")
    parts = [f"**[{title}]({a['link']})**" if a.get("link") else f"**{title}**"]
    if a.get("summary"):
        parts.append(a["summary"])
    parts.append(f"_{a['feed_name']}_")
    return "\n".join(parts)


def html_message_parts(a):
    title = html.escape(a["title"])
    parts = [f'<b><a href="{html.escape(a["link"], quote=True)}">{title}</a></b>'
             if a.get("link") else f"<b>{title}</b>"]
    if a.get("summary"):
        parts.append(html.escape(a["summary"]))
    parts.append(f"<i>{html.escape(a['feed_name'])}</i>")
    return parts


def plain_message(a):
    lines = [a["title"]]
    if a.get("summary"):
        lines.append(a["summary"])
    if a.get("link"):
        lines.append(a["link"])
    lines.append(a["feed_name"])
    return "\n".join(lines)
