package repository

import (
	"context"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"strings"
)

type TaskFilter struct {
	Enabled *bool
	Kind    string
	Name    string
	Label   string
	Limit   int
	Cursor  string
}

func (s *Store) SearchTasks(ctx context.Context, tenantID string, filter TaskFilter) ([]domain.Task, string, error) {
	if filter.Limit < 1 {
		filter.Limit = 50
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	where := []string{"t.tenant_id=$1", "t.deleted_at IS NULL"}
	args := []any{tenantID}
	arg := 2
	if filter.Enabled != nil {
		where = append(where, fmt.Sprintf("t.enabled=$%d", arg))
		args = append(args, *filter.Enabled)
		arg++
	}
	if filter.Kind != "" {
		where = append(where, fmt.Sprintf("t.kind=$%d", arg))
		args = append(args, filter.Kind)
		arg++
	}
	if filter.Name != "" {
		where = append(where, fmt.Sprintf("t.name ILIKE $%d", arg))
		args = append(args, "%"+filter.Name+"%")
		arg++
	}
	if filter.Label != "" {
		key, value, ok := strings.Cut(filter.Label, "=")
		if !ok {
			return nil, "", fmt.Errorf("label must use key=value")
		}
		where = append(where, fmt.Sprintf("t.labels ->> $%d = $%d", arg, arg+1))
		args = append(args, key, value)
		arg += 2
	}
	if filter.Cursor != "" {
		where = append(where, fmt.Sprintf("t.id < $%d", arg))
		args = append(args, filter.Cursor)
		arg++
	}
	query := taskSelect + " WHERE " + strings.Join(where, " AND ") + fmt.Sprintf(" ORDER BY t.id DESC LIMIT $%d", arg)
	args = append(args, filter.Limit+1)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var tasks []domain.Task
	for rows.Next() {
		item, err := scanTask(rows)
		if err != nil {
			return nil, "", err
		}
		tasks = append(tasks, item)
	}
	if err = rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(tasks) > filter.Limit {
		next = tasks[filter.Limit-1].ID
		tasks = tasks[:filter.Limit]
	}
	return tasks, next, nil
}
