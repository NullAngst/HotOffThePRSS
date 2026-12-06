# Check step 4: decide which articles only go into the memory.
#
# Sources read for the first time, or for the first time in so long that
# their memory may have been pruned, contribute only to the memory. An
# article that an established source also carries is treated normally.

from prss.state.state_prune import SENT_RETENTION_SECONDS
from prss.scheduler.scheduler_log import log
from prss.scheduler.source_results import source_name

# Kept below the retention period, so a source is re-seeded before its
# memory can have been pruned.
STALE_SOURCE_AFTER = SENT_RETENTION_SECONDS - 2 * 86400


def seed_only_ids(feed, parsed_results, ids_by_source, all_seeded, now):
    established, first_load = set(), set()
    for url, sst, _r in parsed_results:
        last = sst.get("last_parsed")
        is_new = not last or now - last > STALE_SOURCE_AFTER
        (first_load if is_new else established).update(ids_by_source.get(url, ()))
        if is_new and all_seeded:
            why = "new source" if not last else f"not read for {int((now - last) // 86400)} days"
            log(f"[{feed['name']}] {source_name(url)}: {why}; existing articles marked as seen")
    return frozenset(first_load - established)
