package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env              string
	Port             string
	DatabaseURL      string
	RedisURL         string
	JWTSecret        string
	JWTExpiration    time.Duration
	OpenSearchURL    string
	OpenSearchIndex  string
	OpenAIKey        string
	GeminiKey        string
	ResendAPIKey     string
	ResendFromEmail  string
	LogLevel         string
	WorkerInterval   time.Duration
	RateLimitRPS     float64
	RateLimitBurst   int
	ShutdownTimeout  time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Env:             envOrDefault("ENV", "development"),
		Port:            envOrDefault("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisURL:        envOrDefault("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		OpenSearchURL:   os.Getenv("OPENSEARCH_URL"),
		OpenSearchIndex: envOrDefault("OPENSEARCH_INDEX", "log_events"),
		OpenAIKey:       os.Getenv("OPENAI_API_KEY"),
		GeminiKey:       os.Getenv("GEMINI_API_KEY"),
		ResendAPIKey:    os.Getenv("RESEND_API_KEY"),
		ResendFromEmail: os.Getenv("RESEND_FROM_EMAIL"),
		LogLevel:        envOrDefault("LOG_LEVEL", "info"),
		WorkerInterval:  parseDuration(os.Getenv("WORKER_INTERVAL"), 30*time.Second),
		RateLimitRPS:    parseFloat(os.Getenv("RATE_LIMIT_RPS"), 50),
		RateLimitBurst:  parseInt(os.Getenv("RATE_LIMIT_BURST"), 100),
		ShutdownTimeout: parseDuration(os.Getenv("SHUTDOWN_TIMEOUT"), 15*time.Second),
	}

	var err error
	cfg.JWTExpiration, err = time.ParseDuration(envOrDefault("JWT_EXPIRATION", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("JWT_EXPIRATION: %w", err)
	}

	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}
	if c.isProduction() && len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
	}
	if c.RedisURL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	if c.RateLimitRPS <= 0 {
		return fmt.Errorf("RATE_LIMIT_RPS must be positive")
	}
	if c.RateLimitBurst <= 0 {
		return fmt.Errorf("RATE_LIMIT_BURST must be positive")
	}
	if c.Port == "" {
		return fmt.Errorf("PORT is required")
	}
	return nil
}

func (c Config) IsProduction() bool {
	return c.isProduction()
}

func (c Config) isProduction() bool {
	switch strings.ToLower(c.Env) {
	case "production", "prod":
		return true
	default:
		return false
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDuration(raw string, fallback time.Duration) time.Duration {
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}

func parseFloat(raw string, fallback float64) float64 {
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return v
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
