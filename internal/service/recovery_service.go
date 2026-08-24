package service

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
)

type RecoveryService struct{ Store *repository.Store }

func (s RecoveryService) Sweep(ctx context.Context) error {
	if _, err := s.Store.RecoverExpiredAttempts(ctx); err != nil {
		return err
	}
	if _, err := s.Store.PromoteRetryRuns(ctx); err != nil {
		return err
	}
	_, err := s.Store.DeleteExpiredIdempotency(ctx)
	return err
}
