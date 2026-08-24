package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/chrona/chrona/internal/domain"
)

func arrayArg(values []string) string { return "{" + strings.Join(values, ",") + "}" }

func (s *Store) CreateTask(ctx context.Context, task domain.Task) error {
	return s.InTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO tasks(id,tenant_id,name,description,enabled,version,kind,payload,required_capabilities,concurrency_policy,timeout_seconds,labels) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9::text[],$10,$11,$12)`, task.ID, task.TenantID, task.Name, task.Description, task.Enabled, task.Version, task.Kind, marshal(task.Payload), arrayArg(task.RequiredCapabilities), task.ConcurrencyPolicy, task.TimeoutSeconds, marshal(task.Labels))
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO task_schedules(task_id,kind,expression,at_time,timezone,next_run_at,misfire_policy,max_catch_up_runs) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, task.ID, task.Schedule.Kind, nullableString(task.Schedule.Expression), task.Schedule.At, task.Schedule.Timezone, task.Schedule.NextRunAt, task.Schedule.MisfirePolicy, task.Schedule.MaxCatchUpRuns)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO task_retry_policies(task_id,max_attempts,initial_backoff_seconds,max_backoff_seconds,multiplier,jitter_ratio) VALUES($1,$2,$3,$4,$5,$6)`, task.ID, task.Retry.MaxAttempts, task.Retry.InitialBackoffSeconds, task.Retry.MaxBackoffSeconds, task.Retry.Multiplier, task.Retry.JitterRatio)
		if err != nil {
			return err
		}
		definition, _ := json.Marshal(task)
		_, err = tx.ExecContext(ctx, "INSERT INTO task_versions(task_id,version,definition) VALUES($1,$2,$3)", task.ID, task.Version, definition)
		return err
	})
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func (s *Store) GetTask(ctx context.Context, tenantID, id string) (domain.Task, error) {
	return scanTask(s.DB.QueryRowContext(ctx, taskSelect+" WHERE t.tenant_id=$1 AND t.id=$2 AND t.deleted_at IS NULL", tenantID, id))
}
func (s *Store) GetTaskByName(ctx context.Context, tenantID, name string) (domain.Task, error) {
	return scanTask(s.DB.QueryRowContext(ctx, taskSelect+" WHERE t.tenant_id=$1 AND t.name=$2 AND t.deleted_at IS NULL", tenantID, name))
}
func (s *Store) ListTasks(ctx context.Context, tenantID string, limit int, cursor string) ([]domain.Task, string, error) {
	if limit <= 0 {
		limit = 50
	}
	args := []any{tenantID, limit + 1}
	where := " WHERE t.tenant_id=$1 AND t.deleted_at IS NULL"
	if cursor != "" {
		where += " AND t.id < $3"
		args = append(args, cursor)
	}
	rows, err := s.DB.QueryContext(ctx, taskSelect+where+" ORDER BY t.id DESC LIMIT $2", args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var out []domain.Task
	for rows.Next() {
		t, e := scanTask(rows)
		if e != nil {
			return nil, "", e
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		next = out[limit-1].ID
		out = out[:limit]
	}
	return out, next, nil
}
func (s *Store) UpdateTask(ctx context.Context, task domain.Task, expected int64) error {
	return s.InTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE tasks SET description=$1,enabled=$2,version=version+1,kind=$3,payload=$4,required_capabilities=$5::text[],concurrency_policy=$6,timeout_seconds=$7,labels=$8,updated_at=now() WHERE tenant_id=$9 AND id=$10 AND version=$11 AND deleted_at IS NULL`, task.Description, task.Enabled, task.Kind, marshal(task.Payload), arrayArg(task.RequiredCapabilities), task.ConcurrencyPolicy, task.TimeoutSeconds, marshal(task.Labels), task.TenantID, task.ID, expected)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return domain.ErrConflict
		}
		task.Version = expected + 1
		_, err = tx.ExecContext(ctx, `UPDATE task_schedules SET kind=$1,expression=$2,at_time=$3,timezone=$4,next_run_at=$5,misfire_policy=$6,max_catch_up_runs=$7 WHERE task_id=$8`, task.Schedule.Kind, nullableString(task.Schedule.Expression), task.Schedule.At, task.Schedule.Timezone, task.Schedule.NextRunAt, task.Schedule.MisfirePolicy, task.Schedule.MaxCatchUpRuns, task.ID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE task_retry_policies SET max_attempts=$1,initial_backoff_seconds=$2,max_backoff_seconds=$3,multiplier=$4,jitter_ratio=$5 WHERE task_id=$6`, task.Retry.MaxAttempts, task.Retry.InitialBackoffSeconds, task.Retry.MaxBackoffSeconds, task.Retry.Multiplier, task.Retry.JitterRatio, task.ID)
		if err != nil {
			return err
		}
		d, _ := json.Marshal(task)
		_, err = tx.ExecContext(ctx, "INSERT INTO task_versions(task_id,version,definition) VALUES($1,$2,$3)", task.ID, task.Version, d)
		return err
	})
}
func (s *Store) SetTaskEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	res, err := s.DB.ExecContext(ctx, "UPDATE tasks SET enabled=$1,updated_at=now() WHERE tenant_id=$2 AND id=$3 AND deleted_at IS NULL", enabled, tenantID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (s *Store) DeleteTask(ctx context.Context, tenantID, id string, cancelPending bool) error {
	return s.InTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE tasks SET enabled=false,deleted_at=now(),updated_at=now() WHERE tenant_id=$1 AND id=$2 AND deleted_at IS NULL", tenantID, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return domain.ErrNotFound
		}
		if cancelPending {
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status='cancelled',finished_at=now(),reason='task deleted' WHERE task_id=$1 AND status IN ('pending','retry_wait')", id)
		}
		return err
	})
}

const taskSelect = `SELECT t.id,t.tenant_id,t.name,t.description,t.enabled,t.version,t.kind,t.payload,array_to_json(t.required_capabilities),t.concurrency_policy,t.timeout_seconds,t.labels,s.kind,s.expression,s.at_time,s.timezone,s.next_run_at,s.misfire_policy,s.max_catch_up_runs,r.max_attempts,r.initial_backoff_seconds,r.max_backoff_seconds,r.multiplier,r.jitter_ratio,t.created_at,t.updated_at FROM tasks t JOIN task_schedules s ON s.task_id=t.id JOIN task_retry_policies r ON r.task_id=t.id`

type scanner interface{ Scan(...any) error }

func scanTask(row scanner) (domain.Task, error) {
	var t domain.Task
	var payload, caps, labels []byte
	var at, next sql.NullTime
	var expression sql.NullString
	err := row.Scan(&t.ID, &t.TenantID, &t.Name, &t.Description, &t.Enabled, &t.Version, &t.Kind, &payload, &caps, &t.ConcurrencyPolicy, &t.TimeoutSeconds, &labels, &t.Schedule.Kind, &expression, &at, &t.Schedule.Timezone, &next, &t.Schedule.MisfirePolicy, &t.Schedule.MaxCatchUpRuns, &t.Retry.MaxAttempts, &t.Retry.InitialBackoffSeconds, &t.Retry.MaxBackoffSeconds, &t.Retry.Multiplier, &t.Retry.JitterRatio, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return t, domain.ErrNotFound
	}
	if err != nil {
		return t, err
	}
	t.Payload = decodeMap(payload)
	_ = json.Unmarshal(caps, &t.RequiredCapabilities)
	t.Labels = decodeLabels(labels)
	t.Schedule.Expression = expression.String
	if at.Valid {
		t.Schedule.At = &at.Time
	}
	if next.Valid {
		t.Schedule.NextRunAt = &next.Time
	}
	return t, nil
}
func (s *Store) DueTasks(ctx context.Context, shard, shardCount int, limit int) ([]domain.Task, error) {
	q := taskSelect + ` WHERE t.enabled=true AND t.deleted_at IS NULL AND s.next_run_at <= now() + interval '30 seconds' AND mod(abs(hashtext(t.id::text)), $1) = $2 ORDER BY s.next_run_at LIMIT $3`
	rows, err := s.DB.QueryContext(ctx, q, shardCount, shard, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Task
	for rows.Next() {
		t, e := scanTask(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) AdvanceSchedule(ctx context.Context, taskID string, old, next *time.Time) error {
	_, err := s.DB.ExecContext(ctx, "UPDATE task_schedules SET next_run_at=$1 WHERE task_id=$2 AND next_run_at IS NOT DISTINCT FROM $3", next, taskID, old)
	return err
}
func (s *Store) ListEnabledTasks(ctx context.Context, tenantID string) ([]domain.Task, error) {
	rows, err := s.DB.QueryContext(ctx, taskSelect+" WHERE t.tenant_id=$1 AND t.enabled=true AND t.deleted_at IS NULL ORDER BY t.name", tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}
