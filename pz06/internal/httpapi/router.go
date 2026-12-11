package httpapi

import (
	"gorm.io/gorm"
	"net/http"
)

func BuildRouter(d *gorm.DB) http.Handler {
	h := &Handlers{db: d}
	r := http.NewServeMux()
	r.HandleFunc("POST /users", h.CreateUser)
	r.HandleFunc("POST /notes", h.CreateNote)
	r.HandleFunc("GET /notes/{id}", h.GetNoteByID)
	r.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	return r
}
