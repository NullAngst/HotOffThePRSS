# Two-factor sign-in. Most of these try to get around the second step.

import re
import time
import subprocess
import sys

import pyotp
import pytest
from werkzeug.security import generate_password_hash

from prss.storage import data_paths
from prss.users.user_store import edit_users, load_users
from prss.users.users_restore import restore_users
from conftest import ROOT

PW = "correct horse"


@pytest.fixture
def app(data_dir):
    from prss.web.app import create_app
    a = create_app()
    a.config.update(TESTING=True)
    with edit_users() as users:
        for uid, name, role in (("o", "owner", "owner"), ("s", "super", "super_admin"), ("a", "admin", "admin")):
            users.append({"id": uid, "username": name, "role": role, "session_epoch": 0,
                          "password": generate_password_hash(PW)})
    return a


def _token(client, page="/login"):
    client.get(page)
    with client.session_transaction() as s:
        return s.get("csrf")


def _password(client, name="owner", addr="10.0.0.1"):
    return client.post("/login", data={"username": name, "password": PW, "csrf_token": _token(client)},
                       environ_base={"REMOTE_ADDR": addr})


def _code(secret, offset=0):
    return pyotp.TOTP(secret).at(time.time() + offset)


def _signed_in(client):
    return client.get("/settings").status_code == 200


def _login_full(app, name="owner"):
    c = app.test_client()
    _password(c, name)
    assert _signed_in(c)
    return c


def _enable(client, name="owner"):
    """Turns 2FA on through the pages. Returns (secret, recovery codes)."""
    client.get("/settings/two-factor")
    with client.session_transaction() as s:
        secret = s["totp_setup"]
    r = client.post("/settings/two-factor/enable", data={"csrf_token": _token(client, "/settings"),
                                                         "password": PW, "code": _code(secret)})
    assert r.status_code == 200, r.data
    codes = re.findall(r"<li>([a-z2-7]{5}-[a-z2-7]{5})</li>", r.get_data(as_text=True))
    assert len(codes) == 10
    return secret, codes


def _second_step(client, code, addr="10.0.0.1"):
    return client.post("/login/two-factor", data={"code": code, "csrf_token": _token(client, "/login/two-factor")},
                       environ_base={"REMOTE_ADDR": addr})


def test_password_alone_is_not_a_session(app):
    owner = _login_full(app)
    secret, _ = _enable(owner)
    c = app.test_client()
    r = _password(c)
    assert r.headers["Location"].endswith("/login/two-factor")
    assert not _signed_in(c)
    assert c.get("/api/status", headers={"X-Requested-With": "fetch"}).status_code == 401
    assert c.post("/api/reorder", json={"order": []},
                  headers={"X-Requested-With": "fetch", "X-CSRF-Token": _token(c, "/login/two-factor")}).status_code == 401
    assert _second_step(c, _code(secret, 30)).status_code == 302
    assert _signed_in(c)


def test_a_code_works_once(app):
    owner = _login_full(app)
    secret, _ = _enable(owner)
    code = _code(secret, 30)
    a, b = app.test_client(), app.test_client()
    _password(a)
    _password(b)
    assert _second_step(a, code).status_code == 302
    assert _second_step(b, code).status_code == 400
    assert not _signed_in(b)


def test_wrong_codes_are_throttled_across_addresses(app):
    owner = _login_full(app)
    secret, _ = _enable(owner)
    for i in range(10):
        c = app.test_client()
        _password(c, addr=f"10.0.1.{i}")
        _second_step(c, "000000", addr=f"10.0.1.{i}")
    c = app.test_client()
    _password(c, addr="10.0.2.1")
    r = _second_step(c, _code(secret, 30), addr="10.0.2.1")
    assert r.status_code == 400 and b"Too many" in r.data
    assert not _signed_in(c)


def test_pending_step_expires_and_counts_tries(app):
    owner = _login_full(app)
    secret, _ = _enable(owner)
    c = app.test_client()
    _password(c)
    with c.session_transaction() as s:
        s["pending_at"] = time.time() - 600
    assert c.get("/login/two-factor").headers["Location"].endswith("/login")
    c = app.test_client()
    _password(c)
    for _ in range(5):
        _second_step(c, "111111", addr="10.9.9.9")
    assert c.get("/login/two-factor").headers["Location"].endswith("/login")


def test_session_without_the_second_step_is_refused(app):
    """A session for a 2FA account that never passed the second step, such
    as one from before 2FA existed, is not accepted."""
    owner = _login_full(app)
    _enable(owner)
    c = app.test_client()
    with c.session_transaction() as s:
        user = next(u for u in load_users() if u["id"] == "o")
        s.update(user_id="o", epoch=user["session_epoch"])
    assert not _signed_in(c)
    with c.session_transaction() as s:
        s.update(user_id="o", epoch=user["session_epoch"], mfa=False)
    assert not _signed_in(c)


def test_turning_it_on_signs_out_other_sessions(app):
    other = _login_full(app)
    owner = _login_full(app)
    _enable(owner)
    assert _signed_in(owner)
    assert not _signed_in(other)


def test_recovery_code_works_once(app):
    owner = _login_full(app)
    _, codes = _enable(owner)
    c = app.test_client()
    _password(c)
    assert _second_step(c, codes[0].upper()).status_code == 302
    c = app.test_client()
    _password(c)
    assert _second_step(c, codes[0]).status_code == 400
    assert len(load_users()[0]["recovery_codes"]) == 9


def test_turning_off_needs_password_and_code(app):
    owner = _login_full(app)
    secret, _ = _enable(owner)
    t = _token(owner, "/settings")
    r = owner.post("/settings/two-factor/disable", data={"csrf_token": t, "password": "wrong", "code": _code(secret, 30)})
    assert load_users()[0].get("totp_secret")
    r = owner.post("/settings/two-factor/disable", data={"csrf_token": t, "password": PW, "code": "123456"})
    assert load_users()[0].get("totp_secret")
    r = owner.post("/settings/two-factor/disable", data={"csrf_token": t, "password": PW, "code": _code(secret, 30)})
    assert r.status_code == 302 and not load_users()[0].get("totp_secret")


def test_who_can_remove_someone_elses_2fa(app):
    secrets = {}
    for name in ("owner", "super", "admin"):
        secrets[name] = _enable(_login_full(app, name), name)[0]

    def signed_in_with_2fa(name):
        c = app.test_client()
        _password(c, name)
        _second_step(c, _code(secrets[name], 30), addr=f"10.3.0.{len(name)}")
        return c

    sup = signed_in_with_2fa("super")
    t = _token(sup, "/settings")
    sup.post("/settings/users/remove-2fa/o", data={"csrf_token": t})      # the Owner: refused
    sup.post("/settings/users/remove-2fa/a", data={"csrf_token": t})      # an Admin: allowed
    users = {u["id"]: u for u in load_users()}
    assert users["o"].get("totp_secret") and not users["a"].get("totp_secret")
    adm = app.test_client()
    _password(adm, "admin")
    assert _signed_in(adm)                                               # back to password only
    t = _token(adm, "/settings")
    adm.post("/settings/users/remove-2fa/s", data={"csrf_token": t})      # Admins manage nobody
    assert {u["id"]: u for u in load_users()}["s"].get("totp_secret")


def test_password_reset_by_a_manager_keeps_2fa(app):
    member = _login_full(app, "admin")
    _enable(member, "admin")
    owner = _login_full(app)
    owner.post("/settings/users/reset-password/a", data={"csrf_token": _token(owner, "/settings"),
                                                         "new_password": "another pass", "confirm": "another pass"})
    assert {u["id"]: u for u in load_users()}["a"].get("totp_secret")


def test_server_command_removes_it(app):
    owner = _login_full(app)
    _enable(owner)
    out = subprocess.run([sys.executable, "-m", "prss.users.two_factor_reset_cli", "owner"], cwd=ROOT,
                         env={"PRSS_DATA_DIR": data_paths.DATA_DIR, "PATH": "/usr/bin:/bin"},
                         capture_output=True, text=True)
    assert out.returncode == 0, out.stderr
    assert not load_users()[0].get("totp_secret")


def test_damaged_secret_keeps_the_account_locked(data_dir):
    restore_users([{"username": "x", "password": generate_password_hash(PW), "role": "owner",
                    "totp_secret": {"not": "a string"}}])
    assert load_users()[0]["totp_secret"]
