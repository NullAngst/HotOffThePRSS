# Only one scheduler per data folder. Two of them would each decide the same
# article is new and both post it.

import os
import fcntl

from prss.storage import data_paths


def scheduler_lock():
    """Hold the returned file open for as long as the scheduler runs. Returns
    None when another scheduler already holds the lock."""
    data_paths.ensure_data_dir()
    f = open(os.path.join(data_paths.DATA_DIR, ".scheduler.lock"), "a+")
    try:
        fcntl.flock(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        f.close()
        return None
    return f
