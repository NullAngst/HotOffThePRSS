package web

import (
	"encoding/json"
	"strconv"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
)

// board is the Feeds page (feeds that post as articles arrive) or the
// Digests page. Both share one template.
func board(c *Ctx, digests bool) {
	cfg, err := config.Load(true)
	if err != nil {
		c.flash("error", "config.json can not be read ("+err.Error()+"). Feeds can not be changed until it is fixed or a backup is restored.")
		cfg = &config.Config{}
	}
	snap, err := state.DashboardSnapshot(true, 0)
	if err != nil {
		c.fail(err)
		return
	}
	var rows []FeedRow
	for _, f := range cfg.Feeds {
		if f.IsDigest() == digests {
			rows = append(rows, newFeedRow(f, snap.Feeds[f.ID], snap.Sources[f.ID], snap.Waiting[f.ID], len(rows)))
		}
	}
	var lastID int64
	if len(snap.Deliveries) > 0 {
		lastID = snap.Deliveries[0].ID
	}
	boardName := "feeds"
	if digests {
		boardName = "digests"
	}
	c.render(200, "dashboard.html", map[string]any{"feeds": rows, "counts": feedCounts(rows), "digests": digests,
		"deliveries": snap.Deliveries, "lastDelivery": lastID, "sched": snap.Scheduler, "board": boardName})
}

// apiStatus is the dashboard's live updates. board=feeds or board=digests
// returns only that page's rows, and after=<id> only the deliveries newer
// than the ones already shown.
func apiStatus(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	after, _ := strconv.ParseInt(c.r.URL.Query().Get("after"), 10, 64)
	snap, err := state.DashboardSnapshot(false, max(after, 0))
	if err != nil {
		c.fail(err)
		return
	}
	b := c.r.URL.Query().Get("board")
	views := []FeedView{}
	for _, f := range cfg.Feeds {
		if (b != "feeds" && b != "digests") || f.IsDigest() == (b == "digests") {
			views = append(views, newFeedView(f, snap.Feeds[f.ID], snap.Waiting[f.ID]))
		}
	}
	c.json(200, map[string]any{"now": snap.Now, "scheduler": snap.Scheduler, "feeds": views, "deliveries": snap.Deliveries})
}

func apiReorder(c *Ctx) {
	var body struct {
		Order []any `json:"order"`
	}
	if json.NewDecoder(c.r.Body).Decode(&body) != nil || body.Order == nil {
		c.json(400, map[string]any{"ok": false, "error": "Expected a list of feed ids."})
		return
	}
	var order []string
	for _, v := range body.Order {
		if s, ok := v.(string); ok {
			order = append(order, s)
		}
	}
	if err := feeds.Reorder(order); err != nil {
		c.fail(err)
		return
	}
	c.json(200, map[string]any{"ok": true})
}
