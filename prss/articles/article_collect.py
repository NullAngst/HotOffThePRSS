# Merging the entries of every source of a feed into one list of articles.

from collections import namedtuple

from prss.articles.entry_time import entry_time
from prss.articles.entry_identity import entry_id, entry_aliases

# aid: primary key; keys: aid plus usable aliases; published: epoch or None
Article = namedtuple("Article", "aid keys entry published")


def collect_articles(parsed_results):
    """`parsed_results` holds (url, source_state, fetch_result) for each
    source that was downloaded and parsed. Returns (articles, ids_by_source)
    where ids_by_source[url] is the set of primary ids that source carried.
    An article in several sources appears once."""
    found, by_id, ids_by_source = [], set(), {}
    for url, _sst, r in parsed_results:
        ids = ids_by_source.setdefault(url, set())
        for e in r["parsed"].entries:
            aid = entry_id(e)
            if not aid:
                continue
            ids.add(aid)
            if aid in by_id:
                continue
            by_id.add(aid)
            published = entry_time(e)
            found.append((aid, e, published, entry_aliases(e, published)))
    # An alias that two different articles share in this very download can
    # not tell them apart, so neither uses it.
    owners = {}
    for aid, _e, _p, aliases in found:
        for a in aliases:
            owners.setdefault(a, set()).add(aid)
    articles = [Article(aid, (aid, *[a for a in aliases if len(owners[a]) == 1]), e, p)
                for aid, e, p, aliases in found]
    return articles, ids_by_source
