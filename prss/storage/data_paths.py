# Where every data file lives.
#
#   config.json      feeds and their destinations
#   user.json        accounts (hashed passwords)
#   secret.key       Flask session signing key
#   prss_state.db    SQLite: seen-article memory, feed health, delivery log,
#                    scheduler heartbeat, login throttling
#
# PRSS_DATA_DIR picks the folder. Without it the data lives in the project
# folder, the one holding main_web.py, which is where every earlier version
# kept it. That folder is the parent of this package, so installs that never
# set PRSS_DATA_DIR keep finding their files after the code moved into prss/.
#
# Other modules read these as data_paths.CONFIG_FILE and so on at call time,
# never with "from ... import", so set_data_dir() reaches all of them.

import os

PROJECT_DIR = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TEMPLATE_DIR = os.path.join(PROJECT_DIR, "templates")
STATIC_DIR = os.path.join(PROJECT_DIR, "static")

DATA_DIR = CONFIG_FILE = USER_FILE = SECRET_KEY_FILE = DB_FILE = ""
LEGACY_SENT_FILE = LEGACY_STATE_FILE = ""


def set_data_dir(path):
    """Point every data file at `path`. Runs once at import; tests call it
    again to work in a throwaway folder."""
    global DATA_DIR, CONFIG_FILE, USER_FILE, SECRET_KEY_FILE, DB_FILE
    global LEGACY_SENT_FILE, LEGACY_STATE_FILE
    DATA_DIR = os.path.abspath(path)
    CONFIG_FILE = os.path.join(DATA_DIR, "config.json")
    USER_FILE = os.path.join(DATA_DIR, "user.json")
    SECRET_KEY_FILE = os.path.join(DATA_DIR, "secret.key")
    DB_FILE = os.path.join(DATA_DIR, "prss_state.db")
    # Files from the versions before SQLite, imported once by the migration.
    LEGACY_SENT_FILE = os.path.join(DATA_DIR, "sent_articles.yaml")
    LEGACY_STATE_FILE = os.path.join(DATA_DIR, "feed_state.json")


def ensure_data_dir():
    os.makedirs(DATA_DIR, exist_ok=True)


set_data_dir(os.environ.get("PRSS_DATA_DIR") or PROJECT_DIR)
