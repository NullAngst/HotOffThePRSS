# Step to schema 1: import sent_articles.yaml and feed_state.json from the
# versions before SQLite, then rename them to *.migrated so a rollback is
# still possible. On a fresh install there is nothing to import and this
# only records the version.

import os
import json
import time
from datetime import datetime, timezone

from prss.storage import data_paths
from prss.storage.db_connect import transaction
from prss.storage.meta_store import set_meta
from prss.config.config_store import load_config
from prss.destinations.destination_key import destination_key, url_key


def _iso_to_epoch(value):
    if not value:
        return None
    try:
        dt = datetime.fromisoformat(str(value))
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=timezone.utc)
        return dt.timestamp()
    except (ValueError, OverflowError, OSError):
        return None


def _load_yaml(path):
    import yaml
    loader = getattr(yaml, "CSafeLoader", yaml.SafeLoader)
    with open(path, "r", encoding="utf-8") as f:
        return yaml.load(f, Loader=loader)


def _import_sent(conn, cfg, now, report):
    """Returns the destination keys that came with memory."""
    known = set()
    if not os.path.exists(data_paths.LEGACY_SENT_FILE):
        return known
    try:
        memory = _load_yaml(data_paths.LEGACY_SENT_FILE) or {}
    except Exception as e:
        report.append(f"sent_articles.yaml unreadable ({e}); destinations will be re-seeded")
        return known
    rows = []
    if isinstance(memory, dict):
        for url, ids in memory.items():
            if not isinstance(url, str) or not isinstance(ids, (list, set, tuple)):
                continue
            k = url_key(url)
            known.add(k)
            rows.extend((k, str(i), now, now) for i in ids if i is not None)
    elif isinstance(memory, list):
        # Oldest format: one global list. Apply it to every webhook so nothing
        # already posted gets posted again. Only Discord existed back then.
        hook_urls = sorted({h["url"] for f in cfg["FEEDS"] for h in f["webhooks"] if h["type"] == "discord"})
        for url in hook_urls:
            k = url_key(url)
            known.add(k)
            rows.extend((k, str(i), now, now) for i in memory if i is not None)
    conn.executemany(
        "INSERT OR IGNORE INTO sent(webhook, article_id, first_sent, last_seen) VALUES (?,?,?,?)", rows)
    report.append(f"imported {len(rows)} sent-article records")
    return known


def _import_feed_state(conn, cfg, known, now, report):
    if not os.path.exists(data_paths.LEGACY_STATE_FILE):
        return
    try:
        with open(data_paths.LEGACY_STATE_FILE, "r", encoding="utf-8") as f:
            content = f.read()
        state = json.loads(content) if content.strip() else {}
    except Exception as e:
        state = {}
        report.append(f"feed_state.json unreadable ({e})")
    if not isinstance(state, dict):
        state = {}
    valid_ids = {f["id"] for f in cfg["FEEDS"]}
    imported = 0
    for fid, entry in state.items():
        if fid not in valid_ids or not isinstance(entry, dict):
            continue
        lp = entry.get("last_post") if isinstance(entry.get("last_post"), dict) else {}
        code = entry.get("status_code")
        code = code if isinstance(code, int) and not isinstance(code, bool) else None
        checked = _iso_to_epoch(entry.get("last_checked"))
        ok = code is not None and 200 <= code < 300
        conn.execute(
            "INSERT OR REPLACE INTO feed_state(feed_id, status_code, error, last_checked, "
            "last_success, failures, last_post_status, last_post_time, last_post_ok) "
            "VALUES (?,?,?,?,?,?,?,?,?)",
            (fid, code, None if ok or code is None else f"HTTP {code}", checked,
             checked if ok else None, 0 if ok or code is None else 1,
             lp.get("status"), _iso_to_epoch(lp.get("timestamp")),
             1 if lp.get("status") in ("Success", "Initial check (seeded)") else 0),
        )
        imported += 1
    # The old "already handled" rule, exactly: a (feed, webhook) pair counts
    # as seeded if the feed had been checked and the webhook had memory.
    # Anything else is seeded on its next check, as the old version would.
    pairs = 0
    for f in cfg["FEEDS"]:
        if f["id"] not in state:
            continue
        for h in f["webhooks"]:
            k = destination_key(h)
            if k in known:
                conn.execute("INSERT OR IGNORE INTO seeded(feed_id, webhook, seeded_at) VALUES (?,?,?)",
                             (f["id"], k, now))
                pairs += 1
    report.append(f"imported state for {imported} feed(s), {pairs} seeded destination(s)")


def upgrade_to_schema_1(conn, fresh):
    report = []
    cfg = load_config()
    now = time.time()
    with transaction(conn):
        known = _import_sent(conn, cfg, now, report)
        _import_feed_state(conn, cfg, known, now, report)
        set_meta(conn, "schema_version", 1)
    for path in (data_paths.LEGACY_SENT_FILE, data_paths.LEGACY_STATE_FILE):
        if os.path.exists(path):
            os.replace(path, path + ".migrated")
    return report
