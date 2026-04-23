// Package redisclient provides a small Redis wrapper similar to the Python RedisController.
package redisclient

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go-gin-template/internal/config"
)

// Client is the app-wide Redis client.
var Client *redis.Client

// Connect builds the global client (call once at startup).
func Connect(cfg *config.Redis) *redis.Client {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		DB:       cfg.DB,
		Password: cfg.Password,
	})
	return Client
}

// Set stores a value with optional TTL in seconds. Zero ttl uses 1h default.
func Set(ctx context.Context, key, value string, ttlSec int) error {
	ttl := time.Duration(ttlSec) * time.Second
	if ttlSec <= 0 {
		ttl = time.Hour
	}
	return Client.Set(ctx, key, value, ttl).Err()
}

// Get returns a string value or empty string and redis.Nil if missing.
func Get(ctx context.Context, key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// Delete removes a key.
func Delete(ctx context.Context, key string) error {
	return Client.Del(ctx, key).Err()
}

// SetJSON marshals v to JSON and sets with TTL.
func SetJSON(ctx context.Context, key string, v any, ttlSec int) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return Set(ctx, key, string(b), ttlSec)
}
