# Builds the Flask app. Served by prss/web/web_server.py (main_web.py in the
# project folder imports `app` from here).
#
# This file owns the wiring: settings, request hooks in the order they must
# run, and the routes. Each route group lives in its own routes_*.py file.

import os
from datetime import timedelta

from flask import Flask

from prss.storage import data_paths
from prss.storage.secret_key import get_secret_key
from prss.migrate.run_migrations import initialize
from prss.users.role_rules import rank, can_manage, ROLE_NAMES
from prss.state.alerts_overview import current_alert_count
from prss.web import (request_user, csrf_check, security_headers, time_format, error_handlers,
                      routes_auth, routes_health, routes_dashboard, routes_feeds, routes_bulk_edit,
                      routes_feed_tools, routes_settings, routes_users, routes_backup, routes_alerts,
                      routes_opml, routes_two_factor, session_cookie, static_cache, response_compress,
                      access_log)
from prss.web.asset_version import asset_version

SESSION_DAYS = 30
STATIC_CACHE_SECONDS = 3600


def _alert_count():
    """For the Alerts badge in the navigation; a page still renders if the
    database is busy."""
    try:
        return current_alert_count()
    except Exception:
        return 0


def create_app():
    initialize()
    app = Flask("prss", template_folder=data_paths.TEMPLATE_DIR, static_folder=data_paths.STATIC_DIR)
    app.secret_key = get_secret_key()
    app.config.update(
        SESSION_COOKIE_HTTPONLY=True,
        SESSION_COOKIE_SAMESITE="Lax",
        SESSION_COOKIE_SECURE=os.environ.get("PRSS_SECURE_COOKIES") == "1",
        PERMANENT_SESSION_LIFETIME=timedelta(days=SESSION_DAYS),
        MAX_CONTENT_LENGTH=error_handlers.MAX_UPLOAD_MB * 1024 * 1024,
        SEND_FILE_MAX_AGE_DEFAULT=STATIC_CACHE_SECONDS,
    )
    if os.environ.get("PRSS_TRUST_PROXY") == "1":
        # Only behind a reverse proxy you control; otherwise clients can spoof
        # X-Forwarded-For and dodge the sign-in throttle.
        from werkzeug.middleware.proxy_fix import ProxyFix
        app.wsgi_app = ProxyFix(app.wsgi_app, x_for=1, x_proto=1, x_host=1)

    session_cookie.register(app)
    version = asset_version(data_paths.STATIC_DIR)

    # Registered first so its timer starts before, and its log line is
    # written after, every other hook.
    access_log.register(app)
    # Request hooks run in this order: who is asking, the CSRF check, then
    # sign-in required.
    request_user.register(app)
    csrf_check.register(app)
    request_user.register_login_check(app)
    # Response hooks run in the reverse of the order they are registered, so
    # compression, registered first, runs last on the finished response.
    response_compress.register(app)
    security_headers.register(app)
    static_cache.register(app, version)
    time_format.register(app)
    error_handlers.register(app)

    @app.context_processor
    def page_globals():
        return {"csrf_token": csrf_check.csrf_token(), "rank": rank, "can_manage": can_manage,
                "role_names": ROLE_NAMES, "asset_version": version, "alert_count": _alert_count}

    for routes in (routes_auth, routes_health, routes_dashboard, routes_feeds, routes_bulk_edit,
                   routes_feed_tools, routes_settings, routes_users, routes_backup, routes_alerts,
                   routes_opml, routes_two_factor):
        routes.register(app)
    return app


app = create_app()
