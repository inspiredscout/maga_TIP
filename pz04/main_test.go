package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTask(t *testing.T) {
	h := newRouter()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader(`{"title":"Выучить chi"}`))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"id":1`) || !strings.Contains(w.Body.String(), `"created_at":`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("POST /api/tasks -> %d %s", w.Code, w.Body.String())
}
func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	newRouter().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 || w.Body.String() != "OK" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("GET /health -> %d %s", w.Code, w.Body.String())
}
