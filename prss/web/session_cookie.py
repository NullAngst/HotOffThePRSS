# The session cookie, left off responses that never need it.
#
# Flask re-signs a permanent session on every response, CSS and JS
# included, and adds "Vary: Cookie". Cloudflare, nginx and other caching
# proxies will not store a response that sets a cookie, so every static file
# went back to this server, and "Vary: Cookie" tells any cache the file
# differs per visitor, which it does not.
#
# Static files and /healthz never read or change the session, so they get
# neither the cookie nor the Vary header. Pages and /api/status still renew
# the cookie, which keeps an open dashboard signed in as before.

from flask import request
from flask.sessions import SecureCookieSessionInterface

NO_COOKIE_ENDPOINTS = {"static", "healthz"}


class SessionCookie(SecureCookieSessionInterface):
    def save_session(self, app, session, response):
        if request.endpoint in NO_COOKIE_ENDPOINTS:
            return
        super().save_session(app, session, response)


def register(app):
    app.session_interface = SessionCookie()
