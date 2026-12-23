# Maintenance

A checklist for keeping Hot Off The PRSS healthy and current. Run through it every couple of months, or right after a Go or Alpine release.

## 1. Check the running instance

1. Open the dashboard. The masthead should say "Scheduler running".
2. Run `docker ps` (or look in Portainer). The container should show `healthy`. Unhealthy means the web UI or the scheduler is down.
3. Skim the logs for repeated errors: `docker logs --since 72h hotofftheprss 2>&1 | grep -v '"GET ' | less`
4. Filter the dashboard by Needs attention. Fix or remove feeds that have failed for weeks, and switch Moved feeds to their new address.
5. Look at the Recent deliveries panel for red entries. "not retried, so it can not be posted twice" now and then is normal. Many of them in a row for one destination means it is slow or overloaded.

## 2. Update

The image is not pinned to any version, by design. Every deploy pulls the newest `golang:alpine` and `alpine:latest` images and runs `go get -u ./...` before compiling, so every Go module is at its newest release. `docker-compose.yml` sets `pull: true` and `no_cache: true` so none of it comes from cache.

1. Back up first: copy the data folder, or download `config.json` and `user.json` from the Backup page.
2. Pull and redeploy the stack in Portainer, or run `git pull && cd Docker && docker compose up -d --build`. Every way of deploying, with its update steps, is in `Docker/README.md`.
3. Watch the log for errors during start: `docker logs -f hotofftheprss`
4. Repeat step 1 of the check above.

The trade-off of not pinning: a new release of a dependency can, rarely, break the build or change behaviour. A broken build is harmless, since the deploy fails and the running container stays up. When it happens:

1. Read the build error to find the module.
2. Run `go get -u ./... && go mod tidy && go test ./...` locally to reproduce it, and fix the code for the new release.
3. If the fix has to wait, pin that one module in the Dockerfile's `RUN` line after `go get -u ./...`, for example `go get github.com/pquerna/otp@v1.5.0`, and take the pin out at the next check.

Behaviour changes are what the tests are for. The CI Docker job builds exactly what a deploy builds, and the test job runs against the versions in `go.sum`. Refresh those every check (section 3) so the tests see what production runs.

## 3. Things that age and how to check them

| What | Where | How to check |
|---|---|---|
| Go modules in the repository | `go.mod`, `go.sum` | `go get -u ./... && go mod tidy && go test ./...`, then commit both files. Deploys update on their own; this keeps local builds and CI tests on the same versions |
| Go version floor | `go` line in `go.mod` | `go mod tidy` raises it when a module needs a newer Go. Never add a `toolchain` line; the base image already brings current Go |
| Base images | `Docker/Dockerfile` | `golang:alpine` and `alpine:latest` track the newest releases. Nothing to do unless a build breaks |
| GitHub Actions | `.github/workflows/checks.yml` | Compare `actions/checkout` and `actions/setup-go` with their Releases pages and move to the newest major tag |
| Palettes | top of `static/app.css` | Each palette is one block of color variables per mode. When a new color variable is added, give it a value in all four blocks (verdigris and standard, light and dark) or one palette falls back to the other's color. Keep text colors at 4.5:1 contrast or better on every background they sit on |
| Default User-Agent | `internal/fetch/user_agent.go` | Computed from the date on Chrome's four-week schedule. If Chrome changes its cadence, update `chromeBase`, `chromeBaseVersion` and `chromeCycle` |
| Destination APIs | `internal/destinations/send_*.go` | Send test to one destination of each type you use. Breaking API changes show up there first, and each service's code is in its own file |
| Discord, Slack, Telegram limits | the `*Limit` constants at the top of each `send_*.go` | Title 256, embed description 4096, Telegram 4096, Slack section 3000. Check the services' docs if posts start getting refused |
| Digest length limits | the `*DigestMax` constants in each `send_*.go` | Size of one digest message: bytes for Matrix and ntfy, characters for the rest (the last column of `services` in `send_article.go`). Lower one if a service starts refusing long digests |
| Tracking parameter list | `trackingParam` in `internal/articles/entry_identity.go` | If a feed's links carry a new click-tracking parameter that changes every download, add it here |
| Feed parser | `internal/feedparse` | Written to match Python feedparser's ids and dates, so the switch from Python reposted nothing. `internal/articles/testdata` holds real-world feeds with feedparser's output. Add a feed there when one parses wrong. Broken markup is repaired in `markup_repair.go`, only after a normal parse broke off |
| Password hashing cost | `internal/users/password_attempt.go`, `password_hash.go` | `MaxParallelSignIns` times 32 MB is the most memory sign-ins can take. If the scrypt cost goes up, that product goes up with it |
| Page speed | `internal/web/response_compress.go`, `static_files.go`, `session_cookie.go` | In the browser's dev tools, Network tab, reload the Feeds page. The page and `/api/status` should say `gzip`, CSS and JS should come from cache with no `Set-Cookie`, and `/api/status` should repeat about every 10 seconds while nothing is queued. `internal/web/web_test.go` checks the headers |
| Python-release fixture | `internal/migrate/testdata/python_release` | A data folder written by the last Python release, with the script that made it. Keep it. When a release changes the data format, add a new fixture next to it rather than replacing it, so every upgrade path stays tested |

## 4. Run the checks locally

1. `go vet ./...`
2. `go test -race ./...`
3. `gofmt -l .` should print nothing. `gofmt -w .` fixes it.
4. `for f in static/js/*.js; do node --check "$f"; done`, if you have Node installed.
5. `docker build --pull --no-cache -f Docker/Dockerfile -t hotofftheprss:test .`, if you have Docker.

GitHub Actions runs the same checks, plus a Docker build and health check, on every push to main and every pull request.

## 4.5. Where to make a change

The code follows one rule: one feature per file, named for what it does, so a feature can be audited by reading one file.

- A new destination service: an entry in `internal/destinations/destination_types.go`, a new `send_<service>.go` with the sender, the text sender, the digest sender, a digest line function and a digest budget, and one line in `services` in `send_article.go`, which also says how template values and links are escaped and whether the budget counts characters or bytes.
- A new data format: bump `DBSchemaVersion` in `internal/storage/db_schema.go` or `Version` in `internal/config/config_types.go`, add the step to `internal/migrate/run_migrations.go`, and add a test that starts from the old format.
- A new step in a feed check: a new file in `internal/scheduler` and a call in `check_feed.go`, which is the only file that knows the order.
- A new page: a `routes_<area>.go` in `internal/web`, its routes added in `routes.go`, its template in `templates`. Anything that reads or writes data goes in `internal/feeds`, `internal/users` or `internal/state`, never in the route.
- Dashboard behaviour: a file in `static/js`, added to the script list in `templates/base.html` and started from `page_start.js` (or `dashboard.js` for dashboard features).
- Constants live in the one file that uses them. If two files need one, it moves to the file that owns that feature and the other imports it.

## 5. Data upkeep

Nothing needs pruning by hand. The scheduler trims the seen-article memory, the delivery log (500 entries) and old login throttles on its own.

- `*.bak` files pile up in the data folder after the switch from Python and after restores. Once things have run fine for a few weeks, delete the older ones.
- To look inside the state database: `sqlite3 /data/compose/hotofftheprss/prss_state.db "SELECT COUNT(*) FROM sent;"` from the host (the image has no sqlite3). Do this with the container stopped if you plan to change anything.

## 6. When something breaks

| Symptom | Likely cause |
|---|---|
| "Scheduler is not running" | Check the log for a crash or a panic. The scheduler runs inside the same process as the web UI, so the health check fails and Docker restarts the container |
| "Another scheduler is already using this data directory" | A second copy (another container, a systemd service) points at the same folder. Stop one |
| Pages take seconds to load | Look for `[web]` lines in the log: each request shows how long it took. Long times there mean the app is slow; short times there but a slow browser mean something in between (proxy, network) |
| "Accounts file unreadable" page | `user.json` is damaged. Restore the newest `user.json.*.bak` |
| Feeds can not be saved, red banner about `config.json` | `config.json` is damaged. Restore a backup from the Backup page or the newest `config.json.*.bak` |
| Permission denied errors after an update | `PUID`/`PGID` do not match the data folder's owner and the container could not change it. Fix the owner on the host, or set `PUID=0` |
| A feed posts the same story again | Look at the story's links in the raw feed for a parameter that changes each time and add it to `trackingParam` in `internal/articles/entry_identity.go`. Then open an issue with the feed address |
| A feed stopped posting, log mentions its keyword filters | A regular expression filter uses lookahead, lookbehind or backreferences, which Go does not support. Rewrite it on the feed's edit page |
| Deliveries say "Redirected" | The destination's address moved, usually from http:// to https://. Enter the new one on the feed's edit page. The waiting articles go out at the next check |
| Someone lost their authenticator | The Owner (or a Super Admin, for Admins) uses Remove 2FA in Settings, People. For the Owner: `docker exec -it hotofftheprss prss reset-2fa OWNERNAME` |
| A digest never arrives | Check the Digests page: "waiting" counts what is queued and Next shows when it goes. A failing destination keeps its articles queued until the next digest time and raises an alert |
| Container restarts in a loop, log says it takes over data from the last Python release only | The data folder is from an older Python version. `Docker/README.md` has the steps to bring it up to date |
