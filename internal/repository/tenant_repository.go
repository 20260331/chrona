package repository

import "context"

const DefaultTenantID = "00000000-0000-0000-0000-000000000001"

func (s *Store) DefaultTenant(ctx context.Context) (string, error) {
	var id string
	err := s.DB.QueryRowContext(ctx, "SELECT id FROM tenants WHERE slug='default'").Scan(&id)
	return id, err
}
