# Writes normalize.json: config.json and user.json shapes, and what the last
# Python release normalized them to, plus destination keys. The Go code
# must agree, so neither version rewrites the other's files.
#
#   python3 make_golden.py /path/to/python/checkout
import json
import os
import sys

sys.path.insert(0, sys.argv[1])
from prss.config.config_normalize import normalize_config  # noqa: E402
from prss.users.user_normalize import normalize_users  # noqa: E402
from prss.destinations.destination_key import destination_key  # noqa: E402
from prss.destinations.destination_normalize import normalize_destination  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
D = "https://discord.com/api/webhooks/1/abc"

configs = [
    {"FEEDS": []},
    {},
    {"FEEDS": [{"url": "https://a.example/feed", "webhook_url": D, "name": "Legacy"}]},
    {"FEEDS": [{"url": " https://a.example/feed ", "webhook_urls": [D, D, "https://hooks.slack.com/services/x"]}]},
    {"FEEDS": [{"id": "x", "url": "https://a.example/1"}, {"id": "x", "url": "https://a.example/2"}, "junk", {"name": "no url"}]},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "update_interval": "15", "active": "no",
                "webhooks": [{"type": "MATRIX", "url": "https://m.example/", "target": "#r:m", "token": "t", "label": " L "},
                             {"type": "telegram", "token": "1:A", "target": "@c", "url": "ignored"},
                             {"type": "nope", "url": "https://hooks.slack.com/services/y"},
                             {"type": "gotify", "url": "https://g.example/", "token": "gt", "template": "  {title}\r\n{link} "},
                             {"type": "ntfy", "url": ""}]}]},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "update_interval": 1e30, "extra_urls": "https://b.example/",
                "cookies": 123, "user_agent": "  UA  ", "alert_enabled": 0, "alert_after": 5}]},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "update_interval": 10, "extra_urls": ["https://a.example/", "ftp://x", "https://c.example/", "https://c.example/"],
                "mode": "digest", "digest_every": 100, "digest_at": "25:00", "digest_tz": "Mars/Base"}]},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "mode": "digest", "digest_every": "7200", "digest_at": "08:30", "digest_tz": "Europe/Berlin",
                "filters": {"include": "linux\n\nlinux\n/kernel \\d+/", "exclude": ["", "ads"]}, "notes": {"kept": True}}],
     "ALERTS": {"destinations": [{"type": "discord", "url": D, "template": "x"}, D], "default_after": 3600},
     "custom_top_level": [1, 2]},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "mode": "instant", "digest_every": 3600, "filters": {"include": []}}],
     "ALERTS": {"default_after": "1e9"}, "version": 3},
    {"FEEDS": [{"id": "f", "url": "https://a.example/", "update_interval": 300, "active": True,
                "webhooks": [{"type": "webhook", "label": "", "url": "https://w.example/"}],
                "alert_enabled": True, "alert_after": 86400}],
     "ALERTS": {"destinations": [], "default_after": 86400}, "version": 5},
]

users = [
    [],
    {"username": "solo", "password": "pbkdf2:sha256:1$a$b"},
    [{"username": "a", "password": "x"}, {"username": "a", "password": "y"}, {"username": "B", "password": "z", "id": "same"},
     {"username": "c", "password": "z", "id": "same", "role": "boss", "session_epoch": "3"}, {"username": "", "password": "x"}],
    [{"id": "u1", "username": "o", "password": "p", "role": "owner", "session_epoch": 2, "totp_secret": "ABC",
      "recovery_codes": ["h1", 5, "h2"], "extra": "kept"},
     {"id": "u2", "username": "n", "password": "p", "role": "admin", "totp_secret": "", "recovery_codes": ["x"]},
     {"id": "u3", "username": "m", "password": "p", "role": "super_admin", "totp_secret": 12345}],
]

dests = [
    {"type": "discord", "url": D}, {"type": "slack", "url": " https://hooks.slack.com/services/a "},
    {"type": "matrix", "url": "https://m.example//", "target": "!r:m", "token": "secret"},
    {"type": "telegram", "token": "123:ABC", "target": "-100"}, {"type": "gotify", "url": "https://g.example/", "token": "tok"},
    {"type": "ntfy", "url": "https://ntfy.sh/topic", "token": "x"}, {"type": "webhook", "url": "https://w.example/\u00e9"},
]

out = {"configs": [], "users": [], "keys": []}
for c in configs:
    cfg, changed = normalize_config(json.loads(json.dumps(c)))
    out["configs"].append({"in": c, "out": cfg, "changed": changed})
for u in users:
    norm, changed = normalize_users(json.loads(json.dumps(u)))
    out["users"].append({"in": u, "out": norm, "changed": changed})
for d in dests:
    out["keys"].append({"in": d, "key": destination_key(normalize_destination(d))})
with open(os.path.join(HERE, "normalize.json"), "w") as f:
    json.dump(out, f, indent=1, ensure_ascii=False)
print("ok")
