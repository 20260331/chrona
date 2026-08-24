package metrics

import "sync/atomic"

type Counters struct {
	Scheduled        atomic.Uint64
	LeaseExpired     atomic.Uint64
	Retries          atomic.Uint64
	Cancellations    atomic.Uint64
	WorkerHeartbeats atomic.Uint64
	APIAuthFailures  atomic.Uint64
}

func (c *Counters) Snapshot() map[string]uint64 {
	return map[string]uint64{"scheduled": c.Scheduled.Load(), "lease_expired": c.LeaseExpired.Load(), "retries": c.Retries.Load(), "cancellations": c.Cancellations.Load(), "worker_heartbeats": c.WorkerHeartbeats.Load(), "api_auth_failures": c.APIAuthFailures.Load()}
}
