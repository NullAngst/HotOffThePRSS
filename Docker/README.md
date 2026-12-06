# Running Hot Off The PRSS in Docker

This folder builds and runs Hot Off The PRSS as one container: the web UI and the scheduler side by side, with all data on one volume. It is for anyone hosting it with Docker Compose or Portainer.

| File | What it is |
|---|---|
| `Dockerfile` | Builds the image from the code in this repository |
| `docker_entrypoint.sh` | Upgrades the data folder, then starts the scheduler and the web UI |
| `docker-compose.yml` | Builds the image from the repository and runs it. Use this one unless you have a reason not to |
| `docker-compose.prebuilt.yml` | Runs an image you built on the host yourself, for Portainer's Web editor |
| `requirements.txt` | Python packages. Lower bounds only; every build installs the newest |

Nothing comes from a registry except the `python:3-slim` base image. The app image is always built on your own server from this code.

## Prerequisites

- Docker with the Compose plugin, or Portainer 2.x on top of Docker.
- A folder on the host for the data. I use `/data/compose/hotofftheprss`, since that is where my other stacks keep theirs.
- Port 5000 free on the host, or another port of your choice.
- Your user and group id. Run `id -u` and `id -g` on the host. The default 1000 is the first user on most Linux installs.

Both compose files read these settings from environment variables, so you never need to edit them. The defaults match every earlier version of the compose file, so an existing stack keeps its data and port without setting anything.

| Variable | Default | What it sets |
|---|---|---|
| `PRSS_DATA_PATH` | `/data/compose/hotofftheprss` | Host folder holding config.json, user.json, secret.key and prss_state.db |
| `PRSS_PORT` | `5000` | Host port for the dashboard |
| `PUID` / `PGID` | `1000` | User and group the app runs as. `0` keeps it as root |
| `PRSS_SECURE_COOKIES` | `0` | `1` when the dashboard is served over HTTPS |
| `PRSS_TRUST_PROXY` | `0` | `1` only behind your own reverse proxy |

The other settings in the main README's Configuration table can be added to the `environment:` list the same way.

## Portainer, built from the repository

This is the one I use. Portainer clones the repository and builds the image on your server, and updating is one button.

1. In Portainer open Stacks, then Add stack.
2. Name it `hotofftheprss`.
3. Build method: Repository.
4. Repository URL: `https://github.com/NullAngst/HotOffThePRSS.git`
5. Repository reference: `refs/heads/main`
6. Compose path: `Docker/docker-compose.yml`
7. Under Environment variables, add any of the variables above that differ from the defaults, for example `PRSS_DATA_PATH` = `/srv/prss`. Leave the section empty if the defaults suit you.
8. Deploy the stack. The first build takes a few minutes.
9. Open `http://<server>:5000` and create the Owner account.

Updating: open the stack, choose Pull and redeploy, and tick Re-pull image so the base image is refreshed too.

## Portainer with an image built on the host

For a Web editor stack, or a Portainer that can not reach GitHub. You build the image on the Docker host from a clone, and Portainer only runs it.

1. On the Docker host, clone the repository somewhere it can stay: `sudo git clone https://github.com/NullAngst/HotOffThePRSS.git /opt/hotofftheprss`, or whichever folder you prefer.
2. Build the image: `cd /opt/hotofftheprss && sudo docker build --pull --no-cache -f Docker/Dockerfile -t hotofftheprss:latest .`
3. In Portainer open Stacks, Add stack, Build method: Web editor.
4. Paste the contents of `Docker/docker-compose.prebuilt.yml`. Add any variables that differ from the defaults under Environment variables.
5. Deploy the stack.
6. Open `http://<server>:5000` and create the Owner account.

Updating: run `cd /opt/hotofftheprss && sudo git pull` and the build command from step 2 again, then open the stack in Portainer and choose Update the stack. The new image is picked up because the tag is the same.

## Docker Compose without Portainer

1. `git clone https://github.com/NullAngst/HotOffThePRSS.git`
2. If any default above does not suit you, create `HotOffThePRSS/Docker/.env` in nano, or whichever editor you prefer, with lines like `PRSS_DATA_PATH=/srv/prss` and `PUID=1001`.
3. `cd HotOffThePRSS/Docker && docker compose up -d --build`
4. Open `http://<server>:5000` and create the Owner account.

Updating: `cd HotOffThePRSS && git pull && cd Docker && docker compose up -d --build`

Now the dashboard is up, the scheduler is checking feeds in the background, and the container reports healthy only while both are running.

## Upgrading from an earlier version

Short version: stop the container, pull the new code, start it again. The data folder is upgraded on start, by itself, before anything else runs. There is nothing to convert by hand, and this holds for every earlier version back to the single-user, Discord-only releases.

DO NOT change `PRSS_DATA_PATH` (or the volume line, if you edited it) while upgrading. The volume is where your feeds, accounts and seen-article memory live. Point the new stack at a different folder and it starts empty, and when you add your feeds again every destination is seeded from scratch.

1. Back up. Either download `config.json` (and, as the Owner, `user.json`) from the Backup page, or copy the whole data folder: `sudo cp -a /data/compose/hotofftheprss /data/compose/hotofftheprss.backup`
2. Update the stack the same way you deployed it:
   - Portainer, Repository: open the stack, Pull and redeploy, tick Re-pull image.
   - Portainer, image built on the host: `git pull`, rebuild the image (step 2 of that section), then Update the stack.
   - Compose: `git pull && cd Docker && docker compose up -d --build`
   - Compose, with your own edits to `docker-compose.yml` from an earlier version: `git pull` stops with a conflict. Note your data path, port and ids, run `git checkout -- Docker/docker-compose.yml`, put those values in `Docker/.env` as `PRSS_DATA_PATH=...` and so on, then pull and start as above.
3. Watch the log while it starts: `docker logs -f hotofftheprss`, or Logs on the container in Portainer. Lines starting with `[migrate]` say what was upgraded. No `[migrate]` lines means the data was already current.
4. Open the dashboard. The masthead should say Scheduler running, and `docker ps` should show the container as healthy within a minute or two.

What the start-up upgrade does, depending on how old the data is:

- `config.json` gets the current format. Old `webhook_url` and `webhook_urls` fields become `webhooks`, every destination gets a service type, and missing or duplicate feed ids are fixed. The original is kept as `config.json.pre-v4.bak`.
- `user.json` from the single-user era gets ids and roles, and the first account becomes the Owner. The original is kept as `user.json.pre-v2.bak`.
- `sent_articles.yaml` and `feed_state.json` from the versions before SQLite are imported into `prss_state.db` and renamed to `*.migrated`.
- `prss_state.db` is moved to the current schema (4). Feeds that were running carry on without being seeded again.
- Alerts arrive turned on for every feed, after 24 hours of trouble, with nowhere to send them yet: they are only listed on the Alerts page until you add a destination there. A feed that was already failing counts its problem from the upgrade, so upgrading never sends a burst of alerts.
- Templates, keyword filters and digests stay off. Nothing needs editing.
- Passwords stored with an older hash method are re-hashed the next time each person signs in.

### Upgrading to the restructured code (December 2026)

This release moved the code into the `prss/` folder. The data format did not change at all, so the steps above are all there is to it. A few things worth knowing:

- The Dockerfile copies `prss/` into the image. A stack that builds from the repository picks that up on its own. If you keep a modified copy of the Dockerfile somewhere, update its `COPY` lines to match this one.
- `main_web.py` and `scheduler.py` are still in the same place, so a non-Docker install under systemd keeps working with the same unit files after `git pull` and a restart.
- Rolling back is safe. The previous release reads the data folder exactly as this one leaves it.

### Upgrading to the release with digests, alerts and two-factor sign-in

Also just stop, pull, start. The start-up upgrade moves `config.json` to version 5 (backup `config.json.pre-v5.bak`) and `prss_state.db` to schema 4, and the log shows both. The image needs four new packages (`pyotp`, `qrcode`, `defusedxml`, `tzdata`), which the build installs on its own.

Rolling back from it to the restructured release works: that version starts on the upgraded folder and leaves the newer database as it is. What it can not know about: digests post article by article again, and message templates are dropped the next time a feed is saved there. Two-factor sign-in is ignored by it, so roll back only if you can accept password-only sign-in until you upgrade again.

### Rolling back

1. Stop the stack.
2. Check out the previous code (in Portainer, set the Repository reference to the older commit or tag) and deploy again.
3. Only if the old version complains about its data, restore the backup from step 1 of the upgrade, or rename the `*.migrated` files back and restore the newest `*.pre-v*.bak` files.

An older version started without its old memory seeds every destination again before posting, so a rollback never floods your channels.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Build fails with "pull access denied" for `hotofftheprss` | You deployed `docker-compose.prebuilt.yml` before building the image. Run the build command first |
| Container keeps restarting, log ends in a `[migrate]` error | The data folder could not be upgraded, often a permission problem. Check that `PUID`/`PGID` match the folder's owner, or restore the backup |
| Permission denied errors after an upgrade | `PUID`/`PGID` do not match the data folder's owner and the container could not change it (read-only folder or network share). Fix the owner on the host, or set `PUID=0` |
| Dashboard is empty after an upgrade | The data folder changed. If you had edited the volume line in an older compose file, set `PRSS_DATA_PATH` to that folder |
| "Another scheduler is already using this data directory" | A second container or a systemd service uses the same folder. Stop one |
| Healthy in Portainer but feeds do not post | Open the dashboard and look at Needs attention and the Recent deliveries panel; they say why |
| The Owner is locked out of two-factor sign-in | `docker exec -it hotofftheprss python3 -m prss.users.two_factor_reset_cli OWNERNAME`, then sign in with the password and set it up again |
