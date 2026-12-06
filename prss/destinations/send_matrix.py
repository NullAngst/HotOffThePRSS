# Matrix rooms, posted as notices by a bot account.

import html
import uuid
import threading
from urllib.parse import quote

import requests

from prss.destinations.send_result import Result
from prss.destinations.http_send import send_request, error_detail, USER_AGENT, HTTP_TIMEOUT
from prss.destinations.message_format import html_message_parts, plain_message

_rooms = {}
_rooms_lock = threading.Lock()


def _room_id(d):
    """Room ids are used as they are; aliases are resolved once and cached."""
    room = d["target"]
    if room.startswith("!"):
        return room, None
    base = d["url"].rstrip("/")
    cache_key = (base, room)
    with _rooms_lock:
        if cache_key in _rooms:
            return _rooms[cache_key], None
    try:
        r = requests.get(f"{base}/_matrix/client/v3/directory/room/{quote(room, safe='')}",
                         headers={"User-Agent": USER_AGENT, "Authorization": f"Bearer {d['token']}"},
                         timeout=HTTP_TIMEOUT)
    except requests.RequestException:
        return None, "Could not reach the homeserver"
    if r.status_code != 200:
        return None, f"Could not resolve room alias {room} ({r.status_code}) {error_detail(r)}".strip()
    try:
        rid = (r.json() or {}).get("room_id")
    except (ValueError, AttributeError):
        rid = None
    if not rid:
        return None, f"Could not resolve room alias {room}"
    with _rooms_lock:
        _rooms[cache_key] = rid
    return rid, None


def send_matrix(d, a, quick=False):
    rid, err = _room_id(d)
    if err:
        return Result(False, err)
    # The transaction id is fixed per (destination, article), so the
    # homeserver drops a repeat of a send whose answer was lost.
    txn = a.get("uid") or uuid.uuid4().hex
    url = (f"{d['url'].rstrip('/')}/_matrix/client/v3/rooms/{quote(rid, safe='')}"
           f"/send/m.room.message/prss{txn}")
    content = {"msgtype": "m.notice", "body": plain_message(a), "m.mentions": {},
               "format": "org.matrix.custom.html", "formatted_body": "<br>".join(html_message_parts(a))}
    return send_request("PUT", url, json=content, headers={"Authorization": f"Bearer {d['token']}"}, quick=quick)


def _put(d, txn, content, quick):
    rid, err = _room_id(d)
    if err:
        return Result(False, err)
    url = (f"{d['url'].rstrip('/')}/_matrix/client/v3/rooms/{quote(rid, safe='')}"
           f"/send/m.room.message/prss{txn}")
    return send_request("PUT", url, json=content, headers={"Authorization": f"Bearer {d['token']}"}, quick=quick)


TEXT_ESCAPE = None


def send_matrix_text(d, text, a, quick=False):
    # "m.mentions": {} opts out of clients highlighting names found in the text.
    return _put(d, a.get("uid") or uuid.uuid4().hex, {"msgtype": "m.notice", "body": text, "m.mentions": {}}, quick)


DIGEST_BUDGET = 30000


def digest_line(item):
    title = html.escape(item["title"])
    if item.get("link"):
        return f'<li><a href="{html.escape(item["link"], quote=True)}">{title}</a></li>'
    return f"<li>{title}</li>"


def send_matrix_digest(d, dg, quick=False):
    plain = dg["header"] + "\n" + "\n".join(
        f"- {i['title']}" + (f" {i['link']}" if i.get("link") else "") for i in dg["items"])
    content = {"msgtype": "m.notice", "body": plain, "m.mentions": {}, "format": "org.matrix.custom.html",
               "formatted_body": f"<b>{html.escape(dg['header'])}</b><ul>{''.join(dg['lines'])}</ul>"}
    return _put(d, dg.get("uid") or uuid.uuid4().hex, content, quick)
