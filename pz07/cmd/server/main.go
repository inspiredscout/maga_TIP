package main

import (
	"example.com/pz7/internal/cache"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:56379"
	}
	c := cache.New(addr)
	defer c.Close()
	addr = os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8087"
	}
	s := &http.Server{Addr: addr, Handler: cache.Router(c), ReadHeaderTimeout: 5 * time.Second}
	log.Println("listening", addr)
	log.Fatal(s.ListenAndServe())
}
