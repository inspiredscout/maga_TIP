package main

import (
	"context"
	"database/sql"
)

func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	var t Task
	e := r.DB.QueryRowContext(ctx, "SELECT id,title,done,created_at FROM pz05.tasks WHERE id=$1", id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if e != nil {
		return nil, e
	}
	return &t, nil
}
func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,title,done,created_at FROM pz05.tasks WHERE done=$1 ORDER BY id", done)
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
func (r *Repo) CreateMany(ctx context.Context, titles []string) error {
	tx, e := r.DB.BeginTx(ctx, &sql.TxOptions{})
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, title := range titles {
		if _, e = tx.ExecContext(ctx, "INSERT INTO pz05.tasks(title) VALUES($1)", title); e != nil {
			return e
		}
	}
	return tx.Commit()
}
