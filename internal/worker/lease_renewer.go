package worker

import (
	"context"
	"time"
)

func (a Agent) renew(ctx context.Context, attemptID string, done <-chan struct{}, cancel context.CancelFunc) {
	interval := a.RenewInterval
	if interval <= 0 {
		interval = 10 * time.Second
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-ctx.Done():
			return
		case <-tick.C:
			ok, err := a.Client.Renew(ctx, attemptID)
			if err != nil || !ok {
				a.Log.Warn("attempt lease lost", "attempt", attemptID, "error", err)
				return
			}
		}
	}
}
