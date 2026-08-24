package service

import (
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type Services struct {
	Tasks       TaskService
	Runs        RunService
	Workers     WorkerService
	Audit       AuditService
	Idempotency IdempotencyService
}

func New(store *repository.Store, leaseSeconds int) Services {
	return Services{Tasks: TaskService{Store: store}, Runs: RunService{Store: store}, Workers: WorkerService{Store: store, Lease: time.Duration(leaseSeconds) * time.Second}, Audit: AuditService{Store: store}, Idempotency: IdempotencyService{Store: store}}
}
