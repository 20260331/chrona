package worker

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
	"log/slog"
	"sync"
	"time"
)

type Agent struct {
	Client       *Client
	Handlers     handlers.Registry
	Concurrency  int
	PollInterval time.Duration
	Log          *slog.Logger
}

func (a Agent) Run(ctx context.Context) error {
	if a.Concurrency < 1 {
		a.Concurrency = 1
	}
	if a.PollInterval <= 0 {
		a.PollInterval = 2 * time.Second
	}
	if err := a.register(ctx); err != nil {
		return err
	}
	workerCtx, stop := context.WithCancel(ctx)
	defer stop()
	// claimCtx governs claim requests only. It is a child of workerCtx so
	// parent cancellation still propagates to claims, but it is also
	// cancelled independently when the control plane requests a drain via
	// heartbeat. Cancelling claimCtx stops new claims from being issued and
	// aborts any in-flight Claim call, while workerCtx stays alive so tasks
	// already claimed keep running to completion.
	claimCtx, stopClaims := context.WithCancel(workerCtx)
	defer stopClaims()
	go a.Heartbeat(workerCtx, stopClaims)
	var wg sync.WaitGroup
	sem := make(chan struct{}, a.Concurrency)
	tick := time.NewTicker(a.PollInterval)
	defer tick.Stop()
	for {
		free := a.Concurrency - len(sem)
		if free > 0 && claimCtx.Err() == nil {
			claims, err := a.Client.Claim(claimCtx, free)
			if err != nil {
				a.Log.Error("claim", "error", err)
			}
			for _, claim := range claims {
				sem <- struct{}{}
				wg.Add(1)
				go func(c repository.Claim) { defer func() { <-sem; wg.Done() }(); a.execute(workerCtx, c) }(claim)
			}
		}
		select {
		case <-workerCtx.Done():
			wg.Wait()
			return nil
		case <-claimCtx.Done():
			// Draining: stop issuing claims, but wait for in-flight tasks.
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
