# /healthz for Docker's health check: 200 while the web UI and the scheduler
# both work, 503 otherwise.

from flask import jsonify

from prss.state.dashboard_snapshot import current_scheduler_status


def healthz():
    try:
        s = current_scheduler_status()
    except Exception:
        return jsonify(ok=False, scheduler="unknown"), 503
    up = s["state"] == "up"
    return jsonify(ok=up, scheduler=s["state"]), 200 if up else 503


def register(app):
    app.add_url_rule("/healthz", "healthz", healthz)
