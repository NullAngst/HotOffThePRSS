# Edit all: the check interval and active state of many feeds at once.

from prss.config.config_store import edit_config


def bulk_update(ids, interval=None, active=None):
    """Returns how many feeds actually changed."""
    changed = 0
    with edit_config() as cfg:
        for f in cfg["FEEDS"]:
            if f["id"] not in ids:
                continue
            before = (f["update_interval"], f["active"])
            if interval is not None:
                f["update_interval"] = interval
            if active is not None:
                f["active"] = active
            if (f["update_interval"], f["active"]) != before:
                changed += 1
    return changed
