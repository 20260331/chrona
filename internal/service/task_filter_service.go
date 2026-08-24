package service

import (
	"context"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

func (s TaskService) Search(ctx context.Context, tenantID string, filter repository.TaskFilter) ([]domain.Task, string, error) {
	return s.Store.SearchTasks(ctx, tenantID, filter)
}

func ValidateTaskPatch(current, patch domain.Task) domain.Task {
	if patch.Description == "" {
		patch.Description = current.Description
	}
	if patch.Kind == "" {
		patch.Kind = current.Kind
	}
	if patch.Payload == nil {
		patch.Payload = current.Payload
	}
	if patch.RequiredCapabilities == nil {
		patch.RequiredCapabilities = current.RequiredCapabilities
	}
	if patch.ConcurrencyPolicy == "" {
		patch.ConcurrencyPolicy = current.ConcurrencyPolicy
	}
	if patch.TimeoutSeconds == 0 {
		patch.TimeoutSeconds = current.TimeoutSeconds
	}
	if patch.Labels == nil {
		patch.Labels = current.Labels
	}
	if patch.Schedule.Kind == "" {
		patch.Schedule = current.Schedule
	}
	if patch.Retry.MaxAttempts == 0 {
		patch.Retry = current.Retry
	}
	return patch
}
