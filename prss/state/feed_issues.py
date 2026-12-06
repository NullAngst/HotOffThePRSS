# When each feed's current problem started. A fetch problem and a delivery
# problem are tracked apart; either one counts toward an alert.


def track_issues(conn, feed_id, now, fetch_failed, delivery_failed):
    """delivery_failed is None when nothing was posted this check, which
    leaves the delivery problem as it was."""
    conn.execute(
        "UPDATE feed_state SET error_since = CASE WHEN ? THEN COALESCE(error_since, ?) ELSE NULL END "
        "WHERE feed_id = ?", (1 if fetch_failed else 0, now, feed_id))
    if delivery_failed is not None:
        conn.execute(
            "UPDATE feed_state SET delivery_error_since = CASE WHEN ? THEN COALESCE(delivery_error_since, ?) "
            "ELSE NULL END WHERE feed_id = ?", (1 if delivery_failed else 0, now, feed_id))


def issue_since(st):
    """Start of the oldest open problem, or None."""
    times = [t for t in (st.get("error_since"), st.get("delivery_error_since")) if t]
    return min(times) if times else None


def feed_state_row(conn, feed_id):
    row = conn.execute("SELECT * FROM feed_state WHERE feed_id = ?", (feed_id,)).fetchone()
    return dict(row) if row else {}
