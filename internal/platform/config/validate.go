package config

import "fmt"

func (c Config) ValidateServer() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("CHRONA_DATABASE_URL is required")
	}
	if c.APIKey == "" {
		return fmt.Errorf("CHRONA_API_KEY is required")
	}
	if c.WorkerToken == "" {
		return fmt.Errorf("CHRONA_WORKER_TOKEN is required")
	}
	if c.ShardCount < 1 {
		return fmt.Errorf("scheduler shard count must be positive")
	}
	return nil
}

func (c Config) ValidateWorker() error {
	if c.ServerURL == "" {
		return fmt.Errorf("CHRONA_SERVER_URL is required")
	}
	if c.WorkerToken == "" {
		return fmt.Errorf("CHRONA_WORKER_TOKEN is required")
	}
	if c.WorkerID == "" {
		return fmt.Errorf("CHRONA_WORKER_ID is required")
	}
	if c.Concurrency < 1 {
		return fmt.Errorf("worker concurrency must be positive")
	}
	return nil
}
