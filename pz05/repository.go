package main

import (
	"context"
	"database/sql"
	"time"
)

type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}
type Repo struct{ DB *sql.DB }

func NewRepo(d *sql.DB) *Repo { return &Repo{DB: d} }
func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int
	e := r.DB.QueryRowContext(ctx, "INSERT INTO pz05.tasks(title) VALUES($1) RETURNING id", title).Scan(&id)
	return id, e
}
func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,title,done,created_at FROM pz05.tasks ORDER BY id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var t Task
		if e = rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
