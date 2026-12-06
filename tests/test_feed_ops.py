# The feed and account operations the web UI calls.

import pytest
from werkzeug.security import generate_password_hash

from prss.storage.db_connect import db
from prss.config.config_store import save_config, load_config
from prss.config.feed_lookup import find_feed
from prss.state.source_state import update_source_state, source_states
from prss.state.sent_memory import mark_seeded, seeded_keys
from prss.feeds.feed_edit import edit_feed
from prss.feeds.feed_delete import delete_feed
from prss.feeds.feed_bulk_update import bulk_update
from prss.feeds.feed_reorder import reorder_feeds
from prss.feeds.feed_adopt_redirect import adopt_redirect, NoRedirect
from prss.users.user_store import edit_users, load_users
from prss.users.user_delete import delete_user
from prss.users.users_restore import restore_users
from prss.users.user_password import change_own_password
from prss.users.user_action_error import UserActionError
from prss.state.login_throttle import FREE_ATTEMPTS


def _feeds(*ids):
    save_config({"FEEDS": [{"id": i, "name": i, "url": f"https://ex.test/{i}", "webhooks": []} for i in ids]})


def test_cookie_change_reseeds(data_dir):
    _feeds("f1")
    with db() as conn:
        mark_seeded(conn, "f1", "k", 1)
        update_source_state(conn, "f1", "https://ex.test/f1", etag='"v"')
    fields = {**find_feed(load_config(), "f1"), "cookies": "a=1"}
    assert edit_feed("f1", fields)
    with db() as conn:
        assert seeded_keys(conn, "f1") == set()
        assert source_states(conn, "f1")["https://ex.test/f1"]["etag"] is None


def test_delete_clears_state(data_dir):
    _feeds("f1", "f2")
    with db() as conn:
        mark_seeded(conn, "f1", "k", 1)
    assert delete_feed("f1")["id"] == "f1"
    assert delete_feed("f1") is None
    with db() as conn:
        assert seeded_keys(conn, "f1") == set()
    assert [f["id"] for f in load_config()["FEEDS"]] == ["f2"]


def test_bulk_update_and_reorder(data_dir):
    _feeds("a", "b", "c")
    assert bulk_update({"a", "c"}, interval=600, active=False) == 2
    reorder_feeds(["c", "a"])
    cfg = load_config()
    assert [f["id"] for f in cfg["FEEDS"]] == ["c", "a", "b"]
    assert find_feed(cfg, "c")["update_interval"] == 600 and not find_feed(cfg, "c")["active"]


def test_adopt_redirect_moves_source_state(data_dir):
    _feeds("f1")
    with db() as conn:
        update_source_state(conn, "f1", "https://ex.test/f1", redirected_to="https://new.test/f", last_parsed=5)
    assert adopt_redirect("f1") == "https://new.test/f"
    assert find_feed(load_config(), "f1")["url"] == "https://new.test/f"
    with db() as conn:
        assert source_states(conn, "f1")["https://new.test/f"]["last_parsed"] == 5
    with pytest.raises(NoRedirect):
        adopt_redirect("f1")
    with pytest.raises(LookupError):
        adopt_redirect("missing")


def _owner_and_admin():
    with edit_users() as users:
        users.append({"id": "o", "username": "owner", "role": "owner", "session_epoch": 0,
                      "password": generate_password_hash("correct horse")})
        users.append({"id": "a", "username": "admin", "role": "admin", "session_epoch": 0,
                      "password": generate_password_hash("admin pass")})


def test_owner_can_not_be_deleted(data_dir):
    _owner_and_admin()
    delete_user("o")
    delete_user("a")
    assert [u["id"] for u in load_users()] == ["o"]


def test_users_restore_needs_an_owner(data_dir):
    with pytest.raises(UserActionError):
        restore_users([{"username": "a", "password": "x", "role": "admin"},
                       {"username": "b", "password": "y", "role": "admin"}])
    assert restore_users([{"username": "a", "password": "x", "role": "owner"}]) == 1


def test_wrong_current_password_is_throttled(data_dir):
    _owner_and_admin()
    me = load_users()[0]
    for _ in range(FREE_ATTEMPTS):
        with pytest.raises(UserActionError, match="current password is wrong"):
            change_own_password(me, "nope", "new password", "1.2.3.4")
    with pytest.raises(UserActionError, match="Too many"):
        change_own_password(me, "correct horse", "new password", "1.2.3.4")
