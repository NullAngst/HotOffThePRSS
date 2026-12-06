# Keyword filters, message templates, digests and alerts, end to end against
# a local feed and destination.

import time
from datetime import datetime
from zoneinfo import ZoneInfo

from prss.storage.db_connect import db
from prss.config.config_store import save_config, load_config
from prss.config.feed_lookup import find_feed
from prss.config.digest_schedule import next_digest_time, latest_slot
from prss.state.feed_issues import feed_state_row
from prss.state.alert_log import recent_alerts
from prss.destinations import send_webhook
from prss.destinations.message_template import render_template
from prss.scheduler import digest_to_destination
from prss.scheduler.check_feed import check_feed

NOW = time.time()


def _save(site, feed_path="/f", hook=None, alerts=None, **extra):
    hook = hook or {"type": "webhook", "label": "hook", "url": site.url("/hook")}
    feed = {"id": "f1", "name": "Test", "url": site.url(feed_path), "update_interval": 300,
            "webhooks": [hook], **extra}
    save_config({"FEEDS": [feed], "ALERTS": alerts or {}})
    return find_feed(load_config(), "f1")


def _check(n=1):
    for _ in range(n):
        cfg = load_config()
        check_feed(find_feed(cfg, "f1"), cfg["ALERTS"])


def _state():
    with db() as conn:
        return feed_state_row(conn, "f1")


def _set_state(**fields):
    with db() as conn:
        for k, v in fields.items():
            conn.execute(f"UPDATE feed_state SET {k} = ? WHERE feed_id = 'f1'", (v,))


# --- Keyword filters ------------------------------------------------------------

def test_keyword_filters(data_dir, site):
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver()
    _save(site, filters={"include": ["linux", "/kernel \\d+/"], "exclude": ["sponsored"]})
    _check()
    items += [{"title": "Linux 6.12 released", "guid": "1"}, {"title": "Windows news", "guid": "2"},
              {"title": "Sponsored: Linux laptops", "guid": "3"}, {"title": "Kernel 7 notes", "guid": "4"},
              {"title": "Linuxbrew update", "guid": "5"}]           # whole words only
    _check()
    assert sorted(site.titles()) == ["Kernel 7 notes", "Linux 6.12 released"]
    _save(site)                                                       # rules removed
    _check()
    assert len(site.titles()) == 2                                    # left-out articles stay left out


# --- Templates ------------------------------------------------------------------

def test_template_only_tokens_are_replaced():
    a = {"title": "T {link}", "link": "https://x.test/", "summary": "", "feed_name": "F", "published": None}
    assert render_template("{title} | {link} | {nope} | {title.__class__}", a) == \
        "T {link} | https://x.test/ | {nope} | {title.__class__}"


def test_webhook_template_adds_text(data_dir, site):
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver()
    _save(site, hook={"type": "webhook", "url": site.url("/hook"), "template": "New: {title}"})
    _check()
    items.append({"title": "Story", "guid": "1"})
    _check()
    assert site.posts[0]["text"] == "New: Story" and site.posts[0]["title"] == "Story"


def test_discord_template_pings_only_from_template(data_dir, site):
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver("/discord")
    _save(site, hook={"type": "discord", "url": site.url("/discord"), "template": "<@&123> {title}"})
    _check()
    items.append({"title": "@everyone <@&999> look", "guid": "1"})
    _check()
    post = site.posts[0]
    assert post["allowed_mentions"] == {"parse": [], "roles": ["123"]}
    assert "@\u200beveryone" in post["content"] and "embeds" not in post


def test_feed_without_template_is_unchanged(data_dir, site):
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver("/discord")
    _save(site, hook={"type": "discord", "url": site.url("/discord")})
    _check()
    items.append({"title": "Story", "guid": "1"})
    _check()
    assert site.posts[0]["embeds"][0]["title"] == "Story"


# --- Digests --------------------------------------------------------------------

def _digest_titles(site):
    return [i["title"] for p in site.posts for i in p.get("items", [])]


def test_digest_waits_then_sends_in_parts(data_dir, site, monkeypatch):
    monkeypatch.setattr(send_webhook, "DIGEST_BUDGET", 250)
    monkeypatch.setattr(digest_to_destination, "PART_DELAY", 0)
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver()
    _save(site, mode="digest", digest_every=3600)
    _check()                                         # seeds, starts the window
    assert _state()["last_digest"]
    items += [{"title": f"Story {i}", "guid": f"s{i}", "date": NOW - 600 + i} for i in range(6)]
    _check()
    assert site.posts == [] and "6 articles waiting" in _state()["last_post_status"]
    _set_state(last_digest=NOW - 4000)
    _check()
    parts = site.posts
    assert len(parts) > 1 and all(p["digest"] for p in parts)
    assert parts[0]["parts"] == len(parts) and parts[0]["title"].startswith("Test: 6 new articles (part 1 of")
    assert _digest_titles(site) == [f"Story {i}" for i in range(5, -1, -1)]     # newest first
    _check()
    assert len(site.posts) == len(parts)                                       # nothing twice


def test_long_digest_carries_on_until_caught_up(data_dir, site, monkeypatch):
    monkeypatch.setattr(send_webhook, "DIGEST_BUDGET", 120)
    monkeypatch.setattr(digest_to_destination, "MAX_PARTS_PER_ROUND", 1)
    monkeypatch.setattr(digest_to_destination, "PART_DELAY", 0)
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver()
    _save(site, mode="digest", digest_every=3600)
    _check()
    items += [{"title": f"Story {i}", "guid": f"s{i}"} for i in range(4)]
    _check()
    _set_state(last_digest=NOW - 4000)
    _check()
    assert len(site.posts) == 1 and _state()["digest_continue"] == 1
    for _ in range(6):
        _check()
    assert sorted(_digest_titles(site)) == [f"Story {i}" for i in range(4)]
    assert _state()["digest_continue"] == 0


def test_failed_digest_keeps_articles_for_next_time(data_dir, site, monkeypatch):
    monkeypatch.setattr(digest_to_destination, "PART_DELAY", 0)
    items = [{"title": "Seed", "guid": "0"}]
    up = {"ok": False}
    site.feed("/f", lambda: items)
    accepted = []

    def hook(h):
        import json
        if not up["ok"]:
            return 500, {}, b""
        accepted.append(json.loads(h.body))
        return 204, {}, b""
    site.routes["/hook"] = hook
    _save(site, mode="digest", digest_every=3600)
    _check()
    items.append({"title": "Story", "guid": "1"})
    _check()
    _set_state(last_digest=NOW - 4000)
    _check()
    st = _state()
    assert st["last_post_ok"] == 0 and st["digest_continue"] == 0 and st["delivery_error_since"]
    up["ok"] = True
    _set_state(last_digest=NOW - 4000)
    _check()
    assert [i["title"] for p in accepted for i in p["items"]] == ["Story"]
    assert _state()["delivery_error_since"] is None


def test_switching_back_to_instant_sends_what_waited(data_dir, site):
    items = [{"title": "Seed", "guid": "0"}]
    site.feed("/f", lambda: items)
    site.receiver()
    _save(site, mode="digest", digest_every=86400)
    _check()
    items.append({"title": "Story", "guid": "1"})
    _check()
    _save(site)
    _check()
    assert _digest_titles(site) == ["Story"]


def test_digest_time_of_day_follows_the_clock():
    ny = ZoneInfo("America/New_York")
    feed = {"digest_every": 86400, "digest_at": "08:00", "digest_tz": "America/New_York"}
    before_dst = datetime(2026, 3, 7, 8, 0, tzinfo=ny).timestamp()
    after = datetime.fromtimestamp(next_digest_time(feed, before_dst), ny)
    assert (after.month, after.day, after.hour, after.minute) == (3, 8, 8, 0)
    six = {"digest_every": 6 * 3600, "digest_at": "08:00", "digest_tz": "UTC"}
    start = datetime(2026, 1, 1, 9, 0, tzinfo=ZoneInfo("UTC")).timestamp()
    assert datetime.fromtimestamp(next_digest_time(six, start), ZoneInfo("UTC")).hour == 14
    # After three days down, one digest goes out, not twelve.
    assert latest_slot(six, start, start + 3 * 86400) > start + 3 * 86400 - 6 * 3600


# --- Alerts ---------------------------------------------------------------------

def test_alert_once_then_recovery(data_dir, site):
    broken = {"on": True}
    site.routes["/f"] = lambda h: (500, {}, b"down") if broken["on"] else (200, {}, __import__("conftest").rss([]))
    site.receiver("/alerts")
    _save(site, alert_after=600,
          alerts={"destinations": [{"type": "webhook", "label": "ops", "url": site.url("/alerts")}]})
    _check()
    assert _state()["error_since"] and site.posts == []
    _set_state(error_since=NOW - 700)
    _check(3)
    assert [p["title"] for p in site.posts] == ["Feed problem: Test"]
    assert "HTTP 500" in site.posts[0]["summary"]
    broken["on"] = False
    _check(2)
    assert [p["title"] for p in site.posts] == ["Feed problem: Test", "Feed working again: Test"]
    with db() as conn:
        assert [a["kind"] for a in recent_alerts(conn)] == ["recovered", "problem"]


def test_alert_without_destination_is_listed_not_sent(data_dir, site):
    site.routes["/f"] = lambda h: (500, {}, b"down")
    _save(site, alert_after=600)
    _check()
    _set_state(error_since=NOW - 700)
    _check()
    with db() as conn:
        (a,) = recent_alerts(conn)
    assert a["kind"] == "problem" and not a["ok"] and "no alert destination" in a["status"]


def test_alerts_off_for_a_feed(data_dir, site):
    site.routes["/f"] = lambda h: (500, {}, b"down")
    site.receiver("/alerts")
    _save(site, alert_enabled=False, alert_after=600,
          alerts={"destinations": [{"type": "webhook", "url": site.url("/alerts")}]})
    _check()
    _set_state(error_since=NOW - 7 * 86400)
    _check()
    assert site.posts == [] and _state()["alert_sent_at"] is None
