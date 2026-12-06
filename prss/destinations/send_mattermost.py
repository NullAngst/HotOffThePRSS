# Mattermost incoming webhooks (Rocket.Chat accepts the same).

from prss.destinations.http_send import send_request
from prss.destinations.message_format import markdown_message


def send_mattermost(d, a, quick=False):
    return send_request("POST", d["url"], json={"text": markdown_message(a)}, quick=quick)
