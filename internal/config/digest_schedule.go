package config

import (
	"strconv"
	"strings"
	"time"
)

func (f Feed) zone() *time.Location {
	if f.DigestTZ != "" {
		if loc, err := time.LoadLocation(f.DigestTZ); err == nil {
			return loc
		}
	}
	return time.UTC
}

// NextDigestTime is the first digest time after last, or 0 before the first
// window has started.
//
// Without a time of day, digests go out every DigestEvery seconds from the
// first check. With one ("08:00" in the browser's time zone, saved with the
// feed), they go out at that time and every DigestEvery from it, so a
// 6-hour digest at 08:00 goes out at 02:00, 08:00, 14:00 and 20:00. Steps
// are taken on the wall clock, so 08:00 stays 08:00 across daylight saving.
func NextDigestTime(f Feed, last float64) float64 {
	if last == 0 {
		return 0
	}
	every := f.DigestEvery
	if every == 0 {
		every = DefaultDigestEvery
	}
	if f.DigestAt == "" {
		return last + float64(every)
	}
	hh, mm := 0, 0
	if h, m, ok := strings.Cut(f.DigestAt, ":"); ok {
		hh, _ = strconv.Atoi(h)
		mm, _ = strconv.Atoi(m)
	}
	loc := f.zone()
	lt := time.Unix(int64(last), 0).In(loc)
	slot := func(k int) float64 {
		return float64(time.Date(lt.Year(), lt.Month(), lt.Day(), hh, mm, k*every, 0, loc).Unix())
	}
	k := 0
	for slot(k) > last {
		k--
	}
	for slot(k) <= last {
		k++
	}
	return slot(k)
}

// LatestSlot is the last digest time at or before now. After downtime the
// schedule skips ahead instead of sending one digest per missed slot.
func LatestSlot(f Feed, last, now float64) float64 {
	nxt := NextDigestTime(f, last)
	for nxt != 0 && nxt <= now {
		last, nxt = nxt, NextDigestTime(f, nxt)
	}
	return last
}
