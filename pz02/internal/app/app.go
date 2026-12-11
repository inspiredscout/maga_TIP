package app

import (
	"fmt"
	"net/http"
	"os"

	"example.com/pz02/internal/app/handlers"
	"example.com/pz02/utils"
)

func NewHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Hello, Go project structure!")
	})
	m.HandleFunc("GET /ping", handlers.Ping)
	m.HandleFunc("GET /fail", func(w http.ResponseWriter, r *http.Request) { utils.WriteErr(w, 400, "bad_request_example") })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = utils.NewID16()
		}
		r.Header.Set("X-Request-Id", id)
		w.Header().Set("X-Request-Id", id)
		utils.LogRequest(r)
		m.ServeHTTP(w, r)
	})
}
func Run() error {
	p := os.Getenv("PORT")
	if p == "" {
		p = "8080"
	}
	return http.ListenAndServe(":"+p, NewHandler())
}
