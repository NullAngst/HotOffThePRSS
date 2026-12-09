# How long browsers and proxies keep CSS and JS.
#
# Templates link every asset with ?v=<hash of all static files>, so a file
# fetched with the current hash can never change under that address. Those
# responses are cached for a year and marked immutable. Firefox re-checks
# every file on a reload unless it is immutable, and the dashboard's
# auto-refresh is a reload. An update changes the hash and the address, so
# new files are still picked up at once. Anything requested without the
# current hash keeps the short default.

from flask import request

IMMUTABLE = "public, max-age=31536000, immutable"


def register(app, version):
    def cache_versioned(resp):
        if (request.endpoint == "static" and resp.status_code in (200, 304)
                and request.args.get("v") == version):
            resp.headers["Cache-Control"] = IMMUTABLE
            resp.headers.pop("Expires", None)    # the one-hour default from send_file
        return resp

    app.after_request(cache_versioned)
