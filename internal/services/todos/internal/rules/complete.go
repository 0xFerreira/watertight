package rules

import "time"

const minimumEffort = time.Minute

func CanComplete(createdAt, now time.Time) bool {
	return now.Sub(createdAt) >= minimumEffort
}
