# Turning two-factor sign-in on and off, and new recovery codes. Every change
# bumps the account's session epoch, which signs out all its other sessions.

from werkzeug.security import check_password_hash

from prss.storage.db_connect import db, transaction
from prss.users.user_store import edit_users, load_users
from prss.users.totp_codes import accept_code, forget_used
from prss.users.recovery_codes import new_codes
from prss.users.two_factor_check import check_second_factor
from prss.users.user_action_error import UserActionError


def _me(users, user_id):
    me = next((u for u in users if u["id"] == user_id), None)
    if me is None:
        raise UserActionError("That user no longer exists.")
    return me


def _check_password(me, password):
    if not check_password_hash(me["password"], password or ""):
        raise UserActionError("Your password is wrong.")


def enable_two_factor(user_id, secret, password, code):
    """Returns (recovery codes to show once, new session epoch). The code
    must come from the new secret, which proves the app was set up."""
    with edit_users() as users:
        me = _me(users, user_id)
        if me.get("totp_secret"):
            raise UserActionError("Two-factor sign-in is already on.")
        _check_password(me, password)
        with db() as conn, transaction(conn):
            forget_used(conn, user_id)
            if not accept_code(conn, user_id, secret, code):
                raise UserActionError("That code does not match. Check the time on your phone and try again.")
        codes, hashes = new_codes()
        me["totp_secret"], me["recovery_codes"] = secret, hashes
        me["session_epoch"] += 1
        return codes, me["session_epoch"]


def disable_two_factor(user_id, password, code, address):
    """Returns the new session epoch."""
    _check_password(_me(load_users(strict=True), user_id), password)
    check_second_factor(user_id, code, address)
    with edit_users() as users:
        me = _me(users, user_id)
        me.pop("totp_secret", None)
        me.pop("recovery_codes", None)
        me["session_epoch"] += 1
        epoch = me["session_epoch"]
    with db() as conn:
        forget_used(conn, user_id)
    return epoch


def regenerate_recovery_codes(user_id, password, code, address):
    _check_password(_me(load_users(strict=True), user_id), password)
    check_second_factor(user_id, code, address)
    codes, hashes = new_codes()
    with edit_users() as users:
        me = _me(users, user_id)
        if not me.get("totp_secret"):
            raise UserActionError("Two-factor sign-in is not on.")
        me["recovery_codes"] = hashes
    return codes


def remove_two_factor(user_id):
    """For a manager helping someone who lost their phone, and the server
    command. Signs the account out everywhere."""
    with edit_users() as users:
        me = _me(users, user_id)
        had = bool(me.pop("totp_secret", None))
        me.pop("recovery_codes", None)
        me["session_epoch"] += 1
    with db() as conn:
        forget_used(conn, user_id)
    return had
