# Server command to turn off two-factor sign-in for one account, for an
# Owner who lost both the phone and the recovery codes. Anyone who can run
# this already controls the server, so it adds no way in.
#
#   docker exec -it hotofftheprss python3 -m prss.users.two_factor_reset_cli USERNAME
#
# The rewritten user.json keeps the owner and group it had, so running this
# as root inside the container does not lock the app out of its own file.

import os
import sys

from prss.storage import data_paths
from prss.migrate.run_migrations import initialize
from prss.users.user_store import load_users
from prss.users.two_factor_setup import remove_two_factor


def main(argv):
    if len(argv) != 2:
        print("Usage: python3 -m prss.users.two_factor_reset_cli USERNAME", file=sys.stderr)
        return 2
    initialize()
    user = next((u for u in load_users(strict=True) if u["username"] == argv[1]), None)
    if user is None:
        print(f"No account named {argv[1]!r}.", file=sys.stderr)
        return 1
    st = os.stat(data_paths.USER_FILE)
    had = remove_two_factor(user["id"])
    try:
        os.chown(data_paths.USER_FILE, st.st_uid, st.st_gid)
    except PermissionError:
        pass
    print(f"Two-factor sign-in removed for {user['username']}; it was {'on' if had else 'already off'}. "
          "The account was signed out everywhere.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
