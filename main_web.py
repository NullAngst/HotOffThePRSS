# Web dashboard entry point. Production: python3 -m prss.web.web_server
# (waitress). Any WSGI server can still load main_web:app, which is why this
# file stays at this path.
#
# The app itself is built in prss/web/app.py.

import os

from prss.web.app import app

if __name__ == "__main__":
    # Development only. Use python3 -m prss.web.web_server in production.
    debug = os.environ.get("PRSS_DEV_DEBUG") == "1"
    host = "0.0.0.0" if os.environ.get("PRSS_DEV_UNSAFE") == "1" else "127.0.0.1"
    app.run(host=host, port=5000, debug=debug)
