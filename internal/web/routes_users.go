package web

import (
	"errors"
	"log"

	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Managing other people's accounts.

func (c *Ctx) target(ownerOnly bool) (*users.User, string) {
	t := users.Find(c.users, c.r.PathValue("id"))
	if t == nil {
		return nil, "That user no longer exists."
	}
	if ownerOnly && c.user.Role != users.RoleOwner {
		return nil, "Only the owner can change roles."
	}
	if !users.CanManage(c.user, t) {
		return nil, "Your role does not allow changes to that account."
	}
	return t, ""
}

func (c *Ctx) back(msg, category string) {
	c.flash(category, msg)
	c.redirect("/settings")
}

func (c *Ctx) actionResult(err error, okMsg string) {
	var ae *users.ActionError
	switch {
	case errors.As(err, &ae):
		c.back(ae.Msg, "error")
	case err != nil:
		c.fail(err)
	default:
		c.back(okMsg, "success")
	}
}

func addUser(c *Ctx) {
	if !c.requireRole(users.RoleSuperAdmin) {
		return
	}
	if c.r.Method != "POST" {
		c.render(200, "user_form.html", map[string]any{"username": "", "role": "admin"})
		return
	}
	username, password := trimmed(c.form("username")), c.form("password")
	role := users.RoleAdmin
	if c.user.Role == users.RoleOwner && users.AssignableRoles[c.form("role")] {
		role = c.form("role")
	}
	p := users.UsernameProblem(username, c.users, "")
	if p == "" {
		p = users.PasswordProblem(password)
	}
	if p != "" {
		c.flash("error", p)
		c.render(400, "user_form.html", map[string]any{"username": username, "role": role})
		return
	}
	err := users.CreateUser(username, password, role)
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.redirect("/settings/users/add")
		return
	}
	c.actionResult(err, "Created "+username+".")
}

func setRole(c *Ctx) {
	t, msg := c.target(true)
	if t == nil {
		c.back(msg, "error")
		return
	}
	role := c.form("role")
	what := "an Admin"
	if role == users.RoleSuperAdmin {
		what = "a Super Admin"
	}
	c.actionResult(users.SetRole(t.ID, role), t.Username+" is now "+what+".")
}

func setRoleCompat(c *Ctx, role string) {
	t, msg := c.target(true)
	if t == nil {
		c.back(msg, "error")
		return
	}
	c.actionResult(users.SetRole(t.ID, role), "Updated "+t.Username+".")
}

func resetPasswordPage(c *Ctx) {
	t, msg := c.target(false)
	if t == nil {
		c.back(msg, "error")
		return
	}
	if c.r.Method != "POST" {
		c.render(200, "reset_password.html", map[string]any{"target": t})
		return
	}
	pw := c.form("new_password")
	if p := users.NewPasswordProblem(pw, c.form("confirm"), nil); p != "" {
		c.flash("error", p)
		c.render(400, "reset_password.html", map[string]any{"target": t})
		return
	}
	c.actionResult(users.SetPassword(t.ID, pw), "Set a new password for "+t.Username+" and signed them out.")
}

// removeTwoFactor is for someone locked out of their authenticator: the
// Owner can do this for anyone, a Super Admin for Admins. Nobody can for the
// Owner here; the Owner uses a recovery code or the server command.
func removeTwoFactor(c *Ctx) {
	t, msg := c.target(false)
	if t == nil {
		c.back(msg, "error")
		return
	}
	had, err := users.RemoveTwoFactor(t.ID)
	if err != nil {
		c.actionResult(err, "")
		return
	}
	log.Printf("[web] %s removed two-factor sign-in from %s", c.user.Username, t.Username)
	if !had {
		c.back(t.Username+" did not have two-factor sign-in on.", "warning")
		return
	}
	c.back("Removed two-factor sign-in from "+t.Username+" and signed them out. They can set it up again under Settings.", "success")
}

func deleteUser(c *Ctx) {
	t, msg := c.target(false)
	if t == nil {
		c.back(msg, "error")
		return
	}
	c.actionResult(users.DeleteUser(t.ID), "Deleted "+t.Username+".")
}
