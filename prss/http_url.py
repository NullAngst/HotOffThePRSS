# Checks on addresses that are shared by fetching, posting and the web UI.

from urllib.parse import urlparse


def is_http_url(url):
    return isinstance(url, str) and url.startswith(("http://", "https://"))


def host_of(url):
    try:
        return urlparse(url).hostname or url
    except ValueError:
        return url
