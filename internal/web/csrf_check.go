package web

import (
	"crypto/hmac"
	"log"
)

// csrfOK checks the token every form and script request that changes
// something carries. Answers the request and returns false on a mismatch.
func (c *Ctx) csrfOK() bool {
	expected := c.sess.CSRF
	supplied := c.r.PostFormValue("csrf_token")
	if supplied == "" {
		supplied = c.r.Header.Get("X-CSRF-Token")
	}
	if expected != "" && hmac.Equal([]byte(expected), []byte(supplied)) {
		return true
	}
	if c.wantsJSON() {
		log.Printf("[web] Rejected %s %s: missing or stale CSRF token", c.r.Method, c.r.URL.Path)
		c.json(400, map[string]any{"ok": false, "error": "Your session expired. Reload the page."})
		return false
	}
	c.flash("error", "That form expired. Try again.")
	c.redirect(c.sameSiteReferrer("/"))
	return false
}
