package db

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const LogEventQueueKey = "logsense:log_events"

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient(ctx context.Context, redisURL string) (*RedisClient, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis config: %w", err)
	}

	client := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &RedisClient{Client: client}, nil
}

// NewRedis is an alias for NewRedisClient.
func NewRedis(ctx context.Context, redisURL string) (*RedisClient, error) {
	return NewRedisClient(ctx, redisURL)
}

func (r *RedisClient) Close() error {
	if r == nil || r.Client == nil {
		return nil
	}
	return r.Client.Close()
}

func (r *RedisClient) Ping(ctx context.Context) error {
	return r.Client.Ping(ctx).Err()
}

func (r *RedisClient) PushLogEvent(ctx context.Context, payload string) error {
	return r.Client.RPush(ctx, LogEventQueueKey, payload).Err()
}

func (r *RedisClient) DrainEvents(ctx context.Context, max int) ([]string, error) {
	if max <= 0 {
		max = 500
	}

	items := make([]string, 0, min(max, 256))
	for range max {
		val, err := r.Client.LPop(ctx, LogEventQueueKey).Result()
		if err == redis.Nil {
			break
		}
		if err != nil {
			return items, fmt.Errorf("drain events: %w", err)
		}
		items = append(items, val)
	}
	return items, nil
}

func (r *RedisClient) QueueLength(ctx context.Context) (int64, error) {
	return r.Client.LLen(ctx, LogEventQueueKey).Result()
}
