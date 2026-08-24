package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/id"
)

func (s *Store) CreateRun(ctx context.Context, run domain.Run) (domain.Run, error) {
	if run.ID == "" {
		run.ID = id.New()
	}
	if run.Status == "" {
		run.Status = domain.RunPending
	}
	if run.TriggerType == "" {
		run.TriggerType = "manual"
	}
	if run.AvailableAt.IsZero() {
		run.AvailableAt = time.Now().UTC()
	}
	if run.Result == nil {
		run.Result = map[string]any{}
	}
	err := s.InTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO runs(id,tenant_id,task_id,task_version,nominal_time,trigger_type,status,reason,attempt_count,max_attempts,available_at,result) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, run.ID, run.TenantID, run.TaskID, run.TaskVersion, run.NominalTime, run.TriggerType, run.Status, run.Reason, run.AttemptCount, run.MaxAttempts, run.AvailableAt, marshal(run.Result))
		if err != nil {
			return err
		}
		return insertEvent(ctx, tx, run.ID, "run.created", map[string]any{"trigger_type": run.TriggerType})
	})
	if err != nil {
		return run, err
	}
	return s.GetRun(ctx, run.TenantID, run.ID)
}

func (s *Store) GetRun(ctx context.Context, tenantID, runID string) (domain.Run, error) {
	return scanRun(s.DB.QueryRowContext(ctx, runSelect+" WHERE tenant_id=$1 AND id=$2", tenantID, runID))
}
func (s *Store) ListRuns(ctx context.Context, tenantID, taskID, status string, limit int, cursor string) ([]domain.Run, string, error) {
	if limit <= 0 {
		limit = 50
	}
	q := runSelect + " WHERE tenant_id=$1"
	args := []any{tenantID}
	n := 2
	if taskID != "" {
		q += fmt.Sprintf(" AND task_id=$%d", n)
		args = append(args, taskID)
		n++
	}
	if status != "" {
		q += fmt.Sprintf(" AND status=$%d", n)
		args = append(args, status)
		n++
	}
	if cursor != "" {
		q += fmt.Sprintf(" AND id < $%d", n)
		args = append(args, cursor)
		n++
	}
	q += fmt.Sprintf(" ORDER BY id DESC LIMIT $%d", n)
	args = append(args, limit+1)
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var out []domain.Run
	for rows.Next() {
		r, e := scanRun(rows)
		if e != nil {
			return nil, "", e
		}
		out = append(out, r)
	}
	if err = rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		next = out[limit-1].ID
		out = out[:limit]
	}
	return out, next, nil
}
func (s *Store) CancelRun(ctx context.Context, tenantID, runID string) (domain.Run, error) {
	err := s.InTx(ctx, func(tx *sql.Tx) error {
		var status string
		err := tx.QueryRowContext(ctx, "SELECT status FROM runs WHERE tenant_id=$1 AND id=$2 FOR UPDATE", tenantID, runID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == domain.RunPending || status == domain.RunRetryWait {
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status='cancelled',reason='cancelled by operator',finished_at=now(),updated_at=now(),cancellation_requested_at=now() WHERE id=$1", runID)
			if err == nil {
				err = insertEvent(ctx, tx, runID, "run.cancelled", map[string]any{"mode": "immediate"})
			}
			return err
		}
		if status == domain.RunLeased || status == domain.RunRunning {
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status='cancelling',cancellation_requested_at=now(),updated_at=now() WHERE id=$1", runID)
			if err == nil {
				err = insertEvent(ctx, tx, runID, "run.cancellation_requested", map[string]any{})
			}
			return err
		}
		return domain.ErrConflict
	})
	if err != nil {
		return domain.Run{}, err
	}
	return s.GetRun(ctx, tenantID, runID)
}
func (s *Store) RequeueRun(ctx context.Context, tenantID, runID, reason string) (domain.Run, error) {
	old, err := s.GetRun(ctx, tenantID, runID)
	if err != nil {
		return domain.Run{}, err
	}
	if !old.Terminal() {
		return domain.Run{}, domain.ErrConflict
	}
	newRun := domain.Run{ID: id.New(), TenantID: tenantID, TaskID: old.TaskID, TaskVersion: old.TaskVersion, TriggerType: "requeue", Status: domain.RunPending, MaxAttempts: old.MaxAttempts, Reason: reason, AvailableAt: time.Now().UTC()}
	return s.CreateRun(ctx, newRun)
}

const runSelect = `SELECT id,tenant_id,task_id,task_version,nominal_time,trigger_type,status,reason,attempt_count,max_attempts,available_at,started_at,finished_at,COALESCE(worker_id,''),result,cancellation_requested_at,created_at,updated_at FROM runs`

func scanRun(row scanner) (domain.Run, error) {
	var r domain.Run
	var nominal, started, finished, cancel sql.NullTime
	var raw []byte
	err := row.Scan(&r.ID, &r.TenantID, &r.TaskID, &r.TaskVersion, &nominal, &r.TriggerType, &r.Status, &r.Reason, &r.AttemptCount, &r.MaxAttempts, &r.AvailableAt, &started, &finished, &r.WorkerID, &raw, &cancel, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return r, domain.ErrNotFound
	}
	if err != nil {
		return r, err
	}
	if nominal.Valid {
		r.NominalTime = &nominal.Time
	}
	if started.Valid {
		r.StartedAt = &started.Time
	}
	if finished.Valid {
		r.FinishedAt = &finished.Time
	}
	if cancel.Valid {
		r.CancellationRequestedAt = &cancel.Time
	}
	r.Result = decodeMap(raw)
	return r, nil
}

func insertEvent(ctx context.Context, tx *sql.Tx, runID, typ string, data map[string]any) error {
	var seq int
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(max(sequence),0)+1 FROM run_events WHERE run_id=$1", runID).Scan(&seq); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO run_events(id,run_id,sequence,type,data) VALUES($1,$2,$3,$4,$5)", id.New(), runID, seq, typ, marshal(data))
	return err
}
