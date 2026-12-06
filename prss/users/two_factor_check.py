# Checking a second factor: a code from the authenticator app or a recovery
# code. Failures are throttled per account (so spreading guesses over many
# addresses does not help) and per address.

from prss.storage.db_connect import db, transaction
from prss.state import login_throttle
from prss.users.user_store import edit_users, load_users
from prss.users.totp_codes import accept_code
from prss.users.recovery_codes import match_code, looks_like_recovery_code
from prss.users.user_action_error import UserActionError

FREE_ATTEMPTS_ACCOUNT = 10


def _keys(user_id, address):
    return ((f"2fa:{user_id}", FREE_ATTEMPTS_ACCOUNT), (f"ip:{address or '?'}", login_throttle.FREE_ATTEMPTS_ADDRESS))


def _use_recovery_code(user_id, code):
    """Removes the code it matched. Returns how many are left, or None."""
    with edit_users() as users:
        for u in users:
            if u["id"] == user_id and u.get("totp_secret"):
                found = match_code(u.get("recovery_codes"), code)
                if found:
                    u["recovery_codes"] = [h for h in u["recovery_codes"] if h != found]
                    return len(u["recovery_codes"])
    return None


def check_second_factor(user_id, code, address):
    """Returns ("code", None) or ("recovery", codes_left). Raises
    UserActionError for a wrong, reused or throttled code."""
    keys = _keys(user_id, address)
    with db() as conn:
        wait = login_throttle.seconds_to_wait(conn, keys)
        if wait:
            raise UserActionError(f"Too many wrong codes. Try again in {wait} seconds.")
        user = next((u for u in load_users(strict=True) if u["id"] == user_id), None)
        if not user or not user.get("totp_secret"):
            raise UserActionError("Two-factor sign-in is not set up for this account.")
        with transaction(conn):
            ok = accept_code(conn, user_id, user["totp_secret"], code)
        if ok:
            login_throttle.clear_user_key(conn, keys)
            return "code", None
        left = _use_recovery_code(user_id, code) if looks_like_recovery_code(code) else None
        if left is not None:
            login_throttle.clear_user_key(conn, keys)
            return "recovery", left
        login_throttle.record_failure(conn, keys)
    raise UserActionError("That code is wrong or was already used.")
