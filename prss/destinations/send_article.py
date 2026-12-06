# Delivering one article to any destination type.

from prss.destinations.send_result import Result
from prss.destinations.send_discord import send_discord
from prss.destinations.send_slack import send_slack
from prss.destinations.send_mattermost import send_mattermost
from prss.destinations.send_matrix import send_matrix
from prss.destinations.send_telegram import send_telegram
from prss.destinations.send_ntfy import send_ntfy
from prss.destinations.send_gotify import send_gotify
from prss.destinations.send_webhook import send_webhook

SENDERS = {
    "discord": send_discord, "slack": send_slack, "mattermost": send_mattermost,
    "matrix": send_matrix, "telegram": send_telegram, "ntfy": send_ntfy,
    "gotify": send_gotify, "webhook": send_webhook,
}


def send_article(d, article, quick=False):
    """Returns a Result. `quick` limits waiting on rate limits, for Send test."""
    sender = SENDERS.get(d.get("type"))
    if sender is None:
        return Result(False, f"Unknown destination type {d.get('type')!r}")
    try:
        return sender(d, article, quick=quick)
    except Exception as e:                 # a formatting bug must not kill the check
        return Result(False, f"Could not build the message ({type(e).__name__})")
