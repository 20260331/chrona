package config

import "time"

// Config contains the process configuration shared by all Chrona binaries.
type Config struct {
	DatabaseURL   string
	ListenAddr    string
	MetricsAddr   string
	APIKey        string
	WorkerToken   string
	ServerURL     string
	WorkerID      string
	Capabilities  []string
	Concurrency   int
	ShardCount    int
	LeaseDuration time.Duration
	PollInterval  time.Duration
	CommandEnable bool
	WorkRoot      string
}

func Default() Config {
	return Config{
		ListenAddr: ":8080", MetricsAddr: ":9090", ServerURL: "http://127.0.0.1:8080",
		Concurrency: 4, ShardCount: 32, LeaseDuration: 30 * time.Second,
		PollInterval: 2 * time.Second, WorkRoot: "/tmp",
	}
}
