# Adding a feed. Its first check marks existing articles as seen.

import uuid

from prss.config.config_store import edit_config


def add_feed(fields):
    with edit_config() as cfg:
        cfg["FEEDS"].append({"id": str(uuid.uuid4()), **fields})   # empty options dropped on save
