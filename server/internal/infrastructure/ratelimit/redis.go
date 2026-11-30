package ratelimit

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisLimiter struct {
	client   *redis.Client
	rpmLimit int
	tpmLimit int
	window   time.Duration
}

func NewRedis(addr string, rpm, tpm int) (*RedisLimiter, error) {
	if rpm <= 0 {
		rpm = 60
	}
	if tpm <= 0 {
		tpm = 200_000
	}
	c := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &RedisLimiter{client: c, rpmLimit: rpm, tpmLimit: tpm, window: time.Minute}, nil
}

func (r *RedisLimiter) Close() error {
	return r.client.Close()
}

func (r *RedisLimiter) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisLimiter) windowKey(kind, keyID string) string {
	bucket := time.Now().UTC().Format("200601021504")
	return fmt.Sprintf("%s:%s:%s", kind, keyID, bucket)
}

// Allow increments the fixed-window RPM counter. On Redis errors, fail-open (allow).
func (r *RedisLimiter) Allow(keyID string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	key := r.windowKey("rpm", keyID)
	n, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		log.Printf("ratelimit redis rpm: %v (fail-open)", err)
		return true
	}
	if n == 1 {
		_ = r.client.Expire(ctx, key, r.window+time.Second).Err()
	}
	return n <= int64(r.rpmLimit)
}

func (r *RedisLimiter) ReserveTPM(keyID string, tokens int) bool {
	if tokens < 0 {
		tokens = 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	key := r.windowKey("tpm", keyID)
	n, err := r.client.IncrBy(ctx, key, int64(tokens)).Result()
	if err != nil {
		log.Printf("ratelimit redis tpm: %v (fail-open)", err)
		return true
	}
	if n == int64(tokens) {
		_ = r.client.Expire(ctx, key, r.window+time.Second).Err()
	}
	if n > int64(r.tpmLimit) {
		_, _ = r.client.DecrBy(ctx, key, int64(tokens)).Result()
		return false
	}
	return true
}

func (r *RedisLimiter) AddTPM(keyID string, tokens int) {
	if tokens <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	key := r.windowKey("tpm", keyID)
	n, err := r.client.IncrBy(ctx, key, int64(tokens)).Result()
	if err != nil {
		log.Printf("ratelimit redis tpm add: %v (fail-open)", err)
		return
	}
	if n == int64(tokens) {
		_ = r.client.Expire(ctx, key, r.window+time.Second).Err()
	}
}
