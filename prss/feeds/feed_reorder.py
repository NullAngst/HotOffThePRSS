# The dashboard's drag-to-reorder, saved for everyone.

from prss.config.config_store import edit_config


def reorder_feeds(order):
    """Feeds missing from `order` keep their relative order at the end."""
    pos = {fid: i for i, fid in enumerate(order) if isinstance(fid, str)}
    with edit_config() as cfg:
        cfg["FEEDS"].sort(key=lambda f: pos.get(f["id"], len(pos)))
