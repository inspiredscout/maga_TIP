package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/pz6/internal/models"
	"gorm.io/gorm"
	"net/http"
	"strings"
	"time"
)

type Handlers struct{ db *gorm.DB }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); e != nil || strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Email) == "" {
		writeErr(w, 400, "name and email required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	u := models.User{Name: in.Name, Email: in.Email}
	if e := h.db.WithContext(ctx).Create(&u).Error; e != nil {
		if errors.Is(e, gorm.ErrDuplicatedKey) {
			writeErr(w, 409, "email exists")
		} else {
			writeErr(w, 500, "database error")
		}
		return
	}
	writeJSON(w, 201, u)
}
