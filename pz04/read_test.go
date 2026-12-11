package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	return w
}
func TestReadTasks(t *testing.T) {
	h := newRouter()
	w := request(h, "GET", "/api/tasks", "")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty: %d %s", w.Code, w.Body.String())
	}
	request(h, "POST", "/api/tasks", `{"title":"Выучить chi"}`)
	for _, v := range []struct {
		path string
		code int
		body string
	}{{"/api/tasks", 200, `"id":1`}, {"/api/tasks/1", 200, `"title":"Выучить chi"`}, {"/api/tasks/999", 404, `"error":`}, {"/api/tasks/abc", 400, `"error":`}, {"/api/tasks/0", 400, `"error":`}} {
		w = request(h, "GET", v.path, "")
		if w.Code != v.code || !strings.Contains(w.Body.String(), v.body) || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s: %d %s", v.path, w.Code, w.Body.String())
		}
		t.Logf("GET %s -> %d %s", v.path, w.Code, w.Body.String())
	}
}
