package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPing(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/ping", nil))
	var v struct {
		Status string
		Time   string
	}
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || w.Code != 200 || v.Status != "ok" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if _, err := time.Parse(time.RFC3339, v.Time); err != nil {
		t.Fatal(err)
	}
	t.Logf("GET /ping -> %d %s", w.Code, w.Body.String())
}
func TestRoot(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || w.Body.String() != "Hello, Go project structure!\n" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("GET / -> %d %q", w.Code, w.Body.String())
}
