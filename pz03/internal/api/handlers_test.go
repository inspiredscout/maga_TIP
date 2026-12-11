package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTask(t *testing.T) {
	h := NewRouter()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/tasks", strings.NewReader(`{"title":"  Купить молоко  "}`))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"title":"Купить молоко"`) || !strings.Contains(w.Body.String(), `"id":1`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("POST /tasks -> %d %s", w.Code, w.Body.String())
}
func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	NewRouter().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("GET /health -> %d %s", w.Code, w.Body.String())
}
