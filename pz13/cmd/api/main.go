package main

import (
	"log"
	"net/http"
	"os"
	"tip/pz13/internal/httpapi"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8083"
	}
	log.Fatal(http.ListenAndServe(addr, httpapi.New()))
}
