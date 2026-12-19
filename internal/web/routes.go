package web

// routes wires every page. Each group's handlers live in routes_*.go.
func (s *Server) routes() {
	bare := func(name string) endpoint { return endpoint{name: name, public: true, bare: true} }
	pub := func(name string) endpoint { return endpoint{name: name, public: true} }
	ep := func(name string) endpoint { return endpoint{name: name} }

	s.handle("GET /static/", bare("static"), s.serveStatic)
	s.handle("GET /healthz", bare("healthz"), healthz)

	s.handle("/setup", pub("setup"), setup)
	s.handle("/login", pub("login"), login)
	s.handle("/login/two-factor", pub("login_two_factor"), loginTwoFactor)
	s.handle("POST /logout", ep("logout"), logout)

	s.handle("GET /{$}", ep("view_feeds"), func(c *Ctx) { board(c, false) })
	s.handle("GET /digests", ep("view_digests"), func(c *Ctx) { board(c, true) })
	s.handle("GET /api/status", ep("api_status"), apiStatus)
	s.handle("POST /api/reorder", ep("api_reorder"), apiReorder)

	s.handle("/add", ep("add_feed"), addFeed)
	s.handle("/edit/{id}", ep("edit_feed"), editFeed)
	s.handle("POST /delete/{id}", ep("delete_feed"), deleteFeed)
	s.handle("POST /toggle_pause/{id}", ep("toggle_pause_feed"), togglePauseFeed)
	s.handle("POST /force_check/{id}", ep("force_check_feed"), forceCheckFeed)
	s.handle("POST /feeds/{id}/adopt-redirect", ep("adopt_redirect"), adoptRedirect)
	s.handle("POST /feeds/{id}/send-digest", ep("send_digest_now"), sendDigestNow)
	s.handle("/feeds/bulk", ep("bulk_edit"), bulkEdit)

	s.handle("POST /api/preview", ep("api_preview"), apiPreview)
	s.handle("POST /api/test-webhook", ep("api_test_webhook"), apiTestWebhook)

	s.handle("GET /settings", ep("settings"), settings)
	s.handle("POST /settings/change-password", ep("change_password"), changePassword)
	s.handle("GET /settings/two-factor", ep("two_factor_page"), twoFactorPage)
	s.handle("POST /settings/two-factor/enable", ep("two_factor_enable"), twoFactorEnable)
	s.handle("POST /settings/two-factor/disable", ep("two_factor_disable"), twoFactorDisable)
	s.handle("POST /settings/two-factor/recovery-codes", ep("two_factor_recovery_codes"), twoFactorRecoveryCodes)

	s.handle("/settings/users/add", ep("add_user"), addUser)
	s.handle("POST /settings/users/role/{id}", ep("set_role"), setRole)
	// Old names kept for anyone scripting against earlier versions.
	s.handle("POST /settings/users/promote/{id}", ep("promote_user"), func(c *Ctx) { setRoleCompat(c, "super_admin") })
	s.handle("POST /settings/users/demote/{id}", ep("demote_user"), func(c *Ctx) { setRoleCompat(c, "admin") })
	s.handle("/settings/users/reset-password/{id}", ep("reset_password_page"), resetPasswordPage)
	s.handle("POST /settings/users/force-reset-password/{id}", ep("reset_password_page"), resetPasswordPage)
	s.handle("POST /settings/users/delete/{id}", ep("delete_user"), deleteUser)
	s.handle("POST /settings/users/remove-2fa/{id}", ep("remove_two_factor"), removeTwoFactor)

	s.handle("GET /backup-restore", ep("backup_restore"), backupRestore)
	s.handle("GET /backup/download", ep("download_backup"), downloadBackup)
	s.handle("GET /backup/users/download", ep("download_users_backup"), downloadUsersBackup)
	s.handle("POST /backup/upload", ep("upload_backup"), uploadBackup)
	s.handle("POST /backup/users/upload", ep("upload_users_backup"), uploadUsersBackup)

	s.handle("GET /alerts", ep("alerts_page"), alertsPage)
	s.handle("POST /alerts/settings", ep("save_alerts"), saveAlerts)

	s.handle("GET /feeds/opml", ep("opml_page"), opmlPage)
	s.handle("GET /feeds/opml/export", ep("export_feeds_opml"), exportOPML)
	s.handle("POST /feeds/opml/import", ep("import_feeds_opml"), importOPML)
}
