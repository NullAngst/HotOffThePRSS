# Slows down repeated failed sign-ins. Each failure counts against the
# address plus username, and against the address alone, which stops one
# client from trying a password against every username in turn.

import time

FREE_ATTEMPTS = 5           # per address and username
FREE_ATTEMPTS_ADDRESS = 20  # per address, across every username
MAX_DELAY = 900
FORGET_AFTER = 86400


def throttle_keys(address, username):
    """(key, free attempts) pairs for one attempt."""
    addr = address or "?"
    return ((f"{addr}|{username.casefold()}", FREE_ATTEMPTS),
            (f"ip:{addr}", FREE_ATTEMPTS_ADDRESS))


def seconds_to_wait(conn, keys):
    wait = 0
    for key, free in keys:
        row = conn.execute("SELECT count, last FROM login_failures WHERE key = ?", (key,)).fetchone()
        if not row or row["count"] < free:
            continue
        delay = min(15 * 2 ** min(row["count"] - free, 10), MAX_DELAY)
        wait = max(wait, int(row["last"] + delay - time.time()))
    return wait


def record_failure(conn, keys):
    conn.executemany(
        "INSERT INTO login_failures(key, count, last) VALUES (?, 1, ?) "
        "ON CONFLICT(key) DO UPDATE SET count = count + 1, last = excluded.last",
        [(k, time.time()) for k, _ in keys])


def clear_user_key(conn, keys):
    """A successful sign-in clears the per-username count only, so a client
    spraying many usernames stays slowed down."""
    conn.execute("DELETE FROM login_failures WHERE key = ?", (keys[0][0],))


def forget_old_failures(conn, now):
    conn.execute("DELETE FROM login_failures WHERE last < ?", (now - FORGET_AFTER,))
