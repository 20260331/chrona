package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoopDoesNotRunAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var calls atomic.Int32
	started := make(chan struct{})
	loop := Loop{
		Interval: time.Millisecond,
		Run: func(got context.Context) error {
			calls.Add(1)
			close(started)
			if got.Err() == nil {
				return errors.New("run received a live context after cancellation")
			}
			return nil
		},
	}

	done := make(chan struct{})
	go func() {
		loop.Start(ctx)
		close(done)
	}()

	select {
	case <-started:
		t.Fatalf("scheduler started work after its context was cancelled")
	case <-time.After(50 * time.Millisecond):
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after cancellation")
	}
	if got := calls.Load(); got != 0 {
		t.Fatalf("run calls after cancellation = %d, want 0", got)
	}
}
