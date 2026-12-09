# Caching, compression and the smaller /api/status answers.

import gzip
import json

import pytest

from prss.config.config_store import load_config, save_config
from prss.storage.db_connect import db
from prss.state.delivery_log import log_delivery
from tests.test_web import make_owner, login

FEEDS = [{"name": "Plain", "url": "https://a.example/rss", "webhooks": [{"url": "https://discord.com/api/webhooks/1/a"}]},
         {"name": "Digest", "url": "https://b.example/rss", "webhooks": [{"url": "https://discord.com/api/webhooks/2/b"}],
          "mode": "digest", "digest_every": 86400}]


@pytest.fixture
def web(data_dir):
    from prss.web.app import create_app
    app = create_app()
    app.config.update(TESTING=True)
    yield app, app.test_client()


def signed_in(web):
    app, client = web
    make_owner()
    login(client)
    return app, client


def static_url(client):
    page = client.get("/").get_data(as_text=True)
    start = page.index("/static/app.css?v=")
    return page[start:page.index('"', start)]


def test_static_files_carry_no_session_cookie(web):
    _, client = signed_in(web)
    r = client.get(static_url(client))
    assert r.status_code == 200
    assert "Set-Cookie" not in r.headers
    assert "Cookie" not in r.headers.get("Vary", "")
    # Pages still renew it, so an open dashboard stays signed in.
    assert "Set-Cookie" in client.get("/").headers


def test_versioned_static_is_immutable(web):
    _, client = signed_in(web)
    url = static_url(client)
    r = client.get(url)
    assert "immutable" in r.headers["Cache-Control"]
    assert "Expires" not in r.headers
    assert "immutable" not in client.get("/static/app.css?v=old").headers["Cache-Control"]


def test_gzip_and_revalidation(web):
    _, client = signed_in(web)
    url = static_url(client)
    plain = client.get(url, headers={"Accept-Encoding": "identity"})
    assert "Content-Encoding" not in plain.headers
    zipped = client.get(url, headers={"Accept-Encoding": "gzip, br"})
    assert zipped.headers["Content-Encoding"] == "gzip"
    assert gzip.decompress(zipped.data) == plain.data
    assert "Accept-Encoding" in zipped.headers["Vary"]
    etag = zipped.headers["ETag"]
    assert etag.startswith("W/")
    again = client.get(url, headers={"Accept-Encoding": "gzip", "If-None-Match": etag})
    assert again.status_code == 304
    page = client.get("/", headers={"Accept-Encoding": "gzip"})
    assert page.headers["Content-Encoding"] == "gzip"
    assert b"<html" in gzip.decompress(page.data)


def test_status_board_and_after(web):
    _, client = signed_in(web)
    save_config({"FEEDS": FEEDS})
    feeds = {f["name"]: f for f in load_config()["FEEDS"]}
    ids = {name: f["id"] for name, f in feeds.items()}
    with db() as conn:
        for n in range(3):
            log_delivery(conn, feeds["Plain"], "chan", f"Item {n}", "https://a.example/x", "200", True)

    def status(query=""):
        return json.loads(client.get("/api/status" + query, headers={"X-Requested-With": "fetch"}).data)

    full = status()
    assert {f["id"] for f in full["feeds"]} == set(ids.values())
    assert len(full["deliveries"]) == 3
    assert [f["id"] for f in status("?board=feeds")["feeds"]] == [ids["Plain"]]
    assert [f["id"] for f in status("?board=digests")["feeds"]] == [ids["Digest"]]
    newest = full["deliveries"][0]["id"]
    assert status(f"?after={newest}")["deliveries"] == []
    assert [d["id"] for d in status(f"?after={newest - 1}")["deliveries"]] == [newest]
    assert len(status("?after=junk")["deliveries"]) == 3


def test_dashboard_polls_its_own_board(web):
    _, client = signed_in(web)
    assert "/api/status?board=feeds" in client.get("/").get_data(as_text=True)
    assert "/api/status?board=digests" in client.get("/digests").get_data(as_text=True)
