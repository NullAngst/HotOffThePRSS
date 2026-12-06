# Step to schema 3: source_state.last_parsed, the time of the last full
# download. It starts at the last success, the closest value earlier
# versions kept, so a source that has not worked for a month is re-seeded
# instead of reposting old articles.

from prss.storage.db_connect import transaction
from prss.storage.meta_store import set_meta


def upgrade_to_schema_3(conn, fresh):
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(source_state)")}
    with transaction(conn):
        if "last_parsed" not in cols:
            conn.execute("ALTER TABLE source_state ADD COLUMN last_parsed REAL")
        conn.execute("UPDATE source_state SET last_parsed = last_success WHERE last_parsed IS NULL")
        set_meta(conn, "schema_version", 3)
    return [] if fresh else ["database upgraded to schema 3 (per-source download time)"]
