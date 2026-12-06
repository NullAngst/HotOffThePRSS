# Delivering one article, or one digest part, to any destination type.
# Each service's code lives in its own send_<service>.py; this file only
# picks the right one.

from prss.destinations.send_result import Result
from prss.destinations.message_template import render_template
from prss.destinations import (send_discord, send_slack, send_mattermost, send_matrix, send_telegram,
                               send_ntfy, send_gotify, send_webhook)

# type: (module, built-in sender, template sender, digest sender)
SERVICES = {
    "discord": (send_discord, send_discord.send_discord, send_discord.send_discord_text,
                send_discord.send_discord_digest),
    "slack": (send_slack, send_slack.send_slack, send_slack.send_slack_text, send_slack.send_slack_digest),
    "mattermost": (send_mattermost, send_mattermost.send_mattermost, send_mattermost.send_mattermost_text,
                   send_mattermost.send_mattermost_digest),
    "matrix": (send_matrix, send_matrix.send_matrix, send_matrix.send_matrix_text, send_matrix.send_matrix_digest),
    "telegram": (send_telegram, send_telegram.send_telegram, send_telegram.send_telegram_text,
                 send_telegram.send_telegram_digest),
    "ntfy": (send_ntfy, send_ntfy.send_ntfy, send_ntfy.send_ntfy_text, send_ntfy.send_ntfy_digest),
    "gotify": (send_gotify, send_gotify.send_gotify, send_gotify.send_gotify_text, send_gotify.send_gotify_digest),
    "webhook": (send_webhook, send_webhook.send_webhook, send_webhook.send_webhook_text,
                send_webhook.send_webhook_digest),
}


def _service(d):
    return SERVICES.get(d.get("type"))


def send_article(d, article, quick=False):
    """Returns a Result. `quick` limits waiting on rate limits, for Send test.
    A destination with a template sends the rendered template instead of
    the built-in format."""
    svc = _service(d)
    if svc is None:
        return Result(False, f"Unknown destination type {d.get('type')!r}")
    module, builtin, text_sender, _digest = svc
    try:
        if d.get("template"):
            text = render_template(d["template"], article, escape=module.TEXT_ESCAPE)
            return text_sender(d, text, article, quick=quick)
        return builtin(d, article, quick=quick)
    except Exception as e:                 # a formatting bug must not kill the check
        return Result(False, f"Could not build the message ({type(e).__name__})")


def digest_format(d):
    """(line function, character budget per part) for the destination."""
    module = _service(d)[0]
    return module.digest_line, module.DIGEST_BUDGET


def send_digest_part(d, digest, quick=False):
    svc = _service(d)
    if svc is None:
        return Result(False, f"Unknown destination type {d.get('type')!r}")
    try:
        return svc[3](d, digest, quick=quick)
    except Exception as e:
        return Result(False, f"Could not build the digest ({type(e).__name__})")
