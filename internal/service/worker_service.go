package service

import (
	"context"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type WorkerService struct {
	Store *repository.Store
	Lease time.Duration
}

func (s WorkerService) Register(ctx context.Context, worker domain.Worker) error {
	return s.Store.RegisterWorker(ctx, worker)
}
func (s WorkerService) Heartbeat(ctx context.Context, id string) (bool, error) {
	return s.Store.Heartbeat(ctx, id)
}
func (s WorkerService) Claim(ctx context.Context, tenant, workerID string, capabilities []string, count int) ([]repository.Claim, error) {
	return s.Store.Claim(ctx, tenant, workerID, capabilities, count, s.Lease)
}
func (s WorkerService) Start(ctx context.Context, workerID, attemptID string) error {
	return s.Store.StartAttempt(ctx, workerID, attemptID)
}
func (s WorkerService) Renew(ctx context.Context, workerID, attemptID string) (bool, error) {
	return s.Store.RenewAttempt(ctx, workerID, attemptID, s.Lease)
}
func (s WorkerService) Complete(ctx context.Context, workerID, attemptID, classification, detail string, result map[string]any, next *time.Time) error {
	return s.Store.CompleteAttempt(ctx, workerID, attemptID, classification, detail, result, next)
}
func (s WorkerService) List(ctx context.Context, tenant string) ([]domain.Worker, error) {
	return s.Store.ListWorkers(ctx, tenant)
}
func (s WorkerService) SetStatus(ctx context.Context, tenant, workerID, status string) error {
	return s.Store.SetWorkerStatus(ctx, tenant, workerID, status)
}
