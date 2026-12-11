package app

import (
	"context"
	"database/sql"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRegistration(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:tip_local_password@localhost:55432/tip?sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h, err := New(db, 4)
	if err != nil {
		t.Fatal(err)
	}
	email := fmt.Sprintf("test%d@example.com", time.Now().UnixNano())
	defer db.ExecContext(context.Background(), "DELETE FROM pz09_users WHERE email=$1", email)
	call := func(path, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	body := fmt.Sprintf(`{"email":%q,"password":"Secret123!"}`, email)
	out := call("/auth/register", body, 201)
	if strings.Contains(out, "hash") || strings.Contains(out, "Secret") {
		t.Fatal(out)
	}
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM pz09_users WHERE email=$1", email).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("Secret123!")) != nil {
		t.Fatal("not bcrypt")
	}
	call("/auth/register", body, 409)
	call("/auth/login", body, 200)
	wrong := call("/auth/login", fmt.Sprintf(`{"email":%q,"password":"wrong"}`, email), 401)
	missing := call("/auth/login", `{"email":"missing@example.com","password":"wrong"}`, 401)
	if wrong != missing {
		t.Fatal("enumeration")
	}
	for _, b := range []string{`{`, `{"email":"bad","password":"Secret123!"}`, `{"email":"a@b.ru","password":"short"}`, `{"email":"a@b.ru","password":"Secret123!"} {}`} {
		call("/auth/register", b, 400)
	}
}
