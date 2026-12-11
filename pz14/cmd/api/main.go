package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"tip/pz14/internal/httpapi"
	"tip/pz14/internal/notes"
)

func main() {
	ctx := context.Background()
	db, err := notes.Open(ctx, os.Getenv("DB_DSN"), 8)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	s := notes.Store{DB: db}
	if err = s.Migrate(ctx); err != nil {
		log.Fatal(err)
	}
	if err = s.Optimize(ctx); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8084"
	}
	log.Fatal(http.ListenAndServe(addr, httpapi.New(s)))
}
