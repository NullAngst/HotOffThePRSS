# Checking a destination before it is saved or tested.

from urllib.parse import urlparse

from prss.http_url import is_http_url
from prss.destinations.destination_types import TYPES, display_label

DISCORD_HOSTS = {"discord.com", "discordapp.com", "canary.discord.com", "ptb.discord.com"}


def validate_destination(d):
    """Returns (errors, warnings)."""
    errors, warnings = [], []
    name = display_label(d)
    fields = TYPES[d["type"]]["fields"]
    for field, (flabel, _placeholder, required) in fields.items():
        if required and not d.get(field):
            errors.append(f"{name}: {flabel} is required.")
    if "url" in fields and d.get("url") and not is_http_url(d["url"]):
        errors.append(f"{name}: the address must start with https:// or http://.")
    if errors:
        return errors, warnings
    host = (urlparse(d.get("url") or "").hostname or "").lower()
    t = d["type"]
    if t == "discord" and not (host in DISCORD_HOSTS and "/api/webhooks/" in d["url"]):
        warnings.append(f"{name} does not look like a Discord webhook address.")
    if t == "slack" and host != "hooks.slack.com":
        warnings.append(f"{name} does not look like a Slack webhook address.")
    if t == "mattermost" and "/hooks/" not in d["url"]:
        warnings.append(f"{name} does not look like a Mattermost webhook address.")
    if t == "matrix" and not d.get("target", "").startswith(("!", "#")):
        errors.append(f"{name}: the room must start with ! (room ID) or # (alias).")
    if t == "telegram" and ":" not in d.get("token", ""):
        errors.append(f"{name}: the bot token should look like 123456789:AA... from @BotFather.")
    if t == "ntfy" and len([p for p in urlparse(d["url"]).path.split("/") if p]) != 1:
        errors.append(f"{name}: use the full topic address, like https://ntfy.sh/your-topic.")
    return errors, warnings
