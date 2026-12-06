# Time-based one-time codes (RFC 6238): 6 digits, 30 seconds, SHA-1, which
# is what Google Authenticator, Aegis and every other authenticator app
# expect. pyotp does the maths; this file adds single use.
#
# Single use: the time step of every accepted code is stored per account
# (totp_used table) and a code from that step or an earlier one is refused,
# so a code seen over someone's shoulder or in a proxy log can not be used
# again, not even within its 30 seconds.

import time
import hmac

import pyotp

ISSUER = "Hot Off The PRSS"
STEP_SECONDS = 30
DRIFT_STEPS = 1            # accept the code before and after, for clock drift


def new_secret():
    return pyotp.random_base32()


def provisioning_uri(username, secret):
    return pyotp.TOTP(secret).provisioning_uri(name=username, issuer_name=ISSUER)


def _clean(code):
    return "".join(c for c in str(code or "") if c.isdigit())


def matching_step(secret, code, now=None):
    """The time step the code belongs to, or None."""
    code = _clean(code)
    if len(code) != 6:
        return None
    totp = pyotp.TOTP(secret)
    current = int((now or time.time()) // STEP_SECONDS)
    found = None
    for step in range(current - DRIFT_STEPS, current + DRIFT_STEPS + 1):
        # Every candidate is compared, so timing does not reveal which matched.
        if hmac.compare_digest(totp.generate_otp(step), code):
            found = step
    return found


def last_used_step(conn, user_id):
    row = conn.execute("SELECT step FROM totp_used WHERE user_id = ?", (user_id,)).fetchone()
    return row[0] if row else None


def accept_code(conn, user_id, secret, code, now=None):
    """True if the code is valid and has not been used. Records it as used.
    Callers hold a transaction, so two requests with one code can not both
    pass."""
    step = matching_step(secret, code, now)
    if step is None:
        return False
    last = last_used_step(conn, user_id)
    if last is not None and step <= last:
        return False
    conn.execute("INSERT INTO totp_used(user_id, step) VALUES (?, ?) "
                 "ON CONFLICT(user_id) DO UPDATE SET step = excluded.step", (user_id, step))
    return True


def forget_used(conn, user_id):
    conn.execute("DELETE FROM totp_used WHERE user_id = ?", (user_id,))
