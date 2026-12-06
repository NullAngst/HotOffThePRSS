# Downloading and parsing one feed address.

import time
from urllib.parse import urljoin

import requests
import feedparser

from prss.fetch.user_agent import default_user_agent
from prss.fetch.cookie_jar import cookie_jar

FEED_TIMEOUT = 20                 # wall-clock seconds for one download
CONNECT_TIMEOUT = 10
FEED_MAX_BYTES = 15 * 1024 * 1024
READ_CHUNK = 65536
LOGIN_SNIFF_BYTES = 200000
ACCEPT = "application/rss+xml, application/atom+xml, application/xml;q=0.9, */*;q=0.5"


def _looks_like_login(body, final_url):
    head = bytes(body[:LOGIN_SNIFF_BYTES]).decode("utf-8", "ignore").lower()
    return ('type="password"' in head or "type='password'" in head
            or "/login" in (final_url or "").lower())


def _permanent_redirect(resp):
    """Where the feed has permanently moved, or None.

    Only an unbroken run of 301/308 hops from the requested address counts.
    A 302 or 307 is temporary by definition; adopting its target would point
    the feed at an address the site may stop using."""
    target, code = None, None
    for hop in resp.history:
        loc = hop.headers.get("Location")
        if hop.status_code not in (301, 308) or not loc:
            break
        target = urljoin(hop.url, loc)
        code = code or hop.status_code
    return target, code


def _read_body(resp, deadline, timeout):
    """Read the body with a wall-clock limit.

    read1() returns after each network read, so the deadline is checked at
    least once per socket timeout. Plain iter_content() waits for a full
    chunk, which lets a server that drips one byte at a time hold a worker
    for hours."""
    raw = resp.raw
    reader = getattr(raw, "read1", None)
    body = bytearray()
    while True:
        if time.monotonic() > deadline:
            return None, f"Timed out after {timeout}s"
        chunk = reader(READ_CHUNK, decode_content=True) if reader else raw.read(READ_CHUNK, decode_content=True)
        if not chunk:
            return body, None
        body += chunk
        if len(body) > FEED_MAX_BYTES:
            return None, f"Feed is larger than {FEED_MAX_BYTES // (1024 * 1024)} MB"


def _http_error(code, cookies):
    msg = f"HTTP {code}"
    if code in (401, 403):
        msg += ("; the site refused access, so the cookies may have expired" if cookies
                else "; if this feed needs a login, add cookies under Access")
    return msg


def _not_a_feed(body, final_url, cookies):
    if _looks_like_login(body, final_url):
        return ("The site returned a login page instead of the feed. "
                + ("The cookies may have expired or been signed out." if cookies
                   else "It probably needs cookies from a signed-in browser (see the feed's Access settings)."))
    return "Not an RSS or Atom feed (the address returned a web page or other content)"


def fetch_feed(url, etag=None, modified=None, timeout=FEED_TIMEOUT, cookies=None, user_agent=None):
    """Returns a dict: status, error, redirected_to, redirect_code,
    not_modified, parsed, etag, modified."""
    headers = {"User-Agent": user_agent or default_user_agent(), "Accept": ACCEPT}
    if etag:
        headers["If-None-Match"] = etag
    if modified:
        headers["If-Modified-Since"] = modified
    out = {"status": None, "error": None, "redirected_to": None, "redirect_code": None,
           "not_modified": False, "parsed": None, "etag": None, "modified": None}
    deadline = time.monotonic() + timeout
    try:
        with requests.get(url, headers=headers, timeout=(CONNECT_TIMEOUT, timeout), stream=True,
                          cookies=cookie_jar(url, cookies)) as resp:
            out["status"] = resp.status_code
            moved, code = _permanent_redirect(resp)
            if moved and moved.rstrip("/") != url.rstrip("/"):
                out["redirected_to"], out["redirect_code"] = moved, code
            if resp.status_code == 304:
                out["not_modified"] = True
                return out
            if not (200 <= resp.status_code < 300):
                out["error"] = _http_error(resp.status_code, cookies)
                return out
            body, err = _read_body(resp, deadline, timeout)
            if err:
                out["error"] = err
                return out
            out["etag"] = resp.headers.get("ETag")
            out["modified"] = resp.headers.get("Last-Modified")
            ctype = resp.headers.get("Content-Type", "")
            final_url = resp.url
    except requests.Timeout:
        out["error"] = f"Timed out after {timeout}s"
        return out
    except requests.exceptions.SSLError:
        out["error"] = "TLS/SSL error"
        return out
    except requests.ConnectionError:
        out["error"] = "Could not connect"
        return out
    except requests.RequestException as e:
        out["error"] = f"Request failed ({type(e).__name__})"
        return out
    except Exception as e:                     # decoding errors from a broken server
        out["error"] = f"Download failed ({type(e).__name__})"
        return out

    parsed = feedparser.parse(bytes(body), response_headers={"content-type": ctype})
    # feedparser happily "parses" an HTML page into an empty feed. An empty
    # version string means it did not recognize RSS, Atom or RDF at all.
    if not parsed.entries and not parsed.get("version"):
        out["error"] = _not_a_feed(body, final_url, cookies)
        return out
    out["parsed"] = parsed
    return out
