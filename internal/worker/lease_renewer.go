package worker

import (
	"context"
	"time"
)

// leaseResult records how the lease ended for the attempt. leaseLost is set
// when the control plane refused to renew the lease, which means the attempt
// is already terminal server-side and will be marked "lost" by recovery; in
// that case the final completion report must be skipped to preserve the
// lease-loss semantics. A stop signal (the parent context being cancelled)
// is different: the lease is still valid, so the attempt is still "running"
// server-side and the worker must report the final outcome.
type leaseResult struct {
	leaseLost bool
}

func (a Agent) renew(ctx context.Context, attemptID string, done <-chan struct{}, cancel context.CancelFunc, result chan<- leaseResult) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-ctx.Done():
			// Parent (stop signal) cancellation: the lease is still valid, so
			// the caller must report the final outcome. Nothing to signal.
			return
		case <-tick.C:
			ok, err := a.Client.Renew(ctx, attemptID)
			if err != nil || !ok {
				a.Log.Warn("attempt lease lost", "attempt", attemptID, "error", err)
				// Signal lease loss before cancelling the execution context
				// so the executor can skip the final report and let recovery
				// mark the attempt lost.
				if result != nil {
					select {
					case result <- leaseResult{leaseLost: true}:
					default:
					}
				}
				cancel()
				return
			}
		}
	}
}
