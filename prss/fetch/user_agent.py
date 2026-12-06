# The default User-Agent for feed requests.

import os
import time
import calendar

# Chrome stable ships every four weeks; M132 shipped on 2025-01-14. Deriving
# the version from the date keeps the default current without edits.
CHROME_BASE_TIME = calendar.timegm((2025, 1, 14, 0, 0, 0))
CHROME_BASE_VERSION = 132
CHROME_CYCLE_SECONDS = 28 * 86400


def default_user_agent(now=None):
    custom = os.environ.get("PRSS_USER_AGENT", "").strip()
    if custom:
        return custom
    cycles = max(0, int(((now or time.time()) - CHROME_BASE_TIME) // CHROME_CYCLE_SECONDS))
    return ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
            f"(KHTML, like Gecko) Chrome/{CHROME_BASE_VERSION + cycles}.0.0.0 Safari/537.36")
