# Importing and exporting the feed list as OPML.

import io

from flask import request, render_template, redirect, url_for, flash, send_file

from prss.config.config_store import load_config
from prss.config.config_normalize import DEFAULT_INTERVAL, MIN_INTERVAL
from prss.config.digest_settings import DEFAULT_DIGEST_EVERY
from prss.destinations.destination_types import type_name
from prss.destinations.destination_describe import describe_destination
from prss.feeds.known_destinations import known_destinations
from prss.feeds.opml_export import export_opml
from prss.feeds.opml_import import parse_opml, import_feeds, OpmlError, MAX_IMPORT
from prss.web.time_format import parse_interval, interval_parts
from prss.web.feed_form_parse import interval_problem

MAX_OPML_BYTES = 2 * 1024 * 1024


def opml_page():
    cfg = load_config(strict=True)
    dests = [{"key": k, "label": d.get("label") or type_name(d), "type": type_name(d),
              "masked": describe_destination(d)} for k, d in known_destinations(cfg).items()]
    value, unit = interval_parts(DEFAULT_INTERVAL)
    return render_template("opml.html", feed_count=len(cfg["FEEDS"]), destinations=dests,
                           interval_value=value, interval_unit=unit, max_import=MAX_IMPORT)


def export_feeds_opml():
    return send_file(io.BytesIO(export_opml(load_config(strict=True))), as_attachment=True,
                     download_name="hotofftheprss_feeds.opml", mimetype="text/x-opml")


def import_feeds_opml():
    f = request.files.get("opml_file")
    if not f or not f.filename:
        flash("Choose an OPML file first.", "error")
        return redirect(url_for("opml_page"))
    data = f.read(MAX_OPML_BYTES + 1)
    if len(data) > MAX_OPML_BYTES:
        flash("That file is larger than 2 MB.", "error")
        return redirect(url_for("opml_page"))
    interval = parse_interval(request.form)
    err = interval_problem(interval)
    if err:
        flash(err, "error")
        return redirect(url_for("opml_page"))
    try:
        found = parse_opml(data)
    except OpmlError as e:
        flash(str(e), "error")
        return redirect(url_for("opml_page"))
    if not found:
        flash("That file has no feed addresses in it.", "error")
        return redirect(url_for("opml_page"))
    # Destinations come from this server's config by key, never from the
    # form, so no secret travels through the browser.
    known = known_destinations(load_config(strict=True))
    chosen = [known[k] for k in request.form.getlist("dest_key") if k in known]
    digest = {"mode": "digest", "digest_every": DEFAULT_DIGEST_EVERY} if request.form.get("as_digest") == "true" else None
    added, skipped = import_feeds(found, chosen, max(interval, MIN_INTERVAL), request.form.get("active") == "true",
                                  digest)
    msg = f"Imported {added} feed{'s' if added != 1 else ''}."
    if skipped:
        msg += f" Skipped {skipped} that {'are' if skipped != 1 else 'is'} already here or over the {MAX_IMPORT} limit."
    if added and not chosen:
        msg += " They have no destination yet: edit them, or use Edit all."
    flash(msg, "success" if added else "warning")
    return redirect(url_for("view_digests" if digest else "view_feeds"))


def register(app):
    app.add_url_rule("/feeds/opml", "opml_page", opml_page)
    app.add_url_rule("/feeds/opml/export", "export_feeds_opml", export_feeds_opml)
    app.add_url_rule("/feeds/opml/import", "import_feeds_opml", import_feeds_opml, methods=["POST"])
