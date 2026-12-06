# The outcome of one delivery.

from typing import NamedTuple


class Result(NamedTuple):
    """permanent: the service refused this content, so retrying the same
    message can never work and the article counts as handled.
    uncertain: the request went out but no answer came back, so the post may
    have gone through."""
    ok: bool
    message: str
    permanent: bool = False
    uncertain: bool = False
