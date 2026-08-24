package service

import (
	"fmt"
	"time"
)

type LeasePolicy struct {
	Duration       time.Duration
	RenewEvery     time.Duration
	HeartbeatEvery time.Duration
	ShutdownGrace  time.Duration
}

func DefaultLeasePolicy() LeasePolicy {
	return LeasePolicy{Duration: 30 * time.Second, RenewEvery: 10 * time.Second, HeartbeatEvery: 10 * time.Second, ShutdownGrace: 30 * time.Second}
}
func (p LeasePolicy) Validate() error {
	if p.Duration < 5*time.Second {
		return fmt.Errorf("lease duration must be at least 5 seconds")
	}
	if p.RenewEvery <= 0 || p.RenewEvery >= p.Duration {
		return fmt.Errorf("renew interval must be less than lease duration")
	}
	if p.HeartbeatEvery <= 0 {
		return fmt.Errorf("heartbeat interval must be positive")
	}
	return nil
}
