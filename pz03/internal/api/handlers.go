package api

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/pz03/internal/storage"
)

func NewRouter() http.Handler {
	m := http.NewServeMux()
	s := storage.NewMemoryStore()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	m.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if r.Header.Get("Content-Type") != "" && (err != nil || media != "application/json") {
			fail(w, 400, "Content-Type must be application/json")
			return
		}
		var v struct {
			Title string `json:"title"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		d.DisallowUnknownFields()
		if d.Decode(&v) != nil || d.Decode(&struct{}{}) != io.EOF {
			fail(w, 400, "invalid json")
			return
		}
		v.Title = strings.TrimSpace(v.Title)
		if v.Title == "" {
			fail(w, 400, "title is required")
			return
		}
		if n := utf8.RuneCountInString(v.Title); n < 3 || n > 140 {
			fail(w, 422, "title must contain 3 to 140 characters")
			return
		}
		JSON(w, 201, s.Create(v.Title))
	})
	m.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		tasks := s.List()
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		out := tasks[:0]
		for _, t := range tasks {
			if strings.Contains(strings.ToLower(t.Title), q) {
				out = append(out, t)
			}
		}
		JSON(w, 200, out)
	})
	m.HandleFunc("GET /tasks/", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if strings.Contains(raw, "/") {
			fail(w, 404, "invalid path")
			return
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			fail(w, 400, "invalid id")
			return
		}
		t, err := s.Get(id)
		if err != nil {
			fail(w, 404, "task not found")
			return
		}
		JSON(w, 200, t)
	})
	m.HandleFunc("PATCH /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			fail(w, 400, "invalid id")
			return
		}
		var v struct {
			Done *bool `json:"done"`
		}
		d := json.NewDecoder(r.Body)
		d.DisallowUnknownFields()
		if d.Decode(&v) != nil || v.Done == nil || d.Decode(&struct{}{}) != io.EOF {
			fail(w, 400, "done is required")
			return
		}
		t, err := s.SetDone(id, *v.Done)
		if err != nil {
			fail(w, 404, "task not found")
			return
		}
		JSON(w, 200, t)
	})
	m.HandleFunc("DELETE /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			fail(w, 400, "invalid id")
			return
		}
		if s.Delete(id) != nil {
			fail(w, 404, "task not found")
			return
		}
		w.WriteHeader(204)
	})
	return Logging(CORS(m))
}
