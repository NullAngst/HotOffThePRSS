# Who may do what. Owner > Super Admin > Admin.

ROLE_RANK = {"owner": 3, "super_admin": 2, "admin": 1}
ROLE_NAMES = {"owner": "Owner", "super_admin": "Super Admin", "admin": "Admin"}


def rank(role):
    return ROLE_RANK.get(role, 0)


def can_manage(actor, target):
    """The Owner manages everyone but themselves; Super Admins manage Admins.
    Nobody manages their own account or the Owner here."""
    if not actor or not target or target["id"] == actor["id"] or target["role"] == "owner":
        return False
    if actor["role"] == "owner":
        return True
    return actor["role"] == "super_admin" and target["role"] == "admin"
