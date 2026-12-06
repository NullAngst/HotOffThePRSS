# Which articles each destination has already received, and which
# (feed, destination) pairs have been seeded.
#
# A destination's memory is keyed by destination_key(), never by the feed,
# so two feeds sharing a destination share one memory.

CHUNK = 500


def mark_sent(conn, key, ids, now):
    """Record ids as sent, or refresh their "last seen" time."""
    conn.executemany(
        "INSERT INTO sent(webhook, article_id, first_sent, last_seen) VALUES (?,?,?,?) "
        "ON CONFLICT(webhook, article_id) DO UPDATE SET last_seen = excluded.last_seen",
        [(key, i, now, now) for i in dict.fromkeys(ids)],
    )


def unmark_sent(conn, key, ids):
    conn.executemany("DELETE FROM sent WHERE webhook = ? AND article_id = ?", [(key, i) for i in ids])


def known_ids(conn, key, ids):
    known = set()
    ids = list(dict.fromkeys(ids))
    for i in range(0, len(ids), CHUNK):
        chunk = ids[i:i + CHUNK]
        marks = ",".join("?" for _ in chunk)
        known.update(r[0] for r in conn.execute(
            f"SELECT article_id FROM sent WHERE webhook = ? AND article_id IN ({marks})",
            (key, *chunk)))
    return known


def seeded_keys(conn, feed_id):
    return {r[0] for r in conn.execute("SELECT webhook FROM seeded WHERE feed_id = ?", (feed_id,))}


def mark_seeded(conn, feed_id, key, now):
    conn.execute("INSERT OR REPLACE INTO seeded(feed_id, webhook, seeded_at) VALUES (?,?,?)",
                 (feed_id, key, now))
