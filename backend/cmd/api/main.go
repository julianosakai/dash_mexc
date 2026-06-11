package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/julianosakai/dash_mexc/backend/internal/api"
	"github.com/julianosakai/dash_mexc/backend/internal/config"
	"github.com/julianosakai/dash_mexc/backend/internal/httpserver"
	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
	"github.com/julianosakai/dash_mexc/backend/internal/portfolio"
	"github.com/julianosakai/dash_mexc/backend/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	logger := newLogger(cfg)
	slog.SetDefault(logger)

	if cfg.ForcedMock {
		logger.Warn("MOCK_MEXC=false mas MEXC_LIVE_READ!=true: a MEXC não possui sandbox, então o modo mock foi forçado. Defina MEXC_LIVE_READ=true para leitura real.")
	}

	var provider mexc.Provider
	if cfg.UseMock() {
		provider = mexc.NewMockProvider()
	} else {
		provider = mexc.NewLiveProvider(mexc.ClientConfig{
			SpotBaseURL:    cfg.SpotBaseURL,
			FuturesBaseURL: cfg.FuturesBaseURL,
			Timeout:        cfg.HTTPTimeout,
			RecvWindowMS:   cfg.RecvWindowMS,
		}, logger)
	}

	enabled := 0
	for _, a := range cfg.Accounts {
		if a.Enabled {
			enabled++
		} else {
			logger.Warn("conta desabilitada", "accountId", a.ID, "reason", a.DisabledReason)
		}
	}
	logger.Info("starting mexc dashboard backend",
		"mode", cfg.Mode(),
		"port", cfg.Port,
		"accounts", len(cfg.Accounts),
		"accountsEnabled", enabled,
	)

	cache := storage.NewMemoryCache()
	svc := portfolio.NewService(cfg.Accounts, provider, cache, logger, cfg.SyncConcurrency)
	handlers := api.New(svc, logger, cfg.Mode())
	server := httpserver.New(cfg, handlers, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down")
	case err := <-errCh:
		logger.Error("server error", "err", err.Error())
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func newLogger(cfg *config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(handler)
}
