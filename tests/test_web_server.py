# The production web server: bind addresses, the access log, and staying
# responsive while clients hold idle connections open.

import re
import socket
import threading
import time
import urllib.request

import pytest

from prss.web.web_server import listen_addresses


def test_listen_addresses():
    assert listen_addresses("", ipv6=True) == ["[::]:5000", "0.0.0.0:5000"]
    assert listen_addresses("", ipv6=False) == ["0.0.0.0:5000"]
    assert listen_addresses("127.0.0.1:8080") == ["127.0.0.1:8080"]
    assert listen_addresses("[::1]:9000, 127.0.0.1:9000") == ["[::1]:9000", "127.0.0.1:9000"]


@pytest.fixture
def served(data_dir):
    from waitress import create_server
    from prss.web.app import create_app
    server = create_server(create_app(), host="127.0.0.1", port=0, threads=2)
    threading.Thread(target=server.run, daemon=True).start()
    yield server.effective_port
    server.close()


def test_idle_connections_do_not_block_requests(served):
    # Browsers and reverse proxies open spare connections and leave them
    # idle. gunicorn 25+ gave each one a thread for up to 5 seconds, so a
    # few of them stalled every click. Ten times the thread count here.
    idle = [socket.create_connection(("127.0.0.1", served)) for _ in range(20)]
    try:
        time.sleep(0.2)
        started = time.monotonic()
        with urllib.request.urlopen(f"http://127.0.0.1:{served}/login", timeout=10) as r:
            assert r.status == 200
        assert time.monotonic() - started < 2
    finally:
        for s in idle:
            s.close()


def test_access_log(served, capsys):
    urllib.request.urlopen(f"http://127.0.0.1:{served}/login", timeout=10).read()
    out = capsys.readouterr().out
    assert re.search(r'"GET /login" \d{3} \S+ \d+ms', out), out
