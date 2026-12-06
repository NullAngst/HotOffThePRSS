# One-time recovery codes for when the phone with the authenticator is lost.
# Only SHA-256 hashes are stored; each code is 50 random bits, so a fast hash
# is enough and checking ten of them stays quick.

import hmac
import base64
import hashlib
import secrets

CODE_COUNT = 10


def _hash(code):
    return hashlib.sha256(code.encode("ascii")).hexdigest()


def _normalize(code):
    return "".join(c for c in str(code or "").lower() if c.isalnum())


def new_codes():
    """Returns (codes to show once, hashes to store)."""
    codes = []
    for _ in range(CODE_COUNT):
        raw = base64.b32encode(secrets.token_bytes(10)).decode("ascii").lower()[:10]
        codes.append(f"{raw[:5]}-{raw[5:]}")
    return codes, [_hash(_normalize(c)) for c in codes]


def looks_like_recovery_code(code):
    return len(_normalize(code)) == 10 and not _normalize(code).isdigit()


def match_code(hashes, code):
    """The stored hash the code matches, or None. Compares against every
    hash so timing does not reveal which one matched."""
    h = _hash(_normalize(code))
    found = None
    for stored in hashes or []:
        if hmac.compare_digest(stored, h):
            found = stored
    return found
