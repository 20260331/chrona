package domain

import (
	"fmt"
	"time"
)

type Task struct {
	ID                   string            `json:"id"`
	TenantID             string            `json:"tenant_id"`
	Name                 string            `json:"name"`
	Description          string            `json:"description"`
	Enabled              bool              `json:"enabled"`
	Version              int64             `json:"version"`
	Kind                 string            `json:"kind"`
	Payload              map[string]any    `json:"payload"`
	RequiredCapabilities []string          `json:"required_capabilities"`
	ConcurrencyPolicy    string            `json:"concurrency_policy"`
	TimeoutSeconds       int               `json:"timeout_seconds"`
	Labels               map[string]string `json:"labels"`
	Schedule             Schedule          `json:"schedule"`
	Retry                RetryPolicy       `json:"retry"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}

func (t *Task) Normalize() {
	if t.ConcurrencyPolicy == "" {
		t.ConcurrencyPolicy = "allow"
	}
	if t.TimeoutSeconds == 0 {
		t.TimeoutSeconds = 300
	}
	if t.Schedule.Timezone == "" {
		t.Schedule.Timezone = "UTC"
	}
	if t.Schedule.MisfirePolicy == "" {
		t.Schedule.MisfirePolicy = "run_once"
	}
	if t.Schedule.MaxCatchUpRuns == 0 {
		t.Schedule.MaxCatchUpRuns = DefaultMaxCatchUpRuns
	}
	if t.Retry.MaxAttempts == 0 {
		t.Retry = DefaultRetryPolicy()
	}
	if t.Payload == nil {
		t.Payload = map[string]any{}
	}
	if t.Labels == nil {
		t.Labels = map[string]string{}
	}
}
func (t Task) Validate(now time.Time) error {
	if t.Name == "" || len(t.Name) > 128 {
		return fmt.Errorf("name is required and at most 128 characters")
	}
	if t.ConcurrencyPolicy != "allow" && t.ConcurrencyPolicy != "forbid" && t.ConcurrencyPolicy != "replace" {
		return fmt.Errorf("invalid concurrency policy")
	}
	if t.TimeoutSeconds < 1 || t.TimeoutSeconds > 86400 {
		return fmt.Errorf("timeout_seconds must be 1..86400")
	}
	if err := ValidatePayload(t.Kind, t.Payload); err != nil {
		return err
	}
	if err := t.Schedule.Validate(now); err != nil {
		return err
	}
	return t.Retry.Validate()
}
