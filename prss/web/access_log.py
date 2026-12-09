# One line per request on stdout, with how long it took, so slow requests
# show up in docker logs. Replaces gunicorn's access log. PRSS_ACCESS_LOG=0
# turns it off.

import os
import time

from flask import g, request


def _start():
    g.started = time.monotonic()


def _log(resp):
    ms = (time.monotonic() - g.get("started", time.monotonic())) * 1000
    print(f'[web] {request.remote_addr} "{request.method} {request.full_path.rstrip("?")}" '
          f"{resp.status_code} {resp.calculate_content_length() or '-'} {ms:.0f}ms", flush=True)
    return resp


def register(app):
    if os.environ.get("PRSS_ACCESS_LOG", "1") == "0":
        return
    app.before_request(_start)
    app.after_request(_log)
