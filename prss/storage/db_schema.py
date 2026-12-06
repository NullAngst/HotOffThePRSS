# The current layout of prss_state.db. Creating it is idempotent; upgrades
# from older layouts live in prss/migrate.

# 1: initial SQLite layout.  2: per-source state (source_state).
# 3: source_state.last_parsed (time of the last full download and parse).
# 4: alerts and digests (feed_state issue and digest columns, digest_queue,
#    alerts), and used 2FA codes (totp_used).
DB_SCHEMA_VERSION = 4

# Columns schema 4 added to feed_state, with their types. The migration adds
# them to older databases; SCHEMA below has them for new ones.
FEED_STATE_V4_COLUMNS = {
    "error_since": "REAL",           # first failed check of the current fetch problem
    "delivery_error_since": "REAL",  # first failed post of the current delivery problem
    "alert_sent_at": "REAL",         # alert raised for the current problem
    "last_digest": "REAL",           # end of the last digest window
    "digest_force": "INTEGER",       # Send digest now was pressed
    "digest_continue": "INTEGER",    # a digest was too long for one round
}

SCHEMA = """
CREATE TABLE IF NOT EXISTS meta (
    key   TEXT PRIMARY KEY,
    value TEXT
);
CREATE TABLE IF NOT EXISTS sent (
    webhook    TEXT NOT NULL,
    article_id TEXT NOT NULL,
    first_sent REAL NOT NULL,
    last_seen  REAL NOT NULL,
    PRIMARY KEY (webhook, article_id)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS sent_last_seen ON sent(last_seen);
CREATE TABLE IF NOT EXISTS seeded (
    feed_id   TEXT NOT NULL,
    webhook   TEXT NOT NULL,
    seeded_at REAL NOT NULL,
    PRIMARY KEY (feed_id, webhook)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS feed_state (
    feed_id          TEXT PRIMARY KEY,
    status_code      INTEGER,
    error            TEXT,
    redirected_to    TEXT,
    redirect_code    INTEGER,
    last_checked     REAL,
    last_success     REAL,
    failures         INTEGER NOT NULL DEFAULT 0,
    last_post_status TEXT,
    last_post_time   REAL,
    last_post_ok     INTEGER,
    etag             TEXT,
    modified         TEXT,
    force_requested  REAL,
    checking_since   REAL,
    error_since          REAL,
    delivery_error_since REAL,
    alert_sent_at        REAL,
    last_digest          REAL,
    digest_force         INTEGER,
    digest_continue      INTEGER
);
CREATE TABLE IF NOT EXISTS source_state (
    feed_id       TEXT NOT NULL,
    url           TEXT NOT NULL,
    status_code   INTEGER,
    error         TEXT,
    redirected_to TEXT,
    redirect_code INTEGER,
    last_checked  REAL,
    last_success  REAL,
    failures      INTEGER NOT NULL DEFAULT 0,
    etag          TEXT,
    modified      TEXT,
    last_parsed   REAL,
    PRIMARY KEY (feed_id, url)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS deliveries (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    ts            REAL NOT NULL,
    feed_id       TEXT,
    feed_name     TEXT,
    webhook_label TEXT,
    title         TEXT,
    link          TEXT,
    status        TEXT,
    ok            INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS digest_queue (
    webhook    TEXT NOT NULL,
    feed_id    TEXT NOT NULL,
    article_id TEXT NOT NULL,
    title      TEXT NOT NULL,
    link       TEXT,
    published  REAL,
    queued_at  REAL NOT NULL,
    PRIMARY KEY (webhook, feed_id, article_id)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS alerts (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    ts        REAL NOT NULL,
    feed_id   TEXT,
    feed_name TEXT,
    kind      TEXT NOT NULL,
    message   TEXT,
    status    TEXT,
    ok        INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS totp_used (
    user_id TEXT PRIMARY KEY,
    step    INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS login_failures (
    key   TEXT PRIMARY KEY,
    count INTEGER NOT NULL,
    last  REAL NOT NULL
);
"""


def create_tables(conn):
    conn.executescript(SCHEMA)
