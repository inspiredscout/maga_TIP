package cache

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"
)

func Router(c *Cache) http.Handler {
	m := http.NewServeMux()
	for _, path := range []string{"/set", "/get", "/ttl"} {
		m.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			key := r.URL.Query().Get("key")
			if key == "" {
				http.Error(w, "key required", 400)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			var e error
			switch r.URL.Path {
			case "/set":
				v := r.URL.Query().Get("value")
				if v == "" {
					http.Error(w, "key and value required", 400)
					return
				}
				e = c.Set(ctx, key, v, 10*time.Second)
				if e == nil {
					fmt.Fprintf(w, "OK: %s=%s (TTL 10s)", key, v)
				}
			case "/get":
				var v string
				v, e = c.Get(ctx, key)
				if e == nil {
					fmt.Fprintf(w, "VALUE: %s=%s", key, v)
				}
			case "/ttl":
				var ttl time.Duration
				ttl, e = c.TTL(ctx, key)
				if e == nil {
					fmt.Fprintf(w, "TTL for %s: %v", key, ttl)
				}
			}
			if errors.Is(e, redis.Nil) {
				http.Error(w, "not found", 404)
			} else if e != nil {
				http.Error(w, "redis unavailable", 503)
			}
		})
	}
	return m
}
