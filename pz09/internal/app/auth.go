package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type User struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func New(db *sql.DB, cost int) (http.Handler, error) {
	if cost < 4 || cost > 14 {
		return nil, errors.New("BCRYPT_COST must be 4..14")
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS pz09_users(id BIGSERIAL PRIMARY KEY,email TEXT UNIQUE NOT NULL,password_hash TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now(),updated_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	if err != nil {
		return nil, err
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte("invalid-password"), cost)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	for _, path := range []string{"/auth/register", "/auth/login"} {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			d.DisallowUnknownFields()
			if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
				reply(w, 400, map[string]string{"error": "invalid_json"})
				return
			}
			in.Email = strings.ToLower(strings.TrimSpace(in.Email))
			a, e := mail.ParseAddress(in.Email)
			if e != nil || a.Address != in.Email || in.Password == "" {
				reply(w, 400, map[string]string{"error": "invalid_input"})
				return
			}
			u := User{Email: in.Email}
			if r.URL.Path == "/auth/register" {
				if utf8.RuneCountInString(in.Password) < 8 || len(in.Password) > 72 {
					reply(w, 400, map[string]string{"error": "password_length_8_to_72_bytes"})
					return
				}
				hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), cost)
				if e != nil {
					reply(w, 500, map[string]string{"error": "hash_failed"})
					return
				}
				e = db.QueryRowContext(r.Context(), `INSERT INTO pz09_users(email,password_hash) VALUES($1,$2) RETURNING id,created_at::text,updated_at::text`, in.Email, string(hash)).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
				if e != nil {
					var pg *pgconn.PgError
					if errors.As(e, &pg) && pg.Code == "23505" {
						reply(w, 409, map[string]string{"error": "email_taken"})
					} else {
						reply(w, 500, map[string]string{"error": "db_error"})
					}
					return
				}
				reply(w, 201, map[string]any{"status": "ok", "user": u})
				return
			}
			var hash string
			e = db.QueryRowContext(r.Context(), `SELECT id,password_hash,created_at::text,updated_at::text FROM pz09_users WHERE email=$1`, in.Email).Scan(&u.ID, &hash, &u.CreatedAt, &u.UpdatedAt)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				reply(w, 500, map[string]string{"error": "db_error"})
				return
			}
			if errors.Is(e, sql.ErrNoRows) {
				hash = string(dummy)
			}
			valid := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) == nil
			if e != nil || !valid {
				reply(w, 401, map[string]string{"error": "invalid_credentials"})
				return
			}
			reply(w, 200, map[string]any{"status": "ok", "user": u})
		})
	}
	return mux, nil
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
