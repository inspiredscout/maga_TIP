package notes

import (
	"context"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/mongo"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct{ repo *Repo }

func NewHandler(r *Repo) *Handler { return &Handler{repo: r} }
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) {
	code, msg := 500, "database error"
	if errors.Is(e, mongo.ErrNoDocuments) {
		code, msg = 404, "not found"
	} else if mongo.IsDuplicateKeyError(e) {
		code, msg = 409, "title exists"
	}
	writeJSON(w, code, map[string]string{"error": msg})
}
func (h *Handler) Routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("POST /api/v1/notes", h.create)
	m.HandleFunc("GET /api/v1/notes", h.list)
	m.HandleFunc("GET /api/v1/notes/{id}", h.get)
	m.HandleFunc("PATCH /api/v1/notes/{id}", h.patch)
	m.HandleFunc("DELETE /api/v1/notes/{id}", h.del)
	return m
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); e != nil || strings.TrimSpace(in.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "title required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	n, e := h.repo.Create(ctx, in.Title, in.Content)
	if e != nil {
		fail(w, e)
		return
	}
	writeJSON(w, 201, n)
}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	n, e := h.repo.ByID(ctx, r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	writeJSON(w, 200, n)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	skip, _ := strconv.ParseInt(r.URL.Query().Get("skip"), 10, 64)
	items, e := h.repo.List(ctx, r.URL.Query().Get("q"), limit, skip)
	if e != nil {
		fail(w, e)
		return
	}
	writeJSON(w, 200, items)
}
func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); e != nil || (in.Title == nil && in.Content == nil) || (in.Title != nil && strings.TrimSpace(*in.Title) == "") {
		writeJSON(w, 400, map[string]string{"error": "invalid patch"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	n, e := h.repo.Update(ctx, r.PathValue("id"), in.Title, in.Content)
	if e != nil {
		fail(w, e)
		return
	}
	writeJSON(w, 200, n)
}
func (h *Handler) del(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if e := h.repo.Delete(ctx, r.PathValue("id")); e != nil {
		fail(w, e)
		return
	}
	w.WriteHeader(204)
}
