// Command user-service runs the HTTP API for registration, login and profiles.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"finance/user-service/internal/auth"
	"finance/user-service/internal/config"
	"finance/user-service/internal/httpapi"
	"finance/user-service/internal/outbox"
	"finance/user-service/internal/password"
	"finance/user-service/internal/postgres"
	"finance/user-service/internal/ratelimit"
	"finance/user-service/internal/solace"
	"finance/user-service/internal/users"
)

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

	key, err := os.ReadFile(cfg.JWTKeyFile)
	if err != nil {
		return fmt.Errorf("read token signing key: %w", err)
	}
	signer, err := auth.NewSigner(key)
	if err != nil {
		return err
	}
	limiter, err := ratelimit.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer limiter.Close()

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

	// Four hashes at a time use at most about 80 MiB of memory.
	hasher := password.NewHasher(4)
	userService := users.NewService(postgres.NewUserStore(pool), hasher)
	authService, err := auth.NewService(startCtx, postgres.NewSessionStore(pool), hasher, signer)
	if err != nil {
		return err
	}

	// The worker stops before the database closes, because defers run in reverse.
	var workers sync.WaitGroup
	defer workers.Wait()
	workerCtx, stopWorker := context.WithCancel(ctx)
	defer stopWorker()
	if cfg.Solace.Host == "" {
		logger.Warn("SOLACE_HOST is not set, so events stay in the outbox")
	} else {
		worker := &outbox.Worker{
			Queue:  postgres.NewOutbox(pool),
			Logger: logger,
			Connect: func(ctx context.Context) (outbox.Publisher, error) {
				publisher, err := solace.Connect(ctx, cfg.Solace)
				if err != nil {
					return nil, fmt.Errorf("connect to Solace: %w", err)
				}
				return publisher, nil
			},
		}
		workers.Go(func() { worker.Run(workerCtx) })
	}

	// Listen before serving, so a port that is already in use fails immediately.
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	server := &http.Server{
		Handler: httpapi.NewHandler(httpapi.Dependencies{
			DB: pool, Users: userService, Auth: authService, Tokens: signer, Limiter: limiter,
			KeySet: signer.KeySet(), Logger: logger, TrustedProxy: cfg.TrustedProxy, RegistrationClosed: cfg.RegistrationClosed,
		}),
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
	if err := server.Shutdown(stopCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
