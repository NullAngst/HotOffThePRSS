# Maintenance

A checklist for keeping Hot Off The PRSS healthy and current. Run through it every couple of months, or right after a Python or Debian release.

## 1. Check the running instance

1. Open the dashboard. The masthead should say "Scheduler running".
2. Run `docker ps` (or look in Portainer). The container should show `healthy`. Unhealthy means the web UI or the scheduler is down.
3. Skim the logs for repeated errors: `docker logs --since 72h hotofftheprss 2>&1 | grep -v "GET /" | less`
4. Filter the dashboard by Needs attention. Fix or remove feeds that have failed for weeks, and switch Moved feeds to their new address.
5. Look at the Recent deliveries panel for red entries. "not retried, so it can not be posted twice" now and then is normal. Many of them in a row for one destination means it is slow or overloaded.

## 2. Update

The image is not pinned to any version, by design. Every deploy pulls the newest `python:3-slim` image and installs the newest release of each package in `Docker/requirements.txt`, since `docker-compose.yml` sets `pull: true` and `no_cache: true`.

1. Back up first: Backup page, download `config.json` and `user.json`. Or copy the data folder.
2. Pull and redeploy the stack in Portainer, or run `git pull && cd Docker && docker compose up -d --build`. Every way of deploying, with its update steps, is in `Docker/README.md`.
3. Watch the log for `[migrate]` lines and for errors during start: `docker logs -f hotofftheprss`
4. Repeat step 1 of the check above.

The trade-off of not pinning: a brand-new Python release can, rarely, break a package before the package catches up. If a build fails right after a new Python release:

1. Read the build error to find the package.
2. Change `FROM python:3-slim` in `Docker/Dockerfile` to the previous minor, for example `python:3.14-slim`.
3. Redeploy, and put it back to `python:3-slim` at the next check once the package has a release for the new Python.

## 3. Things that age and how to check them

| What | Where | How to check |
|---|---|---|
| Python packages | `Docker/requirements.txt` | Only lower bounds live here. Raise one if the code starts using a newer feature. Nothing else to do |
| Base image | `Docker/Dockerfile` | `python:3-slim` tracks the newest Python 3. Nothing to do unless a build breaks (see above) |
| GitHub Actions | `.github/workflows/checks.yml` | Compare `actions/checkout` and `actions/setup-python` with their Releases pages and move to the newest major tag |
| Default User-Agent | `prss/fetch/user_agent.py` | Computed from the date on Chrome's four-week schedule. If Chrome changes its cadence, update `CHROME_BASE_TIME`, `CHROME_BASE_VERSION` and `CHROME_CYCLE_SECONDS` |
| Destination APIs | `prss/destinations/send_*.py` | Send test to one destination of each type you use. Breaking API changes show up there first, and each service's code is in its own file |
| Discord, Slack, Telegram limits | the `*_LIMIT` constants at the top of each `send_*.py` | Title 256, embed description 4096, Telegram 4096, Slack section 3000. Check the services' docs if posts start getting refused |
| Tracking parameter list | `prss/articles/entry_identity.py`, `TRACKING_PARAM` | If a feed's links carry a new click-tracking parameter that changes every download, add it here |
| 2FA, OPML, time zone packages | `Docker/requirements.txt` | `pyotp`, `qrcode`, `defusedxml`, `tzdata`. Lower bounds only, like the rest. If a new release of one breaks, `tests/test_two_factor.py` and `tests/test_opml.py` fail first |
| Digest length limits | `DIGEST_BUDGET` in each `prss/destinations/send_*.py` | Characters per digest message. Lower one if a service starts refusing long digests |
| Page speed | `prss/web/response_compress.py`, `static_cache.py`, `session_cookie.py` | In the browser's dev tools, Network tab, reload the Feeds page. The page and `/api/status` should say `gzip`, CSS and JS should come from cache with no `Set-Cookie`, and `/api/status` should repeat about every 10 seconds while nothing is queued. `tests/test_web_performance.py` checks the headers |
| Web server | `waitress` in `Docker/requirements.txt`, started by `prss/web/web_server.py` | `tests/test_web_server.py` holds 20 idle connections open and checks a page still answers within 2 seconds. If it fails after an update, the server has started giving idle connections a thread. Do not switch back to gunicorn's threaded worker: from 25 on it does exactly that |
| Previous-release fixture | `tests/fixtures/previous_release` | A data folder from the release before the `prss/` restructure. Keep it. When a release changes the data format, add a new fixture next to it the same way rather than replacing it, so every upgrade path stays tested |

## 4. Run the checks locally

1. `python3 -m venv venv`
2. `venv/bin/pip install --upgrade -r Docker/requirements.txt pytest pyflakes`
3. `venv/bin/python -m pytest -q tests`
4. `venv/bin/python -m pyflakes main_web.py scheduler.py prss tests`
5. `for f in static/js/*.js; do node --check "$f"; done`, if you have Node installed.
6. `shellcheck Docker/docker_entrypoint.sh`, if you have shellcheck installed.

GitHub Actions runs the same checks, plus a Docker build and health check, on every push to main and every pull request.

## 4.5. Where to make a change

The code follows one rule: one feature per file, named for what it does, so a feature can be audited by reading one file.

- A new destination service: an entry in `prss/destinations/destination_types.py`, a new `send_<service>.py` with the usual sender plus `send_<service>_text`, `TEXT_ESCAPE`, `digest_line`, `DIGEST_BUDGET` and `send_<service>_digest`, and one line in `SERVICES` in `send_article.py`.
- A new data format: a new step file in `prss/migrate` and one line in `DB_STEPS` (or a new call) in `run_migrations.py`. Bump `DB_SCHEMA_VERSION` in `prss/storage/db_schema.py` or `CONFIG_VERSION` in `prss/config/config_normalize.py`. Add a test in `tests/test_migrations.py` that starts from the old format.
- A new step in a feed check: a new file in `prss/scheduler` and a call in `check_feed.py`, which is the only file that knows the order.
- A new page: a `routes_<area>.py` in `prss/web` with a `register(app)` function, added to the list in `app.py`. Anything that reads or writes data goes in `prss/feeds`, `prss/users` or `prss/state`, never in the route.
- Dashboard behaviour: a file in `static/js`, added to the script list in `templates/base.html` and started from `page_start.js` (or `dashboard.js` for dashboard features).
- Constants live in the one file that uses them. If two files need one, it moves to the file that owns that feature and the other imports it.

## 5. Data upkeep

Nothing needs pruning by hand. The scheduler trims the seen-article memory, the delivery log (500 entries) and old login throttles on its own.

- `*.bak` and `*.migrated` files pile up in the data folder after upgrades and restores. Once an upgrade has run fine for a few weeks, delete the older ones.
- To look inside the state database: `sqlite3 /data/compose/hotofftheprss/prss_state.db "SELECT COUNT(*) FROM sent;"`. Do this with the container stopped if you plan to change anything.

## 6. When something breaks

| Symptom | Likely cause |
|---|---|
| "Scheduler is not running" | Check the log for a crash loop. The entrypoint restarts the scheduler every 5 seconds and logs each exit |
| "Another scheduler is already using this data directory" | A second copy (another container, a systemd service) points at the same folder. Stop one |
| Pages take seconds to load | Look for `[web]` lines in the log: each request shows how long it took. Long times there mean the app is slow; short times there but a slow browser mean something in between (proxy, network). A `Task queue depth` warning means every web thread was busy; raise `PRSS_THREADS` |
| "Accounts file unreadable" page | `user.json` is damaged. Restore the newest `user.json.pre-*.bak` |
| Feeds can not be saved, red banner about `config.json` | `config.json` is damaged. Restore a backup from the Backup page or the newest `config.json.*.bak` |
| Permission denied errors after an update | `PUID`/`PGID` do not match the data folder's owner and the container could not change it. Fix the owner on the host, or set `PUID=0` |
| A feed posts the same story again | Look at the story's links in the raw feed for a parameter that changes each time and add it to `TRACKING_PARAM` in `prss/articles/entry_identity.py`. Then open an issue with the feed address |
| Someone lost their authenticator | The Owner (or a Super Admin, for Admins) uses Remove 2FA in Settings, People. For the Owner: `python3 -m prss.users.two_factor_reset_cli OWNERNAME` on the server |
| A digest never arrives | Check the Digests page: "waiting" counts what is queued and Next shows when it goes. A failing destination keeps its articles queued until the next digest time and raises an alert |
| Container restarts in a loop right after an upgrade, log ends in a `[migrate]` error | The data folder could not be upgraded. Read the error, fix the cause (usually permissions), or restore the backup and roll back. See `Docker/README.md` |
