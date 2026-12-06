# Settings, Two-factor sign-in: set up, turn off, new recovery codes.
#
# While setting up, the new secret waits in the signed session cookie, which
# only this browser holds and which the person is shown in the QR code
# anyway. It only becomes active once a code from it has been entered.

from flask import g, request, session, render_template, redirect, url_for, flash

from prss.users.totp_codes import new_secret, provisioning_uri
from prss.users.two_factor_setup import enable_two_factor, disable_two_factor, regenerate_recovery_codes
from prss.users.user_action_error import UserActionError
from prss.web.qr_code import qr_data_uri

SETUP_KEY = "totp_setup"


def _secret_display(secret):
    return " ".join(secret[i:i + 4] for i in range(0, len(secret), 4))


def two_factor_page():
    if g.user.get("totp_secret"):
        session.pop(SETUP_KEY, None)
        return render_template("two_factor.html", enabled=True, codes_left=len(g.user.get("recovery_codes", [])))
    if not session.get(SETUP_KEY):
        session[SETUP_KEY] = new_secret()
    secret = session[SETUP_KEY]
    return render_template("two_factor.html", enabled=False, secret=_secret_display(secret),
                           qr=qr_data_uri(provisioning_uri(g.user["username"], secret)))


def enable():
    secret = session.get(SETUP_KEY)
    if not secret:
        return redirect(url_for("two_factor_page"))
    try:
        codes, epoch = enable_two_factor(g.user["id"], secret, request.form.get("password"),
                                         request.form.get("code"))
    except UserActionError as e:
        flash(str(e), "error")
        return redirect(url_for("two_factor_page"))
    session.pop(SETUP_KEY, None)
    session["epoch"], session["mfa"] = epoch, True
    return render_template("two_factor_codes.html", codes=codes, first=True)


def disable():
    try:
        session["epoch"] = disable_two_factor(g.user["id"], request.form.get("password"),
                                              request.form.get("code"), request.remote_addr)
    except UserActionError as e:
        flash(str(e), "error")
        return redirect(url_for("two_factor_page"))
    session["mfa"] = False
    flash("Two-factor sign-in is off. Your other devices have been signed out.", "success")
    return redirect(url_for("settings"))


def new_recovery_codes():
    try:
        codes = regenerate_recovery_codes(g.user["id"], request.form.get("password"),
                                          request.form.get("code"), request.remote_addr)
    except UserActionError as e:
        flash(str(e), "error")
        return redirect(url_for("two_factor_page"))
    return render_template("two_factor_codes.html", codes=codes, first=False)


def register(app):
    app.add_url_rule("/settings/two-factor", "two_factor_page", two_factor_page)
    app.add_url_rule("/settings/two-factor/enable", "two_factor_enable", enable, methods=["POST"])
    app.add_url_rule("/settings/two-factor/disable", "two_factor_disable", disable, methods=["POST"])
    app.add_url_rule("/settings/two-factor/recovery-codes", "two_factor_recovery_codes", new_recovery_codes,
                     methods=["POST"])
