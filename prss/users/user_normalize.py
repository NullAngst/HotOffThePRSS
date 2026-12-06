# Bring user.json from any earlier version to the current shape.

import json
import uuid

ROLES = ("owner", "super_admin", "admin")


def _epoch(value):
    try:
        return int(value or 0)
    except (TypeError, ValueError, OverflowError):     # OverflowError: Infinity
        return 0


def normalize_users(data):
    """Return (users, changed). Accepts the single-user object of the first
    versions, and fills in missing ids and roles (a missing id used to make
    sign-in crash). Exact-duplicate usernames are dropped. Case variants
    ("Bob" and "bob") are kept so a migration never deletes an account; the
    UI stops new ones being created."""
    original = json.dumps(data, sort_keys=True, default=str)
    if isinstance(data, dict):
        data = [data]
    if not isinstance(data, list):
        data = []
    users, seen_ids, seen_names = [], set(), set()
    for u in data:
        if not isinstance(u, dict):
            continue
        name = str(u.get("username") or "").strip()
        pw = u.get("password")
        if not name or not isinstance(pw, str) or not pw or name in seen_names:
            continue
        nu = dict(u)
        nu["username"] = name
        uid = str(nu.get("id") or "").strip()
        if not uid or uid in seen_ids:
            uid = str(uuid.uuid5(uuid.NAMESPACE_OID, f"user:{name}"))
        nu["id"] = uid
        if nu.get("role") not in ROLES:
            nu["role"] = "admin"
        nu["session_epoch"] = _epoch(nu.get("session_epoch"))
        seen_ids.add(uid)
        seen_names.add(name)
        users.append(nu)
    if users and not any(u["role"] == "owner" for u in users):
        users[0]["role"] = "owner"
    changed = json.dumps(users, sort_keys=True, default=str) != original
    return users, changed
