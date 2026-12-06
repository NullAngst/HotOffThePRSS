# Sending one HTTP request to a service, with rate-limit handling, and
# deciding whether a failure is permanent, worth retrying, or uncertain.

import time

import requests
import urllib3

from prss.destinations.send_result import Result

USER_AGENT = "HotOffThePRSS (self-hosted RSS relay)"
HTTP_TIMEOUT = 15
CONNECT_TIMEOUT = 10
MAX_RATE_LIMIT_RETRIES = 4
MAX_RATE_LIMIT_WAIT = 30
# Send test runs inside a web request, so it gives up on rate limits early.
QUICK_RETRIES = 2
QUICK_RATE_LIMIT_WAIT = 5

# Errors raised before the request left this machine.
_NOT_SENT = (urllib3.exceptions.NewConnectionError, urllib3.exceptions.ConnectTimeoutError,
             urllib3.exceptions.ProxyError, requests.exceptions.ProxyError,
             requests.exceptions.SSLError, requests.exceptions.InvalidURL)


def error_detail(r):
    try:
        j = r.json()
    except Exception:
        return (r.text or "").strip()[:120]
    if isinstance(j, dict):
        for k in ("message", "error", "description", "errorDescription"):
            if j.get(k):
                return str(j[k])[:120]
    return ""


def _retry_after(r):
    try:
        j = r.json()
        if isinstance(j, dict):
            if "retry_after" in j:
                return float(j["retry_after"])                        # Discord, seconds
            if "retry_after_ms" in j:
                return float(j["retry_after_ms"]) / 1000.0            # Matrix
            if isinstance(j.get("parameters"), dict) and "retry_after" in j["parameters"]:
                return float(j["parameters"]["retry_after"])          # Telegram
    except Exception:
        pass
    try:
        return float(r.headers.get("Retry-After", "2"))
    except (TypeError, ValueError):
        return 2.0


def _never_sent(exc):
    """True when the error happened before the request left this machine
    (DNS, refused connection, TLS handshake). A reset or a missing reply after
    that point means the service may have accepted the post."""
    stack, seen = [exc], set()
    while stack:
        e = stack.pop()
        if e is None or id(e) in seen:
            continue
        seen.add(id(e))
        if isinstance(e, _NOT_SENT):
            return True
        stack.extend((getattr(e, "reason", None), e.__cause__, e.__context__))
        stack.extend(a for a in getattr(e, "args", ()) if isinstance(a, BaseException))
    return False


def _pause_for_bucket(r):
    """Discord says when the next request would be rate limited."""
    if r.headers.get("X-RateLimit-Remaining") != "0":
        return
    try:
        time.sleep(min(float(r.headers.get("X-RateLimit-Reset-After", "1")), 10))
    except ValueError:
        time.sleep(1)


def _classify(r, config_errors):
    detail = error_detail(r)
    if r.status_code in (401, 403, 404, 410):
        return Result(False, f"Rejected ({r.status_code}) {detail}".strip() + "; check the address and token")
    if 400 <= r.status_code < 500:
        if any(p in detail.lower() for p in config_errors):
            return Result(False, f"Rejected ({r.status_code}) {detail}".strip())
        return Result(False, f"Refused the post ({r.status_code}) {detail}".strip(), permanent=True)
    # A gateway timeout means a proxy gave up waiting for the service, which
    # may still have processed the post.
    return Result(False, f"Server error ({r.status_code})", uncertain=r.status_code == 504)


def send_request(method, url, config_errors=(), quick=False, **kw):
    """Address, permission and token problems are not permanent: the article
    stays queued and goes out once the destination is fixed.
    `config_errors` lists phrases in an error reply that mean a setup problem
    even when the status code would otherwise count as a refused post."""
    headers = {"User-Agent": USER_AGENT, **kw.pop("headers", {})}
    attempts, max_wait = (QUICK_RETRIES, QUICK_RATE_LIMIT_WAIT) if quick else (MAX_RATE_LIMIT_RETRIES, MAX_RATE_LIMIT_WAIT)
    for attempt in range(attempts):
        try:
            r = requests.request(method, url, headers=headers, timeout=(CONNECT_TIMEOUT, HTTP_TIMEOUT), **kw)
        except requests.exceptions.ConnectTimeout:
            return Result(False, "Could not connect to the service in time")
        except requests.Timeout:
            return Result(False, "The service took too long to answer", uncertain=True)
        except requests.RequestException as e:
            if _never_sent(e):
                return Result(False, "Could not reach the service")
            return Result(False, "The connection dropped before the service answered", uncertain=True)
        if 200 <= r.status_code < 300:
            _pause_for_bucket(r)
            return Result(True, "Sent")
        if r.status_code != 429:
            return _classify(r, config_errors)
        # Waiting after the last attempt only held up the destination's queue.
        if attempt + 1 < attempts:
            time.sleep(min(max(_retry_after(r), 0.5), max_wait))
    return Result(False, "Still rate limited after retries")
