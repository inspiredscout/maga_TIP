package main

import (
	"context"
	"example.com/pz8/internal/db"
	"example.com/pz8/internal/notes"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:57017"
	}
	name := os.Getenv("MONGO_DB")
	if name == "" {
		name = "pz08"
	}
	d, e := db.ConnectMongo(context.Background(), uri, name)
	if e != nil {
		log.Fatal(e)
	}
	defer d.Client.Disconnect(context.Background())
	r, e := notes.NewRepo(d.Database)
	if e != nil {
		log.Fatal(e)
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8088"
	}
	s := &http.Server{Addr: addr, Handler: notes.NewHandler(r).Routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Println("listening", addr)
	log.Fatal(s.ListenAndServe())
}
