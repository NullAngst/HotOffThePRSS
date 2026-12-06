# Advisory locks shared by the web UI and the scheduler.
#
# Each lock is a dedicated file that is never replaced. Locking the data file
# itself does not work, because atomic_write() swaps in a new inode and the
# lock stays attached to the old one.

import os
import fcntl
import contextlib

from prss.storage import data_paths


@contextlib.contextmanager
def file_lock(name):
    data_paths.ensure_data_dir()
    path = os.path.join(data_paths.DATA_DIR, f".{name}.lock")
    with open(path, "a+") as f:
        fcntl.flock(f, fcntl.LOCK_EX)
        try:
            yield
        finally:
            fcntl.flock(f, fcntl.LOCK_UN)
