# The Settings page and changing your own password.

from flask import g, request, session, render_template, redirect, url_for, flash

from prss.users.user_validate import new_password_problem
from prss.users.user_password import change_own_password
from prss.users.user_action_error import UserActionError

ROLE_ORDER = {"owner": 0, "super_admin": 1, "admin": 2}


def settings():
    users = sorted(g.users, key=lambda u: (ROLE_ORDER.get(u["role"], 3), u["username"].casefold()))
    return render_template("settings.html", users=users)


def change_password():
    current = request.form.get("current_password") or ""
    new = request.form.get("new_password") or ""
    err = new_password_problem(new, request.form.get("confirm") or "", current)
    if err:
        flash(err, "error")
        return redirect(url_for("settings"))
    try:
        session["epoch"] = change_own_password(g.user, current, new, request.remote_addr)
    except UserActionError as e:
        flash(str(e), "error")
        return redirect(url_for("settings"))
    flash("Password changed. Other devices have been signed out.", "success")
    return redirect(url_for("settings"))


def register(app):
    app.add_url_rule("/settings", "settings", settings)
    app.add_url_rule("/settings/change-password", "change_password", change_password, methods=["POST"])
