# Web dashboard entry point, kept at this path so existing setups keep
# working: gunicorn --bind 0.0.0.0:5000 main_web:app
#
# The app itself is built in prss/web/app.py.

import os

from prss.web.app import app

if __name__ == "__main__":
    # Development only. Use gunicorn in production.
    debug = os.environ.get("PRSS_DEV_DEBUG") == "1"
    host = "0.0.0.0" if os.environ.get("PRSS_DEV_UNSAFE") == "1" else "127.0.0.1"
    app.run(host=host, port=5000, debug=debug)
