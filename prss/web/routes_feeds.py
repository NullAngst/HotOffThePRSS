# Adding, editing, deleting, pausing and checking one feed.

from flask import request, render_template, redirect, url_for, flash, jsonify

from prss.config.config_store import load_config
from prss.config.config_normalize import DEFAULT_INTERVAL
from prss.config.alert_settings import DEFAULT_ALERT_AFTER
from prss.config.digest_settings import DEFAULT_DIGEST_EVERY, is_digest
from prss.config.feed_lookup import find_feed
from prss.destinations.destination_types import TYPES
from prss.state.feed_state import request_force_check
from prss.state.dashboard_snapshot import current_scheduler_status
from prss.feeds.feed_add import add_feed as add_feed_to_config
from prss.feeds.feed_edit import edit_feed as save_feed_edit
from prss.feeds.feed_delete import delete_feed as delete_feed_from_config
from prss.feeds.feed_pause import toggle_pause
from prss.feeds.feed_adopt_redirect import adopt_redirect as switch_to_redirect, NoRedirect
from prss.feeds.digest_send_now import request_digest_now
from prss.web.template_help import TEMPLATE_HELP
from prss.web.feed_form_parse import parse_feed_form
from prss.web.request_kind import wants_json
from prss.web.time_format import interval_parts, hours_or_days


def _render_form(feed, mode, status=200):
    value, unit = interval_parts(int(feed.get("update_interval") or DEFAULT_INTERVAL))
    digest_value, digest_unit = hours_or_days(int(feed.get("digest_every") or DEFAULT_DIGEST_EVERY))
    alert_value, alert_unit = hours_or_days(int(feed.get("alert_after") or DEFAULT_ALERT_AFTER))
    return render_template("feed_form.html", feed=feed, mode=mode, dest_types=TYPES,
                           interval_value=value, interval_unit=unit, is_digest=is_digest(feed),
                           digest_value=digest_value, digest_unit=digest_unit,
                           alert_value=alert_value, alert_unit=alert_unit,
                           template_help=TEMPLATE_HELP), status


def _flash_all(messages, category):
    for m in messages:
        flash(m, category)


def _gone():
    if wants_json():
        return jsonify(ok=False, error="Feed not found"), 404
    flash("That feed no longer exists.", "error")
    return redirect(url_for("view_feeds"))


def add_feed():
    if request.method != "POST":
        cfg = load_config(strict=True)
        blank = {"name": "", "url": "", "webhooks": [], "update_interval": DEFAULT_INTERVAL, "active": True,
                 "alert_enabled": True, "alert_after": cfg["ALERTS"]["default_after"]}
        if request.args.get("mode") == "digest":
            blank.update(mode="digest", digest_every=DEFAULT_DIGEST_EVERY)
        return _render_form(blank, "add")
    fields, errors, warnings = parse_feed_form(request.form)
    if errors:
        _flash_all(errors, "error")
        return _render_form(fields, "add", 400)
    add_feed_to_config(fields)
    _flash_all(warnings, "warning")
    if fields.get("mode") == "digest":
        flash(f"Added the {fields['name']} digest. The first check marks existing articles as seen; "
              "newer ones are collected and sent together.", "success")
        return redirect(url_for("view_digests"))
    flash(f"Added {fields['name']}. The first check marks existing articles as seen; "
          "only articles published after that are posted.", "success")
    return redirect(url_for("view_feeds"))


def edit_feed(feed_id):
    feed = find_feed(load_config(strict=True), feed_id)
    if feed is None:
        return _gone()
    if request.method != "POST":
        return _render_form(feed, "edit")
    fields, errors, warnings = parse_feed_form(request.form)
    if errors:
        _flash_all(errors, "error")
        return _render_form({**feed, **fields}, "edit", 400)
    if not save_feed_edit(feed_id, fields):
        flash("That feed was deleted while you were editing it.", "error")
        return redirect(url_for("view_feeds"))
    _flash_all(warnings, "warning")
    flash(f"Saved {fields['name']}.", "success")
    return redirect(url_for("view_digests" if is_digest({**feed, **fields}) else "view_feeds"))


def delete_feed(feed_id):
    removed = delete_feed_from_config(feed_id)
    if not removed:
        return _gone()
    flash(f"Deleted {removed['name']}.", "success")
    return redirect(url_for("view_feeds"))


def toggle_pause_feed(feed_id):
    feed = toggle_pause(feed_id)
    if not feed:
        return _gone()
    if wants_json():
        return jsonify(ok=True, active=feed["active"])
    flash(f"{'Resumed' if feed['active'] else 'Paused'} {feed['name']}.", "success")
    return redirect(url_for("view_feeds"))


def force_check_feed(feed_id):
    """Queues a check for the scheduler instead of running it inside the web
    request, which could time out the gunicorn worker and race with the
    scheduler checking the same feed."""
    feed = find_feed(load_config(strict=True), feed_id)
    if not feed:
        return _gone()
    request_force_check(feed_id)
    msg = None
    if current_scheduler_status()["state"] != "up":
        msg = "Queued, but the scheduler is not running, so nothing will happen until it starts."
    if wants_json():
        return jsonify(ok=True, warning=msg)
    flash(msg or f"Checking {feed['name']} now.", "warning" if msg else "success")
    return redirect(url_for("view_feeds"))


def send_digest_now(feed_id):
    feed = find_feed(load_config(strict=True), feed_id)
    if not feed or not is_digest(feed):
        return _gone()
    request_digest_now(feed_id)
    if wants_json():
        return jsonify(ok=True, warning=None)
    flash(f"Sending the {feed['name']} digest now.", "success")
    return redirect(url_for("view_digests"))


def adopt_redirect(feed_id):
    try:
        new_url = switch_to_redirect(feed_id, (request.form.get("source") or "").strip() or None)
    except LookupError:
        return _gone()
    except NoRedirect:
        flash("There is no new address to switch to.", "error")
        return redirect(url_for("view_feeds"))
    flash(f"Now using {new_url}.", "success")
    return redirect(url_for("view_feeds"))


def register(app):
    app.add_url_rule("/add", "add_feed", add_feed, methods=["GET", "POST"])
    app.add_url_rule("/edit/<feed_id>", "edit_feed", edit_feed, methods=["GET", "POST"])
    app.add_url_rule("/delete/<feed_id>", "delete_feed", delete_feed, methods=["POST"])
    app.add_url_rule("/toggle_pause/<feed_id>", "toggle_pause_feed", toggle_pause_feed, methods=["POST"])
    app.add_url_rule("/force_check/<feed_id>", "force_check_feed", force_check_feed, methods=["POST"])
    app.add_url_rule("/feeds/<feed_id>/adopt-redirect", "adopt_redirect", adopt_redirect, methods=["POST"])
    app.add_url_rule("/feeds/<feed_id>/send-digest", "send_digest_now", send_digest_now, methods=["POST"])
