# Signing in: throttle, look up the account, check the password, and move an
# old password hash to the current method.

import secrets

from werkzeug.security import generate_password_hash, check_password_hash

from prss.storage.db_connect import db
from prss.state import login_throttle
from prss.users.user_store import edit_users

# Checked when the username does not exist, so the response time does not
# reveal whether it does.
_DUMMY_HASH = generate_password_hash(secrets.token_hex(16))


class Throttled(Exception):
    def __init__(self, seconds):
        super().__init__(seconds)
        self.seconds = seconds


def _find(users, username):
    user = next((u for u in users if u["username"] == username), None)
    if user is None:
        matches = [u for u in users if u["username"].casefold() == username.casefold()]
        user = matches[0] if len(matches) == 1 else None
    return user


def _upgrade_hash(user, password):
    """Re-hash a password stored with an older default method (pbkdf2 from
    early versions) using Werkzeug's current default. Never blocks a sign-in."""
    current = generate_password_hash("x").split(":", 1)[0]
    if user["password"].split(":", 1)[0] == current:
        return
    try:
        with edit_users() as users:
            for u in users:
                if u["id"] == user["id"] and u["password"] == user["password"]:
                    u["password"] = generate_password_hash(password)
    except Exception as e:
        print(f"[web] Could not upgrade the password hash for {user['username']}: {e}", flush=True)


def sign_in(users, username, password, address):
    """Returns the user on success, None on a wrong name or password.
    Raises Throttled when too many attempts failed recently."""
    keys = login_throttle.throttle_keys(address, username)
    with db() as conn:
        wait = login_throttle.seconds_to_wait(conn, keys)
        if wait:
            raise Throttled(wait)
        user = _find(users, username)
        ok = check_password_hash(user["password"] if user else _DUMMY_HASH, password) and user
        if not ok:
            login_throttle.record_failure(conn, keys)
            return None
        login_throttle.clear_user_key(conn, keys)
    _upgrade_hash(user, password)
    return user
