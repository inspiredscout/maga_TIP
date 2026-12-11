package service

import (
	"example.com/pz11/internal/core"
	"strings"
	"time"
)

type Repository interface {
	Create(core.Note) core.Note
	List() []core.Note
	Get(int64) (core.Note, error)
	Patch(int64, core.Update) (core.Note, error)
	Delete(int64) error
}
type Notes struct{ Repo Repository }

func (s Notes) Create(title, content string) (core.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return core.Note{}, core.ErrInvalid
	}
	return s.Repo.Create(core.Note{Title: title, Content: content, CreatedAt: time.Now().UTC()}), nil
}
func (s Notes) List() []core.Note               { return s.Repo.List() }
func (s Notes) Get(id int64) (core.Note, error) { return s.Repo.Get(id) }
func (s Notes) Patch(id int64, u core.Update) (core.Note, error) {
	if u.Title == nil && u.Content == nil {
		return core.Note{}, core.ErrInvalid
	}
	if u.Title != nil {
		v := strings.TrimSpace(*u.Title)
		if v == "" {
			return core.Note{}, core.ErrInvalid
		}
		u.Title = &v
	}
	return s.Repo.Patch(id, u)
}
func (s Notes) Delete(id int64) error { return s.Repo.Delete(id) }
