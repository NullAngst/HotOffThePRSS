# Hot Off The PRSS

Hot Off The PRSS is a self-hosted relay that watches RSS and Atom feeds and posts new articles to Discord, Slack, Mattermost, Matrix, Telegram, ntfy, Gotify or any webhook, managed from a web dashboard.

![Dark mode preview](https://raw.githubusercontent.com/NullAngst/HotOffThePRSS/refs/heads/main/dark.png?raw=true)
![Light mode preview](https://raw.githubusercontent.com/NullAngst/HotOffThePRSS/refs/heads/main/light.png?raw=true)

## Features

- **Web dashboard** with live status, search, filters, drag-to-reorder (saved on the server), and two palettes, verdigris and a plain standard one, each in light and dark. Pick them in Settings, Appearance; the choice is saved per browser and follows the system's light or dark setting unless you set one.
- **Any mix of destinations.** One feed can post to any number of destinations, and one destination can receive any number of feeds. See [Destinations](#destinations).
- **Several sources per feed.** One feed can pull from several addresses (four sections of the same forum, say) with one set of cookies, schedule and destinations. An article that shows up in more than one source is posted once.
- **Feeds behind a login.** A feed can be fetched with cookies from a signed-in browser (a XenForo forum, for example) and a custom User-Agent.
- **Edit all.** Change the check interval, or pause and resume, for many feeds at once.
- **No backlog floods.** When a feed is first paired with a destination, everything already in the feed is marked as seen. Only articles that show up after that are posted.
- **No double posts.** See [How duplicates are prevented](#how-duplicates-are-prevented).
- **Digests.** Collect a busy feed's new articles and send them as one list of headlines every few hours or once a day, at a time you pick. A long digest is split into as many messages as the service needs.
- **Alerts.** When a feed keeps failing, or its posts keep getting refused, for longer than its alert time (24 hours unless you change it), one alert goes to the channel you choose and is listed on the Alerts page. A second notice follows once it works again.
- **Keyword filters.** Only send articles matching some words, never send ones matching others, per feed. Regular expressions work too.
- **Message templates.** Optional, per destination: `{title}`, `{link}`, `{summary}`, `{feed}`, `{published}`. On Discord a template can ping a role.
- **OPML import and export**, the format every feed reader uses to move subscriptions.
- **Two-factor sign-in** with any authenticator app (Aegis, Google Authenticator, 2FAS), with recovery codes. Optional, per account.
- **Recent deliveries log** showing what was posted where, and what failed and why.
- **Feed health.** Errors, timeouts, non-feed responses and permanent redirects are shown per feed, with a one-click switch to a moved feed's new address.
- **Preview and test tools.** Preview a feed before saving it, and send a test message to any destination from the form.
- **Roles.** Owner, Super Admin and Admin. Passwords are salted and hashed.
- **Backup and restore** of feeds and users as JSON.
- **One small binary.** Written in Go: web UI, scheduler and every page and script are a single static executable, about 14 MB, with no runtime to install.
- **Drop-in upgrade** from the last Python release. Same data folder, same files, nothing reposted.

## How it works

One program, `prss`, runs both halves:

- The web UI, Go's own HTTP server. Templates, CSS and JavaScript are built into the binary.
- The scheduler, which checks due feeds (several in parallel), posts new articles, and records results. Only one scheduler runs per data folder; a second one waits until the first stops.

`prss serve` starts both. The other commands are `prss check` (prepare the data folder and say whether it can be used, then exit), `prss reset-2fa USERNAME` and `prss healthcheck`.

The code is one feature per file, grouped by what it touches:

| Folder | What is in it |
|---|---|
| `cmd/prss` | The `prss` command: starts the web UI and scheduler, handles shutdown |
| `internal/storage` | Data folder paths, atomic writes, locks, the SQLite connection and schema |
| `internal/migrate` | Checking and taking over a data folder from the last Python release |
| `internal/config` | Reading, writing and normalizing `config.json`, digests, filters and feed cookies |
| `internal/users` | Accounts: sign-in, password hashes, roles, two-factor, restore |
| `internal/state` | What the state database remembers: seen articles, feed health, delivery log, sign-in throttle |
| `internal/feeds` | Changes to feeds that the web UI asks for: add, edit, delete, pause, reorder, restore, OPML |
| `internal/fetch` | Downloading feeds |
| `internal/feedparse` | Parsing RSS, Atom and RDF, written to give the same article ids and dates as Python's feedparser, so nothing is reposted after the switch |
| `internal/articles` | Turning feed entries into articles, the keys they are remembered by, and keyword filters |
| `internal/destinations` | One file per service (`send_discord.go`, `send_slack.go`, ...) plus validation and identity |
| `internal/scheduler` | The scheduler loop. `check_feed.go` owns the order of one check; each step is its own file |
| `internal/web` | Request checks and one `routes_*.go` file per page group. Routes never touch files or the database directly |
| `templates`, `static` | Pages and the dashboard's scripts, one feature per file. `static/js/page_start.js` starts them in order |

They share a data folder:

| File | Contents |
|---|---|
| `config.json` | Feeds, destinations, intervals, feed order |
| `user.json` | Accounts with hashed passwords |
| `secret.key` | Session signing key |
| `prss_state.db` | SQLite: seen-article memory, feed health, delivery log, scheduler heartbeat |

The data folder is the folder `prss` is started from (`WorkingDirectory` under systemd). Set `PRSS_DATA_DIR` to put it somewhere else (Docker uses `/data`).

## Running with Docker

Everything for Docker and Portainer is in the `Docker` folder, with step-by-step instructions in [Docker/README.md](Docker/README.md): a Portainer stack built from this repository, a Portainer Web editor stack with an image built on the host, plain Docker Compose, and moving an existing install over from the Python version.

The quickest start, with Docker Compose:

1. Clone the repository: `git clone https://github.com/NullAngst/HotOffThePRSS.git`
2. Start it: `cd HotOffThePRSS/Docker && docker compose up -d --build`
3. Open `http://<server>:5000` and create the Owner account.

The data lands in `/data/compose/hotofftheprss` and the app runs as user 1000. To change either, see the variables in Docker/README.md.

The container starts as root only long enough to hand the data folder to `PUID:PGID`, then the binary drops to that user itself. Every build pulls the newest Go and Alpine images and updates every Go module to its newest release before compiling, since the compose file turns the build cache off. Builds take a minute or two. In exchange nothing quietly goes out of date, and if an update ever breaks the build the deploy fails and the running container is left alone.

Now the dashboard is up, the scheduler is checking feeds in the background, and the container reports healthy only while both are running.

## Running without Docker

Prerequisites:

- Go, current release. Your distro's package works if it is recent; otherwise get it from go.dev.
- A C compiler (`gcc`), since SQLite is compiled in. I use openSUSE, so in my case that is `sudo zypper install go gcc`. On Debian or Ubuntu it is `golang gcc`, on Fedora `golang gcc`, or whichever your package manager calls them.
- A user to run it as. The examples use `your_user`.

Steps:

1. Clone the repository and `cd` into it.
2. Update the dependencies to their newest releases: `go get -u ./... && go mod tidy` (the Docker build does the same thing). Optional, since the repository's versions build fine.
3. Build it: `go build -trimpath -o prss ./cmd/prss`
4. Start it: `./prss serve`. It listens on port 5000 on every address and keeps its data in the current folder.

To run it under systemd, create `/etc/systemd/system/hotofftheprss.service`:

```ini
[Unit]
Description=Hot Off The PRSS
After=network-online.target
Wants=network-online.target

[Service]
User=your_user
WorkingDirectory=/home/your_user/HotOffThePRSS
ExecStart=/home/your_user/HotOffThePRSS/prss serve
Restart=always
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

Then run `sudo systemctl daemon-reload && sudo systemctl enable --now hotofftheprss`.

To update: `git checkout -- go.mod go.sum` (undoes step 2 so the pull applies cleanly), `git pull`, repeat steps 2 and 3, then `sudo systemctl restart hotofftheprss`.

DO NOT run two copies against the same data folder, for example the Docker container and a systemd service pointed at one directory. The second scheduler only waits, so nothing double posts, but nothing extra gets done either.

## Moving over from the Python version

The Go version reads and writes exactly the files the last Python release left behind: `config.json` version 5, `user.json` with its password hashes, `secret.key` and `prss_state.db` schema 4. Point it at the same data folder and it carries on where Python stopped. Feeds, destinations, accounts, two-factor, seen-article memory, queued digests, alerts and the delivery log all stay. Nothing is re-seeded and nothing is posted twice.

Only installs on the last Python release can move straight over. That is commit `ab2a958`, the one with digests, alerts, filters, templates, OPML and two-factor sign-in. An older data folder is refused on start with a message saying so, and nothing in it is touched. To bring one up to date, run the Python version at commit `ab2a958` once, let it start and upgrade the folder, stop it, then switch.

Docker and Portainer steps are in [Docker/README.md](Docker/README.md#moving-an-existing-install-over-from-the-python-version). Without Docker:

1. Stop and disable both Python services: `sudo systemctl disable --now hotofftheprss-web hotofftheprss-scheduler`.
2. Back up the data folder. `cp -a` of the whole folder is enough.
3. `git pull`, then build as in steps 2 and 3 above.
4. Create the single `hotofftheprss.service` above with the same `WorkingDirectory` as the old units, and start it. The old venv can go.

What changes on the switch:

- Everyone is signed out once, since the session cookie format changed. Passwords and two-factor work as before.
- A keyword filter written as a regular expression that uses lookahead, lookbehind or backreferences (`(?=`, `(?<!`, `\1`) does not work in Go. The log lists every such rule on start, and it is skipped until you rewrite it on the feed's edit page, which will not save it as is. Plain words and ordinary regular expressions are unaffected.
- `config.json` and `user.json` are only rewritten if they need tidying, and the original is kept as `*.pre-go.bak` when they are.

Rolling back works: stop the Go version and start the Python one at commit `ab2a958` on the same folder. The files stay in the format it expects.

## Using it

**Add a feed.** Enter the feed address and choose Preview to confirm it loads. Name is optional. Add one or more destinations, pick the service for each, and use Send test to confirm it works. Choose how often to check.

**Several sources.** In a feed's Source section, choose Add another source for each extra address. Every source uses the feed's name, cookies, User-Agent, schedule and destinations. When a source is added to a feed that is already running, its existing articles are marked as seen, not posted. One failing source does not stop the others from posting.

**Edit all.** The Edit all button on the dashboard changes the check interval, the active state, or both, for any set of feeds. Pick feeds by their current interval (hold Shift to add another interval group), filter by name, or select all.

**Status.**

| Status | Meaning |
|---|---|
| Healthy | Last check succeeded |
| Moved | The feed permanently redirects (301 or 308) to a new address. Open the row to switch to it |
| Error text | The last check failed; the text says why |
| Waiting for first check | Added but not checked yet |
| Paused | Skipped until resumed |

A red delivery message means the destination refused the post or could not be reached. A 401, 403 or 404 usually means a deleted webhook, a revoked token or a bot that lost access. Those articles stay queued and go out once the destination is fixed. "Redirected" means the address has moved, usually from http:// to https://, and a post does not survive that kind of redirect. Those stay queued too; enter the new address. "Refused the post" means the service turned down that article itself, so it is not tried again.

If Check now or Send test report that a request was redirected or blocked before it reached the app, something in front of it (Cloudflare Access, Authelia, Authentik, a firewall) intercepted it. Check now then falls back to a normal page submit, which follows the redirect.

**Check now** queues an immediate check. The dashboard updates when it finishes.

**Order.** Drag the handle on the left of a row, or focus it and use the arrow keys. The order is saved for everyone and included in backups.

## How duplicates are prevented

Why would an article post twice? Usually because the feed changed it slightly, or because the app could not tell whether a post went through. Here is what covers each case:

- **Changing ids.** Some feeds put a fresh tracking parameter (`utm_source=...`) in every link, or a new guid on every download. Each article is also remembered by its title plus publish date, and, for entries without a guid, its title plus link with tracking parameters, `www.` and the scheme stripped. A changed id alone no longer makes an article look new.
- **Posts that time out.** If a destination accepts a post but the answer never arrives, the article is not retried, since retrying would post it a second time. The delivery log says so. Matrix is the exception: it is retried with the same transaction id, which the homeserver drops if it already has it.
- **Crashes and database errors.** An article is recorded as sent before the request goes out. A clean failure removes the record so the next check retries it, and that check downloads the feed in full, since a feed that did not change would otherwise not be read again. A crash, a full disk or a locked database after the post can only lose that one post, never repeat it on every check.
- **Two feeds, one destination.** Feeds that share a destination take turns, so a shared article is posted once.
- **Two schedulers.** Only one scheduler runs per data folder.
- **Long pauses.** Memory of an article is dropped 30 days after the feed last showed it. A source that has not been read for about four weeks (paused, or failing) has its articles marked as seen again instead of posted, and every source is downloaded in full at least every 6 hours so a feed that only answers "not modified" keeps its memory fresh.
- **New destinations while a source is down.** A new destination is only set up once every source of the feed loads, so a source that comes back later can not post its backlog to it.

The trade-off: in the rare case of a lost answer, an article can be missed instead of posted twice. I prefer that. A missed post shows in the delivery log; a double post shows in everyone's channel.

## Destinations

| Service | What it needs | Where to get it |
|---|---|---|
| Discord | Webhook URL | Channel settings, Integrations, Webhooks |
| Slack | Webhook URL | A Slack app with Incoming Webhooks enabled |
| Mattermost | Webhook URL | Integrations, Incoming Webhooks. Rocket.Chat incoming webhooks also work |
| Matrix | Homeserver, room ID (`!id:server`) or alias (`#room:server`), access token | A separate bot account that has joined the room. Messages are sent as notices |
| Telegram | Bot token, chat ID (`-100...` or `@channel`) | @BotFather. The bot must be in the group, or an admin of the channel. Forum topics are not supported |
| ntfy | Topic URL, optional access token | ntfy.sh or your own server |
| Gotify | Server URL, application token | An application created in Gotify |
| Generic webhook | URL | Receives JSON: `feed`, `title`, `link`, `summary`, `published` (ISO 8601), `image` |

Each destination remembers what it has received on its own. If Discord rejects a post's embed (an odd image address, an overlong link), a plainer version is sent instead of dropping the article.

## Digests

Open Digests, then Add digest. A digest is a feed whose new articles are collected and sent together on a schedule, as a list of headlines that each link to the article, newest first.

- Send every few hours or every few days. Optionally at a time of day: "every 1 day at 08:00" sends each morning at 8, and "every 6 hours at 08:00" sends at 02:00, 08:00, 14:00 and 20:00. The time is in the time zone of the browser that saved the digest, and it follows daylight saving changes.
- A digest that does not fit one message is split into numbered parts: about 4000 characters for Discord, 3000 for Slack, 3800 for Telegram, 3000 bytes for ntfy, more for the others. Very long digests send 25 parts at a time and carry on at the next check until they have caught up.
- Send digest now on the Digests page sends what is waiting right away.
- Keyword filters and alerts work the same as for any feed. Message templates do not apply to digests.
- A feed can be switched between instant posting and a digest on its edit page. Anything still waiting is sent at the next check when switching back.

## Alerts

Every feed has alerts on, with an alert time of 24 hours. If checking the feed keeps failing, or the destinations keep refusing its posts, for longer than that, one alert is raised: it is listed on the Alerts page, the navigation shows a count, and it is sent to the alert destinations. Once the feed works again, a recovery notice follows. A problem gets one alert, not one per check.

- Set where alerts go on the Alerts page. Any service works, ideally its own channel. Without a destination, alerts are only listed on the page; nothing fails.
- Change the alert time, or turn alerts off, on each feed's edit page under Alerts. Turning them off suits a feed that goes down often and does not need watching. The Alerts page sets the starting value for new feeds.
- Paused feeds are not checked, so they never raise alerts.

## Keyword filters

On a feed's edit page, under Keyword filters, put one rule per line.

- **Only send articles matching**: when it has rules, an article must match at least one.
- **Never send articles matching**: an article matching any of these is left out.

A word or phrase matches whole words in the title and summary, ignoring case, so `linux` does not match "Linuxbrew". A rule between slashes is a regular expression in Go's syntax (no lookahead, lookbehind or backreferences): `/kernel \d+\.\d+/`. Left-out articles are marked as seen, so editing the rules later never posts them.

## Message templates

Each destination has an optional Message template. Empty means the usual format. With one, the rendered text is sent instead. If it comes out empty for an article (`{summary}` when there is none), that article gets the usual format.

| Placeholder | Becomes |
|---|---|
| `{title}` | The article title |
| `{link}` | The article address |
| `{summary}` | The first 350 characters of the summary |
| `{feed}` | The feed's name |
| `{published}` | Publish time, like `2026-12-05 22:30 UTC` |

On Discord, mentions written in the template work: `<@&123456789> {title} {link}` pings that role. Mentions inside a feed's own content never ping anyone, on any service. Telegram templates are sent as plain text. The generic webhook keeps its usual JSON fields and adds the rendered text as `text`.

## Importing and exporting feeds

Feeds, Import or export. Export saves every feed as OPML. Import reads an OPML file from any feed reader: folders are flattened, feeds already here are skipped, and you pick which existing destinations, check interval and state the new feeds get, or import them as daily digests. Feeds with several sources come back as one feed. OPML never holds destinations, tokens or cookies.

## Two-factor sign-in

Settings, Two-factor sign-in, Set up. Scan the QR code with your authenticator app (or type the key), enter a code and your password, and save the ten recovery codes it shows. From then on, signing in asks for a code after your password.

- Each code works once, even within its 30 seconds. Wrong codes are slowed down per account, so guessing from many addresses does not help.
- Turning it on or off, or changing your password, signs out your other devices.
- Lost your phone? Sign in with a recovery code. Each works once. Make new ones under Two-factor sign-in.
- The Owner can remove anyone's two-factor sign-in from Settings, People. A Super Admin can for Admins. The person is signed out and can set it up again.
- The Owner's own cannot be removed from the app, since nobody ranks above the Owner. If the Owner loses both the phone and the recovery codes, run this on the server: `docker exec -it hotofftheprss prss reset-2fa owner`, with the Owner's username at the end. Without Docker: `./prss reset-2fa owner` from the data folder, as the user the service runs as.

User backups (`user.json`) hold the two-factor secrets. Treat them like the passwords they also hold.

## Feeds that need a login

Some feeds only show everything to signed-in members. Open the feed's Access section and paste the site's cookies.

For a XenForo forum:

1. Sign in with Stay logged in ticked, ideally in a private window.
2. Open the browser's developer tools, then Storage (Firefox) or Application (Chrome), then Cookies, and copy `xf_user`. Adding `xf_session` does no harm.
3. Paste as `xf_user=...; xf_session=...` and choose Preview to confirm the feed loads.
4. To follow several sections, add each section's RSS address as another source on the same feed so they share the cookies.
5. Close the private window without signing out, since signing out invalidates the cookie.

The field also accepts one `name=value` per line, a cookies.txt export, or the JSON exported by browser cookie-editor extensions. Values are sent exactly as pasted.

Notes:

- Cookies are sent only to the feed's own host, never to a site it redirects to. If the feed's address is https://, they are never sent to an http:// one.
- If the site answers with a login page or a 401/403, the feed shows an error saying the cookies may have expired. Paste fresh ones.
- Changing a feed's cookies re-seeds its destinations, so threads that only appear once signed in are marked as seen instead of posted in a burst.
- Some sites tie a session to the browser that created it. If cookies alone do not work, also paste that browser's User-Agent.

## Roles

| Role | Feeds | Users | Backups |
|---|---|---|---|
| Owner | Yes | Everyone | Feeds and users |
| Super Admin | Yes | Admins only | Feeds |
| Admin | Yes | No | No |

The Owner can not be deleted or demoted. Changing or resetting a password, or turning two-factor sign-in on or off, signs that account out everywhere else. Removing someone's two-factor sign-in follows the same rule as other changes to their account: the Owner can for anyone, a Super Admin for Admins. Repeated wrong passwords are slowed down everywhere one is asked for, per address and username and per address alone. At most four passwords are checked at once, since each check takes 32 MB of memory.

If `user.json` becomes unreadable, or holds no usable account, sign-in and first-time setup are both blocked until it is fixed, so nobody can create a new Owner over a damaged file. If `config.json` becomes unreadable, feeds can not be changed until it is fixed or a backup is restored, and the scheduler stops checking without touching any memory.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `PRSS_DATA_DIR` | current folder | Where data files live |
| `PUID` / `PGID` | `1000` | Docker only. User and group the app runs as; `PUID=0` keeps root |
| `PRSS_SECURE_COOKIES` | `0` | Set to `1` when served over HTTPS |
| `PRSS_TRUST_PROXY` | `0` | Set to `1` only behind your own reverse proxy, so client addresses are read correctly |
| `PRSS_WORKERS` | `4` | Feeds checked in parallel |
| `PRSS_MAX_POSTS_PER_CHECK` | `20` | Per destination. Beyond this the oldest new articles are skipped and logged, which guards against a feed that suddenly changes all its article ids |
| `PRSS_USER_AGENT` | current Chrome | Default User-Agent for feed requests. The built-in one follows Chrome's release schedule by date, so it never needs a manual bump. A feed's own setting overrides it |
| `PRSS_TELEGRAM_API` | `https://api.telegram.org` | Only for a self-hosted Telegram Bot API server |
| `PRSS_BIND` | `:5000` | Where the web UI listens, space or comma separated (`127.0.0.1:5000`, say). The default takes IPv6 and IPv4 |
| `PRSS_KEEPALIVE` | `75` | Seconds an idle connection to the web UI stays open. Keep it above your reverse proxy's upstream keepalive (nginx: 60) |
| `PRSS_ACCESS_LOG` | `1` | `0` stops the one-line-per-request log, which includes how long each request took |
| `PRSS_DATA_PATH` | `/data/compose/hotofftheprss` | Docker Compose only. Host folder mounted as the data folder |
| `PRSS_PORT` | `5000` | Docker Compose only. Host port for the dashboard |

## Notes and limits

- Dated articles older than 24 hours are never posted. Undated articles are posted when they first appear after a feed is set up.
- A feed download is cut off after 20 seconds or 15 MB, whichever comes first.
- Config backups contain full webhook addresses, tokens and feed cookies. Treat them like passwords.
- The login throttle keys on client address. Behind a reverse proxy without `PRSS_TRUST_PROXY=1`, every client shares one address.
- Pages, CSS, JS and status updates are gzip-compressed by the app itself. Proxies in front (Cloudflare, nginx) accept that as is; nothing needs changing there.
- Anyone with an account can make the server fetch any address through Preview, Send test or a feed. Only give accounts to people you trust with that.

Developers: `go test ./...` runs the test suite. It spins up a local feed and destination and checks the duplicate cases above, compares the feed parser against Python feedparser's output on a set of real-world feeds, and takes over a data folder written by the last Python release (`internal/migrate/testdata/python_release`) to make sure nothing is reposted or lost. See `maintenance.md` for upkeep.
