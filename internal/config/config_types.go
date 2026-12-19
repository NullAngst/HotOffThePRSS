// Package config reads, normalizes and writes config.json: the feeds, their
// destinations and the alert settings. The file format is version 5, the
// one the last Python release wrote, so either implementation can run on
// the same data folder.
package config

import (
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

// Version is the config.json format this program reads and writes.
//
//	2 normalized ids and webhooks  3 destination types, cookies, User-Agent
//	4 extra source addresses       5 alerts, digests, filters, templates
const Version = 5

// Filters are a feed's keyword rules, stored only when set.
type Filters struct {
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
}

// Feed is one entry of FEEDS. Keys this program does not know are kept in
// Extra and written back unchanged.
type Feed struct {
	ID             string
	Name           string
	URL            string
	ExtraURLs      []string
	UpdateInterval int
	Active         bool
	Webhooks       []destinations.Destination
	Cookies        string
	UserAgent      string
	AlertEnabled   bool
	AlertAfter     int
	Mode           string // "digest" or empty
	DigestEvery    int
	DigestAt       string
	DigestTZ       string
	Filters        *Filters
	Extra          map[string]any
}

// IsDigest is true for a feed whose articles are collected into digests.
func (f Feed) IsDigest() bool { return f.Mode == "digest" }

// URLs is every source address of the feed, primary first.
func (f Feed) URLs() []string { return append([]string{f.URL}, f.ExtraURLs...) }

// Alerts is the ALERTS section: where alerts go and the alert time for new
// feeds.
type Alerts struct {
	Destinations []destinations.Destination
	DefaultAfter int
}

// Config is the whole file.
type Config struct {
	Feeds  []Feed
	Alerts Alerts
	Extra  map[string]any
}

// FindFeed returns the feed with that id, or nil.
func (c *Config) FindFeed(id string) *Feed {
	for i := range c.Feeds {
		if c.Feeds[i].ID == id {
			return &c.Feeds[i]
		}
	}
	return nil
}
