# Per-source health and cache headers. A feed has one row per address.

def update_source_state(conn, feed_id, url, **fields):
    """Upsert. Field names come from code, never from a request."""
    if not fields:
        return
    cols = ", ".join(fields)
    marks = ", ".join("?" for _ in fields)
    updates = ", ".join(f"{c} = excluded.{c}" for c in fields)
    conn.execute(
        f"INSERT INTO source_state(feed_id, url, {cols}) VALUES (?, ?, {marks}) "
        f"ON CONFLICT(feed_id, url) DO UPDATE SET {updates}",
        (feed_id, url, *fields.values()),
    )


def source_states(conn, feed_id=None):
    """{feed_id: {url: row}} for every feed, or {url: row} for one."""
    if feed_id is not None:
        rows = conn.execute("SELECT * FROM source_state WHERE feed_id = ?", (feed_id,))
        return {r["url"]: dict(r) for r in rows}
    out = {}
    for r in conn.execute("SELECT * FROM source_state"):
        out.setdefault(r["feed_id"], {})[r["url"]] = dict(r)
    return out


def redirect_target(conn, feed_id, url):
    row = conn.execute("SELECT redirected_to FROM source_state WHERE feed_id = ? AND url = ?",
                       (feed_id, url)).fetchone()
    return row["redirected_to"] if row else None
