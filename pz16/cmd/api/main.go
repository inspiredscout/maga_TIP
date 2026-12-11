package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"time"
	"tip/pz16/internal/db"
	"tip/pz16/internal/httpapi"
	"tip/pz16/internal/repo"
	"tip/pz16/internal/service"
)

func main() {
	conn, err := sql.Open("postgres", os.Getenv("DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(8)
	conn.SetMaxIdleConns(4)
	conn.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = db.Migrate(ctx, conn, "pz16"); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8086"
	}
	log.Fatal(http.ListenAndServe(addr, httpapi.New(service.Service{Notes: repo.NoteRepo{DB: conn, Schema: "pz16"}})))
}
