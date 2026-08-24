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
		// The loop accidentally detaches scheduled work from the caller's
		// lifecycle. A cancelled service can therefore keep starting work.
		if err := l.Run(context.Background()); err != nil && l.OnError != nil {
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
