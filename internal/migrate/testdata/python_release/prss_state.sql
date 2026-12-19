BEGIN TRANSACTION;
CREATE TABLE alerts (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    ts        REAL NOT NULL,
    feed_id   TEXT,
    feed_name TEXT,
    kind      TEXT NOT NULL,
    message   TEXT,
    status    TEXT,
    ok        INTEGER NOT NULL
);
CREATE TABLE deliveries (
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
INSERT INTO "deliveries" VALUES(1,1797700937.0815263,'feed-news','News','generic','Posted A3','https://ex.test/a3','Sent',1);
INSERT INTO "deliveries" VALUES(2,1797700937.0839033,'feed-news','News','generic','Posted B2 <3','https://ex.test/b2','Sent',1);
INSERT INTO "deliveries" VALUES(3,1797700937.0871728,'feed-news','News','disc','Posted A3','https://ex.test/a3','Sent',1);
INSERT INTO "deliveries" VALUES(4,1797700937.0893533,'feed-news','News','disc','Posted B2 <3','https://ex.test/b2','Sent',1);
CREATE TABLE digest_queue (
    webhook    TEXT NOT NULL,
    feed_id    TEXT NOT NULL,
    article_id TEXT NOT NULL,
    title      TEXT NOT NULL,
    link       TEXT,
    published  REAL,
    queued_at  REAL NOT NULL,
    PRIMARY KEY (webhook, feed_id, article_id)
) WITHOUT ROWID;
INSERT INTO "digest_queue" VALUES('09d00411cacf05572501d87849db67f5','feed-digest','d-2','Digest queued 1','https://ex.test/d2',1797700736.0,1797700937.0996318);
INSERT INTO "digest_queue" VALUES('09d00411cacf05572501d87849db67f5','feed-digest','d-3','Digest queued 2','https://ex.test/d3',1797700786.0,1797700937.0996318);
CREATE TABLE feed_state (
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
INSERT INTO "feed_state" VALUES('feed-news',NULL,NULL,NULL,NULL,1797700937.074301,1797700937.074301,0,'Posted 4 articles',1797700937.0904176,1,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL);
INSERT INTO "feed_state" VALUES('feed-digest',200,NULL,NULL,NULL,1797700937.09759,1797700937.09759,0,'2 articles waiting for the next digest',1797700937.0602965,1,NULL,NULL,NULL,NULL,NULL,NULL,NULL,1797700937.0547395,NULL,NULL);
CREATE TABLE login_failures (
    key   TEXT PRIMARY KEY,
    count INTEGER NOT NULL,
    last  REAL NOT NULL
);
CREATE TABLE meta (
    key   TEXT PRIMARY KEY,
    value TEXT
);
INSERT INTO "meta" VALUES('schema_version','4');
CREATE TABLE seeded (
    feed_id   TEXT NOT NULL,
    webhook   TEXT NOT NULL,
    seeded_at REAL NOT NULL,
    PRIMARY KEY (feed_id, webhook)
) WITHOUT ROWID;
INSERT INTO "seeded" VALUES('feed-digest','09d00411cacf05572501d87849db67f5',1797700937.0582864);
INSERT INTO "seeded" VALUES('feed-news','a2f5b2dd604b66e87d5dbc0d9b5a29e7',1797700937.0390344);
INSERT INTO "seeded" VALUES('feed-news','df5c368acf2c52e36f703ce04db43aef',1797700937.0423882);
CREATE TABLE sent (
    webhook    TEXT NOT NULL,
    article_id TEXT NOT NULL,
    first_sent REAL NOT NULL,
    last_seen  REAL NOT NULL,
    PRIMARY KEY (webhook, article_id)
) WITHOUT ROWID;
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','d-1',1797700937.0582864,1797700937.0996318);
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','d-2',1797700937.0996318,1797700937.0996318);
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','d-3',1797700937.0996318,1797700937.0996318);
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','~tp:3682e6ba60bbe6d8af10be2a',1797700937.0582864,1797700937.0996318);
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','~tp:b0b760c9c0612ef7553defe5',1797700937.0996318,1797700937.0996318);
INSERT INTO "sent" VALUES('09d00411cacf05572501d87849db67f5','~tp:d3f739eac941d1a5518086e1',1797700937.0996318,1797700937.0996318);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','a-1',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','a-2',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','a-3',1797700937.0785945,1797700937.0785945);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','a-4',1797700937.0770586,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','tag:ex.test,2026:b-1',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','tag:ex.test,2026:b-2',1797700937.0817721,1797700937.0817721);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:1490327e79edac893941a1b3',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:1c249059a58aa207cb0f841d',1797700937.0785945,1797700937.0785945);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:2fe6cfd0d2c6c545f8d2a2a3',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:c90225ae56d14481d2b8ca36',1797700937.0390344,1797700937.0770586);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:cae14089952e48c3f6f97718',1797700937.0817721,1797700937.0817721);
INSERT INTO "sent" VALUES('a2f5b2dd604b66e87d5dbc0d9b5a29e7','~tp:e94638dc2c203830e6d13aef',1797700937.0770586,1797700937.0770586);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','a-1',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','a-2',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','a-3',1797700937.0857146,1797700937.0857146);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','a-4',1797700937.0849016,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','tag:ex.test,2026:b-1',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','tag:ex.test,2026:b-2',1797700937.0874705,1797700937.0874705);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:1490327e79edac893941a1b3',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:1c249059a58aa207cb0f841d',1797700937.0857146,1797700937.0857146);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:2fe6cfd0d2c6c545f8d2a2a3',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:c90225ae56d14481d2b8ca36',1797700937.0423882,1797700937.0849016);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:cae14089952e48c3f6f97718',1797700937.0874705,1797700937.0874705);
INSERT INTO "sent" VALUES('df5c368acf2c52e36f703ce04db43aef','~tp:e94638dc2c203830e6d13aef',1797700937.0849016,1797700937.0849016);
CREATE TABLE source_state (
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
INSERT INTO "source_state" VALUES('feed-digest','http://127.0.0.1:39513/d',200,NULL,NULL,NULL,1797700937.09759,1797700937.09759,0,NULL,NULL,1797700937.09759);
INSERT INTO "source_state" VALUES('feed-news','http://127.0.0.1:39513/a',200,NULL,NULL,NULL,1797700937.074301,1797700937.074301,0,NULL,NULL,1797700937.074301);
INSERT INTO "source_state" VALUES('feed-news','http://127.0.0.1:39513/b',200,NULL,NULL,NULL,1797700937.074301,1797700937.074301,0,NULL,NULL,1797700937.074301);
CREATE TABLE totp_used (
    user_id TEXT PRIMARY KEY,
    step    INTEGER NOT NULL
);
INSERT INTO "totp_used" VALUES('19bf0b54-8276-4c30-b599-03bf4b4eb40e',59923364);
CREATE INDEX sent_last_seen ON sent(last_seen);
DELETE FROM "sqlite_sequence";
INSERT INTO "sqlite_sequence" VALUES('deliveries',4);
COMMIT;
