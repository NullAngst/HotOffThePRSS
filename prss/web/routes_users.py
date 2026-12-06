# Managing other people's accounts.

from flask import g, request, render_template, redirect, url_for, flash

from prss.users.role_rules import can_manage
from prss.users.user_validate import username_problem, password_problem, new_password_problem
from prss.users.user_create import create_user
from prss.users.user_password import set_password
from prss.users.user_role import set_role as save_role, ASSIGNABLE_ROLES
from prss.users.user_delete import delete_user as remove_user
from prss.users.two_factor_setup import remove_two_factor as remove_2fa
from prss.users.user_action_error import UserActionError
from prss.web.role_gate import require_role


def _target(user_id, owner_only=False):
    """Returns (target, error_message)."""
    target = next((u for u in g.users if u["id"] == user_id), None)
    if not target:
        return None, "That user no longer exists."
    if owner_only and g.user["role"] != "owner":
        return None, "Only the owner can change roles."
    if not can_manage(g.user, target):
        return None, "Your role does not allow changes to that account."
    return target, None


def _back(message, category="error"):
    flash(message, category)
    return redirect(url_for("settings"))


def add_user():
    denied = require_role("super_admin")
    if denied:
        return denied
    if request.method != "POST":
        return render_template("user_form.html", username="", role="admin")
    username = (request.form.get("username") or "").strip()
    password = request.form.get("password") or ""
    role = request.form.get("role") if g.user["role"] == "owner" else "admin"
    role = role if role in ASSIGNABLE_ROLES else "admin"
    err = username_problem(username, g.users) or password_problem(password)
    if err:
        flash(err, "error")
        return render_template("user_form.html", username=username, role=role), 400
    try:
        create_user(username, password, role)
    except UserActionError as e:
        flash(str(e), "error")
        return redirect(url_for("add_user"))
    return _back(f"Created {username}.", "success")


def set_role(user_id):
    target, err = _target(user_id, owner_only=True)
    role = request.form.get("role")
    if err:
        return _back(err)
    try:
        save_role(user_id, role)
    except UserActionError as e:
        return _back(str(e))
    return _back(f"{target['username']} is now {'a Super Admin' if role == 'super_admin' else 'an Admin'}.",
                 "success")


def _set_role_compat(user_id, role):
    target, err = _target(user_id, owner_only=True)
    if err:
        return _back(err)
    try:
        save_role(user_id, role)
    except UserActionError as e:
        return _back(str(e))
    return _back(f"Updated {target['username']}.", "success")


# Kept for anyone scripting against the endpoints of earlier versions.
def promote_user(user_id):
    return _set_role_compat(user_id, "super_admin")


def demote_user(user_id):
    return _set_role_compat(user_id, "admin")


def reset_password_page(user_id):
    target, err = _target(user_id)
    if err:
        return _back(err)
    if request.method != "POST":
        return render_template("reset_password.html", target=target)
    pw = request.form.get("new_password") or ""
    e = new_password_problem(pw, request.form.get("confirm") or "")
    if e:
        flash(e, "error")
        return render_template("reset_password.html", target=target), 400
    try:
        set_password(user_id, pw)
    except UserActionError as ex:
        return _back(str(ex))
    return _back(f"Set a new password for {target['username']} and signed them out.", "success")


def remove_two_factor(user_id):
    """For someone locked out of their authenticator: the Owner can do this
    for anyone, a Super Admin for Admins. Nobody can for the Owner here; the
    Owner uses a recovery code or the server command."""
    target, err = _target(user_id)
    if err:
        return _back(err)
    try:
        had = remove_2fa(user_id)
    except UserActionError as e:
        return _back(str(e))
    print(f"[web] {g.user['username']} removed two-factor sign-in from {target['username']}", flush=True)
    if not had:
        return _back(f"{target['username']} did not have two-factor sign-in on.", "warning")
    return _back(f"Removed two-factor sign-in from {target['username']} and signed them out. "
                 "They can set it up again under Settings.", "success")


def delete_user(user_id):
    target, err = _target(user_id)
    if err:
        return _back(err)
    remove_user(user_id)
    return _back(f"Deleted {target['username']}.", "success")


def register(app):
    app.add_url_rule("/settings/users/add", "add_user", add_user, methods=["GET", "POST"])
    app.add_url_rule("/settings/users/role/<user_id>", "set_role", set_role, methods=["POST"])
    app.add_url_rule("/settings/users/promote/<user_id>", "promote_user", promote_user, methods=["POST"])
    app.add_url_rule("/settings/users/demote/<user_id>", "demote_user", demote_user, methods=["POST"])
    app.add_url_rule("/settings/users/reset-password/<user_id>", "reset_password_page", reset_password_page,
                     methods=["GET", "POST"])
    # Old name for the same form, kept for anyone scripting against it.
    app.add_url_rule("/settings/users/force-reset-password/<user_id>", "force_reset_password",
                     reset_password_page, methods=["POST"])
    app.add_url_rule("/settings/users/delete/<user_id>", "delete_user", delete_user, methods=["POST"])
    app.add_url_rule("/settings/users/remove-2fa/<user_id>", "remove_two_factor", remove_two_factor,
                     methods=["POST"])
