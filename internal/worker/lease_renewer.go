package worker

import (
	"context"
	"time"
)

var leaseRenewInterval = 10 * time.Second

func (a Agent) renew(ctx context.Context, attemptID string, done <-chan struct{}, cancel context.CancelFunc) {
	ctx = context.WithoutCancel(ctx)
	tick := time.NewTicker(leaseRenewInterval)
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
				cancel()
				return
			}
		}
	}
}
