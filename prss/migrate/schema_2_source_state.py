# Step to schema 2: per-source state. Each feed's health and cache headers
# move to its (only) source, so a feed that was already running is not
# treated as a new source and does not re-seed.

import time

from prss.storage.db_connect import transaction
from prss.storage.meta_store import set_meta
from prss.config.config_store import load_config


def upgrade_to_schema_2(conn, fresh):
    primary = {f["id"]: f["url"] for f in load_config()["FEEDS"]}
    moved = 0
    with transaction(conn):
        for r in conn.execute("SELECT * FROM feed_state").fetchall():
            url = primary.get(r["feed_id"])
            if not url:
                continue
            last_success = r["last_success"]
            if last_success is None and conn.execute(
                    "SELECT 1 FROM seeded WHERE feed_id = ? LIMIT 1", (r["feed_id"],)).fetchone():
                last_success = r["last_checked"] or time.time()
            conn.execute(
                "INSERT OR IGNORE INTO source_state(feed_id, url, status_code, error, redirected_to, "
                "redirect_code, last_checked, last_success, failures, etag, modified) "
                "VALUES (?,?,?,?,?,?,?,?,?,?,?)",
                (r["feed_id"], url, r["status_code"], r["error"], r["redirected_to"], r["redirect_code"],
                 r["last_checked"], last_success, r["failures"] or 0, r["etag"], r["modified"]))
            moved += 1
        set_meta(conn, "schema_version", 2)
    return [f"database upgraded to schema 2 ({moved} feed(s) moved to per-source state)"] if moved else []
