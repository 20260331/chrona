package worker

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

type Agent struct {
	Client       *Client
	Handlers     handlers.Registry
	Concurrency  int
	PollInterval time.Duration
	Log          *slog.Logger
	draining     *atomic.Bool
}

func (a Agent) Run(ctx context.Context) error {
	if a.Concurrency < 1 {
		a.Concurrency = 1
	}
	if a.PollInterval <= 0 {
		a.PollInterval = 2 * time.Second
	}
	if a.draining == nil {
		a.draining = new(atomic.Bool)
	}
	if err := a.register(ctx); err != nil {
		return err
	}
	go a.Heartbeat(ctx)
	var wg sync.WaitGroup
	sem := make(chan struct{}, a.Concurrency)
	tick := time.NewTicker(a.PollInterval)
	defer tick.Stop()
	for {
		if a.draining.Load() {
			a.Log.Info("worker draining; waiting for in-flight tasks to finish")
			wg.Wait()
			return nil
		}
		free := a.Concurrency - len(sem)
		if free > 0 {
			claims, err := a.Client.Claim(ctx, free)
			if err != nil {
				a.Log.Error("claim", "error", err)
			}
			for _, claim := range claims {
				// A drain may have been requested between the claim request and
				// its response. A claim returned at this point has only been
				// leased, not started; dropping it leaves the attempt leased
				// with a bounded lease that the control plane's lease-recovery
				// re-queues, so no work is lost — but we must not start a new
				// attempt once the control plane has asked us to drain.
				if a.draining.Load() {
					break
				}
				sem <- struct{}{}
				wg.Add(1)
				go func(c repository.Claim) { defer func() { <-sem; wg.Done() }(); a.execute(ctx, c) }(claim)
			}
		}
		select {
		case <-ctx.Done():
			wg.Wait()
			return nil
		case <-tick.C:
		}
	}
}

func (a Agent) register(ctx context.Context) error {
	backoff := time.Second
	for {
		if err := a.Client.Register(ctx, a.Concurrency); err == nil {
			return nil
		} else {
			a.Log.Warn("worker registration failed; retrying", "error", err, "delay", backoff.String())
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if backoff < 15*time.Second {
			backoff *= 2
			if backoff > 15*time.Second {
				backoff = 15 * time.Second
			}
		}
	}
}
