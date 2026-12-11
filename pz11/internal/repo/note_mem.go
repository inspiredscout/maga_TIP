package repo

import (
	"example.com/pz11/internal/core"
	"sort"
	"sync"
	"time"
)

type Memory struct {
	mu    sync.Mutex
	notes map[int64]core.Note
	next  int64
}

func New() *Memory { return &Memory{notes: map[int64]core.Note{}} }
func (r *Memory) Create(n core.Note) core.Note {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	r.notes[n.ID] = n
	return n
}
func (r *Memory) List() []core.Note {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (r *Memory) Get(id int64) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return n, core.ErrNotFound
	}
	return n, nil
}
func (r *Memory) Patch(id int64, u core.Update) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return n, core.ErrNotFound
	}
	if u.Title != nil {
		n.Title = *u.Title
	}
	if u.Content != nil {
		n.Content = *u.Content
	}
	now := time.Now().UTC()
	n.UpdatedAt = &now
	r.notes[id] = n
	return n, nil
}
func (r *Memory) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return core.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}
