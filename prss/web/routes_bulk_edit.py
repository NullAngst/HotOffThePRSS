# Edit all: change the interval and active state of many feeds at once.

from flask import request, render_template, redirect, url_for, flash

from prss.http_url import host_of
from prss.config.config_store import load_config
from prss.config.config_normalize import DEFAULT_INTERVAL
from prss.feeds.feed_bulk_update import bulk_update
from prss.web.feed_form_parse import interval_problem
from prss.web.time_format import human_interval, interval_parts, parse_interval, INTERVAL_UNITS

STATUS_CHOICES = ("keep", "active", "paused")


def _render(cfg, form, status=200):
    feeds = [{"id": f["id"], "name": f["name"], "host": host_of(f["url"]), "active": f["active"],
              "interval": f["update_interval"], "interval_text": human_interval(f["update_interval"])}
             for f in cfg["FEEDS"]]
    groups = {}
    for f in feeds:
        groups.setdefault(f["interval"], []).append(f)
    interval_groups = [{"seconds": k, "text": human_interval(k), "count": len(v)}
                       for k, v in sorted(groups.items())]
    selected = set(form.getlist("feed_id")) if form is not None else {f["id"] for f in feeds}
    value, unit = interval_parts(DEFAULT_INTERVAL)
    if form is not None:
        value = form.get("interval_value") or value
        unit = form.get("interval_unit") if form.get("interval_unit") in INTERVAL_UNITS else unit
    return render_template("bulk_edit.html", feeds=feeds, groups=interval_groups, selected=selected,
                           interval_value=value, interval_unit=unit,
                           change_interval=(form is None or form.get("change_interval") == "true"),
                           status=(form.get("status") if form is not None else "keep")), status


def _summary(changed, ids, interval, status):
    parts = []
    if interval is not None:
        parts.append(f"checked {human_interval(interval)}")
    if status != "keep":
        parts.append(status)
    return (f"Updated {changed} of {len(ids)} selected feed{'s' if len(ids) != 1 else ''}: now "
            + " and ".join(parts) + ".")


def bulk_edit():
    cfg = load_config(strict=True)
    if not cfg["FEEDS"]:
        flash("There are no feeds to edit yet.", "warning")
        return redirect(url_for("view_feeds"))
    if request.method != "POST":
        return _render(cfg, None)
    form = request.form
    ids = set(form.getlist("feed_id"))
    status = form.get("status") if form.get("status") in STATUS_CHOICES else "keep"
    interval = parse_interval(form) if form.get("change_interval") == "true" else None
    errors = []
    if not ids:
        errors.append("Select at least one feed.")
    if interval is not None and interval_problem(interval):
        errors.append(interval_problem(interval))
    if interval is None and status == "keep":
        errors.append("Choose something to change.")
    if errors:
        for e in errors:
            flash(e, "error")
        return _render(cfg, form, 400)
    changed = bulk_update(ids, interval, None if status == "keep" else status == "active")
    flash(_summary(changed, ids, interval, status), "success")
    return redirect(url_for("view_feeds"))


def register(app):
    app.add_url_rule("/feeds/bulk", "bulk_edit", bulk_edit, methods=["GET", "POST"])
