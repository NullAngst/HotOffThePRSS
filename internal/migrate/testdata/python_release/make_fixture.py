# Builds this folder with the last Python release (commit ab2a958), so the Go
# tests can take over a data folder exactly as that release leaves it.
#
#   python3 make_fixture.py /path/to/python/checkout
#
# It serves two feeds and three destinations on 127.0.0.1, adds feeds and
# accounts through the Python code, runs checks so destinations are seeded,
# posts go out and a digest queue fills, then writes config.json, user.json,
# secret.key, prss_state.sql (a text dump of prss_state.db) and meta.json.
import json
import os
import shutil
import sqlite3
import sys
import tempfile
import threading
import time
from email.utils import formatdate
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from xml.sax.saxutils import escape

sys.path.insert(0, sys.argv[1])
HERE = os.path.dirname(os.path.abspath(__file__))
NOW = time.time()

data = tempfile.mkdtemp()
from prss.storage import data_paths  # noqa: E402
data_paths.set_data_dir(data)
from prss.migrate.run_migrations import initialize  # noqa: E402
from prss.config.config_store import save_config, load_config  # noqa: E402
from prss.scheduler.check_feed import check_feed  # noqa: E402
from prss.users.user_create import create_owner, create_user  # noqa: E402
from prss.users.two_factor_setup import enable_two_factor  # noqa: E402
from prss.users.user_store import load_users  # noqa: E402
from prss.scheduler import deliver_to_destination, digest_to_destination  # noqa: E402
import pyotp  # noqa: E402

deliver_to_destination.POST_DELAY = 0
digest_to_destination.PART_DELAY = 0
ITEMS = json.load(open(os.path.join(HERE, "items.json")))
posts = []


def rss(items):
    out = ['<?xml version="1.0"?><rss version="2.0"><channel><title>T</title><link>http://ex.test/</link><description>t</description>']
    for it in items:
        out.append("<item><title>%s</title><link>%s</link><guid isPermaLink=\"false\">%s</guid><pubDate>%s</pubDate>"
                   "<description>%s</description></item>" % (escape(it["title"]), escape(it["link"]), escape(it["guid"]),
                                                             formatdate(NOW + it["age"], usegmt=True), escape(it.get("summary", ""))))
    out.append("</channel></rss>")
    return "".join(out).encode()


def atom(items):
    out = ['<?xml version="1.0" encoding="utf-8"?><feed xmlns="http://www.w3.org/2005/Atom"><title>B</title>']
    for it in items:
        stamp = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(NOW + it["age"]))
        out.append('<entry><title type="html">%s</title><link href="%s"/><id>%s</id><updated>%s</updated></entry>'
                   % (escape(it["title"]), escape(it["link"]), escape(it["guid"]), stamp))
    out.append("</feed>")
    return "".join(out).encode()


visible = {"a": [], "b": [], "d": []}


class H(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_GET(self):
        name = self.path.strip("/")
        body = atom(visible[name]) if name == "b" else rss(visible[name])
        self.send_response(200)
        self.send_header("Content-Type", "application/xml")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        n = int(self.headers.get("Content-Length") or 0)
        posts.append((self.path, json.loads(self.rfile.read(n) or b"{}")))
        self.send_response(204)
        self.end_headers()


srv = ThreadingHTTPServer(("127.0.0.1", 0), H)
threading.Thread(target=srv.serve_forever, daemon=True).start()
base = "http://127.0.0.1:%d" % srv.server_address[1]

initialize()
from prss.storage.secret_key import get_secret_key  # noqa: E402
get_secret_key()
create_owner("owner", "owner-password")
create_user("helper", "helper-password", "admin")
helper = next(u for u in load_users() if u["username"] == "helper")
secret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
enable_two_factor(helper["id"], secret, "helper-password", pyotp.TOTP(secret).now())

save_config({
    "FEEDS": [
        {"id": "feed-news", "name": "News", "url": base + "/a", "extra_urls": [base + "/b"], "update_interval": 300,
         "active": True, "filters": {"exclude": ["sponsored"]},
         "webhooks": [{"type": "webhook", "label": "generic", "url": base + "/hook"},
                      {"type": "discord", "label": "disc", "url": base + "/discord"}]},
        {"id": "feed-digest", "name": "Busy", "url": base + "/d", "update_interval": 300, "active": True,
         "mode": "digest", "digest_every": 86400, "webhooks": [{"type": "webhook", "label": "digest", "url": base + "/hook2"}]},
        {"id": "feed-paused", "name": "Paused", "url": base + "/a", "update_interval": 600, "active": False,
         "webhooks": [{"type": "webhook", "label": "generic", "url": base + "/hook"}]},
    ],
    "ALERTS": {"destinations": [{"type": "webhook", "label": "alerts", "url": base + "/alerts"}], "default_after": 86400},
})


def show(stage):
    for name in visible:
        visible[name] = [it for it in ITEMS[name] if it["stage"] <= stage]


def run():
    cfg = load_config()
    for f in cfg["FEEDS"]:
        if f["active"]:
            check_feed(f, cfg["ALERTS"])


show(0)
run()                 # seeds every destination
show(1)
run()                 # posts the stage 1 articles, queues the digest's
time.sleep(0.2)

for name in ("config.json", "user.json", "secret.key"):
    shutil.copy(os.path.join(data, name), os.path.join(HERE, name))
conn = sqlite3.connect(os.path.join(data, "prss_state.db"))
with open(os.path.join(HERE, "prss_state.sql"), "w") as f:
    for line in conn.iterdump():
        f.write(line + "\n")
json.dump({"base": base, "made": NOW, "totp_secret": secret, "posted": [[p, d.get("title")] for p, d in posts]},
          open(os.path.join(HERE, "meta.json"), "w"), indent=2)
print("posts:", [(p, d.get("title")) for p, d in posts])
