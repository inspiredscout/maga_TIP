package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/lib/pq"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"tip/pz16/internal/db"
	"tip/pz16/internal/httpapi"
	"tip/pz16/internal/models"
	"tip/pz16/internal/repo"
	"tip/pz16/internal/service"
)

func setup(t *testing.T) (*httptest.Server, *sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("set DB_DSN")
	}
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	schema := fmt.Sprintf("pz16_test_%d", time.Now().UnixNano())
	if err = db.Migrate(ctx, conn, schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := conn.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	srv := httptest.NewServer(httpapi.New(service.Service{Notes: repo.NoteRepo{DB: conn, Schema: schema}}))
	t.Cleanup(srv.Close)
	return srv, conn, schema
}
func request(t *testing.T, s *httptest.Server, method, path, body string, status int) models.Note {
	t.Helper()
	r, err := http.NewRequest(method, s.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	resp, err := s.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		t.Fatalf("%s %s: got %d want %d", method, path, resp.StatusCode, status)
	}
	if status == 204 {
		return models.Note{}
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatal("missing JSON content type")
	}
	var n models.Note
	if status < 300 && path != "/notes" {
		if err = json.NewDecoder(resp.Body).Decode(&n); err != nil {
			t.Fatal(err)
		}
	}
	if method == "POST" && status == 201 {
		if err = json.NewDecoder(resp.Body).Decode(&n); err != nil {
			t.Fatal(err)
		}
		if resp.Header.Get("Location") != fmt.Sprintf("/notes/%d", n.ID) {
			t.Fatal("location")
		}
	}
	return n
}
func TestDatabaseEffects(t *testing.T) {
	s, conn, schema := setup(t)
	n := request(t, s, "POST", "/notes", `{"title":"persisted","content":"first"}`, 201)
	check := func(title string, count int) {
		t.Helper()
		var got int
		if err := conn.QueryRow(`SELECT count(*) FROM `+schema+`.notes WHERE id=$1 AND title=$2`, n.ID, title).Scan(&got); err != nil || got != count {
			t.Fatalf("database count=%d want %d err=%v", got, count, err)
		}
	}
	check("persisted", 1)
	path := fmt.Sprintf("/notes/%d", n.ID)
	request(t, s, "PUT", path, `{"title":"changed","content":"next"}`, 200)
	check("changed", 1)
	request(t, s, "DELETE", path, "", 204)
	check("changed", 0)
}
func TestUpdateDelete(t *testing.T) {
	s, conn, schema := setup(t)
	n := request(t, s, "POST", "/notes", `{"title":"first","content":"one"}`, 201)
	path := fmt.Sprintf("/notes/%d", n.ID)
	updated := request(t, s, "PUT", path, `{"title":"second","content":"two"}`, 200)
	if updated.Title != "second" || updated.Content != "two" || updated.UpdatedAt.Before(n.UpdatedAt) {
		t.Fatalf("update=%+v", updated)
	}
	got := request(t, s, "GET", path, "", 200)
	if got != updated {
		t.Fatal("update was not persisted")
	}
	var count int
	if err := conn.QueryRow(`SELECT count(*) FROM information_schema.schemata WHERE schema_name=$1`, schema).Scan(&count); err != nil || count == 0 {
		t.Fatal("missing schema", err)
	}
	request(t, s, "DELETE", path, "", 204)
	request(t, s, "GET", path, "", 404)
	request(t, s, "DELETE", path, "", 404)
}
func TestList(t *testing.T) {
	s, _, _ := setup(t)
	for _, title := range []string{"A", "B", "C"} {
		request(t, s, "POST", "/notes", fmt.Sprintf(`{"title":%q,"content":"body"}`, title), 201)
	}
	resp, err := s.Client().Get(s.URL + "/notes?after=1&limit=1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode)
	}
	var notes []models.Note
	if err = json.NewDecoder(resp.Body).Decode(&notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].ID != 2 || notes[0].Title != "B" {
		t.Fatalf("notes=%+v", notes)
	}
}
func TestBadRequests(t *testing.T) {
	s, _, _ := setup(t)
	for _, c := range []struct {
		method, path, body string
		status             int
	}{{"POST", "/notes", "{", 400}, {"POST", "/notes", `{"title":"  "}`, 400}, {"POST", "/notes", `{"title":"ok"} {}`, 400}, {"GET", "/notes/no", "", 400}, {"GET", "/notes/0", "", 400}, {"GET", "/notes/99999", "", 404}, {"PUT", "/notes/99999", `{"title":"ok"}`, 404}, {"GET", "/notes?limit=0", "", 400}, {"GET", "/notes?after=oops", "", 400}} {
		t.Run(c.method+c.path+c.body, func(t *testing.T) { request(t, s, c.method, c.path, c.body, c.status) })
	}
}
func TestCreateGet(t *testing.T) {
	s, _, _ := setup(t)
	n := request(t, s, "POST", "/notes", `{"title":"Hello","content":"World"}`, 201)
	if n.ID <= 0 || n.Title != "Hello" || n.Content != "World" || n.CreatedAt.IsZero() {
		t.Fatalf("note=%+v", n)
	}
	got := request(t, s, "GET", fmt.Sprintf("/notes/%d", n.ID), "", 200)
	if got != n {
		t.Fatalf("got %+v want %+v", got, n)
	}
}
