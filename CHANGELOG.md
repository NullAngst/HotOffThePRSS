# Changelog

Format: [Better Changelogs](https://github.com/NullAngst/Better_Changelogs)

## 2026.12.23 - Missed articles, sign-in security, broken feeds

* SECURITY: Fixed sign-in using up the server's memory. Every password check takes 32 MB and nothing limited how many ran at once, so 60 sign-ins sent together took the app from 95 MB to 1,956 MB, without an account. Four run at a time now, and the same test peaks at 308 MB.
* SECURITY: Fixed the slow-down after wrong passwords. Attempts sent all at once got past it, and the password box for turning two-factor sign-in on or off, or for new recovery codes, had none at all.
* SECURITY: Fixed first-time setup opening to anyone when `user.json` could be read but held no usable account. It counts as damaged now, like an unreadable file.
* SECURITY: Fixed a recovery code staying valid after use when `user.json` could not be saved. The sign-in fails instead.
* SECURITY: Changed feed cookies so they are never sent unencrypted when the feed's address is https:// and the site redirects to http://.
* Fixed articles waiting up to 6 hours, or never going out, after a destination was down or the container was stopped mid-check. The next check asked the site for changes only, was told there were none, and never looked at the article again.
* Fixed posts reported as sent when the destination's address redirects, usually an http:// address on a site that moved to https://. Nothing arrived. It shows as a failure now, names the new address, and the article stays queued.
* Fixed one stray `<`, unquoted attribute or odd comment in a feed hiding every article after it, with the feed still shown as Healthy. An article that is cut off is left out until it is complete, since it could be posted twice.
* Fixed `{link}` in Discord and Mattermost templates breaking every address with an @ in it, such as Mastodon's and Medium's.
* Fixed a destination that refuses every post looking fine on the dashboard and never raising an alert. The same for a feed whose check fails inside the app.
* Fixed ntfy and Matrix digests in scripts such as Cyrillic, Chinese or Japanese going over the services' size limits, which count bytes.
* Fixed a template that comes out empty, such as `{summary}` for an article without one. The usual format is sent instead of an empty message the service refuses.
* Fixed docker stop during a rate limit waiting until the container was killed, which lost the article. It stops at once, and the article goes out after the restart.
* Fixed Matrix posts going to the old room after an alias moved to a new one, until a restart.
* Fixed a digest being sent at the first check after a feed was switched to instant and back to a digest.
* Fixed OPML import refusing files that are not UTF-8.
* Fixed the health check failing when `PRSS_BIND` names one address. It also uses 13 MB instead of 44 MB each minute.
* Fixed authenticator apps showing "Hot+Off+The+PRSS".
* Fixed a full disk during a restore leaving half a backup file that counted as the backup from then on.
* Fixed an upload that is too large always leading to the Backup page, and Remove on a feed's only destination keeping its message template.
* Changed this file from `changes.md` to `CHANGELOG.md`.

Why: A review of the whole code found articles that could go missing without any sign of it, and a sign-in page that anyone could use to take the server down.

## 2026.12.20 - UX overhaul

* New standard palette next to verdigris: neutral greys, a blue accent and system fonts for headings, in light and dark. Text colors meet 4.5:1 contrast on the backgrounds they are used on.
* New Appearance panel in Settings: palette (Verdigris or Standard) and mode (Match the system, Light or Dark). Saved per browser in localStorage, like the existing light/dark button, and applied before the first paint so pages never flash the wrong colors.
* The masthead's light/dark button and the Appearance panel stay in sync.
* Verdigris stays the default. Nothing changes for anyone who does not pick the new palette.

Why: A plain, conventional look for people who do not want the verdigris and copper colors, without losing the existing one.

## 2026.12.19 - Backend overhaul

* Rewritten in Go. One static binary, `prss`, runs the web UI and the scheduler. Templates, CSS and JavaScript are built into it. The Python code, `Docker/requirements.txt` and `Docker/docker_entrypoint.sh` are gone.
* Takes over a data folder from the last Python release (commit ab2a958) as is: `config.json` version 5, `user.json` with Werkzeug password hashes, `secret.key`, `prss_state.db` schema 4. Seen-article memory, queued digests, alerts, two-factor secrets and recovery codes all carry over, and nothing is re-seeded or posted twice. Files are only rewritten if they need tidying, with a `*.pre-go.bak` copy. Rolling back to Python on the same folder works.
* Older data folders are refused on start with a message pointing at the Python release that upgrades them. The legacy upgrade steps (single-user `user.json`, YAML and JSON state files, config versions 1 to 4, schemas 1 to 3) were not ported.
* New feed parser written to give the same article ids, links, titles and dates as Python's feedparser, checked against feedparser's output on its own test corpus and a set of real-world feeds. This is what makes the switch repost nothing.
* Docker: two-stage build, `golang:alpine` then `alpine:latest`, both unpinned. Every build runs `go get -u ./...` first, so dependencies stay at their newest release the way pip installs did. The image holds the binary and CA certificates only. The binary drops from root to `PUID:PGID` itself and answers the health check itself (`prss healthcheck`).
* Same compose files, environment variables, volume, port and container name, so a Portainer stack moves over with Pull and redeploy.
* New commands: `prss check` and `prss reset-2fa USERNAME`, which replaces `python3 -m prss.users.two_factor_reset_cli`.
* Without Docker: one systemd unit instead of two.
* config.json is parsed once and kept until the file changes, instead of on every page load and status poll. gzip writers are reused.
* `PRSS_THREADS` removed, nothing to size any more. `PRSS_BIND` defaults to `:5000`, which takes IPv6 and IPv4; the old `[::]:5000 0.0.0.0:5000` value still works.
* Keyword filters with regular expressions use Go's syntax. Lookahead, lookbehind and backreferences are not supported; such rules are named in the log on start and skipped until edited.
* Everyone is signed out once after the switch, since the session cookie format changed.
* CI runs `gofmt`, `go vet`, `go test -race` and the JavaScript syntax check, and builds the image the way a deploy does.
* Tests ported and extended: delivery and digest rules, templates, alerts, two-factor flows, roles, OPML, feed changes, password hashes from Werkzeug, destination error handling, and a takeover of a data folder written by the last Python release.

Why: Less memory, faster pages and no Python stack to keep up. Measured side by side with 200 feeds on the same data: memory 27 MB for the whole app against 177 MB for the Python web and scheduler processes, the Feeds page 47 ms against 62 ms, a status poll 3 ms against 12 ms. Every page renders pixel for pixel the same as before. Moving over is stop, pull, start on the same data folder.

## 2026.12.09 - Backend overhaul

* The web UI is served by waitress instead of gunicorn. From release 25 on, gunicorn's threaded worker gives each new connection a thread and waits up to 5 seconds for its request. Browsers and reverse proxies open spare connections and leave them idle, so a few of them used up all 8 threads and a click on Feeds or Digests waited behind them. With 32 idle connections a page waited up to 40 seconds on gunicorn 27; on waitress it took 0.03 seconds with 64. Every build installs the newest gunicorn, which is how this appeared without any change to the app.
* New `prss/web/web_server.py` starts waitress: port 5000 on IPv6 and IPv4 (IPv4 only without IPv6, as before), 8 threads, idle connections closed after 75 seconds, and a clean shutdown on docker stop. `PRSS_BIND`, `PRSS_THREADS` and `PRSS_KEEPALIVE` adjust it, with or without Docker.
* Access log: one line per request on stdout with the time it took, so slow requests show up in docker logs. `PRSS_ACCESS_LOG=0` turns it off. It replaces gunicorn's access log, which had no timings.
* Package change: `gunicorn` replaced by `waitress` in `Docker/requirements.txt`.
* Without Docker: the systemd web unit now runs `venv/bin/python -m prss.web.web_server`. An old unit that still runs gunicorn keeps working, with the stalls.
* Tests: 97 to 100, including 20 idle connections held open while a page must answer within 2 seconds.

Why: Clicking between pages could take up to a minute. Page rendering was never the problem (about 40 ms for the Feeds page with 200 feeds, and under 0.1 seconds with the scheduler delivering in the background). The stall came only from idle connections: it showed up on gunicorn 27 and not on gunicorn 23, and it does not happen at all on waitress. Docker setups need no change: stop, pull, start.

## 2026.12.09 - Performance

* Pages, CSS, JS and status updates are gzip-compressed by the app (standard library only, no new packages). The Feeds page with 200 feeds went from 1,030 KB to 37 KB per load.
* CSS, JS and the favicon no longer carry the session cookie or "Vary: Cookie". Cloudflare, nginx and other caching proxies refused to cache them because of the cookie. Pages and status updates still renew it, so an open dashboard stays signed in.
* CSS and JS linked with the current ?v= hash are cached for a year and marked immutable, so Firefox stops re-checking every file on each auto-refresh. An update changes the hash, so new files still load at once.
* Live updates poll every 10 seconds unless a feed you clicked Check now on is still queued or checking. Before, any feed the scheduler was checking switched every open dashboard to 2.5-second polling, which with many feeds was nearly all the time.
* /api/status takes board=feeds or board=digests and after=<delivery id>, so each poll carries only that page's rows and only new deliveries. Without them it answers as before. 200 feeds: 724 KB to 21 KB of polling per 30 seconds.
* The dashboard only touches a row when its values changed, only re-sorts when the order changed, and no longer writes the sort choice to localStorage on every poll. Timestamp tooltips use one shared date formatter. Browser main-thread time during live updates roughly halved or better in testing (515 to 193 ms per 30 seconds in manual order, 831 to 386 ms sorted by status).
* Tests: 92 to 97.

Why: The interface was slow. Measured with 200 feeds in headless Chrome against gunicorn run the way the container runs it, with a stand-in scheduler keeping a few feeds checking. Server time per page was not the problem (about 40 ms for the Feeds page); the size of what was sent, how often, and how much of the page was rewritten each time were. The data format did not change: upgrading is stop, pull, start, and rolling back works on the same data folder.

## 2026.12.06 - New features / Security patches

* Digests: a Digests page and an Add digest button. A digest collects a feed's new articles and sends a list of linked headlines every few hours or days, optionally at a set time of day in the browser's time zone. Long digests are split into numbered parts under each service's length limit and keep sending until caught up. Send digest now sends what is waiting.
* Alerts: an Alerts page with current problems, history, and where alerts go. A feed whose checks fail, or whose posts are refused, for longer than its alert time raises one alert and later one recovery notice. On for every feed by default, 24 hours, changeable or switched off per feed. Without an alert destination they are only listed on the page. The navigation shows how many feeds have an open alert.
* Keyword filters per feed: include and exclude rules, whole words or regular expressions. Left-out articles are remembered as seen.
* Optional message templates per destination, with {title}, {link}, {summary}, {feed} and {published}. Discord templates can ping roles written in the template; nothing in a feed's content can ping.
* OPML import and export. Imports skip feeds already present, take destinations chosen from the server's own config, and can import as daily digests.
* Two-factor sign-in with any TOTP app (Aegis, Google Authenticator), optional per account, with ten one-time recovery codes. The Owner can remove it from anyone, a Super Admin from Admins, and a server command removes it from the Owner.
* Security: a password alone never makes a session for a 2FA account; it only opens a 5-minute second step with 5 tries. Codes are single use, even inside their 30 seconds. Wrong codes are throttled per account and per address. Turning 2FA on or off signs out other sessions, and any session without the second step is refused for a 2FA account. A damaged 2FA secret keeps the account locked instead of turning 2FA off.
* Security: OPML uploads are parsed with defusedxml, so entity expansion and external entities are refused.
* Fix: Mattermost turned an @channel or @name in a feed's title or summary into a ping. Matrix messages now opt out of name highlighting too.
* Fix: a form from an earlier version (or a script) that leaves out the new fields keeps the feed's settings instead of resetting them.
* Upgrade: config.json goes to version 5 and prss_state.db to schema 4 on start, automatically. Every feed gets alerts on after 24 hours, nothing gets a template, filter or digest, and there is no alert destination, so everything behaves as before. A feed that was already failing counts from the upgrade, so no burst of alerts.
* New packages: pyotp, qrcode, defusedxml, tzdata.
* Tests: 60 to 92, including attempts to get around the second sign-in step.

Why: Requested features. The upgrade was checked by running the previous release's entrypoint on a data folder, stopping it, and starting this one on the same folder: the data was upgraded with nothing reposted, and rolling back started cleanly.

## 2026.12.05 - Backend overhaul / Security patches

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

Why: The four big files had grown past the point where one feature could be read on its own. Splitting them made the duplicate-post and migration logic auditable file by file, and the review along the way found the bugs above. The upgrade was checked by running the previous release's entrypoint on a data folder, stopping it, and starting this one on the same folder: nothing was reposted, the next new article was posted, and existing accounts signed in.

## 2026.11.26 - Backend overhaul / Security patches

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

Why: An audit for duplicate posts, lockups and security holes. Most of the duplicate cases were reproduced against a local feed and destination before being fixed, and the test suite keeps them fixed.
