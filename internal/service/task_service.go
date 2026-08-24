package service

import (
	"context"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/platform/id"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/scheduler"
	"time"
)

type TaskService struct{ Store *repository.Store }

func (s TaskService) Create(ctx context.Context, tenant string, task domain.Task) (domain.Task, error) {
	task.ID = id.New()
	task.TenantID = tenant
	task.Version = 1
	task.Normalize()
	now := time.Now().UTC()
	if err := task.Validate(now); err != nil {
		return task, err
	}
	if task.Schedule.Kind == "cron" {
		next, err := scheduler.NextCron(task.Schedule.Expression, task.Schedule.Timezone, now)
		if err != nil {
			return task, err
		}
		task.Schedule.NextRunAt = &next
	} else {
		task.Schedule.NextRunAt = task.Schedule.At
	}
	if err := s.Store.CreateTask(ctx, task); err != nil {
		return task, err
	}
	return s.Store.GetTask(ctx, tenant, task.ID)
}
func (s TaskService) Get(ctx context.Context, tenant, id string) (domain.Task, error) {
	return s.Store.GetTask(ctx, tenant, id)
}
func (s TaskService) List(ctx context.Context, tenant string, limit int, cursor string) ([]domain.Task, string, error) {
	return s.Store.ListTasks(ctx, tenant, limit, cursor)
}
func (s TaskService) Update(ctx context.Context, tenant, taskID string, expected int64, update domain.Task) (domain.Task, error) {
	current, err := s.Store.GetTask(ctx, tenant, taskID)
	if err != nil {
		return current, err
	}
	update.ID = taskID
	update.TenantID = tenant
	update.Version = expected
	update.Normalize()
	now := time.Now().UTC()
	if err = update.Validate(now); err != nil {
		return update, err
	}
	if update.Schedule.Kind == "cron" {
		next, err := scheduler.NextCron(update.Schedule.Expression, update.Schedule.Timezone, now)
		if err != nil {
			return update, err
		}
		update.Schedule.NextRunAt = &next
	} else {
		update.Schedule.NextRunAt = update.Schedule.At
	}
	if err = s.Store.UpdateTask(ctx, update, expected); err != nil {
		return update, err
	}
	_ = current
	return s.Store.GetTask(ctx, tenant, taskID)
}
func (s TaskService) Enable(ctx context.Context, tenant, taskID string, enabled bool) error {
	return s.Store.SetTaskEnabled(ctx, tenant, taskID, enabled)
}
func (s TaskService) Delete(ctx context.Context, tenant, taskID string, cancel bool) error {
	return s.Store.DeleteTask(ctx, tenant, taskID, cancel)
}
