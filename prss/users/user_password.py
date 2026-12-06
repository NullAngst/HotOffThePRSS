# Changing your own password, and setting someone else's.
# Both bump the account's session epoch, which signs out its other sessions.

from werkzeug.security import generate_password_hash, check_password_hash

from prss.storage.db_connect import db
from prss.state import login_throttle
from prss.users.user_store import edit_users
from prss.users.user_action_error import UserActionError


def change_own_password(user, current, new, address):
    """Returns the new session epoch. A wrong current password counts as a
    failed sign-in, so a stolen session can not guess its way to the
    password without being slowed down."""
    keys = login_throttle.throttle_keys(address, user["username"])
    with db() as conn:
        wait = login_throttle.seconds_to_wait(conn, keys)
        if wait:
            raise UserActionError(f"Too many wrong passwords. Try again in {wait} seconds.")
        with edit_users() as users:
            me = next((u for u in users if u["id"] == user["id"]), None)
            if not me or not check_password_hash(me["password"], current):
                login_throttle.record_failure(conn, keys)
                raise UserActionError("Your current password is wrong.")
            me["password"] = generate_password_hash(new)
            me["session_epoch"] += 1
            return me["session_epoch"]


def set_password(user_id, new):
    with edit_users() as users:
        for u in users:
            if u["id"] == user_id:
                u["password"] = generate_password_hash(new)
                u["session_epoch"] += 1
                return
    raise UserActionError("That user no longer exists.")
