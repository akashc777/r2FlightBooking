package cache

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

type Cache struct {
	l1    sync.Map // In-memory L1 cache
	l2    sync.Map // In-memory L2 cache
	redis *redis.Client
}

func NewCache(redisClient *redis.Client) *Cache {
	return &Cache{redis: redisClient}
}

func (c *Cache) GetL1(key string) (interface{}, bool) {
	val, ok := c.l1.Load(key)
	return val, ok
}

func (c *Cache) SetL1(key string, value interface{}, ttl time.Duration) {
	c.l1.Store(key, value)
	time.AfterFunc(ttl, func() { c.l1.Delete(key) })
}

func (c *Cache) GetL2(key string) (interface{}, bool) {
	val, ok := c.l2.Load(key)
	return val, ok
}

func (c *Cache) SetL2(key string, value interface{}, ttl time.Duration) {
	c.l2.Store(key, value)
	time.AfterFunc(ttl, func() { c.l2.Delete(key) })
}

func (c *Cache) GetRedis(ctx context.Context, key string) (string, error) {
	return c.redis.Get(ctx, key).Result()
}

func (c *Cache) SetRedis(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.redis.Set(ctx, key, data, ttl).Err()
}
