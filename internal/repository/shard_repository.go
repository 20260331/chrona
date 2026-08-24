package repository

import (
	"context"
	"time"
)

func (s *Store) AcquireShard(ctx context.Context, shard int, owner string, lease time.Duration) (bool, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE scheduler_shards SET owner_id=$1,lease_until=now()+$2::interval,generation=generation+1,updated_at=now() WHERE shard=$3 AND (lease_until IS NULL OR lease_until<now() OR owner_id=$1)`, owner, lease.String(), shard)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}
func (s *Store) ReleaseOwnerShards(ctx context.Context, owner string) error {
	_, err := s.DB.ExecContext(ctx, "UPDATE scheduler_shards SET lease_until=now() WHERE owner_id=$1", owner)
	return err
}
