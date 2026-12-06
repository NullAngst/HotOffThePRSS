# The QR code on the 2FA setup page, as an SVG data URI (no image library,
# and allowed by the page's Content-Security-Policy, which permits data:
# images only).

import base64

import qrcode
import qrcode.image.svg


def qr_data_uri(text):
    img = qrcode.make(text, image_factory=qrcode.image.svg.SvgPathImage, box_size=10, border=2)
    return "data:image/svg+xml;base64," + base64.b64encode(img.to_string()).decode("ascii")
