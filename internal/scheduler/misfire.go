package scheduler

import (
	"github.com/chrona/chrona/internal/domain"
	"time"
)

func Occurrences(schedule domain.Schedule, now time.Time) ([]time.Time, *time.Time, error) {
	if schedule.NextRunAt == nil {
		return nil, nil, nil
	}
	next := schedule.NextRunAt.UTC()
	if next.After(now.Add(30 * time.Second)) {
		return nil, &next, nil
	}
	if schedule.Kind == "once" {
		return []time.Time{next}, nil, nil
	}
	var due []time.Time
	for !next.After(now.Add(30 * time.Second)) {
		due = append(due, next)
		var err error
		next, err = NextCron(schedule.Expression, schedule.Timezone, next)
		if err != nil {
			return nil, nil, err
		}
		if len(due) > 1000 {
			break
		}
	}
	switch schedule.MisfirePolicy {
	case "skip":
		return nil, &next, nil
	case "run_once":
		if len(due) > 1 {
			due = due[len(due)-1:]
		}
	case "catch_up":
		max := schedule.MaxCatchUpRuns
		if max < 1 {
			max = domain.DefaultMaxCatchUpRuns
		}
		if len(due) > max {
			due = due[:max]
			next = due[len(due)-1]
			var err error
			next, err = NextCron(schedule.Expression, schedule.Timezone, next)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	return due, &next, nil
}
