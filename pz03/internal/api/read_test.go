package api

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
	h := NewRouter()
	w := request(h, "GET", "/tasks", "")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty: %d %s", w.Code, w.Body.String())
	}
	request(h, "POST", "/tasks", `{"title":"Купить молоко"}`)
	request(h, "POST", "/tasks", `{"title":"Учить Go"}`)
	for _, v := range []struct {
		path string
		code int
		body string
	}{{"/tasks", 200, `"id":2`}, {"/tasks?q=МОЛОКО", 200, `"title":"Купить молоко"`}, {"/tasks/1", 200, `"id":1`}, {"/tasks/999", 404, `"error":`}, {"/tasks/abc", 400, `"error":`}, {"/tasks/-1", 400, `"error":`}, {"/tasks/1/extra", 404, `"error":`}} {
		w = request(h, "GET", v.path, "")
		if w.Code != v.code || !strings.Contains(w.Body.String(), v.body) || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s: %d %s", v.path, w.Code, w.Body.String())
		}
		t.Logf("GET %s -> %d %s", v.path, w.Code, w.Body.String())
	}
	w = request(h, "GET", "/tasks?q=МОЛОКО", "")
	if strings.Contains(w.Body.String(), "Учить Go") {
		t.Fatal(w.Body.String())
	}
}
