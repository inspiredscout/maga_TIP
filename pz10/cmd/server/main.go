package main

import (
	"example.com/pz10/internal/app"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	ttl := 15 * time.Minute
	if v := os.Getenv("JWT_TTL"); v != "" {
		var e error
		ttl, e = time.ParseDuration(v)
		if e != nil {
			log.Fatal(e)
		}
	}
	h, e := app.New([]byte(os.Getenv("JWT_SECRET")), ttl)
	if e != nil {
		log.Fatal(e)
	}
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8090"
	}
	s := http.Server{Addr: ":" + port, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
