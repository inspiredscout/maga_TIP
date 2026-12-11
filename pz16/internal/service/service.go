package service

import (
	"context"
	"errors"
	"strings"
	"tip/pz16/internal/models"
	"tip/pz16/internal/repo"
)

type Service struct{ Notes repo.NoteRepo }

var ErrValidation = errors.New("title must not be blank")

func (s Service) Create(ctx context.Context, n *models.Note) error {
	if strings.TrimSpace(n.Title) == "" {
		return ErrValidation
	}
	return s.Notes.Create(ctx, n)
}
func (s Service) Update(ctx context.Context, n *models.Note) error {
	if strings.TrimSpace(n.Title) == "" {
		return ErrValidation
	}
	return s.Notes.Update(ctx, n)
}
func (s Service) Delete(ctx context.Context, id int64) error { return s.Notes.Delete(ctx, id) }
func (s Service) List(ctx context.Context, after int64, limit int) ([]models.Note, error) {
	return s.Notes.List(ctx, after, limit)
}
func (s Service) Get(ctx context.Context, id int64) (models.Note, error) { return s.Notes.Get(ctx, id) }
