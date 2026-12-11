package notes

import (
	"context"
	"database/sql"
	"github.com/lib/pq"
	"time"
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
type Store struct {
	DB        *sql.DB
	Benchmark bool
}

func (s Store) table() string {
	if s.Benchmark {
		return "pz14.benchmark_notes"
	}
	return "pz14.notes"
}
func Open(ctx context.Context, dsn string, max int) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(max)
	db.SetMaxIdleConns(max)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
func (s Store) Migrate(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS pz14; CREATE TABLE IF NOT EXISTS `+s.table()+`(id BIGSERIAL PRIMARY KEY,title TEXT NOT NULL,content TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	return err
}
func (s Store) Create(ctx context.Context, title, content string) (int64, error) {
	stmt, err := s.DB.PrepareContext(ctx, `INSERT INTO `+s.table()+`(title,content)VALUES($1,$2)RETURNING id`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	var id int64
	err = stmt.QueryRowContext(ctx, title, content).Scan(&id)
	return id, err
}
func (s Store) Batch(ctx context.Context, ids []int64) ([]Note, error) {
	return s.query(ctx, `SELECT id,title,content,created_at FROM `+s.table()+` WHERE id=ANY($1) ORDER BY id`, pq.Array(ids))
}
func (s Store) List(ctx context.Context, created time.Time, id int64, limit int) ([]Note, error) {
	if created.IsZero() {
		return s.query(ctx, `SELECT id,title,content,created_at FROM `+s.table()+` ORDER BY created_at DESC,id DESC LIMIT $1`, limit)
	}
	return s.query(ctx, `SELECT id,title,content,created_at FROM `+s.table()+` WHERE(created_at,id)<($1,$2) ORDER BY created_at DESC,id DESC LIMIT $3`, created, id, limit)
}
func (s Store) Page(ctx context.Context, before int64, offset, limit int, slow bool) ([]Note, error) {
	if slow {
		return s.query(ctx, `SELECT id,title,content,created_at FROM `+s.table()+` ORDER BY created_at DESC,id DESC OFFSET $1 LIMIT $2`, offset, limit)
	}
	if before == 0 {
		return s.List(ctx, time.Time{}, 0, limit)
	}
	return s.query(ctx, `SELECT id,title,content,created_at FROM `+s.table()+` WHERE(created_at,id)<(SELECT created_at,id FROM `+s.table()+` WHERE id=$1) ORDER BY created_at DESC,id DESC LIMIT $2`, before, limit)
}
func (s Store) Optimize(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS notes_created_id ON `+s.table()+`(created_at,id);CREATE INDEX IF NOT EXISTS notes_title_gin ON `+s.table()+` USING GIN(to_tsvector('simple',title));ANALYZE `+s.table())
	return err
}
func (s Store) query(ctx context.Context, q string, args ...any) ([]Note, error) {
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		if err = rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
