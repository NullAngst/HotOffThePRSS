# One-off copies of a data file before a migration or a restore rewrites it.

import os
import shutil


def backup_copy(path, tag):
    """Copy `path` to `path.<tag>.bak` unless that copy already exists."""
    if not os.path.exists(path):
        return None
    dest = f"{path}.{tag}.bak"
    if not os.path.exists(dest):
        shutil.copy2(path, dest)
    return dest
