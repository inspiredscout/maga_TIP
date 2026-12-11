package cache

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"os"
	"testing"
	"time"
)

func TestSetGetTTL(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR is not set")
	}
	c := New(addr)
	defer c.Close()
	ctx := context.Background()
	key := fmt.Sprint("test-", time.Now().UnixNano())
	if e := c.Set(ctx, key, "hello", 100*time.Millisecond); e != nil {
		t.Fatal(e)
	}
	v, e := c.Get(ctx, key)
	if e != nil || v != "hello" {
		t.Fatalf("%s %v", v, e)
	}
	ttl, e := c.TTL(ctx, key)
	if e != nil || ttl <= 0 || ttl > 100*time.Millisecond {
		t.Fatalf("%s %v", ttl, e)
	}
	time.Sleep(150 * time.Millisecond)
	if _, e = c.Get(ctx, key); !errors.Is(e, redis.Nil) {
		t.Fatalf("expired key: %v", e)
	}
}
