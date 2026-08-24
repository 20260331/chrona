package repository

import (
	"context"
	"encoding/json"
	"github.com/chrona/chrona/internal/domain"
)

func (s *Store) ListEvents(ctx context.Context, tenantID, runID string) ([]domain.RunEvent, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT e.id,e.run_id,e.sequence,e.type,e.data,e.created_at FROM run_events e JOIN runs r ON r.id=e.run_id WHERE r.tenant_id=$1 AND e.run_id=$2 ORDER BY e.sequence`, tenantID, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.RunEvent
	for rows.Next() {
		var e domain.RunEvent
		var raw []byte
		if err = rows.Scan(&e.ID, &e.RunID, &e.Sequence, &e.Type, &raw, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &e.Data)
		out = append(out, e)
	}
	return out, rows.Err()
}
