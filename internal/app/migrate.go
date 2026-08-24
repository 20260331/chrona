package app

import (
	"context"
	"fmt"
	"github.com/chrona/chrona/internal/migration"
	"github.com/chrona/chrona/internal/platform/config"
	"github.com/chrona/chrona/internal/repository"
)

func Migrate(cfg config.Config) error {
	if cfg.DatabaseURL == "" {
		return fmt.Errorf("CHRONA_DATABASE_URL is required")
	}
	store, err := repository.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	return migration.Apply(context.Background(), store.DB, "migrations")
}
