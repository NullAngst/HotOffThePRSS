# First-time setup, sign-in and sign-out.

from flask import g, request, session, render_template, redirect, url_for, flash

from prss.users.user_validate import username_problem, new_password_problem
from prss.users.user_create import create_owner
import time

from prss.users.user_login import sign_in, Throttled
from prss.users.two_factor_check import check_second_factor
from prss.users.user_action_error import UserActionError
from prss.web.safe_redirect import safe_next

# The second step must follow the password within this time, in at most
# this many tries. After that the password has to be entered again.
PENDING_SECONDS = 300
PENDING_TRIES = 5


def setup():
    if g.users:
        return redirect(url_for("login"))
    if request.method != "POST":
        return render_template("setup.html", username="")
    username = (request.form.get("username") or "").strip()
    password = request.form.get("password") or ""
    err = username_problem(username, []) or new_password_problem(password, request.form.get("confirm") or "")
    if err:
        flash(err, "error")
        return render_template("setup.html", username=username)
    if not create_owner(username, password):      # somebody else finished setup first
        return redirect(url_for("login"))
    flash("Owner account created. Sign in to continue.", "success")
    return redirect(url_for("login"))


def login():
    if not g.users:
        return redirect(url_for("setup"))
    if g.user:
        return redirect(url_for("view_feeds"))
    if request.method != "POST":
        return render_template("login.html", username="")
    username = (request.form.get("username") or "").strip()
    try:
        user = sign_in(g.users, username, request.form.get("password") or "", request.remote_addr)
    except Throttled as t:
        flash(f"Too many failed attempts. Try again in {t.seconds} seconds.", "error")
        return render_template("login.html", username=username), 429
    if user is None:
        flash("Wrong username or password.", "error")
        return render_template("login.html", username=username)
    next_url = safe_next(request.args.get("next"))
    session.clear()
    if user.get("totp_secret"):
        # Not signed in yet: only a marker that the password was right.
        session["pending_uid"] = user["id"]
        session["pending_epoch"] = user["session_epoch"]
        session["pending_at"] = time.time()
        session["pending_tries"] = 0
        session["pending_next"] = next_url
        return redirect(url_for("login_two_factor"))
    _sign_in_session(user, mfa=False)
    return redirect(next_url or url_for("view_feeds"))


def _sign_in_session(user, mfa):
    session.clear()
    session.permanent = True
    session["user_id"] = user["id"]
    session["epoch"] = user["session_epoch"]
    session["mfa"] = mfa


def _pending_user():
    uid = session.get("pending_uid")
    started = session.get("pending_at") or 0
    if not uid or time.time() - started > PENDING_SECONDS or session.get("pending_tries", 0) >= PENDING_TRIES:
        return None
    user = next((u for u in g.users if u["id"] == uid), None)
    if not user or not user.get("totp_secret") or user["session_epoch"] != session.get("pending_epoch"):
        return None
    return user


def login_two_factor():
    if g.user:
        return redirect(url_for("view_feeds"))
    user = _pending_user()
    if user is None:
        if session.get("pending_uid"):
            flash("The sign-in took too long or had too many wrong codes. Enter your password again.", "error")
        session.clear()
        return redirect(url_for("login"))
    if request.method != "POST":
        return render_template("login_2fa.html")
    session["pending_tries"] = session.get("pending_tries", 0) + 1
    try:
        kind, left = check_second_factor(user["id"], request.form.get("code"), request.remote_addr)
    except UserActionError as e:
        flash(str(e), "error")
        return render_template("login_2fa.html"), 400
    next_url = session.get("pending_next")
    _sign_in_session(user, mfa=True)
    if kind == "recovery":
        flash(f"Signed in with a recovery code. {left} left. Make new ones under Settings if you are running low.",
              "warning")
    return redirect(safe_next(next_url) or url_for("view_feeds"))


def logout():
    session.clear()
    flash("Signed out.", "success")
    return redirect(url_for("login"))


def register(app):
    app.add_url_rule("/setup", "setup", setup, methods=["GET", "POST"])
    app.add_url_rule("/login", "login", login, methods=["GET", "POST"])
    app.add_url_rule("/login/two-factor", "login_two_factor", login_two_factor, methods=["GET", "POST"])
    app.add_url_rule("/logout", "logout", logout, methods=["POST"])
