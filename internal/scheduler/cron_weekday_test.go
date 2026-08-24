package scheduler

import (
	"testing"
	"time"
)

func TestWeekdayCronKeepsConfiguredDay(t *testing.T) {
	after := time.Date(2026, time.January, 3, 8, 0, 0, 0, time.UTC)
	next, err := NextCron("0 9 * * 1", "UTC", after)
	if err != nil {
		t.Fatalf("NextCron returned an error: %v", err)
	}
	want := time.Date(2026, time.January, 5, 9, 0, 0, 0, time.UTC)
	if !next.Equal(want) {
		t.Fatalf("next run = %s, want %s", next, want)
	}
}
