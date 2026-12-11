package repo

import (
	"context"
	"database/sql"
	"tip/pz16/internal/models"
)

type NoteRepo struct {
	DB     *sql.DB
	Schema string
}

func (r NoteRepo) Create(ctx context.Context, n *models.Note) error {
	return r.DB.QueryRowContext(ctx, `INSERT INTO `+r.Schema+`.notes(title,content)VALUES($1,$2)RETURNING id,created_at,updated_at`, n.Title, n.Content).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
}
func (r NoteRepo) Update(ctx context.Context, n *models.Note) error {
	return r.DB.QueryRowContext(ctx, `UPDATE `+r.Schema+`.notes SET title=$2,content=$3,updated_at=clock_timestamp() WHERE id=$1 RETURNING created_at,updated_at`, n.ID, n.Title, n.Content).Scan(&n.CreatedAt, &n.UpdatedAt)
}
func (r NoteRepo) Delete(ctx context.Context, id int64) error {
	result, err := r.DB.ExecContext(ctx, `DELETE FROM `+r.Schema+`.notes WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}
func (r NoteRepo) List(ctx context.Context, after int64, limit int) ([]models.Note, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id,title,content,created_at,updated_at FROM `+r.Schema+`.notes WHERE id>$1 ORDER BY id LIMIT $2`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Note{}
	for rows.Next() {
		var n models.Note
		if err = rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
func (r NoteRepo) Get(ctx context.Context, id int64) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRowContext(ctx, `SELECT id,title,content,created_at,updated_at FROM `+r.Schema+`.notes WHERE id=$1`, id).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}
