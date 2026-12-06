# Check step 3: record each source's result, and sum them up for the feed.

from urllib.parse import urlparse

from prss.storage.db_connect import db
from prss.state.source_state import update_source_state
from prss.scheduler.scheduler_log import log

SOURCE_PATH_LIMIT = 40


def source_name(url):
    p = urlparse(url)
    path = p.path if len(p.path) <= SOURCE_PATH_LIMIT else p.path[:SOURCE_PATH_LIMIT - 1] + "…"
    return f"{p.hostname or url}{path}"


def _failure_summary(failed, source_count):
    url, err, _n = failed[0]
    if source_count == 1:
        return err
    summary = f"{source_name(url)}: {err}"
    if len(failed) > 1:
        summary += f" (+{len(failed) - 1} more source{'s' if len(failed) > 2 else ''} failing)"
    return summary


def record_source_results(feed, results, now):
    """Returns the feed-level state to save at the end of the check."""
    failed, redirected = [], None
    with db() as conn:
        for url, sst, res in results:
            upd = {"last_checked": now, "status_code": res["status"],
                   "redirected_to": res["redirected_to"], "redirect_code": res["redirect_code"]}
            if res["error"]:
                upd.update(error=res["error"], failures=(sst.get("failures") or 0) + 1)
                failed.append((url, res["error"], upd["failures"]))
            else:
                upd.update(error=None, failures=0, last_success=now)
                if not res["not_modified"]:
                    upd.update(etag=res["etag"], modified=res["modified"])
            if res["redirected_to"] and not redirected:
                redirected = (res["redirected_to"], res["redirect_code"])
            update_source_state(conn, feed["id"], url, **upd)

    state = {"last_checked": now, "checking_since": None,
             "status_code": results[0][2]["status"] if len(results) == 1 else None,
             "redirected_to": redirected[0] if redirected else None,
             "redirect_code": redirected[1] if redirected else None,
             "error": None, "failures": 0}
    if failed:
        summary = _failure_summary(failed, len(results))
        state.update(error=summary, failures=max(f[2] for f in failed))
        log(f"[{feed['name']}] {summary}")
    if len(failed) < len(results):
        state["last_success"] = now
    return state
