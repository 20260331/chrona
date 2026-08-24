package cli

import "github.com/chrona/chrona/internal/platform/config"

func Config(args []string) error {
	cfg := config.Load()
	if len(args) > 0 && args[0] == "validate" {
		return cfg.ValidateServer()
	}
	return Print(map[string]any{"database_url_set": cfg.DatabaseURL != "", "listen_addr": cfg.ListenAddr, "server_url": cfg.ServerURL})
}
