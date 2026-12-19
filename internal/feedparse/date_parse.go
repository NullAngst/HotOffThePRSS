package feedparse

import (
	"strconv"
	"strings"
	"time"
)

// Dates are read with the rules of Python's feedparser, which the Python
// versions used: W3C/ISO dates first, then RFC 822 in its many real-world
// shapes, then asctime. Matching it keeps an article's date, and so its
// title-and-date alias, the same as before.

var tzNames = map[string]int{
	"ut": 0, "gmt": 0, "z": 0,
	"adt": -3, "ast": -4, "at": -4,
	"edt": -4, "est": -5, "et": -5,
	"cdt": -5, "cst": -6, "ct": -6,
	"mdt": -6, "mst": -7, "mt": -7,
	"pdt": -7, "pst": -8, "pt": -8,
	"a": -1, "n": 1,
	"m": -12, "y": 12,
}

var dayNames = map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true}

var monthNames = map[string]int{"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12}

// ParseDate returns Unix seconds, or ok=false when no rule matches.
func ParseDate(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	for _, f := range []func(string) (time.Time, bool){parseW3DTF, parseRFC822, parseAsctime} {
		if t, ok := f(s); ok {
			return float64(t.Unix()), true
		}
	}
	return 0, false
}

func atoi(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimPrefix(s, "+"))
	return n, err == nil
}

func first(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func from(s string, i int) string {
	if i >= len(s) {
		return ""
	}
	return s[i:]
}

// stamp builds a UTC time the way datetime(...) - timedelta(...) did, with
// datetime's range checks.
func stamp(year, month, day, hour, minute, second, tzh, tzm int) (time.Time, bool) {
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || hour < 0 || hour > 23 ||
		minute < 0 || minute > 59 || second < 0 || second > 59 {
		return time.Time{}, false
	}
	t := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	if t.Day() != day {
		return time.Time{}, false // 31 April and the like
	}
	t = t.Add(-time.Duration(tzh)*time.Hour - time.Duration(tzm)*time.Minute)
	if t.Year() < 1 || t.Year() > 9999 {
		return time.Time{}, false
	}
	return t, true
}

func parseW3DTF(s string) (time.Time, bool) {
	if strings.TrimSpace(s) == "" {
		return time.Time{}, false
	}
	parts := strings.Split(strings.ToLower(s), "t")
	if len(parts) == 1 {
		parts = strings.Fields(parts[0])
		if len(parts) == 1 {
			parts = append(parts, "00:00:00z")
		}
	} else if len(parts) > 2 {
		return time.Time{}, false
	}
	if len(parts) < 2 {
		return time.Time{}, false
	}
	date := strings.SplitN(parts[0], "-", 3)
	if len(date[0]) != 4 {
		return time.Time{}, false
	}
	for len(date) < 3 {
		date = append(date, "1")
	}
	year, ok1 := atoi(date[0])
	month, ok2 := atoi(date[1])
	day, ok3 := atoi(date[2])
	if !ok1 || !ok2 || !ok3 {
		return time.Time{}, false
	}
	tm := parts[1]
	zone := ""
	if strings.HasSuffix(tm, "z") {
		tm = tm[:len(tm)-1]
		zone = "z"
	}
	loc := strings.Index(tm, "-") + 1
	if loc == 0 {
		loc = strings.Index(tm, "+") + 1
	}
	if loc == 0 {
		loc = len(tm) + 1
	}
	loc--
	if zone == "" {
		zone = tm[loc:]
	} else if tm[loc:] != "" {
		zone = "z" // Python appends both; the "z" part is read
	}
	tm = tm[:loc]
	clock := strings.SplitN(tm, ":", 3)
	for len(clock) < 3 {
		clock = append(clock, "0")
	}
	tzh, tzm := 0, 0
	if strings.HasPrefix(zone, "-") || strings.HasPrefix(zone, "+") {
		h, okh := atoi(from(first(zone, 3), 1))
		m, okm := atoi(from(zone, 4))
		if !okh || !okm {
			return time.Time{}, false
		}
		tzh, tzm = h, m
		if strings.HasPrefix(zone, "-") {
			tzh, tzm = -tzh, -tzm
		}
	} else {
		tzh = tzNames[zone]
	}
	var hms [3]int
	for i, c := range clock {
		f, err := strconv.ParseFloat(strings.TrimSpace(c), 64)
		if err != nil {
			return time.Time{}, false
		}
		hms[i] = int(f)
	}
	return stamp(year, month, day, hms[0], hms[1], hms[2], tzh, tzm)
}

func parseRFC822(s string) (time.Time, bool) {
	parts := strings.Fields(strings.ToLower(s))
	if len(parts) == 0 {
		return time.Time{}, false
	}
	if len(parts) < 5 {
		parts = append(parts, "00:00:00", "0000")
	}
	if dayNames[first(parts[0], 3)] {
		parts = parts[1:]
	}
	if len(parts) < 5 {
		return time.Time{}, false
	}
	month := monthNames[first(parts[1], 3)]
	day, ok := atoi(parts[0])
	if !ok {
		m := monthNames[first(parts[0], 3)]
		if m == 0 {
			return time.Time{}, false
		}
		if day, ok = atoi(parts[1]); !ok {
			return time.Time{}, false
		}
		month = m
	}
	if month == 0 {
		return time.Time{}, false
	}
	year, ok := atoi(parts[2])
	if !ok {
		return time.Time{}, false
	}
	if len(parts[2]) <= 2 {
		if year < 90 {
			year += 2000
		} else {
			year += 1900
		}
	}
	clock := strings.Split(parts[3], ":")
	for len(clock) < 3 {
		clock = append(clock, "0")
	}
	if len(clock) != 3 {
		return time.Time{}, false
	}
	var hms [3]int
	for i, c := range clock {
		n, ok := atoi(c)
		if !ok {
			return time.Time{}, false
		}
		hms[i] = n
	}
	tz := parts[4]
	tz = strings.TrimPrefix(tz, "etc/")
	if strings.HasPrefix(tz, "gmt") {
		tz = strings.ReplaceAll(tz[3:], ":", "")
		if tz == "" {
			tz = "gmt"
		}
	}
	tzh, tzm := 0, 0
	if tz != "" && (tz[0] == '-' || tz[0] == '+') {
		var okh, okm bool
		tzh, okh = atoi(from(first(tz, 3), 1))
		if strings.Contains(tz, ":") {
			tzm, okm = atoi(from(tz, 4))
		} else {
			tzm, okm = atoi(from(tz, 3))
		}
		if !okh || !okm {
			return time.Time{}, false
		}
		if tz[0] == '-' {
			tzh, tzm = -tzh, -tzm
		}
	} else {
		tzh = tzNames[tz]
	}
	return stamp(year, month, day, hms[0], hms[1], hms[2], tzh, tzm)
}

func parseAsctime(s string) (time.Time, bool) {
	parts := strings.Fields(s)
	if len(parts) == 5 {
		parts = append(parts[:4], append([]string{"+0000"}, parts[4:]...)...)
	}
	if len(parts) != 6 {
		return time.Time{}, false
	}
	return parseRFC822(strings.Join([]string{parts[0], parts[2], parts[1], parts[5], parts[3], parts[4]}, " "))
}
