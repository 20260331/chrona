package repository

import (
	"context"
	"time"
)

func (s *Store) RecoverExpiredAttempts(ctx context.Context) (int, error) {
	res, err := s.DB.ExecContext(ctx, `WITH expired AS (UPDATE attempts SET status='lost',finished_at=now(),classification='lost',detail='lease expired' WHERE status IN ('leased','running') AND lease_until<=now() RETURNING run_id) UPDATE runs SET status=CASE WHEN attempt_count < max_attempts THEN 'pending' ELSE 'dead_lettered' END,available_at=now(),worker_id=NULL,reason='worker lease expired',updated_at=now() WHERE id IN (SELECT run_id FROM expired) AND status IN ('leased','running')`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
func (s *Store) PromoteRetryRuns(ctx context.Context) (int, error) {
	res, err := s.DB.ExecContext(ctx, "UPDATE runs SET status='pending',updated_at=now() WHERE status='retry_wait' AND available_at<=now()")
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
func (s *Store) ExpireWorker(ctx context.Context, after time.Duration) (int, error) {
	res, err := s.DB.ExecContext(ctx, "UPDATE workers SET status='offline',updated_at=now() WHERE status='active' AND last_heartbeat_at < now()-$1::interval", after.String())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
