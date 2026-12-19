package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"yt-receiver/internal/browser"
	"yt-receiver/internal/config"
	"yt-receiver/internal/httpapi"
	"yt-receiver/internal/playback"
)

func main() {
	if err := run(); err != nil {
		slog.Error("receiver stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout,
			&slog.HandlerOptions{
				Level: slog.LevelInfo,
			},
		),
	)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	if _, err := exec.LookPath(cfg.Browser); err != nil {
		return fmt.Errorf(
			"browser command %q not found: %w",
			cfg.Browser,
			err,
		)
	}

	opener := browser.NewCommandOpener(
		cfg.Browser,
		logger,
	)

	manager, err := playback.NewManager(
		opener,
		playback.Options{
			MaxQueue:   100,
			MaxHistory: 50,
		},
	)

	if err != nil {
		return fmt.Errorf(
			"playback initialization failed: %w",
			err,
		)
	}

	server := httpapi.NewServer(
		cfg.Addr,
		cfg.Token,
		manager,
		logger,
	)

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("could not start listener: %w", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		if cfg.TLSCertFile != "" {
			serverErrors <- server.ServeTLS(
				listener,
				cfg.TLSCertFile,
				cfg.TLSKeyFile,
			)
			return
		}

		serverErrors <- server.Serve(listener)
	}()

	scheme := "http"

	if cfg.TLSCertFile != "" {
		scheme = "https"
	}

	logger.Info(
		"YouTube receiver started",
		"address", scheme+"://"+cfg.Addr,
		"browser", cfg.Browser,
	)

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

		return nil

	case <-ctx.Done():
		logger.Info("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf(
				"graceful shutdown failed: %w",
				err,
			)
		}

		if err := <-serverErrors; err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf(
				"HTTP server shutdown error: %w",
				err,
			)
		}

		logger.Info("receiver stopped successfully")

		return nil
	}
}
