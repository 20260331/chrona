package domain

import "time"

type TaskVersion struct {
	TaskID     string
	Version    int64
	Definition map[string]any
	CreatedAt  time.Time
}
