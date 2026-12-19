package web

import (
	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
)

// The Alerts page: where alerts go, current problems and alert history.

func alertsPage(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	ov, err := state.Overview(cfg)
	if err != nil {
		c.fail(err)
		return
	}
	value, unit := hoursOrDays(cfg.Alerts.DefaultAfter)
	muted := 0
	for _, f := range cfg.Feeds {
		if !f.AlertEnabled {
			muted++
		}
	}
	c.render(200, "alerts.html", map[string]any{"settings": cfg.Alerts, "dest": destTypes(), "default_value": value,
		"default_unit": unit, "feed_count": len(cfg.Feeds), "muted": muted, "problems": ov.Problems, "history": ov.History})
}

func saveAlerts(c *Ctx) {
	var errs, warns []string
	hooks := parseDestinations(c.r.PostForm, &errs, &warns, false)
	for i := range hooks {
		hooks[i].Template = ""
	}
	after := periodSeconds(c.r.PostForm, "default_after")
	if p := alertAfterProblem(after); p != "" {
		errs = append(errs, p)
	}
	if len(errs) > 0 {
		c.flashAll(errs, "error")
		c.redirect("/alerts")
		return
	}
	if err := feeds.SaveAlertSettings(config.Alerts{Destinations: hooks, DefaultAfter: after}); err != nil {
		c.fail(err)
		return
	}
	c.flashAll(warns, "warning")
	if len(hooks) > 0 {
		c.flash("success", "Alert settings saved.")
	} else {
		c.flash("success", "Alert settings saved. With no destination, problems are only listed on this page.")
	}
	c.redirect("/alerts")
}
