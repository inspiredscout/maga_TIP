package db

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
)

func Migrate(ctx context.Context, db *sql.DB, schema string) error {
	if !regexp.MustCompile(`^pz16[a-z0-9_]*$`).MatchString(schema) {
		return fmt.Errorf("invalid schema")
	}
	_, err := db.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS `+schema+`;CREATE TABLE IF NOT EXISTS `+schema+`.notes(id BIGSERIAL PRIMARY KEY,title TEXT NOT NULL CHECK(length(trim(title))>0),content TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now(),updated_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	return err
}
