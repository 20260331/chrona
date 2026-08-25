package scheduler

import (
	"context"
	"log/slog"
	"time"
)

type Engine struct {
	Shards       ShardManager
	Materializer Materializer
	Log          *slog.Logger
	Interval     time.Duration
}

func (e Engine) Run(ctx context.Context) {
	if e.Interval <= 0 {
		e.Interval = 5 * time.Second
	}
	tick := time.NewTicker(e.Interval)
	defer tick.Stop()
	for {
		// Check for cancellation before starting a new round of work so a
		// service already in its shutdown flow does not kick off another pass.
		select {
		case <-ctx.Done():
			// Release is cleanup after cancellation: ctx is already done, so use
			// a fresh context to ensure the shard release reaches the DB.
			_ = e.Shards.Store.ReleaseOwnerShards(context.Background(), e.Shards.Owner)
			return
		default:
		}
		owned, err := e.Shards.Owned(ctx)
		if err != nil {
			e.Log.Error("acquire scheduler shards", "error", err)
		} else {
			for _, shard := range owned {
				// Propagate the same context so materialization honors
				// cancellation and does not outlive shutdown.
				if _, err = e.Materializer.ProcessShard(ctx, shard); err != nil {
					e.Log.Error("materialize due runs", "shard", shard, "error", err)
				}
			}
		}
		select {
		case <-ctx.Done():
			// Release is cleanup after cancellation: ctx is already done, so
			// use a fresh context to ensure the shard release reaches the DB.
			_ = e.Shards.Store.ReleaseOwnerShards(context.Background(), e.Shards.Owner)
			return
		case <-tick.C:
		}
	}
}
