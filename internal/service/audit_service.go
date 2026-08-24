package service

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
)

type AuditService struct{ Store *repository.Store }

func (s AuditService) Record(ctx context.Context, tenant, actor, action, targetType, targetID, requestID string, data map[string]any) {
	_ = s.Store.Audit(ctx, tenant, actor, action, targetType, targetID, requestID, data)
}
