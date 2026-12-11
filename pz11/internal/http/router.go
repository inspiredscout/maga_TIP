package httpx

import (
	"example.com/pz11/internal/core/service"
	"example.com/pz11/internal/http/handlers"
	"example.com/pz11/internal/repo"
	"net/http"
)

func New() http.Handler {
	h := handlers.Handler{Service: service.Notes{Repo: repo.New()}}
	m := http.NewServeMux()
	m.HandleFunc("GET /api/v1/notes", h.List)
	m.HandleFunc("POST /api/v1/notes", h.Create)
	m.HandleFunc("GET /api/v1/notes/{id}", h.Get)
	m.HandleFunc("PATCH /api/v1/notes/{id}", h.Patch)
	m.HandleFunc("DELETE /api/v1/notes/{id}", h.Delete)
	return m
}
