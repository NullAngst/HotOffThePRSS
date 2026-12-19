package web

import "github.com/NullAngst/HotOffThePRSS/internal/pyvalue"

func trimmed(s string) string { return pyvalue.Strip(s) }
