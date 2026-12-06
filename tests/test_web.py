# Web UI checks: sign-in, redirects, damaged data files, form input.

import json
import sqlite3

import pytest

from werkzeug.security import generate_password_hash

from prss.storage import data_paths
from prss.storage.db_connect import db
from prss.storage.meta_store import get_meta
from prss.storage.db_schema import DB_SCHEMA_VERSION
from prss.migrate.run_migrations import initialize
from prss.config.config_store import save_config
from prss.users.user_store import edit_users, load_users
from prss.state.scheduler_heartbeat import heartbeat
from prss.state.login_throttle import FREE_ATTEMPTS_ADDRESS
from prss.web.safe_redirect import safe_next


@pytest.fixture
def web(data_dir):
    from prss.web.app import create_app
    app = create_app()
    app.config.update(TESTING=True)
    yield app, app.test_client()


def csrf(client):
    """A form token, from whichever page this client can open."""
    for page in ("/login", "/settings"):
        client.get(page)
        with client.session_transaction() as s:
            if "csrf" in s:
                return s["csrf"]
    raise AssertionError("no CSRF token issued")


def make_owner(password="correct horse"):
    with edit_users() as users:
        users.append({"id": "u1", "username": "owner", "role": "owner", "session_epoch": 0,
                      "password": generate_password_hash(password)})


def login(client, next_url=None, password="correct horse"):
    token = csrf(client)
    url = "/login" + (f"?next={next_url}" if next_url else "")
    return client.post(url, data={"username": "owner", "password": password, "csrf_token": token})


@pytest.mark.parametrize("target,ok", [
    ("/settings", True), ("/edit/x?y=1", True),
    ("//evil.test/", False), ("/\\evil.test", False), ("https://evil.test/", False),
    ("/%0d%0aSet-Cookie:x", True), ("javascript:alert(1)", False), ("", False),
])
def test_safe_next(web, target, ok):
    app, _ = web
    with app.test_request_context("/"):
        assert (safe_next(target) == target) is ok


def test_login_does_not_redirect_off_site(web):
    _, client = web
    make_owner()
    r = login(client, next_url="/%5Cevil.test")
    assert r.status_code == 302
    assert r.headers["Location"] in ("/", "http://localhost/")


def test_corrupt_user_file_blocks_setup(web):
    _, client = web
    with open(data_paths.USER_FILE, "w") as f:
        f.write("{broken")
    r = client.get("/setup")
    assert r.status_code == 503
    r = client.post("/setup", data={"username": "attacker", "password": "12345678", "confirm": "12345678"})
    assert r.status_code == 503
    with open(data_paths.USER_FILE) as f:
        assert f.read() == "{broken"


def test_corrupt_config_is_never_overwritten(web):
    _, client = web
    make_owner()
    login(client)
    with open(data_paths.CONFIG_FILE, "w") as f:
        f.write("{broken")
    token = csrf(client)
    r = client.post("/add", data={"csrf_token": token, "url": "https://ex.test/feed", "name": "x",
                                  "interval_value": "5", "interval_unit": "minutes",
                                  "dest_type": "webhook", "dest_url": "https://ex.test/hook"})
    assert r.status_code == 302
    with open(data_paths.CONFIG_FILE) as f:
        assert f.read() == "{broken"


def test_infinite_interval_is_a_form_error(web):
    _, client = web
    make_owner()
    login(client)
    token = csrf(client)
    r = client.post("/add", data={"csrf_token": token, "url": "https://ex.test/feed",
                                  "interval_value": "inf", "interval_unit": "hours",
                                  "dest_type": "webhook", "dest_url": "https://ex.test/hook"})
    assert r.status_code == 400


def test_password_spraying_is_throttled_per_address(web):
    _, client = web
    make_owner()
    for i in range(FREE_ATTEMPTS_ADDRESS):
        token = csrf(client)
        client.post("/login", data={"username": f"user{i}", "password": "nope", "csrf_token": token})
    token = csrf(client)
    r = client.post("/login", data={"username": "owner", "password": "correct horse", "csrf_token": token})
    assert r.status_code == 429


def test_csrf_failure_ignores_foreign_referrer(web):
    _, client = web
    make_owner()
    login(client)
    r = client.post("/logout", headers={"Referer": "https://evil.test/x"})
    assert r.status_code == 302
    assert "evil.test" not in r.headers["Location"]


def test_healthz_reports_scheduler(web):
    _, client = web
    assert client.get("/healthz").status_code == 503
    with db() as conn:
        heartbeat(conn)
    assert client.get("/healthz").status_code == 200


def test_old_password_hash_is_upgraded(web):
    _, client = web
    with edit_users() as users:
        users.append({"id": "u1", "username": "owner", "role": "owner", "session_epoch": 0,
                      "password": generate_password_hash("correct horse", method="pbkdf2:sha256")})
    assert login(client).status_code == 302
    assert load_users()[0]["password"].startswith("scrypt:")


def test_schema_2_database_is_upgraded(tmp_path):
    data_paths.set_data_dir(str(tmp_path))
    save_config({"FEEDS": [{"id": "f1", "url": "https://ex.test/f", "webhooks": []}]})
    conn = sqlite3.connect(data_paths.DB_FILE)
    conn.executescript("""
        CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT);
        INSERT INTO meta VALUES ('schema_version', '2');
        CREATE TABLE source_state (feed_id TEXT NOT NULL, url TEXT NOT NULL, status_code INTEGER,
            error TEXT, redirected_to TEXT, redirect_code INTEGER, last_checked REAL, last_success REAL,
            failures INTEGER NOT NULL DEFAULT 0, etag TEXT, modified TEXT,
            PRIMARY KEY (feed_id, url)) WITHOUT ROWID;
        INSERT INTO source_state(feed_id, url, last_success) VALUES ('f1', 'https://ex.test/f', 1700000000);
    """)
    conn.commit()
    conn.close()
    report = initialize()
    assert any("schema 3" in line for line in report)
    with db() as conn:
        row = conn.execute("SELECT last_parsed FROM source_state").fetchone()
        assert row[0] == 1700000000
        assert get_meta(conn, "schema_version") == str(DB_SCHEMA_VERSION)
    assert initialize() == []


def test_every_page_renders(web):
    _, client = web
    make_owner()
    login(client)
    save_config({"FEEDS": [{"id": "f1", "name": "F", "url": "https://ex.test/f",
                                 "webhooks": [{"type": "discord", "url": "https://discord.com/api/webhooks/1/abc"}]}]})
    for page in ("/", "/digests", "/add", "/add?mode=digest", "/edit/f1", "/feeds/bulk", "/settings",
                 "/settings/users/add", "/settings/two-factor", "/alerts", "/feeds/opml", "/feeds/opml/export",
                 "/backup-restore", "/backup/download", "/backup/users/download", "/api/status"):
        r = client.get(page)
        assert r.status_code == 200, page
    assert json.loads(client.get("/api/status").data)["feeds"][0]["active"] is True


def test_previous_release_accounts_sign_in(web):
    """user.json from the release before the restructure, as written."""
    import os
    _, client = web
    fixture = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures", "previous_release", "user.json")
    with open(fixture) as f, open(data_paths.USER_FILE, "w") as out:
        out.write(f.read())
    assert login(client).status_code == 302
    assert client.get("/settings").status_code == 200


def test_oversized_script_request_gets_json(web):
    _, client = web
    make_owner()
    login(client)
    token = csrf(client)
    r = client.post("/api/preview", data=b"x" * (6 * 1024 * 1024),
                    headers={"X-Requested-With": "fetch", "X-CSRF-Token": token, "Content-Type": "application/json"})
    assert r.status_code == 413 and r.get_json()["ok"] is False


def test_feed_lifecycle_through_the_ui(web):
    _, client = web
    make_owner()
    login(client)
    token = csrf(client)
    r = client.post("/add", data={"csrf_token": token, "url": "https://ex.test/feed", "name": "X",
                                  "interval_value": "5", "interval_unit": "minutes", "active": "true",
                                  "dest_type": "webhook", "dest_url": "https://ex.test/hook"})
    assert r.status_code == 302
    from prss.config.config_store import load_config
    fid = load_config()["FEEDS"][0]["id"]
    assert client.post(f"/toggle_pause/{fid}", data={"csrf_token": token}).status_code == 302
    assert load_config()["FEEDS"][0]["active"] is False
    r = client.post(f"/force_check/{fid}", headers={"X-Requested-With": "fetch", "X-CSRF-Token": token})
    assert r.get_json()["ok"] is True
    assert client.post(f"/delete/{fid}", data={"csrf_token": token}).status_code == 302
    assert load_config()["FEEDS"] == []
