package main

import (
	"bytes"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidInput(t *testing.T) {
	h := newRouter()
	for _, method := range []string{"POST", "PUT"} {
		path := "/api/tasks"
		if method == "PUT" {
			request(h, "POST", "/api/tasks", `{"title":"valid"}`)
			path += "/1"
		}
		for _, body := range []string{`{`, `{}`, `{"title":"   "}`, `{"title":"ab"}`, `{"title":"` + strings.Repeat("я", 101) + `"}`, `{"title":"valid"} {}`, `{"title":"valid","extra":1}`} {
			w := request(h, method, path, body)
			if w.Code != 400 || !strings.Contains(w.Body.String(), `"error":`) {
				t.Fatalf("%s %s: %d %s", method, body, w.Code, w.Body.String())
			}
			t.Logf("%s %s invalid body -> %d %s", method, path, w.Code, w.Body.String())
		}
	}
	r := httptest.NewRequest("POST", "/api/tasks", strings.NewReader(`{"title":"valid"}`))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("content type: %d", w.Code)
	}
}
func TestCORS(t *testing.T) {
	w := request(newRouter(), "OPTIONS", "/api/tasks", "")
	if w.Code != 204 || w.Body.Len() != 0 || w.Header().Get("Access-Control-Allow-Origin") != "*" || !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PUT") {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	t.Logf("OPTIONS /api/tasks -> %d %v", w.Code, w.Header())
}
func TestLogging(t *testing.T) {
	var b bytes.Buffer
	old := log.Writer()
	log.SetOutput(&b)
	defer log.SetOutput(old)
	request(newRouter(), "GET", "/api/tasks", "")
	if !strings.Contains(b.String(), "GET /api/tasks") || !strings.Contains(b.String(), "duration=") {
		t.Fatal(b.String())
	}
	t.Log(b.String())
}
