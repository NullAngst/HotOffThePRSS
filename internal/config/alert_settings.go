package config

import "github.com/NullAngst/HotOffThePRSS/internal/pyvalue"

// Alert times: on by default, after 24 hours of trouble.
const (
	DefaultAlertAfter = 24 * 3600
	MinAlertAfter     = 10 * 60
	MaxAlertAfter     = 30 * 86400
)

func alertSeconds(v any, def int) int {
	n, ok := pyvalue.Int(v)
	if !ok {
		return def
	}
	return max(MinAlertAfter, min(MaxAlertAfter, n))
}

// normalizeAlertsSection: alerts have a fixed format, so templates go.
func normalizeAlertsSection(raw any) Alerts {
	m, _ := raw.(map[string]any)
	list, _ := m["destinations"].([]any)
	return Alerts{Destinations: NormalizeDestinations(list, true), DefaultAfter: alertSeconds(m["default_after"], DefaultAlertAfter)}
}
