# Reading and checking the add/edit feed form.

from prss.http_url import host_of, is_http_url
from prss.config.config_normalize import MAX_SOURCES, MIN_INTERVAL, MAX_INTERVAL
from prss.config.cookie_parse import parse_cookies
from prss.config.alert_settings import MIN_ALERT_AFTER, MAX_ALERT_AFTER
from prss.config.digest_settings import MIN_DIGEST_EVERY, MAX_DIGEST_EVERY, valid_time_zone
from prss.config.filter_settings import clean_terms
from prss.articles.article_filter import rule_problem
from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_validate import validate_destination
from prss.destinations.destination_key import destination_key
from prss.web.time_format import parse_interval

MAX_NAME_LEN = 120
MAX_USER_AGENT_LEN = 400
DEST_FIELDS = ("type", "label", "url", "target", "token", "template")
PERIOD_UNITS = {"minutes": 60, "hours": 3600, "days": 86400}


def interval_problem(interval):
    if interval < MIN_INTERVAL:
        return f"Check at most every {MIN_INTERVAL} seconds."
    if interval > MAX_INTERVAL:
        return "Check at least once every 30 days."
    return None


def _source_urls(form, errors):
    urls, seen = [], set()
    for u in form.getlist("url"):
        u = (u or "").strip()
        if not u or u in seen:
            continue
        seen.add(u)
        if not is_http_url(u):
            errors.append(f"Feed addresses must start with http:// or https:// ({u[:60]}).")
            continue
        urls.append(u)
    if not urls and not errors:
        errors.append("Enter the feed address.")
    if len(urls) > MAX_SOURCES:
        errors.append(f"A feed can have at most {MAX_SOURCES} sources.")
        urls = urls[:MAX_SOURCES]
    return urls


def parse_destinations(form, errors, warnings, require_one=True):
    return _destinations(form, errors, warnings, require_one)


def _destinations(form, errors, warnings, require_one=True):
    hooks, seen = [], set()
    cols = {k: form.getlist(f"dest_{k}") for k in DEST_FIELDS}
    for i in range(len(cols["type"])):
        raw = {k: (v[i] if i < len(v) else "") for k, v in cols.items()}
        raw["label"] = (raw["label"] or "").strip()[:MAX_NAME_LEN]
        d = normalize_destination(raw)
        if d is None:
            continue                     # an empty row
        errs, warns = validate_destination(d)
        errors.extend(errs)
        warnings.extend(warns)
        k = destination_key(d)
        if errs or k in seen:
            continue
        seen.add(k)
        hooks.append(d)
    if require_one and not hooks and not errors:
        errors.append("Add at least one destination.")
    return hooks


def period_seconds(form, prefix, default_unit="hours"):
    """Seconds from a <prefix>_value / <prefix>_unit pair, or 0."""
    try:
        value = float(form.get(f"{prefix}_value") or 0)
        return int(value * PERIOD_UNITS.get(form.get(f"{prefix}_unit"), PERIOD_UNITS[default_unit]))
    except (TypeError, ValueError, OverflowError):
        return 0


def alert_after_problem(seconds):
    if not MIN_ALERT_AFTER <= seconds <= MAX_ALERT_AFTER:
        return "Alert after between 10 minutes and 30 days of trouble."
    return None


def _digest(form, errors):
    if "mode" not in form:
        return {}                      # a form from before digests: leave as is
    if form.get("mode") != "digest":
        return {"mode": ""}
    every = period_seconds(form, "digest_every")
    if not MIN_DIGEST_EVERY <= every <= MAX_DIGEST_EVERY:
        errors.append("Send a digest between every hour and every 30 days.")
    at = (form.get("digest_at") or "").strip()
    tz = (form.get("digest_tz") or "").strip()
    return {"mode": "digest", "digest_every": every, "digest_at": at,
            "digest_tz": tz if tz and valid_time_zone(tz) else "UTC"}


def _filters(form, errors):
    if "filter_include" not in form and "filter_exclude" not in form:
        return {}                      # a form from before filters: leave as is
    filters = {k: clean_terms(form.get(f"filter_{k}") or "") for k in ("include", "exclude")}
    for terms in filters.values():
        for t in terms:
            err = rule_problem(t)
            if err:
                errors.append(err)
    return filters


def parse_feed_form(form):
    """Returns (fields, errors, warnings)."""
    errors, warnings = [], []
    urls = _source_urls(form, errors)
    url = urls[0] if urls else ""
    interval = parse_interval(form)
    err = interval_problem(interval)
    if err:
        errors.append(err)
    hooks = _destinations(form, errors, warnings)
    cookies = (form.get("cookies") or "").strip()
    if cookies and not parse_cookies(cookies):
        errors.append("The cookies could not be read. Paste them as name=value pairs, "
                      "for example xf_user=...; xf_session=...")
    # Fields missing from the form (a page or script from an earlier version)
    # leave the feed's settings as they are, or take the defaults for a new one.
    alerts = {}
    if "alert_after_value" in form:
        alerts = {"alert_enabled": form.get("alert_enabled") == "true",
                  "alert_after": period_seconds(form, "alert_after")}
        err = alert_after_problem(alerts["alert_after"])
        if err:
            errors.append(err)
    filters = _filters(form, errors)
    name = (form.get("name") or "").strip()[:MAX_NAME_LEN]
    fields = {"name": name or host_of(url), "url": url, "extra_urls": urls[1:], "webhooks": hooks,
              "update_interval": max(interval, MIN_INTERVAL), "active": form.get("active") == "true",
              "cookies": cookies, "user_agent": (form.get("user_agent") or "").strip()[:MAX_USER_AGENT_LEN],
              **alerts, **({"filters": filters} if filters else {}), **_digest(form, errors)}
    return fields, errors, warnings
