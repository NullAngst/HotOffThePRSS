# Turning away a request from a role that is too low.

from flask import g, flash, redirect, url_for, abort

from prss.users.role_rules import rank
from prss.web.request_kind import wants_json


def require_role(minimum):
    """Returns a response to send back, or None when the role is enough."""
    if rank(g.user["role"]) >= rank(minimum):
        return None
    if wants_json():
        abort(403)
    flash("Your role does not allow that action.", "error")
    return redirect(url_for("view_feeds"))
