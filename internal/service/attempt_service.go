package service

import (
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/backoff"
	"time"
)

func NextAttemptAt(policy domain.RetryPolicy, attempt int, now time.Time) time.Time {
	return now.Add(backoff.Duration(time.Duration(policy.InitialBackoffSeconds)*time.Second, time.Duration(policy.MaxBackoffSeconds)*time.Second, policy.Multiplier, policy.JitterRatio, attempt+1))
}
