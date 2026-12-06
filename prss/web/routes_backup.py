# Backup and restore of feeds (Super Admin) and users (Owner).

import io
import json

from flask import g, request, session, render_template, redirect, url_for, flash, send_file

from prss.config.config_store import load_config, ConfigError
from prss.feeds.config_restore import export_config, restore_config, RestoreError
from prss.users.user_store import load_users
from prss.users.users_restore import restore_users
from prss.users.user_action_error import UserActionError
from prss.web.role_gate import require_role


def _read_upload():
    f = request.files.get("backup_file")
    if not f or not f.filename:
        raise ValueError("Choose a file first.")
    if not f.filename.lower().endswith(".json"):
        raise ValueError("Upload a .json file.")
    try:
        return json.loads(f.read().decode("utf-8-sig"))
    except ValueError as e:
        raise ValueError(f"That file is not valid JSON ({e}).")


def _json_file(data, name):
    return send_file(io.BytesIO(data), as_attachment=True, download_name=name, mimetype="application/json")


def backup_restore():
    denied = require_role("super_admin")
    if denied:
        return denied
    try:
        cfg = load_config(strict=True)
    except ConfigError as e:
        flash(f"config.json can not be read ({e}). Feeds can not be changed until it is fixed "
              "or a backup is restored.", "error")
        cfg = {"FEEDS": []}
    return render_template("backup.html", feed_count=len(cfg["FEEDS"]),
                           hook_count=sum(len(f["webhooks"]) for f in cfg["FEEDS"]),
                           user_count=len(g.users))


def download_backup():
    return require_role("super_admin") or _json_file(export_config(), "config.json")


def download_users_backup():
    return require_role("owner") or _json_file(
        json.dumps(load_users(strict=True), indent=2).encode("utf-8"), "user.json")


def upload_backup():
    denied = require_role("super_admin")
    if denied:
        return denied
    try:
        n = restore_config(_read_upload())
        flash(f"Restored {n} feed(s). The scheduler picks them up within a few seconds.", "success")
    except (ValueError, RestoreError) as e:
        flash(str(e), "error")
    return redirect(url_for("backup_restore"))


def upload_users_backup():
    denied = require_role("owner")
    if denied:
        return denied
    try:
        n = restore_users(_read_upload())
    except (ValueError, UserActionError) as e:
        flash(str(e), "error")
        return redirect(url_for("backup_restore"))
    session.clear()
    flash(f"Restored {n} user(s). Sign in with an account from the backup.", "success")
    return redirect(url_for("login"))


def register(app):
    app.add_url_rule("/backup-restore", "backup_restore", backup_restore)
    app.add_url_rule("/backup/download", "download_backup", download_backup)
    app.add_url_rule("/backup/users/download", "download_users_backup", download_users_backup)
    app.add_url_rule("/backup/upload", "upload_backup", upload_backup, methods=["POST"])
    app.add_url_rule("/backup/users/upload", "upload_users_backup", upload_users_backup, methods=["POST"])
