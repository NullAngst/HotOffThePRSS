# Telegram bots.

import os
import html

from prss.destinations.http_send import send_request
from prss.destinations.message_format import html_message_parts, plain_message

# Override only for a self-hosted Telegram Bot API server.
TELEGRAM_API = os.environ.get("PRSS_TELEGRAM_API", "https://api.telegram.org").rstrip("/")
MESSAGE_LIMIT = 4096
CONFIG_ERRORS = ("chat not found", "not enough rights", "bot was kicked",
                 "not a member", "have no rights", "group chat was upgraded")


def _payload(d, a):
    """Cutting HTML mid-tag makes Telegram refuse the whole message, so a
    long one is shortened by dropping parts instead."""
    text = "\n".join(html_message_parts(a))
    if len(text) > MESSAGE_LIMIT:
        text = "\n".join(html_message_parts({**a, "summary": ""}))
    if len(text) > MESSAGE_LIMIT:
        return {"chat_id": d["target"], "text": plain_message(a)[:MESSAGE_LIMIT]}
    return {"chat_id": d["target"], "text": text, "parse_mode": "HTML"}


def send_telegram(d, a, quick=False):
    return send_request("POST", f"{TELEGRAM_API}/bot{d['token']}/sendMessage", json=_payload(d, a),
                        quick=quick, config_errors=CONFIG_ERRORS)


TEXT_ESCAPE = None


def send_telegram_text(d, text, a, quick=False):
    """Plain text, so feed content can not inject markup."""
    return send_request("POST", f"{TELEGRAM_API}/bot{d['token']}/sendMessage",
                        json={"chat_id": d["target"], "text": text[:MESSAGE_LIMIT]},
                        quick=quick, config_errors=CONFIG_ERRORS)


DIGEST_BUDGET = 3800


def digest_line(item):
    title = html.escape(item["title"])
    if item.get("link"):
        return f'• <a href="{html.escape(item["link"], quote=True)}">{title}</a>'
    return f"• {title}"


def send_telegram_digest(d, dg, quick=False):
    text = f"<b>{html.escape(dg['header'])}</b>\n" + "\n".join(dg["lines"])
    return send_request("POST", f"{TELEGRAM_API}/bot{d['token']}/sendMessage",
                        json={"chat_id": d["target"], "text": text[:MESSAGE_LIMIT], "parse_mode": "HTML",
                              "link_preview_options": {"is_disabled": True}},
                        quick=quick, config_errors=CONFIG_ERRORS)
