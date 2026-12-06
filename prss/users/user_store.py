# Reading and writing user.json.

import json
import contextlib

from prss.storage import data_paths
from prss.storage.atomic_write import atomic_write
from prss.storage.file_lock import file_lock
from prss.users.user_normalize import normalize_users


class UsersError(Exception):
    """user.json exists but can not be read."""


def load_users(strict=False):
    """A missing or empty file means no accounts yet.

    With strict=True a damaged file raises UsersError. The web UI relies on
    that to refuse first-time setup: treating a damaged file as "no users"
    would let anyone who reaches the page create a new Owner over it."""
    try:
        with open(data_paths.USER_FILE, "r", encoding="utf-8") as f:
            content = f.read()
        raw = json.loads(content) if content.strip() else []
    except FileNotFoundError:
        return []
    except (ValueError, OSError) as e:
        if strict:
            raise UsersError(str(e))
        print(f"Warning: user.json unreadable ({e}).", flush=True)
        return []
    users, _ = normalize_users(raw)
    return users


def save_users(users):
    """Write user.json. Callers hold file_lock("users")."""
    users, _ = normalize_users(users)
    atomic_write(data_paths.USER_FILE, json.dumps(users, indent=2), mode=0o600)


@contextlib.contextmanager
def edit_users():
    with file_lock("users"):
        users = load_users(strict=True)
        yield users
        save_users(users)
