package repository

import (
	"context"
	"github.com/chrona/chrona/internal/platform/id"
)

type LogLine struct {
	Sequence int    `json:"sequence"`
	Stream   string `json:"stream"`
	Message  string `json:"message"`
}

func (s *Store) AppendLogs(ctx context.Context, attemptID string, lines []LogLine) error {
	for _, line := range lines {
		if len(line.Message) > 8192 {
			line.Message = line.Message[:8192]
		}
		if _, err := s.DB.ExecContext(ctx, "INSERT INTO run_logs(id,run_id,attempt_id,sequence,stream,message) SELECT $1,run_id,$2,$3,$4,$5 FROM attempts WHERE id=$2 ON CONFLICT(attempt_id,sequence) DO NOTHING", id.New(), attemptID, line.Sequence, line.Stream, line.Message); err != nil {
			return err
		}
	}
	return nil
}
func (s *Store) Logs(ctx context.Context, tenantID, runID string, limit int) ([]LogLine, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT l.sequence,l.stream,l.message FROM run_logs l JOIN runs r ON r.id=l.run_id WHERE r.tenant_id=$1 AND l.run_id=$2 ORDER BY l.created_at,l.sequence LIMIT $3`, tenantID, runID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LogLine
	for rows.Next() {
		var line LogLine
		if err = rows.Scan(&line.Sequence, &line.Stream, &line.Message); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, rows.Err()
}
