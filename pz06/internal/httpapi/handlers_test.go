package httpapi

import (
	"encoding/json"
	dbpkg "example.com/pz6/internal/db"
	"example.com/pz6/internal/models"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T) http.Handler {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is not set")
	}
	d, e := dbpkg.Connect(dsn)
	if e != nil {
		t.Fatal(e)
	}
	s, e := d.DB()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); e != nil {
		t.Fatal(e)
	}
	if !d.Migrator().HasTable("pz06_note_tags") {
		t.Fatal("expected pz06_note_tags join table")
	}
	return BuildRouter(d)
}
func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}
func TestNoteRelations(t *testing.T) {
	h := setup(t)
	u := request(h, "POST", "/users", fmt.Sprintf(`{"name":"Author","email":"notes-%d@example.com"}`, time.Now().UnixNano()))
	var user models.User
	if e := json.Unmarshal(u.Body.Bytes(), &user); e != nil {
		t.Fatal(e)
	}
	w := request(h, "POST", "/notes", fmt.Sprintf(`{"title":"Note","content":"Body","userId":%d,"tags":["go","gorm","go"]}`, user.ID))
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var note models.Note
	if e := json.Unmarshal(w.Body.Bytes(), &note); e != nil || note.User.ID != user.ID || len(note.Tags) != 2 {
		t.Fatalf("%s %v", w.Body, e)
	}
	w = request(h, "GET", fmt.Sprintf("/notes/%d", note.ID), "")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, tc := range []struct {
		path string
		code int
	}{{"/health", 200}, {"/notes/no", 400}, {"/notes/999999999", 404}} {
		if w = request(h, "GET", tc.path, ""); w.Code != tc.code {
			t.Fatalf("%s %d", tc.path, w.Code)
		}
	}
	if w = request(h, "POST", "/notes", `{"title":"bad","userId":999999999,"tags":["rollback-tag"]}`); w.Code != 400 {
		t.Fatalf("bad author %d", w.Code)
	}
}
func TestCreateUser(t *testing.T) {
	h := setup(t)
	body := fmt.Sprintf(`{"name":"Alice","email":"test-%d@example.com"}`, time.Now().UnixNano())
	w := request(h, "POST", "/users", body)
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var u models.User
	if e := json.Unmarshal(w.Body.Bytes(), &u); e != nil || u.ID == 0 {
		t.Fatalf("invalid user %s", w.Body)
	}
	if w = request(h, "POST", "/users", body); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	if w = request(h, "POST", "/users", `{}`); w.Code != 400 {
		t.Fatalf("invalid: %d", w.Code)
	}
}
