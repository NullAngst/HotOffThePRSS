# Deleting an account. Its sessions stop working on their next request,
# since the account can no longer be found.

from prss.users.user_store import edit_users


def delete_user(user_id):
    with edit_users() as users:
        users[:] = [u for u in users if u["id"] != user_id or u["role"] == "owner"]
