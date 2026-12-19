package web

import (
	"errors"
	"fmt"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// The second step must follow the password within this time, in at most
// this many tries. After that the password has to be entered again.
const (
	pendingSeconds = 300
	pendingTries   = 5
)

func setup(c *Ctx) {
	if len(c.users) > 0 {
		c.redirect("/login")
		return
	}
	if c.r.Method != "POST" {
		c.render(200, "setup.html", map[string]any{"username": ""})
		return
	}
	username := trimmed(c.form("username"))
	password := c.form("password")
	err := users.UsernameProblem(username, nil, "")
	if err == "" {
		err = users.NewPasswordProblem(password, c.form("confirm"), nil)
	}
	if err != "" {
		c.flash("error", err)
		c.render(200, "setup.html", map[string]any{"username": username})
		return
	}
	created, e := users.CreateOwner(username, password)
	if e != nil {
		c.fail(e)
		return
	}
	if created {
		c.flash("success", "Owner account created. Sign in to continue.")
	}
	c.redirect("/login")
}

func (c *Ctx) signInSession(u *users.User, mfa bool) {
	c.sess.Clear()
	c.sess.UserID, c.sess.Epoch, c.sess.MFA = u.ID, u.SessionEpoch, mfa
}

func login(c *Ctx) {
	if len(c.users) == 0 {
		c.redirect("/setup")
		return
	}
	if c.user != nil {
		c.redirect("/")
		return
	}
	if c.r.Method != "POST" {
		c.render(200, "login.html", map[string]any{"username": ""})
		return
	}
	username := trimmed(c.form("username"))
	u, err := users.SignIn(c.users, username, c.form("password"), c.remoteAddr())
	var th *users.Throttled
	if errors.As(err, &th) {
		c.flash("error", fmt.Sprintf("Too many failed attempts. Try again in %d seconds.", th.Seconds))
		c.render(429, "login.html", map[string]any{"username": username})
		return
	}
	if err != nil {
		c.fail(err)
		return
	}
	if u == nil {
		c.flash("error", "Wrong username or password.")
		c.render(200, "login.html", map[string]any{"username": username})
		return
	}
	next := safeNext(c.r.URL.Query().Get("next"))
	c.sess.Clear()
	if u.TOTPSecret != "" {
		// Not signed in yet: only a marker that the password was right.
		c.sess.PendingUID, c.sess.PendingEpoch, c.sess.PendingAt = u.ID, u.SessionEpoch, storage.Now()
		c.sess.PendingTries, c.sess.PendingNext = 0, next
		c.redirect("/login/two-factor")
		return
	}
	c.signInSession(u, false)
	if next == "" {
		next = "/"
	}
	c.redirect(next)
}

func (c *Ctx) pendingUser() *users.User {
	if c.sess.PendingUID == "" || storage.Now()-c.sess.PendingAt > pendingSeconds || c.sess.PendingTries >= pendingTries {
		return nil
	}
	u := users.Find(c.users, c.sess.PendingUID)
	if u == nil || u.TOTPSecret == "" || u.SessionEpoch != c.sess.PendingEpoch {
		return nil
	}
	return u
}

func loginTwoFactor(c *Ctx) {
	if c.user != nil {
		c.redirect("/")
		return
	}
	u := c.pendingUser()
	if u == nil {
		had := c.sess.PendingUID != ""
		c.sess.Clear()
		if had {
			c.flash("error", "The sign-in took too long or had too many wrong codes. Enter your password again.")
		}
		c.redirect("/login")
		return
	}
	if c.r.Method != "POST" {
		c.render(200, "login_2fa.html", nil)
		return
	}
	c.sess.PendingTries++
	kind, left, err := users.CheckSecondFactor(u.ID, c.form("code"), c.remoteAddr())
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.render(400, "login_2fa.html", nil)
		return
	}
	if err != nil {
		c.fail(err)
		return
	}
	next := c.sess.PendingNext
	c.signInSession(u, true)
	if kind == "recovery" {
		c.flash("warning", fmt.Sprintf("Signed in with a recovery code. %d left. Make new ones under Settings if you are running low.", left))
	}
	if next = safeNext(next); next == "" {
		next = "/"
	}
	c.redirect(next)
}

func logout(c *Ctx) {
	c.sess.Clear()
	c.flash("success", "Signed out.")
	c.redirect("/login")
}
