package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Backup and restore of feeds (Super Admin) and users (Owner).

func readUpload(c *Ctx) (any, string) {
	f, hdr, err := c.r.FormFile("backup_file")
	if err != nil || hdr.Filename == "" {
		return nil, "Choose a file first."
	}
	defer f.Close()
	if !strings.HasSuffix(strings.ToLower(hdr.Filename), ".json") {
		return nil, "Upload a .json file."
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, "That file could not be read."
	}
	v, err := config.Decode(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	if err != nil {
		return nil, "That file is not valid JSON (" + err.Error() + ")."
	}
	return v, ""
}

func backupRestore(c *Ctx) {
	if !c.requireRole(users.RoleSuperAdmin) {
		return
	}
	cfg, err := config.Load(true)
	if err != nil {
		c.flash("error", "config.json can not be read ("+err.Error()+"). Feeds can not be changed until it is fixed or a backup is restored.")
		cfg = &config.Config{}
	}
	hooks := 0
	for _, f := range cfg.Feeds {
		hooks += len(f.Webhooks)
	}
	c.render(200, "backup.html", map[string]any{"feed_count": len(cfg.Feeds), "hook_count": hooks, "user_count": len(c.users)})
}

func downloadBackup(c *Ctx) {
	if !c.requireRole(users.RoleSuperAdmin) {
		return
	}
	b, err := feeds.ExportConfig()
	if err != nil {
		c.fail(err)
		return
	}
	c.download("config.json", "application/json", b)
}

func downloadUsersBackup(c *Ctx) {
	if !c.requireRole(users.RoleOwner) {
		return
	}
	list, err := users.Load(true)
	if err != nil {
		c.fail(err)
		return
	}
	if list == nil {
		list = []*users.User{}
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		c.fail(err)
		return
	}
	c.download("user.json", "application/json", b)
}

func uploadBackup(c *Ctx) {
	if !c.requireRole(users.RoleSuperAdmin) {
		return
	}
	data, msg := readUpload(c)
	if msg != "" {
		c.flash("error", msg)
		c.redirect("/backup-restore")
		return
	}
	n, err := feeds.RestoreConfig(data)
	var ae *users.ActionError
	switch {
	case errors.As(err, &ae):
		c.flash("error", ae.Msg)
	case err != nil:
		c.fail(err)
		return
	default:
		c.flash("success", "Restored "+itoa(n)+" feed(s). The scheduler picks them up within a few seconds.")
	}
	c.redirect("/backup-restore")
}

func uploadUsersBackup(c *Ctx) {
	if !c.requireRole(users.RoleOwner) {
		return
	}
	data, msg := readUpload(c)
	if msg != "" {
		c.flash("error", msg)
		c.redirect("/backup-restore")
		return
	}
	n, err := users.Restore(data)
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.redirect("/backup-restore")
		return
	}
	if err != nil {
		c.fail(err)
		return
	}
	c.sess.Clear()
	c.flash("success", "Restored "+itoa(n)+" user(s). Sign in with an account from the backup.")
	c.redirect("/login")
}
