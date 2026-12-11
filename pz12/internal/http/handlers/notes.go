package handlers

import (
	"encoding/json"
	"errors"
	"example.com/pz12/internal/api"
	"example.com/pz12/internal/core"
	"example.com/pz12/internal/core/service"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct{ Service service.Notes }

func Write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status != 204 {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func failure(w http.ResponseWriter, e error) {
	status := 500
	msg := "internal_error"
	if errors.Is(e, core.ErrNotFound) {
		status = 404
		msg = "not_found"
	}
	if errors.Is(e, core.ErrInvalid) {
		status = 400
		msg = "invalid_input"
	}
	Write(w, status, map[string]string{"error": msg})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		failure(w, core.ErrInvalid)
		return false
	}
	return true
}
func id(w http.ResponseWriter, r *http.Request) (int64, bool) {
	n, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || n <= 0 {
		failure(w, core.ErrInvalid)
		return 0, false
	}
	return n, true
}
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := 1, 100
	for _, p := range []struct {
		name  string
		value *int
	}{{"page", &page}, {"limit", &limit}} {
		if raw := r.URL.Query().Get(p.name); raw != "" {
			v, e := strconv.Atoi(raw)
			if e != nil || v < 1 || (p.name == "limit" && v > 100) {
				failure(w, core.ErrInvalid)
				return
			}
			*p.value = v
		}
	}
	out := make([]core.Note, 0)
	q := strings.ToLower(r.URL.Query().Get("q"))
	for _, n := range h.Service.List() {
		if strings.Contains(strings.ToLower(n.Title), q) {
			out = append(out, n)
		}
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(len(out)))
	start := len(out)
	if page-1 <= len(out)/limit {
		start = (page - 1) * limit
	}
	end := start + limit
	if end > len(out) {
		end = len(out)
	}
	Write(w, 200, out[start:end])
}
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in api.NoteCreate
	if !decode(w, r, &in) {
		return
	}
	content := ""
	if in.Content != nil {
		content = *in.Content
	}
	n, e := h.Service.Create(in.Title, content)
	if e != nil {
		failure(w, e)
		return
	}
	w.Header().Set("Location", "/api/v1/notes/"+strconv.FormatInt(n.Id, 10))
	Write(w, 201, n)
}
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	n, ok := id(w, r)
	if !ok {
		return
	}
	v, e := h.Service.Get(n)
	if e != nil {
		failure(w, e)
		return
	}
	Write(w, 200, v)
}
func (h Handler) Patch(w http.ResponseWriter, r *http.Request) {
	n, ok := id(w, r)
	if !ok {
		return
	}
	var in core.Update
	if !decode(w, r, &in) {
		return
	}
	v, e := h.Service.Patch(n, in)
	if e != nil {
		failure(w, e)
		return
	}
	Write(w, 200, v)
}
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	n, ok := id(w, r)
	if !ok {
		return
	}
	if e := h.Service.Delete(n); e != nil {
		failure(w, e)
		return
	}
	Write(w, 204, nil)
}
