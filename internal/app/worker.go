package app

import (
	"context"
	"github.com/chrona/chrona/internal/platform/config"
	plog "github.com/chrona/chrona/internal/platform/log"
	"github.com/chrona/chrona/internal/worker"
	"github.com/chrona/chrona/internal/worker/handlers"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func RunWorker(cfg config.Config) error {
	if err := cfg.ValidateWorker(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := plog.New("chrona-worker")
	client := &worker.Client{BaseURL: cfg.ServerURL, Token: cfg.WorkerToken, WorkerID: cfg.WorkerID, Capabilities: cfg.Capabilities, HTTP: &http.Client{}}
	agent := worker.Agent{Client: client, Handlers: handlers.New(cfg.CommandEnable), Concurrency: cfg.Concurrency, PollInterval: cfg.PollInterval, Log: log}
	return agent.Run(ctx)
}
