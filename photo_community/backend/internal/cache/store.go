package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	client *redis.Client
}

func NewStore(client *redis.Client) *Store {
	return &Store{client: client}
}

func (s *Store) GetInt64(ctx context.Context, key string) (int64, bool) {
	if s == nil || s.client == nil || key == "" {
		return 0, false
	}
	value, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return 0, false
	}
	if err != nil {
		log.Printf("redis cache get int64 failed key=%s: %v", key, err)
		return 0, false
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		log.Printf("redis cache parse int64 failed key=%s: %v", key, err)
		return 0, false
	}
	return parsed, true
}

func (s *Store) SetInt64(ctx context.Context, key string, value int64, ttl time.Duration) {
	if s == nil || s.client == nil || key == "" {
		return
	}
	if err := s.client.Set(ctx, key, strconv.FormatInt(value, 10), ttl).Err(); err != nil {
		log.Printf("redis cache set int64 failed key=%s: %v", key, err)
	}
}

func (s *Store) GetJSON(ctx context.Context, key string, dest any) bool {
	if s == nil || s.client == nil || key == "" || dest == nil {
		return false
	}
	value, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return false
	}
	if err != nil {
		log.Printf("redis cache get json failed key=%s: %v", key, err)
		return false
	}
	if err := json.Unmarshal(value, dest); err != nil {
		log.Printf("redis cache decode json failed key=%s: %v", key, err)
		return false
	}
	return true
}

func (s *Store) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) {
	if s == nil || s.client == nil || key == "" {
		return
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		log.Printf("redis cache encode json failed key=%s: %v", key, err)
		return
	}
	if err := s.client.Set(ctx, key, encoded, ttl).Err(); err != nil {
		log.Printf("redis cache set json failed key=%s: %v", key, err)
	}
}

func (s *Store) Del(ctx context.Context, keys ...string) {
	if s == nil || s.client == nil || len(keys) == 0 {
		return
	}
	filtered := keys[:0]
	for _, key := range keys {
		if key != "" {
			filtered = append(filtered, key)
		}
	}
	if len(filtered) == 0 {
		return
	}
	if err := s.client.Del(ctx, filtered...).Err(); err != nil {
		log.Printf("redis cache delete failed keys=%v: %v", filtered, err)
	}
}
