package storage

// DBSchemaVersion is the layout of prss_state.db, the same number the last
// Python release used:
//
//	1 initial layout  2 per-source state  3 source_state.last_parsed
//	4 alerts, digests and used 2FA codes
//
// This program reads and writes schema 4 exactly as the Python release did,
// so the same data folder works with either. Older layouts are upgraded by
// that Python release, not here (see internal/migrate).
const DBSchemaVersion = 4

// Schema creates every table. Idempotent.
const Schema = `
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
`

// CreateTables makes sure every table exists.
func CreateTables(q Querier) error {
	_, err := q.Exec(Schema)
	return err
}
