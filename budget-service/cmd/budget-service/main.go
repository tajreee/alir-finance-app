// Command budget-service runs the HTTP API for budgets and alerts, and reads
// the events of ledger-service.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"finance/budget-service/internal/config"
	"finance/budget-service/internal/events"
	"finance/budget-service/internal/httpapi"
	"finance/budget-service/internal/postgres"
	"finance/budget-service/internal/solace"
	"finance/budget-service/internal/token"
)

// queue receives the events of ledger-service. See docs/solace/01-broker-setup.md.
const queue = "q.budget.ledger-events"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// The context is cancelled on Ctrl+C or when a container is asked to stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pool, err := postgres.Connect(startCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	applied, err := postgres.Migrate(startCtx, pool)
	if err != nil {
		return err
	}
	logger.Info("database ready", "migrations_applied", applied)
	store := postgres.NewStore(pool)

	// The workers stop before the database closes, because defers run in reverse.
	var workers sync.WaitGroup
	defer workers.Wait()
	workerCtx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()
	keys := token.NewKeys(cfg.KeysURL, logger)
	workers.Go(func() { keys.Run(workerCtx) })
	if cfg.Solace.Host == "" {
		logger.Warn("SOLACE_HOST is not set, so events stay in the queue")
	} else {
		consumer := &events.Consumer{
			Store:  store,
			Logger: logger,
			Connect: func(ctx context.Context) (events.Receiver, error) {
				receiver, err := solace.Connect(ctx, cfg.Solace, queue)
				if err != nil {
					return nil, fmt.Errorf("connect to Solace: %w", err)
				}
				return receiver, nil
			},
		}
		workers.Go(func() { consumer.Run(workerCtx) })
	}

	// Listen before serving, so a port that is already in use fails immediately.
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	server := &http.Server{
		Handler:           httpapi.NewHandler(httpapi.Dependencies{DB: pool, Tokens: keys, Budgets: store, Logger: logger}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	logger.Info("listening", "addr", listener.Addr().String())

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	// Let requests that are already running finish before the database closes.
	logger.Info("shutting down")
	stopCtx, cancelStop := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStop()
	if err := server.Shutdown(stopCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
