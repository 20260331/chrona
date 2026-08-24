package scheduler

import (
	"testing"
	"time"

	"github.com/chrona/chrona/internal/domain"
)

func TestCatchUpUsesDefaultLimitForNewTasks(t *testing.T) {
	task := domain.Task{Schedule: domain.Schedule{MisfirePolicy: "catch_up"}}
	task.Normalize()
	if task.Schedule.MaxCatchUpRuns != 10 {
		t.Fatalf("new task default max_catch_up_runs = %d, want 10", task.Schedule.MaxCatchUpRuns)
	}
}

func TestCatchUpUsesDefaultLimitForStoredSchedules(t *testing.T) {
	now := time.Date(2026, time.August, 24, 12, 10, 0, 0, time.UTC)
	first := now.Add(-10 * time.Minute)
	schedule := domain.Schedule{
		Kind:          "cron",
		Expression:    "* * * * *",
		Timezone:      "UTC",
		MisfirePolicy: "catch_up",
		NextRunAt:     &first,
	}
	occurrences, next, err := Occurrences(schedule, now)
	if err != nil {
		t.Fatalf("Occurrences() error = %v", err)
	}
	if len(occurrences) != 10 {
		t.Fatalf("Occurrences() returned %d runs, want 10", len(occurrences))
	}
	if next == nil || !next.Equal(now) {
		t.Fatalf("Occurrences() next = %v, want %v", next, now)
	}
}
