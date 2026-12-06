# Articles waiting for a feed's next digest, per destination.

def queue_articles(conn, key, feed_id, items, now):
    """items: dicts with article_id, title, link, published."""
    conn.executemany(
        "INSERT OR IGNORE INTO digest_queue(webhook, feed_id, article_id, title, link, published, queued_at) "
        "VALUES (?,?,?,?,?,?,?)",
        [(key, feed_id, i["article_id"], i["title"], i["link"], i["published"], now) for i in items])


def queued_items(conn, key, feed_id):
    """Newest first, the order a digest lists them in."""
    return [dict(r) for r in conn.execute(
        "SELECT article_id, title, link, published FROM digest_queue WHERE webhook = ? AND feed_id = ? "
        "ORDER BY COALESCE(published, queued_at) DESC, article_id", (key, feed_id))]


def remove_items(conn, key, feed_id, article_ids):
    conn.executemany("DELETE FROM digest_queue WHERE webhook = ? AND feed_id = ? AND article_id = ?",
                     [(key, feed_id, a) for a in article_ids])


def waiting_counts(conn):
    """{feed_id: articles waiting}, counting an article once even when it
    waits for several destinations."""
    return {r[0]: r[1] for r in conn.execute(
        "SELECT feed_id, COUNT(DISTINCT article_id) FROM digest_queue GROUP BY feed_id")}


def drop_orphans(conn, live_pairs):
    """Rows for a feed or destination that no longer exists."""
    for r in conn.execute("SELECT DISTINCT feed_id, webhook FROM digest_queue").fetchall():
        if (r[0], r[1]) not in live_pairs:
            conn.execute("DELETE FROM digest_queue WHERE feed_id = ? AND webhook = ?", (r[0], r[1]))
