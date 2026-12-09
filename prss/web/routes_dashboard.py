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


def _int_arg(name):
    try:
        return max(0, int(request.args.get(name, 0)))
    except ValueError:
        return 0


def api_status():
    """The dashboard's live updates. Optional query arguments keep each poll
    small: board=feeds or board=digests returns only that page's rows, and
    after=<id> only the deliveries newer than the ones already shown. Without
    them the answer is the same as in earlier versions."""
    cfg = load_config(strict=True)
    snap = dashboard_snapshot(with_sources=False, deliveries_after=_int_arg("after"))
    board = request.args.get("board")
    feeds = [f for f in cfg["FEEDS"] if board not in ("feeds", "digests") or is_digest(f) == (board == "digests")]
    return jsonify(
        now=snap["now"],
        scheduler=snap["scheduler"],
        feeds=[feed_view(f, snap["feeds"].get(f["id"]), snap["waiting"].get(f["id"], 0)) for f in feeds],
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
