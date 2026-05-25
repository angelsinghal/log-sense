package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shahzad/logsense/internal/ai"
	"github.com/shahzad/logsense/internal/api"
	"github.com/shahzad/logsense/internal/db"
	"github.com/shahzad/logsense/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	port := envOrDefault("PORT", "8080")
	databaseURL := envOrDefault("DATABASE_URL", "postgres://logsense:logsense@localhost:5432/logsense?sslmode=disable")
	redisURL := envOrDefault("REDIS_URL", "redis://localhost:6379/0")

	openAIKey := os.Getenv("OPENAI_API_KEY")
	geminiKey := os.Getenv("GEMINI_API_KEY")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pg, err := db.NewPGPool(ctx, databaseURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pg.Close()

	redisClient, err := db.NewRedisClient(ctx, redisURL)
	if err != nil {
		logger.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("failed to close redis", "error", err)
		}
	}()

	var summarizer ai.Summarizer
	if ai.HasConfiguredProvider(openAIKey, geminiKey) {
		summarizer = ai.NewFallbackSummarizer(openAIKey, geminiKey, logger)
		logger.Info("ai summarization enabled", "chain", "openai->gemini")
	} else {
		logger.Warn("ai summarization disabled: set OPENAI_API_KEY and/or GEMINI_API_KEY")
	}

	w := worker.New(pg, redisClient, summarizer, 30*time.Second, logger)
	go w.Start(ctx)

	handler := api.NewHandler(pg, redisClient)
	router := api.NewRouter(handler)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "error", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
