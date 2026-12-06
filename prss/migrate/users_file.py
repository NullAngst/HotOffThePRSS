# Step: fix user.json from the single-user era, and accounts missing an id
# or role. A damaged file is left untouched; the web UI then blocks sign-in
# until it is fixed.

import os
import json

from prss.storage import data_paths
from prss.storage.backup_copy import backup_copy
from prss.storage.file_lock import file_lock
from prss.users.user_normalize import normalize_users
from prss.users.user_store import save_users


def upgrade_users_file():
    with file_lock("users"):
        if not os.path.exists(data_paths.USER_FILE):
            return []
        try:
            with open(data_paths.USER_FILE, "r", encoding="utf-8") as f:
                content = f.read()
            raw = json.loads(content) if content.strip() else []
        except (ValueError, OSError) as e:
            return [f"user.json can not be read ({e}); left untouched"]
        users, changed = normalize_users(raw)
        if not changed or not users:
            return []
        backup_copy(data_paths.USER_FILE, "pre-v2")
        save_users(users)
        return ["user.json normalized (backup: user.json.pre-v2.bak)"]
