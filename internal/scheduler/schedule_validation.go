package scheduler

import (
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"time"
)

func ValidateSchedule(schedule domain.Schedule, now time.Time) error {
	if err := schedule.Validate(now); err != nil {
		return err
	}
	switch schedule.Kind {
	case "cron":
		_, err := NextCron(schedule.Expression, schedule.Timezone, now)
		return err
	case "once":
		if schedule.At == nil {
			return fmt.Errorf("once schedule has no time")
		}
		if schedule.At.Before(now.Add(-time.Minute)) {
			return fmt.Errorf("once schedule is stale")
		}
	}
	return nil
}
func FirstOccurrence(schedule domain.Schedule, now time.Time) (time.Time, error) {
	switch schedule.Kind {
	case "cron":
		return NextCron(schedule.Expression, schedule.Timezone, now)
	case "once":
		if schedule.At == nil {
			return time.Time{}, fmt.Errorf("once schedule has no time")
		}
		return schedule.At.UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("unknown schedule kind")
	}
}
func IsDue(schedule domain.Schedule, now time.Time, lookAhead time.Duration) bool {
	return schedule.NextRunAt != nil && !schedule.NextRunAt.After(now.Add(lookAhead))
}
func NextAfter(schedule domain.Schedule, nominal time.Time) (*time.Time, error) {
	if schedule.Kind == "once" {
		return nil, nil
	}
	value, err := NextCron(schedule.Expression, schedule.Timezone, nominal)
	if err != nil {
		return nil, err
	}
	return &value, nil
}
func ScheduleDescription(schedule domain.Schedule) string {
	if schedule.Kind == "once" && schedule.At != nil {
		return "once at " + schedule.At.UTC().Format(time.RFC3339)
	}
	return schedule.Expression + " [" + schedule.Timezone + "]"
}
