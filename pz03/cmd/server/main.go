package main

import (
	"log"
	"net/http"
	"os"

	"example.com/pz03/internal/api"
)

func main() {
	p := os.Getenv("PORT")
	if p == "" {
		p = "8080"
	}
	log.Fatal(http.ListenAndServe(":"+p, api.NewRouter()))
}
