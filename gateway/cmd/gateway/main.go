// Command gateway is the single entry point for clients. It passes requests on
// to the service that is responsible for them.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"finance/gateway/internal/config"
	"finance/gateway/internal/proxy"
	"finance/gateway/internal/ratelimit"
	"finance/gateway/internal/token"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("gateway stopped", "error", err)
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
	limiter, err := ratelimit.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer limiter.Close()
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	keys := token.NewKeys(cfg.UserService.JoinPath("/.well-known/jwks.json").String(), logger)
	go keys.Run(ctx)

	server := &http.Server{
		Handler: proxy.NewHandler(proxy.Dependencies{
			UserService: cfg.UserService, LedgerService: cfg.LedgerService, BudgetService: cfg.BudgetService, ReportService: cfg.ReportService,
			Tokens: keys, Limiter: limiter,
			AllowedOrigins: cfg.AllowedOrigins, WebServer: cfg.TrustedProxy, Logger: logger,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// Longer than the wait for a service, so its error can still be sent.
		WriteTimeout: proxy.Timeout + 13*time.Second,
		IdleTimeout:  60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	logger.Info("listening", "addr", listener.Addr().String(), "user_service", cfg.UserService.Host, "ledger_service", cfg.LedgerService.Host, "budget_service", cfg.BudgetService.Host, "report_service", cfg.ReportService.Host, "allowed_origins", cfg.AllowedOrigins)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(stopCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
