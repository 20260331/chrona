package scheduler

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"log/slog"
	"time"
)

type Recovery struct {
	Store *repository.Store
	Log   *slog.Logger
}

func (r Recovery) Run(ctx context.Context, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		if _, err := r.Store.RecoverExpiredAttempts(ctx); err != nil {
			r.Log.Error("recover attempts", "error", err)
		}
		if _, err := r.Store.PromoteRetryRuns(ctx); err != nil {
			r.Log.Error("promote retries", "error", err)
		}
		if _, err := r.Store.DeleteExpiredIdempotency(ctx); err != nil {
			r.Log.Error("prune idempotency", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
