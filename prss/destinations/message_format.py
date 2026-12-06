# Text forms of an article shared by several senders.
#
# Every sender gets the same article dict, built by the scheduler:
#   title, link (or None), summary, published (epoch or None), image (or None),
#   feed_name, uid (stable per destination and article, or None)

import html
from datetime import datetime, timezone


def iso_time(ts):
    return datetime.fromtimestamp(ts, tz=timezone.utc).isoformat() if ts else None


def no_mentions(text):
    """Mattermost turns @channel or @someone in an incoming webhook's text
    into a ping. A zero-width space after each @ stops that."""
    return text.replace("@", "@\u200b")


def markdown_link_text(title):
    return no_mentions(title.replace("\\", "\\\\").replace("[", "\\[").replace("]", "\\]"))


def markdown_message(a):
    title = markdown_link_text(a["title"])
    parts = [f"**[{title}]({a['link']})**" if a.get("link") else f"**{title}**"]
    if a.get("summary"):
        parts.append(no_mentions(a["summary"]))
    parts.append(f"_{no_mentions(a['feed_name'])}_")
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
