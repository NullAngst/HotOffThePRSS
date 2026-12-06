# Step: normalize config.json once and write it back, so feed ids and the
# destination format are stable on disk. A damaged file is left untouched.

import os
import json

from prss.storage import data_paths
from prss.storage.backup_copy import backup_copy
from prss.storage.file_lock import file_lock
from prss.config.config_normalize import normalize_config, CONFIG_VERSION
from prss.config.config_store import save_config


def upgrade_config_file():
    with file_lock("config"):
        if not os.path.exists(data_paths.CONFIG_FILE):
            save_config({"FEEDS": []})
            return []
        try:
            with open(data_paths.CONFIG_FILE, "r", encoding="utf-8") as f:
                raw = json.load(f)
        except (ValueError, OSError) as e:
            return [f"config.json can not be read ({e}); left untouched"]
        cfg, changed = normalize_config(raw)
        if not changed:
            return []
        tag = f"pre-v{CONFIG_VERSION}"
        backup_copy(data_paths.CONFIG_FILE, tag)
        save_config(cfg)
        return [f"config.json upgraded to version {CONFIG_VERSION} (backup: config.json.{tag}.bak)"]
