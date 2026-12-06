# First-time setup, sign-in and sign-out.

from flask import g, request, session, render_template, redirect, url_for, flash

from prss.users.user_validate import username_problem, new_password_problem
from prss.users.user_create import create_owner
from prss.users.user_login import sign_in, Throttled
from prss.web.safe_redirect import safe_next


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
    session.clear()
    session.permanent = True
    session["user_id"] = user["id"]
    session["epoch"] = user["session_epoch"]
    return redirect(safe_next(request.args.get("next")) or url_for("view_feeds"))


def logout():
    session.clear()
    flash("Signed out.", "success")
    return redirect(url_for("login"))


def register(app):
    app.add_url_rule("/setup", "setup", setup, methods=["GET", "POST"])
    app.add_url_rule("/login", "login", login, methods=["GET", "POST"])
    app.add_url_rule("/logout", "logout", logout, methods=["POST"])
