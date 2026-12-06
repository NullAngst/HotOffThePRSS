# The message sent by Send test on the feed form.

import time

LABEL_LIMIT = 80


def sample_article(label, username):
    return {"title": "Hot Off The PRSS is connected",
            "link": None,
            "summary": f"New articles for {label[:LABEL_LIMIT]} will appear here.",
            "published": time.time(), "image": None,
            "feed_name": f"Test sent by {username}", "uid": None}
