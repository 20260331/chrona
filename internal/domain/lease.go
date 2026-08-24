package domain

import "time"

type Lease struct {
	OwnerID    string
	Until      time.Time
	Generation int64
}

func (l Lease) Valid(owner string, now time.Time) bool {
	return l.OwnerID == owner && l.Until.After(now)
}
