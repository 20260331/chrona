package repository

import (
	"context"
	"time"
)

type RetentionPolicy struct {
	Events  time.Duration
	Logs    time.Duration
	Runs    time.Duration
	Workers time.Duration
}

func (s *Store) Prune(ctx context.Context, policy RetentionPolicy) (map[string]int64, error) {
	counts := map[string]int64{}
	jobs := []struct {
		name, query string
		duration    time.Duration
	}{
		{"logs", "DELETE FROM run_logs WHERE created_at < now()-$1::interval", policy.Logs},
		{"events", "DELETE FROM run_events WHERE created_at < now()-$1::interval", policy.Events},
		{"workers", "DELETE FROM workers WHERE status='offline' AND updated_at < now()-$1::interval", policy.Workers},
		{"runs", "DELETE FROM runs WHERE status IN ('succeeded','failed','cancelled','dead_lettered') AND finished_at < now()-$1::interval", policy.Runs},
	}
	for _, job := range jobs {
		if job.duration <= 0 {
			continue
		}
		result, err := s.DB.ExecContext(ctx, job.query, job.duration.String())
		if err != nil {
			return counts, err
		}
		count, _ := result.RowsAffected()
		counts[job.name] = count
	}
	return counts, nil
}

func (s *Store) DatabaseTime(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := s.DB.QueryRowContext(ctx, "SELECT now()").Scan(&now)
	return now, err
}
