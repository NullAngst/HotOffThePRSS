# Feed backups: download config.json, and restore it from an upload.

import json
import time

from prss.storage import data_paths
from prss.storage.backup_copy import backup_copy
from prss.storage.file_lock import file_lock
from prss.config.config_store import load_config, save_config
from prss.config.config_normalize import normalize_config


class RestoreError(Exception):
    pass


def export_config():
    with file_lock("config"):
        return json.dumps(load_config(strict=True), indent=4).encode("utf-8")


def restore_config(data):
    """Replace every feed with the ones in `data`. Returns the feed count.
    Articles already seen are not posted again: memory is per destination,
    and destinations never posted to are seeded on their first check."""
    if not isinstance(data, dict) or not isinstance(data.get("FEEDS"), list):
        raise RestoreError("That file has no FEEDS list, so it is not a Hot Off The PRSS config.")
    cfg, _ = normalize_config(data)
    if data["FEEDS"] and not cfg["FEEDS"]:
        raise RestoreError("None of the feeds in that file have an address.")
    with file_lock("config"):
        backup_copy(data_paths.CONFIG_FILE, time.strftime("pre-restore-%Y%m%d-%H%M%S"))
        save_config(cfg)
    return len(cfg["FEEDS"])
