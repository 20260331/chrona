package repository

import (
	"context"
	"github.com/chrona/chrona/internal/platform/id"
)

func (s *Store) Audit(ctx context.Context, tenant, actor, action, targetType, targetID, requestID string, data map[string]any) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO audit_events(id,tenant_id,actor,action,target_type,target_id,request_id,data) VALUES($1,$2,$3,$4,$5,$6,$7,$8)", id.New(), tenant, actor, action, targetType, targetID, requestID, marshal(data))
	return err
}
