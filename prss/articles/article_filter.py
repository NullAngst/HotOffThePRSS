# Keyword filters. An article is left out when it matches an exclude rule,
# or when include rules exist and it matches none of them. Left-out articles
# are remembered as seen, so changing the rules later never posts them.
#
# A rule is a word or phrase, matched as whole words and ignoring case, or a
# regular expression between slashes: /linux \d+\.\d+/

import re

from prss.articles.text_clean import clean_text

TITLE_LEN = 1000
SUMMARY_LEN = 4000


def compile_rule(term):
    if len(term) > 2 and term.startswith("/") and term.endswith("/"):
        return re.compile(term[1:-1], re.I)
    return re.compile(r"(?<!\w)" + re.escape(term) + r"(?!\w)", re.I)


def rule_problem(term):
    """An error message for a regular expression that does not compile."""
    try:
        compile_rule(term)
    except re.error as e:
        return f"The filter {term[:60]} is not a valid regular expression ({e})."
    return None


def _text(entry):
    return (clean_text(entry.get("title"), TITLE_LEN) + "\n"
            + clean_text(entry.get("summary") or entry.get("description"), SUMMARY_LEN))


def filtered_out_ids(feed, articles):
    filters = feed.get("filters") or {}
    include = [compile_rule(t) for t in filters.get("include", []) if not rule_problem(t)]
    exclude = [compile_rule(t) for t in filters.get("exclude", []) if not rule_problem(t)]
    if not include and not exclude:
        return frozenset()
    out = set()
    for a in articles:
        text = _text(a.entry)
        if any(r.search(text) for r in exclude) or (include and not any(r.search(text) for r in include)):
            out.add(a.aid)
    return frozenset(out)
