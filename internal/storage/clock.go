package storage

import "time"

// Now is the current time as Unix seconds with a fraction, the form every
// timestamp in the state database has always used.
func Now() float64 {
	return float64(time.Now().UnixNano()) / 1e9
}
