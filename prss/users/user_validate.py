# Rules for usernames and passwords.

MIN_PASSWORD_LEN = 8
MAX_PASSWORD_LEN = 256
MAX_USERNAME_LEN = 64


def password_problem(pw):
    if not pw or len(pw) < MIN_PASSWORD_LEN:
        return f"Passwords need at least {MIN_PASSWORD_LEN} characters."
    if len(pw) > MAX_PASSWORD_LEN:
        return f"Passwords can be at most {MAX_PASSWORD_LEN} characters."
    return None


def username_problem(name, users, exclude_id=None):
    if not name:
        return "Enter a username."
    if len(name) > MAX_USERNAME_LEN:
        return f"Usernames can be at most {MAX_USERNAME_LEN} characters."
    if any(u["username"].casefold() == name.casefold() and u["id"] != exclude_id for u in users):
        return "That username is taken."
    return None


def new_password_problem(new, confirm, current=None):
    """Checks shared by every form that sets a password."""
    err = password_problem(new)
    if not err and new != confirm:
        err = "The passwords do not match."
    if not err and current is not None and new == current:
        err = "Choose a password different from the current one."
    return err
