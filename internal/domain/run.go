package domain

import (
	"fmt"
	"time"
)

const (
	RunPending      = "pending"
	RunLeased       = "leased"
	RunRunning      = "running"
	RunRetryWait    = "retry_wait"
	RunCancelling   = "cancelling"
	RunSucceeded    = "succeeded"
	RunFailed       = "failed"
	RunCancelled    = "cancelled"
	RunDeadLettered = "dead_lettered"
)

type Run struct {
	ID                      string         `json:"id"`
	TenantID                string         `json:"tenant_id"`
	TaskID                  string         `json:"task_id"`
	TaskVersion             int64          `json:"task_version"`
	NominalTime             *time.Time     `json:"nominal_time,omitempty"`
	TriggerType             string         `json:"trigger_type"`
	Status                  string         `json:"status"`
	Reason                  string         `json:"reason"`
	AttemptCount            int            `json:"attempt_count"`
	MaxAttempts             int            `json:"max_attempts"`
	AvailableAt             time.Time      `json:"available_at"`
	StartedAt               *time.Time     `json:"started_at,omitempty"`
	FinishedAt              *time.Time     `json:"finished_at,omitempty"`
	WorkerID                string         `json:"worker_id,omitempty"`
	Result                  map[string]any `json:"result"`
	CancellationRequestedAt *time.Time     `json:"cancellation_requested_at,omitempty"`
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

func (r Run) Terminal() bool {
	return r.Status == RunSucceeded || r.Status == RunFailed || r.Status == RunCancelled || r.Status == RunDeadLettered
}
func CanTransition(from, to string) bool {
	allowed := map[string]map[string]bool{RunPending: {RunLeased: true, RunCancelled: true}, RunLeased: {RunRunning: true, RunPending: true, RunCancelled: true}, RunRunning: {RunSucceeded: true, RunFailed: true, RunRetryWait: true, RunDeadLettered: true, RunCancelling: true, RunPending: true}, RunRetryWait: {RunPending: true, RunCancelled: true}, RunCancelling: {RunCancelled: true, RunPending: true}}
	return allowed[from][to]
}
func (r Run) Transition(to string) error {
	if !CanTransition(r.Status, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidState, r.Status, to)
	}
	return nil
}
