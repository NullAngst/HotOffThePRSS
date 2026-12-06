# Changes

2026.12.05 - Backend overhaul / Security patches

* Restructured the code into the `prss/` package, one feature per file. `prss_core.py` (917 lines), `scheduler.py` (738), `main_web.py` (1118) and `destinations.py` (552) became small files grouped by area: storage, migrate, config, users, state, feeds, fetch, articles, destinations, scheduler, web. The largest Python file is now about 150 lines.
* Data migrations: `run_migrations.py` owns the order and each upgrade step is its own file. They still run on every start, before anything else, and do nothing once the data is current.
* A feed check: `check_feed.py` owns the order and each step (start, download, record, plan seeding, deliver, finish) is its own file.
* One file per destination service (`send_discord.py`, `send_slack.py`, ...).
* Web routes are split into one file per page group, and no longer touch files or the database themselves. Deleting a feed, re-seeding after a cookie change, switching to a redirect, sign-in throttling and account changes moved into `prss/feeds`, `prss/users` and `prss/state`, where they are tested without a browser.
* `static/app.js` (766 lines) split into one file per feature under `static/js`, started in order by `page_start.js`.
* `main_web.py` and `scheduler.py` stay at the same paths as short entry files, so Docker, Portainer and systemd setups keep working unchanged. Without `PRSS_DATA_DIR` the data folder is still the project folder.
* The data format did not change. Upgrading is stop, pull, start, and rolling back to the previous release works on the same data folder.
* New `Docker/README.md`: Portainer built from the repository, Portainer Web editor with an image built on the host, plain Compose, and upgrading from any earlier version.
* New `Docker/docker-compose.prebuilt.yml` for an image built on the host. Both compose files take `PRSS_DATA_PATH`, `PRSS_PORT`, `PUID` and `PGID` from the environment, with defaults equal to the old hardcoded values, so Portainer's Environment variables work and existing stacks deploy unchanged.
* Fix: a config.json or user.json containing `Infinity` (which JSON parsing accepts) as an interval or session counter crashed the web UI and the scheduler on every load, including through a restored backup. It now falls back to the default.
* Fix: an empty or cut-short `secret.key` stopped the web UI from ever starting. It is now replaced with a new key (everyone signs in again).
* Fix: when a service kept answering "rate limited", the last retry still waited up to 30 seconds before giving up, holding up every other post to that destination.
* Fix: Slack refusing a post over its thumbnail dropped the article. It is now resent without the thumbnail, the way Discord posts already fell back.
* Fix: moving a feed row with the arrow keys while a filter or search was active moved it past hidden rows. It now skips them, like dragging does.
* Fix: an oversized request from the page's own scripts got an HTML redirect instead of a JSON error.
* Fix: switching a feed to its redirect target while the feed was being deleted could still change the deleted feed's state.
* Security: wrong "current password" attempts on the change-password form are now throttled like failed sign-ins, so a stolen session can not guess the password at full speed.
* Security: the Owner account can not be deleted or demoted through the account functions even if a route check were bypassed.
* Data files are in `.gitignore` for installs that run from the project folder.
* Tests: 38 to 60. New upgrade tests start from a data folder written by the previous release, from pre-SQLite files, from schema 1 and 2 databases, and from the single-user `user.json`. CI also runs pyflakes and checks every script's syntax.

Reasons for changes: the four big files had grown past the point where one feature could be read on its own. Splitting them made the duplicate-post and migration logic auditable file by file, and the review along the way found the bugs above. The upgrade was checked by running the previous release's entrypoint on a data folder, stopping it, and starting this one on the same folder: nothing was reposted, the next new article was posted, and existing accounts signed in.

2026.11.26 - Backend overhaul / Security patches

* Articles whose guid or link changes on every download (fresh `utm_` tracking parameters, random guids) are no longer posted again on each check. Every article is also remembered by title plus date, and entries without a guid by title plus cleaned-up link.
* A post that times out after the destination received it is no longer retried, which used to post it once per check. Matrix posts use a fixed transaction id per article, so they are still retried safely.
* Articles are recorded as sent before the request goes out and released again on a clean failure. A crash or a failed database write after a post can no longer repeat it on every check.
* Sources are downloaded in full at least every 6 hours. A feed that only answered "304 Not Modified" for a month used to lose its memory and repost its undated articles.
* A source not read for about four weeks (paused or failing) has its articles marked as seen again instead of reposting them.
* A new destination is only set up once every source of the feed loads, so a source that was down at that moment can not post its backlog later.
* Only one scheduler runs per data folder.
* The scheduler no longer retries a feed every 3 seconds when its result can not be saved.
* Feed downloads are cut off after 20 seconds of wall-clock time even when a server sends one byte at a time. Before, such a server could hold a worker for hours.
* Only permanent redirects (301, 308) show a feed as Moved. Temporary 302 and 307 redirects no longer suggest switching addresses.
* Discord posts that are refused for one bad embed field are resent in a plainer form instead of being dropped.
* Telegram messages that are too long are shortened by dropping parts instead of cutting HTML mid-tag, which Telegram refused.
* Slack links containing `|` or `>` no longer break the message.
* Send test gives up on rate limits after a few seconds, so it can not outlive the web request.
* Security: a damaged `user.json` no longer opens first-time setup to anyone. Sign-in is blocked with a clear error page until it is fixed.
* Security: a damaged `config.json` is never overwritten by a feed edit. Changes are refused with an error until it is fixed or restored.
* Security: fixed an open redirect after sign-in (`next=/\evil.example`) and after an expired form (foreign Referer).
* Security: failed sign-ins are also throttled per address across all usernames, which stops password spraying.
* Security: the Docker container runs as `PUID:PGID` (default 1000:1000) instead of root.
* Passwords stored with the old pbkdf2 method are re-hashed with Werkzeug's current default at the next sign-in.
* Entering "inf" or "nan" as an interval shows a form error instead of a server error.
* The default User-Agent follows Chrome's release schedule by date instead of a hardcoded version.
* `/healthz` returns 503 when the scheduler is down, so Docker and Portainer show the container as unhealthy.
* Docker: `docker stop` now stops the scheduler cleanly too (it used to be killed mid-post), and the image rebuilds from the newest Python 3 base and package releases on every deploy.
* CSS and JS links carry a content hash, so browsers load the new files after an update.
* The dashboard updates a feed's paused state live when it changes elsewhere.
* Removed `convert_config.sh`; the app has converted old configs on its own for several versions.
* Added a test suite, GitHub Actions checks, `maintenance.md` and this file.

Reasons for changes: an audit for duplicate posts, lockups and security holes. Most of the duplicate cases were reproduced against a local feed and destination before being fixed, and the test suite keeps them fixed.
