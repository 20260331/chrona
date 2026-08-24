package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
)

func (s *Store) ListAudit(ctx context.Context, tenantID, cursor string, limit int) ([]domain.AuditEvent, string, error) {
	if limit < 1 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	query := `SELECT id,tenant_id,actor,action,target_type,target_id,request_id,data,created_at FROM audit_events WHERE tenant_id=$1`
	args := []any{tenantID}
	if cursor != "" {
		query += " AND id < $2"
		args = append(args, cursor)
	}
	query += " ORDER BY id DESC LIMIT $" + fmt.Sprint(len(args)+1)
	args = append(args, limit+1)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	items := make([]domain.AuditEvent, 0, limit)
	for rows.Next() {
		var item domain.AuditEvent
		var raw []byte
		if err = rows.Scan(&item.ID, &item.TenantID, &item.Actor, &item.Action, &item.TargetType, &item.TargetID, &item.RequestID, &raw, &item.CreatedAt); err != nil {
			return nil, "", err
		}
		_ = json.Unmarshal(raw, &item.Data)
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > limit {
		next = items[limit-1].ID
		items = items[:limit]
	}
	return items, next, nil
}
