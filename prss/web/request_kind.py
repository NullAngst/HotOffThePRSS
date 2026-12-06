# Requests made by the page's own scripts get JSON answers, not redirects.

from flask import request


def wants_json():
    return request.headers.get("X-Requested-With") == "fetch"
