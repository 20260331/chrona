package scheduler

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type Materializer struct {
	Store      *repository.Store
	ShardCount int
}

func (m Materializer) ProcessShard(ctx context.Context, shard int) (int, error) {
	tasks, err := m.Store.DueTasks(ctx, shard, m.ShardCount, 100)
	if err != nil {
		return 0, err
	}
	created := 0
	now := time.Now().UTC()
	for _, task := range tasks {
		occurrences, next, err := Occurrences(task.Schedule, now)
		if err != nil {
			return created, err
		}
		if len(occurrences) == 0 {
			if err = m.Store.AdvanceSchedule(ctx, task.ID, task.Schedule.NextRunAt, next); err != nil {
				return created, err
			}
			continue
		}
		for i, nominal := range occurrences {
			follow := next
			if i < len(occurrences)-1 {
				n, err := NextCron(task.Schedule.Expression, task.Schedule.Timezone, nominal)
				if err != nil {
					return created, err
				}
				follow = &n
			}
			if err = m.Store.MaterializeScheduledRun(ctx, task, nominal, follow); err != nil {
				return created, err
			}
			task.Schedule.NextRunAt = follow
			created++
		}
	}
	return created, nil
}
