// Package pyvalue reads loosely typed values from JSON files that the Python
// versions wrote or that a person edited by hand, with the same rules the
// Python code applied (str(), truthiness, int(float(x))). Matching them
// exactly keeps normalization idempotent across both implementations, so a
// file one of them wrote is never rewritten by the other.
package pyvalue

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Truthy is Python's bool(v) for JSON values.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case float64:
		return x != 0
	case int:
		return x != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

// Str is Python's str(v or "") for JSON values.
func Str(v any) string {
	if !Truthy(v) {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case bool:
		return "True"
	case json.Number:
		if _, err := strconv.ParseInt(string(x), 10, 64); err == nil {
			return string(x)
		}
		if f, err := x.Float64(); err == nil {
			return floatRepr(f)
		}
		return string(x)
	case float64:
		return floatRepr(x)
	case int:
		return strconv.Itoa(x)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func floatRepr(f float64) string {
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e16 {
		return strconv.FormatFloat(f, 'f', 1, 64)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// Int is Python's int(float(v)), with ok=false where Python raised.
func Int(v any) (int, bool) {
	var f float64
	switch x := v.(type) {
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case json.Number:
		var err error
		f, err = x.Float64()
		if err != nil {
			return 0, false
		}
	case float64:
		f = x
	case int:
		return x, true
	case string:
		var err error
		f, err = strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	switch {
	case math.IsNaN(f) || math.IsInf(f, 0):
		return 0, false
	case f >= math.MaxInt64:
		return math.MaxInt64, true // Python's int is unbounded; callers clamp
	case f <= math.MinInt64:
		return math.MinInt64, true
	}
	return int(f), true
}

// Bool reads an on/off value: real booleans as they are, missing as def,
// numbers by truthiness, and text unless it says false, 0, no or off.
func Bool(v any, def bool) bool {
	switch x := v.(type) {
	case bool:
		return x
	case nil:
		return def
	case json.Number, float64, int:
		return Truthy(x)
	}
	s := strings.ToLower(strings.TrimSpace(Str(v)))
	switch s {
	case "false", "0", "no", "off", "":
		return false
	}
	return true
}

// Cut is Python's s[:n] on code points.
func Cut(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	i := 0
	for pos := range s {
		if i == n {
			return s[:pos]
		}
		i++
	}
	return s
}

// Len is Python's len(s): code points, not bytes.
func Len(s string) int {
	return utf8.RuneCountInString(s)
}

// isPySpace is Python's str.isspace() for one character.
func isPySpace(r rune) bool {
	switch {
	case r >= '\t' && r <= '\r', r >= 0x1c && r <= 0x20, r == 0x85, r == 0xa0, r == 0x1680,
		r >= 0x2000 && r <= 0x200a, r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000:
		return true
	}
	return false
}

// Strip is Python's str.strip() with no argument.
func Strip(s string) string {
	return strings.TrimFunc(s, isPySpace)
}

// IsSpace reports whether r is whitespace to Python.
func IsSpace(r rune) bool { return isPySpace(r) }
