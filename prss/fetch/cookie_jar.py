# Cookies for a feed behind a login.

from urllib.parse import urlparse

import requests

from prss.config.cookie_parse import parse_cookies


def cookie_jar(url, cookie_text):
    """Cookies scoped to the feed's own host. requests only sends jar cookies
    to a matching domain, so a redirect to another site never receives them."""
    pairs = parse_cookies(cookie_text)
    if not pairs:
        return None
    host = urlparse(url).hostname or ""
    jar = requests.cookies.RequestsCookieJar()
    for name, value in pairs:
        jar.set(name, value, domain=host, path="/")
    return jar
