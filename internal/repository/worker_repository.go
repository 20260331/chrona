package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/id"
)

func (s *Store) RegisterWorker(ctx context.Context, worker domain.Worker) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO workers(id,tenant_id,status,capabilities,max_concurrency,last_heartbeat_at) VALUES($1,$2,'active',$3::text[],$4,now()) ON CONFLICT(id) DO UPDATE SET status='active',capabilities=excluded.capabilities,max_concurrency=excluded.max_concurrency,last_heartbeat_at=now(),updated_at=now()`, worker.ID, worker.TenantID, arrayArg(worker.Capabilities), worker.MaxConcurrency)
	return err
}
func (s *Store) Heartbeat(ctx context.Context, workerID string) (bool, error) {
	var drain bool
	err := s.DB.QueryRowContext(ctx, "UPDATE workers SET last_heartbeat_at=now(),updated_at=now() WHERE id=$1 RETURNING status='draining'", workerID).Scan(&drain)
	if errors.Is(err, sql.ErrNoRows) {
		return false, domain.ErrNotFound
	}
	return drain, err
}
func (s *Store) ListWorkers(ctx context.Context, tenantID string) ([]domain.Worker, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,tenant_id,status,array_to_json(capabilities),max_concurrency,last_heartbeat_at,drain_started_at,created_at,updated_at FROM workers WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Worker
	for rows.Next() {
		var w domain.Worker
		var caps []byte
		var drain sql.NullTime
		if err = rows.Scan(&w.ID, &w.TenantID, &w.Status, &caps, &w.MaxConcurrency, &w.LastHeartbeatAt, &drain, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(caps, &w.Capabilities)
		if drain.Valid {
			w.DrainStartedAt = &drain.Time
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
func (s *Store) SetWorkerStatus(ctx context.Context, tenantID, workerID, status string) error {
	if status != "active" && status != "draining" {
		return fmt.Errorf("invalid worker status")
	}
	res, err := s.DB.ExecContext(ctx, "UPDATE workers SET status=$1,drain_started_at=CASE WHEN $1='draining' THEN now() ELSE NULL END,updated_at=now() WHERE tenant_id=$2 AND id=$3", status, tenantID, workerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type Claim struct {
	Attempt domain.Attempt `json:"attempt"`
	Run     domain.Run     `json:"run"`
	Task    domain.Task    `json:"task"`
}

func (s *Store) Claim(ctx context.Context, tenantID, workerID string, capabilities []string, count int, lease time.Duration) ([]Claim, error) {
	if count < 1 {
		return nil, nil
	}
	var claims []Claim
	err := s.InTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT r.id FROM runs r JOIN tasks t ON t.id=r.task_id WHERE r.tenant_id=$1 AND r.status='pending' AND r.available_at<=now() AND t.enabled=true AND t.required_capabilities <@ $2::text[] AND NOT EXISTS (SELECT 1 FROM workers w WHERE w.id=$3 AND w.status='draining') ORDER BY r.available_at,r.created_at FOR UPDATE SKIP LOCKED LIMIT $4`, tenantID, arrayArg(capabilities), workerID, count)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var runID string
			if err = rows.Scan(&runID); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, runID)
		}
		rows.Close()
		for _, runID := range ids {
			var c Claim
			var err error
			c.Run, err = scanRun(tx.QueryRowContext(ctx, runSelect+" WHERE id=$1", runID))
			if err != nil {
				return err
			}
			c.Task, err = scanTask(tx.QueryRowContext(ctx, taskSelect+" WHERE t.id=$1", c.Run.TaskID))
			if err != nil {
				return err
			}
			c.Attempt = domain.Attempt{ID: id.New(), RunID: runID, Sequence: c.Run.AttemptCount + 1, WorkerID: workerID, Status: "leased", LeaseUntil: time.Now().UTC().Add(lease), CreatedAt: time.Now().UTC()}
			_, err = tx.ExecContext(ctx, "INSERT INTO attempts(id,run_id,sequence,worker_id,status,lease_until) VALUES($1,$2,$3,$4,'leased',now()+$5::interval)", c.Attempt.ID, runID, c.Attempt.Sequence, workerID, lease.String())
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status='leased',attempt_count=attempt_count+1,worker_id=$1,updated_at=now() WHERE id=$2", workerID, runID)
			if err != nil {
				return err
			}
			if err = insertEvent(ctx, tx, runID, "attempt.leased", map[string]any{"attempt_id": c.Attempt.ID, "worker_id": workerID}); err != nil {
				return err
			}
			claims = append(claims, c)
		}
		return nil
	})
	return claims, err
}
func (s *Store) StartAttempt(ctx context.Context, workerID, attemptID string) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE attempts a SET status='running',started_at=now() FROM runs r WHERE a.id=$1 AND a.worker_id=$2 AND a.status='leased' AND a.lease_until>now() AND r.id=a.run_id AND r.status='leased'`, attemptID, workerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	_, err = s.DB.ExecContext(ctx, "UPDATE runs SET status='running',started_at=COALESCE(started_at,now()),updated_at=now() WHERE id=(SELECT run_id FROM attempts WHERE id=$1)", attemptID)
	return err
}
func (s *Store) RenewAttempt(ctx context.Context, workerID, attemptID string, lease time.Duration) (bool, error) {
	res, err := s.DB.ExecContext(ctx, "UPDATE attempts SET lease_until=now()+$1::interval WHERE id=$2 AND worker_id=$3 AND status IN ('leased','running') AND lease_until>now()", lease.String(), attemptID, workerID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}
func (s *Store) CompleteAttempt(ctx context.Context, workerID, attemptID, classification, detail string, result map[string]any, nextAvailable *time.Time) error {
	return s.InTx(ctx, func(tx *sql.Tx) error {
		var runID string
		var max, attempts int
		var status string
		err := tx.QueryRowContext(ctx, `SELECT r.id,r.max_attempts,r.attempt_count,r.status FROM attempts a JOIN runs r ON r.id=a.run_id WHERE a.id=$1 AND a.worker_id=$2 AND a.status IN ('leased','running') AND a.lease_until>now() FOR UPDATE`, attemptID, workerID).Scan(&runID, &max, &attempts, &status)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrConflict
		}
		if err != nil {
			return err
		}
		terminal := "succeeded"
		attemptStatus := "succeeded"
		if classification == "cancelled" || status == domain.RunCancelling {
			terminal = "cancelled"
			attemptStatus = "cancelled"
		} else if classification != "success" {
			attemptStatus = "failed"
			if (classification == "retryable_failure" || classification == "timeout" || classification == "lost") && attempts < max {
				terminal = "retry_wait"
			} else if classification == "retryable_failure" || classification == "timeout" || classification == "lost" {
				terminal = "dead_lettered"
			} else {
				terminal = "failed"
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE attempts SET status=$1,classification=$2,detail=$3,result=$4,finished_at=now(),lease_until=now() WHERE id=$5", attemptStatus, classification, detail, marshal(result), attemptID)
		if err != nil {
			return err
		}
		if terminal == "retry_wait" {
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status='retry_wait',reason=$1,result=$2,available_at=$3,worker_id=NULL,updated_at=now() WHERE id=$4", detail, marshal(result), nextAvailable, runID)
		} else {
			_, err = tx.ExecContext(ctx, "UPDATE runs SET status=$1,reason=$2,result=$3,finished_at=now(),worker_id=NULL,updated_at=now() WHERE id=$4", terminal, detail, marshal(result), runID)
		}
		if err != nil {
			return err
		}
		return insertEvent(ctx, tx, runID, "attempt.completed", map[string]any{"attempt_id": attemptID, "classification": classification, "status": terminal})
	})
}
