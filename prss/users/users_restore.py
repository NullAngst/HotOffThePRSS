# Restoring user.json from an uploaded backup.

import time

from prss.storage import data_paths
from prss.storage.backup_copy import backup_copy
from prss.storage.file_lock import file_lock
from prss.users.user_store import save_users
from prss.users.user_normalize import normalize_users
from prss.users.user_action_error import UserActionError


def restore_users(data):
    """Replace every account with the ones in `data`. Returns the count."""
    raw = [data] if isinstance(data, dict) else data
    if not isinstance(raw, list) or not raw:
        raise UserActionError("That file does not contain any users.")
    if len(raw) > 1 and not any(isinstance(u, dict) and u.get("role") == "owner" for u in raw):
        raise UserActionError("That file has no owner account; restoring it would lock everyone out.")
    users, _ = normalize_users(raw)
    if not users:
        raise UserActionError("None of the users in that file have a username and password.")
    with file_lock("users"):
        backup_copy(data_paths.USER_FILE, time.strftime("pre-restore-%Y%m%d-%H%M%S"))
        save_users(users)
    return len(users)
