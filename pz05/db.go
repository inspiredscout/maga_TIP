package main

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"time"
)

func openDB(dsn string) (*sql.DB, error) {
	d, e := sql.Open("pgx", dsn)
	if e != nil {
		return nil, e
	}
	d.SetMaxOpenConns(10)
	d.SetMaxIdleConns(5)
	d.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if e = d.PingContext(ctx); e != nil {
		d.Close()
		return nil, e
	}
	return d, nil
}
func migrate(d *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, e := d.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS pz05; CREATE TABLE IF NOT EXISTS pz05.tasks(id SERIAL PRIMARY KEY,title TEXT NOT NULL,done BOOLEAN NOT NULL DEFAULT FALSE,created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`)
	return e
}
