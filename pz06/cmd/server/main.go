package main

import (
	"example.com/pz6/internal/db"
	"example.com/pz6/internal/httpapi"
	"example.com/pz6/internal/models"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("set DB_DSN")
	}
	d, e := db.Connect(dsn)
	if e != nil {
		log.Fatal(e)
	}
	s, e := d.DB()
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	if e = d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); e != nil {
		log.Fatal(e)
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8086"
	}
	server := &http.Server{Addr: addr, Handler: httpapi.BuildRouter(d), ReadHeaderTimeout: 5 * time.Second}
	log.Println("listening", addr)
	log.Fatal(server.ListenAndServe())
}
