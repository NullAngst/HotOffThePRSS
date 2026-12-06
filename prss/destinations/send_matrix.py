# Matrix rooms, posted as notices by a bot account.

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
    content = {"msgtype": "m.notice", "body": plain_message(a),
               "format": "org.matrix.custom.html", "formatted_body": "<br>".join(html_message_parts(a))}
    return send_request("PUT", url, json=content, headers={"Authorization": f"Bearer {d['token']}"}, quick=quick)
