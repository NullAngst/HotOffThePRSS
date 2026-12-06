# The placeholders a message template can use, for the forms' help text.

from prss.destinations.message_template import PLACEHOLDERS

TEMPLATE_HELP = ("Optional. Leave empty for the usual format. Placeholders: "
                 + ", ".join("{" + p + "}" for p in PLACEHOLDERS)
                 + ". On Discord, mentions such as <@&role id> or @everyone work only when written here.")
