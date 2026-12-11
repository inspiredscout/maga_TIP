package main

import (
	"log"
	"net/http"
	"os"

	"example.com/pz04/internal/task"
	myMW "example.com/pz04/pkg/middleware"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func newRouter() http.Handler {
	m := chi.NewRouter()
	m.Use(chimw.RequestID, chimw.Recoverer, myMW.Logger, myMW.SimpleCORS)
	m.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) })
	m.Mount("/api/tasks", task.NewHandler(task.NewRepo()).Routes())
	return m
}
func main() {
	p := os.Getenv("PORT")
	if p == "" {
		p = "8080"
	}
	log.Fatal(http.ListenAndServe(":"+p, newRouter()))
}
