# Check step 4b: articles left out by the feed's keyword filters. They are
# handled like a new source's backlog: remembered, never sent.

from prss.articles.article_filter import filtered_out_ids
from prss.scheduler.scheduler_log import log


def filter_skip_ids(feed, articles):
    out = filtered_out_ids(feed, articles)
    if out:
        log(f"[{feed['name']}] {len(out)} article(s) left out by keyword filters")
    return out
