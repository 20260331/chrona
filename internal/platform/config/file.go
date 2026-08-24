package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// LoadFile accepts the small YAML subset used by configs/chrona.example.yaml.
// Environment variables still take precedence and may be merged by callers.
func LoadFile(path string, base Config) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return base, err
	}
	defer file.Close()
	section := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return base, fmt.Errorf("invalid config line %q", line)
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), "\"'")
		switch section + "." + key {
		case "database.url":
			base.DatabaseURL = value
		case "api.listen_addr":
			base.ListenAddr = value
		case "api.api_key":
			base.APIKey = value
		case "worker.token":
			base.WorkerToken = value
		case "worker.concurrency":
			fmt.Sscan(value, &base.Concurrency)
		case "scheduler.shard_count":
			fmt.Sscan(value, &base.ShardCount)
		case "scheduler.lease_duration":
			d, e := time.ParseDuration(value)
			if e != nil {
				return base, e
			}
			base.LeaseDuration = d
		}
	}
	return base, scanner.Err()
}

func Redacted(c Config) map[string]any {
	return map[string]any{"database_url": redactURL(c.DatabaseURL), "listen_addr": c.ListenAddr, "metrics_addr": c.MetricsAddr, "server_url": c.ServerURL, "api_key_set": c.APIKey != "", "worker_token_set": c.WorkerToken != "", "worker_id": c.WorkerID, "capabilities": c.Capabilities, "concurrency": c.Concurrency, "shard_count": c.ShardCount, "lease_duration": c.LeaseDuration.String(), "poll_interval": c.PollInterval.String(), "command_enabled": c.CommandEnable}
}
func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	at := strings.LastIndex(raw, "@")
	scheme := strings.Index(raw, "://")
	if at > scheme {
		return raw[:scheme+3] + "[REDACTED]@" + raw[at+1:]
	}
	return raw
}
