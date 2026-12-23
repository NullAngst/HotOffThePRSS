package web

import (
	"bytes"
	"encoding/base64"
	"errors"
	"html/template"
	"image/png"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Settings, Two-factor sign-in. While setting up, the new secret waits in
// the signed session cookie, which only this browser holds and which the
// person sees in the QR code anyway. It only becomes active once a code from
// it has been entered.

func secretDisplay(s string) string {
	var parts []string
	for i := 0; i < len(s); i += 4 {
		parts = append(parts, s[i:min(i+4, len(s))])
	}
	return strings.Join(parts, " ")
}

// qrDataURI is the QR code as a PNG data address, which the page's
// Content-Security-Policy allows. Marked safe: it is made here, never from
// input.
func qrDataURI(uri string) template.URL {
	key, err := users.Key(uri)
	if err != nil {
		return ""
	}
	img, err := key.Image(220, 220)
	if err != nil {
		return ""
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return ""
	}
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()))
}

func twoFactorPage(c *Ctx) {
	if c.user.TOTPSecret != "" {
		c.sess.TOTPSetup = ""
		c.render(200, "two_factor.html", map[string]any{"enabled": true, "codes_left": len(c.user.RecoveryCodes)})
		return
	}
	if c.sess.TOTPSetup == "" {
		c.sess.TOTPSetup = users.NewSecret()
	}
	secret := c.sess.TOTPSetup
	c.render(200, "two_factor.html", map[string]any{"enabled": false, "secret": secretDisplay(secret),
		"qr": qrDataURI(users.ProvisioningURI(c.user.Username, secret))})
}

func (c *Ctx) twoFactorError(err error) bool {
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.redirect("/settings/two-factor")
		return true
	}
	if err != nil {
		c.fail(err)
		return true
	}
	return false
}

func twoFactorEnable(c *Ctx) {
	secret := c.sess.TOTPSetup
	if secret == "" {
		c.redirect("/settings/two-factor")
		return
	}
	codes, epoch, err := users.EnableTwoFactor(c.user.ID, secret, c.form("password"), c.form("code"), c.remoteAddr())
	if c.twoFactorError(err) {
		return
	}
	c.sess.TOTPSetup = ""
	c.sess.Epoch, c.sess.MFA = epoch, true
	c.render(200, "two_factor_codes.html", map[string]any{"codes": codes, "first": true})
}

func twoFactorDisable(c *Ctx) {
	epoch, err := users.DisableTwoFactor(c.user.ID, c.form("password"), c.form("code"), c.remoteAddr())
	if c.twoFactorError(err) {
		return
	}
	c.sess.Epoch, c.sess.MFA = epoch, false
	c.flash("success", "Two-factor sign-in is off. Your other devices have been signed out.")
	c.redirect("/settings")
}

func twoFactorRecoveryCodes(c *Ctx) {
	codes, err := users.RegenerateRecoveryCodes(c.user.ID, c.form("password"), c.form("code"), c.remoteAddr())
	if c.twoFactorError(err) {
		return
	}
	c.render(200, "two_factor_codes.html", map[string]any{"codes": codes, "first": false})
}
