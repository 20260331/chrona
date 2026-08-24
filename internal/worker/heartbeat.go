package worker

import (
	"context"
	"time"
)

func (a Agent) Heartbeat(ctx context.Context) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		_, err := a.Client.Heartbeat(ctx)
		if err != nil {
			a.Log.Warn("heartbeat", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
