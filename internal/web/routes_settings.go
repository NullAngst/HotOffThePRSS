package web

import (
	"errors"
	"sort"

	"github.com/NullAngst/HotOffThePRSS/internal/casefold"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

var roleOrder = map[string]int{users.RoleOwner: 0, users.RoleSuperAdmin: 1, users.RoleAdmin: 2}

func settings(c *Ctx) {
	list := append([]*users.User{}, c.users...)
	sort.SliceStable(list, func(i, j int) bool {
		if roleOrder[list[i].Role] != roleOrder[list[j].Role] {
			return roleOrder[list[i].Role] < roleOrder[list[j].Role]
		}
		return casefold.Fold(list[i].Username) < casefold.Fold(list[j].Username)
	})
	c.render(200, "settings.html", map[string]any{"users": list})
}

func changePassword(c *Ctx) {
	current, next := c.form("current_password"), c.form("new_password")
	if p := users.NewPasswordProblem(next, c.form("confirm"), &current); p != "" {
		c.flash("error", p)
		c.redirect("/settings")
		return
	}
	epoch, err := users.ChangeOwnPassword(c.user, current, next, c.remoteAddr())
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.redirect("/settings")
		return
	}
	if err != nil {
		c.fail(err)
		return
	}
	c.sess.Epoch = epoch
	c.flash("success", "Password changed. Other devices have been signed out.")
	c.redirect("/settings")
}
