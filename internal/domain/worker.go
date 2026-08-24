package domain

import "time"

type Worker struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Status          string     `json:"status"`
	Capabilities    []string   `json:"capabilities"`
	MaxConcurrency  int        `json:"max_concurrency"`
	LastHeartbeatAt time.Time  `json:"last_heartbeat_at"`
	DrainStartedAt  *time.Time `json:"drain_started_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
