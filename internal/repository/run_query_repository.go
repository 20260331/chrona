package repository

import (
	"context"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"time"
)

type RunFilter struct {
	TaskID, Status, WorkerID, Cursor string
	StartedAfter, FinishedBefore     *time.Time
	Limit                            int
}

func (s *Store) SearchRuns(ctx context.Context, tenantID string, filter RunFilter) ([]domain.Run, string, error) {
	if filter.Limit < 1 {
		filter.Limit = 50
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	query := runSelect + " WHERE tenant_id=$1"
	args := []any{tenantID}
	arg := 2
	for _, part := range []struct{ value, column string }{{filter.TaskID, "task_id"}, {filter.Status, "status"}, {filter.WorkerID, "worker_id"}} {
		if part.value != "" {
			query += fmt.Sprintf(" AND %s=$%d", part.column, arg)
			args = append(args, part.value)
			arg++
		}
	}
	if filter.StartedAfter != nil {
		query += fmt.Sprintf(" AND started_at >= $%d", arg)
		args = append(args, *filter.StartedAfter)
		arg++
	}
	if filter.FinishedBefore != nil {
		query += fmt.Sprintf(" AND finished_at <= $%d", arg)
		args = append(args, *filter.FinishedBefore)
		arg++
	}
	if filter.Cursor != "" {
		query += fmt.Sprintf(" AND id < $%d", arg)
		args = append(args, filter.Cursor)
		arg++
	}
	query += fmt.Sprintf(" ORDER BY id DESC LIMIT $%d", arg)
	args = append(args, filter.Limit+1)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var items []domain.Run
	for rows.Next() {
		item, err := scanRun(rows)
		if err != nil {
			return nil, "", err
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > filter.Limit {
		next = items[filter.Limit-1].ID
		items = items[:filter.Limit]
	}
	return items, next, nil
}
