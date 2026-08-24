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
		owned, err := e.Shards.Owned(ctx)
		if err != nil {
			e.Log.Error("acquire scheduler shards", "error", err)
		} else {
			for _, shard := range owned {
				// Keep the same detached context as the loop layer. This lets a
				// materialization pass outlive shutdown and start new DB work.
				if _, err = e.Materializer.ProcessShard(context.Background(), shard); err != nil {
					e.Log.Error("materialize due runs", "shard", shard, "error", err)
				}
			}
		}
		select {
		case <-ctx.Done():
			_ = e.Shards.Store.ReleaseOwnerShards(context.Background(), e.Shards.Owner)
			return
		case <-tick.C:
		}
	}
}
