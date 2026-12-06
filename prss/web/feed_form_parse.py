# Reading and checking the add/edit feed form.

from prss.http_url import host_of, is_http_url
from prss.config.config_normalize import MAX_SOURCES, MIN_INTERVAL, MAX_INTERVAL
from prss.config.cookie_parse import parse_cookies
from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_validate import validate_destination
from prss.destinations.destination_key import destination_key
from prss.web.time_format import parse_interval

MAX_NAME_LEN = 120
MAX_USER_AGENT_LEN = 400
DEST_FIELDS = ("type", "label", "url", "target", "token")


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


def _destinations(form, errors, warnings):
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
    if not hooks and not errors:
        errors.append("Add at least one destination.")
    return hooks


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
    name = (form.get("name") or "").strip()[:MAX_NAME_LEN]
    fields = {"name": name or host_of(url), "url": url, "extra_urls": urls[1:], "webhooks": hooks,
              "update_interval": max(interval, MIN_INTERVAL), "active": form.get("active") == "true",
              "cookies": cookies, "user_agent": (form.get("user_agent") or "").strip()[:MAX_USER_AGENT_LEN]}
    return fields, errors, warnings
