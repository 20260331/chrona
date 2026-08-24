package service

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type RetentionPolicy struct {
	EventsDays         int
	LogsDays           int
	RunsDays           int
	OfflineWorkersDays int
}

func DefaultRetention() RetentionPolicy {
	return RetentionPolicy{EventsDays: 30, LogsDays: 14, RunsDays: 90, OfflineWorkersDays: 7}
}
func (p RetentionPolicy) Prune(ctx context.Context, store *repository.Store) (map[string]int64, error) {
	return store.Prune(ctx, repository.RetentionPolicy{Events: time.Duration(p.EventsDays) * 24 * time.Hour, Logs: time.Duration(p.LogsDays) * 24 * time.Hour, Runs: time.Duration(p.RunsDays) * 24 * time.Hour, Workers: time.Duration(p.OfflineWorkersDays) * 24 * time.Hour})
}
