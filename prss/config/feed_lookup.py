# Finding a feed in the config, and listing its source addresses.

def feed_urls(feed):
    """Every source address of a feed, primary first."""
    return [feed["url"], *feed.get("extra_urls", [])]


def find_feed(cfg, feed_id):
    return next((f for f in cfg["FEEDS"] if f["id"] == feed_id), None)
