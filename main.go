// main.go — the composition root.
//
// This is the ONLY place in the codebase where adapters and domain are wired together.
// main.go knows about everything; everything else knows only about its direct dependencies.
//
// Hexagonal architecture in 3 lines:
//   adapters := build real implementations of ports
//   service  := inject adapters into domain service
//   server   := wire handlers to domain service
//
// Interview talking point:
// "main.go is the composition root — the only place with full knowledge of the system.
//  It wires adapters to ports to domain. Everything else is decoupled."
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

	"catalog-service/internal/adapters/cache"
	"catalog-service/internal/adapters/store"
	"catalog-service/internal/domain"
	"catalog-service/internal/handlers"
	"catalog-service/internal/ports"
)

func main() {
	// --- Structured logging setup ---
	// slog is the standard library structured logger (Go 1.21+).
	// In production: output as JSON → Cloud Logging picks it up automatically.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// --- Configuration ---
	// In production: use os.Getenv() + Secret Manager (never hardcode credentials).
	port := getEnv("PORT", "8080")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	useRedis := getEnv("USE_REDIS", "false") == "true"

	// --- Build adapters ---

	// Storage adapter: in-memory for local dev, swap for Firestore/AlloyDB in prod.
	itemStore := store.NewMemoryStore()
	logger.Info("storage adapter initialized", "type", "in-memory")

	// Cache adapter: Redis in prod, NoOp for local dev without Redis running.
	var itemCache ports.ItemCache
	if useRedis {
		redisClient := cache.NewRedisClient(redisAddr, redisPassword, 0)
		// Verify Redis connectivity on startup (fast fail is better than silent degradation)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := redisClient.Ping(ctx).Err(); err != nil {
			logger.Error("redis connection failed — falling back to no-op cache", "err", err)
			itemCache = &cache.NoOpCache{}
		} else {
			itemCache = cache.NewRedisCache(redisClient)
			logger.Info("cache adapter initialized", "type", "redis", "addr", redisAddr)
		}
	} else {
		itemCache = &cache.NoOpCache{}
		logger.Info("cache adapter initialized", "type", "no-op (set USE_REDIS=true to enable)")
	}

	// --- Wire domain service ---
	catalogSvc := domain.NewCatalogService(itemStore, itemCache)

	// --- Wire HTTP handlers ---
	mux := http.NewServeMux()
	catalogHandler := handlers.NewHandler(catalogSvc, logger)
	catalogHandler.RegisterRoutes(mux)

	// --- Start server with graceful shutdown ---
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown: listen for SIGTERM/SIGINT (what GKE sends on pod termination)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
		<-quit
		logger.Info("shutdown signal received, draining connections...")

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("shutdown error", "err", err)
		}
	}()

	logger.Info("catalog-service starting", "port", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
	logger.Info("catalog-service stopped cleanly")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
