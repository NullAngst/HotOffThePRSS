# Sender behaviour against a local destination.

import time

from prss.destinations import http_send
from prss.destinations.send_article import send_article
from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_key import destination_key, url_key

ARTICLE = {"title": "T", "link": "https://ex.test/a", "summary": "s", "published": time.time(),
           "image": "https://ex.test/i.png", "feed_name": "F", "uid": "u1"}


def test_rate_limit_does_not_wait_after_the_last_attempt(site, monkeypatch):
    site.routes["/hook"] = lambda h: (429, {"Retry-After": "3"}, b"{}")
    waits = []
    monkeypatch.setattr(http_send.time, "sleep", waits.append)
    res = send_article({"type": "webhook", "url": site.url("/hook")}, ARTICLE)
    assert not res.ok and "rate limited" in res.message
    assert len(waits) == http_send.MAX_RATE_LIMIT_RETRIES - 1


def test_slack_retries_without_a_refused_image(site):
    bodies = []

    def hook(h):
        import json
        body = json.loads(h.body)
        bodies.append(body)
        return (400, {}, b"invalid_blocks") if "accessory" in body["blocks"][0] else (200, {}, b"ok")
    site.routes["/slack"] = hook
    res = send_article({"type": "slack", "url": site.url("/slack")}, ARTICLE)
    assert res.ok and len(bodies) == 2


def test_discord_key_matches_the_discord_only_versions():
    d = normalize_destination("https://discord.com/api/webhooks/1/abc")
    assert d["type"] == "discord"
    assert destination_key(d) == url_key("https://discord.com/api/webhooks/1/abc")
