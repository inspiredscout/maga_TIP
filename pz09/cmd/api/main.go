package main

import (
	"database/sql"
	"example.com/pz09/internal/app"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	cost := 12
	if s := os.Getenv("BCRYPT_COST"); s != "" {
		v, e := strconv.Atoi(s)
		if e != nil {
			log.Fatal(e)
		}
		cost = v
	}
	db, e := sql.Open("pgx", os.Getenv("DB_DSN"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	h, e := app.New(db, cost)
	if e != nil {
		log.Fatal(e)
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8089"
	}
	s := http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
