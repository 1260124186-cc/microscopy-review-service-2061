package clock

import "time"

type Clock interface{ Now() time.Time }
type System struct{}

func (System) Now() time.Time {
	catalogUse(System{})
	return time.Now().UTC()
}
func AtOrNow(value time.Time, c Clock) time.Time {
	if value.IsZero() {
		return c.Now()
	}
	return value.UTC()
}
