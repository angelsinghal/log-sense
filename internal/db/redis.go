package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/angelsinghal/logsense/internal/metrics"
)

const LogEventQueueKey = "logsense:log_events"

type RedisClient struct {
	mu       sync.RWMutex
	client   *redis.Client
	redisURL string
	logger   *slog.Logger
}

func NewRedisClient(ctx context.Context, redisURL string, logger *slog.Logger) (*RedisClient, error) {
	if logger == nil {
		logger = slog.Default()
	}

	r := &RedisClient{
		redisURL: redisURL,
		logger:   logger,
	}
	if err := r.connect(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

// NewRedis is an alias for NewRedisClient.
func NewRedis(ctx context.Context, redisURL string) (*RedisClient, error) {
	return NewRedisClient(ctx, redisURL, slog.Default())
}

func (r *RedisClient) connect(ctx context.Context) error {
	opts, err := redis.ParseURL(r.redisURL)
	if err != nil {
		return fmt.Errorf("parse redis config: %w", err)
	}

	client := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("ping redis: %w", err)
	}

	r.mu.Lock()
	if r.client != nil {
		_ = r.client.Close()
	}
	r.client = client
	r.mu.Unlock()
	return nil
}

func (r *RedisClient) reconnect(ctx context.Context) error {
	metrics.RedisReconnectsTotal.Add(1)
	r.logger.Warn("reconnecting to redis")

	backoff := 200 * time.Millisecond
	for attempt := 1; attempt <= 5; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := r.connect(ctx); err == nil {
			r.logger.Info("redis reconnected", "attempt", attempt)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}
	return fmt.Errorf("redis reconnect failed after retries")
}

func (r *RedisClient) withRetry(ctx context.Context, op string, fn func(*redis.Client) error) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		client := r.getClient()
		if client == nil {
			lastErr = fmt.Errorf("redis client unavailable")
		} else {
			lastErr = fn(client)
			if lastErr == nil {
				return nil
			}
		}

		if !isRedisRetryable(lastErr) {
			return fmt.Errorf("%s: %w", op, lastErr)
		}
		if err := r.reconnect(ctx); err != nil {
			return fmt.Errorf("%s: %w (reconnect failed: %v)", op, lastErr, err)
		}
	}
	return fmt.Errorf("%s: %w", op, lastErr)
}

func isRedisRetryable(err error) bool {
	if err == nil || errors.Is(err, redis.Nil) {
		return false
	}
	if errors.Is(err, redis.ErrClosed) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "broken pipe")
}

func (r *RedisClient) getClient() *redis.Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.client
}

func (r *RedisClient) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.client == nil {
		return nil
	}
	err := r.client.Close()
	r.client = nil
	return err
}

func (r *RedisClient) Ping(ctx context.Context) error {
	return r.withRetry(ctx, "ping", func(client *redis.Client) error {
		return client.Ping(ctx).Err()
	})
}

func (r *RedisClient) PushLogEvent(ctx context.Context, payload string) error {
	return r.withRetry(ctx, "push log event", func(client *redis.Client) error {
		return client.RPush(ctx, LogEventQueueKey, payload).Err()
	})
}

func (r *RedisClient) DrainEvents(ctx context.Context, max int) ([]string, error) {
	if max <= 0 {
		max = 500
	}

	items := make([]string, 0, min(max, 256))
	err := r.withRetry(ctx, "drain events", func(client *redis.Client) error {
		items = items[:0]
		for range max {
			val, err := client.LPop(ctx, LogEventQueueKey).Result()
			if err == redis.Nil {
				return nil
			}
			if err != nil {
				return err
			}
			items = append(items, val)
		}
		return nil
	})
	return items, err
}

func (r *RedisClient) QueueLength(ctx context.Context) (int64, error) {
	var length int64
	err := r.withRetry(ctx, "queue length", func(client *redis.Client) error {
		var err error
		length, err = client.LLen(ctx, LogEventQueueKey).Result()
		return err
	})
	return length, err
}
