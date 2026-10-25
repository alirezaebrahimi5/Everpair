// Package clock defines "now" and "today" for the app. The first market is Iran, so the
// calendar day follows Tehran time unless APP_TZ says otherwise.
package clock

import (
	"os"
	"time"
	_ "time/tzdata" // embedded zone data so this works in minimal containers
)

var Location = func() *time.Location {
	name := os.Getenv("APP_TZ")
	if name == "" {
		name = "Asia/Tehran"
	}
	if loc, err := time.LoadLocation(name); err == nil {
		return loc
	}
	return time.UTC
}()

func Now() time.Time { return time.Now().In(Location) }

// Today returns the current calendar date in the app's time zone, as midnight UTC.
func Today() time.Time {
	t := Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
