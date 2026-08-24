package scheduler

import (
	"testing"
	"time"
)

func TestNextCronRejectsUnknownTimezone(t *testing.T) {
	_, err := NextCron("0 * * * *", "Asia/Tokyoo", time.Date(2026, time.August, 24, 0, 30, 0, 0, time.UTC))
	if err == nil {
		t.Fatal("expected an unknown timezone to be rejected")
	}
}
