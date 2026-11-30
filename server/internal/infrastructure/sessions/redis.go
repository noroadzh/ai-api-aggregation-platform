package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/redis/go-redis/v9"
)

const redisKeyPrefix = "aigw:sess:"

type Redis struct {
	client *redis.Client
}

func NewRedis(addr string) (*Redis, error) {
	c := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &Redis{client: c}, nil
}

func NewRedisFromClient(c *redis.Client) *Redis {
	return &Redis{client: c}
}

func (r *Redis) Close() error {
	return r.client.Close()
}

func (r *Redis) Client() *redis.Client { return r.client }

func (r *Redis) Put(sess entity.Session) error {
	ttl := time.Until(sess.ExpiresAt)
	if ttl <= 0 {
		return fmt.Errorf("session already expired")
	}
	b, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return r.client.Set(ctx, redisKeyPrefix+sess.Token, b, ttl).Err()
}

func (r *Redis) Get(token string) (entity.Session, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	b, err := r.client.Get(ctx, redisKeyPrefix+token).Bytes()
	if err != nil {
		return entity.Session{}, false
	}
	var sess entity.Session
	if json.Unmarshal(b, &sess) != nil {
		return entity.Session{}, false
	}
	if time.Now().After(sess.ExpiresAt) {
		return entity.Session{}, false
	}
	return sess, true
}

func (r *Redis) Delete(token string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return r.client.Del(ctx, redisKeyPrefix+token).Err()
}
