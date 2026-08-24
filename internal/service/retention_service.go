package service

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"time"
)

type RetentionService struct{ Store *repository.Store }

func (s RetentionService) Prune(ctx context.Context, olderThan time.Duration) (int, error) {
	res, err := s.Store.DB.ExecContext(ctx, "DELETE FROM run_logs WHERE created_at<now()-$1::interval", olderThan.String())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
