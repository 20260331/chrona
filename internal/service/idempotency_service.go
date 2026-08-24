package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

type IdempotencyService struct{ Store *repository.Store }

func RequestHash(method, target string, body []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(append(append([]byte(method+"\n"+target+"\n"), body...), 0)))
}
func (s IdempotencyService) Find(ctx context.Context, tenant, key, hash string) (repository.IdempotencyRecord, bool, error) {
	record, ok, err := s.Store.FindIdempotency(ctx, tenant, key)
	if err != nil || !ok {
		return record, ok, err
	}
	if record.Hash != hash {
		return record, false, domain.ErrConflict
	}
	return record, true, nil
}
func (s IdempotencyService) Save(ctx context.Context, tenant, key, method, target, hash string, status int, body []byte) error {
	return s.Store.SaveIdempotency(ctx, tenant, key, method, target, hash, status, body)
}
