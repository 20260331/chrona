package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/id"
)

// MaterializeScheduledRun atomically creates a nominal occurrence and advances
// its schedule cursor. The unique occurrence index protects failover races.
func (s *Store) MaterializeScheduledRun(ctx context.Context, task domain.Task, nominal time.Time, next *time.Time) error {
	return s.InTx(ctx, func(tx *sql.Tx) error {
		var blocked bool
		if task.ConcurrencyPolicy == "forbid" {
			err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM runs WHERE task_id=$1 AND status NOT IN ('succeeded','failed','cancelled','dead_lettered'))", task.ID).Scan(&blocked)
			if err != nil {
				return err
			}
		}
		if !blocked {
			_, err := tx.ExecContext(ctx, `INSERT INTO runs(id,tenant_id,task_id,task_version,nominal_time,trigger_type,status,max_attempts,available_at) VALUES($1,$2,$3,$4,$5,'schedule','pending',$6,now()) ON CONFLICT(task_id,nominal_time) WHERE nominal_time IS NOT NULL DO NOTHING`, id.New(), task.TenantID, task.ID, task.Version, nominal, task.Retry.MaxAttempts)
			if err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE task_schedules SET next_run_at=$1 WHERE task_id=$2 AND next_run_at=$3", next, task.ID, task.Schedule.NextRunAt)
		return err
	})
}
