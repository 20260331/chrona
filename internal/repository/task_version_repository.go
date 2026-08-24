package repository

import "context"

func (s *Store) TaskDefinition(ctx context.Context, taskID string, version int64) ([]byte, error) {
	var body []byte
	err := s.DB.QueryRowContext(ctx, "SELECT definition FROM task_versions WHERE task_id=$1 AND version=$2", taskID, version).Scan(&body)
	return body, err
}
