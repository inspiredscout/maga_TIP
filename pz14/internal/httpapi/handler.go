package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tip/pz14/internal/notes"
)

func New(s notes.Store) http.Handler {
	mux := http.NewServeMux()
	send := func(w http.ResponseWriter, data []notes.Note, err error) {
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			http.Error(w, "database error", 500)
			return
		}
		json.NewEncoder(w).Encode(data)
	}
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := 20
		var before int64
		var offset int
		var err error
		if raw := q.Get("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 || limit > 100 {
				http.Error(w, "bad limit", 400)
				return
			}
		}
		if raw := q.Get("before"); raw != "" {
			before, err = strconv.ParseInt(raw, 10, 64)
			if err != nil || before < 0 {
				http.Error(w, "bad cursor", 400)
				return
			}
		}
		if raw := q.Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 {
				http.Error(w, "bad offset", 400)
				return
			}
		}
		data, err := s.Page(r.Context(), before, offset, limit, q.Get("mode") == "slow")
		send(w, data, err)
	})
	mux.HandleFunc("GET /batch", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.Split(r.URL.Query().Get("ids"), ",")
		if len(raw) > 100 {
			http.Error(w, "too many ids", 400)
			return
		}
		ids := make([]int64, 0, len(raw))
		for _, v := range raw {
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil || id < 1 {
				http.Error(w, "bad id", 400)
				return
			}
			ids = append(ids, id)
		}
		if r.URL.Query().Get("mode") == "slow" {
			data := []notes.Note{}
			for _, id := range ids {
				one, err := s.Batch(r.Context(), []int64{id})
				if err != nil {
					send(w, nil, err)
					return
				}
				data = append(data, one...)
			}
			send(w, data, nil)
			return
		}
		data, err := s.Batch(r.Context(), ids)
		send(w, data, err)
	})
	return mux
}
