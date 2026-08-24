package scheduler

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type ShardManager struct {
	Store *repository.Store
	Owner string
	Count int
	Lease time.Duration
}

func (m ShardManager) Owned(ctx context.Context) ([]int, error) {
	var out []int
	for shard := 0; shard < m.Count; shard++ {
		ok, err := m.Store.AcquireShard(ctx, shard, m.Owner, m.Lease)
		if err != nil {
			return out, err
		}
		if ok {
			out = append(out, shard)
		}
	}
	return out, nil
}
