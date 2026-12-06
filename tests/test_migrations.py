# Upgrading data folders from earlier versions. Each test starts from files
# the way an older release left them and checks that the current code takes
# over without reposting, re-seeding or losing accounts.

import os
import sys
import json
import time
import sqlite3
import subprocess

import pytest
import yaml
from werkzeug.security import generate_password_hash

from prss.storage import data_paths
from prss.storage.db_connect import db
from prss.storage.meta_store import get_meta
from prss.storage.db_schema import DB_SCHEMA_VERSION
from prss.storage.secret_key import get_secret_key
from prss.migrate.run_migrations import initialize
from prss.config.config_store import load_config
from prss.config.config_normalize import CONFIG_VERSION, DEFAULT_INTERVAL
from prss.config.feed_lookup import find_feed
from prss.users.user_store import load_users
from prss.users.user_normalize import normalize_users
from prss.destinations.destination_key import url_key
from prss.scheduler.check_feed import check_feed
from conftest import ROOT

FIXTURE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures", "previous_release")
NOW = time.time()
TIME_COLUMNS = {
    "sent": ("first_sent", "last_seen"), "seeded": ("seeded_at",),
    "feed_state": ("last_checked", "last_success", "last_post_time"),
    "source_state": ("last_checked", "last_success", "last_parsed"),
    "deliveries": ("ts",), "login_failures": ("last",),
}


def _write(path, text):
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)


def _posted_titles(site):
    """Titles from both the generic webhook and Discord payloads."""
    out = []
    for p in site.posts:
        out.append(p.get("title") or (p.get("embeds") or [{}])[0].get("title"))
    return sorted(out)


@pytest.fixture
def fresh_dir(tmp_path):
    data_paths.set_data_dir(str(tmp_path))
    return tmp_path


def test_default_data_dir_is_still_the_project_folder():
    """Installs without PRSS_DATA_DIR kept their data next to main_web.py.
    The code moving into prss/ must not move where it looks."""
    env = {k: v for k, v in os.environ.items() if k != "PRSS_DATA_DIR"}
    out = subprocess.run([sys.executable, "-c", "from prss.storage import data_paths; print(data_paths.DATA_DIR)"],
                         cwd="/", env={**env, "PYTHONPATH": ROOT}, capture_output=True, text=True, check=True)
    assert out.stdout.strip() == ROOT
    assert os.path.exists(os.path.join(ROOT, "main_web.py"))


def test_previous_release_data_folder(fresh_dir, site):
    with open(os.path.join(FIXTURE, "meta.json")) as f:
        meta = json.load(f)
    old, new = meta["base"], site.url("")
    shift = NOW - meta["made"]
    with open(os.path.join(FIXTURE, "config.json")) as f:
        _write(data_paths.CONFIG_FILE, f.read().replace(old, new))
    with open(os.path.join(FIXTURE, "user.json")) as f:
        _write(data_paths.USER_FILE, f.read())
    with open(os.path.join(FIXTURE, "prss_state.sql")) as f:
        dump = f.read().replace(old, new)
    for path in ("/hook", "/discord"):
        dump = dump.replace(url_key(old + path), url_key(new + path))
    conn = sqlite3.connect(data_paths.DB_FILE)
    conn.executescript(dump)
    for table, cols in TIME_COLUMNS.items():
        for c in cols:
            conn.execute(f"UPDATE {table} SET {c} = {c} + ? WHERE {c} IS NOT NULL", (shift,))
    conn.commit()
    conn.close()

    report = initialize()
    assert any("config.json upgraded to version 5" in r for r in report)
    assert any("schema 4" in r for r in report)
    assert initialize() == []                   # once is enough
    cfg = load_config()
    # Everything keeps working as before: alerts on after 24 hours, no
    # templates, no filters, no digests, nowhere to send alerts yet.
    assert cfg["ALERTS"] == {"destinations": [], "default_after": 86400}
    for f in cfg["FEEDS"]:
        assert f["alert_enabled"] is True and f["alert_after"] == 86400
        assert "mode" not in f and "filters" not in f
        assert all("template" not in h for h in f["webhooks"])

    a = [{"title": "Old A", "guid": "a1", "date": NOW - 7200},
         {"title": "Posted A", "guid": "a2", "date": NOW - 600}]
    b = [{"title": "Old B", "link": "https://www.ex.test/b1?utm_source=x", "date": NOW - 7000},
         {"title": "Posted B", "link": "https://ex.test/b2", "date": NOW - 500}]
    site.feed("/a", lambda: a)
    site.feed("/b", lambda: b)
    site.receiver("/hook")
    site.receiver("/discord")
    feed = find_feed(load_config(), "feed-old")
    check_feed(feed)
    assert site.posts == []                     # nothing re-seeded or reposted
    a.append({"title": "Fresh A", "guid": "a3", "date": NOW - 60})
    b.append({"title": "Fresh B", "link": "https://ex.test/b3", "date": NOW - 30})
    check_feed(feed)
    assert _posted_titles(site) == ["Fresh A", "Fresh A", "Fresh B", "Fresh B"]

    with db() as conn:
        assert conn.execute("SELECT COUNT(*) FROM deliveries").fetchone()[0] == 8
        assert get_meta(conn, "schema_version") == str(DB_SCHEMA_VERSION)
    users = {u["username"]: u for u in load_users()}
    assert users["owner"]["role"] == "owner" and users["helper"]["session_epoch"] == 2
    paused = find_feed(load_config(), "feed-paused")
    assert paused["active"] is False and paused["update_interval"] == 600


def test_pre_sqlite_files_are_imported(fresh_dir, site):
    """sent_articles.yaml and feed_state.json, with the Discord-only
    "webhook_url" field in config.json."""
    hook = site.url("/discord")
    _write(data_paths.CONFIG_FILE, json.dumps({"FEEDS": [
        {"id": "f1", "name": "F", "url": site.url("/f"), "webhook_url": hook,
         "update_interval": "300", "active": "true"}]}))
    _write(data_paths.LEGACY_SENT_FILE, yaml.safe_dump({hook: ["g1"]}))
    checked = time.strftime("%Y-%m-%dT%H:%M:%S", time.gmtime(NOW - 600))
    _write(data_paths.LEGACY_STATE_FILE, json.dumps({"f1": {
        "status_code": 200, "last_checked": checked,
        "last_post": {"status": "Success", "timestamp": checked}}}))
    report = initialize()
    assert any("config.json upgraded" in r for r in report)
    assert any("1 seeded destination" in r for r in report)
    assert os.path.exists(data_paths.LEGACY_SENT_FILE + ".migrated")
    assert os.path.exists(data_paths.CONFIG_FILE + f".pre-v{CONFIG_VERSION}.bak")
    feed = find_feed(load_config(), "f1")
    assert feed["webhooks"][0]["type"] == "discord" and feed["active"] is True

    items = [{"title": "Already sent", "guid": "g1", "date": NOW - 3600},
             {"title": "New", "guid": "g2", "date": NOW - 60}]
    site.feed("/f", lambda: items)
    site.receiver("/discord")
    check_feed(feed)
    assert _posted_titles(site) == ["New"]     # seeded state carried over, g1 remembered
    assert initialize() == []


def test_oldest_global_sent_list(fresh_dir, site):
    hook = site.url("/discord")
    _write(data_paths.CONFIG_FILE, json.dumps({"FEEDS": [
        {"id": "f1", "url": site.url("/f"), "webhook_urls": [hook]}]}))
    _write(data_paths.LEGACY_SENT_FILE, yaml.safe_dump(["g1", "g2"]))
    initialize()
    with db() as conn:
        rows = {r[0] for r in conn.execute("SELECT article_id FROM sent WHERE webhook = ?", (url_key(hook),))}
    assert rows == {"g1", "g2"}


def test_schema_1_database_is_upgraded(fresh_dir):
    """Schema 1 had one state row per feed and no per-source table."""
    _write(data_paths.CONFIG_FILE, json.dumps({"FEEDS": [{"id": "f1", "url": "https://ex.test/f", "webhooks": []}]}))
    conn = sqlite3.connect(data_paths.DB_FILE)
    conn.executescript("""
        CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT);
        INSERT INTO meta VALUES ('schema_version', '1');
        CREATE TABLE seeded (feed_id TEXT NOT NULL, webhook TEXT NOT NULL, seeded_at REAL NOT NULL,
            PRIMARY KEY (feed_id, webhook)) WITHOUT ROWID;
        INSERT INTO seeded VALUES ('f1', 'abc', 1700000000);
        CREATE TABLE feed_state (feed_id TEXT PRIMARY KEY, status_code INTEGER, error TEXT,
            redirected_to TEXT, redirect_code INTEGER, last_checked REAL, last_success REAL,
            failures INTEGER NOT NULL DEFAULT 0, last_post_status TEXT, last_post_time REAL,
            last_post_ok INTEGER, etag TEXT, modified TEXT, force_requested REAL, checking_since REAL);
        INSERT INTO feed_state(feed_id, last_checked, etag) VALUES ('f1', 1700000100, '"v1"');
    """)
    conn.commit()
    conn.close()
    report = initialize()
    assert any("schema 2" in r for r in report) and any("schema 3" in r for r in report)
    with db() as conn:
        row = conn.execute("SELECT * FROM source_state").fetchone()
        assert (row["url"], row["etag"], row["last_success"], row["last_parsed"]) == \
            ("https://ex.test/f", '"v1"', 1700000100, 1700000100)


def test_single_user_file_from_first_versions(fresh_dir):
    _write(data_paths.USER_FILE, json.dumps({"username": "zed", "password": generate_password_hash("pw123456")}))
    report = initialize()
    assert any("user.json normalized" in r for r in report)
    users = load_users()
    assert len(users) == 1 and users[0]["role"] == "owner" and users[0]["id"]


def test_damaged_files_are_left_alone(fresh_dir):
    _write(data_paths.CONFIG_FILE, "{broken")
    _write(data_paths.USER_FILE, "{broken")
    report = initialize()
    assert any("config.json can not be read" in r for r in report)
    with open(data_paths.CONFIG_FILE) as f:
        assert f.read() == "{broken"


def test_infinity_in_files_does_not_crash(fresh_dir):
    """json accepts Infinity, and int(inf) raises OverflowError."""
    _write(data_paths.CONFIG_FILE, '{"FEEDS": [{"id": "f1", "url": "https://ex.test/f", "update_interval": Infinity}]}')
    initialize()
    assert load_config()["FEEDS"][0]["update_interval"] == DEFAULT_INTERVAL
    users, _ = normalize_users([{"username": "a", "password": "x", "session_epoch": float("inf")}])
    assert users[0]["session_epoch"] == 0


def test_short_secret_key_is_replaced(fresh_dir):
    with open(data_paths.SECRET_KEY_FILE, "wb") as f:
        f.write(b"x")
    assert len(get_secret_key()) >= 16
