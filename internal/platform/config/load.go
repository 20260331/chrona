package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Load reads environment variables. Command flags may override this config later.
func Load() Config {
	c := Default()
	c.DatabaseURL = value("CHRONA_DATABASE_URL", c.DatabaseURL)
	c.ListenAddr = value("CHRONA_LISTEN_ADDR", c.ListenAddr)
	c.MetricsAddr = value("CHRONA_METRICS_ADDR", c.MetricsAddr)
	c.APIKey = value("CHRONA_API_KEY", c.APIKey)
	c.WorkerToken = value("CHRONA_WORKER_TOKEN", c.WorkerToken)
	c.ServerURL = value("CHRONA_SERVER_URL", c.ServerURL)
	c.WorkerID = value("CHRONA_WORKER_ID", c.WorkerID)
	c.WorkRoot = value("CHRONA_WORK_ROOT", c.WorkRoot)
	c.Capabilities = split(value("CHRONA_WORKER_CAPABILITIES", "network:http"))
	c.Concurrency = integer("CHRONA_WORKER_CONCURRENCY", c.Concurrency)
	c.ShardCount = integer("CHRONA_SCHEDULER_SHARD_COUNT", c.ShardCount)
	c.LeaseDuration = duration("CHRONA_LEASE_DURATION", c.LeaseDuration)
	c.PollInterval = duration("CHRONA_POLL_INTERVAL", c.PollInterval)
	c.CommandEnable = boolean("CHRONA_ENABLE_COMMAND_HANDLER", false)
	return c
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func integer(key string, fallback int) int {
	if v, e := strconv.Atoi(os.Getenv(key)); e == nil && v > 0 {
		return v
	}
	return fallback
}
func boolean(key string, fallback bool) bool {
	if v, e := strconv.ParseBool(os.Getenv(key)); e == nil {
		return v
	}
	return fallback
}
func duration(key string, fallback time.Duration) time.Duration {
	if v, e := time.ParseDuration(os.Getenv(key)); e == nil && v > 0 {
		return v
	}
	return fallback
}
func split(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
