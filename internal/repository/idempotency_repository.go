package repository

import (
	"context"
	"database/sql"
	"time"
)

type IdempotencyRecord struct {
	Hash   string
	Status int
	Body   []byte
}

func (s *Store) FindIdempotency(ctx context.Context, tenant, key string) (IdempotencyRecord, bool, error) {
	var r IdempotencyRecord
	err := s.DB.QueryRowContext(ctx, "SELECT request_hash,status_code,response_body FROM idempotency_keys WHERE tenant_id=$1 AND key=$2 AND expires_at>now()", tenant, key).Scan(&r.Hash, &r.Status, &r.Body)
	if err == sql.ErrNoRows {
		return r, false, nil
	}
	return r, err == nil, err
}
func (s *Store) SaveIdempotency(ctx context.Context, tenant, key, method, target, hash string, status int, body []byte) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO idempotency_keys(tenant_id,key,method,target,request_hash,status_code,response_body,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,now()+$8::interval) ON CONFLICT(tenant_id,key) DO NOTHING", tenant, key, method, target, hash, status, body, (24 * time.Hour).String())
	return err
}
func (s *Store) DeleteExpiredIdempotency(ctx context.Context) (int, error) {
	res, err := s.DB.ExecContext(ctx, "DELETE FROM idempotency_keys WHERE expires_at<now()")
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
