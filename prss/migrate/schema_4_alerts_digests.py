# Step to schema 4: columns and tables for alerts, digests and 2FA.
#
# The new tables are created by create_tables() before any step runs. This
# step adds the new feed_state columns to an older database. A feed that is
# already failing counts its problem from the upgrade, not from whenever it
# started, so upgrading never sends a burst of alerts at once; if the
# problem is still there a full alert period later, the alert goes out then.

import time

from prss.storage.db_connect import transaction
from prss.storage.meta_store import set_meta
from prss.storage.db_schema import FEED_STATE_V4_COLUMNS


def upgrade_to_schema_4(conn, fresh):
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(feed_state)")}
    now = time.time()
    with transaction(conn):
        for name, kind in FEED_STATE_V4_COLUMNS.items():
            if name not in cols:
                conn.execute(f"ALTER TABLE feed_state ADD COLUMN {name} {kind}")
        conn.execute("UPDATE feed_state SET error_since = ? WHERE error IS NOT NULL AND error_since IS NULL", (now,))
        conn.execute("UPDATE feed_state SET delivery_error_since = ? WHERE last_post_ok = 0 "
                     "AND last_post_status IS NOT NULL AND last_post_status != 'No destinations configured' "
                     "AND delivery_error_since IS NULL", (now,))
        set_meta(conn, "schema_version", 4)
    return [] if fresh else ["database upgraded to schema 4 (alerts, digests, 2FA)"]
