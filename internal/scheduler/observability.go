package scheduler

import (
	"github.com/chrona/chrona/internal/domain"
	"time"
)

type Snapshot struct {
	At           time.Time `json:"at"`
	OwnedShards  []int     `json:"owned_shards"`
	DueTasks     int       `json:"due_tasks"`
	Materialized int       `json:"materialized"`
	LastError    string    `json:"last_error,omitempty"`
}

func NewSnapshot(shards []int) Snapshot {
	return Snapshot{At: time.Now().UTC(), OwnedShards: append([]int(nil), shards...)}
}
func TaskLag(task domain.Task, now time.Time) time.Duration {
	if task.Schedule.NextRunAt == nil || task.Schedule.NextRunAt.After(now) {
		return 0
	}
	return now.Sub(*task.Schedule.NextRunAt)
}
func RunDelay(run domain.Run, now time.Time) time.Duration {
	if run.Status != "pending" && run.Status != "retry_wait" {
		return 0
	}
	if run.AvailableAt.After(now) {
		return 0
	}
	return now.Sub(run.AvailableAt)
}
func ErrorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
