package scheduler

import (
	"context"
	"time"
)

type Loop struct {
	Interval time.Duration
	Run      func(context.Context) error
	OnError  func(error)
}

func (l Loop) Start(ctx context.Context) {
	if l.Interval <= 0 {
		l.Interval = time.Second
	}
	ticker := time.NewTicker(l.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		// Propagate the caller's context so a cancelled service stops starting
		// new work and downstream calls see the same cancellation state.
		if err := l.Run(ctx); err != nil && l.OnError != nil {
			l.OnError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func Once(ctx context.Context, run func(context.Context) error) error { return run(ctx) }
func Until(ctx context.Context, interval time.Duration, predicate func() bool, run func(context.Context) error) error {
	for !predicate() {
		if err := run(ctx); err != nil {
			return err
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}
func Backpressure(depth, limit int) bool { return limit > 0 && depth >= limit }
