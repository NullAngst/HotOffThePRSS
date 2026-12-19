package web

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// How times and intervals are written on the pages.

// intervalUnits are the units of the "check every" fields.
var intervalUnits = map[string]int{"seconds": 1, "minutes": 60, "hours": 3600}

// periodUnits are the units of the digest and alert fields.
var periodUnits = map[string]int{"minutes": 60, "hours": 3600, "days": 86400}

func ago(ts float64, future bool) string {
	if ts == 0 {
		return "never"
	}
	now := storage.Now()
	d := now - ts
	if future {
		d = ts - now
	}
	if d < 0 {
		if future {
			return "due now"
		}
		return "just now"
	}
	for _, u := range []struct {
		size float64
		unit string
	}{{86400, "d"}, {3600, "h"}, {60, "m"}} {
		if d >= u.size {
			n := fmt.Sprintf("%d%s", int(d/u.size), u.unit)
			if future {
				return "in " + n
			}
			return n + " ago"
		}
	}
	if future {
		return "in under a minute"
	}
	return "just now"
}

func iso(ts float64) string {
	if ts == 0 {
		return ""
	}
	return time.Unix(int64(ts), 0).UTC().Format("2006-01-02T15:04:05Z")
}

// humanInterval writes "every 5 minutes".
func humanInterval(seconds int) string {
	n, unit := seconds, "second"
	switch {
	case seconds%86400 == 0:
		n, unit = seconds/86400, "day"
	case seconds%3600 == 0:
		n, unit = seconds/3600, "hour"
	case seconds%60 == 0:
		n, unit = seconds/60, "minute"
	}
	if n == 1 {
		return "every " + unit
	}
	return fmt.Sprintf("every %d %ss", n, unit)
}

// intervalParts is (value, unit) for the interval fields of a form.
func intervalParts(seconds int) (string, string) {
	switch {
	case seconds%3600 == 0:
		return strconv.Itoa(seconds / 3600), "hours"
	case seconds%60 == 0:
		return strconv.Itoa(seconds / 60), "minutes"
	}
	return strconv.Itoa(seconds), "seconds"
}

// hoursOrDays is (value, unit) for the digest and alert fields.
func hoursOrDays(seconds int) (string, string) {
	switch {
	case seconds%86400 == 0:
		return strconv.Itoa(seconds / 86400), "days"
	case seconds%3600 == 0:
		return strconv.Itoa(seconds / 3600), "hours"
	}
	v := math.Round(float64(seconds)/3600*100) / 100
	return strconv.FormatFloat(v, 'f', -1, 64), "hours"
}

func formFloat(form url.Values, name string) (float64, bool) {
	v := form.Get(name)
	if v == "" {
		return 0, true
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1e15 {
		return 0, false
	}
	return f, true
}

// parseInterval is seconds from the interval fields, or 0 when unusable.
func parseInterval(form url.Values) int {
	v, ok := formFloat(form, "interval_value")
	if !ok {
		return 0
	}
	mult, ok := intervalUnits[form.Get("interval_unit")]
	if !ok {
		mult = 60
	}
	return int(v * float64(mult))
}

// periodSeconds is seconds from a <prefix>_value / <prefix>_unit pair, or 0.
func periodSeconds(form url.Values, prefix string) int {
	v, ok := formFloat(form, prefix+"_value")
	if !ok {
		return 0
	}
	mult, ok := periodUnits[form.Get(prefix+"_unit")]
	if !ok {
		mult = 3600
	}
	return int(v * float64(mult))
}
