package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/ai"
	"github.com/angelsinghal/logsense/internal/api"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/config"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/notify"
	"github.com/angelsinghal/logsense/internal/platform/logger"
	"github.com/angelsinghal/logsense/internal/search"
	"github.com/angelsinghal/logsense/internal/services"
	"github.com/angelsinghal/logsense/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pg, err := db.NewPGPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pg.Close()

	redisClient, err := db.NewRedisClient(ctx, cfg.RedisURL, log)
	if err != nil {
		log.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Error("failed to close redis", "error", err)
		}
	}()

	jwtManager, err := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration)
	if err != nil {
		log.Error("failed to initialize jwt", "error", err)
		os.Exit(1)
	}

	cookieCfg := auth.CookieConfigFromEnv()
	cookieCfg.MaxAge = int(jwtManager.Expiration().Seconds())
	authService := services.NewAuthService(pg, jwtManager, cookieCfg)
	userService := services.NewUserService(pg)
	alertRuleService := services.NewAlertRuleService(pg)
	onCallService := services.NewOnCallService(pg)
	observabilityService := services.NewObservabilityService(pg)

	var summarizer ai.Summarizer
	if ai.HasConfiguredProvider(cfg.OpenAIKey, cfg.GeminiKey) {
		summarizer = ai.NewFallbackSummarizer(cfg.OpenAIKey, cfg.GeminiKey, log)
		log.Info("ai summarization enabled", "chain", "openai->gemini")
	} else {
		log.Warn("ai summarization disabled: set OPENAI_API_KEY and/or GEMINI_API_KEY")
	}

	logSearch := initLogSearch(ctx, cfg, log)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		w := worker.New(pg, redisClient, logSearch, summarizer, cfg.WorkerInterval, log)
		w.Start(ctx)
	}()

	resendSender := notify.NewResendSender(cfg.ResendAPIKey, cfg.ResendFromEmail)
	if resendSender.Enabled() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			notificationWorker := worker.NewNotificationWorker(pg, resendSender, 10*time.Second, log)
			notificationWorker.Start(ctx)
		}()
		log.Info("notification delivery enabled", "provider", "resend")
	} else {
		log.Warn("notification delivery disabled: set RESEND_API_KEY and RESEND_FROM_EMAIL")
	}

	handler := api.NewHandler(pg, redisClient, logSearch)
	authHandler := api.NewAuthHandler(authService)
	usersHandler := api.NewUsersHandler(userService)
	alertRulesHandler := api.NewAlertRulesHandler(alertRuleService)
	onCallHandler := api.NewOnCallHandler(onCallService)
	observabilityHandler := api.NewObservabilityHandler(observabilityService)
	router := api.NewRouter(api.RouterConfig{
		Handler:              handler,
		AuthHandler:          authHandler,
		UsersHandler:         usersHandler,
		AlertRulesHandler:    alertRulesHandler,
		OnCallHandler:        onCallHandler,
		ObservabilityHandler: observabilityHandler,
		JWT:                  jwtManager,
		CookieCfg:            cookieCfg,
		RateLimitRPS:         cfg.RateLimitRPS,
		RateLimitBurst:       cfg.RateLimitBurst,
		Logger:               log,
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("server starting",
			"port", cfg.Port,
			"env", cfg.Env,
			"log_level", cfg.LogLevel,
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sig := <-stop

	log.Info("shutdown signal received", "signal", sig.String())
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("http server shutdown failed", "error", err)
	}

	workersDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(workersDone)
	}()

	select {
	case <-workersDone:
		log.Info("background workers stopped")
	case <-shutdownCtx.Done():
		log.Warn("worker shutdown timed out")
	}

	log.Info("shutdown complete")
}

func initLogSearch(ctx context.Context, cfg config.Config, log *slog.Logger) search.LogSearcher {
	if cfg.OpenSearchURL == "" {
		log.Warn("opensearch disabled: set OPENSEARCH_URL for log search")
		return search.NewNoop()
	}

	client, err := search.NewOpenSearch(search.ParseAddresses(cfg.OpenSearchURL), cfg.OpenSearchIndex, log)
	if err != nil {
		log.Error("opensearch client init failed", "error", err)
		return search.NewNoop()
	}

	if err := client.EnsureIndex(ctx); err != nil {
		log.Error("opensearch index setup failed", "error", err)
		return search.NewNoop()
	}

	if err := client.Ping(ctx); err != nil {
		log.Error("opensearch ping failed", "error", err)
		return search.NewNoop()
	}

	log.Info("opensearch enabled", "url", cfg.OpenSearchURL, "index", cfg.OpenSearchIndex)
	return client
}
