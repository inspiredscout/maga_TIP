package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/pz6/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (h *Handlers) CreateNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string   `json:"title"`
		Content string   `json:"content"`
		UserID  uint     `json:"userId"`
		Tags    []string `json:"tags"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); e != nil || strings.TrimSpace(in.Title) == "" || in.UserID == 0 {
		writeErr(w, 400, "title and userId required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	note := models.Note{Title: in.Title, Content: in.Content, UserID: in.UserID}
	e := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var u models.User
		if e := tx.First(&u, in.UserID).Error; e != nil {
			return e
		}
		seen := map[string]bool{}
		for _, name := range in.Tags {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			tag := models.Tag{Name: name}
			if e := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&tag).Error; e != nil {
				return e
			}
			if e := tx.Where("name = ?", name).First(&tag).Error; e != nil {
				return e
			}
			note.Tags = append(note.Tags, tag)
		}
		return tx.Create(&note).Error
	})
	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) || errors.Is(e, gorm.ErrForeignKeyViolated) {
			writeErr(w, 400, "unknown author")
		} else {
			writeErr(w, 500, "database error")
		}
		return
	}
	if e = h.db.WithContext(ctx).Preload("User").Preload("Tags").First(&note, note.ID).Error; e != nil {
		writeErr(w, 500, "database error")
		return
	}
	writeJSON(w, 201, note)
}
func (h *Handlers) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if e != nil || id == 0 {
		writeErr(w, 400, "bad id")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var n models.Note
	e = h.db.WithContext(ctx).Preload("User").Preload("Tags").First(&n, id).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		writeErr(w, 404, "note not found")
		return
	}
	if e != nil {
		writeErr(w, 500, "database error")
		return
	}
	writeJSON(w, 200, n)
}
