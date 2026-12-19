package web

import "github.com/NullAngst/HotOffThePRSS/internal/state"

// healthz is for Docker's health check: 200 while the web UI and the
// scheduler both work, 503 otherwise.
func healthz(c *Ctx) {
	s, err := state.CurrentSchedulerStatus()
	if err != nil {
		c.json(503, map[string]any{"ok": false, "scheduler": "unknown"})
		return
	}
	status := 503
	if s.State == "up" {
		status = 200
	}
	c.json(status, map[string]any{"ok": s.State == "up", "scheduler": s.State})
}
