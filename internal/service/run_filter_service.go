package service

import (
	"context"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

func (s RunService) Search(ctx context.Context, tenantID string, filter repository.RunFilter) ([]domain.Run, string, error) {
	return s.Store.SearchRuns(ctx, tenantID, filter)
}
func (s RunService) Events(ctx context.Context, tenantID, runID string) ([]domain.RunEvent, error) {
	return s.Store.ListEvents(ctx, tenantID, runID)
}
func (s RunService) Logs(ctx context.Context, tenantID, runID string, limit int) ([]repository.LogLine, error) {
	return s.Store.Logs(ctx, tenantID, runID, limit)
}
