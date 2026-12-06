# Bring user.json from any earlier version to the current shape.

import json
import uuid

ROLES = ("owner", "super_admin", "admin")


def _epoch(value):
    try:
        return int(value or 0)
    except (TypeError, ValueError, OverflowError):     # OverflowError: Infinity
        return 0


def _two_factor_fields(nu):
    """An account with a secret keeps it exactly as stored, even one that
    looks damaged: dropping it would turn 2FA off without anyone asking.
    A damaged secret locks the account until a manager removes 2FA."""
    secret = nu.get("totp_secret")
    if secret in (None, "", False):
        nu.pop("totp_secret", None)
        nu.pop("recovery_codes", None)
        return
    nu["totp_secret"] = secret if isinstance(secret, str) else str(secret)
    codes = nu.get("recovery_codes")
    nu["recovery_codes"] = [c for c in codes if isinstance(c, str)] if isinstance(codes, list) else []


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
        _two_factor_fields(nu)
        seen_ids.add(uid)
        seen_names.add(name)
        users.append(nu)
    if users and not any(u["role"] == "owner" for u in users):
        users[0]["role"] = "owner"
    changed = json.dumps(users, sort_keys=True, default=str) != original
    return users, changed
