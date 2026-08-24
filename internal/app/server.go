package app

import (
	"context"
	"fmt"
	httpapi "github.com/chrona/chrona/internal/api/http"
	"github.com/chrona/chrona/internal/migration"
	"github.com/chrona/chrona/internal/platform/config"
	"github.com/chrona/chrona/internal/platform/id"
	plog "github.com/chrona/chrona/internal/platform/log"
	"github.com/chrona/chrona/internal/platform/metrics"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/scheduler"
	"github.com/chrona/chrona/internal/service"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func RunServer(cfg config.Config) error {
	if err := cfg.ValidateServer(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store, err := repository.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	if err = migration.Apply(ctx, store.DB, "migrations"); err != nil {
		return err
	}
	log := plog.New("chronad")
	svc := service.New(store, int(cfg.LeaseDuration.Seconds()))
	reg := &metrics.Registry{}
	server := httpapi.Server{Config: cfg, Services: svc, Log: log, Metrics: reg, Ready: func() error { return store.Health(context.Background()) }}
	httpServer := &http.Server{Addr: cfg.ListenAddr, Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second}
	metricsServer := &http.Server{Addr: cfg.MetricsAddr, Handler: reg.Handler(), ReadHeaderTimeout: 5 * time.Second}
	engine := scheduler.Engine{Shards: scheduler.ShardManager{Store: store, Owner: id.New(), Count: cfg.ShardCount, Lease: 20 * time.Second}, Materializer: scheduler.Materializer{Store: store, ShardCount: cfg.ShardCount}, Log: log, Interval: 5 * time.Second}
	go engine.Run(ctx)
	go scheduler.Recovery{Store: store, Log: log}.Run(ctx, 10*time.Second)
	go func() {
		log.Info("metrics listening", "address", cfg.MetricsAddr)
		if serveErr := metricsServer.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Error("metrics server stopped", "error", serveErr)
		}
	}()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		_ = httpServer.Shutdown(shutdownCtx)
		_ = metricsServer.Shutdown(shutdownCtx)
	}()
	log.Info("chronad listening", "address", cfg.ListenAddr)
	err = httpServer.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return fmt.Errorf("serve: %w", err)
}
