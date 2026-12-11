package cache

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"
)

type Cache struct{ rdb *redis.Client }

func New(addr string) *Cache  { return &Cache{rdb: redis.NewClient(&redis.Options{Addr: addr, DB: 7})} }
func (c *Cache) Close() error { return c.rdb.Close() }
func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, "pz07:"+key, value, ttl).Err()
}
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, "pz07:"+key).Result()
}
func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.rdb.PTTL(ctx, "pz07:"+key).Result()
}
