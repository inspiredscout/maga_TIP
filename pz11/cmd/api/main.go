package main

import (
	httpx "example.com/pz11/internal/http"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8091"
	}
	s := http.Server{Addr: addr, Handler: httpx.New(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
