# Reading and writing config.json.

import json
import contextlib

from prss.storage import data_paths
from prss.storage.atomic_write import atomic_write
from prss.storage.file_lock import file_lock
from prss.config.config_normalize import normalize_config


class ConfigError(Exception):
    """config.json exists but can not be read."""


def load_config(strict=False):
    """Load and normalize config.json.

    A missing file is an empty config. A damaged one raises ConfigError with
    strict=True, so callers that change or prune things can tell "no feeds"
    apart from "could not read the feeds"."""
    try:
        with open(data_paths.CONFIG_FILE, "r", encoding="utf-8") as f:
            raw = json.load(f)
    except FileNotFoundError:
        raw = {"FEEDS": []}
    except (ValueError, OSError) as e:          # ValueError covers JSON and decoding
        if strict:
            raise ConfigError(str(e))
        print(f"Warning: config.json unreadable ({e}); using empty config.", flush=True)
        raw = {"FEEDS": []}
    cfg, _ = normalize_config(raw)
    return cfg


def save_config(cfg):
    """Write config.json. Callers hold file_lock("config")."""
    cfg, _ = normalize_config(cfg)
    atomic_write(data_paths.CONFIG_FILE, json.dumps(cfg, indent=4), mode=0o600)
    return cfg


@contextlib.contextmanager
def edit_config():
    """Read-modify-write under the lock. The yielded dict is saved when the
    block exits without an exception. A damaged file raises ConfigError
    before anything is written, so it is never overwritten by one edit."""
    with file_lock("config"):
        cfg = load_config(strict=True)
        yield cfg
        save_config(cfg)
