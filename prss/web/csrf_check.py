# Every form and script request that changes something carries a token tied
# to the session.

import hmac
import secrets

from flask import request, session, flash, redirect, url_for, jsonify

from prss.web.request_kind import wants_json
from prss.web.safe_redirect import same_site_referrer


def csrf_token():
    if "csrf" not in session:
        session["csrf"] = secrets.token_urlsafe(32)
    return session["csrf"]


def csrf_protect():
    if request.method in ("GET", "HEAD", "OPTIONS"):
        return None
    expected = session.get("csrf")
    supplied = request.form.get("csrf_token") or request.headers.get("X-CSRF-Token") or ""
    if expected and hmac.compare_digest(str(expected), str(supplied)):
        return None
    if wants_json():
        print(f"[web] Rejected {request.method} {request.path}: missing or stale CSRF token", flush=True)
        return jsonify(ok=False, error="Your session expired. Reload the page."), 400
    flash("That form expired. Try again.", "error")
    return redirect(same_site_referrer() or url_for("view_feeds"))


def register(app):
    app.before_request(csrf_protect)
