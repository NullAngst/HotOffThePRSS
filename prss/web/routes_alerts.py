# The Alerts page: where alerts go, current problems and alert history.

from flask import request, render_template, redirect, url_for, flash

from prss.config.config_store import load_config
from prss.destinations.destination_types import TYPES
from prss.state.alerts_overview import alerts_overview
from prss.feeds.alert_settings_save import save_alert_settings
from prss.web.feed_form_parse import parse_destinations, period_seconds, alert_after_problem
from prss.web.time_format import hours_or_days


def alerts_page():
    cfg = load_config(strict=True)
    overview = alerts_overview(cfg)
    value, unit = hours_or_days(cfg["ALERTS"]["default_after"])
    return render_template("alerts.html", settings=cfg["ALERTS"], dest_types=TYPES,
                           default_value=value, default_unit=unit, feed_count=len(cfg["FEEDS"]),
                           muted=sum(1 for f in cfg["FEEDS"] if not f.get("alert_enabled", True)), **overview)


def save_alerts():
    errors, warnings = [], []
    hooks = parse_destinations(request.form, errors, warnings, require_one=False)
    for h in hooks:
        h.pop("template", None)
    default_after = period_seconds(request.form, "default_after")
    err = alert_after_problem(default_after)
    if err:
        errors.append(err)
    if errors:
        for e in errors:
            flash(e, "error")
        return redirect(url_for("alerts_page"))
    save_alert_settings(hooks, default_after)
    for w in warnings:
        flash(w, "warning")
    flash("Alert settings saved." if hooks else
          "Alert settings saved. With no destination, problems are only listed on this page.", "success")
    return redirect(url_for("alerts_page"))


def register(app):
    app.add_url_rule("/alerts", "alerts_page", alerts_page)
    app.add_url_rule("/alerts/settings", "save_alerts", save_alerts, methods=["POST"])
