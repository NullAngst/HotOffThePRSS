# The Flask session signing key, created once and kept in the data folder so
# sessions survive restarts and upgrades.

import os
import time
import tempfile
import contextlib

from prss.storage import data_paths
from prss.storage.atomic_write import atomic_write
from prss.storage.file_lock import file_lock

KEY_BYTES = 32
MIN_KEY_BYTES = 16


def _read_key():
    try:
        with open(data_paths.SECRET_KEY_FILE, "rb") as f:
            return f.read()
    except FileNotFoundError:
        return None


def _create_key():
    """Create the key only if no file exists. Several processes (the web
    server, the scheduler, a second copy on the same data folder) can start
    at the same moment on first boot, and os.link() fails when the target
    exists, so exactly one of them wins and the rest read its key."""
    fd, tmp = tempfile.mkstemp(prefix=".tmp_key_", dir=data_paths.DATA_DIR)
    try:
        with os.fdopen(fd, "wb") as f:
            f.write(os.urandom(KEY_BYTES))
            f.flush()
            os.fsync(f.fileno())
        os.chmod(tmp, 0o600)
        with contextlib.suppress(FileExistsError):
            os.link(tmp, data_paths.SECRET_KEY_FILE)
    finally:
        with contextlib.suppress(OSError):
            os.unlink(tmp)


def _replace_short_key():
    """A key file cut short (a full disk, a crash during the first start)
    used to stop the web UI from ever starting. Replace it under a lock, and
    only if it is still short once the lock is held."""
    with file_lock("secret"):
        key = _read_key()
        if key is None or len(key) < MIN_KEY_BYTES:
            print("[secret] secret.key was empty or too short; created a new one. "
                  "Everyone has to sign in again.", flush=True)
            atomic_write(data_paths.SECRET_KEY_FILE, os.urandom(KEY_BYTES), mode=0o600)


def get_secret_key():
    data_paths.ensure_data_dir()
    for _ in range(50):
        key = _read_key()
        if key is not None and len(key) >= MIN_KEY_BYTES:
            return key
        if key is None:
            _create_key()
        else:
            _replace_short_key()
        time.sleep(0.02)
    raise RuntimeError("Could not create or read secret.key")
