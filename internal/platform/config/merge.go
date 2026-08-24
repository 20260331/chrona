package config

import "strings"

func Merge(base, override Config) Config {
	out := base
	if override.DatabaseURL != "" {
		out.DatabaseURL = override.DatabaseURL
	}
	if override.ListenAddr != "" {
		out.ListenAddr = override.ListenAddr
	}
	if override.MetricsAddr != "" {
		out.MetricsAddr = override.MetricsAddr
	}
	if override.APIKey != "" {
		out.APIKey = override.APIKey
	}
	if override.WorkerToken != "" {
		out.WorkerToken = override.WorkerToken
	}
	if override.ServerURL != "" {
		out.ServerURL = override.ServerURL
	}
	if override.WorkerID != "" {
		out.WorkerID = override.WorkerID
	}
	if len(override.Capabilities) > 0 {
		out.Capabilities = append([]string(nil), override.Capabilities...)
	}
	if override.Concurrency > 0 {
		out.Concurrency = override.Concurrency
	}
	if override.ShardCount > 0 {
		out.ShardCount = override.ShardCount
	}
	if override.LeaseDuration > 0 {
		out.LeaseDuration = override.LeaseDuration
	}
	if override.PollInterval > 0 {
		out.PollInterval = override.PollInterval
	}
	if override.WorkRoot != "" {
		out.WorkRoot = override.WorkRoot
	}
	out.CommandEnable = override.CommandEnable
	return out
}
func EnvironmentName() string {
	v := strings.TrimSpace(strings.ToLower(value("CHRONA_ENV", "development")))
	if v == "" {
		return "development"
	}
	return v
}
