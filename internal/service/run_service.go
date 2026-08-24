package service

import (
	"context"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/id"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type RunService struct{ Store *repository.Store }

func (s RunService) Trigger(ctx context.Context, tenant, taskID string, force bool) (domain.Run, error) {
	task, err := s.Store.GetTask(ctx, tenant, taskID)
	if err != nil {
		return domain.Run{}, err
	}
	if !task.Enabled {
		return domain.Run{}, domain.ErrConflict
	}
	if task.ConcurrencyPolicy == "forbid" && !force {
		runs, _, err := s.Store.ListRuns(ctx, tenant, taskID, "", 200, "")
		if err != nil {
			return domain.Run{}, err
		}
		for _, r := range runs {
			if !r.Terminal() {
				return domain.Run{}, domain.ErrConflict
			}
		}
	}
	return s.Store.CreateRun(ctx, domain.Run{ID: id.New(), TenantID: tenant, TaskID: task.ID, TaskVersion: task.Version, TriggerType: "manual", Status: domain.RunPending, MaxAttempts: task.Retry.MaxAttempts, AvailableAt: time.Now().UTC()})
}
func (s RunService) Get(ctx context.Context, tenant, runID string) (domain.Run, error) {
	return s.Store.GetRun(ctx, tenant, runID)
}
func (s RunService) List(ctx context.Context, tenant, taskID, status string, limit int, cursor string) ([]domain.Run, string, error) {
	return s.Store.ListRuns(ctx, tenant, taskID, status, limit, cursor)
}
func (s RunService) Cancel(ctx context.Context, tenant, runID string) (domain.Run, error) {
	return s.Store.CancelRun(ctx, tenant, runID)
}
func (s RunService) Requeue(ctx context.Context, tenant, runID, reason string) (domain.Run, error) {
	return s.Store.RequeueRun(ctx, tenant, runID, reason)
}
