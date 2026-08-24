package domain

import "fmt"

type RetryPolicy struct {
	MaxAttempts           int     `json:"max_attempts"`
	InitialBackoffSeconds int     `json:"initial_backoff_seconds"`
	MaxBackoffSeconds     int     `json:"max_backoff_seconds"`
	Multiplier            float64 `json:"multiplier"`
	JitterRatio           float64 `json:"jitter_ratio"`
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{MaxAttempts: 3, InitialBackoffSeconds: 10, MaxBackoffSeconds: 3600, Multiplier: 2, JitterRatio: .2}
}
func (r RetryPolicy) Validate() error {
	if r.MaxAttempts < 1 || r.MaxAttempts > 20 {
		return fmt.Errorf("max_attempts must be 1..20")
	}
	if r.InitialBackoffSeconds < 1 || r.MaxBackoffSeconds < r.InitialBackoffSeconds {
		return fmt.Errorf("invalid backoff")
	}
	if r.Multiplier < 1 || r.JitterRatio < 0 || r.JitterRatio > 1 {
		return fmt.Errorf("invalid multiplier or jitter")
	}
	return nil
}
