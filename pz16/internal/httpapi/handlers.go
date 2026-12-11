package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"tip/pz16/internal/models"
	"tip/pz16/internal/service"
)

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}
func failure(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrValidation) {
		send(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		send(w, 404, map[string]string{"error": "not found"})
		return
	}
	log.Print(err)
	send(w, 500, map[string]string{"error": "database error"})
}
func decode(r *http.Request, n *models.Note) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := d.Decode(n); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	return nil
}
func New(s service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var n models.Note
		if err := decode(r, &n); err != nil {
			send(w, 400, map[string]string{"error": "bad JSON"})
			return
		}
		if err := s.Create(r.Context(), &n); err != nil {
			failure(w, err)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("/notes/%d", n.ID))
		send(w, 201, n)
	})
	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			send(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		n, err := s.Get(r.Context(), id)
		if err != nil {
			failure(w, err)
			return
		}
		send(w, 200, n)
	})
	mux.HandleFunc("PUT /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			send(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		var n models.Note
		if err = decode(r, &n); err != nil {
			send(w, 400, map[string]string{"error": "bad JSON"})
			return
		}
		n.ID = id
		if err = s.Update(r.Context(), &n); err != nil {
			failure(w, err)
			return
		}
		send(w, 200, n)
	})
	mux.HandleFunc("DELETE /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			send(w, 400, map[string]string{"error": "invalid id"})
			return
		}
		if err = s.Delete(r.Context(), id); err != nil {
			failure(w, err)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		var after int64
		var err error
		if raw := r.URL.Query().Get("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 || limit > 100 {
				send(w, 400, map[string]string{"error": "limit must be 1..100"})
				return
			}
		}
		if raw := r.URL.Query().Get("after"); raw != "" {
			after, err = strconv.ParseInt(raw, 10, 64)
			if err != nil || after < 0 {
				send(w, 400, map[string]string{"error": "invalid after"})
				return
			}
		}
		notes, err := s.List(r.Context(), after, limit)
		if err != nil {
			failure(w, err)
			return
		}
		send(w, 200, notes)
	})
	return mux
}
