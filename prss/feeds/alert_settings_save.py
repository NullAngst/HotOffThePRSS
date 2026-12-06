# Saving the Alerts page: where alerts go and the default alert time for
# new feeds.

from prss.config.config_store import edit_config


def save_alert_settings(destinations, default_after):
    with edit_config() as cfg:
        cfg["ALERTS"] = {"destinations": destinations, "default_after": default_after}
