package worker

import (
	"context"
	"time"
)

func (a Agent) Heartbeat(ctx context.Context, drain context.CancelFunc) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		drainRequested, err := a.Client.Heartbeat(ctx)
		if err != nil {
			a.Log.Warn("heartbeat", "error", err)
		} else if drainRequested {
			a.Log.Info("worker is draining")
			// Propagate the drain signal to the claim loop: cancel further
			// claim requests while leaving workerCtx alive so in-flight tasks
			// keep running to completion. Idempotent if already draining.
			drain()
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
