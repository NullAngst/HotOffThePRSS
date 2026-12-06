# Who is making the request, and sending them to sign-in or setup.

from flask import g, request, session, render_template, redirect, url_for, jsonify

from prss.users.user_store import load_users, UsersError
from prss.web.request_kind import wants_json

PUBLIC_ENDPOINTS = {"login", "login_two_factor", "setup", "static", "healthz"}


def load_user():
    g.users, g.user, g.users_error = [], None, None
    if request.endpoint in ("static", "healthz"):
        return None
    try:
        g.users = load_users(strict=True)
    except UsersError as e:
        # Never fall back to "no users": that would open first-time setup to
        # anyone and let them write a new Owner over the damaged file.
        g.users_error = str(e)
        print(f"[web] user.json is unreadable ({e}); sign-in is disabled until it is fixed", flush=True)
        return render_template("users_error.html"), 503
    uid = session.get("user_id")
    if uid:
        user = next((u for u in g.users if u["id"] == uid), None)
        # Sessions carry the user's epoch; changing a password or 2FA bumps it
        # and signs out every other session. Old sessions without one match 0.
        # An account with 2FA also needs a session that passed the second
        # step, whatever else the cookie says.
        if (user and int(session.get("epoch", 0)) == user["session_epoch"]
                and (not user.get("totp_secret") or session.get("mfa") is True)):
            g.user = user
        else:
            session.clear()
    return None


def require_login():
    if request.endpoint in PUBLIC_ENDPOINTS:
        return None
    if not g.users:
        return redirect(url_for("setup"))
    if g.user is None:
        if wants_json():
            return jsonify(ok=False, error="Signed out"), 401
        return redirect(url_for("login", next=request.path))
    return None


def register(app):
    # Order matters: the user is loaded before the CSRF check and the login
    # check run (app.py registers csrf_check between them).
    app.before_request(load_user)


def register_login_check(app):
    app.before_request(require_login)
