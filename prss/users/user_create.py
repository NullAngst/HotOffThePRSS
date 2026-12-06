# Creating accounts: the Owner at first-time setup, and people added later.

import uuid

from werkzeug.security import generate_password_hash

from prss.users.user_store import edit_users
from prss.users.user_validate import username_problem
from prss.users.user_action_error import UserActionError


def _new_user(username, password, role):
    return {"id": str(uuid.uuid4()), "username": username,
            "password": generate_password_hash(password), "role": role, "session_epoch": 0}


def create_owner(username, password):
    """Returns False if someone else finished setup first."""
    with edit_users() as users:
        if users:
            return False
        users.append(_new_user(username, password, "owner"))
    return True


def create_user(username, password, role):
    with edit_users() as users:
        err = username_problem(username, users)
        if err:
            raise UserActionError(err)
        users.append(_new_user(username, password, role))
