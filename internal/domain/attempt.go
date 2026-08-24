package domain

import "time"

type Attempt struct {
	ID             string         `json:"id"`
	RunID          string         `json:"run_id"`
	Sequence       int            `json:"sequence"`
	WorkerID       string         `json:"worker_id"`
	Status         string         `json:"status"`
	LeaseUntil     time.Time      `json:"lease_until"`
	StartedAt      *time.Time     `json:"started_at,omitempty"`
	FinishedAt     *time.Time     `json:"finished_at,omitempty"`
	Classification string         `json:"classification,omitempty"`
	Detail         string         `json:"detail,omitempty"`
	Result         map[string]any `json:"result,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
}
