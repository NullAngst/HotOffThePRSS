# Changing an account's role. Only Admin and Super Admin can be assigned;
# there is exactly one Owner.

from prss.users.user_store import edit_users
from prss.users.user_action_error import UserActionError

ASSIGNABLE_ROLES = ("admin", "super_admin")


def set_role(user_id, role):
    if role not in ASSIGNABLE_ROLES:
        raise UserActionError("Unknown role.")
    with edit_users() as users:
        for u in users:
            if u["id"] == user_id and u["role"] != "owner":
                u["role"] = role
                return
    raise UserActionError("That user no longer exists.")
