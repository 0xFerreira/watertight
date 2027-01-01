package rules

import "time"

const firstDelayDays = 8

// CanPostpone halves what each delay may ask for, until there is nothing left: 8 days, 4, 2, 1.
func CanPostpone(now, to time.Time, delays int) bool {
	limit := now.AddDate(0, 0, firstDelayDays>>delays)
	return to.After(now) && !to.After(limit)
}
