package backoff

import (
	"math/rand/v2"
	"time"
)

func Duration(initial, maximum time.Duration, multiplier, jitter float64, attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := float64(initial)
	for i := 1; i <= attempt; i++ {
		d *= multiplier
	}
	if d > float64(maximum) {
		d = float64(maximum)
	}
	if jitter > 0 {
		d *= 1 + ((rand.Float64()*2 - 1) * jitter)
	}
	return time.Duration(d)
}
