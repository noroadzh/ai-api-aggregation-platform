package ratelimit

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func NewRedis(addr string, rpm int) (*RedisLimiter, error) {
	if rpm <= 0 {
		rpm = 60
	}
	c := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &RedisLimiter{client: c, limit: rpm, window: time.Minute}, nil
}

func (r *RedisLimiter) Close() error {
	return r.client.Close()
}

func (r *RedisLimiter) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Allow increments the fixed-window counter. On Redis errors, fail-open (allow).
func (r *RedisLimiter) Allow(keyID string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	bucket := time.Now().UTC().Format("200601021504")
	key := fmt.Sprintf("rpm:%s:%s", keyID, bucket)
	n, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		log.Printf("ratelimit redis incr: %v (fail-open)", err)
		return true
	}
	if n == 1 {
		_ = r.client.Expire(ctx, key, r.window+time.Second).Err()
	}
	return n <= int64(r.limit)
}
