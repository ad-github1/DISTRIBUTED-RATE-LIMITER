package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/distributed-rate-limiter/internal/config"
	"github.com/example/distributed-rate-limiter/internal/limiter"
	"github.com/example/distributed-rate-limiter/internal/metrics"
	"github.com/example/distributed-rate-limiter/internal/server"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	lim, err := buildLimiter(cfg)
	if err != nil {
		logger.Error("failed to build limiter", "err", err)
		os.Exit(1)
	}

	recorder := metrics.NewRecorder()
	srv := server.New(lim, recorder, logger)
	srv.Addr = cfg.Addr

	go func() {
		logger.Info("rate limiter listening", "addr", cfg.Addr, "backend", cfg.Backend)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx, srv, lim); err != nil {
		logger.Error("shutdown failed", "err", err)
		os.Exit(1)
	}
}

func buildLimiter(cfg config.Config) (limiter.Limiter, error) {
	switch cfg.Backend {
	case "redis":
		return limiter.NewRedisSlidingWindowLimiter(cfg.RedisAddr, cfg.Window, cfg.UserLimit, cfg.RouteLimit)
	case "local":
		return limiter.NewLocalSlidingWindowLimiter(cfg.Window, cfg.UserLimit, cfg.RouteLimit), nil
	default:
		return limiter.NewLocalSlidingWindowLimiter(cfg.Window, cfg.UserLimit, cfg.RouteLimit), nil
	}
}
