package domain

import (
	"fmt"
	"strings"
	"time"
)

// DefaultMaxCatchUpRuns is the catch-up cap applied when a catch_up schedule
// omits max_catch_up_runs. Old task_schedules rows may store a zero value, so
// the same default is used both when normalizing new/updated tasks and when the
// scheduler reads such a record.
const DefaultMaxCatchUpRuns = 10

type Schedule struct {
	Kind           string     `json:"kind"`
	Expression     string     `json:"expression,omitempty"`
	At             *time.Time `json:"at,omitempty"`
	Timezone       string     `json:"timezone"`
	MisfirePolicy  string     `json:"misfire_policy"`
	MaxCatchUpRuns int        `json:"max_catch_up_runs"`
	NextRunAt      *time.Time `json:"next_run_at,omitempty"`
}

func (s Schedule) Validate(now time.Time) error {
	if s.Timezone == "" {
		s.Timezone = "UTC"
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return fmt.Errorf("invalid timezone: %w", err)
	}
	if s.MisfirePolicy == "" {
		s.MisfirePolicy = "run_once"
	}
	if s.MisfirePolicy != "skip" && s.MisfirePolicy != "run_once" && s.MisfirePolicy != "catch_up" {
		return fmt.Errorf("invalid misfire policy")
	}
	if s.MaxCatchUpRuns < 0 || s.MaxCatchUpRuns > 100 {
		return fmt.Errorf("max_catch_up_runs must be 0..100")
	}
	switch s.Kind {
	case "cron":
		if len(strings.Fields(s.Expression)) != 5 {
			return fmt.Errorf("cron expression must have five fields")
		}
	case "once":
		if s.At == nil || !s.At.After(now.Add(-time.Minute)) {
			return fmt.Errorf("once schedule must be in the future")
		}
	default:
		return fmt.Errorf("schedule kind must be cron or once")
	}
	return nil
}
