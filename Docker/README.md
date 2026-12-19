# Running Hot Off The PRSS in Docker

This folder builds and runs Hot Off The PRSS as one container: a single Go binary running the web UI and the scheduler, with all data on one volume. It is for anyone hosting it with Docker Compose or Portainer, whether starting fresh or moving an existing install over from the Python version.

| File | What it is |
|---|---|
| `Dockerfile` | Builds the binary from the code in this repository, then copies it into a bare Alpine image |
| `docker-compose.yml` | Builds the image from the repository and runs it. Use this one unless you have a reason not to |
| `docker-compose.prebuilt.yml` | Runs an image you built on the host yourself, for Portainer's Web editor |

Nothing comes from a registry except the `golang:alpine` and `alpine:latest` base images. The app image is always built on your own server from this code. Every build updates the Go modules to their newest releases, so there are no versions to bump by hand. If an update ever breaks the build, the deploy fails and the container that is already running keeps running.

## Prerequisites

- Docker with the Compose plugin, or Portainer 2.x on top of Docker.
- A folder on the host for the data. I use `/data/compose/hotofftheprss`, since that is where my other stacks keep theirs.
- Port 5000 free on the host, or another port of your choice.
- Your user and group id. Run `id -u` and `id -g` on the host. The default 1000 is the first user on most Linux installs.

Both compose files read these settings from environment variables, so you never need to edit them. The defaults are the same as the Python version's compose file, so an existing stack keeps its data folder and port without setting anything.

| Variable | Default | What it sets |
|---|---|---|
| `PRSS_DATA_PATH` | `/data/compose/hotofftheprss` | Host folder holding config.json, user.json, secret.key and prss_state.db |
| `PRSS_PORT` | `5000` | Host port for the dashboard |
| `PUID` / `PGID` | `1000` | User and group the app runs as. `0` keeps it as root |
| `PRSS_SECURE_COOKIES` | `0` | `1` when the dashboard is served over HTTPS |
| `PRSS_TRUST_PROXY` | `0` | `1` only behind your own reverse proxy |

The other settings in the main README's Configuration table can be added to the `environment:` list the same way.

## New install

### Portainer, built from the repository

This is the one I use. Portainer clones the repository and builds the image on your server, and updating is one button.

1. In Portainer open Stacks, then Add stack.
2. Name it `hotofftheprss`.
3. Build method: Repository.
4. Repository URL: `https://github.com/NullAngst/HotOffThePRSS.git`
5. Repository reference: `refs/heads/main`
6. Compose path: `Docker/docker-compose.yml`
7. Under Environment variables, add any of the variables above that differ from the defaults, for example `PRSS_DATA_PATH` = `/srv/prss`. Leave the section empty if the defaults suit you.
8. Deploy the stack. The first build takes a minute or two, since it compiles SQLite.
9. Open `http://<server>:5000` and create the Owner account.

Updating: open the stack, choose Pull and redeploy, and tick Re-pull image so the base images are refreshed too.

### Portainer with an image built on the host

For a Web editor stack, or a Portainer that can not reach GitHub. You build the image on the Docker host from a clone, and Portainer only runs it.

1. On the Docker host, clone the repository somewhere it can stay: `sudo git clone https://github.com/NullAngst/HotOffThePRSS.git /opt/hotofftheprss`, or whichever folder you prefer.
2. Build the image: `cd /opt/hotofftheprss && sudo docker build --pull --no-cache -f Docker/Dockerfile -t hotofftheprss:latest .`
3. In Portainer open Stacks, Add stack, Build method: Web editor.
4. Paste the contents of `Docker/docker-compose.prebuilt.yml`. Add any variables that differ from the defaults under Environment variables.
5. Deploy the stack.
6. Open `http://<server>:5000` and create the Owner account.

Updating: run `cd /opt/hotofftheprss && sudo git pull` and the build command from step 2 again, then open the stack in Portainer and choose Update the stack. The new image is picked up because the tag is the same.

### Docker Compose without Portainer

1. `git clone https://github.com/NullAngst/HotOffThePRSS.git`
2. If any default above does not suit you, create `HotOffThePRSS/Docker/.env` in nano, or whichever editor you prefer, with lines like `PRSS_DATA_PATH=/srv/prss` and `PUID=1001`.
3. `cd HotOffThePRSS/Docker && docker compose up -d --build`
4. Open `http://<server>:5000` and create the Owner account.

Updating: `cd HotOffThePRSS && git pull && cd Docker && docker compose up -d --build`

Now the dashboard is up, the scheduler is checking feeds in the background, and the container reports healthy only while both are running.

## Moving an existing install over from the Python version

Short version: back up, redeploy the same stack on the same data folder, done. The Go version reads and writes the exact files the last Python release uses, so feeds, destinations, accounts, two-factor, seen-article memory, queued digests, alerts and the delivery log all carry over. Nothing is seeded again and nothing is posted twice.

This works straight away only for installs on the last Python release, commit `ab2a958` (the one with digests, alerts, filters, templates, OPML and two-factor sign-in). Not sure? If your dashboard has an Alerts page and a two-factor option under Settings, you are on it. Older installs are covered in the next section.

DO NOT change `PRSS_DATA_PATH` (or the volume line, if you edited it) while moving over. The volume is where your feeds, accounts and seen-article memory live. Point the new stack at a different folder and it starts empty, and when you add your feeds again every destination is seeded from scratch.

1. Back up. Copy the whole data folder: `sudo cp -a /data/compose/hotofftheprss /data/compose/hotofftheprss.python-backup`. The Backup page's downloads work too, but they leave out the seen-article memory.
2. Update the stack the same way you deployed it:
   - Portainer, Repository: open the stack, Pull and redeploy, tick Re-pull image. Nothing else changes: same repository, same reference, same compose path.
   - Portainer, image built on the host: `git pull`, rebuild the image (step 2 of that section), then Update the stack. If you pasted the old `docker-compose.prebuilt.yml`, it still works as is.
   - Compose: `git pull && cd Docker && docker compose up -d --build`
   - Compose, with your own edits to `docker-compose.yml`: `git pull` stops with a conflict. Note your data path, port and ids, run `git checkout -- Docker/docker-compose.yml`, put those values in `Docker/.env` as `PRSS_DATA_PATH=...` and so on, then pull and start as above.
   - A copy of the old Dockerfile kept elsewhere will not build the new code. Use the one in this folder.
3. Watch the log while it starts: `docker logs -f hotofftheprss`, or Logs on the container in Portainer. Expect `[web] listening on :5000` and `Scheduler started`. Lines starting with `[migrate]` mean a file was tidied (the original is kept as `*.pre-go.bak`) or a keyword filter needs rewriting (below). No `[migrate]` lines is the normal case.
4. Open the dashboard and sign in again. Everyone is signed out once, since the session cookie changed. Passwords and two-factor work as before.
5. Check the masthead says Scheduler running, and that `docker ps` shows the container as healthy within a minute or two.

Now the Go version is running on your existing data, picking up exactly where the Python one stopped.

Things that behave differently:

- Keyword filters written as regular expressions with lookahead, lookbehind or backreferences (`(?=`, `(?<!`, `\1`) are not supported by Go's regular expressions. Each one is named in the log on start and skipped until you rewrite it on the feed's edit page. Plain words and ordinary regular expressions work unchanged. If every "Only send articles matching" rule on a feed is one of these, that feed sends nothing until it is fixed, which is safer than sending everything.
- `PRSS_THREADS` is gone. Go handles each request on its own, so there is no pool to size. Leaving it set does nothing.
- The image no longer has Python or bash in it. `docker exec` commands from the old README need the new forms, for example `docker exec -it hotofftheprss prss reset-2fa OWNERNAME`.

### Installs older than the last Python release

The Go version refuses an older data folder on start, with a log line saying which file is too old, and touches nothing in it. The container exits and Docker keeps restarting it until you fix it. To bring the folder up to date, run the last Python release on it once:

1. Stop the stack.
2. Deploy the Python release on the same data folder. In Portainer, set Repository reference to `ab2a958` (Portainer accepts a commit there) and deploy. With Compose: `git checkout ab2a958 && cd Docker && docker compose up -d --build`.
3. Watch the log until the `[migrate]` lines finish and the dashboard loads. That release upgrades every earlier version, back to the single-user, Discord-only ones.
4. Stop it, set the reference back to `refs/heads/main` (Compose: `git checkout main`), and follow the steps above.

### Rolling back to Python

The Go version leaves the files in the format the Python release expects, so rolling back needs no restore:

1. Stop the stack.
2. Set Repository reference to `ab2a958` (Compose: `git checkout ab2a958`) and deploy again.

Everyone signs in again once, and anything you changed under Go carries over. Restore the backup from step 1 only if something went wrong with the data itself.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Build fails with "pull access denied" for `hotofftheprss` | You deployed `docker-compose.prebuilt.yml` before building the image. Run the build command first |
| Build fails in `go get` or `go build` after an update | A new release of a dependency broke the build. The old container keeps running. Open an issue; until it is fixed, build from the previous commit |
| Container keeps restarting, log says "takes over data from the last Python release only" | The data folder is from an older Python version. See [Installs older than the last Python release](#installs-older-than-the-last-python-release) |
| Container keeps restarting with a permission error | `PUID`/`PGID` do not match the data folder's owner and the container could not change it (read-only folder or network share). Fix the owner on the host, or set `PUID=0` |
| Dashboard is empty after the switch | The data folder changed. If you had edited the volume line in an older compose file, set `PRSS_DATA_PATH` to that folder |
| "Another scheduler is already using this data directory" | A second container, or a Python install under systemd, uses the same folder. Stop one |
| Healthy in Portainer but feeds do not post | Open the dashboard and look at Needs attention and the Recent deliveries panel; they say why |
| A feed stopped posting after the switch | Check the log for a `[migrate]` line about its keyword filters |
| The Owner is locked out of two-factor sign-in | `docker exec -it hotofftheprss prss reset-2fa OWNERNAME`, then sign in with the password and set it up again |
