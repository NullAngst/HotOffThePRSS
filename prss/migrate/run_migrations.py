# Brings a data folder from any earlier version up to date. Runs on every
# start (the Docker entrypoint calls it before anything else, and the web UI
# and scheduler call it again on import) and does nothing once everything is
# current. Safe to run from several processes at once.
#
# This file owns the order of the steps. Each step lives in its own file,
# does one upgrade, and returns lines for the log.
#
#   python3 -m prss.migrate.run_migrations

from prss.storage import data_paths
from prss.storage.db_connect import db
from prss.storage.db_schema import DB_SCHEMA_VERSION, create_tables
from prss.storage.file_lock import file_lock
from prss.storage.meta_store import get_meta
from prss.migrate.config_file import upgrade_config_file
from prss.migrate.users_file import upgrade_users_file
from prss.migrate.schema_1_legacy_import import upgrade_to_schema_1
from prss.migrate.schema_2_source_state import upgrade_to_schema_2
from prss.migrate.schema_3_last_parsed import upgrade_to_schema_3
from prss.migrate.schema_4_alerts_digests import upgrade_to_schema_4

DB_STEPS = (
    (1, upgrade_to_schema_1),
    (2, upgrade_to_schema_2),
    (3, upgrade_to_schema_3),
    (4, upgrade_to_schema_4),
)


def _schema_version(conn):
    try:
        return int(get_meta(conn, "schema_version", "0") or 0)
    except ValueError:
        return 0


def initialize():
    data_paths.ensure_data_dir()
    with file_lock("migrate"):
        report = []
        report += upgrade_config_file()
        report += upgrade_users_file()
        with db() as conn:
            create_tables(conn)
            start = _schema_version(conn)
            if start > DB_SCHEMA_VERSION:
                report.append(f"prss_state.db is schema {start}, newer than this version knows "
                              f"({DB_SCHEMA_VERSION}); it was left as it is")
            for target, step in DB_STEPS:
                if start < target:
                    report += step(conn, fresh=start == 0)
        for line in report:
            print(f"[migrate] {line}", flush=True)
        return report


if __name__ == "__main__":
    initialize()
