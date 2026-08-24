package domain

import (
	"testing"
	"time"
)

func TestScheduleValidateRejectsUnknownTimezone(t *testing.T) {
	schedule := Schedule{
		Kind:           "cron",
		Expression:     "0 * * * *",
		Timezone:       "Asia/Tokyoo",
		MisfirePolicy:  "run_once",
		MaxCatchUpRuns: 10,
	}

	if err := schedule.Validate(time.Date(2026, time.August, 24, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("expected an unknown timezone to be rejected")
	}
}
