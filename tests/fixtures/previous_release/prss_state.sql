BEGIN TRANSACTION;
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
INSERT INTO "deliveries" VALUES(1,1796527814.5510922,'feed-old','Old feed','generic','Posted A',NULL,'Sent',1);
INSERT INTO "deliveries" VALUES(2,1796527814.9536004,'feed-old','Old feed','generic','Posted B','https://ex.test/b2','Sent',1);
INSERT INTO "deliveries" VALUES(3,1796527814.9574063,'feed-old','Old feed','disc','Posted A',NULL,'Sent',1);
INSERT INTO "deliveries" VALUES(4,1796527815.3595867,'feed-old','Old feed','disc','Posted B','https://ex.test/b2','Sent',1);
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
    checking_since   REAL
);
INSERT INTO "feed_state" VALUES('feed-old',NULL,NULL,NULL,NULL,1796527814.5472329,1796527814.5472329,0,'Posted 4 articles',1796527815.3627272,1,NULL,NULL,NULL,NULL);
CREATE TABLE login_failures (
    key   TEXT PRIMARY KEY,
    count INTEGER NOT NULL,
    last  REAL NOT NULL
);
CREATE TABLE meta (
    key   TEXT PRIMARY KEY,
    value TEXT
);
INSERT INTO "meta" VALUES('schema_version','3');
CREATE TABLE seeded (
    feed_id   TEXT NOT NULL,
    webhook   TEXT NOT NULL,
    seeded_at REAL NOT NULL,
    PRIMARY KEY (feed_id, webhook)
) WITHOUT ROWID;
INSERT INTO "seeded" VALUES('feed-old','8cafb1cdad12ed34b12ad6cf4a3dc3c6',1796527814.5374908);
INSERT INTO "seeded" VALUES('feed-old','cdc2a9e22422139f8855352d9cd577b0',1796527814.5392089);
CREATE TABLE sent (
    webhook    TEXT NOT NULL,
    article_id TEXT NOT NULL,
    first_sent REAL NOT NULL,
    last_seen  REAL NOT NULL,
    PRIMARY KEY (webhook, article_id)
) WITHOUT ROWID;
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','a1',1796527814.5374908,1796527814.5490766);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','a2',1796527814.5499537,1796527814.5499537);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','https://ex.test/b2',1796527814.9517977,1796527814.9517977);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','https://www.ex.test/b1?utm_source=x',1796527814.5374908,1796527814.5490766);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~lt:1f004ad4cb28408bc5898e3e',1796527814.9517977,1796527814.9517977);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~lt:71abb566bdfbf535e721ca43',1796527814.5374908,1796527814.5490766);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~tp:5e0caa4bbf3da40bb2713186',1796527814.9517977,1796527814.9517977);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~tp:9b183a42889efa8229535881',1796527814.5374908,1796527814.5490766);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~tp:e07926ba280868a782a60c77',1796527814.5499537,1796527814.5499537);
INSERT INTO "sent" VALUES('8cafb1cdad12ed34b12ad6cf4a3dc3c6','~tp:ed7cebf035581336f20dc609',1796527814.5374908,1796527814.5490766);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','a1',1796527814.5392089,1796527814.9551194);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','a2',1796527814.9561482,1796527814.9561482);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','https://ex.test/b2',1796527815.3577192,1796527815.3577192);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','https://www.ex.test/b1?utm_source=x',1796527814.5392089,1796527814.9551194);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~lt:1f004ad4cb28408bc5898e3e',1796527815.3577192,1796527815.3577192);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~lt:71abb566bdfbf535e721ca43',1796527814.5392089,1796527814.9551194);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~tp:5e0caa4bbf3da40bb2713186',1796527815.3577192,1796527815.3577192);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~tp:9b183a42889efa8229535881',1796527814.5392089,1796527814.9551194);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~tp:e07926ba280868a782a60c77',1796527814.9561482,1796527814.9561482);
INSERT INTO "sent" VALUES('cdc2a9e22422139f8855352d9cd577b0','~tp:ed7cebf035581336f20dc609',1796527814.5392089,1796527814.9551194);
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
INSERT INTO "source_state" VALUES('feed-old','http://127.0.0.1:42009/a',200,NULL,NULL,NULL,1796527814.5472329,1796527814.5472329,0,NULL,NULL,1796527814.5472329);
INSERT INTO "source_state" VALUES('feed-old','http://127.0.0.1:42009/b',200,NULL,NULL,NULL,1796527814.5472329,1796527814.5472329,0,NULL,NULL,1796527814.5472329);
CREATE INDEX sent_last_seen ON sent(last_seen);
DELETE FROM "sqlite_sequence";
INSERT INTO "sqlite_sequence" VALUES('deliveries',4);
COMMIT;
