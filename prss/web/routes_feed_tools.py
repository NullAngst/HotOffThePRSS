# The feed form's Preview and Send test buttons.

from flask import g, request, jsonify

from prss.http_url import is_http_url
from prss.config.cookie_parse import parse_cookies
from prss.fetch.feed_preview import preview_feed
from prss.destinations.destination_normalize import normalize_destination
from prss.destinations.destination_validate import validate_destination
from prss.destinations.destination_describe import describe_destination
from prss.destinations.destination_types import type_name
from prss.destinations.send_article import send_article
from prss.destinations.sample_article import sample_article
from prss.web.feed_form_parse import MAX_USER_AGENT_LEN, DEST_FIELDS


def api_preview():
    data = request.get_json(silent=True) or {}
    url = (data.get("url") or "").strip()
    if not is_http_url(url):
        return jsonify(ok=False, error="Enter an address starting with http:// or https://.")
    cookies = (data.get("cookies") or "").strip()
    if cookies and not parse_cookies(cookies):
        return jsonify(ok=False, error="The cookies could not be read. Paste them as name=value pairs.")
    user_agent = (data.get("user_agent") or "").strip()[:MAX_USER_AGENT_LEN] or None
    return jsonify(preview_feed(url, cookies=cookies or None, user_agent=user_agent))


def api_test_webhook():
    data = request.get_json(silent=True) or {}
    d = normalize_destination({k: data.get(k) for k in DEST_FIELDS})
    if d is None:
        return jsonify(ok=False, error="Fill in the destination first.")
    errors, _ = validate_destination(d)
    if errors:
        return jsonify(ok=False, error=" ".join(errors))
    res = send_article(d, sample_article(d["label"] or "this channel", g.user["username"]), quick=True)
    where = f"{type_name(d)} to {describe_destination(d)}"
    if res.ok:
        print(f"[web] Test {where} sent by {g.user['username']}", flush=True)
    else:
        print(f"[web] Test {where} failed: {res.message}", flush=True)
    return jsonify(ok=res.ok, error=None if res.ok else res.message)


def register(app):
    app.add_url_rule("/api/preview", "api_preview", api_preview, methods=["POST"])
    app.add_url_rule("/api/test-webhook", "api_test_webhook", api_test_webhook, methods=["POST"])
