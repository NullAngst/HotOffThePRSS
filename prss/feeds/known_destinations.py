# Every distinct destination already used by a feed, so imports and new
# feeds can pick one without retyping (or resending) its secrets.

from prss.destinations.destination_key import destination_key


def known_destinations(cfg):
    """{key: destination}, in the order they first appear."""
    out = {}
    for f in cfg["FEEDS"]:
        for h in f["webhooks"]:
            out.setdefault(destination_key(h), h)
    return out
