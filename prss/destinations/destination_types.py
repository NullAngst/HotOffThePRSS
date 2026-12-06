# The services articles can be sent to.
#
# A destination is a dict stored in config.json under a feed's "webhooks":
#
#   {"type": "discord", "label": "...", "url": "...", "target": "...", "token": "..."}
#
# Only the fields a type uses are kept. "target" and "token" are left out
# when empty, so a Discord destination looks exactly as it did in earlier
# versions apart from the added "type".
#
# "fields" lists which of url/target/token the type uses, with the label,
# placeholder and whether it is required. The form and the validator both
# read it, so a new type needs an entry here plus a send_<type>.py file
# registered in send_article.py.

TYPES = {
    "discord": {
        "name": "Discord",
        "help": "Channel settings, Integrations, Webhooks, New Webhook, Copy Webhook URL.",
        "fields": {"url": ("Webhook URL", "https://discord.com/api/webhooks/…", True)},
    },
    "slack": {
        "name": "Slack",
        "help": "Create a Slack app with Incoming Webhooks turned on, add a webhook to a channel, and copy its URL.",
        "fields": {"url": ("Webhook URL", "https://hooks.slack.com/services/…", True)},
    },
    "mattermost": {
        "name": "Mattermost",
        "help": "Integrations, Incoming Webhooks, Add Incoming Webhook. Rocket.Chat incoming webhooks also work with this type.",
        "fields": {"url": ("Webhook URL", "https://chat.example.com/hooks/…", True)},
    },
    "matrix": {
        "name": "Matrix",
        "help": "Use a separate bot account that has joined the room. Its access token is under Settings, Help & About, Advanced in Element. Room aliases (#room:server) and room IDs (!id:server) both work.",
        "fields": {
            "url": ("Homeserver", "https://matrix.org", True),
            "target": ("Room", "#news:matrix.org or !abc123:matrix.org", True),
            "token": ("Access token", "syt_…", True),
        },
    },
    "telegram": {
        "name": "Telegram",
        "help": "Create a bot with @BotFather and add it to the group or channel (as an admin for channels). Chat IDs look like -1001234567890; public channels can use @channelname.",
        "fields": {
            "token": ("Bot token", "123456789:AA…", True),
            "target": ("Chat ID", "-1001234567890 or @channelname", True),
        },
    },
    "ntfy": {
        "name": "ntfy",
        "help": "The full topic address on ntfy.sh or your own server. An access token is only needed for protected topics.",
        "fields": {
            "url": ("Topic URL", "https://ntfy.sh/your-topic", True),
            "token": ("Access token (optional)", "tk_…", False),
        },
    },
    "gotify": {
        "name": "Gotify",
        "help": "Create an application in Gotify and use its token.",
        "fields": {
            "url": ("Server", "https://gotify.example.com", True),
            "token": ("Application token", "A1b2C3…", True),
        },
    },
    "webhook": {
        "name": "Generic webhook",
        "help": "Posts a JSON object (feed, title, link, summary, published, image) to any URL. Useful for n8n, Node-RED or Home Assistant.",
        "fields": {"url": ("URL", "https://example.com/hook", True)},
    },
}

# Services that drop a repeated send of the same message on their own. Only
# these are retried after a request that got no answer.
IDEMPOTENT = {"matrix"}


def type_name(d):
    return TYPES[d["type"]]["name"]


def display_label(d):
    return d.get("label") or type_name(d)
