# Pages for a damaged config.json, a forbidden action and an oversized upload.

from flask import g, flash, redirect, url_for, jsonify

from prss.config.config_store import ConfigError
from prss.users.role_rules import rank
from prss.web.request_kind import wants_json

MAX_UPLOAD_MB = 5


def config_error(e):
    msg = f"config.json can not be read ({e}). Nothing was changed. Fix the file or restore a backup."
    if wants_json():
        return jsonify(ok=False, error=msg), 503
    flash(msg, "error")
    if g.get("user") and rank(g.user["role"]) >= 2:
        return redirect(url_for("backup_restore"))
    return redirect(url_for("view_feeds"))


def forbidden(_):
    if wants_json():
        return jsonify(ok=False, error="Your role does not allow that action."), 403
    return redirect(url_for("view_feeds"))


def too_large(_):
    msg = f"That upload is larger than {MAX_UPLOAD_MB} MB."
    if wants_json():
        return jsonify(ok=False, error=msg), 413
    flash(msg, "error")
    return redirect(url_for("backup_restore"))


def register(app):
    app.register_error_handler(ConfigError, config_error)
    app.register_error_handler(403, forbidden)
    app.register_error_handler(413, too_large)
