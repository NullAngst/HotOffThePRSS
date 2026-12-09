# The production web server: waitress serving the Flask app.
#
# Run with: python3 -m prss.web.web_server
#
# Why not gunicorn: from release 25 on, gunicorn's threaded worker hands
# every new connection to a worker thread and waits up to 5 seconds for the
# request to arrive. Browsers and reverse proxies open spare connections and
# leave them idle, so a handful of those used up every thread and a click
# waited behind them, 5 to 40 seconds in testing. Waitress reads each
# request completely before giving it to a thread, so idle connections cost
# nothing.
#
# Settings, all optional:
#   PRSS_BIND       where to listen, space separated. Default: port 5000 on
#                   every IPv6 and IPv4 address, IPv4 only when the machine
#                   has no IPv6.
#   PRSS_THREADS    requests handled at the same time. Default 8.
#   PRSS_KEEPALIVE  seconds an idle connection stays open. Default 75, longer
#                   than nginx's 60 second upstream keepalive, so a proxy
#                   never reuses a connection that was just closed here.

import logging
import os
import signal
import socket
import sys

DEFAULT_PORT = 5000
DEFAULT_THREADS = 8
DEFAULT_KEEPALIVE = 75


def _has_ipv6():
    try:
        with socket.socket(socket.AF_INET6) as s:
            s.bind(("::", 0))
        return True
    except OSError:
        return False


def listen_addresses(value=None, ipv6=None):
    """PRSS_BIND as a list of host:port. Waitress opens IPv6 sockets as
    IPv6-only, so the default listens on both families explicitly."""
    value = (value if value is not None else os.environ.get("PRSS_BIND", "")).replace(",", " ").split()
    if value:
        return value
    ipv6 = _has_ipv6() if ipv6 is None else ipv6
    v4 = f"0.0.0.0:{DEFAULT_PORT}"
    return [f"[::]:{DEFAULT_PORT}", v4] if ipv6 else [v4]


def _env_int(name, default):
    try:
        return max(1, int(os.environ.get(name, default)))
    except ValueError:
        return default


def _stop(_signum, _frame):
    # Waitress shuts down cleanly on SystemExit: it stops accepting and lets
    # running requests finish. Without this, docker stop's SIGTERM would kill
    # the process mid-request.
    raise SystemExit(0)


def main():
    from waitress import serve
    from prss.web.app import app

    logging.basicConfig(level=logging.INFO, stream=sys.stdout, format="[web] %(message)s")
    signal.signal(signal.SIGTERM, _stop)
    serve(app, listen=" ".join(listen_addresses()),
          threads=_env_int("PRSS_THREADS", DEFAULT_THREADS),
          channel_timeout=_env_int("PRSS_KEEPALIVE", DEFAULT_KEEPALIVE),
          ident="HotOffThePRSS")


if __name__ == "__main__":
    main()
