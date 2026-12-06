# The dashboard page, its live status feed and saving the feed order.

from flask import request, render_template, jsonify, flash

from prss.config.config_store import load_config, ConfigError
from prss.config.digest_settings import is_digest
from prss.state.dashboard_snapshot import dashboard_snapshot
from prss.feeds.feed_reorder import reorder_feeds
from prss.web.feed_view import feed_view, feed_row, feed_counts

DELIVERY_FIELDS = ("id", "ts", "feed_name", "webhook_label", "title", "link", "status", "ok")


def _board(digests):
    """The Feeds page lists feeds that post as articles arrive, the Digests
    page lists digests. Both share one template."""
    try:
        cfg = load_config(strict=True)
    except ConfigError as e:
        flash(f"config.json can not be read ({e}). Feeds can not be changed until it is fixed "
              "or a backup is restored.", "error")
        cfg = {"FEEDS": []}
    snap = dashboard_snapshot()
    rows = [feed_row(f, snap["feeds"].get(f["id"]), snap["sources"].get(f["id"], {}), snap["waiting"].get(f["id"], 0))
            for f in cfg["FEEDS"] if is_digest(f) == digests]
    return render_template("dashboard.html", feeds=rows, counts=feed_counts(rows), digests=digests,
                           deliveries=snap["deliveries"], sched=snap["scheduler"])


def view_feeds():
    return _board(False)


def view_digests():
    return _board(True)


def api_status():
    cfg = load_config(strict=True)
    snap = dashboard_snapshot(with_sources=False)
    return jsonify(
        now=snap["now"],
        scheduler=snap["scheduler"],
        feeds=[feed_view(f, snap["feeds"].get(f["id"]), snap["waiting"].get(f["id"], 0)) for f in cfg["FEEDS"]],
        deliveries=[{k: d[k] for k in DELIVERY_FIELDS} for d in snap["deliveries"]],
    )


def api_reorder():
    order = (request.get_json(silent=True) or {}).get("order")
    if not isinstance(order, list):
        return jsonify(ok=False, error="Expected a list of feed ids."), 400
    reorder_feeds(order)
    return jsonify(ok=True)


def register(app):
    app.add_url_rule("/", "view_feeds", view_feeds)
    app.add_url_rule("/digests", "view_digests", view_digests)
    app.add_url_rule("/api/status", "api_status", api_status)
    app.add_url_rule("/api/reorder", "api_reorder", api_reorder, methods=["POST"])
