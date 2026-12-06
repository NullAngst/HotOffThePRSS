# A short hash of every static file. Templates add it to CSS and JS links, so
# browsers fetch new files after an update instead of a cached copy.

import os
import hashlib


def asset_version(static_dir):
    h = hashlib.sha256()
    for root, dirs, files in os.walk(static_dir):
        dirs.sort()
        for name in sorted(files):
            path = os.path.join(root, name)
            with open(path, "rb") as f:
                h.update(os.path.relpath(path, static_dir).encode() + f.read())
    return h.hexdigest()[:10]
