package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/domain"
)

func TestNextAttemptAtUsesAttemptNumberOnce(t *testing.T) {
	now := time.Date(2026, time.August, 24, 12, 0, 0, 0, time.UTC)
	policy := domain.RetryPolicy{
		InitialBackoffSeconds: 10,
		MaxBackoffSeconds:     45,
		Multiplier:            2,
		JitterRatio:           0,
	}

	for _, test := range []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 1, want: 10 * time.Second},
		{attempt: 2, want: 20 * time.Second},
		{attempt: 3, want: 40 * time.Second},
		{attempt: 4, want: 45 * time.Second},
	} {
		t.Run(fmt.Sprintf("attempt_%d", test.attempt), func(t *testing.T) {
			got := NextAttemptAt(policy, test.attempt, now)
			if delay := got.Sub(now); delay != test.want {
				t.Fatalf("attempt %d delay = %s, want %s", test.attempt, delay, test.want)
			}
		})
	}
}
