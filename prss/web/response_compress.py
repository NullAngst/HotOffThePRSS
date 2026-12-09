# Gzip for pages, JSON and static text files.
#
# The Feeds page is about 5 KB of HTML per feed, so a few hundred feeds is
# a megabyte per load, and /api/status is polled every few seconds. Both
# compress to well under a tenth of that. Uses the standard library's gzip,
# so the image needs no extra packages.
#
# Proxies in front (Cloudflare, nginx) accept compressed responses, so
# nothing changes there. Downloads (backups, OPML export) are left alone.

import gzip

from flask import request

MIN_BYTES = 1024
LEVEL = 6
TYPES = {"text/html", "text/css", "text/javascript", "application/javascript",
         "application/json", "image/svg+xml"}


def _wants_gzip():
    return request.accept_encodings.quality("gzip") > 0


def compress_response(resp):
    resp.vary.add("Accept-Encoding")
    if (request.method == "HEAD" or resp.status_code != 200 or "Content-Encoding" in resp.headers
            or resp.mimetype not in TYPES or not _wants_gzip()):
        return resp
    if resp.direct_passthrough:
        if request.endpoint != "static":
            return resp
        resp.direct_passthrough = False          # read the file so it can be compressed
    elif resp.is_streamed:
        return resp
    data = resp.get_data()
    if len(data) < MIN_BYTES:
        return resp
    resp.set_data(gzip.compress(data, compresslevel=LEVEL, mtime=0))
    resp.headers["Content-Encoding"] = "gzip"
    # The compressed bytes differ from the file, so the validator becomes
    # weak. If-None-Match still matches it, so revalidation keeps giving 304.
    etag, _weak = resp.get_etag()
    if etag:
        resp.set_etag(etag, weak=True)
    return resp


def register(app):
    app.after_request(compress_response)
